//go:build integration

package app_test

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/party"
	"github.com/google/uuid"
)

type historyPageBody struct {
	Items []struct {
		ID     string `json:"id"`
		Reason string `json:"reason"`
		From   *struct {
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"-"`
		FromCurrency    string `json:"from_currency"`
		ToCurrency      string `json:"to_currency"`
		ProjectRevision int64  `json:"project_revision"`
		Author          struct {
			Name string `json:"name"`
		} `json:"author"`
	} `json:"items"`
	HasMore bool `json:"has_more"`
}

func decodeProject(t *testing.T, rec *httptest.ResponseRecorder) projectResultBody {
	t.Helper()
	var out projectResultBody
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// newProjectOverHTTP creates a project through the API and returns it with its customer.
func newProjectOverHTTP(t *testing.T, a *projectsAPI, name string) (projectResultBody, party.Party) {
	t.Helper()
	customer := createPartyAs(t, a.f, a.f.A, "Ana Gómez "+name, "11 4567-8901")
	return decodeProject(t, a.json("admin", "POST", "/api/v1/projects", projectBody(customer.ID.String(), name), 201)), customer
}

// T-004-B202 (004/US-1.2, US-1.3, FR-002, FR-016, SC-003): the correction, the change of stage, both histories and the list that
// follows them, over HTTP, with every response checked against the contract.
func TestProjectsHTTPEditMoveAndHistories(t *testing.T) {
	a := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, a, "Casa Pérez")
	base := "/api/v1/projects/" + made.Project.ID

	corrected := decodeProject(t, a.json("operator", "PATCH", base, `{"expected_revision":1,"name":"Casa Gómez","address":"Av. Ñandú 77","description":null}`, 200))
	if corrected.Project.Name != "Casa Gómez" || corrected.Project.Revision != 2 || len(corrected.Warnings) != 0 || corrected.Project.Address == nil || *corrected.Project.Address != "Av. Ñandú 77" {
		t.Fatalf("corrected = %+v", corrected)
	}
	var list struct {
		Raw []json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(a.do("admin", "GET", "/api/v1/projects?q=nandu", "", "", 200).Body.Bytes(), &list); err != nil || len(list.Raw) != 1 {
		t.Fatalf("the list does not find the new address: %d items, %v", len(list.Raw), err)
	}
	if err := json.Unmarshal(a.do("admin", "GET", "/api/v1/projects?q=perez", "", "", 200).Body.Bytes(), &list); err != nil || len(list.Raw) != 0 {
		t.Fatalf("the list still finds the old name: %d items, %v", len(list.Raw), err)
	}

	final := a.id("Finalizado")
	closed := decodeProject(t, a.json("admin", "PUT", base+"/stage", `{"expected_revision":2,"stage_id":"`+final+`"}`, 200))
	if !closed.Project.Closed || closed.Project.Stage.Name != "Finalizado" || closed.Project.Revision != 3 || strings.Join(closed.Warnings, ",") != "financial_unavailable" {
		t.Fatalf("closed = %+v", closed)
	}
	same := decodeProject(t, a.json("admin", "PUT", base+"/stage", `{"expected_revision":3,"stage_id":"`+final+`"}`, 200))
	if same.Project.Revision != 3 || len(same.Warnings) != 0 {
		t.Fatalf("same stage = %+v", same)
	}
	var stages struct {
		Items []struct {
			To   struct{ Name string }  `json:"to"`
			From *struct{ Name string } `json:"from"`
		} `json:"items"`
		HasMore bool `json:"has_more"`
	}
	if err := json.Unmarshal(a.do("operator", "GET", base+"/stage-history", "", "", 200).Body.Bytes(), &stages); err != nil ||
		len(stages.Items) != 2 || stages.Items[0].To.Name != "Finalizado" || stages.Items[0].From == nil || stages.Items[0].From.Name != "Presupuesto" || stages.Items[1].From != nil {
		t.Fatalf("stage history = %+v, %v", stages, err)
	}
	if err := json.Unmarshal(a.do("admin", "GET", base+"/stage-history?limit=1&offset=1", "", "", 200).Body.Bytes(), &stages); err != nil || len(stages.Items) != 1 || stages.HasMore || stages.Items[0].From != nil {
		t.Fatalf("second page = %+v, %v", stages, err)
	}

	var currency historyPageBody
	if err := json.Unmarshal(a.do("operator", "GET", base+"/currency-history", "", "", 200).Body.Bytes(), &currency); err != nil || len(currency.Items) != 0 || currency.HasMore {
		t.Fatalf("empty currency history = %+v, %v", currency, err)
	}
	changed := decodeProject(t, a.json("admin", "PATCH", base, `{"expected_revision":3,"currency":"USD","currency_change_reason":"El cliente paga en dólares"}`, 200))
	if changed.Project.Currency != "USD" || changed.Project.Revision != 4 {
		t.Fatalf("changed = %+v", changed)
	}
	if err := json.Unmarshal(a.do("operator", "GET", base+"/currency-history", "", "", 200).Body.Bytes(), &currency); err != nil || len(currency.Items) != 1 ||
		currency.Items[0].Reason != "El cliente paga en dólares" || currency.Items[0].FromCurrency != "ARS" || currency.Items[0].ToCurrency != "USD" || currency.Items[0].ProjectRevision != 4 {
		t.Fatalf("currency history = %+v, %v", currency, err)
	}
	// The reason is internal: it is in no log line and in no audit record of the company.
	if strings.Contains(a.f.Snapshot(t, a.f.A.ID)["audit_log"], "dólares") {
		t.Fatal("the reason reached the audit")
	}
}

// T-004-B202 (004/FR-013, INV-7): a revision that is not the current one is a 409 invalid_state with nothing written, for the
// correction and for the move; the same body with the right revision works.
func TestProjectsHTTPStaleRevisionIsAConflict(t *testing.T) {
	a := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, a, "Casa")
	base := "/api/v1/projects/" + made.Project.ID
	a.json("admin", "PATCH", base, `{"expected_revision":1,"name":"Primera"}`, 200)
	before := a.f.Snapshot(t, a.f.A.ID)
	if got := problemCode(t, a.json("admin", "PATCH", base, `{"expected_revision":1,"name":"Vieja"}`, 409)); got != "invalid_state" {
		t.Fatalf("code = %s", got)
	}
	if got := problemCode(t, a.json("admin", "PUT", base+"/stage", `{"expected_revision":1,"stage_id":"`+a.id("Aprobado")+`"}`, 409)); got != "invalid_state" {
		t.Fatalf("code = %s", got)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	a.json("admin", "PUT", base+"/stage", `{"expected_revision":2,"stage_id":"`+a.id("Aprobado")+`"}`, 200)
}

// T-004-B202 (004/FR-001, FR-013, DD-13): every way a correction can be refused has its status and code, and writes nothing.
func TestProjectsHTTPUpdateErrors(t *testing.T) {
	a := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, a, "Casa")
	base := "/api/v1/projects/" + made.Project.ID
	archived := createPartyAs(t, a.f, a.f.A, "Archivada", "11 4567-8902")
	supplier := createPartyAs(t, a.f, a.f.A, "Proveedor", "11 4567-8903", party.RoleSupplier)
	foreign := createPartyAs(t, a.f, a.f.B, "Ajena", "11 4567-8904")
	if _, err := a.f.Parties.Archive(t.Context(), a.f.A.Users["admin"].Principal, archived.ID, party.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, body string
		status     int
		code       string
	}{
		{"unknown member", `{"expected_revision":1,"name":"x","extra":1}`, 400, "malformed_request"},
		{"null in a required member", `{"expected_revision":1,"name":null}`, 400, "malformed_request"},
		{"null customer", `{"expected_revision":1,"customer_id":null}`, 400, "malformed_request"},
		{"null currency", `{"expected_revision":1,"currency":null}`, 400, "malformed_request"},
		{"null revision", `{"expected_revision":null,"name":"x"}`, 400, "malformed_request"},
		{"wrong type", `{"expected_revision":1,"name":5}`, 400, "malformed_request"},
		{"fractional revision", `{"expected_revision":1.5,"name":"x"}`, 400, "malformed_request"},
		{"not an object", `[]`, 400, "malformed_request"},
		{"nothing at all", `{}`, 400, "malformed_request"},
		{"only the revision", `{"expected_revision":1}`, 400, "malformed_request"},
		{"revision absent", `{"name":"x"}`, 422, "validation_failed:expected_revision/required"},
		{"revision zero", `{"expected_revision":0,"name":"x"}`, 422, "validation_failed:expected_revision/invalid_value"},
		{"revision past the safe integer", `{"expected_revision":9007199254740992,"name":"x"}`, 422, "validation_failed:expected_revision/invalid_value"},
		{"empty name", `{"expected_revision":1,"name":"  "}`, 422, "validation_failed:name/required"},
		{"name too long", `{"expected_revision":1,"name":"` + strings.Repeat("n", 121) + `"}`, 422, "validation_failed:name/too_long"},
		{"unknown currency", `{"expected_revision":1,"currency":"EUR","currency_change_reason":"x"}`, 422, "validation_failed:currency/invalid_value"},
		{"bad date", `{"expected_revision":1,"estimated_delivery_date":"31/12/2026"}`, 422, "validation_failed:estimated_delivery_date/invalid_format"},
		{"customer is not a uuid", `{"expected_revision":1,"customer_id":"nope"}`, 422, "validation_failed:customer_id/invalid_format"},
		{"currency change without a reason", `{"expected_revision":1,"currency":"USD"}`, 422, "validation_failed:currency_change_reason/required"},
		{"reason without a change", `{"expected_revision":1,"currency":"ARS","currency_change_reason":"x"}`, 422, "validation_failed:currency_change_reason/invalid_value"},
		{"reason alone", `{"expected_revision":1,"currency_change_reason":"x"}`, 422, "validation_failed:currency_change_reason/invalid_value"},
		{"reason too long", `{"expected_revision":1,"currency":"USD","currency_change_reason":"` + strings.Repeat("r", 2001) + `"}`, 422, "validation_failed:currency_change_reason/too_long"},
		{"customer of another company", `{"expected_revision":1,"customer_id":"` + foreign.ID.String() + `"}`, 404, "not_found"},
		{"party that is not a customer", `{"expected_revision":1,"customer_id":"` + supplier.ID.String() + `"}`, 404, "not_found"},
		{"archived customer", `{"expected_revision":1,"customer_id":"` + archived.ID.String() + `"}`, 409, "invalid_state"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := a.f.Snapshot(t, a.f.A.ID)
			if got := problemCode(t, a.json("admin", "PATCH", base, tc.body, tc.status)); got != tc.code {
				t.Fatalf("code = %s, want %s", got, tc.code)
			}
			assertUnchanged(t, a.f, a.f.A.ID, before)
		})
	}
}

// T-004-B202 (004/US-1.3, DD-3, DD-13): every way a move can be refused has its status and code, and writes nothing.
func TestProjectsHTTPMoveStageErrors(t *testing.T) {
	a := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, a, "Casa")
	base := "/api/v1/projects/" + made.Project.ID + "/stage"
	other := e2eStageOf(t, a)
	retired := a.id("En curso")
	a.do("admin", "DELETE", "/api/v1/stages/"+retired, "", "", 204)
	approved := a.id("Aprobado")
	for _, tc := range []struct {
		name, body string
		status     int
		code       string
	}{
		{"unknown member", `{"expected_revision":1,"stage_id":"` + approved + `","x":1}`, 400, "malformed_request"},
		{"null stage", `{"expected_revision":1,"stage_id":null}`, 400, "malformed_request"},
		{"not an object", `"x"`, 400, "malformed_request"},
		{"empty", `{}`, 422, "validation_failed:expected_revision/required"},
		{"stage absent", `{"expected_revision":1}`, 422, "validation_failed:stage_id/required"},
		{"stage is not a uuid", `{"expected_revision":1,"stage_id":"nope"}`, 422, "validation_failed:stage_id/invalid_format"},
		{"revision zero", `{"expected_revision":0,"stage_id":"` + approved + `"}`, 422, "validation_failed:expected_revision/invalid_value"},
		{"stage of another company", `{"expected_revision":1,"stage_id":"` + other + `"}`, 404, "not_found"},
		{"unknown stage", `{"expected_revision":1,"stage_id":"` + uuid.NewString() + `"}`, 404, "not_found"},
		{"retired stage", `{"expected_revision":1,"stage_id":"` + retired + `"}`, 409, "invalid_state"},
		{"old revision", `{"expected_revision":9,"stage_id":"` + approved + `"}`, 409, "invalid_state"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := a.f.Snapshot(t, a.f.A.ID)
			if got := problemCode(t, a.json("admin", "PUT", base, tc.body, tc.status)); got != tc.code {
				t.Fatalf("code = %s, want %s", got, tc.code)
			}
			assertUnchanged(t, a.f, a.f.A.ID, before)
		})
	}
}

// e2eStageOf is a stage of company B, to ask A to move a project into it.
func e2eStageOf(t *testing.T, a *projectsAPI) string {
	t.Helper()
	stages, err := a.f.Settings.ListStages(t.Context(), a.f.B.Users["admin"].Principal)
	if err != nil || len(stages) == 0 {
		t.Fatalf("stages of B: %v %v", stages, err)
	}
	return stages[0].ID.String()
}

// T-004-B202 (004/FR-007, DD-7): the paging of the histories is validated like the one of the list, and a repeated parameter is
// refused; an offset past the end is an empty page.
func TestProjectsHTTPHistoryParameters(t *testing.T) {
	a := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, a, "Casa")
	for _, route := range []string{"stage-history", "currency-history"} {
		path := "/api/v1/projects/" + made.Project.ID + "/" + route
		for _, query := range []string{"limit=0", "limit=101", "limit=x", "offset=-1", "offset=1000001", "limit=1&limit=2"} {
			if got := problemCode(t, a.do("admin", "GET", path+"?"+query, "", "", 400)); got != "malformed_request" {
				t.Errorf("%s?%s: code = %s", route, query, got)
			}
		}
		for _, query := range []string{"", "limit=100&offset=1000000", "limit=1"} {
			a.do("operator", "GET", path+"?"+query, "", "", 200)
		}
		a.do("", "GET", path, "", "", 401)
		a.do("admin", "POST", path, "application/json", `{}`, 405)
	}
}

// T-004-B202 (004/FR-012, DD-13, DD-17 de 001): body limit, media type, cross-origin and method rules of the two mutations.
func TestProjectsHTTPEditTransportRules(t *testing.T) {
	a := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, a, "Casa")
	base := "/api/v1/projects/" + made.Project.ID
	before := a.f.Snapshot(t, a.f.A.ID)
	for _, route := range []struct{ method, path, body string }{
		{"PATCH", base, `{"expected_revision":1,"name":"x"}`},
		{"PUT", base + "/stage", `{"expected_revision":1,"stage_id":"` + a.id("Aprobado") + `"}`},
	} {
		oversize := `{"expected_revision":1,"name":"` + strings.Repeat("x", 64*1024) + `"}`
		if got := problemCode(t, a.json("admin", route.method, route.path, oversize, 413)); got != "payload_too_large" {
			t.Fatalf("%s code = %s", route.path, got)
		}
		for _, ct := range []string{"", "text/plain"} {
			if got := problemCode(t, a.do("admin", route.method, route.path, ct, route.body, 415)); got != "unsupported_media_type" {
				t.Fatalf("%s code = %s", route.path, got)
			}
		}
		req := httptest.NewRequest(route.method, route.path, strings.NewReader(route.body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.AddCookie(a.f.A.Users["admin"].Cookie)
		rec := httptest.NewRecorder()
		a.h.ServeHTTP(rec, req)
		if rec.Code != 403 || problemCode(t, rec) != "forbidden" {
			t.Fatalf("%s cross-origin: %d %s", route.path, rec.Code, rec.Body.String())
		}
		a.do("", route.method, route.path, "application/json", route.body, 401)
	}
	if got := problemCode(t, a.do("admin", "POST", base+"/stage", "application/json", `{}`, 405)); got != "method_not_allowed" {
		t.Fatalf("code = %s", got)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-004-B203 (004/US-1.7, US-1.8, FR-002, DD-13): the guards of 002 and 003 answer 409 invalid_state over HTTP and change
// nothing: the stage a project is in cannot be deleted or retyped, its customer's role cannot be removed; renaming the stage
// is allowed.
func TestProjectsHTTPGuardTheStageAndTheCustomerRole(t *testing.T) {
	a := newProjectsAPI(t)
	customer := createPartyAs(t, a.f, a.f.A, "Doble rol", "11 4567-8901", party.RoleCustomer, party.RoleSupplier)
	a.json("admin", "POST", "/api/v1/projects", projectBody(customer.ID.String(), "Casa"), 201)
	stage := a.id("Presupuesto")
	before := a.f.Snapshot(t, a.f.A.ID)
	if got := problemCode(t, a.do("admin", "DELETE", "/api/v1/stages/"+stage, "", "", 409)); got != "invalid_state" {
		t.Fatalf("delete the stage: code = %s", got)
	}
	if got := problemCode(t, a.json("admin", "PATCH", "/api/v1/stages/"+stage, `{"type":"lost"}`, 409)); got != "invalid_state" {
		t.Fatalf("retype the stage: code = %s", got)
	}
	if got := problemCode(t, a.do("admin", "DELETE", "/api/v1/parties/"+customer.ID.String()+"/roles/customer", "", "", 409)); got != "invalid_state" {
		t.Fatalf("remove the customer role: code = %s", got)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	a.json("admin", "PATCH", "/api/v1/stages/"+stage, `{"name":"Cotizando","color":"red"}`, 200)
	a.do("admin", "DELETE", "/api/v1/parties/"+customer.ID.String()+"/roles/supplier", "", "", 204)
}

// T-004-B202 (004/DD-13): a repeated member is a 400 before any write, in the correction and in the move: the customer, the
// currency or the stage the client meant must be the one the server binds.
func TestProjectsHTTPEditRejectsRepeatedMembers(t *testing.T) {
	a := newProjectsAPI(t)
	made, customer := newProjectOverHTTP(t, a, "Casa")
	base := "/api/v1/projects/" + made.Project.ID
	before := a.f.Snapshot(t, a.f.A.ID)
	for name, tc := range map[string]struct{ method, path, body string }{
		"name":     {"PATCH", base, `{"expected_revision":1,"name":"Uno","name":"Dos"}`},
		"customer": {"PATCH", base, `{"expected_revision":1,"customer_id":"` + customer.ID.String() + `","customer_id":"` + uuid.NewString() + `"}`},
		"revision": {"PATCH", base, `{"expected_revision":1,"expected_revision":1,"name":"x"}`},
		"stage":    {"PUT", base + "/stage", `{"expected_revision":1,"stage_id":"` + a.id("Aprobado") + `","stage_id":"` + a.id("Perdido") + `"}`},
		"move rev": {"PUT", base + "/stage", `{"expected_revision":1,"expected_revision":1,"stage_id":"` + a.id("Aprobado") + `"}`},
	} {
		if got := problemCode(t, a.json("admin", tc.method, tc.path, tc.body, 400)); got != "malformed_request" {
			t.Errorf("%s: code = %s", name, got)
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
}
