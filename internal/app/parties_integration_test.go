//go:build integration

package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
)

// partiesAPI is stagesAPI over a router that has the real party service: it also checks every response against the
// contract and Cache-Control: no-store (isolationRequest and do).
type partiesAPI struct{ *stagesAPI }

func newPartiesAPI(t *testing.T) *partiesAPI { return newPartiesAPIWithLogger(t, nil) }

func newPartiesAPIWithLogger(t *testing.T, logger *slog.Logger) *partiesAPI {
	t.Helper()
	f := e2e.New(t, pgtest.AppPool(t))
	if logger == nil {
		logger = f.Logger
	}
	root := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, logger, nil, nil),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()},
		app.NewCommonMiddleware(logger, true, nil))
	return &partiesAPI{&stagesAPI{t: t, f: f, h: root}}
}

// createPartyAs creates a customer with one phone in a company of the scenario, as its administrator, through the
// service, and returns it.
func createPartyAs(t *testing.T, f *e2e.Scenario, c e2e.Company, name, phone string, roles ...party.Role) party.Party {
	t.Helper()
	if len(roles) == 0 {
		roles = []party.Role{party.RoleCustomer}
	}
	got, err := f.Parties.Create(context.Background(), c.Users["admin"].Principal,
		party.NewParty{Name: name, Phones: []party.PhoneInput{{Number: phone}}, Roles: roles}, party.RequestMeta{})
	if err != nil {
		t.Fatalf("create party %q: %v", name, err)
	}
	return got
}

type phoneBody struct {
	Number         string  `json:"number"`
	Label          *string `json:"label"`
	WhatsAppNumber *string `json:"whatsapp_number"`
}

type partyBody struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Kind      string      `json:"kind"`
	TaxID     *string     `json:"tax_id"`
	Phones    []phoneBody `json:"phones"`
	Email     *string     `json:"email"`
	Address   *string     `json:"address"`
	Notes     *string     `json:"notes"`
	Roles     []roleBody  `json:"roles"`
	Archived  bool        `json:"archived"`
	CreatedAt string      `json:"created_at"`
	UpdatedAt string      `json:"updated_at"`
}

type roleBody struct {
	Role         string          `json:"role"`
	ReferencePay json.RawMessage `json:"reference_pay"`
}

type summaryBody struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Roles        []string   `json:"roles"`
	PrimaryPhone *phoneBody `json:"primary_phone"`
	Email        *string    `json:"email"`
	Archived     bool       `json:"archived"`
}

func decodeParty(t *testing.T, rec *httptest.ResponseRecorder) partyBody {
	t.Helper()
	var p partyBody
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func (a *partiesAPI) parties(who, query string) (items []summaryBody, hasMore bool) {
	a.t.Helper()
	var out struct {
		Items   []summaryBody `json:"items"`
		HasMore bool          `json:"has_more"`
	}
	if err := json.Unmarshal(a.do(who, "GET", "/api/v1/parties"+query, "", "", 200).Body.Bytes(), &out); err != nil {
		a.t.Fatal(err)
	}
	return out.Items, out.HasMore
}

func summaryNames(items []summaryBody) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Name
	}
	return out
}

