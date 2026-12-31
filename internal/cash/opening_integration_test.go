//go:build integration

package cash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/industrytemplate"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/testsupport/contract"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type failingOpeningAudit struct{}

func (failingOpeningAudit) Record(context.Context, db.Tx, audit.Entry) error {
	return errors.New("injected audit failure")
}

type failingCashMatches struct{ calls int }

func (*failingCashMatches) Available() bool { return true }
func (f *failingCashMatches) ReleaseCashMatchesInTx(context.Context, db.Tx, authz.Principal, []uuid.UUID, uuid.UUID) error {
	f.calls++
	return errors.New("injected reconciliation failure")
}

// T-006-B403 (V6): a reconciliation participant fails inside the void transaction and leaves no tombstone or receipt.
func TestVoidReconciliationFailureRollsBack(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	created, err := service.CreateAccount(ctx, p, openingCommand(uuid.New(), "Reconciliation rollback"), audit.Entry{})
	if err != nil || created.OperationID == nil || created.AccountID == nil {
		t.Fatalf("create account: receipt=%+v err=%v", created, err)
	}
	participant := &failingCashMatches{}
	if err := service.SetReconciliations(participant, true); err != nil {
		t.Fatal(err)
	}
	requestID := uuid.New()
	if _, err := service.VoidOperation(ctx, p, *created.OperationID, VoidCommand{RequestID: requestID, Reason: "Corrección"}, audit.Entry{}); err == nil {
		t.Fatal("void succeeded despite failing reconciliation")
	}
	if participant.calls != 1 {
		t.Fatalf("reconciliation calls=%d, want 1", participant.calls)
	}
	var tombstones, commands int
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM app.operation_voids WHERE tenant_id=$1 AND operation_id=$2),
			(SELECT count(*) FROM app.operation_commands WHERE tenant_id=$1 AND request_id=$3)`,
			p.TenantID, *created.OperationID, requestID).Scan(&tombstones, &commands)
	}); err != nil {
		t.Fatal(err)
	}
	if tombstones != 0 || commands != 0 {
		t.Fatalf("partial void: tombstones=%d commands=%d", tombstones, commands)
	}
}

// T-006-B201 (C1): voiding an income reports negative_balance when its reversal leaves the account below zero.
func TestVoidingIncomeReportsNegativeBalanceWarning(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	var accountID, incomeCategoryID, expenseCategoryID uuid.UUID
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, p.TenantID).Scan(&accountID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Ingreso para anular negativo','income') RETURNING id`, p.TenantID).Scan(&incomeCategoryID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Gasto para anular ingreso','expense') RETURNING id`, p.TenantID).Scan(&expenseCategoryID)
	}); err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock,
		LabelProviders{Parties: f.Parties, Projects: f.Projects})
	date := time.Now().UTC().Format("2006-01-02")
	income, err := service.CreateIncome(ctx, p, DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: date, AccountID: accountID,
		Amount: Money{AmountCents: 100, Currency: "ARS"}, CategoryID: incomeCategoryID, Description: "Ingreso"}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateExpense(ctx, p, DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: date, AccountID: accountID,
		Amount: Money{AmountCents: 150, Currency: "ARS"}, CategoryID: expenseCategoryID, Description: "Gasto"}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	voided, err := service.VoidOperation(ctx, p, *income.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "Corrección"}, audit.Entry{})
	if err != nil || !slices.Equal(voided.Warnings, []string{"negative_balance"}) || len(voided.AccountRevisions) != 1 {
		t.Fatalf("voided income receipt = %+v, %v; want revision and negative_balance", voided, err)
	}
}

// T-006-B401 (V6): an injected audit failure rolls back the tombstone and keeps the opening balance live.
func TestVoidAuditFailureRollsBackTombstoneAndCashEffects(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	command := openingCommand(uuid.New(), "V6 void audit failure")
	created, err := openingService(f, f.Runner, audit.NewRecorder()).CreateAccount(ctx, p, command, audit.Entry{})
	if err != nil || created.OperationID == nil || created.AccountID == nil {
		t.Fatalf("create account: receipt=%+v err=%v", created, err)
	}
	broken := openingService(f, f.Runner, failingOpeningAudit{})
	if _, err := broken.VoidOperation(ctx, p, *created.OperationID,
		VoidCommand{RequestID: uuid.New(), Reason: "Corrección"}, audit.Entry{}); err == nil {
		t.Fatal("void succeeded despite injected audit failure")
	}
	account, err := openingService(f, f.Runner, audit.NewRecorder()).GetAccount(ctx, p, *created.AccountID, nil)
	if err != nil || account.Balance.AmountCents != command.OpeningBalance.AmountCents {
		t.Fatalf("account after failed void = %+v, %v; want original balance %d", account, err, command.OpeningBalance.AmountCents)
	}
	var voids int
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.operation_voids WHERE tenant_id=$1 AND operation_id=$2`,
			p.TenantID, *created.OperationID).Scan(&voids)
	}); err != nil {
		t.Fatal(err)
	}
	if voids != 0 {
		t.Fatalf("void tombstones after audit failure = %d, want 0", voids)
	}
}

// T-006-B401 (V7): concurrent void requests serialize under CashBook and retain one tombstone/audit.
func TestConcurrentVoidsCreateOneTombstone(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	created, err := openingService(f, f.Runner, audit.NewRecorder()).CreateAccount(ctx, p,
		openingCommand(uuid.New(), "V7 concurrent void"), audit.Entry{})
	if err != nil || created.OperationID == nil {
		t.Fatalf("create account: receipt=%+v err=%v", created, err)
	}
	service := openingService(f, f.Runner, audit.NewRecorder())
	errs := make(chan error, 2)
	for _, reason := range []string{"Corrección A", "Corrección B"} {
		go func(reason string) {
			_, err := service.VoidOperation(ctx, p, *created.OperationID,
				VoidCommand{RequestID: uuid.New(), Reason: reason}, audit.Entry{})
			errs <- err
		}(reason)
	}
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatalf("concurrent void: %v", err)
		}
	}
	var voids, audits int
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM app.operation_voids WHERE tenant_id=$1 AND operation_id=$2),
			(SELECT count(*) FROM app.audit_log WHERE tenant_id=$1 AND action='cash.operation_voided' AND target_id=$2)`,
			p.TenantID, *created.OperationID).Scan(&voids, &audits)
	}); err != nil {
		t.Fatal(err)
	}
	if voids != 1 || audits != 1 {
		t.Fatalf("concurrent void effects: tombstones=%d audits=%d; want one each", voids, audits)
	}
}

