//go:build integration

package party_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/google/uuid"
)

func (e *env) createAs(who authz.Principal, in party.NewParty) (party.Party, error) {
	return e.svc.Create(context.Background(), who, in, e.meta)
}

func phoneInputs(numbers ...string) []party.PhoneInput {
	out := make([]party.PhoneInput, len(numbers))
	for i, n := range numbers {
		out[i] = party.PhoneInput{Number: n}
	}
	return out
}

func roleList(p party.Party) []party.Role {
	out := make([]party.Role, len(p.Roles))
	for i, r := range p.Roles {
		out[i] = r.Role
	}
	return out
}

// T-003-B401 (Historia 1.1, 003/INV-5, 003/INV-9, 003/DD-14): an operator creates a customer with one phone.
func TestCreateCustomerAsOperator(t *testing.T) {
	e := newEnv(t)
	before := e.audit()
	e.clk.Advance(time.Hour)
	got, err := e.createAs(e.co.Operator, party.NewParty{Name: "  Juan Pérez ", Phones: phoneInputs("11 4567-8901"), Roles: []party.Role{party.RoleCustomer}})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID == uuid.Nil || got.Name != "Juan Pérez" || got.Kind != party.KindPerson || got.Archived || got.Email != nil || got.TaxID != nil ||
		!got.CreatedAt.Equal(e.clk.Now()) || !got.UpdatedAt.Equal(got.CreatedAt) {
		t.Fatalf("created %+v", got)
	}
	equal(t, "roles", roleList(got), []party.Role{party.RoleCustomer})
	equal(t, "phones", got.Phones, []party.Phone{{Number: "11 4567-8901", NormalizedNumber: "1145678901"}})
	if wa, ok := got.Phones[0].WhatsAppNumber(); !ok || wa != "5491145678901" {
		t.Fatalf("whatsapp %q %v", wa, ok)
	}
	s := readStored(t, e.co.ID, got.ID)
	equal(t, "search_name", s.SearchName, "juan perez")
	equal(t, "stored phones", s.PhoneNormal, []string{"1145678901"})
	equal(t, "stored positions", s.PhonePositions, []int{1})
	e.wantAudit(before, e.co.Operator, "party.created", got.ID, map[string]any{"kind": "person", "roles": []any{"customer"}})
	again, err := e.get(e.co.Operator, got.ID)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "read after create", again, got)
}

// T-003-B401 (003/DD-5, P-1): the operator may create suppliers, alone or together with the customer role.
func TestCreateSupplierAsOperator(t *testing.T) {
	e := newEnv(t)
	for _, roles := range [][]party.Role{{party.RoleSupplier}, {party.RoleCustomer, party.RoleSupplier}} {
		got, err := e.createAs(e.co.Operator, party.NewParty{Name: "Proveedor " + string(roles[0]), Phones: phoneInputs("11 4567-0001"), Roles: roles})
		if err != nil {
			t.Fatalf("roles %v: %v", roles, err)
		}
		equal(t, "roles", roleList(got), roles)
	}
}

// T-003-B401 (003/DD-5, 003/DD-10, 003/INV-6, 003/INV-11): a role the operator cannot create is a 403 and nothing is written.
func TestCreateForbiddenRolesWriteNothing(t *testing.T) {
	e := newEnv(t)
	for _, roles := range [][]party.Role{{party.RoleEmployee}, {party.RoleCustomer, party.RolePartner}} {
		e.assertNothingChanged(func() {
			_, err := e.createAs(e.co.Operator, party.NewParty{Name: "No", Phones: phoneInputs("11 4567-8901"), Roles: roles})
			if !errors.Is(err, authz.ErrForbidden) {
				t.Fatalf("roles %v: err = %v, want ErrForbidden", roles, err)
			}
		})
	}
	// The role is decided before the fields: an invalid name does not turn the 403 into a 422.
	_, err := e.createAs(e.co.Operator, party.NewParty{Name: "", Roles: []party.Role{party.RoleEmployee}})
	if !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("err = %v, want ErrForbidden", err)
	}
}