// T-003-B403 (Historia 1, 003/DD-5, DD-7, DD-12, FR-007 de 001): the four operations walk the independent test of the phase
// and every response matches the contract: an operator creates a customer with one phone, finds it by name and by the
// end of its number, and edits it.
func TestPartiesHTTPScenario(t *testing.T) {
	a := newPartiesAPI(t)
	created := a.json("operator", "POST", "/api/v1/parties", `{"name":"  Juan Pérez ","phones":[{"number":"11 4567-8901","label":"Celular"}],"roles":["customer"]}`, 201)
	p := decodeParty(t, created)
	if p.ID == "" || p.Name != "Juan Pérez" || p.Kind != "person" || p.Archived || p.Email != nil || p.TaxID != nil || p.Address != nil || p.Notes != nil || p.CreatedAt == "" || p.UpdatedAt != p.CreatedAt {
		t.Fatalf("created %+v", p)
	}
	if len(p.Phones) != 1 || p.Phones[0].Number != "11 4567-8901" || p.Phones[0].Label == nil || *p.Phones[0].Label != "Celular" ||
		p.Phones[0].WhatsAppNumber == nil || *p.Phones[0].WhatsAppNumber != "5491145678901" {
		t.Fatalf("phones %+v", p.Phones)
	}
	if len(p.Roles) != 1 || p.Roles[0].Role != "customer" || p.Roles[0].ReferencePay != nil {
		t.Fatalf("roles %+v", p.Roles)
	}
	for _, who := range []string{"admin", "operator"} {
		for _, query := range []string{"", "?q=perez", "?q=PÉREZ", "?q=8901", "?q=4567-8901"} {
			items, more := a.parties(who, query)
			if more || len(items) != 1 || items[0].ID != p.ID || items[0].Name != "Juan Pérez" || items[0].PrimaryPhone == nil ||
				items[0].PrimaryPhone.Number != "11 4567-8901" || !slices.Equal(items[0].Roles, []string{"customer"}) {
				t.Fatalf("%s %q sees %+v (more=%v)", who, query, items, more)
			}
		}
		if got := decodeParty(t, a.do(who, "GET", "/api/v1/parties/"+p.ID, "", "", 200)); !reflect.DeepEqual(got, p) {
			t.Fatalf("%s gets %+v, want %+v", who, got, p)
		}
	}
	if items, _ := a.parties("operator", "?q=nadie"); len(items) != 0 {
		t.Fatalf("a term that matches nothing found %+v", items)
	}
	// PATCH adds an email; the rest stays.
	patched := decodeParty(t, a.json("operator", "PATCH", "/api/v1/parties/"+p.ID, `{"email":"Juan@Example.TEST"}`, 200))
	want := p
	want.Email = ptrTo("juan@example.test")
	want.UpdatedAt = patched.UpdatedAt
	if !reflect.DeepEqual(patched, want) || patched.UpdatedAt <= p.UpdatedAt {
		t.Fatalf("patched %+v, want %+v after %s", patched, want, p.UpdatedAt)
	}
	if items, _ := a.parties("admin", "?q=example.test"); len(items) != 1 || items[0].Email == nil || *items[0].Email != "juan@example.test" {
		t.Fatalf("found by email: %+v", items)
	}
	// The same PATCH again changes nothing, updated_at included.
	if again := decodeParty(t, a.json("operator", "PATCH", "/api/v1/parties/"+p.ID, `{"email":"juan@example.test","name":"Juan Pérez"}`, 200)); !reflect.DeepEqual(again, patched) {
		t.Fatalf("no-op PATCH changed the party: %+v != %+v", again, patched)
	}
	// null clears the email; an empty phone list is then a 422, since the party would have no contact.
	cleared := a.json("operator", "PATCH", "/api/v1/parties/"+p.ID, `{"email":null}`, 200)
	if !strings.Contains(cleared.Body.String(), `"email":null`) {
		t.Fatalf("%s", cleared.Body.String())
	}
	if got := problemCode(t, a.json("operator", "PATCH", "/api/v1/parties/"+p.ID, `{"phones":[]}`, 422)); got != "validation_failed:phones/required" {
		t.Fatalf("problem=%s", got)
	}
}

func ptrTo[T any](v T) *T { return &v }