// T-006-B401 (V9): permission wins before lookup, and a foreign operation is 404 for an authorized principal.
func TestVoidBoundaryDoesNotRevealForeignOperation(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	adminA := f.A.Users["admin"].Principal
	created, err := openingService(f, f.Runner, audit.NewRecorder()).CreateAccount(ctx, adminA,
		openingCommand(uuid.New(), "V9 tenant boundary"), audit.Entry{})
	if err != nil || created.OperationID == nil {
		t.Fatalf("create operation: receipt=%+v err=%v", created, err)
	}
	service := openingService(f, f.Runner, audit.NewRecorder())
	operatorB := f.B.Users["operator"].Principal
	if _, err := service.VoidOperation(ctx, operatorB, *created.OperationID,
		VoidCommand{RequestID: uuid.New(), Reason: "Corrección"}, audit.Entry{}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("operator foreign void = %v; want forbidden before tenant lookup", err)
	}
	adminB := f.B.Users["admin"].Principal
	if _, err := service.VoidOperation(ctx, adminB, *created.OperationID,
		VoidCommand{RequestID: uuid.New(), Reason: "Corrección"}, audit.Entry{}); !errors.Is(err, db.ErrNotFound) {
		t.Fatalf("authorized foreign void = %v; want not found", err)
	}
}

type uncertainOpeningRunner struct {
	db.TxRunner
	calls         int
	failReconcile bool
	commitCall    int
}

type preCallbackErrorRunner struct {
	db.TxRunner
	calls int
}

type openingQuerySpyTx struct {
	db.Tx
	openingQueries  int
	validityQueries int
}

func (tx *openingQuerySpyTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if strings.Contains(sql, "FROM app.cash_openings") {
		tx.openingQueries++
	}
	if strings.Contains(sql, "FROM app.operations o") {
		tx.validityQueries++
	}
	return tx.Tx.Query(ctx, sql, args...)
}

type openingQuerySpyRunner struct {
	db.TxRunner
	openingQueries  int
	validityQueries int
}

func (r *openingQuerySpyRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		spy := &openingQuerySpyTx{Tx: tx}
		if err := fn(ctx, spy); err != nil {
			return err
		}
		r.openingQueries += spy.openingQueries
		r.validityQueries += spy.validityQueries
		return nil
	})
}

func (r *openingQuerySpyRunner) InSystemTx(ctx context.Context, role db.SystemRole, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InSystemTx(ctx, role, fn)
}

func (r *preCallbackErrorRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	r.calls++
	if r.calls == 1 {
		return db.ErrUnavailable
	}
	return r.TxRunner.InTenantTx(ctx, tenantID, fn)
}

func (r *uncertainOpeningRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	r.calls++
	commitCall := r.commitCall
	if commitCall == 0 {
		commitCall = 1
	}
	if r.calls == commitCall+1 && r.failReconcile {
		return db.ErrUnavailable
	}
	err := r.TxRunner.InTenantTx(ctx, tenantID, fn)
	if r.calls == commitCall && err == nil {
		return db.ErrUnavailable
	}
	return err
}

func (r *uncertainOpeningRunner) InSystemTx(ctx context.Context, role db.SystemRole, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InSystemTx(ctx, role, fn)
}

// cashSeeder runs the settings seeder and then the cash seeder, as registration does, so every
// scenario company owns the CashBook row that all cash writers lock.
type cashSeeder struct{ settings industrytemplate.Seeder }

func (s cashSeeder) Seed(ctx context.Context, tx db.Tx, input industrytemplate.SeedInput) error {
	if err := s.settings.Seed(ctx, tx, input); err != nil {
		return err
	}
	return Seeder{}.Seed(ctx, tx, input)
}

func newCashScenario(t *testing.T) *e2e.Scenario {
	t.Helper()
	return e2e.NewWithSeeder(t, pgtest.AppPool(t), cashSeeder{settings: settings.NewTemplateSeeder(clock.Real{})})
}

func openingService(f *e2e.Scenario, runner db.TxRunner, recorder audit.Recorder) *Service {
	return NewService(runner, recorder, f.Companies, f.Users, f.Settings, f.Clock, LabelProviders{Parties: f.Parties, Projects: f.Projects})
}

func openingCommand(requestID uuid.UUID, name string) CreateAccountCommand {
	return CreateAccountCommand{RequestID: requestID, Name: name, Type: "bank", Currency: "USD",
		OpeningBalance: Money{AmountCents: 12345, Currency: "USD"}, OpeningDate: time.Now().UTC().Format("2006-01-02")}
}

// T-006-B201 (C1, C2): a direct income posts the exact signed cash effect and is fully voidable.
func TestDirectIncomePostsAndVoidsThroughService(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	var accountID, categoryID uuid.UUID
	err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, p.TenantID).Scan(&accountID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Ingreso directo prueba','income') RETURNING id`, p.TenantID).Scan(&categoryID)
	})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock,
		LabelProviders{Parties: f.Parties, Projects: f.Projects})
	input := DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: time.Now().UTC().Format("2006-01-02"), AccountID: accountID,
		Amount: Money{AmountCents: 251, Currency: "ARS"}, CategoryID: categoryID, Description: "Ingreso directo"}
	created, err := service.CreateIncome(ctx, p, input, audit.Entry{})
	if err != nil || created.OperationID == nil {
		t.Fatalf("CreateIncome = %+v, %v", created, err)
	}
	if replay, err := service.CreateIncome(ctx, p, input, audit.Entry{}); err != nil || replay.OperationID == nil || *replay.OperationID != *created.OperationID {
		t.Fatalf("income replay = %+v, %v", replay, err)
	}
	account, err := service.GetAccount(ctx, p, accountID, nil)
	if err != nil || account.Balance.AmountCents != 251 {
		t.Fatalf("balance after income = %+v, %v", account.Balance, err)
	}
	voided, err := service.VoidOperation(ctx, p, *created.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "corrección"}, audit.Entry{})
	if err != nil || voided.OperationID == nil {
		t.Fatalf("void direct income = %+v, %v", voided, err)
	}
	account, err = service.GetAccount(ctx, p, accountID, nil)
	if err != nil || account.Balance.AmountCents != 0 {
		t.Fatalf("balance after void = %+v, %v", account.Balance, err)
	}
	bad := input
	bad.RequestID = uuid.New()
	bad.Amount = Money{AmountCents: 10, Currency: "ARS"}
	bad.CategoryID = uuid.New()
	if _, err := service.CreateIncome(ctx, p, bad, audit.Entry{}); !errors.Is(err, db.ErrNotFound) {
		t.Fatalf("missing category error = %v, want not found", err)
	}
}

