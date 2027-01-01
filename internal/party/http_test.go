package party

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// T-003-B403 (003/DD-12, plan 9.2): the error map answers the party errors and sends everything else the way 001 does.
// It does not go through the router, so the contract is validated by the HTTP tests of app.
func TestWritePartyErrorMap(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"field errors", fmt.Errorf("create: %w", FieldErrors{"phones": "required"}), 422, "validation_failed"},
		{"malformed changes", fmt.Errorf("update: %w", ErrMalformedChanges), 400, "malformed_request"},
		{"forbidden", fmt.Errorf("create: %w", authz.ErrForbidden), 403, "forbidden"},
		{"party not found", fmt.Errorf("get: %w", ErrNotFound), 404, "not_found"},
		{"untranslated db not found", fmt.Errorf("get: %w", db.ErrNotFound), 404, "not_found"},
		{"last role", fmt.Errorf("remove: %w", ErrLastRole), 409, "invalid_state"},
		// 007: role removal with balance is a conflict with no balance details exposed.
		{"role with balance", &RoleHasBalanceError{Role: RoleSupplier, Balances: []Balance{{AmountCents: 100, Currency: "ARS"}}}, 409, "invalid_state"},
		{"db privilege", fmt.Errorf("get: %w", db.ErrPrivilege), 500, "internal"},
		{"db unavailable", fmt.Errorf("get: %w", db.ErrUnavailable), 503, "service_unavailable"},
		{"unique violation that the service should have caught", &db.ConstraintError{Constraint: "party_phones_normalized_number_key", Err: db.ErrUniqueViolation}, 500, "internal"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var rec *httptest.ResponseRecorder
			logger := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))
			httpx.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				rec = httptest.NewRecorder()
				if !writePartyError(rec, r, tc.err, logger) {
					t.Fatal("writePartyError reported no error")
				}
			})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/v1/parties", nil))
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
			var p struct{ Code string }
			if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || p.Code != tc.code {
				t.Fatalf("code = %q (%v), want %q", p.Code, err, tc.code)
			}
		})
	}
	if writePartyError(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil), nil, slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))) {
		t.Fatal("writePartyError answered a nil error")
	}
}

func TestRolePermissionPrecedesInvalidPartyID(t *testing.T) {
	rec := serve(partyRouter(authz.RoleOperator), "PUT", "/api/v1/parties/not-a-uuid/roles/employee", `{"reference_pay":null}`)
	code, _ := problemFields(t, rec)
	if rec.Code != 403 || code != "forbidden" {
		t.Fatalf("status=%d code=%s body=%s, want forbidden before id/body", rec.Code, code, rec.Body.String())
	}
}

// partyRouter has no service: a request that reaches it would panic, so every case below is answered by the handler
// alone, before anything is looked up or written. The principal is set the way identity.Authenticate does.
func partyRouter(role authz.Role) http.Handler {
	router := chi.NewRouter()
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: role}
			next.ServeHTTP(w, r.WithContext(authz.WithPrincipal(r.Context(), p)))
		})
	})
	RegisterRoutes(router, nil, slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil)))
	return router
}

func serve(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	httpx.RequestID(h).ServeHTTP(rec, req)
	return rec
}

func problemFields(t *testing.T, rec *httptest.ResponseRecorder) (code string, fields map[string]string) {
	t.Helper()
	var p struct {
		Code   string
		Errors []struct{ Field, Code string }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("body %q: %v", rec.Body.String(), err)
	}
	fields = map[string]string{}
	for _, e := range p.Errors {
		fields[e.Field] = e.Code
	}
	return p.Code, fields
}

