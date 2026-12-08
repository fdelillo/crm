//go:build integration

package party_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/party"
)

// T-003-B401 (Historia 1.2, 003/DD-19): without a term the list is in order of search_name, paged by limit and offset, and
// has_more says whether another page follows.
func TestListWithoutTermPages(t *testing.T) {
	e := newEnv(t)
	for i := 25; i >= 1; i-- { // created in reverse: the order must come from the query, not from the insertion
		e.create(fmt.Sprintf("Cliente %02d", i), []string{fmt.Sprintf("11 4567-%04d", i)}, "", party.RoleCustomer)
	}
	first := e.list(e.co.Admin, party.ListFilter{Limit: 20})
	if len(first.Items) != 20 || !first.HasMore || first.Items[0].Name != "Cliente 01" || first.Items[19].Name != "Cliente 20" {
		t.Fatalf("first page: %d items, has_more=%v, %v", len(first.Items), first.HasMore, names(first))
	}
	second := e.list(e.co.Admin, party.ListFilter{Limit: 20, Offset: 20})
	if len(second.Items) != 5 || second.HasMore || second.Items[0].Name != "Cliente 21" || second.Items[4].Name != "Cliente 25" {
		t.Fatalf("second page: %d items, has_more=%v, %v", len(second.Items), second.HasMore, names(second))
	}
	exact := e.list(e.co.Admin, party.ListFilter{Limit: 5, Offset: 20})
	if len(exact.Items) != 5 || exact.HasMore {
		t.Fatalf("last page of five: %d items, has_more=%v", len(exact.Items), exact.HasMore)
	}
}

// T-003-B401 (Historia 1.2): a row of the list carries what the agenda shows: id, kind, visible roles, primary phone, email, archived.
func TestListItemsCarryTheirSummary(t *testing.T) {
	e := newEnv(t)
	p := e.create("Con todo", []string{"11 4567-8901", "11 4567-8902"}, "todo@example.test", party.RoleCustomer, party.RoleSupplier)
	page := e.list(e.co.Operator, party.ListFilter{})
	if len(page.Items) != 1 {
		t.Fatalf("items %+v", page.Items)
	}
	got := page.Items[0]
	if got.ID != p.ID || got.Name != "Con todo" || got.Kind != party.KindPerson || got.Archived || got.Email == nil || *got.Email != "todo@example.test" ||
		got.PrimaryPhone == nil || got.PrimaryPhone.Number != "11 4567-8901" || got.PrimaryPhone.NormalizedNumber != "1145678901" {
		t.Fatalf("summary %+v", got)
	}
	equal(t, "roles", got.Roles, []party.Role{party.RoleCustomer, party.RoleSupplier})
	noPhone := e.create("Sin teléfono", nil, "sin@example.test", party.RoleCustomer)
	for _, it := range e.list(e.co.Admin, party.ListFilter{}).Items {
		if it.ID == noPhone.ID && it.PrimaryPhone != nil {
			t.Fatalf("a party without phones has a primary phone: %+v", it.PrimaryPhone)
		}
	}
}

func searchFixture(e *env) {
	e.create("Juan Pérez", []string{"11 4567-0001"}, "", party.RoleCustomer)
	e.create("Pereyra Hnos.", []string{"11 4567-0002"}, "", party.RoleCustomer)
	e.create("Ana Lopérez", []string{"11 4567-0003"}, "", party.RoleCustomer)
}

// T-003-B401 (P-6, 003/DD-6): a term is found in any part of the name; the names that start with it come first, the rest alphabetically.
func TestListSearchByNameContent(t *testing.T) {
	e := newEnv(t)
	searchFixture(e)
	// None starts with "perez" (alphabetical order) and "Pereyra" does not contain it.
	equal(t, "perez", names(e.list(e.co.Admin, party.ListFilter{Query: "perez"})), []string{"Ana Lopérez", "Juan Pérez"})
	// "Pereyra" starts with "per", so it goes first.
	equal(t, "per", names(e.list(e.co.Admin, party.ListFilter{Query: "per"})), []string{"Pereyra Hnos.", "Ana Lopérez", "Juan Pérez"})
	// Surrounding blanks are ignored; a term of only blanks is no term.
	equal(t, "padded", names(e.list(e.co.Admin, party.ListFilter{Query: "  perez  "})), []string{"Ana Lopérez", "Juan Pérez"})
	equal(t, "blank", len(e.list(e.co.Admin, party.ListFilter{Query: "   "}).Items), 3)
	// A page of the search keeps the order across pages.
	equal(t, "paged", names(e.list(e.co.Admin, party.ListFilter{Query: "per", Limit: 1, Offset: 1})), []string{"Ana Lopérez"})
	if page := e.list(e.co.Admin, party.ListFilter{Query: "per", Limit: 2}); !page.HasMore || len(page.Items) != 2 {
		t.Fatalf("search page: %v has_more=%v", names(page), page.HasMore)
	}
}