// T-006-B201 (C1): direct expense receipts persist their exact revision and negative-balance warning across replay.
func TestDirectExpenseReceiptReportsRevisionAndNegativeBalance(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	var accountID, categoryID uuid.UUID
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, p.TenantID).Scan(&accountID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Gasto negativo prueba','expense') RETURNING id`, p.TenantID).Scan(&categoryID)
	}); err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock,
		LabelProviders{Parties: f.Parties, Projects: f.Projects})
	before, err := service.GetAccount(ctx, p, accountID, nil)
	if err != nil {
		t.Fatal(err)
	}
	input := DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: time.Now().UTC().Format("2006-01-02"), AccountID: accountID,
		Amount: Money{AmountCents: 250, Currency: "ARS"}, CategoryID: categoryID, Description: "Gasto negativo"}
	created, err := service.CreateExpense(ctx, p, input, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	if len(created.AccountRevisions) != 1 || created.AccountRevisions[0].AccountID != accountID ||
		created.AccountRevisions[0].ActivityRevision != before.ActivityRevision+1 || !slices.Equal(created.Warnings, []string{"negative_balance"}) {
		t.Fatalf("expense receipt = %+v; want one exact revision and negative_balance", created)
	}
	replay, err := service.CreateExpense(ctx, p, input, audit.Entry{})
	if err != nil || !reflect.DeepEqual(replay, created) {
		t.Fatalf("expense replay = %+v, %v; want identical to %+v", replay, err, created)
	}
}

// T-006-B201 (C1, C2): voiding an earlier income must reject a later per-account prefix overflow.
func TestDirectVoidRejectsUnsafeChronologicalPrefix(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	var accountID, incomeCategoryID, expenseCategoryID uuid.UUID
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, p.TenantID).Scan(&accountID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Ingreso prefijo void','income') RETURNING id`, p.TenantID).Scan(&incomeCategoryID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Gasto prefijo void','expense') RETURNING id`, p.TenantID).Scan(&expenseCategoryID)
	}); err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock,
		LabelProviders{Parties: f.Parties, Projects: f.Projects})
	date := time.Now().UTC().Format("2006-01-02")
	amount := Money{AmountCents: MaxSafeAmount, Currency: "ARS"}
	_, err := service.CreateExpense(ctx, p, DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: date, AccountID: accountID,
		Amount: amount, CategoryID: expenseCategoryID, Description: "gasto uno"}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	income, err := service.CreateIncome(ctx, p, DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: date, AccountID: accountID,
		Amount: amount, CategoryID: incomeCategoryID, Description: "ingreso uno"}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateExpense(ctx, p, DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: date, AccountID: accountID,
		Amount: amount, CategoryID: expenseCategoryID, Description: "gasto dos"}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateIncome(ctx, p, DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: date, AccountID: accountID,
		Amount: amount, CategoryID: incomeCategoryID, Description: "ingreso dos"}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.VoidOperation(ctx, p, *income.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "rango"}, audit.Entry{}); !errors.Is(err, ErrVoidBalanceRange) {
		t.Fatalf("void error=%v; want ErrVoidBalanceRange", err)
	}
}

// T-006-B201 (C1, C8): retroactive posting is rejected when it makes an intermediate chronological prefix unsafe.
func TestDirectRetroactivePostingChecksChronologicalPrefixes(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	service := NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock,
		LabelProviders{Parties: f.Parties, Projects: f.Projects})
	account, err := service.CreateAccount(ctx, p, CreateAccountCommand{RequestID: uuid.New(), Name: "Cuenta prefijos", Type: "bank", Currency: "ARS",
		OpeningBalance: Money{AmountCents: MaxSafeAmount, Currency: "ARS"}, OpeningDate: "2026-12-01"}, audit.Entry{})
	if err != nil || account.AccountID == nil {
		t.Fatalf("CreateAccount = %+v, %v", account, err)
	}
	var incomeCategoryID, expenseCategoryID uuid.UUID
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Ingreso prefijos','income') RETURNING id`, p.TenantID).Scan(&incomeCategoryID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Gasto prefijos','expense') RETURNING id`, p.TenantID).Scan(&expenseCategoryID)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateExpense(ctx, p, DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: "2026-12-03", AccountID: *account.AccountID,
		Amount: Money{AmountCents: MaxSafeAmount, Currency: "ARS"}, CategoryID: expenseCategoryID, Description: "Compensa saldo"}, audit.Entry{}); err != nil {
		t.Fatalf("later expense = %v", err)
	}
	_, err = service.CreateIncome(ctx, p, DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: "2026-12-02", AccountID: *account.AccountID,
		Amount: Money{AmountCents: 1, Currency: "ARS"}, CategoryID: incomeCategoryID, Description: "Retroactivo"}, audit.Entry{})
	var fields AccountFields
	if !errors.As(err, &fields) || fields["amount"] != "out_of_range" {
		t.Fatalf("retroactive income error = %v, want amount out_of_range", err)
	}
}

