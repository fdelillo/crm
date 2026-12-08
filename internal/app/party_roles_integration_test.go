//go:build integration

package app_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/party"
)

// T-003-B603 (Historia 3.2 y 3.3, 003/DD-5, DD-20): the independent test of the phase through HTTP and every response matches
// the contract. As an operator: add the supplier role to a customer, try to remove it (403); as an administrator: remove it and
// try to remove the customer role that is then the only one (409 invalid_state); as an operator: an employee answers 404.
func TestPartyRolesHTTPScenario(t *testing.T) {
	a := newPartiesAPI(t)
	created := decodeParty(t, a.json("operator", "POST", "/api/v1/parties", `{"name":"Ferretería Sur","phones":[{"number":"11 4567-0001"}],"roles":["customer"]}`, 201))
	base := "/api/v1/parties/" + created.ID
	assigned := decodeParty(t, a.json("operator", "PUT", base+"/roles/supplier", `{}`, 200))
	if got := rolesOf(assigned); !slices.Equal(got, []string{"customer", "supplier"}) || assigned.UpdatedAt != created.UpdatedAt {
		t.Fatalf("assigned roles %v, updated_at %s -> %s", got, created.UpdatedAt, assigned.UpdatedAt)
	}
	if got := problemCode(t, a.do("operator", "DELETE", base+"/roles/supplier", "", "", 403)); got != "forbidden" {
		t.Fatalf("code=%s", got)
	}
	if body := a.do("admin", "DELETE", base+"/roles/supplier", "", "", 204).Body.String(); body != "" {
		t.Fatalf("a 204 must have no body: %q", body)
	}
	if got := problemCode(t, a.do("admin", "DELETE", base+"/roles/customer", "", "", 409)); got != "invalid_state" {
		t.Fatalf("code=%s", got)
	}
	if got := rolesOf(decodeParty(t, a.do("operator", "GET", base, "", "", 200))); !slices.Equal(got, []string{"customer"}) {
		t.Fatalf("roles after the removal %v", got)
	}
	employee := createPartyAs(t, a.f, a.f.A, "Empleada", "11 4567-0002", party.RoleEmployee)
	for _, call := range [][2]string{{"PUT", "customer"}, {"PUT", "supplier"}, {"DELETE", "customer"}} {
		body := ""
		if call[0] == "PUT" {
			body = `{}`
		}
		if got := problemCode(t, a.do("operator", call[0], "/api/v1/parties/"+employee.ID.String()+"/roles/"+call[1], ctFor(body), body, 404)); got != "not_found" {
			t.Fatalf("%s %s: code=%s", call[0], call[1], got)
		}
	}
	if _, err := a.f.Parties.Get(t.Context(), a.f.A.Users["admin"].Principal, employee.ID); err != nil {
		t.Fatal(err)
	}
}

func ctFor(body string) string {
	if body == "" {
		return ""
	}
	return "application/json"
}