// T-003-B401 (P-6, 003/INV-15): case and accents do not matter in the term.
func TestListSearchIgnoresCaseAndAccents(t *testing.T) {
	e := newEnv(t)
	searchFixture(e)
	want := names(e.list(e.co.Admin, party.ListFilter{Query: "perez"}))
	for _, q := range []string{"PÉREZ", "Perez", "pérez", "PEREZ"} {
		if got := names(e.list(e.co.Admin, party.ListFilter{Query: q})); !slices.Equal(got, want) {
			t.Errorf("%q found %v, want %v", q, got, want)
		}
	}
}

// T-003-B401 (P-6, 003/INV-5): the email is found without accents and in any case, and the answer shows it as stored.
func TestListSearchFindsAnAccentedEmail(t *testing.T) {
	e := newEnv(t)
	e.create("Sin parecido", nil, "JOÃO@example.test", party.RoleCustomer)
	e.create("Otro", []string{"11 4567-0009"}, "", party.RoleCustomer)
	for _, q := range []string{"joao", "JOÃO", "joão"} {
		page := e.list(e.co.Admin, party.ListFilter{Query: q})
		if len(page.Items) != 1 || page.Items[0].Name != "Sin parecido" || page.Items[0].Email == nil || *page.Items[0].Email != "joão@example.test" {
			t.Errorf("%q found %+v", q, page.Items)
		}
	}
}

// T-003-B401 (P-6, 003/DD-6): a numeric term is looked up in the exact form of the phones, whatever the prefix.
func TestListSearchByPhoneDigits(t *testing.T) {
	e := newEnv(t)
	e.create("Local", []string{"11 4567-8901"}, "", party.RoleCustomer)
	e.create("Con prefijo", []string{"+54 9 11 4567-8901"}, "", party.RoleCustomer)
	e.create("Otro número", []string{"11 4567-1111"}, "", party.RoleCustomer)
	equal(t, "8901", names(e.list(e.co.Admin, party.ListFilter{Query: "8901"})), []string{"Con prefijo", "Local"})
	equal(t, "formatted", names(e.list(e.co.Admin, party.ListFilter{Query: "4567-8901"})), []string{"Con prefijo", "Local"})
	// Fewer than three digits is not a numeric term: it only looks in names and emails.
	equal(t, "two digits", len(e.list(e.co.Admin, party.ListFilter{Query: "89"}).Items), 0)
}

// T-003-B401 (P-6, 003/DD-6): the digits of a term also find the document, whatever separators the user types.
func TestListSearchByDocumentDigits(t *testing.T) {
	e := newEnv(t)
	in := party.NewParty{Name: "Con documento", TaxID: ptr("20123456786"), Phones: phoneInputs("11 4567-0001"), Roles: []party.Role{party.RoleCustomer}}
	if _, err := e.createAs(e.co.Admin, in); err != nil {
		t.Fatal(err)
	}
	e.create("Sin documento", []string{"11 4567-0002"}, "", party.RoleCustomer)
	equal(t, "12.345.678", names(e.list(e.co.Admin, party.ListFilter{Query: "12.345.678"})), []string{"Con documento"})
}

// T-003-B401 (P-6): a term that is part of an email domain finds the parties with an email there.
func TestListSearchByEmailDomain(t *testing.T) {
	e := newEnv(t)
	e.create("En el dominio", nil, "uno@example.test", party.RoleCustomer)
	e.create("Otro dominio", nil, "dos@example.net", party.RoleCustomer)
	e.create("Sin email", []string{"11 4567-0003"}, "", party.RoleCustomer)
	equal(t, "example.test", names(e.list(e.co.Admin, party.ListFilter{Query: "example.test"})), []string{"En el dominio"})
}

