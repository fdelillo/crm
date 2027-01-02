//go:build integration

package app_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/ledger"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/google/uuid"
)

type unavailableRoleBalances struct{}

func (unavailableRoleBalances) NonZeroBalances(context.Context, db.Tx, uuid.UUID, uuid.UUID, party.Role) ([]party.Balance, error) {
	return nil, db.ErrUnavailable
}

// T-007-B103 (FR-008/009, ADR-031/045): role balance provider failures stay
// unavailable over HTTP instead of being treated as a zero balance.
func TestRoleRemovalReturnsUnavailableWhenBalanceProviderFails(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	email := uuid.NewString() + "@example.test"
	created, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Provider error party", Email: &email,
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	f.Parties.SetRoleBalances(unavailableRoleBalances{})
	root := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, nil, nil),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()}, app.NewCommonMiddleware(f.Logger, true, nil))
	response := isolationRequest(t, root, ctx, admin.Cookie, http.MethodDelete,
		"/api/v1/parties/"+created.ID.String()+"/roles/customer", "", nil, "", http.StatusServiceUnavailable)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("role removal status=%d body=%s, want 503", response.Code, response.Body.String())
	}
}

// T-007-B103 (FR-001/008/009, ADR-031/045): Operator can read customer ledger
// history but receives 403 for supplier, employee, partner, private operation,
// and money-account selector routes.
func TestOperatorLedgerAndAccountVisibility(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	email := uuid.NewString() + "@example.test"
	created, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Operator ledger visibility", Email: &email,
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier, party.RoleEmployee, party.RolePartner}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	ledgerService := ledger.NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(ledgerService)
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	root := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, cashService, ledgerService),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()}, app.NewCommonMiddleware(f.Logger, true, nil))
	operator := f.A.Users["operator"]
	customer := isolationRequest(t, root, ctx, operator.Cookie, http.MethodGet,
		"/api/v1/parties/"+created.ID.String()+"/ledgers/customer", "", nil, "", http.StatusOK)
	if customer.Code != http.StatusOK {
		t.Fatalf("operator customer ledger status=%d body=%s, want 200", customer.Code, customer.Body.String())
	}
	for _, role := range []string{"supplier", "employee", "partner"} {
		response := isolationRequest(t, root, ctx, operator.Cookie, http.MethodGet,
			"/api/v1/parties/"+created.ID.String()+"/ledgers/"+role, "", nil, "", http.StatusForbidden)
		if response.Code != http.StatusForbidden {
			t.Errorf("operator %s ledger status=%d body=%s, want 403", role, response.Code, response.Body.String())
		}
	}
	private := isolationRequest(t, root, ctx, operator.Cookie, http.MethodGet,
		"/api/v1/ledger-operations/"+uuid.NewString(), "", nil, "", http.StatusForbidden)
	if private.Code != http.StatusForbidden {
		t.Errorf("operator private ledger operation status=%d body=%s, want 403", private.Code, private.Body.String())
	}
	accounts := isolationRequest(t, root, ctx, operator.Cookie, http.MethodGet, "/api/v1/money-accounts", "", nil, "", http.StatusForbidden)
	if accounts.Code != http.StatusForbidden {
		t.Errorf("operator money-account selector status=%d body=%s, want 403", accounts.Code, accounts.Body.String())
	}
}

// T-007-B103 (FR-008/009, ADR-031/045): a balance on one currency blocks
// removal over HTTP even when no cross-currency total can represent it.
func TestRoleRemovalWithBalanceReturnsConflict(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	email := uuid.NewString() + "@example.test"
	created, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Role removal conflict", Email: &email,
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	ledgerService := ledger.NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(ledgerService)
	_, err = ledgerService.CreateOpening(ctx, admin.Principal, ledger.OpeningCommand{RequestID: uuid.New(), PartyID: created.ID,
		Role: party.RoleCustomer, BalanceCents: 1, Currency: "ARS", EffectiveOn: f.Clock.Now().In(companyLocation(t, f)).Format("2006-01-02"),
		Description: "Blocks role removal", ConfirmResidual: true}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	root := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, nil, ledgerService),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()}, app.NewCommonMiddleware(f.Logger, true, nil))
	response := isolationRequest(t, root, ctx, admin.Cookie, http.MethodDelete,
		"/api/v1/parties/"+created.ID.String()+"/roles/customer", "", nil, "", http.StatusConflict)
	if response.Code != http.StatusConflict {
		t.Fatalf("role removal status=%d body=%s, want 409", response.Code, response.Body.String())
	}
}

func companyLocation(t *testing.T, f *e2e.Scenario) *time.Location {
	t.Helper()
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	return location
}