// T-003-B401 (003/DD-5, 003/DD-11, 003/INV-9): the administrator creates a party with the four roles and the reference pay;
// the roles come back, and are audited, in the fixed order whatever the order sent.
func TestCreateAllRolesAsAdminKeepsRoleOrder(t *testing.T) {
	e := newEnv(t)
	before := e.audit()
	pay := &party.ReferencePay{Amount: party.Money{AmountCents: 250000, Currency: "ARS"}, Period: party.PeriodMonth}
	got, err := e.createAs(e.co.Admin, party.NewParty{Name: "Todos los roles", Kind: party.KindCompany, Email: ptr("todos@example.test"),
		Roles: []party.Role{party.RolePartner, party.RoleEmployee, party.RoleSupplier, party.RoleCustomer}, EmployeeReferencePay: pay})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "roles", roleList(got), []party.Role{party.RoleCustomer, party.RoleSupplier, party.RoleEmployee, party.RolePartner})
	equal(t, "kind", got.Kind, party.KindCompany)
	for _, r := range got.Roles {
		if (r.Role == party.RoleEmployee) != (r.ReferencePay != nil) {
			t.Fatalf("reference pay on %s: %+v", r.Role, r.ReferencePay)
		}
		if r.ReferencePay != nil {
			equal(t, "reference pay", *r.ReferencePay, *pay)
		}
	}
	e.wantAudit(before, e.co.Admin, "party.created", got.ID,
		map[string]any{"kind": "company", "roles": []any{"customer", "supplier", "employee", "partner"}})
}

// T-003-B401 (Historia 1.1, 003/INV-2, 003/DD-10): a party needs a phone or an email; none is phones: required and nothing is written.
func TestCreateWithoutContactIsRejected(t *testing.T) {
	e := newEnv(t)
	e.assertNothingChanged(func() {
		_, err := e.createAs(e.co.Operator, party.NewParty{Name: "Sin contacto", Roles: []party.Role{party.RoleCustomer}})
		wantFieldErrors(t, err, party.FieldErrors{"phones": "required"})
	})
}

// T-003-B401 (003/INV-2, 003/INV-5): an email is contact enough, and its search column is written with it.
func TestCreateWithEmailOnly(t *testing.T) {
	e := newEnv(t)
	got := e.create("Solo email", nil, "Ana@Example.Test", party.RoleCustomer)
	if len(got.Phones) != 0 || got.Email == nil || *got.Email != "ana@example.test" {
		t.Fatalf("created %+v", got)
	}
	s := readStored(t, e.co.ID, got.ID)
	if s.EmailSearch == nil || *s.EmailSearch != "ana@example.test" {
		t.Fatalf("email_search = %v", s.EmailSearch)
	}
}

// T-003-B401 (003/INV-12, 003/DD-7): two numbers that end in the same eight digits are two phones; the warning key never rejects.
func TestCreateAcceptsPhonesWithTheSameWarningKey(t *testing.T) {
	e := newEnv(t)
	got := e.create("Dos países", []string{"+1 212 555 0199", "+44 20 2555 0199"}, "", party.RoleCustomer)
	if len(got.Phones) != 2 || got.Phones[0].Number != "+1 212 555 0199" || got.Phones[1].Number != "+44 20 2555 0199" {
		t.Fatalf("phones %+v", got.Phones)
	}
	equal(t, "positions", readStored(t, e.co.ID, got.ID).PhonePositions, []int{1, 2})
}

// T-003-B401 (003/INV-12, 003/DD-7, 003/DD-10): the same exact form twice in a list is phones.1.number: invalid_value.
func TestCreateRejectsTheSamePhoneTwice(t *testing.T) {
	e := newEnv(t)
	e.assertNothingChanged(func() {
		_, err := e.createAs(e.co.Admin, party.NewParty{Name: "Repetido", Phones: phoneInputs("11 4567-8901", "11-4567-8901"), Roles: []party.Role{party.RoleCustomer}})
		wantFieldErrors(t, err, party.FieldErrors{"phones.1.number": "invalid_value"})
	})
}

