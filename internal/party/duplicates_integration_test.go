//go:build integration

package party_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/google/uuid"
)

// duplicates runs the probe as who and fails the test on any error.
func (e *env) duplicates(who authz.Principal, probe party.DuplicateProbe) party.Duplicates {
	e.t.Helper()
	got, err := e.svc.FindPossibleDuplicates(context.Background(), who, probe)
	if err != nil {
		e.t.Fatalf("FindPossibleDuplicates(%+v): %v", probe, err)
	}
	if got.Matches == nil {
		e.t.Fatalf("Matches is nil, want a list (maybe empty)")
	}
	return got
}

// createWithTaxID creates a customer with a document as the administrator.
func (e *env) createWithTaxID(name, taxID string, phones ...string) party.Party {
	e.t.Helper()
	in := party.NewParty{Name: name, TaxID: ptr(taxID), Roles: []party.Role{party.RoleCustomer}}
	for _, ph := range phones {
		in.Phones = append(in.Phones, party.PhoneInput{Number: ph})
	}
	got, err := e.svc.Create(context.Background(), e.co.Admin, in, e.meta)
	if err != nil {
		e.t.Fatalf("Create(%q): %v", name, err)
	}
	return got
}

func phoneProbe(phones ...string) party.DuplicateProbe { return party.DuplicateProbe{Phones: phones} }

// wantMatches checks the names of the visible matches, in order, and the hidden count.
func wantMatches(t *testing.T, what string, got party.Duplicates, hidden int, want ...string) {
	t.Helper()
	gotNames := []string{}
	for _, m := range got.Matches {
		gotNames = append(gotNames, m.Party.Name)
	}
	if want == nil {
		want = []string{}
	}
	equal(t, what+" matches", gotNames, want)
	equal(t, what+" hidden", got.HiddenMatchCount, hidden)
}

// T-003-B501 (Historia 1.3, 003/DD-9, INV-12): the phone is compared by its key of the last eight digits, whatever the prefix.
func TestPossibleDuplicatesByPhoneIgnoresPrefix(t *testing.T) {
	e := newEnv(t)
	stored := e.create("Cargado", []string{"+54 9 11 4567-8901"}, "", party.RoleCustomer)
	e.create("Otro", []string{"11 4567-1111"}, "", party.RoleCustomer)
	got := e.duplicates(e.co.Admin, phoneProbe("011 15 4567-8901"))
	wantMatches(t, "prefix", got, 0, "Cargado")
	m := got.Matches[0]
	equal(t, "matched on", m.MatchedOn, []party.MatchField{party.MatchPhone})
	if m.Party.ID != stored.ID || m.Party.PrimaryPhone == nil || m.Party.PrimaryPhone.Number != "+54 9 11 4567-8901" ||
		len(m.Party.Roles) != 1 || m.Party.Roles[0] != party.RoleCustomer || m.Party.Archived {
		t.Fatalf("summary %+v", m.Party)
	}
}

// T-003-B501 (003/DD-9, INV-12): a number of six or seven digits is compared whole, not by its last eight.
func TestPossibleDuplicatesShortPhonesCompareWhole(t *testing.T) {
	e := newEnv(t)
	e.create("Seis", []string{"123456"}, "", party.RoleCustomer)
	e.create("Ocho", []string{"98123456"}, "", party.RoleCustomer)
	e.create("Siete", []string{"4567890"}, "", party.RoleCustomer)
	e.create("Siete con más", []string{"+4567890"}, "", party.RoleCustomer)
	e.create("Nueve", []string{"11 4567890"}, "", party.RoleCustomer)
	wantMatches(t, "six digits", e.duplicates(e.co.Admin, phoneProbe("123-456")), 0, "Seis")
	wantMatches(t, "seven digits", e.duplicates(e.co.Admin, phoneProbe("456-7890")), 0, "Siete", "Siete con más")
	// The eight digits that end in the six are another number: the key of the long one is "98123456".
	wantMatches(t, "eight digits", e.duplicates(e.co.Admin, phoneProbe("98123456")), 0, "Ocho")
	// Nine digits whose key is "14567890" do not match the seven-digit "4567890".
	wantMatches(t, "nine digits", e.duplicates(e.co.Admin, phoneProbe("11 4567890")), 0, "Nueve")
	wantMatches(t, "seven digits against nine", e.duplicates(e.co.Admin, phoneProbe("4567890")), 0, "Siete", "Siete con más")
}