// T-006-B105 (A14–A17): current_opening follows opening tombstone validity in account and panel responses.
func TestCurrentOpeningTracksCreationAndVoid(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	service := openingService(f, f.Runner, audit.NewRecorder())
	p := f.A.Users["admin"].Principal
	input := openingCommand(uuid.New(), "Banco apertura vigente")
	input.OpeningBalance.AmountCents = -250
	created, err := service.CreateAccount(ctx, p, input, audit.Entry{})
	if err != nil || created.AccountID == nil || created.OperationID == nil {
		t.Fatalf("CreateAccount = %+v, %v", created, err)
	}
	account, err := service.GetAccount(ctx, p, *created.AccountID, nil)
	if err != nil || account.CurrentOpening == nil || account.CurrentOpening.OperationID != *created.OperationID || account.CurrentOpening.Balance.AmountCents != -250 {
		t.Fatalf("GetAccount current_opening = %+v, %v", account.CurrentOpening, err)
	}
	page, err := service.AccountPanel(ctx, p, PanelFilter{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range page.Items {
		if item.ID == *created.AccountID {
			found = item.CurrentOpening != nil && item.CurrentOpening.OperationID == *created.OperationID
		}
	}
	if !found {
		t.Fatal("panel did not return the current opening")
	}
	if _, err := service.VoidOperation(ctx, p, *created.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "corrección"}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	account, err = service.GetAccount(ctx, p, *created.AccountID, nil)
	if err != nil || account.CurrentOpening != nil {
		t.Fatalf("GetAccount after void current_opening = %+v, %v; want null", account.CurrentOpening, err)
	}
}

// T-006-B105 (A15): the seeded/backfilled default cash account has no explicit current opening.
func TestSeededDefaultCashHasNoCurrentOpening(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	var accountID uuid.UUID
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, p.TenantID).Scan(&accountID)
	}); err != nil {
		t.Fatal(err)
	}
	account, err := service.GetAccount(ctx, p, accountID, nil)
	if err != nil || account.CurrentOpening != nil || account.OpeningDate != nil {
		t.Fatalf("seeded default cash = %+v, %v; want no opening date or current opening", account, err)
	}
	page, err := service.AccountPanel(ctx, p, PanelFilter{Limit: 100, Archived: "include"})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range page.Items {
		if item.ID == accountID && item.CurrentOpening != nil {
			t.Fatalf("seeded default cash panel current_opening = %+v; want null", item.CurrentOpening)
		}
	}
}

// T-006-B105 (A14–A19), T-006-B402: signed openings and void replay exercise cash's full participant protocol.
func TestCurrentOpeningContractAcrossCurrencyZeroAndVoidReplay(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	service := openingService(f, f.Runner, audit.NewRecorder())
	p := f.A.Users["admin"].Principal
	for _, tc := range []struct {
		name, currency string
		amount         int64
	}{
		{"positivo ARS", "ARS", 250},
		{"negativo USD", "USD", -375},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := openingCommand(uuid.New(), "Cuenta "+tc.name)
			input.Currency = tc.currency
			input.OpeningBalance = Money{AmountCents: tc.amount, Currency: tc.currency}
			created, err := service.CreateAccount(ctx, p, input, audit.Entry{})
			if err != nil || created.AccountID == nil || created.OperationID == nil {
				t.Fatalf("create = %+v, %v", created, err)
			}
			past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
			account, err := service.GetAccount(ctx, p, *created.AccountID, &past)
			if err != nil || account.CurrentOpening == nil || account.CurrentOpening.OperationID != *created.OperationID ||
				account.CurrentOpening.Balance != input.OpeningBalance || account.CurrentOpening.EffectiveOn != input.OpeningDate {
				t.Fatalf("historical account current_opening = %+v, %v", account.CurrentOpening, err)
			}
			page, err := service.MovementHistory(ctx, p, *created.AccountID, HistoryFilter{Limit: 20})
			if err != nil || len(page.Items) != 1 || page.Items[0].OperationID != *created.OperationID || page.Items[0].Party != nil {
				t.Fatalf("opening history = %+v, %v; want opening with null party", page.Items, err)
			}
			operationView, err := service.GetOperation(ctx, p, *created.OperationID)
			if err != nil || len(operationView.CashEffects) != 1 || operationView.CashEffects[0].Party != nil {
				t.Fatalf("opening operation = %+v, %v; want one effect with null party", operationView.CashEffects, err)
			}
			void := VoidCommand{RequestID: uuid.New(), Reason: "corrección"}
			if _, err := service.VoidOperation(ctx, p, *created.OperationID, void, audit.Entry{}); err != nil {
				t.Fatal(err)
			}
			if _, err := service.VoidOperation(ctx, p, *created.OperationID, void, audit.Entry{}); err != nil {
				t.Fatalf("same void replay = %v", err)
			}
			if _, err := service.VoidOperation(ctx, p, *created.OperationID, VoidCommand{RequestID: void.RequestID, Reason: ""}, audit.Entry{}); !errors.Is(err, ErrCommandConflict) {
				t.Fatalf("same request with invalid changed reason = %v; want request conflict", err)
			}
			// A new request on an already voided operation is a successful no-op (contract, A7/A16).
			noop, err := service.VoidOperation(ctx, p, *created.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "otra"}, audit.Entry{})
			if err != nil || len(noop.AccountRevisions) != 0 {
				t.Fatalf("new void request after tombstone = %+v, %v; want no-op without revisions", noop, err)
			}
			account, err = service.GetAccount(ctx, p, *created.AccountID, nil)
			if err != nil || account.CurrentOpening != nil {
				t.Fatalf("voided current_opening = %+v, %v; want null", account.CurrentOpening, err)
			}
			account, err = service.GetAccount(ctx, p, *created.AccountID, &past)
			if err != nil || account.CurrentOpening != nil {
				t.Fatalf("voided historical current_opening = %+v, %v; want null regardless of as_of", account.CurrentOpening, err)
			}
			panel, err := service.AccountPanel(ctx, p, PanelFilter{Limit: 100, Archived: "include"})
			if err != nil {
				t.Fatal(err)
			}
			for _, item := range panel.Items {
				if item.ID == *created.AccountID && item.CurrentOpening != nil {
					t.Fatalf("panel after void current_opening = %+v; want null", item.CurrentOpening)
				}
			}
		})
	}
	zero := openingCommand(uuid.New(), "Cuenta cero")
	zero.OpeningBalance = Money{Currency: zero.Currency}
	created, err := service.CreateAccount(ctx, p, zero, audit.Entry{})
	if err != nil || created.OperationID != nil {
		t.Fatalf("zero opening = %+v, %v; want account without opening operation", created, err)
	}
	account, err := service.GetAccount(ctx, p, *created.AccountID, nil)
	if err != nil || account.CurrentOpening != nil {
		t.Fatalf("zero current_opening = %+v, %v; want null", account.CurrentOpening, err)
	}
}