// T-003-B403 (Historia 1, P-1, 003/DD-5, DD-7, DD-10): what a valid creation answers, as an operator and as an administrator.
func TestPartiesHTTPCreate(t *testing.T) {
	a := newPartiesAPI(t)
	for _, tc := range []struct {
		name, who, body string
		check           func(t *testing.T, got partyBody, raw string)
	}{
		{"minimum accepted phones (DD-7)", "operator", `{"name":"Mínimos","phones":[{"number":"+123456"},{"number":"123456"},{"number":"+12345678"}],"roles":["customer"]}`,
			func(t *testing.T, got partyBody, raw string) {
				// 6 digits never give a wa.me number; 8 digits with "+" do. The response also validates against the contract.
				var wa []*string
				for _, ph := range got.Phones {
					wa = append(wa, ph.WhatsAppNumber)
				}
				if len(wa) != 3 || wa[0] != nil || wa[1] != nil || wa[2] == nil || *wa[2] != "12345678" || !strings.Contains(raw, `"whatsapp_number":null`) {
					t.Fatalf("%s", raw)
				}
			}},
		{"supplier as an operator (P-1)", "operator", `{"name":"Proveedor","phones":[{"number":"11 4567-0001"}],"roles":["supplier"]}`,
			func(t *testing.T, got partyBody, raw string) {
				if len(got.Roles) != 1 || got.Roles[0].Role != "supplier" {
					t.Fatalf("%s", raw)
				}
			}},
		{"two international numbers with the same last eight digits", "operator", `{"name":"Dos países","phones":[{"number":"+1 212 555 0199"},{"number":"+44 20 2555 0199"}],"roles":["customer"]}`,
			func(t *testing.T, got partyBody, raw string) {
				if len(got.Phones) != 2 {
					t.Fatalf("%s", raw)
				}
			}},
		{"email only, company, all optional fields", "operator", `{"name":"Aberturas SA","kind":"company","tax_id":"30-12345678-0","email":" Info@Example.Test ","address":"Calle 1","notes":"nota","roles":["customer","supplier"]}`,
			func(t *testing.T, got partyBody, raw string) {
				if got.Kind != "company" || got.TaxID == nil || *got.TaxID != "30123456780" || got.Email == nil || *got.Email != "info@example.test" ||
					len(got.Phones) != 0 || !strings.Contains(raw, `"phones":[]`) || got.Address == nil || got.Notes == nil || len(got.Roles) != 2 {
					t.Fatalf("%s", raw)
				}
			}},
		{"administrator with the reference pay of an employee", "admin", `{"name":"Empleado","phones":[{"number":"11 4567-0002"}],"roles":["employee","customer"],"employee_reference_pay":{"amount":{"amount_cents":250000,"currency":"ARS"},"period":"month"}}`,
			func(t *testing.T, got partyBody, raw string) {
				if len(got.Roles) != 2 || got.Roles[0].Role != "customer" || got.Roles[0].ReferencePay != nil || got.Roles[1].Role != "employee" ||
					!strings.Contains(string(got.Roles[1].ReferencePay), `"amount_cents":250000`) {
					t.Fatalf("%s", raw)
				}
			}},
		{"administrator with an employee without reference pay", "admin", `{"name":"Empleado 2","phones":[{"number":"11 4567-0003"}],"roles":["employee"]}`,
			func(t *testing.T, got partyBody, raw string) {
				if !strings.Contains(raw, `"reference_pay":null`) {
					t.Fatalf("%s", raw)
				}
			}},
		{"largest amount", "admin", `{"name":"Mucho","phones":[{"number":"11 4567-0004"}],"roles":["employee"],"employee_reference_pay":{"amount":{"amount_cents":9007199254740991,"currency":"USD"},"period":"hour"}}`,
			func(t *testing.T, got partyBody, raw string) {
				if !strings.Contains(raw, `"amount_cents":9007199254740991`) {
					t.Fatalf("%s", raw)
				}
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := a.json(tc.who, "POST", "/api/v1/parties", tc.body, 201)
			tc.check(t, decodeParty(t, rec), rec.Body.String())
		})
	}
}