// T-003-B401 (003/DD-7, decision 2026-12-08): a tab inside a phone is phones.0.number: invalid_format and nothing is written.
func TestCreateRejectsATabInsideAPhone(t *testing.T) {
	e := newEnv(t)
	e.assertNothingChanged(func() {
		_, err := e.createAs(e.co.Admin, party.NewParty{Name: "Con tabulador", Phones: phoneInputs("11\t4567-8901"), Roles: []party.Role{party.RoleCustomer}})
		wantFieldErrors(t, err, party.FieldErrors{"phones.0.number": "invalid_format"})
	})
}

// T-003-B401 (003/DD-7, decision 2026-12-08, contract 0.1.2): a slash inside a phone is phones.0.number: invalid_format and nothing is written.
func TestCreateRejectsASlashInsideAPhone(t *testing.T) {
	e := newEnv(t)
	e.assertNothingChanged(func() {
		_, err := e.createAs(e.co.Admin, party.NewParty{Name: "Con barra", Phones: phoneInputs("11/4567-8901"), Roles: []party.Role{party.RoleCustomer}})
		wantFieldErrors(t, err, party.FieldErrors{"phones.0.number": "invalid_format"})
	})
}

// T-003-B401 (P-4, 003/DD-8): the check digit of a document is not verified; it is stored with its digits only.
func TestCreateKeepsADocumentWithABadCheckDigit(t *testing.T) {
	e := newEnv(t)
	in := party.NewParty{Name: "Documento dudoso", TaxID: ptr("20-12345678-0"), Phones: phoneInputs("11 4567-8901"), Roles: []party.Role{party.RoleCustomer}}
	got, err := e.createAs(e.co.Admin, in)
	if err != nil || got.TaxID == nil || *got.TaxID != "20123456780" {
		t.Fatalf("created %+v err=%v", got, err)
	}
	if s := readStored(t, e.co.ID, got.ID); s.TaxID == nil || *s.TaxID != "20123456780" {
		t.Fatalf("stored tax id = %v", s.TaxID)
	}
}

// T-003-B401 (Historia 2.1, 003/DD-5, INV-12 of 001): a party of the company is read; another company's and a missing id are ErrNotFound.
func TestGetOwnForeignAndMissing(t *testing.T) {
	e := newEnv(t)
	own := e.create("Propio", []string{"11 4567-8901"}, "", party.RoleCustomer)
	other := newEnv(t)
	foreign := other.create("Ajeno", []string{"11 4567-8902"}, "", party.RoleCustomer)

	got, err := e.get(e.co.Admin, own.ID)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "get", got, own)
	for name, id := range map[string]uuid.UUID{"foreign": foreign.ID, "missing": uuid.New()} {
		if _, err := e.get(e.co.Admin, id); !errors.Is(err, party.ErrNotFound) {
			t.Errorf("%s: err = %v, want ErrNotFound", name, err)
		}
	}
}

// T-003-B401 (003/INV-6, 003/DD-5): the operator does not see employees or partners, and sees only the roles it can.
func TestGetVisibilityOfAnOperator(t *testing.T) {
	e := newEnv(t)
	pay := &party.ReferencePay{Amount: party.Money{AmountCents: 1000, Currency: "USD"}, Period: party.PeriodDay}
	employee := e.create("Solo empleado", []string{"11 4567-0001"}, "", party.RoleEmployee)
	partner := e.create("Solo socio", []string{"11 4567-0002"}, "", party.RolePartner)
	supplier := e.create("Solo proveedor", []string{"11 4567-0003"}, "", party.RoleSupplier)
	both, err := e.createAs(e.co.Admin, party.NewParty{Name: "Cliente y empleado", Phones: phoneInputs("11 4567-0004"),
		Roles: []party.Role{party.RoleCustomer, party.RoleEmployee}, EmployeeReferencePay: pay})
	if err != nil {
		t.Fatal(err)
	}

	for name, id := range map[string]uuid.UUID{"employee": employee.ID, "partner": partner.ID} {
		if _, err := e.get(e.co.Operator, id); !errors.Is(err, party.ErrNotFound) {
			t.Errorf("operator reads %s only: err = %v, want ErrNotFound", name, err)
		}
		if _, err := e.get(e.co.Admin, id); err != nil {
			t.Errorf("admin reads %s only: %v", name, err)
		}
	}
	got, err := e.get(e.co.Operator, both.ID)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "operator roles", roleList(got), []party.Role{party.RoleCustomer})
	if got.Roles[0].ReferencePay != nil {
		t.Fatalf("operator got the reference pay: %+v", got.Roles[0])
	}
	full, err := e.get(e.co.Admin, both.ID)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "admin roles", roleList(full), []party.Role{party.RoleCustomer, party.RoleEmployee})
	if full.Roles[1].ReferencePay == nil || *full.Roles[1].ReferencePay != *pay {
		t.Fatalf("admin reference pay: %+v", full.Roles[1])
	}
	sup, err := e.get(e.co.Operator, supplier.ID)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "supplier roles", roleList(sup), []party.Role{party.RoleSupplier})
}