// T-006-B105 (A19): real HTTP bytes for account, panel, history and operation follow the canonical contract.
func TestCurrentOpeningHTTPResponsesMatchContract(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	service := openingService(f, f.Runner, audit.NewRecorder())
	p := f.A.Users["admin"].Principal
	input := openingCommand(uuid.New(), "Banco bytes")
	created, err := service.CreateAccount(ctx, p, input, audit.Entry{})
	if err != nil || created.AccountID == nil || created.OperationID == nil {
		t.Fatalf("create = %+v, %v", created, err)
	}
	router := chi.NewRouter()
	RegisterRoutes(router, service, nil)
	validator := contract.Default(t)
	paths := []string{
		"/api/v1/money-accounts/" + created.AccountID.String(),
		"/api/v1/money-accounts?limit=100&archived=include",
		"/api/v1/money-accounts/" + created.AccountID.String() + "/movements?limit=20",
		"/api/v1/operations/" + created.OperationID.String(),
	}
	for _, path := range paths {
		req := httptest.NewRequest("GET", "http://example.test"+path, nil)
		req = req.WithContext(authz.WithPrincipal(req.Context(), p))
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)
		if recorder.Code != 200 {
			t.Fatalf("GET %s = %d: %s", path, recorder.Code, recorder.Body.String())
		}
		contractRequest := req.Clone(req.Context())
		contractRequest.URL.Path = strings.TrimPrefix(contractRequest.URL.Path, "/api/v1")
		if err := validator.CheckResponse(contractRequest, recorder.Result()); err != nil {
			t.Fatalf("GET %s response violates OpenAPI: %v; bytes=%s", path, err, recorder.Body.String())
		}
		var body map[string]json.RawMessage
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
			t.Fatalf("GET %s returned invalid JSON: %v", path, err)
		}
		if path == paths[0] {
			if _, ok := body["current_opening"]; !ok {
				t.Fatalf("account bytes lack current_opening: %s", recorder.Body.String())
			}
		}
	}
}

// T-006-B105 (A18): two live opening rows for one account fail closed as an integrity error.
func TestCurrentOpeningDuplicateLiveRowsFailClosed(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	service := openingService(f, f.Runner, audit.NewRecorder())
	p := f.A.Users["admin"].Principal
	first, err := service.CreateAccount(ctx, p, openingCommand(uuid.New(), "Cuenta destino"), audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.CreateAccount(ctx, p, openingCommand(uuid.New(), "Cuenta origen"), audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		var operationID uuid.UUID
		if err := tx.QueryRow(ctx, `INSERT INTO app.operations (tenant_id, owner, kind, effective_on, actor_user_id)
			SELECT tenant_id, owner, kind, effective_on, actor_user_id FROM app.operations
			WHERE tenant_id = $1 AND id = $2 RETURNING id`, p.TenantID, *second.OperationID).Scan(&operationID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO app.cash_openings (tenant_id, operation_id, account_id, signed_balance_cents, currency, effective_on)
			SELECT tenant_id, $2, $3, signed_balance_cents, currency, effective_on FROM app.cash_openings
			WHERE tenant_id = $1 AND account_id = $4`, p.TenantID, operationID, *first.AccountID, *second.AccountID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.GetAccount(ctx, p, *first.AccountID, nil); !errors.Is(err, ErrOpeningIntegrity) {
		t.Fatalf("corrupt current opening read = %v; want ErrOpeningIntegrity", err)
	}
}

// T-006-B105 (A17): a 100-account page uses one opening query and two validity batches (balances and
// current openings), never one per account, including voided openings.
func TestCurrentOpeningPanelBatchUsesOnePageAndValidityQuery(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	base := openingCommand(uuid.New(), "Cuenta apertura 000")
	first, err := openingService(f, f.Runner, audit.NewRecorder()).CreateAccount(ctx, admin, base, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	voided, err := openingService(f, f.Runner, audit.NewRecorder()).CreateAccount(ctx, admin, openingCommand(uuid.New(), "Cuenta apertura 001"), audit.Entry{})
	if err != nil || voided.OperationID == nil {
		t.Fatalf("second opening create = %+v, %v", voided, err)
	}
	if _, err := openingService(f, f.Runner, audit.NewRecorder()).VoidOperation(ctx, admin, *voided.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "prueba"}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	for i := 2; i < 100; i++ {
		input := openingCommand(uuid.New(), fmt.Sprintf("Cuenta apertura %03d", i))
		input.OpeningBalance = Money{Currency: input.Currency}
		if _, err := openingService(f, f.Runner, audit.NewRecorder()).CreateAccount(ctx, admin, input, audit.Entry{}); err != nil {
			t.Fatalf("zero account %d: %v", i, err)
		}
	}
	spy := &openingQuerySpyRunner{TxRunner: f.Runner}
	page, err := openingService(f, spy, audit.NewRecorder()).AccountPanel(ctx, admin, PanelFilter{Limit: 100, Archived: "include"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 100 || spy.openingQueries != 1 || spy.validityQueries != 2 {
		t.Fatalf("page items=%d opening queries=%d validity queries=%d; want 100/1/2", len(page.Items), spy.openingQueries, spy.validityQueries)
	}
	for _, item := range page.Items {
		if item.ID == *first.AccountID && item.CurrentOpening == nil {
			t.Fatal("live opening missing from 100-account page")
		}
		if item.ID == *voided.AccountID && item.CurrentOpening != nil {
			t.Fatalf("voided opening = %+v; want null", item.CurrentOpening)
		}
	}
}

// T-006-B105 (Q8): create validates final per-currency total independent of account-name query order.
func TestCreateOpeningAllowsRepresentableTotalWithOutOfRangeIntermediate(t *testing.T) {
	for _, tc := range []struct {
		name                string
		first, middle, last int64
	}{
		{"positive intermediate", MaxSafeAmount, 1, -MaxSafeAmount},
		{"negative intermediate", -MaxSafeAmount, -1, MaxSafeAmount},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCashScenario(t)
			ctx := context.Background()
			p := f.A.Users["admin"].Principal
			service := openingService(f, f.Runner, audit.NewRecorder())
			create := func(name string, amount int64) {
				t.Helper()
				input := openingCommand(uuid.New(), name)
				input.OpeningBalance.AmountCents = amount
				if _, err := service.CreateAccount(ctx, p, input, audit.Entry{}); err != nil {
					t.Fatalf("create %s (%d): %v", name, amount, err)
				}
			}
			create("A primera", tc.first)
			create("C última", tc.last)
			create("B intermedia", tc.middle)
		})
	}
}

// T-006-B101 (A4): invalid dates/currencies and duplicate names leave no write effects.
func TestCreateAccountValidationRejectsFutureDateCurrencyMismatchAndDuplicate(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	base := openingCommand(uuid.New(), "Banco unico")
	future := base
	future.RequestID = uuid.New()
	future.OpeningDate = time.Now().UTC().AddDate(0, 0, 2).Format("2006-01-02")
	if _, err := service.CreateAccount(ctx, p, future, audit.Entry{}); err == nil {
		t.Fatal("future opening date was accepted")
	}
	mismatch := base
	mismatch.RequestID = uuid.New()
	mismatch.OpeningBalance.Currency = "ARS"
	if _, err := service.CreateAccount(ctx, p, mismatch, audit.Entry{}); err == nil {
		t.Fatal("opening currency mismatch was accepted")
	}
	created, err := service.CreateAccount(ctx, p, base, audit.Entry{})
	if err != nil || created.AccountID == nil {
		t.Fatalf("valid account creation = %+v, err=%v", created, err)
	}
	duplicate := base
	duplicate.RequestID = uuid.New()
	if _, err := service.CreateAccount(ctx, p, duplicate, audit.Entry{}); !errors.Is(err, ErrAccountNameTaken) {
		t.Fatalf("duplicate name error=%v, want ErrAccountNameTaken", err)
	}
	var accounts, commands int
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM app.money_accounts WHERE tenant_id=$1 AND name=$2),
			(SELECT count(*) FROM app.operation_commands WHERE tenant_id=$1 AND request_id IN ($3,$4))`,
			p.TenantID, base.Name, future.RequestID, mismatch.RequestID).Scan(&accounts, &commands)
	}); err != nil {
		t.Fatal(err)
	}
	if accounts != 1 || commands != 0 {
		t.Fatalf("validation effects accounts=%d commands=%d; want one valid account and no invalid commands", accounts, commands)
	}
}

