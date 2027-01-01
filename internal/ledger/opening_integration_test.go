//go:build integration

package ledger

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/ledger/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"net/http/httptest"
)

// T-007-B101 (R2/R13/R17, Q3/Q5/Q6/Q7): opening is tenant-scoped, residual-only, replay-safe and derives role balances.
func TestOpeningCreatesResidualLedgerAndReplays(t *testing.T) {
	f := e2e.New(t, pgtest.AppPool(t))
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	email := "opening@example.test"
	created, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Opening customer", Email: &email, Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(service)
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	day := f.Clock.Now().In(location).Format("2006-01-02")
	input := OpeningCommand{RequestID: uuid.New(), PartyID: created.ID, Role: party.RoleCustomer, BalanceCents: 12345,
		Currency: "ARS", EffectiveOn: day, Description: "Residual informado", ConfirmResidual: true}
	first, err := service.CreateOpening(ctx, admin, input, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	second := input
	second.RequestID = uuid.New()
	if _, err := service.CreateOpening(ctx, admin, second, audit.Entry{}); !errors.Is(err, ErrOpeningConflict) {
		t.Fatalf("second current opening error=%v, want conflict", err)
	}
	replay, err := service.CreateOpening(ctx, admin, input, audit.Entry{})
	if err != nil || replay.RequestID != first.RequestID || replay.OperationID != first.OperationID || replay.ResourceID != first.ResourceID {
		t.Fatalf("replay=%+v first=%+v err=%v", replay, first, err)
	}
	if err := f.Runner.InTenantTx(ctx, admin.TenantID, func(ctx context.Context, tx db.Tx) error {
		got, err := service.NonZeroBalances(ctx, tx, admin.TenantID, created.ID, party.RoleCustomer)
		if err != nil {
			return err
		}
		if len(got) != 1 || got[0] != (party.Balance{Currency: "ARS", AmountCents: 12345}) {
			t.Fatalf("balances=%+v", got)
		}
		if _, err := store.New(tx).GetPartyRole(ctx, store.GetPartyRoleParams{TenantID: uuid.New(), PartyID: created.ID, Role: string(party.RoleCustomer)}); !errors.Is(db.MapError(err), db.ErrNotFound) {
			t.Fatalf("cross-tenant party role lookup error=%v", err)
		}
		if _, err := tx.Exec(ctx, `SAVEPOINT ledger_append_only`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE app.ledger_entries SET description='rewrite' WHERE tenant_id=$1 AND ledger_id IN (SELECT id FROM app.party_ledgers WHERE tenant_id=$1 AND party_id=$2)`, admin.TenantID, created.ID); err == nil {
			t.Fatal("ledger entries unexpectedly allow UPDATE")
		}
		if _, err := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT ledger_append_only`); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	summary, err := service.Summary(ctx, admin.TenantID, created.ID, party.RoleCustomer, nil)
	if err != nil || len(summary.Balances) != 2 || summary.Balances[0].Balance.AmountCents != 12345 {
		t.Fatalf("summary=%+v err=%v", summary, err)
	}
	page, err := service.Entries(ctx, admin.TenantID, created.ID, party.RoleCustomer, EntryFilter{Currency: "ARS", Status: "all", Limit: 20})
	if err != nil || len(page.Items) != 1 || page.CurrentBalance.AmountCents != 12345 || page.Items[0].RunningBalance.AmountCents != 12345 {
		t.Fatalf("entry page=%+v err=%v", page, err)
	}
	supplierInput := input
	supplierInput.RequestID = uuid.New()
	supplierInput.Role = party.RoleSupplier
	supplierInput.BalanceCents = -500
	supplierInput.Currency = "ARS"
	if _, err := service.CreateOpening(ctx, admin, supplierInput, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	supplierSummary, err := service.Summary(ctx, admin.TenantID, created.ID, party.RoleSupplier, nil)
	if err != nil || len(supplierSummary.OpeningPayables) != 1 || supplierSummary.OpeningPayables[0].Pending.AmountCents != 500 {
		t.Fatalf("supplier summary=%+v err=%v", supplierSummary, err)
	}
	if _, err := service.VoidOperation(ctx, admin, first.OperationID, operationVoidInput(), audit.Entry{}); !errors.Is(err, db.ErrUnavailable) {
		t.Fatalf("void error=%v, want fail-closed unavailable", err)
	}
	otherEmail := "second-opening@example.test"
	other, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Second opening customer", Email: &otherEmail, Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	requestID := uuid.New()
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, partyID := range []uuid.UUID{created.ID, other.ID} {
		wg.Add(1)
		go func(partyID uuid.UUID) {
			defer wg.Done()
			<-start
			_, err := service.CreateOpening(ctx, admin, OpeningCommand{RequestID: requestID, PartyID: partyID, Role: party.RoleCustomer,
				BalanceCents: 777, Currency: "USD", EffectiveOn: day, Description: "idempotent collision", ConfirmResidual: true}, audit.Entry{})
			results <- err
		}(partyID)
	}
	close(start)
	wg.Wait()
	close(results)
	var successes, conflicts int
	for err := range results {
		if err == nil {
			successes++
		} else if errors.Is(err, ErrCommandConflict) {
			conflicts++
		} else {
			t.Errorf("concurrent command error=%v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("concurrent command outcomes success=%d conflict=%d, want one each", successes, conflicts)
	}
}

// T-007-B102 (R8/R9): the installed ledger owner voids openings and a-account receipts atomically with cash.
func TestLedgerVoidCoordinatesOpeningAndCustomerReceipt(t *testing.T) {
	f := e2e.New(t, pgtest.AppPool(t))
	ctx := context.Background()
	admin := f.A.Users["admin"]
	email := "ledger-void@example.test"
	created, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Ledger void customer", Email: &email, Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	service.SetCashPoster(cashService)
	service.SetCashVoidParticipant(cashService)
	f.Parties.SetRoleBalances(service)
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	day := f.Clock.Now().In(location).Format("2006-01-02")
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Void receipt account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: day}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	if account.AccountID == nil {
		t.Fatal("account creation receipt has no account id")
	}
	opening, err := service.CreateOpening(ctx, admin.Principal, OpeningCommand{RequestID: uuid.New(), PartyID: created.ID, Role: party.RoleCustomer, BalanceCents: 500,
		Currency: "ARS", EffectiveOn: day, Description: "Residual", ConfirmResidual: true}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	voidOpening := operation.VoidInput{RequestID: uuid.New(), Reason: "Opening corrected"}
	if _, err := service.VoidOperation(ctx, admin.Principal, opening.OperationID, voidOpening, audit.Entry{}); err != nil {
		t.Fatalf("void opening: %v", err)
	}
	if _, err := service.VoidOperation(ctx, admin.Principal, opening.OperationID, voidOpening, audit.Entry{}); err != nil {
		t.Fatalf("replay opening void: %v", err)
	}
	if _, err := service.VoidOperation(ctx, admin.Principal, opening.OperationID, operation.VoidInput{RequestID: voidOpening.RequestID, Reason: "Different reason"}, audit.Entry{}); !errors.Is(err, cash.ErrCommandConflict) {
		t.Fatalf("same request with another reason error=%v, want command conflict", err)
	}
	if _, err := service.VoidOperation(ctx, admin.Principal, opening.OperationID, operation.VoidInput{RequestID: uuid.New(), Reason: "Another correction"}, audit.Entry{}); err != nil {
		t.Fatalf("new request after opening void: %v", err)
	}
	receipt, err := service.CreateCustomerReceipt(ctx, admin.Principal, CustomerReceiptCommand{RequestID: uuid.New(), PartyID: created.ID, TotalCents: 100,
		Currency: "ARS", EffectiveOn: day, Description: "A cuenta", ConfirmCredit: true, Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID,
			CashAmountCents: 100, CashCurrency: "ARS", SettlementAmountCents: 100, SettlementCurrency: "ARS", SettlementAmountProvided: true}}}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	broken := NewService(f.Runner, failingReceiptAudit{}, f.Parties, f.Companies, f.Users, f.Clock)
	broken.SetCashVoidParticipant(cashService)
	if _, err := broken.VoidOperation(ctx, admin.Principal, receipt.OperationID, operation.VoidInput{RequestID: uuid.New(), Reason: "Must roll back"}, audit.Entry{}); !errors.Is(err, errInjectedReceiptAudit) {
		t.Fatalf("void with failing operation audit error=%v, want injected failure", err)
	}
	stillActive, err := service.GetCustomerReceipt(ctx, admin.Principal.TenantID, receipt.ResourceID)
	if err != nil || stillActive.Void != nil {
		t.Fatalf("receipt after failed void = %+v, %v; want active", stillActive, err)
	}
	accountBeforeVoid, err := cashService.GetAccount(ctx, admin.Principal, *account.AccountID, nil)
	if err != nil || accountBeforeVoid.Balance.AmountCents != 100 {
		t.Fatalf("cash after failed void = %+v, %v; want 100", accountBeforeVoid, err)
	}
	var expenseCategory settings.Category
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		var err error
		expenseCategory, err = cashService.SystemCategoryInTx(ctx, tx, admin.Principal.TenantID, settings.SystemKey("supplier_payments"))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := cashService.CreateExpense(ctx, admin.Principal, cash.DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: day, AccountID: *account.AccountID,
		Amount: cash.Money{AmountCents: 100, Currency: "ARS"}, CategoryID: expenseCategory.ID, Description: "Offset before archive"}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	accountBeforeArchive, err := cashService.GetAccount(ctx, admin.Principal, *account.AccountID, nil)
	if err != nil || accountBeforeArchive.Balance.AmountCents != 0 {
		t.Fatalf("cash before archive = %+v, %v; want zero", accountBeforeArchive, err)
	}
	if _, err := cashService.ArchiveAccount(ctx, admin.Principal, *account.AccountID, cash.RevisionCommand{RequestID: uuid.New(), ExpectedRevision: accountBeforeArchive.Revision}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	voidReceipt, err := service.VoidOperation(ctx, admin.Principal, receipt.OperationID, operation.VoidInput{RequestID: uuid.New(), Reason: "Receipt reversed"}, audit.Entry{})
	if err != nil {
		t.Fatalf("void receipt: %v", err)
	}
	if len(voidReceipt.Warnings) != 1 || voidReceipt.Warnings[0] != "account_restored" {
		t.Fatalf("void receipt warnings=%v, want account_restored", voidReceipt.Warnings)
	}
	balances, err := service.Summary(ctx, admin.Principal.TenantID, created.ID, party.RoleCustomer, nil)
	if err != nil || len(balances.Balances) != 2 || balances.Balances[0].Balance.AmountCents != 0 {
		t.Fatalf("ledger after voids = %+v, %v; want zero ARS and USD balances", balances, err)
	}
	accountState, err := cashService.GetAccount(ctx, admin.Principal, *account.AccountID, nil)
	if err != nil || accountState.Balance.AmountCents != -100 || accountState.Archived {
		t.Fatalf("cash after receipt void = %+v, %v; want restored account with -100", accountState, err)
	}
}

// T-007-B102 (DD-2/R2/R8): a retroactive opening cannot make a chronological ledger prefix exceed the safe range.
func TestOpeningRejectsOutOfRangeChronologicalPrefixAfterReceipt(t *testing.T) {
	f := e2e.New(t, pgtest.AppPool(t))
	ctx := context.Background()
	admin := f.A.Users["admin"]
	email := "opening-prefix@example.test"
	created, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Opening prefix customer", Email: &email, Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	service.SetCashPoster(cashService)
	service.SetCashVoidParticipant(cashService)
	f.Parties.SetRoleBalances(service)
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location)
	early := today.AddDate(0, 0, -2).Format("2006-01-02")
	receiptDay := today.AddDate(0, 0, -1).Format("2006-01-02")
	currentDay := today.Format("2006-01-02")
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Prefix receipt account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: early}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	opening, err := service.CreateOpening(ctx, admin.Principal, OpeningCommand{RequestID: uuid.New(), PartyID: created.ID, Role: party.RoleCustomer,
		BalanceCents: MaxSafeAmountCents, Currency: "ARS", EffectiveOn: early, Description: "Initial residual", ConfirmResidual: true}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateCustomerReceipt(ctx, admin.Principal, CustomerReceiptCommand{RequestID: uuid.New(), PartyID: created.ID,
		TotalCents: MaxSafeAmountCents, Currency: "ARS", EffectiveOn: receiptDay, Description: "Full collection", ConfirmCredit: true,
		Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID, CashAmountCents: MaxSafeAmountCents,
			CashCurrency: "ARS", SettlementAmountCents: MaxSafeAmountCents, SettlementCurrency: "ARS", SettlementAmountProvided: true}}}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.VoidOperation(ctx, admin.Principal, opening.OperationID, operation.VoidInput{RequestID: uuid.New(), Reason: "Correct initial residual"}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	_, err = service.CreateOpening(ctx, admin.Principal, OpeningCommand{RequestID: uuid.New(), PartyID: created.ID, Role: party.RoleCustomer,
		BalanceCents: -MaxSafeAmountCents, Currency: "ARS", EffectiveOn: currentDay, Description: "Unsafe later residual", ConfirmResidual: true}, audit.Entry{})
	var fields party.FieldErrors
	if !errors.As(err, &fields) || fields["balance.amount_cents"] != "invalid_value" {
		t.Fatalf("unsafe opening error = %v, fields=%v; want balance.amount_cents invalid_value", err, fields)
	}
	summary, err := service.Summary(ctx, admin.Principal.TenantID, created.ID, party.RoleCustomer, nil)
	if err != nil || len(summary.Balances) != 2 || summary.Balances[0].Balance.AmountCents != -MaxSafeAmountCents {
		t.Fatalf("ledger after rejected opening = %+v, %v; want valid -MAX balance", summary, err)
	}
}

// T-007-B102 (DD-2/R8): an opening void that breaks any chronological prefix rolls back every effect.
func TestVoidOpeningRejectsOutOfRangePrefixAndRollsBack(t *testing.T) {
	f := e2e.New(t, pgtest.AppPool(t))
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	email := "void-opening-prefix@example.test"
	customer, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Void opening prefix customer", Email: &email, Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location)
	early := today.AddDate(0, 0, -3).Format("2006-01-02")
	receiptDay := today.AddDate(0, 0, -2).Format("2006-01-02")
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	service.SetCashPoster(cashService)
	service.SetCashVoidParticipant(cashService)
	opening, err := service.CreateOpening(ctx, admin, OpeningCommand{RequestID: uuid.New(), PartyID: customer.ID, Role: party.RoleCustomer,
		BalanceCents: MaxSafeAmountCents, Currency: "ARS", EffectiveOn: early, Description: "Opening retained until safe void", ConfirmResidual: true}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	accounts := make([]uuid.UUID, 2)
	for i := range accounts {
		account, err := cashService.CreateAccount(ctx, admin, cash.CreateAccountCommand{RequestID: uuid.New(), Name: fmt.Sprintf("Prefix safe account %d", i+1), Type: "bank", Currency: "ARS",
			OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: receiptDay}, audit.Entry{})
		if err != nil {
			t.Fatal(err)
		}
		accounts[i] = *account.AccountID
		if _, err := service.CreateCustomerReceipt(ctx, admin, CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID, TotalCents: MaxSafeAmountCents,
			Currency: "ARS", EffectiveOn: receiptDay, Description: fmt.Sprintf("Safe receipt %d", i+1), ConfirmCredit: true,
			Settlements: []ReceiptPart{{Medium: "money_account", AccountID: accounts[i], CashAmountCents: MaxSafeAmountCents, CashCurrency: "ARS",
				SettlementAmountCents: MaxSafeAmountCents, SettlementCurrency: "ARS", SettlementAmountProvided: true}}}, audit.Entry{}); err != nil {
			t.Fatalf("create safe receipt %d: %v", i+1, err)
		}
	}
	voidRequestID := uuid.New()
	_, err = service.VoidOperation(ctx, admin, opening.OperationID, operation.VoidInput{RequestID: voidRequestID, Reason: "Would create an unsafe prefix"}, audit.Entry{})
	if !errors.Is(err, cash.ErrVoidInvalidState) {
		t.Fatalf("void opening error=%v, want invalid-state conflict", err)
	}
	var voids, commands int
	if err := f.Runner.InTenantTx(ctx, admin.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.operation_voids WHERE tenant_id=$1 AND operation_id=$2`, admin.TenantID, opening.OperationID).Scan(&voids); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.operation_commands WHERE tenant_id=$1 AND request_id=$2`, admin.TenantID, voidRequestID).Scan(&commands)
	}); err != nil {
		t.Fatal(err)
	}
	if voids != 0 || commands != 0 {
		t.Fatalf("opening tombstones=%d commands=%d, want no partial void or command", voids, commands)
	}
	for i, accountID := range accounts {
		account, err := cashService.GetAccount(ctx, admin, accountID, nil)
		if err != nil || account.Balance.AmountCents != MaxSafeAmountCents {
			t.Fatalf("account %d after rejected void=%+v err=%v; want unchanged MAX", i+1, account, err)
		}
	}
	if _, err := service.Summary(ctx, admin.TenantID, customer.ID, party.RoleCustomer, nil); err != nil {
		t.Fatalf("ledger after rejected void is not consultable: %v", err)
	}
}

// T-007-B102 (DD-2): a failed prefix read is an operational error, distinct from an invalid prefix.
func TestOpeningPrefixReadFailurePropagatesUnavailable(t *testing.T) {
	f := e2e.New(t, pgtest.AppPool(t))
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	email := "opening-prefix-read@example.test"
	created, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Prefix read customer", Email: &email, Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	runner := prefixReadFailureRunner{TxRunner: f.Runner, failAt: 2}
	service := NewService(runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.CreateOpening(ctx, admin, OpeningCommand{RequestID: uuid.New(), PartyID: created.ID, Role: party.RoleCustomer,
		BalanceCents: 100, Currency: "ARS", EffectiveOn: f.Clock.Now().In(location).Format("2006-01-02"), Description: "Prefix read failure", ConfirmResidual: true}, audit.Entry{})
	if !errors.Is(err, db.ErrUnavailable) {
		t.Fatalf("opening prefix read error=%v, want db.ErrUnavailable rather than validation error", err)
	}
	summary, err := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock).Summary(ctx, admin.TenantID, created.ID, party.RoleCustomer, nil)
	if err != nil || len(summary.Balances) != 0 {
		t.Fatalf("summary after failed prefix read=%+v err=%v; want no persisted opening", summary, err)
	}
}

type prefixReadFailureRunner struct {
	db.TxRunner
	failAt int
}

func (r prefixReadFailureRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		seen := 0
		failAt := r.failAt
		if failAt == 0 {
			failAt = 1
		}
		return fn(ctx, prefixReadFailureTx{Tx: tx, seen: &seen, failAt: failAt})
	})
}

type prefixReadFailureTx struct {
	db.Tx
	seen   *int
	failAt int
}

func (tx prefixReadFailureTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if strings.Contains(sql, "FROM app.ledger_entries e") {
		*tx.seen++
		if *tx.seen == tx.failAt {
			return nil, db.ErrUnavailable
		}
	}
	return tx.Tx.Query(ctx, sql, args...)
}

// T-007-B101 (R2/R9): an opening after a prior receipt is accepted when every chronological prefix stays safe.
func TestOpeningAfterReceiptHTTPKeepsOneCashBook(t *testing.T) {
	f := e2e.New(t, pgtest.AppPool(t))
	ctx := context.Background()
	admin := f.A.Users["admin"]
	email := "opening-after-receipt@example.test"
	customer, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Opening after receipt", Email: &email, Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location)
	yesterday := today.AddDate(0, 0, -1).Format("2006-01-02")
	todayText := today.Format("2006-01-02")
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Opening after receipt account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: yesterday}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	service.SetCashPoster(cashService)
	if _, err := service.CreateCustomerReceipt(ctx, admin.Principal, CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID, TotalCents: 100,
		Currency: "ARS", EffectiveOn: yesterday, Description: "Receipt before opening", ConfirmCredit: true, Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID,
			CashAmountCents: 100, CashCurrency: "ARS", SettlementAmountCents: 100, SettlementCurrency: "ARS", SettlementAmountProvided: true}}}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	router := chi.NewRouter()
	RegisterRoutes(router, service, nil)
	body := `{"request_id":"` + uuid.NewString() + `","balance":{"amount_cents":100,"currency":"ARS"},"effective_on":"` + todayText + `","description":"Later opening","confirm_residual":true}`
	req := httptest.NewRequest("POST", "/api/v1/parties/"+customer.ID.String()+"/ledgers/customer/openings", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(authz.WithPrincipal(ctx, admin.Principal))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	if response.Code != 201 {
		t.Fatalf("opening after receipt status=%d body=%s, want 201", response.Code, response.Body.String())
	}
	var cashBooks int
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.cash_books WHERE tenant_id=$1`, admin.Principal.TenantID).Scan(&cashBooks)
	}); err != nil {
		t.Fatal(err)
	}
	if cashBooks != 1 {
		t.Fatalf("cash books=%d, want exactly one", cashBooks)
	}
}

type rollbackUncertainVoidRunner struct {
	db.TxRunner
	calls int
}

func (r *rollbackUncertainVoidRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	r.calls++
	if r.calls != 2 {
		return r.TxRunner.InTenantTx(ctx, tenantID, fn)
	}
	return r.TxRunner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		if err := fn(ctx, tx); err != nil {
			return err
		}
		return db.ErrUnavailable
	})
}

// T-007-B102 (R9): an uncertain rolled-back void returns 503 and leaves both books active.
func TestLedgerVoidUncertainRollbackReturnsUnavailable(t *testing.T) {
	f := e2e.New(t, pgtest.AppPool(t))
	ctx := context.Background()
	admin := f.A.Users["admin"]
	email := "void-rollback@example.test"
	created, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Void rollback customer", Email: &email, Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	day := f.Clock.Now().In(location).Format("2006-01-02")
	base := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	opening, err := base.CreateOpening(ctx, admin.Principal, OpeningCommand{RequestID: uuid.New(), PartyID: created.ID, Role: party.RoleCustomer,
		BalanceCents: 123, Currency: "ARS", EffectiveOn: day, Description: "Keep active on rollback", ConfirmResidual: true}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	uncertainRunner := &rollbackUncertainVoidRunner{TxRunner: f.Runner}
	service := NewService(uncertainRunner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	service.SetCashVoidParticipant(cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects}))
	if _, err := service.VoidOperation(ctx, admin.Principal, opening.OperationID, operation.VoidInput{RequestID: uuid.New(), Reason: "Rollback in flight"}, audit.Entry{}); !errors.Is(err, db.ErrUnavailable) {
		t.Fatalf("uncertain rollback error=%v, want unavailable/503", err)
	}
	state, err := base.Summary(ctx, admin.Principal.TenantID, created.ID, party.RoleCustomer, nil)
	if err != nil || len(state.Balances) != 2 || state.Balances[0].Balance.AmountCents != 123 {
		t.Fatalf("ledger after uncertain rollback = %+v, %v; want opening active", state, err)
	}
}

func TestOpeningOnRetiredRoleReturnsUnavailable(t *testing.T) {
	f := e2e.New(t, pgtest.AppPool(t))
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	email := "retired-opening@example.test"
	created, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Retired opening role", Email: &email,
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(service)
	if err := f.Parties.RemoveRole(ctx, admin, created.ID, party.RoleCustomer, party.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	_, err = service.CreateOpening(ctx, admin, OpeningCommand{RequestID: uuid.New(), PartyID: created.ID, Role: party.RoleCustomer,
		BalanceCents: 1, Currency: "ARS", EffectiveOn: f.Clock.Now().Format("2006-01-02"), Description: "retired", ConfirmResidual: true}, audit.Entry{})
	if !errors.Is(err, ErrRoleUnavailable) {
		t.Fatalf("retired role opening error=%v, want unavailable", err)
	}
}

func TestEmployeeOpeningIsRejectedWithoutLedgerEffects(t *testing.T) {
	f := e2e.New(t, pgtest.AppPool(t))
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	email := "employee-opening@example.test"
	created, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Opening employee", Email: &email, Roles: []party.Role{party.RoleEmployee}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	input := OpeningCommand{RequestID: uuid.New(), PartyID: created.ID, Role: party.RoleEmployee, BalanceCents: 100,
		Currency: "ARS", EffectiveOn: f.Clock.Now().Format("2006-01-02"), Description: "not allowed", ConfirmResidual: true}
	var fields party.FieldErrors
	if _, err := service.CreateOpening(ctx, admin, input, audit.Entry{}); !errors.As(err, &fields) || fields["role"] != "invalid_value" {
		t.Fatalf("employee opening err=%v fields=%v, want role invalid_value", err, fields)
	}
	var ledgers, openings, entries, operations, commands, audits int
	err = f.Runner.InTenantTx(ctx, admin.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM app.party_ledgers WHERE tenant_id=$1 AND party_id=$2),
			(SELECT count(*) FROM app.party_openings WHERE tenant_id=$1 AND ledger_id IN (SELECT id FROM app.party_ledgers WHERE tenant_id=$1 AND party_id=$2)),
			(SELECT count(*) FROM app.ledger_entries WHERE tenant_id=$1 AND ledger_id IN (SELECT id FROM app.party_ledgers WHERE tenant_id=$1 AND party_id=$2)),
			(SELECT count(*) FROM app.operations WHERE tenant_id=$1 AND owner='ledger'),
			(SELECT count(*) FROM app.operation_commands WHERE tenant_id=$1 AND command_kind='party.opening.create'),
			(SELECT count(*) FROM app.audit_log WHERE tenant_id=$1 AND action='party.opening_created')`, admin.TenantID, created.ID).
			Scan(&ledgers, &openings, &entries, &operations, &commands, &audits)
	})
	if err != nil {
		t.Fatal(err)
	}
	if ledgers|openings|entries|operations|commands|audits != 0 {
		t.Fatalf("rejected employee opening left facts: ledgers=%d openings=%d entries=%d operations=%d commands=%d audits=%d", ledgers, openings, entries, operations, commands, audits)
	}
}

