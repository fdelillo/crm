//go:build integration

package cash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/industrytemplate"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
)

type failingOpeningAudit struct{}

func (failingOpeningAudit) Record(context.Context, db.Tx, audit.Entry) error {
	return errors.New("injected audit failure")
}

type uncertainOpeningRunner struct {
	db.TxRunner
	calls         int
	failReconcile bool
}

type preCallbackErrorRunner struct {
	db.TxRunner
	calls int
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
	if r.calls == 2 && r.failReconcile {
		return db.ErrUnavailable
	}
	err := r.TxRunner.InTenantTx(ctx, tenantID, fn)
	if r.calls == 1 && err == nil {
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
	return NewService(runner, recorder, f.Companies, f.Users, f.Settings, f.Clock)
}

func openingCommand(requestID uuid.UUID, name string) CreateAccountCommand {
	return CreateAccountCommand{RequestID: requestID, Name: name, Type: "bank", Currency: "USD",
		OpeningBalance: Money{AmountCents: 12345, Currency: "USD"}, OpeningDate: time.Now().UTC().Format("2006-01-02")}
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