// T-006-B101 (Q8): currency totals cannot become unsafe through account creation or void.
func TestOpeningAndVoidKeepCurrencyTotalInRange(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	service := openingService(f, f.Runner, audit.NewRecorder())
	p := f.A.Users["admin"].Principal
	max := openingCommand(uuid.New(), "Banco maximo")
	max.OpeningBalance.AmountCents = MaxSafeAmount
	if _, err := service.CreateAccount(ctx, p, max, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	overflow := openingCommand(uuid.New(), "Banco excedido")
	overflow.OpeningBalance.AmountCents = 1
	if _, err := service.CreateAccount(ctx, p, overflow, audit.Entry{}); err == nil || !errors.As(err, new(AccountFields)) {
		t.Fatalf("overflow account creation error = %v, want validation fields", err)
	}
	var accounts, commands, audits int
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM app.money_accounts WHERE tenant_id=$1 AND name='Banco excedido'),
			(SELECT count(*) FROM app.operation_commands WHERE tenant_id=$1 AND request_id=$2),
			(SELECT count(*) FROM app.audit_log WHERE tenant_id=$1 AND target_type='money_account' AND target_id IN (SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND name='Banco excedido'))`,
			p.TenantID, overflow.RequestID).Scan(&accounts, &commands, &audits)
	}); err != nil {
		t.Fatal(err)
	}
	if accounts+commands+audits != 0 {
		t.Fatalf("overflow left effects: accounts=%d commands=%d audit=%d", accounts, commands, audits)
	}

	negative := openingCommand(uuid.New(), "Banco negativo")
	negative.OpeningBalance.AmountCents = -5
	created, err := service.CreateAccount(ctx, p, negative, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	positive := openingCommand(uuid.New(), "Banco offset")
	positive.OpeningBalance.AmountCents = 5
	if _, err := service.CreateAccount(ctx, p, positive, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	_, err = service.VoidOperation(ctx, p, *created.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "correction"}, audit.Entry{})
	if !errors.Is(err, ErrVoidBalanceRange) {
		t.Fatalf("void error = %v, want unsafe total conflict", err)
	}
	var voids int
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.operation_voids WHERE tenant_id=$1 AND operation_id=$2`, p.TenantID, *created.OperationID).Scan(&voids)
	}); err != nil {
		t.Fatal(err)
	}
	if voids != 0 {
		t.Fatalf("unsafe void left %d tombstones", voids)
	}
}

