//go:build integration

package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/ledger"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type purchaseHTTPEnv struct {
	f       *e2e.Scenario
	root    http.Handler
	ctx     context.Context
	admin   e2e.User
	ledger  *ledger.Service
	date    string
	cat     settings.Category
	supply  party.Party
	project project.Project
}

func newPurchaseHTTPEnv(t *testing.T) purchaseHTTPEnv {
	t.Helper()
	f := newCashScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	ledgerService := ledger.NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(ledgerService)
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock,
		cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	api := app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, cashService, ledgerService)
	root := app.NewRootHandler(app.RootDeps{API: api, Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()}, app.NewCommonMiddleware(f.Logger, true, nil))
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	category, err := f.Settings.CreateCategory(ctx, admin.Principal, "Purchase boundary", "expense", settings.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	supplier := createPartyAs(t, f, f.A, "Purchase boundary supplier", "11 4567-8001", party.RoleSupplier)
	customer := createPartyAs(t, f, f.A, "Purchase boundary customer", "11 4567-8002", party.RoleCustomer)
	costProject := createProjectAs(t, f, f.A, customer.ID, "Purchase boundary project")
	return purchaseHTTPEnv{f: f, root: root, ctx: ctx, admin: admin, ledger: ledgerService,
		date: f.Clock.Now().In(location).Format("2006-01-02"), cat: category, supply: supplier, project: costProject}
}

func (e purchaseHTTPEnv) postStatus(t *testing.T, supplierID uuid.UUID, amount int64, currency, date, allocations string, status int) *httptest.ResponseRecorder {
	t.Helper()
	body := fmt.Sprintf(`{"request_id":"%s","supplier_id":"%s","effective_on":"%s","purchase":{"amount":{"amount_cents":%d,"currency":"%s"},"category_id":"%s","description":"purchase boundary","allocations":%s}}`, uuid.New(), supplierID, date, amount, currency, e.cat.ID, allocations)
	return isolationRequest(t, e.root, e.ctx, e.admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", []byte(body), "", status)
}

func (e purchaseHTTPEnv) allocation(projectID uuid.UUID, amount int64, currency string) string {
	return fmt.Sprintf(`[{"project_id":"%s","amount":{"amount_cents":%d,"currency":"%s"}}]`, projectID, amount, currency)
}

// T-007-B203: the complete supplier book stays inside its safe prefix range, including retroactive entries.
func TestPurchaseBookRejectsUnsafePrefixes(t *testing.T) {
	e := newPurchaseHTTPEnv(t)
	if got := e.postStatus(t, e.supply.ID, ledger.MaxSafeAmountCents, "ARS", e.date, "[]", http.StatusCreated); got.Code != http.StatusCreated {
		t.Fatalf("first maximum purchase status=%d body=%s", got.Code, got.Body.String())
	}
	var before int64
	if err := e.f.Runner.InTenantTx(e.ctx, e.admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.purchases WHERE tenant_id=$1`, e.admin.Principal.TenantID).Scan(&before)
	}); err != nil {
		t.Fatal(err)
	}
	e.postStatus(t, e.supply.ID, ledger.MaxSafeAmountCents, "ARS", e.date, "[]", http.StatusUnprocessableEntity)
	location, err := time.LoadLocation(e.f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	retroactive := time.Date(2025, 1, 1, 0, 0, 0, 0, location).Format("2006-01-02")
	e.postStatus(t, e.supply.ID, 1, "ARS", retroactive, "[]", http.StatusUnprocessableEntity)
	var after int64
	if err := e.f.Runner.InTenantTx(e.ctx, e.admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.purchases WHERE tenant_id=$1`, e.admin.Principal.TenantID).Scan(&after)
	}); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("rejected unsafe purchases wrote rows: count %d -> %d", before, after)
	}
	summary := isolationRequest(t, e.root, e.ctx, e.admin.Cookie, http.MethodGet, "/api/v1/parties/"+e.supply.ID.String()+"/ledgers/supplier", "", nil, "", http.StatusOK)
	if summary.Code != http.StatusOK || !strings.Contains(summary.Body.String(), fmt.Sprint(ledger.MaxSafeAmountCents)) {
		t.Fatalf("book summary after rejection status=%d body=%s", summary.Code, summary.Body.String())
	}
}