// T-003-B501 (003/DD-9, R-5): different numbers that end the same match: it is the accepted false positive of the notice.
func TestPossibleDuplicatesDifferentNumbersWithTheSameEnding(t *testing.T) {
	e := newEnv(t)
	e.create("Estadounidense", []string{"+1 212 555 0199"}, "", party.RoleCustomer)
	got := e.duplicates(e.co.Admin, phoneProbe("+44 20 2555 0199"))
	wantMatches(t, "same ending", got, 0, "Estadounidense")
	equal(t, "matched on", got.Matches[0].MatchedOn, []party.MatchField{party.MatchPhone})
}

// T-003-B501 (003/DD-9, INV-5): the email is compared without distinguishing case.
func TestPossibleDuplicatesByEmailIgnoresCase(t *testing.T) {
	e := newEnv(t)
	e.create("Juan", nil, "juan@example.test", party.RoleCustomer)
	got := e.duplicates(e.co.Admin, party.DuplicateProbe{Email: ptr("JUAN@example.test")})
	wantMatches(t, "email", got, 0, "Juan")
	equal(t, "matched on", got.Matches[0].MatchedOn, []party.MatchField{party.MatchEmail})
}

// T-003-B501 (003/DD-9, INV-12): a DNI is found inside a CUIT, and a CUIT in a DNI, by the document key.
func TestPossibleDuplicatesByDocument(t *testing.T) {
	e := newEnv(t)
	e.createWithTaxID("Con CUIT", "20123456786", "11 4567-0001")
	e.createWithTaxID("Con DNI corto", "1234567", "11 4567-0002")
	got := e.duplicates(e.co.Admin, party.DuplicateProbe{TaxID: ptr("12.345.678")})
	wantMatches(t, "dni against cuit", got, 0, "Con CUIT")
	equal(t, "matched on", got.Matches[0].MatchedOn, []party.MatchField{party.MatchTaxID})
	// A seven-digit DNI has a leading zero in its key.
	wantMatches(t, "short dni", e.duplicates(e.co.Admin, party.DuplicateProbe{TaxID: ptr("1.234.567")}), 0, "Con DNI corto")
	wantMatches(t, "cuit against cuit", e.duplicates(e.co.Admin, party.DuplicateProbe{TaxID: ptr("20-12345678-6")}), 0, "Con CUIT")
}

// T-003-B501 (003/DD-9): a party that coincides on several criteria is one match that says all of them, in order.
func TestPossibleDuplicatesOneMatchForSeveralCriteria(t *testing.T) {
	e := newEnv(t)
	in := party.NewParty{Name: "Completo", TaxID: ptr("20123456786"), Email: ptr("completo@example.test"),
		Phones: []party.PhoneInput{{Number: "11 4567-8901"}}, Roles: []party.Role{party.RoleCustomer}}
	if _, err := e.svc.Create(context.Background(), e.co.Admin, in, e.meta); err != nil {
		t.Fatal(err)
	}
	probe := party.DuplicateProbe{Phones: []string{"4567-8901"}, Email: ptr("Completo@example.test"), TaxID: ptr("12345678")}
	got := e.duplicates(e.co.Admin, probe)
	wantMatches(t, "all", got, 0, "Completo")
	equal(t, "matched on", got.Matches[0].MatchedOn, []party.MatchField{party.MatchPhone, party.MatchEmail, party.MatchTaxID})
	probe.Phones = nil
	equal(t, "email and document", e.duplicates(e.co.Admin, probe).Matches[0].MatchedOn, []party.MatchField{party.MatchEmail, party.MatchTaxID})
}

// T-003-B501 (003/DD-9): a value that cannot be normalized does not match and is not an error.
func TestPossibleDuplicatesUnusableValuesMatchNothing(t *testing.T) {
	e := newEnv(t)
	e.createWithTaxID("Existente", "1234567", "114507")
	in := party.NewParty{Name: "Con correo", Email: ptr("juan@example.test"), Roles: []party.Role{party.RoleCustomer}}
	if _, err := e.svc.Create(context.Background(), e.co.Admin, in, e.meta); err != nil {
		t.Fatal(err)
	}
	e.create("Corto", []string{"456789"}, "", party.RoleCustomer)
	for name, probe := range map[string]party.DuplicateProbe{
		"four digits":      phoneProbe("4567"),
		"five digits":      phoneProbe("12345"),
		"letter in number": phoneProbe("11-45O7"),
		"sixteen digits":   phoneProbe("1234567890123456"),
		"short document":   {TaxID: ptr("123")},
		"incomplete email": {Email: ptr("juan@")},
		"blank values":     {Phones: []string{"", "   "}, Email: ptr("  "), TaxID: ptr("")},
	} {
		wantMatches(t, name, e.duplicates(e.co.Admin, probe), 0)
	}
	// A bad value does not spoil the good ones next to it.
	wantMatches(t, "mixed", e.duplicates(e.co.Admin, phoneProbe("11-45O7", "456 789")), 0, "Corto")
}