// T-006-B101 (A5): history handles empty and 101-row sets, and page two keeps full-ledger balances.
func TestMovementHistoryPaginatesAndKeepsFullLedgerBalance(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	var accountID uuid.UUID
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, p.TenantID).Scan(&accountID)
	}); err != nil {
		t.Fatal(err)
	}
	empty, err := service.MovementHistory(ctx, p, accountID, HistoryFilter{Limit: 20})
	if err != nil || len(empty.Items) != 0 || empty.HasMore {
		t.Fatalf("empty history=%+v err=%v", empty, err)
	}
	start := time.Now().UTC().AddDate(0, 0, -100)
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		for i := range 101 {
			date := start.AddDate(0, 0, i).Format("2006-01-02")
			var operationID uuid.UUID
			if err := tx.QueryRow(ctx, `INSERT INTO app.operations (tenant_id, owner, kind, effective_on, actor_user_id)
				VALUES ($1, 'cash', 'opening', $2, $3) RETURNING id`, p.TenantID, date, p.UserID).Scan(&operationID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO app.cash_movements (tenant_id, operation_id, account_id, line_number, direction,
				amount_cents, amount_currency, effective_on, classification) VALUES ($1,$2,$3,1,'in',1,'ARS',$4,'opening')`,
				p.TenantID, operationID, accountID, date); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	page, err := service.MovementHistory(ctx, p, accountID, HistoryFilter{Limit: 20, Offset: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 20 || !page.HasMore || page.CurrentBalance.AmountCents != 101 ||
		page.Items[0].RunningBalance.AmountCents != 81 || page.Items[19].RunningBalance.AmountCents != 62 {
		t.Fatalf("page two len=%d has_more=%v current=%+v first=%+v last=%+v", len(page.Items), page.HasMore, page.CurrentBalance, page.Items[0], page.Items[len(page.Items)-1])
	}
}

// T-006-B101 (A3, A7, A8, Q5, Q6, Q7): opening, its full operation read and void are tenant-scoped, atomic, and replayable.
func TestOpeningAndVoidReplayWithOperationRead(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	service := openingService(f, f.Runner, audit.NewRecorder())
	requestID := uuid.New()
	command := openingCommand(requestID, "Banco replay")
	created, err := service.CreateAccount(ctx, f.A.Users["admin"].Principal, command, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := service.CreateAccount(ctx, f.A.Users["admin"].Principal, command, audit.Entry{})
	if err != nil || created.OperationID == nil || replayed.OperationID == nil || *created.OperationID != *replayed.OperationID || *created.AccountID != *replayed.AccountID {
		t.Fatalf("opening replay = %+v, err=%v; first=%+v", replayed, err, created)
	}
	operation, err := service.GetOperation(ctx, f.A.Users["admin"].Principal, *created.OperationID)
	if err != nil {
		t.Fatal(err)
	}
	if operation.Owner != "cash" || operation.Kind != "opening" || !operation.CompleteEffects || len(operation.CashEffects) != 1 ||
		operation.CashEffects[0].Amount.AmountCents != 12345 || operation.CashEffects[0].Direction != DirectionIn {
		t.Fatalf("opening operation = %+v", operation)
	}
	if _, err := service.GetOperation(ctx, f.B.Users["admin"].Principal, *created.OperationID); !errors.Is(err, db.ErrNotFound) {
		t.Fatalf("cross-tenant operation read = %v, want not found", err)
	}
	voidRequest := uuid.New()
	voidInput := VoidCommand{RequestID: voidRequest, Reason: "corregir apertura"}
	voided, err := service.VoidOperation(ctx, f.A.Users["admin"].Principal, *created.OperationID, voidInput, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	voidReplay, err := service.VoidOperation(ctx, f.A.Users["admin"].Principal, *created.OperationID, voidInput, audit.Entry{})
	if err != nil || voided.AccountID == nil || voidReplay.AccountID == nil || *voided.AccountID != *voidReplay.AccountID {
		t.Fatalf("void replay = %+v, err=%v; first=%+v", voidReplay, err, voided)
	}
	current, err := service.GetOperation(ctx, f.A.Users["admin"].Principal, *created.OperationID)
	if err != nil || current.Void == nil || len(current.CashEffects) != 1 || current.CashEffects[0].Void == nil {
		t.Fatalf("voided operation = %+v, err=%v", current, err)
	}
	if err := f.Runner.InTenantTx(ctx, f.A.ID, func(ctx context.Context, tx db.Tx) error {
		rows, err := tx.Query(ctx, `SELECT action, data FROM app.audit_log WHERE tenant_id=$1 AND target_id IN ($2,$3) ORDER BY action`,
			f.A.ID, *created.AccountID, *created.OperationID)
		if err != nil {
			return err
		}
		defer rows.Close()
		want := map[string]string{
			"account.created":       "currency,type",
			"cash.opening_created":  "account_id,currency,kind",
			"cash.operation_voided": "kind",
		}
		seen := make(map[string]bool)
		for rows.Next() {
			var action string
			var data []byte
			if err := rows.Scan(&action, &data); err != nil {
				return err
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(data, &fields); err != nil {
				return err
			}
			keys := make([]string, 0, len(fields))
			for key := range fields {
				keys = append(keys, key)
			}
			slices.Sort(keys)
			if strings.Join(keys, ",") != want[action] {
				return fmt.Errorf("audit action %s keys=%v; want %s", action, keys, want[action])
			}
			seen[action] = true
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if len(seen) != len(want) {
			return fmt.Errorf("audit actions seen=%v; want %v", seen, want)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// T-006-B101 (A3, A8, Q6): account, opening operation, movement, command and audit roll back together when audit fails.
func TestOpeningAuditFailureRollsBackAllEffects(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	command := openingCommand(uuid.New(), "Banco falla audit")
	service := openingService(f, f.Runner, failingOpeningAudit{})
	if _, err := service.CreateAccount(ctx, f.A.Users["admin"].Principal, command, audit.Entry{}); err == nil {
		t.Fatal("CreateAccount succeeded with failing audit recorder")
	}
	var accounts, openings, movements, commands, audits int
	err := f.Runner.InTenantTx(ctx, f.A.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM app.money_accounts WHERE tenant_id=$1 AND name='Banco falla audit'),
			(SELECT count(*) FROM app.cash_openings o JOIN app.money_accounts a ON a.tenant_id=o.tenant_id AND a.id=o.account_id WHERE o.tenant_id=$1 AND a.name='Banco falla audit'),
			(SELECT count(*) FROM app.cash_movements m JOIN app.money_accounts a ON a.tenant_id=m.tenant_id AND a.id=m.account_id WHERE m.tenant_id=$1 AND a.name='Banco falla audit'),
			(SELECT count(*) FROM app.operation_commands WHERE tenant_id=$1 AND request_id=$2),
			(SELECT count(*) FROM app.audit_log WHERE tenant_id=$1 AND action IN ('account.created','cash.opening_created') AND target_id IN (SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND name='Banco falla audit'))`,
			f.A.ID, command.RequestID).Scan(&accounts, &openings, &movements, &commands, &audits)
	})
	if err != nil {
		t.Fatal(err)
	}
	if accounts+openings+movements+commands+audits != 0 {
		t.Fatalf("partial opening remained: accounts=%d openings=%d movements=%d commands=%d audit=%d", accounts, openings, movements, commands, audits)
	}
}