// T-007-B203: cost totals are bounded by project and currency, and voided purchases release their original cost.
func TestPurchaseProjectCostLimitAndVoid(t *testing.T) {
	e := newPurchaseHTTPEnv(t)
	second := createPartyAs(t, e.f, e.f.A, "Second purchase supplier", "11 4567-8003", party.RoleSupplier)
	allocation := e.allocation(e.project.ID, ledger.MaxSafeAmountCents, "ARS")
	e.postStatus(t, e.supply.ID, ledger.MaxSafeAmountCents, "ARS", e.date, allocation, http.StatusCreated)
	e.postStatus(t, second.ID, 1, "ARS", e.date, e.allocation(e.project.ID, 1, "ARS"), http.StatusUnprocessableEntity)
	// A different project currency does not join the ARS cap and the original currency is preserved.
	usdProject := createProjectAs(t, e.f, e.f.A, e.project.Customer.ID, "USD cost boundary")
	usd, reason := "USD", "currency boundary"
	if _, err := e.f.Projects.Update(e.ctx, e.admin.Principal, usdProject.ID, project.ProjectChanges{ExpectedRevision: 1, Currency: &usd, CurrencyChangeReason: &reason}, project.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	e.postStatus(t, second.ID, 1, "ARS", e.date, e.allocation(usdProject.ID, 1, "ARS"), http.StatusCreated)

	// A maximum purchase can be voided and its cost slot reused by a new purchase.
	voidProject := createProjectAs(t, e.f, e.f.A, e.project.Customer.ID, "Void cost boundary")
	created := e.postStatus(t, e.supply.ID, ledger.MaxSafeAmountCents, "USD", e.date, e.allocation(voidProject.ID, ledger.MaxSafeAmountCents, "USD"), http.StatusCreated)
	var receipt ledger.PurchaseReceipt
	if err := json.Unmarshal(created.Body.Bytes(), &receipt); err != nil {
		t.Fatal(err)
	}
	voidBody := fmt.Sprintf(`{"request_id":"%s","reason":"replace cost"}`, uuid.New())
	isolationRequest(t, e.root, e.ctx, e.admin.Cookie, http.MethodPost, "/api/v1/operations/"+receipt.OperationID.String()+"/void", "application/json", []byte(voidBody), "", http.StatusOK)
	e.postStatus(t, second.ID, ledger.MaxSafeAmountCents, "USD", e.date, e.allocation(voidProject.ID, ledger.MaxSafeAmountCents, "USD"), http.StatusCreated)
}

// T-007-B201: percentage rounding rejects zero and a rounded sum beyond the source amount.
func TestPurchasePercentageRoundingSumIsValidated(t *testing.T) {
	e := newPurchaseHTTPEnv(t)
	customer := e.project.Customer.ID
	projects := []project.Project{e.project, createProjectAs(t, e.f, e.f.A, customer, "Rounding project two"), createProjectAs(t, e.f, e.f.A, customer, "Rounding project three")}
	allocations := make([]string, 0, len(projects))
	for _, p := range projects {
		allocations = append(allocations, fmt.Sprintf(`{"project_id":"%s","basis_points":3334}`, p.ID))
	}
	e.postStatus(t, e.supply.ID, 3, "ARS", e.date, "["+strings.Join(allocations, ",")+"]", http.StatusUnprocessableEntity)
}

// T-007-B201 (S2): costs remain in their source currency for a project in another currency.
func TestPurchaseAllowsCostAcrossProjectCurrency(t *testing.T) {
	e := newPurchaseHTTPEnv(t)
	usd, reason := "USD", "project currency"
	if _, err := e.f.Projects.Update(e.ctx, e.admin.Principal, e.project.ID, project.ProjectChanges{ExpectedRevision: 1, Currency: &usd, CurrencyChangeReason: &reason}, project.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	e.postStatus(t, e.supply.ID, 25, "ARS", e.date, e.allocation(e.project.ID, 25, "ARS"), http.StatusCreated)
}

// T-007-B204: a real purchase cost blocks client and currency changes through the composed project guard.
func TestPurchaseCostBlocksProjectIdentityChangeThroughComposition(t *testing.T) {
	e := newPurchaseHTTPEnv(t)
	e.postStatus(t, e.supply.ID, 25, "ARS", e.date, e.allocation(e.project.ID, 25, "ARS"), http.StatusCreated)
	links := app.NewProjectLinks(quote.NewProjectLinks(audit.NewRecorder(), e.f.Clock), cash.NewProjectLinks(), e.ledger)
	projects := project.NewService(project.Deps{Runner: e.f.Runner, Audit: audit.NewRecorder(), Clock: e.f.Clock, Logger: e.f.Logger,
		Pipeline: e.f.Settings, Customers: e.f.Parties, Locations: e.f.Companies, Finance: project.UnavailableFinance{},
		Costs: project.UnavailableCosts{}, Links: links, Storage: e.f.Storage})
	otherCustomer := createPartyAs(t, e.f, e.f.A, "Changed cost customer", "11 4567-8004", party.RoleCustomer)
	customerID := otherCustomer.ID
	if _, err := projects.Update(e.ctx, e.admin.Principal, e.project.ID, project.ProjectChanges{ExpectedRevision: 1, CustomerID: &customerID}, project.RequestMeta{}); err == nil {
		t.Fatal("customer changed after a purchase fixed project identity")
	}
	usd, reason := "USD", "must remain blocked"
	if _, err := projects.Update(e.ctx, e.admin.Principal, e.project.ID, project.ProjectChanges{ExpectedRevision: 1, Currency: &usd, CurrencyChangeReason: &reason}, project.RequestMeta{}); err == nil {
		t.Fatal("currency changed after a purchase fixed project identity")
	}
}

type purchaseCommitBarrierRunner struct {
	db.TxRunner
	requestID uuid.UUID
	started   chan struct{}
	release   chan struct{}
	armed     sync.Once
}

func (r *purchaseCommitBarrierRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		if err := fn(ctx, tx); err != nil {
			return err
		}
		var wrote bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app.operation_commands WHERE request_id=$1)`, r.requestID).Scan(&wrote); err != nil {
			return err
		}
		if wrote {
			r.armed.Do(func() {
				close(r.started)
				select {
				case <-r.release:
				case <-ctx.Done():
				}
			})
		}
		return nil
	})
}

// T-007-B203: both requests miss the initial receipt lookup; the second reaches the unique request constraint and reconciles after the first commit.
func TestPurchaseRequestCollisionReconcilesToConflict(t *testing.T) {
	e := newPurchaseHTTPEnv(t)
	secondSupplier := createPartyAs(t, e.f, e.f.A, "Collision supplier", "11 4567-8005", party.RoleSupplier)
	secondCategory, err := e.f.Settings.CreateCategory(e.ctx, e.admin.Principal, "Collision expense", "expense", settings.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	requestID := uuid.New()
	barrier := &purchaseCommitBarrierRunner{TxRunner: e.f.Runner, requestID: requestID, started: make(chan struct{}), release: make(chan struct{})}
	service := ledger.NewService(barrier, audit.NewRecorder(), e.f.Parties, e.f.Companies, e.f.Users, e.f.Clock)
	service.SetPurchaseCategories(e.f.Settings)
	service.SetCostProjects(e.f.Projects)
	e.f.Parties.SetRoleBalances(service)
	api := app.BuildAPIRouter(e.f.Users, e.f.Companies, e.f.Settings, e.f.Parties, e.f.Projects, e.f.Quotes, e.f.Clock, e.f.Logger, nil, service)
	root := app.NewRootHandler(app.RootDeps{API: api, Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()}, app.NewCommonMiddleware(e.f.Logger, true, nil))
	makeBody := func(supplierID, categoryID uuid.UUID, description string) []byte {
		return []byte(fmt.Sprintf(`{"request_id":"%s","supplier_id":"%s","effective_on":"%s","purchase":{"amount":{"amount_cents":10,"currency":"ARS"},"category_id":"%s","description":"%s","allocations":[]}}`, requestID, supplierID, e.date, categoryID, description))
	}
	firstDone := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/purchases", strings.NewReader(string(makeBody(e.supply.ID, e.cat.ID, "first"))))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(e.admin.Cookie)
		rec := httptest.NewRecorder()
		root.ServeHTTP(rec, req)
		firstDone <- rec
	}()
	select {
	case <-barrier.started:
	case <-time.After(10 * time.Second):
		t.Fatal("first purchase did not reach the pre-commit barrier")
	}
	secondDone := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/purchases", strings.NewReader(string(makeBody(secondSupplier.ID, secondCategory.ID, "second"))))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(e.admin.Cookie)
		rec := httptest.NewRecorder()
		root.ServeHTTP(rec, req)
		secondDone <- rec
	}()
	conn, err := pgx.Connect(e.ctx, pgtest.AppURL(t))
	if err != nil {
		close(barrier.release)
		t.Fatal(err)
	}
	defer conn.Close(e.ctx)
	deadline := time.Now().Add(10 * time.Second)
	for {
		var waiting bool
		if err := conn.QueryRow(e.ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE wait_event_type='Lock' AND query ILIKE '%operation_commands%')`).Scan(&waiting); err != nil {
			close(barrier.release)
			t.Fatal(err)
		}
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			close(barrier.release)
			t.Fatal("second request did not wait on the request_id uniqueness lock")
		}
		time.Sleep(10 * time.Millisecond)
	}
	close(barrier.release)
	first := <-firstDone
	second := <-secondDone
	if first.Code != http.StatusCreated || second.Code != http.StatusConflict {
		t.Fatalf("request collision statuses=%d/%d bodies=%s / %s; want 201/409", first.Code, second.Code, first.Body.String(), second.Body.String())
	}
}

