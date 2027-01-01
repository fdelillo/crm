package ledger

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/go-chi/chi/v5"
)

// T-007-B101 (R14): customer balance reads use balances.view; private party roles require finance management.
func TestRoleLedgerReadPermissionMatrix(t *testing.T) {
	for _, tc := range []struct {
		user authz.Role
		role party.Role
		want bool
	}{
		{authz.RoleAdmin, party.RoleCustomer, true}, {authz.RoleOperator, party.RoleCustomer, true},
		{authz.RoleAdmin, party.RoleSupplier, true}, {authz.RoleAdmin, party.RoleEmployee, true}, {authz.RoleAdmin, party.RolePartner, true},
		{authz.RoleOperator, party.RoleSupplier, false}, {authz.RoleOperator, party.RoleEmployee, false}, {authz.RoleOperator, party.RolePartner, false},
	} {
		if got := canReadRoleLedger(tc.user, tc.role); got != tc.want {
			t.Errorf("canReadRoleLedger(%s, %s) = %t, want %t", tc.user, tc.role, got, tc.want)
		}
	}
}

func TestOpeningWithoutRequestIDReturnsValidationProblem(t *testing.T) {
	router := chi.NewRouter()
	RegisterRoutes(router, nil, nil)
	req := httptest.NewRequest("POST", "/api/v1/parties/00000000-0000-0000-0000-000000000001/ledgers/customer/openings",
		strings.NewReader(`{"balance":{"amount_cents":100,"currency":"ARS"},"effective_on":"2026-12-31","description":"Residual","confirm_residual":true}`))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(authz.WithPrincipal(context.Background(), authz.Principal{Role: authz.RoleAdmin}))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != 422 || !strings.Contains(rec.Body.String(), `"request_id"`) {
		t.Fatalf("status=%d body=%s, want 422 with request_id validation error", rec.Code, rec.Body.String())
	}
}

func TestOpeningPermissionPrecedesPartyIDAndJSON(t *testing.T) {
	router := chi.NewRouter()
	RegisterRoutes(router, nil, nil)
	req := httptest.NewRequest("POST", "/api/v1/parties/not-a-uuid/ledgers/customer/openings", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(authz.WithPrincipal(context.Background(), authz.Principal{Role: authz.RoleOperator}))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != 403 {
		t.Fatalf("status=%d body=%s, want forbidden before invalid id/body", rec.Code, rec.Body.String())
	}
}

func TestOpeningRejectsNullAndDuplicateMoneyJSON(t *testing.T) {
	base := `"request_id":"00000000-0000-0000-0000-000000000001","effective_on":"2026-12-31","description":"Residual","confirm_residual":true`
	for _, body := range []string{
		`{` + base + `,"balance":null}`,
		`{` + base + `,"balance":{"amount_cents":100,"amount_cents":200,"currency":"ARS"}}`,
		`{` + base + `,"balance":{"amount_cents":null,"currency":"ARS"}}`,
	} {
		router := chi.NewRouter()
		RegisterRoutes(router, nil, nil)
		req := httptest.NewRequest("POST", "/api/v1/parties/00000000-0000-0000-0000-000000000001/ledgers/customer/openings", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req = req.WithContext(authz.WithPrincipal(context.Background(), authz.Principal{Role: authz.RoleAdmin}))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != 400 {
			t.Fatalf("body=%s status=%d response=%s, want malformed_request", body, rec.Code, rec.Body.String())
		}
	}
}

// T-007-B101 (R3–R6): a-account receipt payload validation rejects null money/confirmation,
// amount ranges and inconsistent settlement totals before any service call.
func TestCustomerReceiptHTTPValidatesNullAndRequiredFields(t *testing.T) {
	base := `"request_id":"00000000-0000-0000-0000-000000000001","customer_id":"00000000-0000-0000-0000-000000000002","effective_on":"2026-12-31","amount":{"amount_cents":100,"currency":"ARS"},"description":"Payment","settlements":[{"medium":"money_account","account_id":"00000000-0000-0000-0000-000000000003","cash_amount":{"amount_cents":100,"currency":"ARS"}}]}`
	for _, body := range []string{
		`{` + base + `,"confirm_credit":null}`,
		`{"request_id":null,` + base[len(`"request_id":"00000000-0000-0000-0000-000000000001",`):],
		`{"request_id":"00000000-0000-0000-0000-000000000001","customer_id":"00000000-0000-0000-0000-000000000002","effective_on":"2026-12-31","amount":null,"description":"Payment","settlements":[]}`,
		`{` + base + `,"settlements":[]}`,
	} {
		router := chi.NewRouter()
		RegisterRoutes(router, nil, nil)
		req := httptest.NewRequest("POST", "/api/v1/customer-receipts", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req = req.WithContext(authz.WithPrincipal(context.Background(), authz.Principal{Role: authz.RoleAdmin}))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != 400 {
			t.Fatalf("body=%s status=%d response=%s, want malformed_request", body, rec.Code, rec.Body.String())
		}
	}
}

func TestCustomerReceiptErrorsMapNotFoundAndRangeToHTTP(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{name: "missing customer", err: db.ErrNotFound, want: 404},
		{name: "out of range", err: party.FieldErrors{"total.amount_cents": "invalid_value"}, want: 422},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/v1/customer-receipts", nil)
			rec := httptest.NewRecorder()
			writeReceiptError(rec, req, nil, tc.err)
			if rec.Code != tc.want {
				t.Fatalf("status=%d body=%s, want %d", rec.Code, rec.Body.String(), tc.want)
			}
		})
	}
}

func TestCustomerReceiptPermissionPrecedesJSONAndReceiptIDParsing(t *testing.T) {
	for _, tc := range []struct{ method, path, body string }{
		{"POST", "/api/v1/customer-receipts", "not json"},
		{"GET", "/api/v1/customer-receipts/not-a-uuid", ""},
	} {
		router := chi.NewRouter()
		RegisterRoutes(router, nil, nil)
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		req = req.WithContext(authz.WithPrincipal(context.Background(), authz.Principal{Role: authz.Role("unprivileged")}))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != 403 {
			t.Fatalf("%s %s status=%d body=%s; want forbidden", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}
}

func TestSummaryJSONFieldsFollowRoleContract(t *testing.T) {
	for _, tc := range []struct {
		role        party.Role
		wantOpening bool
	}{
		{party.RoleCustomer, false}, {party.RoleSupplier, true}, {party.RoleEmployee, true}, {party.RolePartner, false},
	} {
		body, err := json.Marshal(LedgerSummary{Role: tc.role, Balances: []LedgerBalance{}, OpeningPayables: []OpeningPayable{}})
		if err != nil {
			t.Fatal(err)
		}
		got := strings.Contains(string(body), `"opening_payables"`)
		if got != tc.wantOpening {
			t.Errorf("role=%s JSON=%s opening_payables=%t, want %t", tc.role, body, got, tc.wantOpening)
		}
	}
}