// T-006-B101 (A8, Q5, Q6): post-COMMIT transport uncertainty is reconciled under the real CashBook lock; failed reconciliation returns 503.
func TestOpeningCommitUncertaintyReconcilesOrReturnsUnavailable(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	principal := f.A.Users["admin"].Principal
	requestID := uuid.New()
	command := openingCommand(requestID, "Banco commit")
	uncertain := &uncertainOpeningRunner{TxRunner: f.Runner}
	receipt, err := openingService(f, uncertain, audit.NewRecorder()).CreateAccount(ctx, principal, command, audit.Entry{})
	if err != nil || receipt.OperationID == nil || uncertain.calls != 2 {
		t.Fatalf("reconciled create = %+v, err=%v, runner calls=%d", receipt, err, uncertain.calls)
	}

	unknownID := uuid.New()
	unknownCommand := openingCommand(unknownID, "Banco unknown")
	unknown := &uncertainOpeningRunner{TxRunner: f.Runner, failReconcile: true}
	if _, err := openingService(f, unknown, audit.NewRecorder()).CreateAccount(ctx, principal, unknownCommand, audit.Entry{}); !errors.Is(err, db.ErrUnavailable) {
		t.Fatalf("unproved commit = %v, want unavailable", err)
	}
	recovered, err := openingService(f, f.Runner, audit.NewRecorder()).CreateAccount(ctx, principal, unknownCommand, audit.Entry{})
	if err != nil || recovered.OperationID == nil {
		t.Fatalf("same-request recovery = %+v, err=%v", recovered, err)
	}
}

// T-006-B401 (V8): an uncertain void COMMIT reconciles by request under CashBook; an unproved result stays recoverable.
func TestVoidCommitUncertaintyReconcilesOrReturnsUnavailable(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	var accountID, categoryID uuid.UUID
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, p.TenantID).Scan(&accountID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'V8 void category','income') RETURNING id`, p.TenantID).Scan(&categoryID)
	}); err != nil {
		t.Fatal(err)
	}
	service := openingService(f, f.Runner, audit.NewRecorder())
	created, err := service.CreateIncome(ctx, p, DirectMovementCommand{RequestID: uuid.New(),
		EffectiveOn: time.Now().UTC().Format("2006-01-02"), AccountID: accountID,
		Amount: Money{AmountCents: 1, Currency: "ARS"}, CategoryID: categoryID,
		Description: "V8 void reconciliation"}, audit.Entry{})
	if err != nil || created.OperationID == nil {
		t.Fatalf("create operation: receipt=%+v err=%v", created, err)
	}
	requestID := uuid.New()
	command := VoidCommand{RequestID: requestID, Reason: "Corrección"}
	uncertain := &uncertainOpeningRunner{TxRunner: f.Runner, commitCall: 2}
	receipt, err := openingService(f, uncertain, audit.NewRecorder()).VoidOperation(ctx, p, *created.OperationID, command, audit.Entry{})
	if err != nil || receipt.OperationID == nil || uncertain.calls != 3 {
		t.Fatalf("reconciled void = %+v, err=%v, runner calls=%d", receipt, err, uncertain.calls)
	}

	otherID := uuid.New()
	other, err := service.CreateIncome(ctx, p, DirectMovementCommand{RequestID: uuid.New(),
		EffectiveOn: time.Now().UTC().Format("2006-01-02"), AccountID: accountID,
		Amount: Money{AmountCents: 1, Currency: "ARS"}, CategoryID: categoryID,
		Description: "V8 unknown commit"}, audit.Entry{})
	if err != nil || other.OperationID == nil {
		t.Fatalf("create second operation: receipt=%+v err=%v", other, err)
	}
	unknown := &uncertainOpeningRunner{TxRunner: f.Runner, failReconcile: true, commitCall: 2}
	unknownCommand := VoidCommand{RequestID: otherID, Reason: "Corrección"}
	if _, err := openingService(f, unknown, audit.NewRecorder()).VoidOperation(ctx, p, *other.OperationID, unknownCommand, audit.Entry{}); !errors.Is(err, db.ErrUnavailable) {
		t.Fatalf("unproved void COMMIT = %v, want unavailable", err)
	}
	// The same request finds the confirmed receipt or safely completes the original void; it cannot duplicate it.
	recovered, err := service.VoidOperation(ctx, p, *other.OperationID, unknownCommand, audit.Entry{})
	if err != nil || recovered.OperationID == nil {
		t.Fatalf("same-request void recovery = %+v, err=%v", recovered, err)
	}
}

// T-006-B101 (A8, Q5): an error before the transaction callback still reconciles an identical replay using its fingerprint.
func TestOpeningReplayReconcilesAfterPreCallbackError(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	principal := f.A.Users["admin"].Principal
	command := openingCommand(uuid.New(), "Banco replay lock")
	first, err := openingService(f, f.Runner, audit.NewRecorder()).CreateAccount(ctx, principal, command, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	runner := &preCallbackErrorRunner{TxRunner: f.Runner}
	replayed, err := openingService(f, runner, audit.NewRecorder()).CreateAccount(ctx, principal, command, audit.Entry{})
	if err != nil || runner.calls != 2 || first.AccountID == nil || replayed.AccountID == nil || *first.AccountID != *replayed.AccountID ||
		first.OperationID == nil || replayed.OperationID == nil || *first.OperationID != *replayed.OperationID {
		t.Fatalf("pre-callback replay = %+v, err=%v, runner calls=%d; first=%+v", replayed, err, runner.calls, first)
	}
}