// T-003-B501 (003/DD-9): no criteria is an empty list, and the count of hidden matches is zero.
func TestPossibleDuplicatesWithoutCriteria(t *testing.T) {
	e := newEnv(t)
	e.create("Alguien", []string{"11 4567-8901"}, "alguien@example.test", party.RoleCustomer)
	wantMatches(t, "zero probe", e.duplicates(e.co.Admin, party.DuplicateProbe{}), 0)
	wantMatches(t, "empty lists", e.duplicates(e.co.Admin, party.DuplicateProbe{Phones: []string{}}), 0)
}

// T-003-B501 (003/DD-9): the party being edited is not its own duplicate; another that shares the number still is.
func TestPossibleDuplicatesExcludesTheParty(t *testing.T) {
	e := newEnv(t)
	editing := e.create("Editando", []string{"11 4567-8901"}, "", party.RoleCustomer)
	other := e.create("Otro", []string{"11 4567-8901"}, "", party.RoleCustomer)
	probe := phoneProbe("11 4567-8901")
	wantMatches(t, "no exclusion", e.duplicates(e.co.Admin, probe), 0, "Editando", "Otro")
	probe.Exclude = &editing.ID
	wantMatches(t, "excluded", e.duplicates(e.co.Admin, probe), 0, "Otro")
	probe.Exclude = &other.ID
	wantMatches(t, "other excluded", e.duplicates(e.co.Admin, probe), 0, "Editando")
	wantMatches(t, "unknown id", e.duplicates(e.co.Admin, party.DuplicateProbe{Phones: probe.Phones, Exclude: ptr(uuid.New())}), 0, "Editando", "Otro")
	// Excluding the only party that coincides leaves nothing, and nothing hidden either.
	only := e.create("Único", []string{"11 5555-0000"}, "", party.RoleCustomer)
	wantMatches(t, "only", e.duplicates(e.co.Admin, party.DuplicateProbe{Phones: []string{"11 5555-0000"}, Exclude: &only.ID}), 0)
}

// T-003-B501 (003/DD-9, P-5): an archived party is a duplicate too, and says so.
func TestPossibleDuplicatesIncludesArchived(t *testing.T) {
	e := newEnv(t)
	p := e.create("Archivado", []string{"11 4567-8901"}, "", party.RoleCustomer)
	archiveBySQL(t, e.co.ID, p.ID, e.clk.Now())
	got := e.duplicates(e.co.Admin, phoneProbe("11 4567-8901"))
	wantMatches(t, "archived", got, 0, "Archivado")
	if !got.Matches[0].Party.Archived {
		t.Fatalf("archived party reported as active: %+v", got.Matches[0].Party)
	}
}

// T-003-B501 (003/INV-6, DD-9, P-5): the operator sees the customer and the supplier and only counts the employee; the
// administrator sees the three. A party with a visible and a hidden role is visible, and shows only the visible one.
func TestPossibleDuplicatesRespectVisibility(t *testing.T) {
	e := newEnv(t)
	e.create("Cliente", []string{"11 4567-8901"}, "", party.RoleCustomer)
	e.create("Proveedor", []string{"11 4567-8901"}, "", party.RoleSupplier)
	e.create("Empleado", []string{"11 4567-8901"}, "", party.RoleEmployee)
	probe := phoneProbe("11 4567-8901")
	wantMatches(t, "operator", e.duplicates(e.co.Operator, probe), 1, "Cliente", "Proveedor")
	wantMatches(t, "admin", e.duplicates(e.co.Admin, probe), 0, "Cliente", "Empleado", "Proveedor")
	e.create("Mixto", []string{"11 4567-8901"}, "", party.RoleSupplier, party.RoleEmployee)
	got := e.duplicates(e.co.Operator, probe)
	wantMatches(t, "operator with a mixed party", got, 1, "Cliente", "Mixto", "Proveedor")
	equal(t, "roles shown to the operator", got.Matches[1].Party.Roles, []party.Role{party.RoleSupplier})
	// The same rule when the match is by email or document.
	partner := party.NewParty{Name: "Socio", TaxID: ptr("30712345671"), Phones: []party.PhoneInput{{Number: "11 4567-0002"}}, Roles: []party.Role{party.RolePartner}}
	if _, err := e.svc.Create(context.Background(), e.co.Admin, partner, e.meta); err != nil {
		t.Fatal(err)
	}
	wantMatches(t, "hidden by document", e.duplicates(e.co.Operator, party.DuplicateProbe{TaxID: ptr("71234567")}), 1)
}