// T-003-B403 (plan 9.1, 003/DD-10, DD-18, ADR-029): a body or a query the contract does not admit is a 400 before the
// service is reached: no unknown field, no null where the contract has none, no amount read as a float, no repeated
// member, no list where a scalar goes.
func TestPartyRequestsRejectMalformedInput(t *testing.T) {
	id := uuid.NewString()
	longTerm := strings.Repeat("a", 101)
	for _, tc := range []struct{ name, method, path, body string }{
		{"create unknown field", "POST", "/api/v1/parties", `{"name":"A","roles":["customer"],"extra":1}`},
		{"create null name", "POST", "/api/v1/parties", `{"name":null,"roles":["customer"]}`},
		{"create roles as a string", "POST", "/api/v1/parties", `{"name":"A","roles":"customer"}`},
		{"create null roles", "POST", "/api/v1/parties", `{"name":"A","roles":null}`},
		{"create null kind", "POST", "/api/v1/parties", `{"name":"A","kind":null,"roles":["customer"]}`},
		{"create null phones", "POST", "/api/v1/parties", `{"name":"A","phones":null,"roles":["customer"]}`},
		{"create phone as a string", "POST", "/api/v1/parties", `{"name":"A","phones":["11 4567-8901"],"roles":["customer"]}`},
		{"create phone with an unknown field", "POST", "/api/v1/parties", `{"name":"A","phones":[{"number":"11 4567-8901","extra":1}],"roles":["customer"]}`},
		{"create null phone number", "POST", "/api/v1/parties", `{"name":"A","phones":[{"number":null}],"roles":["customer"]}`},
		{"create tax id as a number", "POST", "/api/v1/parties", `{"name":"A","tax_id":20123456786,"phones":[{"number":"11 4567-8901"}],"roles":["customer"]}`},
		{"create repeated member", "POST", "/api/v1/parties", `{"name":"A","name":"B","roles":["customer"]}`},
		{"create repeated nested member", "POST", "/api/v1/parties", `{"name":"A","phones":[{"number":"11 4567-8901","number":"11 4567-8902"}],"roles":["customer"]}`},
		{"create amount with decimals", "POST", "/api/v1/parties", `{"name":"A","roles":["employee"],"employee_reference_pay":{"amount":{"amount_cents":1.5,"currency":"ARS"},"period":"month"}}`},
		{"create amount as exponent", "POST", "/api/v1/parties", `{"name":"A","roles":["employee"],"employee_reference_pay":{"amount":{"amount_cents":1e3,"currency":"ARS"},"period":"month"}}`},
		{"create amount as string", "POST", "/api/v1/parties", `{"name":"A","roles":["employee"],"employee_reference_pay":{"amount":{"amount_cents":"100","currency":"ARS"},"period":"month"}}`},
		{"create pay with an unknown field", "POST", "/api/v1/parties", `{"name":"A","roles":["employee"],"employee_reference_pay":{"amount":{"amount_cents":1,"currency":"ARS"},"period":"month","extra":1}}`},
		{"create null body", "POST", "/api/v1/parties", `null`},
		{"create array body", "POST", "/api/v1/parties", `[]`},
		{"update empty", "PATCH", "/api/v1/parties/" + id, `{}`},
		{"update null phones", "PATCH", "/api/v1/parties/" + id, `{"phones":null}`},
		{"update null kind", "PATCH", "/api/v1/parties/" + id, `{"kind":null}`},
		{"update null name", "PATCH", "/api/v1/parties/" + id, `{"name":null}`},
		{"update unknown field", "PATCH", "/api/v1/parties/" + id, `{"roles":["customer"]}`},
		{"update array body", "PATCH", "/api/v1/parties/" + id, `[]`},
		{"list limit zero", "GET", "/api/v1/parties?limit=0", ""},
		{"list limit over the maximum", "GET", "/api/v1/parties?limit=101", ""},
		{"list limit not a number", "GET", "/api/v1/parties?limit=ten", ""},
		{"list limit empty", "GET", "/api/v1/parties?limit=", ""},
		{"list negative offset", "GET", "/api/v1/parties?offset=-1", ""},
		{"list offset over the maximum", "GET", "/api/v1/parties?offset=10001", ""},
		{"list unknown role", "GET", "/api/v1/parties?role=owner", ""},
		{"list include_archived maybe", "GET", "/api/v1/parties?include_archived=si", ""},
		{"list include_archived empty", "GET", "/api/v1/parties?include_archived=", ""},
		{"list term over 100 characters", "GET", "/api/v1/parties?q=" + longTerm, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(partyRouter(authz.RoleAdmin), tc.method, tc.path, tc.body)
			if code, _ := problemFields(t, rec); rec.Code != 400 || code != "malformed_request" {
				t.Fatalf("status=%d code=%s body=%s, want 400 malformed_request", rec.Code, code, rec.Body.String())
			}
		})
	}
}

