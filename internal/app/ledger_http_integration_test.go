//go:build integration

package app_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/ledger"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
)

func TestRemovedCustomerRoleLedgerRemainsReadableOverHTTP(t *testing.T) {
	f := e2e.New(t, pgtest.AppPool(t))
	admin := f.A.Users["admin"]
	ctx := context.Background()
	email := "removed-ledger-role@example.test"
	created, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Removed ledger role", Email: &email,
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	ledgerService := ledger.NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(ledgerService)
	if err := f.Parties.RemoveRole(ctx, admin.Principal, created.ID, party.RoleCustomer, party.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	root := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, nil, ledgerService),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()}, app.NewCommonMiddleware(f.Logger, true, nil))
	rec := isolationRequest(t, root, ctx, admin.Cookie, "GET", "/api/v1/parties/"+created.ID.String()+"/ledgers/customer", "", nil, "", 200)
	if rec.Code != 200 {
		t.Fatalf("status=%d body=%s, want history available for removed role", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"opening_payables"`) {
		t.Fatalf("customer ledger leaked private opening_payables: %s", rec.Body.String())
	}
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	body := `{"request_id":"` + uuid.NewString() + `","balance":{"amount_cents":1,"currency":"ARS"},"effective_on":"` + f.Clock.Now().In(location).Format("2006-01-02") + `","description":"retired role","confirm_residual":true}`
	opening := isolationRequest(t, root, ctx, admin.Cookie, "POST", "/api/v1/parties/"+created.ID.String()+"/ledgers/customer/openings", "application/json", []byte(body), "", 409)
	if !strings.Contains(opening.Body.String(), `"code":"invalid_state"`) {
		t.Fatalf("retired role opening response=%s, want 409 invalid_state", opening.Body.String())
	}
}
