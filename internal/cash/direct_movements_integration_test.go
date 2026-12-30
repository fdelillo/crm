//go:build integration

package cash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func directCostProject(t *testing.T, f *e2e.Scenario, p authz.Principal, name, currency string) project.Project {
	t.Helper()
	phone := fmt.Sprintf("11 4567-%04d", time.Now().UnixNano()%10000)
	customer, err := f.Parties.Create(context.Background(), p, party.NewParty{Name: "Cliente " + name, Kind: party.KindPerson,
		Roles: []party.Role{party.RoleCustomer}, Phones: []party.PhoneInput{{Number: phone}}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	created, err := f.Projects.Create(context.Background(), p, project.NewProject{RequestID: uuid.New(), Name: name, CustomerID: customer.ID, Currency: currency}, project.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	return created
}

func directExpenseSetup(t *testing.T) (*e2e.Scenario, authz.Principal, *Service, uuid.UUID, uuid.UUID) {
	t.Helper()
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	var accountID, categoryID uuid.UUID
	if err := f.Runner.InTenantTx(context.Background(), p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, p.TenantID).Scan(&accountID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Direct integration expense','expense') RETURNING id`, p.TenantID).Scan(&categoryID)
	}); err != nil {
		t.Fatal(err)
	}
	return f, p, openingService(f, f.Runner, audit.NewRecorder()), accountID, categoryID
}

func directExpenseInput(accountID, categoryID uuid.UUID, amount int64, allocations ...AllocationInput) DirectMovementCommand {
	return DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: time.Now().UTC().Format("2006-01-02"), AccountID: accountID,
		Amount: Money{AmountCents: amount, Currency: "ARS"}, CategoryID: categoryID, Description: "Costo directo", Allocations: allocations}
}

type failingDirectProjectLabels struct{ err error }

func (p failingDirectProjectLabels) ProjectLabelsInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]ProjectLabel, error) {
	return nil, p.err
}
func (failingDirectProjectLabels) CoversLinksOf(project.LinkSource) bool { return true }

type costBatchStats struct {
	snapshotLimits     []int
	validationLimits   []int
	validityBatchSizes []int
}

type costBatchSpyTx struct {
	db.Tx
	stats *costBatchStats
}

func (tx *costBatchSpyTx) Query(ctx context.Context, query string, args ...any) (pgx.Rows, error) {
	if strings.Contains(query, "FROM app.cash_cost_allocations a") {
		tx.stats.snapshotLimits = append(tx.stats.snapshotLimits, args[2].(int))
	}
	if strings.Contains(query, "FROM app.cash_cost_allocations WHERE") {
		tx.stats.validationLimits = append(tx.stats.validationLimits, args[2].(int))
	}
	if strings.Contains(query, "FROM app.operations o") {
		tx.stats.validityBatchSizes = append(tx.stats.validityBatchSizes, len(args[1].([]uuid.UUID)))
	}
	return tx.Tx.Query(ctx, query, args...)
}

type costBatchSpyRunner struct {
	db.TxRunner
	stats *costBatchStats
}

func (r *costBatchSpyRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		return fn(ctx, &costBatchSpyTx{Tx: tx, stats: r.stats})
	})
}

func (r *costBatchSpyRunner) InSystemTx(ctx context.Context, role db.SystemRole, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InSystemTx(ctx, role, func(ctx context.Context, tx db.Tx) error {
		return fn(ctx, &costBatchSpyTx{Tx: tx, stats: r.stats})
	})
}