// T-003-B403 (003/DD-5, DD-10, INV-11): an operator that asks for a role it cannot give gets a 403 before the fields
// are validated, and nothing is written.
func TestPartiesHTTPCreateForbiddenRoleIsDecidedFirst(t *testing.T) {
	a := newPartiesAPI(t)
	before := a.f.Snapshot(t, a.f.A.ID)
	for _, body := range []string{
		`{"name":"","roles":["employee"]}`,
		`{"name":"A","phones":[{"number":"11 4567-8901"}],"roles":["partner"]}`,
		`{"name":"A","phones":[{"number":"11 4567-8901"}],"roles":["customer","employee"],"employee_reference_pay":{"amount":{"amount_cents":1,"currency":"ARS"},"period":"day"}}`,
	} {
		if got := problemCode(t, a.json("operator", "POST", "/api/v1/parties", body, 403)); got != "forbidden" {
			t.Fatalf("%s: code=%s", body, got)
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-003-B403 (003/DD-10, DD-12, plan 9.1): the exact field and code of each invalid creation.
// T-003-B403 (003/DD-7, decision 2026-12-08, contract 0.1.2): a slash inside a phone is phones.0.number/invalid_format.
func TestPartiesHTTPCreateValidation(t *testing.T) {
	a := newPartiesAPI(t)
	phone := `"phones":[{"number":"11 4567-8901"}]`
	for _, tc := range []struct{ name, body, code string }{
		{"empty name", `{"name":"",` + phone + `,"roles":["customer"]}`, "validation_failed:name/required"},
		{"kind other", `{"name":"A","kind":"other",` + phone + `,"roles":["customer"]}`, "validation_failed:kind/invalid_value"},
		{"no roles", `{"name":"A",` + phone + `,"roles":[]}`, "validation_failed:roles/required"},
		{"unknown role", `{"name":"A",` + phone + `,"roles":["customer","owner"]}`, "validation_failed:roles.1/invalid_value"},
		{"repeated role", `{"name":"A",` + phone + `,"roles":["customer","customer"]}`, "validation_failed:roles.1/invalid_value"},
		{"same exact phone twice", `{"name":"A","phones":[{"number":"11 4567-8901"},{"number":"(11) 4567 8901"}],"roles":["customer"]}`, "validation_failed:phones.1.number/invalid_value"},
		{"six phones", `{"name":"A","phones":[{"number":"11 4567-0001"},{"number":"11 4567-0002"},{"number":"11 4567-0003"},{"number":"11 4567-0004"},{"number":"11 4567-0005"},{"number":"11 4567-0006"}],"roles":["customer"]}`, "validation_failed:phones/too_long"},
		{"slash inside a phone", `{"name":"A","phones":[{"number":"11/4567-8901"}],"roles":["customer"]}`, "validation_failed:phones.0.number/invalid_format"},
		{"tab inside a phone", `{"name":"A","phones":[{"number":"11\t4567-8901"}],"roles":["customer"]}`, "validation_failed:phones.0.number/invalid_format"},
		{"no contact", `{"name":"A","roles":["customer"]}`, "validation_failed:phones/required"},
		{"short phone", `{"name":"A","phones":[{"number":"12345"}],"roles":["customer"]}`, "validation_failed:phones.0.number/invalid_format"},
		{"bad tax id", `{"name":"A",` + phone + `,"tax_id":"123","roles":["customer"]}`, "validation_failed:tax_id/invalid_format"},
		{"bad email", `{"name":"A",` + phone + `,"email":"sin-arroba","roles":["customer"]}`, "validation_failed:email/invalid_format"},
		{"pay without employee", `{"name":"A",` + phone + `,"roles":["customer"],"employee_reference_pay":{"amount":{"amount_cents":1,"currency":"ARS"},"period":"day"}}`, "validation_failed:employee_reference_pay/invalid_value"},
		{"negative amount", `{"name":"A",` + phone + `,"roles":["employee"],"employee_reference_pay":{"amount":{"amount_cents":-1,"currency":"ARS"},"period":"day"}}`, "validation_failed:employee_reference_pay.amount.amount_cents/invalid_value"},
		{"amount beyond int64", `{"name":"A",` + phone + `,"roles":["employee"],"employee_reference_pay":{"amount":{"amount_cents":99999999999999999999,"currency":"ARS"},"period":"day"}}`, "validation_failed:employee_reference_pay.amount.amount_cents/invalid_value"},
		{"pay without amount", `{"name":"A",` + phone + `,"roles":["employee"],"employee_reference_pay":{"period":"day"}}`, "validation_failed:employee_reference_pay.amount/required"},
		{"amount without cents", `{"name":"A",` + phone + `,"roles":["employee"],"employee_reference_pay":{"amount":{"currency":"ARS"},"period":"day"}}`, "validation_failed:employee_reference_pay.amount.amount_cents/required"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := a.f.Snapshot(t, a.f.A.ID)
			rec := a.json("admin", "POST", "/api/v1/parties", tc.body, 422)
			if got := problemCode(t, rec); got != tc.code {
				t.Fatalf("problem=%s, want %s", rec.Body.String(), tc.code)
			}
			assertUnchanged(t, a.f, a.f.A.ID, before)
		})
	}
}

// T-003-B403 (plan 9.1, 003/DD-12): a body the contract does not admit is a 400 and nothing is written: unknown field,
// null where there is none, a role list that is not a list, an amount that is not an integer.
func TestPartiesHTTPCreateMalformed(t *testing.T) {
	a := newPartiesAPI(t)
	before := a.f.Snapshot(t, a.f.A.ID)
	for _, body := range []string{
		`{"name":"A","phones":[{"number":"11 4567-8901"}],"roles":["customer"],"extra":1}`,
		`{"name":null,"phones":[{"number":"11 4567-8901"}],"roles":["customer"]}`,
		`{"name":"A","phones":[{"number":"11 4567-8901"}],"roles":"customer"}`,
		`{"name":"A","phones":[{"number":"11 4567-8901"}],"roles":["employee"],"employee_reference_pay":{"amount":{"amount_cents":1.5,"currency":"ARS"},"period":"day"}}`,
		`{"name":"A","phones":[{"number":"11 4567-8901"}],"roles":["employee"],"employee_reference_pay":{"amount":{"amount_cents":1e3,"currency":"ARS"},"period":"day"}}`,
		`{"name":"A","name":"B","phones":[{"number":"11 4567-8901"}],"roles":["customer"]}`,
		`{"broken":`,
		`null`,
	} {
		if got := problemCode(t, a.json("admin", "POST", "/api/v1/parties", body, 400)); got != "malformed_request" {
			t.Fatalf("%s: code=%s", body, got)
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-003-B403 (003/DD-5, INV-12 de 001): own party, another company's party and a malformed id.
func TestPartiesHTTPGetOwnForeignAndMalformedID(t *testing.T) {
	a := newPartiesAPI(t)
	own := createPartyAs(t, a.f, a.f.A, "Propio", "11 4567-8901")
	foreign := createPartyAs(t, a.f, a.f.B, "Ajeno", "11 4567-8902")
	a.do("admin", "GET", "/api/v1/parties/"+own.ID.String(), "", "", 200)
	for _, id := range []string{foreign.ID.String(), uuid.NewString(), "no-uuid"} {
		rec := a.do("admin", "GET", "/api/v1/parties/"+id, "", "", 404)
		if got := problemCode(t, rec); got != "not_found" {
			t.Fatalf("%s: code=%s", id, got)
		}
		assertNoCompanyResponseData(t, rec, a.f.B, false)
	}
	a.do("", "GET", "/api/v1/parties/"+own.ID.String(), "", "", 401)
	a.do("", "GET", "/api/v1/parties", "", "", 401)
}

// T-003-B403 (plan 9.1, 003/DD-19): a query the contract does not admit is a 400.
func TestPartiesHTTPListQueryValidation(t *testing.T) {
	a := newPartiesAPI(t)
	for _, query := range []string{"?limit=0", "?limit=101", "?offset=-1", "?offset=10001", "?role=owner", "?include_archived=si", "?q=" + strings.Repeat("a", 101)} {
		if got := problemCode(t, a.do("admin", "GET", "/api/v1/parties"+query, "", "", 400)); got != "malformed_request" {
			t.Fatalf("%.40s: code=%s", query, got)
		}
	}
	// The limits themselves are valid, and a page says whether there is more.
	for i := range 3 {
		createPartyAs(t, a.f, a.f.A, "Cliente "+string(rune('A'+i)), "11 4567-000"+string(rune('1'+i)))
	}
	a.do("admin", "GET", "/api/v1/parties?limit=1&offset=0", "", "", 200)
	a.do("admin", "GET", "/api/v1/parties?limit=100&offset=10000", "", "", 200)
	a.do("admin", "GET", "/api/v1/parties?q="+strings.Repeat("a", 100), "", "", 200)
	items, more := a.parties("admin", "?limit=2")
	if len(items) != 2 || !more {
		t.Fatalf("first page %v more=%v", summaryNames(items), more)
	}
	items, more = a.parties("admin", "?limit=2&offset=2")
	if len(items) != 1 || more {
		t.Fatalf("second page %v more=%v", summaryNames(items), more)
	}
	items, _ = a.parties("admin", "?role=supplier")
	if len(items) != 0 {
		t.Fatalf("suppliers %v", summaryNames(items))
	}
}

// T-003-B403 (003/DD-7, decision 2026-12-08, contract 0.1.2): PATCH with a slash inside a phone is 422 phones.0.number/invalid_format and nothing changes.
func TestPartiesHTTPUpdateRejectsASlashInsideAPhone(t *testing.T) {
	a := newPartiesAPI(t)
	p := createPartyAs(t, a.f, a.f.A, "Editable con barra", "11 4567-8901")
	before := a.f.Snapshot(t, a.f.A.ID)
	body := `{"phones":[{"number":"11/4567-8901"}]}`
	if got := problemCode(t, a.json("admin", "PATCH", "/api/v1/parties/"+p.ID.String(), body, 422)); got != "validation_failed:phones.0.number/invalid_format" {
		t.Fatalf("code=%s", got)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-003-B403 (003/DD-18, plan 9.1): PATCH with nothing to change, or with a null where the contract has none, is a 400.
func TestPartiesHTTPUpdateMalformed(t *testing.T) {
	a := newPartiesAPI(t)
	p := createPartyAs(t, a.f, a.f.A, "Editable", "11 4567-8901")
	before := a.f.Snapshot(t, a.f.A.ID)
	for _, body := range []string{`{}`, `{"phones":null}`, `{"kind":null}`, `{"name":null}`, `{"roles":["customer"]}`, `[]`} {
		if got := problemCode(t, a.json("admin", "PATCH", "/api/v1/parties/"+p.ID.String(), body, 400)); got != "malformed_request" {
			t.Fatalf("%s: code=%s", body, got)
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-003-B403 (P-1, 003/DD-5): an operator edits a supplier and does not find an employee.
func TestPartiesHTTPUpdateAsOperatorFollowsVisibility(t *testing.T) {
	a := newPartiesAPI(t)
	supplier := createPartyAs(t, a.f, a.f.A, "Proveedor", "11 4567-0001", party.RoleSupplier)
	employee := createPartyAs(t, a.f, a.f.A, "Empleado", "11 4567-0002", party.RoleEmployee)
	both := createPartyAs(t, a.f, a.f.A, "Proveedor y empleado", "11 4567-0003", party.RoleSupplier, party.RoleEmployee)
	if got := decodeParty(t, a.json("operator", "PATCH", "/api/v1/parties/"+supplier.ID.String(), `{"notes":"llamar a la mañana"}`, 200)); got.Notes == nil {
		t.Fatalf("%+v", got)
	}
	before := a.f.Snapshot(t, a.f.A.ID)
	if got := problemCode(t, a.json("operator", "PATCH", "/api/v1/parties/"+employee.ID.String(), `{"notes":"x"}`, 404)); got != "not_found" {
		t.Fatalf("code=%s", got)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	// Through the supplier role, without showing the employee one.
	got := decodeParty(t, a.json("operator", "PATCH", "/api/v1/parties/"+both.ID.String(), `{"notes":"x"}`, 200))
	if len(got.Roles) != 1 || got.Roles[0].Role != "supplier" {
		t.Fatalf("roles %+v", got.Roles)
	}
	a.do("operator", "GET", "/api/v1/parties/"+employee.ID.String(), "", "", 404)
	a.do("admin", "GET", "/api/v1/parties/"+employee.ID.String(), "", "", 200)
	if items, _ := a.parties("operator", ""); !slices.Equal(summaryNames(items), []string{"Proveedor", "Proveedor y empleado"}) {
		t.Fatalf("operator lists %v", summaryNames(items))
	}
}

// T-003-B403 (DD-30 and DD-17 de 001): body limit, media type and cross-origin protection apply to the writes.
func TestPartiesHTTPTransportRules(t *testing.T) {
	a := newPartiesAPI(t)
	p := createPartyAs(t, a.f, a.f.A, "Transporte", "11 4567-8901")
	oversize := `{"name":"A","roles":["customer"],"notes":"` + strings.Repeat("x", 64*1024) + `"}`
	before := a.f.Snapshot(t, a.f.A.ID)
	for _, tc := range []struct{ method, path, body string }{
		{"POST", "/api/v1/parties", `{"name":"Nueva","phones":[{"number":"11 4567-8902"}],"roles":["customer"]}`},
		{"PATCH", "/api/v1/parties/" + p.ID.String(), `{"name":"Otra"}`},
	} {
		if got := problemCode(t, a.json("admin", tc.method, tc.path, oversize, 413)); got != "payload_too_large" {
			t.Fatalf("%s %s: code=%s", tc.method, tc.path, got)
		}
		if got := problemCode(t, a.do("admin", tc.method, tc.path, "", tc.body, 415)); got != "unsupported_media_type" {
			t.Fatalf("%s %s: code=%s", tc.method, tc.path, got)
		}
		if got := problemCode(t, a.do("admin", tc.method, tc.path, "text/plain", tc.body, 415)); got != "unsupported_media_type" {
			t.Fatalf("%s %s: code=%s", tc.method, tc.path, got)
		}
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.AddCookie(a.f.A.Users["admin"].Cookie)
		rec := httptest.NewRecorder()
		a.h.ServeHTTP(rec, req)
		if rec.Code != 403 || problemCode(t, rec) != "forbidden" {
			t.Fatalf("%s %s cross-origin: %d %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-003-B403 (003/INV-13, D-1 del plan): a request that carries personal data, or a search term, leaves no line with
// that data in the server's log: neither the creation (name, phone, email, document, address, notes), nor the search by
// term, nor the read, nor the edit, nor the rejections that echo nothing.
func TestPartiesHTTPLogsCarryNoPersonalData(t *testing.T) {
	var logs bytes.Buffer
	a := newPartiesAPIWithLogger(t, slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	canaries := []string{"Canario Apellido", "114567-8123", "11 4567-8123", "canario-mail@example.test", "20123456786", "Calle Canario 742", "nota-canario", "buscar-canario-d1"}
	created := a.json("operator", "POST", "/api/v1/parties", `{"name":"Canario Apellido","tax_id":"20123456786","phones":[{"number":"11 4567-8123"}],`+
		`"email":"canario-mail@example.test","address":"Calle Canario 742","notes":"nota-canario","roles":["customer"]}`, 201)
	id := decodeParty(t, created).ID
	a.do("operator", "GET", "/api/v1/parties?q=buscar-canario-d1", "", "", 200)
	a.do("operator", "GET", "/api/v1/parties?q=Canario%20Apellido", "", "", 200)
	a.do("operator", "GET", "/api/v1/parties?q=4567-8123", "", "", 200)
	a.do("operator", "GET", "/api/v1/parties/"+id, "", "", 200)
	a.json("operator", "PATCH", "/api/v1/parties/"+id, `{"notes":"nota-canario-2","phones":[{"number":"11 4567-8124"}]}`, 200)
	a.json("operator", "POST", "/api/v1/parties", `{"name":"Canario Apellido","phones":[{"number":"11\t4567-8123"}],"roles":["customer"]}`, 422)
	a.json("operator", "POST", "/api/v1/parties", `{"name":"Canario Apellido","roles":["employee"],"phones":[{"number":"11 4567-8123"}]}`, 403)
	a.do("operator", "GET", "/api/v1/parties?q=buscar-canario-d1&limit=0", "", "", 400)
	if !strings.Contains(logs.String(), `"route"`) {
		t.Fatalf("no request log line was captured: %q", logs.String())
	}
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		for _, canary := range append(canaries, "4567-8123", "canario") {
			if strings.Contains(strings.ToLower(line), strings.ToLower(canary)) {
				t.Fatalf("log line carries %q: %s", canary, line)
			}
		}
	}
}