// T-003-B401 (003/INV-15): % and _ in a term are literal characters, not wildcards.
// Mutation: without EscapeLike, "%" matches every party and "_" every name.
func TestListSearchTreatsWildcardsAsLiterals(t *testing.T) {
	e := newEnv(t)
	e.create("50% Descuento", []string{"11 4567-0001"}, "", party.RoleCustomer)
	e.create("Aberturas", []string{"11 4567-0002"}, "", party.RoleCustomer)
	equal(t, "%", names(e.list(e.co.Admin, party.ListFilter{Query: "%"})), []string{"50% Descuento"})
	equal(t, "_", len(e.list(e.co.Admin, party.ListFilter{Query: "_"}).Items), 0)
	equal(t, `\`, len(e.list(e.co.Admin, party.ListFilter{Query: `\`}).Items), 0)
}

// T-003-B401 (003/INV-6, 003/DD-5): the operator lists only parties with a customer or supplier role, and sees only those roles;
// the administrator sees everything.
func TestListVisibilityOfAnOperator(t *testing.T) {
	e := newEnv(t)
	e.create("A cliente", []string{"11 4567-0001"}, "", party.RoleCustomer)
	e.create("B proveedor", []string{"11 4567-0002"}, "", party.RoleSupplier)
	e.create("C empleado", []string{"11 4567-0003"}, "", party.RoleEmployee)
	e.create("D socio", []string{"11 4567-0004"}, "", party.RolePartner)
	e.create("E cliente y empleado", []string{"11 4567-0005"}, "", party.RoleCustomer, party.RoleEmployee)

	operator := e.list(e.co.Operator, party.ListFilter{})
	equal(t, "operator", names(operator), []string{"A cliente", "B proveedor", "E cliente y empleado"})
	equal(t, "operator roles of E", operator.Items[2].Roles, []party.Role{party.RoleCustomer})
	admin := e.list(e.co.Admin, party.ListFilter{})
	equal(t, "admin", len(admin.Items), 5)
	equal(t, "admin roles of E", admin.Items[4].Roles, []party.Role{party.RoleCustomer, party.RoleEmployee})

	// A search does not reveal what the operator cannot see.
	equal(t, "operator search", len(e.list(e.co.Operator, party.ListFilter{Query: "empleado"}).Items), 1)
	equal(t, "operator search by phone", len(e.list(e.co.Operator, party.ListFilter{Query: "4567-0003"}).Items), 0)
	equal(t, "admin search by phone", len(e.list(e.co.Admin, party.ListFilter{Query: "4567-0003"}).Items), 1)

	// The role filter narrows the list; a role the user cannot see is an empty list, not an error.
	role := func(r party.Role) *party.Role { return &r }
	equal(t, "customers", names(e.list(e.co.Admin, party.ListFilter{Role: role(party.RoleCustomer)})), []string{"A cliente", "E cliente y empleado"})
	equal(t, "operator employees", len(e.list(e.co.Operator, party.ListFilter{Role: role(party.RoleEmployee)}).Items), 0)
	equal(t, "operator partners", len(e.list(e.co.Operator, party.ListFilter{Role: role(party.RolePartner)}).Items), 0)
	equal(t, "admin employees", names(e.list(e.co.Admin, party.ListFilter{Role: role(party.RoleEmployee)})), []string{"C empleado", "E cliente y empleado"})
}

// T-003-B401 (003/DD-3, 003/DD-19): archived parties are left out unless include_archived asks for them, and then say they are archived.
func TestListExcludesArchivedByDefault(t *testing.T) {
	e := newEnv(t)
	e.create("Activo", []string{"11 4567-0001"}, "", party.RoleCustomer)
	old := e.create("Archivado", []string{"11 4567-0002"}, "", party.RoleCustomer)
	archiveBySQL(t, e.co.ID, old.ID, e.clk.Now().Add(time.Minute))

	equal(t, "default", names(e.list(e.co.Admin, party.ListFilter{})), []string{"Activo"})
	equal(t, "searched", len(e.list(e.co.Admin, party.ListFilter{Query: "archivado"}).Items), 0)
	all := e.list(e.co.Admin, party.ListFilter{IncludeArchived: true})
	equal(t, "included", names(all), []string{"Activo", "Archivado"})
	equal(t, "archived flags", []bool{all.Items[0].Archived, all.Items[1].Archived}, []bool{false, true})
}

// T-003-B401 (SC-002 of 001, INV-12 of 001): another company's parties are never listed, even when they match.
func TestListNeverReturnsAnotherCompanysParties(t *testing.T) {
	e := newEnv(t)
	other := newEnv(t)
	own := e.create("Perez propio", []string{"11 4567-8901"}, "perez@example.test", party.RoleCustomer)
	other.create("Perez ajeno", []string{"11 4567-8901"}, "perez@example.test", party.RoleCustomer)
	for _, q := range []string{"", "perez", "8901", "example.test"} {
		page := e.list(e.co.Admin, party.ListFilter{Query: q})
		if len(page.Items) != 1 || page.Items[0].ID != own.ID {
			t.Errorf("%q listed %v", q, names(page))
		}
	}
}