// T-006-B203 (I3): cost snapshots page allocation facts and operation validity in batches of at most 1,000.
func TestDirectCostSnapshotBatchesAllocationsAndValidity(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	prj := directCostProject(t, f, p, "Batched costs", "ARS")
	var accountID uuid.UUID
	if err := f.Runner.InTenantTx(context.Background(), p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, p.TenantID).Scan(&accountID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `WITH ops AS (
			INSERT INTO app.operations (tenant_id,owner,kind,effective_on,actor_user_id)
			SELECT $1,'cash','direct_expense',current_date,$2 FROM generate_series(1,1001) RETURNING tenant_id,id
		), moves AS (
			INSERT INTO app.cash_movements (tenant_id,operation_id,account_id,line_number,direction,amount_cents,amount_currency,effective_on,classification,description)
			SELECT tenant_id,id,$3,1,'out',1,'ARS',current_date,'direct_expense','Batch fixture' FROM ops RETURNING tenant_id,id,operation_id
		)
		INSERT INTO app.cash_cost_allocations (tenant_id,movement_id,operation_id,project_id,amount_cents,amount_currency,mode,effective_on)
		SELECT tenant_id,id,operation_id,$4,1,'ARS','amount',current_date FROM moves`, p.TenantID, p.UserID, accountID, prj.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	service := openingService(f, f.Runner, audit.NewRecorder())
	var snapshot DirectCostSnapshot
	stats := &costBatchStats{}
	spy := &costBatchSpyTx{stats: stats}
	if err := f.Runner.InTenantTx(context.Background(), p.TenantID, func(ctx context.Context, tx db.Tx) error {
		spy.Tx = tx
		var err error
		snapshot, err = service.SnapshotInTx(ctx, spy, p, prj.ID, CostPageFilter{Limit: 1})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Items) != 1 || !snapshot.HasMore || len(snapshot.Totals) != 2 || snapshot.Totals[0].AmountCents != 1001 {
		t.Fatalf("snapshot = %+v; want one page item and full 1001-cent total", snapshot)
	}
	if len(stats.snapshotLimits) != 2 || stats.snapshotLimits[0] != 1000 || stats.snapshotLimits[1] != 1000 ||
		len(stats.validityBatchSizes) != 2 || stats.validityBatchSizes[0] > 1000 || stats.validityBatchSizes[1] > 1000 {
		t.Fatalf("snapshot limits=%v validity batches=%v; want 2 bounded batches", stats.snapshotLimits, stats.validityBatchSizes)
	}
	var categoryID uuid.UUID
	if err := f.Runner.InTenantTx(context.Background(), p.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Batch expense category','expense') RETURNING id`, p.TenantID).Scan(&categoryID)
	}); err != nil {
		t.Fatal(err)
	}
	validationStats := &costBatchStats{}
	validationRunner := &costBatchSpyRunner{TxRunner: f.Runner, stats: validationStats}
	validationService := openingService(f, validationRunner, audit.NewRecorder())
	if _, err := validationService.CreateExpense(context.Background(), p, directExpenseInput(accountID, categoryID, 1,
		AllocationInput{ProjectID: prj.ID, Amount: Money{AmountCents: 1, Currency: "ARS"}}), audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	for _, size := range validationStats.validityBatchSizes {
		if size > 1000 {
			t.Fatalf("validation operation validity batch size = %d; want <= 1000", size)
		}
	}
	if len(validationStats.validationLimits) != 2 || validationStats.validationLimits[0] != 1000 || validationStats.validationLimits[1] != 1000 {
		t.Fatalf("validation allocation limits = %v; want [1000 1000]", validationStats.validationLimits)
	}
}
func (p failingDirectProjectLabels) LockCostProjectsInTx(context.Context, db.Tx, authz.Principal, []uuid.UUID) ([]references.CostProject, error) {
	return nil, p.err
}

// T-006-B201 (C4/C5): foreign and archived projects are refused, while a live project in another currency is valid.
func TestDirectExpenseProjectReferenceRules(t *testing.T) {
	f, p, service, accountID, categoryID := directExpenseSetup(t)
	local := directCostProject(t, f, p, "Local", "ARS")
	foreign := directCostProject(t, f, f.B.Users["admin"].Principal, "Ajeno", "ARS")
	if _, err := service.CreateExpense(context.Background(), p, directExpenseInput(accountID, categoryID, 10,
		AllocationInput{ProjectID: foreign.ID, Amount: Money{AmountCents: 10, Currency: "ARS"}}), audit.Entry{}); !errors.Is(err, db.ErrNotFound) {
		t.Fatalf("foreign project error = %v; want not found", err)
	}
	if _, err := f.Projects.Archive(context.Background(), p, local.ID, local.Revision, project.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateExpense(context.Background(), p, directExpenseInput(accountID, categoryID, 10,
		AllocationInput{ProjectID: local.ID, Amount: Money{AmountCents: 10, Currency: "ARS"}}), audit.Entry{}); !errors.Is(err, ErrMovementInvalidState) {
		t.Fatalf("archived project error = %v; want invalid state", err)
	}
	otherCurrency := directCostProject(t, f, p, "USD project", "USD")
	if _, err := service.CreateExpense(context.Background(), p, directExpenseInput(accountID, categoryID, 10,
		AllocationInput{ProjectID: otherCurrency.ID, Amount: Money{AmountCents: 10, Currency: "ARS"}}), audit.Entry{}); err != nil {
		t.Fatalf("other-currency project allocation: %v", err)
	}
	closed := directCostProject(t, f, p, "Closed project", "ARS")
	if err := f.Runner.InTenantTx(context.Background(), p.TenantID, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE app.projects SET stage_id=(SELECT id FROM app.stages WHERE tenant_id=$1 AND name='Finalizado' AND deleted_at IS NULL LIMIT 1) WHERE tenant_id=$1 AND id=$2`, p.TenantID, closed.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateExpense(context.Background(), p, directExpenseInput(accountID, categoryID, 10,
		AllocationInput{ProjectID: closed.ID, Amount: Money{AmountCents: 10, Currency: "ARS"}}), audit.Entry{}); err != nil {
		t.Fatalf("closed project allocation: %v", err)
	}
}

// T-006-B201 (C9/C10/C11): audit failure leaves no operation; successful allocations are available through project filter.
func TestDirectExpenseRollbackAndProjectFilteredHistory(t *testing.T) {
	f, p, service, accountID, categoryID := directExpenseSetup(t)
	prj := directCostProject(t, f, p, "Auditable", "ARS")
	secondProject := directCostProject(t, f, p, "Auditable second", "ARS")
	partyID := prj.Customer.ID
	input := directExpenseInput(accountID, categoryID, 20,
		AllocationInput{ProjectID: prj.ID, Amount: Money{AmountCents: 10, Currency: "ARS"}},
		AllocationInput{ProjectID: secondProject.ID, Amount: Money{AmountCents: 10, Currency: "ARS"}})
	input.PartyID = &partyID
	broken := openingService(f, f.Runner, failingOpeningAudit{})
	if _, err := broken.CreateExpense(context.Background(), p, input, audit.Entry{}); err == nil {
		t.Fatal("audit failure accepted")
	}
	if page, err := service.MovementHistory(context.Background(), p, accountID, HistoryFilter{ProjectID: &prj.ID}); err != nil || len(page.Items) != 0 {
		t.Fatalf("history after failed audit = %+v, %v; want empty", page, err)
	}
	created, err := service.CreateExpense(context.Background(), p, input, audit.Entry{})
	if err != nil || created.OperationID == nil {
		t.Fatalf("create expense = %+v, %v", created, err)
	}
	renamed := "Auditable renombrado"
	updated, err := f.Projects.Update(context.Background(), p, prj.ID, project.ProjectChanges{ExpectedRevision: prj.Revision, Name: &renamed}, project.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Projects.Archive(context.Background(), p, prj.ID, updated.Project.Revision, project.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	renamedParty := "Cliente renombrado"
	if _, err := f.Parties.Update(context.Background(), p, partyID, party.Changes{Name: party.Patch[string]{Set: true, Value: renamedParty}}, party.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Parties.Archive(context.Background(), p, partyID, party.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	page, err := service.MovementHistory(context.Background(), p, accountID, HistoryFilter{ProjectID: &prj.ID})
	projectLabelFound := false
	if len(page.Items) == 1 {
		for _, allocation := range page.Items[0].Allocations {
			if allocation.ProjectID == prj.ID && allocation.Project.Archived && allocation.Project.Name == renamed {
				projectLabelFound = true
			}
		}
	}
	if err != nil || len(page.Items) != 1 || len(page.Items[0].Allocations) != 2 || !projectLabelFound || page.Items[0].Party == nil || !page.Items[0].Party.Archived || page.Items[0].Party.Name != renamedParty {
		t.Fatalf("project history = %+v, %v", page, err)
	}
	router := chi.NewRouter()
	RegisterRoutes(router, service, nil)
	req := httptest.NewRequest("GET", "/api/v1/operations/"+created.OperationID.String(), nil)
	req = req.WithContext(authz.WithPrincipal(req.Context(), p))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var operation CashOperation
	decodeErr := json.Unmarshal(rec.Body.Bytes(), &operation)
	operationProjectLabelFound := false
	if len(operation.CashEffects) == 1 {
		for _, allocation := range operation.CashEffects[0].Allocations {
			if allocation.ProjectID == prj.ID && allocation.Project.Name == renamed && allocation.Project.Archived {
				operationProjectLabelFound = true
			}
		}
	}
	if rec.Code != 200 || decodeErr != nil || len(operation.CashEffects) != 1 ||
		operation.CashEffects[0].Party == nil || operation.CashEffects[0].Party.Name != renamedParty || !operation.CashEffects[0].Party.Archived ||
		len(operation.CashEffects[0].Allocations) != 2 || !operationProjectLabelFound {
		t.Fatalf("GET /operations = %d %s; want current party/project labels", rec.Code, rec.Body.String())
	}
}

// T-006-B201 (C8): direct cost totals cannot exceed MaxSafeAmount.
func TestDirectExpenseProjectCostTotalBound(t *testing.T) {
	f, p, service, accountID, categoryID := directExpenseSetup(t)
	prj := directCostProject(t, f, p, "Bounded", "ARS")
	for _, amount := range []int64{MaxSafeAmount, 1} {
		input := directExpenseInput(accountID, categoryID, amount, AllocationInput{ProjectID: prj.ID, Amount: Money{AmountCents: amount, Currency: "ARS"}})
		_, err := service.CreateExpense(context.Background(), p, input, audit.Entry{})
		if amount == MaxSafeAmount && err != nil {
			t.Fatalf("max safe expense: %v", err)
		}
		if amount == 1 {
			var fields AccountFields
			if !errors.As(err, &fields) || fields["allocations"] != "out_of_range" {
				t.Fatalf("overflow expense error = %v; want allocations out_of_range", err)
			}
		}
	}
}

// T-006-B201 (C9): opposite allocation order is safe under concurrent posting.
func TestConcurrentDirectExpensesWithReverseProjectOrder(t *testing.T) {
	f, p, service, accountID, categoryID := directExpenseSetup(t)
	a := directCostProject(t, f, p, "Concurrent A", "ARS")
	b := directCostProject(t, f, p, "Concurrent B", "ARS")
	inputs := []DirectMovementCommand{
		directExpenseInput(accountID, categoryID, 20, AllocationInput{ProjectID: a.ID, Amount: Money{AmountCents: 10, Currency: "ARS"}}, AllocationInput{ProjectID: b.ID, Amount: Money{AmountCents: 10, Currency: "ARS"}}),
		directExpenseInput(accountID, categoryID, 20, AllocationInput{ProjectID: b.ID, Amount: Money{AmountCents: 10, Currency: "ARS"}}, AllocationInput{ProjectID: a.ID, Amount: Money{AmountCents: 10, Currency: "ARS"}}),
	}
	var wg sync.WaitGroup
	errs := make(chan error, len(inputs))
	for _, input := range inputs {
		wg.Add(1)
		go func(input DirectMovementCommand) {
			defer wg.Done()
			_, err := service.CreateExpense(context.Background(), p, input, audit.Entry{})
			errs <- err
		}(input)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent expense: %v", err)
		}
	}
}

// T-006-B201 (C11): label-provider failures map to 503 and missing labels fail closed as 500.
func TestDirectExpenseHistoryProjectLabelProviderFailures(t *testing.T) {
	f, p, service, accountID, categoryID := directExpenseSetup(t)
	prj := directCostProject(t, f, p, "Provider", "ARS")
	if _, err := service.CreateExpense(context.Background(), p, directExpenseInput(accountID, categoryID, 10, AllocationInput{ProjectID: prj.ID, Amount: Money{AmountCents: 10, Currency: "ARS"}}), audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		provider Projects
		want     int
	}{
		{name: "provider unavailable", provider: failingDirectProjectLabels{err: fmt.Errorf("provider down: %w", db.ErrUnavailable)}, want: 503},
		{name: "label id absent", provider: failingDirectProjectLabels{}, want: 500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			broken := NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, LabelProviders{Parties: f.Parties, Projects: tc.provider})
			router := chi.NewRouter()
			RegisterRoutes(router, broken, slog.Default())
			req := httptest.NewRequest("GET", "/api/v1/money-accounts/"+accountID.String()+"/movements?project_id="+prj.ID.String(), nil)
			req = req.WithContext(authz.WithPrincipal(req.Context(), p))
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("history status = %d, body=%s; want %d", rec.Code, rec.Body.String(), tc.want)
			}
		})
	}
}

// T-006-B201 (C2/C9): the HTTP void checkpoint keeps project identity locked after reversal.
func TestDirectExpenseVoidHTTPThenProjectIdentityChangesRejected(t *testing.T) {
	f, p, service, accountID, categoryID := directExpenseSetup(t)
	customer := directCostProject(t, f, p, "Checkpoint", "ARS")
	secondProject := directCostProject(t, f, p, "Checkpoint second project", "ARS")
	input := directExpenseInput(accountID, categoryID, 20,
		AllocationInput{ProjectID: customer.ID, Amount: Money{AmountCents: 10, Currency: "ARS"}},
		AllocationInput{ProjectID: secondProject.ID, Amount: Money{AmountCents: 10, Currency: "ARS"}})
	created, err := service.CreateExpense(context.Background(), p, input, audit.Entry{})
	if err != nil || created.OperationID == nil {
		t.Fatalf("create expense = %+v, %v", created, err)
	}
	requireCashLink := func(when string) {
		t.Helper()
		if err := f.Runner.InTenantTx(context.Background(), p.TenantID, func(ctx context.Context, tx db.Tx) error {
			state, err := NewProjectLinks().CheckIdentityChangeInTx(ctx, tx, p.TenantID, customer.ID)
			if err == nil && !state.HasCommittedLinks {
				t.Fatalf("cash guard %s: no committed links", when)
			}
			return err
		}); err != nil {
			t.Fatalf("cash guard %s: %v", when, err)
		}
	}
	requireCashLink("before void")
	router := chi.NewRouter()
	RegisterRoutes(router, service, nil)
	body := `{"request_id":"` + uuid.NewString() + `","reason":"corrección"}`
	req := httptest.NewRequest("POST", "/api/v1/operations/"+created.OperationID.String()+"/void", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(authz.WithPrincipal(req.Context(), p))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("void HTTP = %d: %s", rec.Code, rec.Body.String())
	}
	requireCashLink("after void")
	newCustomer := directCostProject(t, f, p, "Otro cliente", "ARS")
	newID := newCustomer.Customer.ID
	_, err = f.Projects.Update(context.Background(), p, customer.ID, project.ProjectChanges{ExpectedRevision: customer.Revision, CustomerID: &newID}, project.RequestMeta{})
	if !errors.Is(err, project.ErrInvalidState) {
		t.Fatalf("changing customer after allocated movement: %v, want ErrInvalidState", err)
	}
	newCurrency := "USD"
	reason := "corrección"
	_, err = f.Projects.Update(context.Background(), p, customer.ID, project.ProjectChanges{ExpectedRevision: customer.Revision, Currency: &newCurrency, CurrencyChangeReason: &reason}, project.RequestMeta{})
	if !errors.Is(err, project.ErrInvalidState) {
		t.Fatalf("changing currency after allocated movement: %v, want ErrInvalidState", err)
	}
}

// T-006-B201 (data-model 4.2): PostInTx itself refuses an archived account; 007 relies on it.
func TestPostInTxRefusesAnArchivedAccount(t *testing.T) {
	f, p, service, accountID, categoryID := directExpenseSetup(t)
	if _, err := pgtest.SuperuserPool(t).Exec(context.Background(),
		`UPDATE app.money_accounts SET archived_at = now() WHERE tenant_id=$1 AND id=$2`, p.TenantID, accountID); err != nil {
		t.Fatal(err)
	}
	date := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	err := f.Runner.InTenantTx(context.Background(), p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := lockCashBook(ctx, tx, p.TenantID, true); err != nil {
			return err
		}
		draft, err := (operation.Operations{}).CreateInTx(ctx, tx, p.TenantID, operation.OwnerCash, operation.KindDirectExpense, date, p.UserID)
		if err != nil {
			return err
		}
		_, err = service.PostInTx(ctx, tx, p, Posting{Operation: draft, Owner: operation.OwnerCash, Kind: operation.KindDirectExpense, EffectiveOn: date,
			Classification: "direct_expense", Movements: []PostingMovement{{AccountID: accountID, Direction: DirectionOut,
				Amount: Money{AmountCents: 1, Currency: "ARS"}, CategoryID: &categoryID, Description: "archived"}}})
		return err
	})
	if !errors.Is(err, ErrMovementInvalidState) {
		t.Fatalf("PostInTx on archived account = %v, want ErrMovementInvalidState", err)
	}
}