type purchaseUncertainRoleRunner struct {
	db.TxRunner
	partyID uuid.UUID
	calls   atomic.Int32
	locked  chan struct{}
	release chan struct{}
}

func (r *purchaseUncertainRoleRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	if r.calls.Add(1) != 1 {
		return r.TxRunner.InTenantTx(ctx, tenantID, fn)
	}
	err := r.TxRunner.InTenantTx(ctx, tenantID, fn)
	if err != nil {
		return err
	}
	go func() {
		_ = r.TxRunner.InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT id FROM app.party_roles WHERE tenant_id=$1 AND party_id=$2 AND role='supplier' FOR NO KEY UPDATE`, tenantID, r.partyID); err != nil {
				return err
			}
			close(r.locked)
			<-r.release
			return nil
		})
	}()
	<-r.locked
	return db.ErrUnavailable
}

// T-007-B203: an uncertain purchase commit reconciles only after its pre-existing supplier role lock is released.
func TestPurchaseReconciliationWaitsForSupplierRoleLock(t *testing.T) {
	e := newPurchaseHTTPEnv(t)
	runner := &purchaseUncertainRoleRunner{TxRunner: e.f.Runner, partyID: e.supply.ID, locked: make(chan struct{}), release: make(chan struct{})}
	service := ledger.NewService(runner, audit.NewRecorder(), e.f.Parties, e.f.Companies, e.f.Users, e.f.Clock)
	service.SetPurchaseCategories(e.f.Settings)
	service.SetCostProjects(e.f.Projects)
	input := ledger.PurchaseCommand{RequestID: uuid.New(), SupplierID: e.supply.ID, EffectiveOn: e.date, AmountCents: 10, Currency: "ARS", CategoryID: e.cat.ID, Description: "uncertain purchase reconciliation"}
	result := make(chan struct {
		receipt ledger.PurchaseReceipt
		err     error
	}, 1)
	go func() {
		receipt, err := service.CreatePurchase(e.ctx, e.admin.Principal, input, audit.Entry{})
		result <- struct {
			receipt ledger.PurchaseReceipt
			err     error
		}{receipt, err}
	}()
	conn, err := pgx.Connect(e.ctx, pgtest.AppURL(t))
	if err != nil {
		close(runner.release)
		t.Fatal(err)
	}
	defer conn.Close(e.ctx)
	deadline := time.Now().Add(10 * time.Second)
	for {
		var waiting bool
		if err := conn.QueryRow(e.ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE wait_event_type='Lock' AND query ILIKE '%party_roles%')`).Scan(&waiting); err != nil {
			close(runner.release)
			t.Fatal(err)
		}
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			close(runner.release)
			t.Fatal("purchase reconciliation did not wait for the supplier role lock")
		}
		time.Sleep(10 * time.Millisecond)
	}
	close(runner.release)
	select {
	case got := <-result:
		if got.err != nil || got.receipt.RequestID != input.RequestID || runner.calls.Load() < 2 {
			t.Fatalf("reconciled receipt=%+v err=%v runner calls=%d", got.receipt, got.err, runner.calls.Load())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("purchase reconciliation did not complete after role lock release")
	}
}