// T-003-B403 (003/DD-10, INV-11): the role to give is decided before the fields: an operator that asks for employee or
// partner gets a 403 even with an invalid body; the handler decides it, so no lookup happens first.
func TestCreateDecidesTheRolesBeforeTheFields(t *testing.T) {
	for _, body := range []string{
		`{"name":"","roles":["employee"]}`,
		`{"roles":["customer","partner"]}`,
		`{"name":"A","kind":"other","roles":["employee","owner"]}`,
	} {
		rec := serve(partyRouter(authz.RoleOperator), "POST", "/api/v1/parties", body)
		if code, _ := problemFields(t, rec); rec.Code != 403 || code != "forbidden" {
			t.Fatalf("%s: status=%d code=%s, want 403 forbidden", body, rec.Code, code)
		}
	}
}

// T-003-B403 (003/DD-10, DD-11, ADR-029): what the service cannot see in an amount, because a Money always has its
// parts, is reported by the handler together with the other field errors, with the contract paths.
func TestCreateReportsAMissingAmountAndItsParts(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       map[string]string
	}{
		{"pay without amount", `{"name":"A","roles":["employee"],"phones":[{"number":"11 4567-8901"}],"employee_reference_pay":{"period":"month"}}`,
			map[string]string{"employee_reference_pay.amount": "required"}},
		{"amount without cents", `{"name":"A","roles":["employee"],"phones":[{"number":"11 4567-8901"}],"employee_reference_pay":{"amount":{"currency":"ARS"},"period":"month"}}`,
			map[string]string{"employee_reference_pay.amount.amount_cents": "required"}},
		{"everything wrong at once", `{"name":" ","roles":["employee"],"employee_reference_pay":{"amount":{"currency":"EUR"},"period":"year"}}`,
			map[string]string{"name": "required", "phones": "required", "employee_reference_pay.amount.amount_cents": "required",
				"employee_reference_pay.amount.currency": "invalid_value", "employee_reference_pay.period": "invalid_value"}},
		{"empty pay", `{"name":"A","roles":["employee"],"phones":[{"number":"11 4567-8901"}],"employee_reference_pay":{}}`,
			map[string]string{"employee_reference_pay.amount": "required", "employee_reference_pay.period": "required"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(partyRouter(authz.RoleAdmin), "POST", "/api/v1/parties", tc.body)
			code, fields := problemFields(t, rec)
			if rec.Code != 422 || code != "validation_failed" {
				t.Fatalf("status=%d code=%s body=%s, want 422", rec.Code, code, rec.Body.String())
			}
			if len(fields) != len(tc.want) {
				t.Fatalf("fields = %v, want %v", fields, tc.want)
			}
			for k, v := range tc.want {
				if fields[k] != v {
					t.Fatalf("fields = %v, want %v", fields, tc.want)
				}
			}
		})
	}
}

// T-003-B403 (003/plan 9.1): a repeated member is detected by the key it decodes to, and a string that only looks like a
// repeated key is not one. Reaching the service would panic here, so the valid cases only prove they got past the decoder.
func TestPartyBodiesRepeatedMemberLookalikes(t *testing.T) {
	// "name" written two ways is still a repeated member.
	rec := serve(partyRouter(authz.RoleAdmin), "POST", "/api/v1/parties", `{"name":"A","name":"B","roles":["customer"]}`)
	if rec.Code != 400 {
		t.Fatalf("escaped repeated key: status=%d body=%s", rec.Code, rec.Body.String())
	}
	// A value that contains JSON is text: with a missing role it is answered by the decoder rules (422), not a 400.
	rec = serve(partyRouter(authz.RoleAdmin), "POST", "/api/v1/parties", `{"name":"{\"name\":1,\"name\":2}","roles":["employee"],"employee_reference_pay":{}}`)
	if rec.Code != 422 {
		t.Fatalf("looks like a repeated key: status=%d body=%s", rec.Code, rec.Body.String())
	}
}