// T-003-B501 (003/DD-9): the hidden count is of parties, whatever the number of criteria that found each one.
func TestPossibleDuplicatesCountHiddenPartiesOnce(t *testing.T) {
	e := newEnv(t)
	in := party.NewParty{Name: "Empleado", Email: ptr("emp@example.test"), Phones: []party.PhoneInput{{Number: "11 4567-8901"}},
		Roles: []party.Role{party.RoleEmployee}}
	if _, err := e.svc.Create(context.Background(), e.co.Admin, in, e.meta); err != nil {
		t.Fatal(err)
	}
	probe := party.DuplicateProbe{Phones: []string{"11 4567-8901"}, Email: ptr("emp@example.test")}
	wantMatches(t, "operator", e.duplicates(e.co.Operator, probe), 1)
}

// T-003-B501 (003/DD-9): at most ten visible matches, in alphabetical order, whatever the order they were created in; the
// ones that do not fit are not counted as hidden.
func TestPossibleDuplicatesAreTenInAlphabeticalOrder(t *testing.T) {
	e := newEnv(t)
	for i := 12; i >= 1; i-- {
		e.create(fmt.Sprintf("Cliente %02d", i), []string{"11 4567-8901"}, "", party.RoleCustomer)
	}
	want := []string{}
	for i := 1; i <= 10; i++ {
		want = append(want, fmt.Sprintf("Cliente %02d", i))
	}
	wantMatches(t, "twelve", e.duplicates(e.co.Admin, phoneProbe("11 4567-8901")), 0, want...)
}

// T-003-B501 (003/INV-12 de 001, DD-9): a party of another company with the same phone, email or document never
// appears and is never counted.
func TestPossibleDuplicatesNeverCrossCompanies(t *testing.T) {
	e := newEnv(t)
	other := newCompany(t)
	in := party.NewParty{Name: "Ajeno", TaxID: ptr("20123456786"), Email: ptr("juan@example.test"),
		Phones: []party.PhoneInput{{Number: "11 4567-8901"}}, Roles: []party.Role{party.RoleCustomer}}
	if _, err := e.svc.Create(context.Background(), other.Admin, in, e.meta); err != nil {
		t.Fatal(err)
	}
	probe := party.DuplicateProbe{Phones: []string{"11 4567-8901"}, Email: ptr("juan@example.test"), TaxID: ptr("12345678")}
	wantMatches(t, "before", e.duplicates(e.co.Admin, probe), 0)
	wantMatches(t, "before, hidden", e.duplicates(e.co.Operator, probe), 0)
	e.create("Propio", []string{"11 4567-8901"}, "", party.RoleCustomer)
	wantMatches(t, "after", e.duplicates(e.co.Admin, probe), 0, "Propio")
	wantMatches(t, "of the other company", e.duplicates(other.Admin, probe), 0, "Ajeno")
}

// T-003-B501 (003/DD-9): up to five phones are compared, each against all the stored ones.
func TestPossibleDuplicatesComparesFivePhones(t *testing.T) {
	e := newEnv(t)
	probe := party.DuplicateProbe{}
	for i := 1; i <= 5; i++ {
		number := fmt.Sprintf("11 4567-000%d", i)
		e.create(fmt.Sprintf("Tercero %d", i), []string{number}, "", party.RoleCustomer)
		probe.Phones = append(probe.Phones, number)
	}
	wantMatches(t, "five", e.duplicates(e.co.Admin, probe), 0, "Tercero 1", "Tercero 2", "Tercero 3", "Tercero 4", "Tercero 5")
	probe.Phones = []string{"1", "2", "3", "4", "11 4567-0005"}
	wantMatches(t, "the fifth only", e.duplicates(e.co.Admin, probe), 0, "Tercero 5")
}

// T-003-B501 (003/DD-21): it is a query: it leaves no audit row and no change in the party tables.
func TestPossibleDuplicatesWritesNothing(t *testing.T) {
	e := newEnv(t)
	e.create("Existente", []string{"11 4567-8901"}, "existente@example.test", party.RoleCustomer)
	e.assertNothingChanged(func() {
		got := e.duplicates(e.co.Admin, party.DuplicateProbe{Phones: []string{"11 4567-8901"}, Email: ptr("existente@example.test")})
		wantMatches(t, "found", got, 0, "Existente")
	})
}