type uncertainOpeningRunner struct {
	db.TxRunner
	calls         int
	failReconcile bool
}

func (r *uncertainOpeningRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	r.calls++
	if r.calls > 1 && r.failReconcile {
		return db.ErrUnavailable
	}
	err := r.TxRunner.InTenantTx(ctx, tenantID, fn)
	if r.calls == 1 && err == nil {
		return db.ErrUnavailable
	}
	return err
}

func TestOpeningCommitUncertaintyReconcilesAndRemainsRecoverable(t *testing.T) {
	f := e2e.New(t, pgtest.AppPool(t))
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	email := "opening-commit@example.test"
	created, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Commit opening", Email: &email, Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	input := OpeningCommand{RequestID: uuid.New(), PartyID: created.ID, Role: party.RoleCustomer, BalanceCents: 123,
		Currency: "ARS", EffectiveOn: f.Clock.Now().In(location).Format("2006-01-02"), Description: "commit uncertain", ConfirmResidual: true}
	runner := &uncertainOpeningRunner{TxRunner: f.Runner}
	service := NewService(runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	receipt, err := service.CreateOpening(ctx, admin, input, audit.Entry{})
	if err != nil || runner.calls != 2 || receipt.RequestID != input.RequestID {
		t.Fatalf("uncertain opening receipt=%+v err=%v calls=%d", receipt, err, runner.calls)
	}
	unknownInput := input
	unknownInput.RequestID = uuid.New()
	unknownInput.Currency = "USD" // the ARS book already has its opening
	unknownRunner := &uncertainOpeningRunner{TxRunner: f.Runner, failReconcile: true}
	unknownService := NewService(unknownRunner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	if _, err := unknownService.CreateOpening(ctx, admin, unknownInput, audit.Entry{}); !errors.Is(err, db.ErrUnavailable) {
		t.Fatalf("unproved commit err=%v, want unavailable", err)
	}
	replayed, err := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock).CreateOpening(ctx, admin, unknownInput, audit.Entry{})
	if err != nil || replayed.RequestID != unknownInput.RequestID {
		t.Fatalf("replay after unknown commit receipt=%+v err=%v", replayed, err)
	}
}

func operationVoidInput() operation.VoidInput {
	return operation.VoidInput{RequestID: uuid.New(), Reason: "corrección"}
}