// T-003-B401 (Historia 1.4, 003/INV-5, 003/INV-9): the name changes with its search column and the audit lists the field only.
func TestUpdateName(t *testing.T) {
	e := newEnv(t)
	p := e.create("Juan Pérez", []string{"11 4567-8901"}, "", party.RoleCustomer)
	before := e.audit()
	e.clk.Advance(time.Hour)
	got, err := e.update(e.co.Operator, p.ID, party.Changes{Name: party.Patch[string]{Set: true, Value: "Juan Pérez Gómez"}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Juan Pérez Gómez" || !got.UpdatedAt.Equal(e.clk.Now()) || !got.CreatedAt.Equal(p.CreatedAt) {
		t.Fatalf("updated %+v", got)
	}
	equal(t, "search_name", readStored(t, e.co.ID, p.ID).SearchName, "juan perez gomez")
	e.wantAudit(before, e.co.Operator, "party.updated", p.ID, map[string]any{"fields": []any{"name"}})
}

// T-003-B401 (P-6, 003/INV-5): the email is stored as typed in lower case, with its accents, and folded for the search.
func TestUpdateEmailKeepsAccentsAndFoldsTheSearchColumn(t *testing.T) {
	e := newEnv(t)
	p := e.create("Con email", []string{"11 4567-8901"}, "", party.RoleCustomer)
	before := e.audit()
	got, err := e.update(e.co.Admin, p.ID, party.Changes{Email: party.Patch[*string]{Set: true, Value: ptr("JOÃO@example.test")}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Email == nil || *got.Email != "joão@example.test" {
		t.Fatalf("email %v", got.Email)
	}
	s := readStored(t, e.co.ID, p.ID)
	if s.Email == nil || *s.Email != "joão@example.test" || s.EmailSearch == nil || *s.EmailSearch != "joao@example.test" {
		t.Fatalf("stored email %v / %v", s.Email, s.EmailSearch)
	}
	e.wantAudit(before, e.co.Admin, "party.updated", p.ID, map[string]any{"fields": []any{"email"}})
}

// T-003-B401 (003/INV-5): email: null clears the email and its search column together.
func TestUpdateEmailNullClearsBothColumns(t *testing.T) {
	e := newEnv(t)
	p := e.create("Con los dos", []string{"11 4567-8901"}, "ana@example.test", party.RoleCustomer)
	got, err := e.update(e.co.Admin, p.ID, party.Changes{Email: party.Patch[*string]{Set: true}})
	if err != nil || got.Email != nil {
		t.Fatalf("updated %+v err=%v", got, err)
	}
	s := readStored(t, e.co.ID, p.ID)
	if s.Email != nil || s.EmailSearch != nil {
		t.Fatalf("stored %v / %v", s.Email, s.EmailSearch)
	}
}

// T-003-B401 (003/INV-10, 003/DD-15): the same values, the same phone list included, write nothing, audit nothing and keep updated_at.
func TestUpdateWithTheSameValuesWritesNothing(t *testing.T) {
	e := newEnv(t)
	p := e.create("Juan Pérez", []string{"11 4567-8901", "+54 9 11 4567-0000"}, "ana@example.test", party.RoleCustomer)
	e.assertNothingChanged(func() {
		got, err := e.update(e.co.Operator, p.ID, party.Changes{
			Name:   party.Patch[string]{Set: true, Value: " Juan Pérez "},
			Email:  party.Patch[*string]{Set: true, Value: ptr("ANA@example.test")},
			Phones: party.Patch[[]party.PhoneInput]{Set: true, Value: phoneInputs("11 4567-8901", "+54 9 11 4567-0000")},
		})
		if err != nil {
			t.Fatal(err)
		}
		equal(t, "returned party", got, p)
	})
}

// T-003-B401 (003/DD-7, 003/INV-9): another list replaces the phones in the order received.
func TestUpdatePhonesReplacesTheList(t *testing.T) {
	e := newEnv(t)
	p := e.create("Teléfonos", []string{"11 4567-8901", "11 4567-8902"}, "", party.RoleCustomer)
	before := e.audit()
	got, err := e.update(e.co.Admin, p.ID, party.Changes{Phones: party.Patch[[]party.PhoneInput]{Set: true,
		Value: []party.PhoneInput{{Number: "+54 9 11 4567-0000", Label: ptr(" Celular ")}, {Number: "11 4567-8902"}}}})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "phones", got.Phones, []party.Phone{
		{Number: "+54 9 11 4567-0000", NormalizedNumber: "+5491145670000", Label: ptr("Celular")},
		{Number: "11 4567-8902", NormalizedNumber: "1145678902"}})
	s := readStored(t, e.co.ID, p.ID)
	equal(t, "stored numbers", s.PhoneNumbers, []string{"+54 9 11 4567-0000", "11 4567-8902"})
	equal(t, "stored positions", s.PhonePositions, []int{1, 2})
	e.wantAudit(before, e.co.Admin, "party.updated", p.ID, map[string]any{"fields": []any{"phones"}})
}

// T-003-B401 (003/INV-2, 003/DD-10): a result with no phone and no email is phones: required, whichever field caused it; nothing changes.
func TestUpdateCannotLeaveAPartyWithoutContact(t *testing.T) {
	e := newEnv(t)
	onlyPhone := e.create("Solo teléfono", []string{"11 4567-8901"}, "", party.RoleCustomer)
	onlyEmail := e.create("Solo email", nil, "ana@example.test", party.RoleCustomer)
	e.assertNothingChanged(func() {
		_, err := e.update(e.co.Admin, onlyPhone.ID, party.Changes{Phones: party.Patch[[]party.PhoneInput]{Set: true, Value: []party.PhoneInput{}}})
		wantFieldErrors(t, err, party.FieldErrors{"phones": "required"})
		_, err = e.update(e.co.Admin, onlyEmail.ID, party.Changes{Email: party.Patch[*string]{Set: true}})
		wantFieldErrors(t, err, party.FieldErrors{"phones": "required"})
	})
}

// T-003-B401 (P-1, 003/DD-5): the operator edits the contact of a supplier, and of a supplier that is also an employee
// (through the supplier role, without seeing the employee role); an employee alone does not exist for it.
func TestUpdateAsOperatorFollowsRoleVisibility(t *testing.T) {
	e := newEnv(t)
	rename := party.Changes{Name: party.Patch[string]{Set: true, Value: "Nuevo nombre"}}
	supplier := e.create("Proveedor", []string{"11 4567-0001"}, "", party.RoleSupplier)
	both := e.create("Proveedor y empleado", []string{"11 4567-0002"}, "", party.RoleSupplier, party.RoleEmployee)
	employee := e.create("Empleado", []string{"11 4567-0003"}, "", party.RoleEmployee)

	if got, err := e.update(e.co.Operator, supplier.ID, rename); err != nil || got.Name != "Nuevo nombre" {
		t.Fatalf("supplier: %+v %v", got, err)
	}
	got, err := e.update(e.co.Operator, both.ID, rename)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "visible roles", roleList(got), []party.Role{party.RoleSupplier})
	e.assertNothingChanged(func() {
		if _, err := e.update(e.co.Operator, employee.ID, rename); !errors.Is(err, party.ErrNotFound) {
			t.Fatalf("employee: err = %v, want ErrNotFound", err)
		}
	})
}

// T-003-B401 (003/DD-15): Changes with no field at all is ErrMalformedChanges, with nothing looked up or written.
func TestUpdateWithoutChangesIsMalformed(t *testing.T) {
	e := newEnv(t)
	p := e.create("Vacío", []string{"11 4567-8901"}, "", party.RoleCustomer)
	e.assertNothingChanged(func() {
		if _, err := e.update(e.co.Admin, p.ID, party.Changes{}); !errors.Is(err, party.ErrMalformedChanges) {
			t.Fatalf("err = %v, want ErrMalformedChanges", err)
		}
	})
}

// T-003-B401 (003/DD-10): the fields are validated before the party is looked up, with the contract paths.
func TestUpdateValidatesFields(t *testing.T) {
	e := newEnv(t)
	p := e.create("Validar", []string{"11 4567-8901"}, "", party.RoleCustomer)
	e.assertNothingChanged(func() {
		_, err := e.update(e.co.Admin, p.ID, party.Changes{
			Name:   party.Patch[string]{Set: true, Value: "  "},
			Kind:   party.Patch[party.Kind]{Set: true, Value: "other"},
			TaxID:  party.Patch[*string]{Set: true, Value: ptr("123")},
			Phones: party.Patch[[]party.PhoneInput]{Set: true, Value: phoneInputs("11\t4567-8901")},
			Email:  party.Patch[*string]{Set: true, Value: ptr("sin-arroba")},
		})
		wantFieldErrors(t, err, party.FieldErrors{"name": "required", "kind": "invalid_value", "tax_id": "invalid_format",
			"phones.0.number": "invalid_format", "email": "invalid_format"})
		// Invalid fields win over a party that does not exist: nothing about the row is needed to reject them.
		_, err = e.update(e.co.Admin, uuid.New(), party.Changes{Name: party.Patch[string]{Set: true, Value: ""}})
		wantFieldErrors(t, err, party.FieldErrors{"name": "required"})
	})
}

// T-003-B401 (003/DD-7, decision 2026-12-08, contract 0.1.2): a slash inside a phone on update is phones.0.number: invalid_format and nothing changes.
func TestUpdateRejectsASlashInsideAPhone(t *testing.T) {
	e := newEnv(t)
	p := e.create("Con barra", []string{"11 4567-8901"}, "", party.RoleCustomer)
	e.assertNothingChanged(func() {
		_, err := e.update(e.co.Admin, p.ID, party.Changes{Phones: party.Patch[[]party.PhoneInput]{Set: true, Value: phoneInputs("11/4567-8901")}})
		wantFieldErrors(t, err, party.FieldErrors{"phones.0.number": "invalid_format"})
	})
}

// T-003-B401 (003/DD-3, INV-12 of 001): an archived party can be edited and stays archived; another company's party is ErrNotFound.
func TestUpdateArchivedAndForeignParties(t *testing.T) {
	e := newEnv(t)
	p := e.create("Archivado", []string{"11 4567-8901"}, "", party.RoleCustomer)
	archiveBySQL(t, e.co.ID, p.ID, e.clk.Now())
	got, err := e.update(e.co.Admin, p.ID, party.Changes{Notes: party.Patch[*string]{Set: true, Value: ptr("  una nota ")}})
	if err != nil || !got.Archived || got.Notes == nil || *got.Notes != "una nota" {
		t.Fatalf("updated %+v err=%v", got, err)
	}
	other := newEnv(t)
	foreign := other.create("Ajeno", []string{"11 4567-8902"}, "", party.RoleCustomer)
	before := storedParties(t, other.co.ID)
	if _, err := e.update(e.co.Admin, foreign.ID, party.Changes{Name: party.Patch[string]{Set: true, Value: "Robado"}}); !errors.Is(err, party.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	if storedParties(t, other.co.ID) != before {
		t.Fatal("the other company's parties changed")
	}
}

// T-003-B401 (003/INV-2, 003/INV-7): two concurrent edits that each remove one of the two contacts of a party never leave it
// without contact: exactly one succeeds and the other is phones: required.
// Mutation: without LockParty both read phone and email, both pass the contact rule and the party ends with none.
func TestUpdateConcurrentlyKeepsAContact(t *testing.T) {
	e := newEnv(t)
	p := e.create("Con los dos", []string{"11 4567-8901"}, "ana@example.test", party.RoleCustomer)
	var errPhones, errEmail error
	holdPartyLock(t, e.co.ID, p.ID,
		func(ctx context.Context) error {
			_, errPhones = e.svc.Update(ctx, e.co.Admin, p.ID, party.Changes{Phones: party.Patch[[]party.PhoneInput]{Set: true, Value: []party.PhoneInput{}}}, e.meta)
			return nil
		},
		func(ctx context.Context) error {
			_, errEmail = e.svc.Update(ctx, e.co.Admin, p.ID, party.Changes{Email: party.Patch[*string]{Set: true}}, e.meta)
			return nil
		},
	)
	rejected := 0
	for _, err := range []error{errPhones, errEmail} {
		var fields party.FieldErrors
		if errors.As(err, &fields) {
			equal(t, "field errors", fields, party.FieldErrors{"phones": "required"})
			rejected++
		} else if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if rejected != 1 {
		t.Fatalf("errors = %v and %v, want exactly one phones: required", errPhones, errEmail)
	}
	s := readStored(t, e.co.ID, p.ID)
	if s.Email == nil && len(s.PhoneNumbers) == 0 {
		t.Fatal("the party was left without contact")
	}
}

// T-003-B401 (003/DD-15): a write stamps updated_at with the instant it holds the lock, not the one it started waiting for it;
// otherwise a write that waited could stamp an older time over a newer change.
// Mutation: reading the clock before LockParty stamps the old instant.
func TestUpdateStampsTheInstantItHoldsTheLock(t *testing.T) {
	e := newEnv(t)
	p := e.create("Reloj", []string{"11 4567-8901"}, "", party.RoleCustomer)
	waited := e.clk.Now()
	var got party.Party
	var errUpdate error
	holdRowLockThen(t, e.co.ID, `SELECT 1 FROM app.parties WHERE tenant_id = $1 AND id = $2 FOR NO KEY UPDATE`, []any{e.co.ID, p.ID},
		func() { e.clk.Advance(time.Hour) },
		func(ctx context.Context) error {
			got, errUpdate = e.svc.Update(ctx, e.co.Admin, p.ID, party.Changes{Notes: party.Patch[*string]{Set: true, Value: ptr("nota")}}, e.meta)
			return nil
		},
	)
	if errUpdate != nil {
		t.Fatal(errUpdate)
	}
	if want := waited.Add(time.Hour); !got.UpdatedAt.Equal(want) {
		t.Fatalf("updated_at = %s, want %s (the instant under the lock, not %s)", got.UpdatedAt, want, waited)
	}
}

// T-003-B401 (003/INV-9, 003/INV-13): no audit row of party.* carries a name, phone, email, document, address or note.
func TestAuditNeverCarriesPersonalData(t *testing.T) {
	e := newEnv(t)
	canaries := []string{"Canario Apellido", "11 4567-8123", "114567-8123", "canario@example.test", "20123456786", "Calle Canario 123", "nota canario"}
	p, err := e.createAs(e.co.Admin, party.NewParty{Name: canaries[0], Phones: phoneInputs(canaries[1]), Email: ptr(canaries[3]), TaxID: ptr(canaries[4]),
		Address: ptr(canaries[5]), Notes: ptr(canaries[6]), Roles: []party.Role{party.RoleCustomer}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.update(e.co.Admin, p.ID, party.Changes{Name: party.Patch[string]{Set: true, Value: "Canario Otro"}, Notes: party.Patch[*string]{Set: true, Value: ptr("otra nota canario")},
		Phones: party.Patch[[]party.PhoneInput]{Set: true, Value: phoneInputs("11 4567-8124")}}); err != nil {
		t.Fatal(err)
	}
	rows := e.audit()
	if len(rows) != 2 {
		t.Fatalf("audit rows = %d, want 2", len(rows))
	}
	raw, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range append(canaries, "canario", "Canario", "4567", "8124") {
		if strings.Contains(strings.ToLower(string(raw)), strings.ToLower(c)) {
			t.Fatalf("audit data carries %q: %s", c, raw)
		}
	}
}
