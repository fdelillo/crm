package ledger

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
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