// T-003-B503 (003/DD-9, DD-21, plan 9.1): the probe of the possible duplicates keeps what the contract admits and refuses the
// rest, without a database: the limits are exactly 5 phones of 30, an email of 254, a document of 20, and a UUID to exclude.
func TestDuplicatesRequestToProbe(t *testing.T) {
	id := uuid.New()
	for _, tc := range []struct {
		name string
		body string
		want DuplicateProbe
		ok   bool
	}{
		{"empty", `{}`, DuplicateProbe{}, true},
		{"all of them", `{"phones":["11 4567-8901"],"email":"a@example.test","tax_id":"12345678","exclude_party_id":"` + id.String() + `"}`,
			DuplicateProbe{Phones: []string{"11 4567-8901"}, Email: ptrTo("a@example.test"), TaxID: ptrTo("12345678"), Exclude: &id}, true},
		{"nulls are no criteria", `{"email":null,"tax_id":null,"exclude_party_id":null}`, DuplicateProbe{}, true},
		{"five phones", `{"phones":["1","2","3","4","5"]}`, DuplicateProbe{Phones: []string{"1", "2", "3", "4", "5"}}, true},
		{"six phones", `{"phones":["1","2","3","4","5","6"]}`, DuplicateProbe{}, false},
		{"phone of 31", `{"phones":["` + strings.Repeat("1", 31) + `"]}`, DuplicateProbe{}, false},
		{"accented characters count as one", `{"email":"` + strings.Repeat("á", 254) + `"}`, DuplicateProbe{Email: ptrTo(strings.Repeat("á", 254))}, true},
		{"email of 255", `{"email":"` + strings.Repeat("a", 255) + `"}`, DuplicateProbe{}, false},
		{"tax id of 21", `{"tax_id":"` + strings.Repeat("1", 21) + `"}`, DuplicateProbe{}, false},
		{"exclude that is not a uuid", `{"exclude_party_id":"no-uuid"}`, DuplicateProbe{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var req duplicatesRequest
			if err := decodeBody([]byte(tc.body), &req); err != nil {
				t.Fatalf("decode: %v", err)
			}
			got, ok := req.toProbe()
			if ok != tc.ok || (ok && !sameProbe(got, tc.want)) {
				t.Fatalf("toProbe = %+v, %v; want %+v, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}

func ptrTo[T any](v T) *T { return &v }

func sameProbe(a, b DuplicateProbe) bool {
	text := func(p *string) string {
		if p == nil {
			return "<nil>"
		}
		return *p
	}
	same := (a.Exclude == nil) == (b.Exclude == nil) && (a.Exclude == nil || *a.Exclude == *b.Exclude)
	return same && text(a.Email) == text(b.Email) && text(a.TaxID) == text(b.TaxID) && strings.Join(a.Phones, "|") == strings.Join(b.Phones, "|")
}

// T-003-B603 (003/DD-5, DD-10, DD-20, INV-11): the permission of a role route comes from the role in the route and is decided
// before the id is read, the body is decoded or anything is looked up: an operator gets 403 for employee and partner on PUT and
// for supplier, employee and partner on DELETE, whatever the id and the body. No service here: reaching it would panic.
// Mutation: deciding it by the roles in the body, or after decoding, fails a case here.
func TestRoleRoutesDecideThePermissionFromTheRouteBeforeAnythingElse(t *testing.T) {
	id := uuid.NewString()
	for _, tc := range []struct{ method, role string }{
		{"PUT", "employee"}, {"PUT", "partner"}, {"DELETE", "supplier"}, {"DELETE", "employee"}, {"DELETE", "partner"},
	} {
		for _, target := range []string{id, "no-uuid"} {
			for _, body := range []string{``, `{"broken":`, `{}`, `{"reference_pay":null}`, `{"unknown":1}`} {
				if tc.method == "DELETE" && body != `` {
					continue
				}
				rec := serve(partyRouter(authz.RoleOperator), tc.method, "/api/v1/parties/"+target+"/roles/"+tc.role, body)
				if code, _ := problemFields(t, rec); rec.Code != 403 || code != "forbidden" {
					t.Fatalf("%s %s %s body %q: status=%d code=%s, want 403 forbidden", tc.method, target, tc.role, body, rec.Code, code)
				}
			}
		}
	}
}

// T-003-B603 (plan 8.1, 9.1): a role of the route that is not one is 404, for both methods and for both users; an id that is
// not a UUID is the same 404.
func TestRoleRoutesAnswerNotFoundForAnUnknownRoleOrID(t *testing.T) {
	id := uuid.NewString()
	for _, who := range []authz.Role{authz.RoleAdmin, authz.RoleOperator} {
		for _, tc := range []struct{ method, path, body string }{
			{"PUT", "/api/v1/parties/" + id + "/roles/owner", `{}`},
			{"DELETE", "/api/v1/parties/" + id + "/roles/owner", ""},
			{"PUT", "/api/v1/parties/" + id + "/roles/Customer", `{}`},
			{"PUT", "/api/v1/parties/no-uuid/roles/customer", `{}`},
			{"DELETE", "/api/v1/parties/no-uuid/roles/customer", ""},
		} {
			rec := serve(partyRouter(who), tc.method, tc.path, tc.body)
			if code, _ := problemFields(t, rec); rec.Code != 404 || code != "not_found" {
				t.Fatalf("%s %s %s: status=%d code=%s, want 404 not_found", who, tc.method, tc.path, rec.Code, code)
			}
		}
	}
}

// T-003-B603 (plan 9.1, 003/DD-10): a body the contract does not admit is 400 before the service: no unknown field, no null
// where the contract has none, no amount read as a float, no repeated member, no root that is not an object.
func TestAssignRoleRejectsMalformedBodies(t *testing.T) {
	path := "/api/v1/parties/" + uuid.NewString() + "/roles/employee"
	for name, body := range map[string]string{
		"unknown field":          `{"role":"employee"}`,
		"repeated member":        `{"reference_pay":null,"reference_pay":null}`,
		"pay as a string":        `{"reference_pay":"1000"}`,
		"pay as an array":        `{"reference_pay":[]}`,
		"null amount":            `{"reference_pay":{"amount":null,"period":"day"}}`,
		"null period":            `{"reference_pay":{"amount":{"amount_cents":1,"currency":"ARS"},"period":null}}`,
		"amount with decimals":   `{"reference_pay":{"amount":{"amount_cents":1.5,"currency":"ARS"},"period":"day"}}`,
		"amount as exponent":     `{"reference_pay":{"amount":{"amount_cents":1e3,"currency":"ARS"},"period":"day"}}`,
		"amount as a string":     `{"reference_pay":{"amount":{"amount_cents":"1","currency":"ARS"},"period":"day"}}`,
		"pay with unknown field": `{"reference_pay":{"amount":{"amount_cents":1,"currency":"ARS"},"period":"day","extra":1}}`,
		"null body":              `null`,
		"array body":             `[]`,
		"broken json":            `{"reference_pay":`,
	} {
		rec := serve(partyRouter(authz.RoleAdmin), "PUT", path, body)
		if code, _ := problemFields(t, rec); rec.Code != 400 || code != "malformed_request" {
			t.Fatalf("%s: status=%d code=%s body=%s, want 400 malformed_request", name, rec.Code, code, rec.Body.String())
		}
	}
	// Content-Type json with an empty body is a 400; no Content-Type at all is a 415.
	req := httptest.NewRequest("PUT", path, strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	httpx.RequestID(partyRouter(authz.RoleAdmin)).ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("empty body: status=%d", rec.Code)
	}
	rec = serve(partyRouter(authz.RoleAdmin), "PUT", path, "")
	if code, _ := problemFields(t, rec); rec.Code != 415 || code != "unsupported_media_type" {
		t.Fatalf("no content type: status=%d code=%s", rec.Code, code)
	}
}

// T-003-B603 (003/DD-10, DD-11, ADR-029): what the service cannot see in an amount is reported by the handler with the contract
// paths; on a role that is not employee, a pay is reported as reference_pay without the paths of its parts.
func TestAssignRoleReportsAMissingAmountAndItsParts(t *testing.T) {
	path := "/api/v1/parties/" + uuid.NewString() + "/roles/"
	for _, tc := range []struct {
		name, role, body string
		want             map[string]string
	}{
		{"pay without amount", "employee", `{"reference_pay":{"period":"day"}}`, map[string]string{"reference_pay.amount": "required"}},
		{"amount without cents", "employee", `{"reference_pay":{"amount":{"currency":"ARS"},"period":"day"}}`,
			map[string]string{"reference_pay.amount.amount_cents": "required"}},
		{"empty pay", "employee", `{"reference_pay":{}}`, map[string]string{"reference_pay.amount": "required", "reference_pay.period": "required"}},
		{"everything wrong", "employee", `{"reference_pay":{"amount":{"currency":"EUR"},"period":"year"}}`,
			map[string]string{"reference_pay.amount.amount_cents": "required", "reference_pay.amount.currency": "invalid_value", "reference_pay.period": "invalid_value"}},
		{"empty pay on a customer", "customer", `{"reference_pay":{}}`, map[string]string{"reference_pay": "invalid_value"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(partyRouter(authz.RoleAdmin), "PUT", path+tc.role, tc.body)
			code, fields := problemFields(t, rec)
			if rec.Code != 422 || code != "validation_failed" || len(fields) != len(tc.want) {
				t.Fatalf("status=%d code=%s fields=%v, want 422 %v", rec.Code, code, fields, tc.want)
			}
			for k, v := range tc.want {
				if fields[k] != v {
					t.Fatalf("fields = %v, want %v", fields, tc.want)
				}
			}
		})
	}
}