// T-003-B603 (003/DD-5, DD-11, INV-8): what each PUT answers: {} for customer, and for employee the valid reference pay, a negative
// amount and a missing period. The employee pay shows in the answer for the administrator, and an invalid one writes nothing.
func TestPartyRolesHTTPAssign(t *testing.T) {
	a := newPartiesAPI(t)
	p := createPartyAs(t, a.f, a.f.A, "Ana Gómez", "11 4567-0001")
	base := "/api/v1/parties/" + p.ID.String() + "/roles/"
	if got := decodeParty(t, a.json("admin", "PUT", base+"customer", `{}`, 200)); !slices.Equal(rolesOf(got), []string{"customer"}) {
		t.Fatalf("roles %v", rolesOf(got))
	}
	valid := a.json("admin", "PUT", base+"employee", `{"reference_pay":{"amount":{"amount_cents":250000000,"currency":"ARS"},"period":"day"}}`, 200)
	got := decodeParty(t, valid)
	if !slices.Equal(rolesOf(got), []string{"customer", "employee"}) || string(got.Roles[1].ReferencePay) != `{"amount":{"amount_cents":250000000,"currency":"ARS"},"period":"day"}` {
		t.Fatalf("answer %s", valid.Body.String())
	}
	before := a.f.Snapshot(t, a.f.A.ID)
	for _, tc := range []struct{ name, role, body, want string }{
		{"negative amount", "employee", `{"reference_pay":{"amount":{"amount_cents":-1,"currency":"ARS"},"period":"day"}}`, "validation_failed:reference_pay.amount.amount_cents/invalid_value"},
		{"no period", "employee", `{"reference_pay":{"amount":{"amount_cents":1,"currency":"ARS"}}}`, "validation_failed:reference_pay.period/required"},
		{"no amount", "employee", `{"reference_pay":{"period":"day"}}`, "validation_failed:reference_pay.amount/required"},
		{"over the limit", "employee", `{"reference_pay":{"amount":{"amount_cents":9007199254740992,"currency":"ARS"},"period":"day"}}`, "validation_failed:reference_pay.amount.amount_cents/invalid_value"},
		{"huge integer", "employee", `{"reference_pay":{"amount":{"amount_cents":99999999999999999999,"currency":"ARS"},"period":"day"}}`, "validation_failed:reference_pay.amount.amount_cents/invalid_value"},
		{"pay on customer", "customer", `{"reference_pay":{"amount":{"amount_cents":1,"currency":"ARS"},"period":"day"}}`, "validation_failed:reference_pay/invalid_value"},
		{"null on partner", "partner", `{"reference_pay":null}`, "validation_failed:reference_pay/invalid_value"},
	} {
		if gotCode := problemCode(t, a.json("admin", "PUT", base+tc.role, tc.body, 422)); gotCode != tc.want {
			t.Fatalf("%s: %s, want %s", tc.name, gotCode, tc.want)
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	// null clears it; absent leaves it.
	if got := decodeParty(t, a.json("admin", "PUT", base+"employee", `{}`, 200)); string(got.Roles[1].ReferencePay) == "null" {
		t.Fatal("an absent reference_pay cleared the pay")
	}
	if got := decodeParty(t, a.json("admin", "PUT", base+"employee", `{"reference_pay":null}`, 200)); string(got.Roles[1].ReferencePay) != "null" {
		t.Fatalf("pay after null: %s", got.Roles[1].ReferencePay)
	}
}

// T-003-B603 (plan 8.1, 9.1): a role that is not one is 404 for PUT and DELETE, with nothing written; a PUT with no body is 400 and
// with no Content-Type 415; DELETE has no body.
func TestPartyRolesHTTPRouteRules(t *testing.T) {
	a := newPartiesAPI(t)
	p := createPartyAs(t, a.f, a.f.A, "Ana Gómez", "11 4567-0001", party.RoleCustomer, party.RoleSupplier)
	base := "/api/v1/parties/" + p.ID.String() + "/roles/"
	before := a.f.Snapshot(t, a.f.A.ID)
	if got := problemCode(t, a.json("admin", "PUT", base+"owner", `{}`, 404)); got != "not_found" {
		t.Fatalf("PUT owner: %s", got)
	}
	if got := problemCode(t, a.do("admin", "DELETE", base+"owner", "", "", 404)); got != "not_found" {
		t.Fatalf("DELETE owner: %s", got)
	}
	if got := problemCode(t, a.json("admin", "PUT", base+"supplier", ``, 400)); got != "malformed_request" {
		t.Fatalf("PUT without a body: %s", got)
	}
	if got := problemCode(t, a.do("admin", "PUT", base+"supplier", "", ``, 415)); got != "unsupported_media_type" {
		t.Fatalf("PUT without Content-Type: %s", got)
	}
	if got := problemCode(t, a.do("admin", "PUT", base+"supplier", "text/plain", `{}`, 415)); got != "unsupported_media_type" {
		t.Fatalf("PUT text/plain: %s", got)
	}
	if got := problemCode(t, a.json("admin", "PUT", base+"supplier", `{"role":"supplier"}`, 400)); got != "malformed_request" {
		t.Fatalf("PUT with an unknown field: %s", got)
	}
	if got := problemCode(t, a.json("admin", "PUT", base+"supplier", strings.Repeat(" ", 64*1024)+`{}`, 413)); got != "payload_too_large" {
		t.Fatalf("PUT oversize: %s", got)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	// The permission precedes the body and the id: an operator gets the 403 whatever it sends.
	for _, who := range []string{"operator"} {
		if got := problemCode(t, a.do(who, "PUT", "/api/v1/parties/no-uuid/roles/employee", "application/json", `{"broken":`, 403)); got != "forbidden" {
			t.Fatalf("operator PUT employee: %s", got)
		}
		if got := problemCode(t, a.do(who, "DELETE", "/api/v1/parties/"+p.ID.String()+"/roles/supplier", "", "", 403)); got != "forbidden" {
			t.Fatalf("operator DELETE supplier: %s", got)
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-003-B603 (003/DD-30 de 001, DD-17 de 001): cross-origin protection and the session apply to both role routes.
func TestPartyRolesHTTPTransportRules(t *testing.T) {
	a := newPartiesAPI(t)
	p := createPartyAs(t, a.f, a.f.A, "Ana Gómez", "11 4567-0001", party.RoleCustomer, party.RoleSupplier)
	before := a.f.Snapshot(t, a.f.A.ID)
	for _, tc := range []struct{ method, path, body string }{
		{"PUT", "/api/v1/parties/" + p.ID.String() + "/roles/customer", `{}`},
		{"DELETE", "/api/v1/parties/" + p.ID.String() + "/roles/supplier", ""},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		if tc.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.AddCookie(a.f.A.Users["admin"].Cookie)
		rec := httptest.NewRecorder()
		a.h.ServeHTTP(rec, req)
		if rec.Code != 403 || problemCode(t, rec) != "forbidden" {
			t.Fatalf("%s cross-origin: %d %s", tc.method, rec.Code, rec.Body.String())
		}
		a.do("", tc.method, tc.path, ctFor(tc.body), tc.body, 401)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-003-B603 (003/INV-13, INV-9): a role change leaves no line in the log with the reference pay or the personal data of the
// party.
func TestPartyRolesHTTPLogsCarryNoPersonalData(t *testing.T) {
	var logs bytes.Buffer
	a := newPartiesAPIWithLogger(t, slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	p := createPartyAs(t, a.f, a.f.A, "Canario Apellido", "11 4567-8123", party.RoleCustomer, party.RoleSupplier)
	base := "/api/v1/parties/" + p.ID.String() + "/roles/"
	a.json("admin", "PUT", base+"employee", `{"reference_pay":{"amount":{"amount_cents":123456789,"currency":"ARS"},"period":"day"}}`, 200)
	a.json("admin", "PUT", base+"employee", `{"reference_pay":{"amount":{"amount_cents":-123456789,"currency":"ARS"},"period":"day"}}`, 422)
	a.do("admin", "DELETE", base+"supplier", "", "", 204)
	if !strings.Contains(logs.String(), `"route"`) {
		t.Fatalf("no request log line was captured: %q", logs.String())
	}
	for _, canary := range []string{"123456789", "canario", "4567-8123", "114567"} {
		if strings.Contains(strings.ToLower(logs.String()), canary) {
			t.Fatalf("the log carries %q: %s", canary, logs.String())
		}
	}
	rows, err := json.Marshal(auditDataOf(t, a))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rows), "123456789") {
		t.Fatalf("the audit carries the amount: %s", rows)
	}
}

// auditDataOf is the data of every audit row of company A that is about a party.
func auditDataOf(t *testing.T, a *partiesAPI) []string {
	t.Helper()
	var out []string
	for key, value := range a.f.Snapshot(t, a.f.A.ID) {
		if strings.Contains(key, "audit_log") {
			out = append(out, value)
		}
	}
	return out
}
