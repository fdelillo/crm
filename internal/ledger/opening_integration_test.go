//go:build integration

package ledger

import (
	"context"
	"errors"
	"fmt"
	"sort"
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
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"net/http/httptest"
)

// T-007-B101 (R2/R13/R17, Q3/Q5/Q6/Q7): opening is tenant-scoped, residual-only, replay-safe and derives role balances.
func TestOpeningCreatesResidualLedgerAndReplays(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	email := "opening@example.test"
	created, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Opening customer", Email: &email, Roles: []party.Role{party.RoleCustomer, party.RoleSupplier, party.RoleEmployee}}, party.RequestMeta{})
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
	supplierOpening, err := service.CreateOpening(ctx, admin, supplierInput, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	supplierSummary, err := service.Summary(ctx, admin.TenantID, created.ID, party.RoleSupplier, nil)
	if err != nil || len(supplierSummary.OpeningPayables) != 1 || supplierSummary.OpeningPayables[0].Pending.AmountCents != 500 ||
		supplierSummary.OpeningPayables[0].OpeningID != supplierOpening.ResourceID {
		t.Fatalf("supplier summary=%+v err=%v", supplierSummary, err)
	}
	supplierHistory, err := service.Entries(ctx, admin.TenantID, created.ID, party.RoleSupplier, EntryFilter{Currency: "ARS", Status: "all", Limit: 10})
	if err != nil || len(supplierHistory.Items) != 1 {
		t.Fatalf("supplier opening history=%+v err=%v", supplierHistory, err)
	}
	pendingOpening := supplierSummary.OpeningPayables[0]
	if pendingOpening.OpeningID != supplierHistory.Items[0].SourceID || pendingOpening.OperationID != supplierOpening.OperationID ||
		pendingOpening.EffectiveOn != day || supplierHistory.Items[0].EffectiveOn != day {
		t.Fatalf("supplier pending opening=%+v history=%+v; want matching source, operation and effective date", pendingOpening, supplierHistory.Items[0])
	}
	debtorInput := supplierInput
	debtorInput.RequestID = uuid.New()
	debtorInput.BalanceCents = 300
	debtorInput.Currency = "USD"
	if _, err := service.CreateOpening(ctx, admin, debtorInput, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	supplierSummary, err = service.Summary(ctx, admin.TenantID, created.ID, party.RoleSupplier, nil)
	if err != nil || len(supplierSummary.OpeningPayables) != 1 || supplierSummary.OpeningPayables[0].Amount != (SignedMoney{AmountCents: 500, Currency: "ARS"}) {
		t.Fatalf("supplier summary with debtor opening=%+v err=%v, want only ARS creditor opening", supplierSummary, err)
	}
	priorDate, err := time.Parse("2006-01-02", day)
	if err != nil {
		t.Fatal(err)
	}
	priorDate = priorDate.AddDate(0, 0, -1)
	priorSummary, err := service.Summary(ctx, admin.TenantID, created.ID, party.RoleSupplier, &priorDate)
	if err != nil || len(priorSummary.OpeningPayables) != 0 {
		t.Fatalf("supplier summary before opening=%+v err=%v, want no payable opening", priorSummary, err)
	}
	employeeSummary, err := service.Summary(ctx, admin.TenantID, created.ID, party.RoleEmployee, nil)
	if err != nil || len(employeeSummary.OpeningPayables) != 0 {
		t.Fatalf("employee summary=%+v err=%v, want no opening payables", employeeSummary, err)
	}
	if _, err := service.VoidOperation(ctx, admin, first.OperationID, operationVoidInput(), audit.Entry{}); !errors.Is(err, db.ErrUnavailable) {
		t.Fatalf("void error=%v, want unavailable because the cash void participant is not installed", err)
	}
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	service.SetCashVoidParticipant(cashService)
	service.SetCashPoster(cashService)
	if _, err := service.VoidOperation(ctx, admin, supplierOpening.OperationID, operation.VoidInput{RequestID: uuid.New(), Reason: "Remove opening"}, audit.Entry{}); err != nil {
		t.Fatalf("void supplier creditor opening: %v", err)
	}
	voidedSupplierSummary, err := service.Summary(ctx, admin.TenantID, created.ID, party.RoleSupplier, nil)
	if err != nil || len(voidedSupplierSummary.OpeningPayables) != 0 {
		t.Fatalf("supplier summary after opening void=%+v err=%v, want no payable opening", voidedSupplierSummary, err)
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
	f := newReceiptScenario(t)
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
	voidOpening := operation.VoidInput{RequestID: uuid.New(), Reason: "Error de PIN: corregir apertura"}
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
	expenseCategory, err := f.Settings.CreateCategory(ctx, admin.Principal, "General expense", settings.CategoryType("expense"), settings.RequestMeta{})
	if err != nil {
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
	var archivedActivityRevision int64
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT activity_revision FROM app.money_accounts WHERE tenant_id=$1 AND id=$2`, admin.Principal.TenantID, *account.AccountID).Scan(&archivedActivityRevision)
	}); err != nil {
		t.Fatal(err)
	}
	voidReason := "token: 123"
	voidReceipt, err := service.VoidOperation(ctx, admin.Principal, receipt.OperationID, operation.VoidInput{RequestID: uuid.New(), Reason: voidReason}, audit.Entry{})
	if err != nil {
		t.Fatalf("void receipt: %v", err)
	}
	if _, err := service.VoidOperation(ctx, admin.Principal, receipt.OperationID, operation.VoidInput{RequestID: uuid.New(), Reason: "Different later reason"}, audit.Entry{}); err != nil {
		t.Fatalf("void receipt replay with another request: %v", err)
	}
	voidedReceipt, err := service.GetCustomerReceipt(ctx, admin.Principal.TenantID, receipt.ResourceID)
	if err != nil || voidedReceipt.Void == nil || voidedReceipt.Void.Reason != voidReason {
		t.Fatalf("voided receipt=%+v err=%v; want original void reason preserved", voidedReceipt, err)
	}
	if len(voidReceipt.Warnings) != 2 || voidReceipt.Warnings[0] != "account_restored" || voidReceipt.Warnings[1] != "negative_balance" {
		t.Fatalf("void receipt warnings=%v, want account_restored and negative_balance", voidReceipt.Warnings)
	}
	var auditRows, reasonRows int
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log WHERE tenant_id=$1 AND action='operation.voided' AND target_id=$2`, admin.Principal.TenantID, receipt.OperationID).Scan(&auditRows); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log WHERE tenant_id=$1 AND action='operation.voided' AND target_id=$2 AND data ? 'reason'`, admin.Principal.TenantID, receipt.OperationID).Scan(&reasonRows); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if auditRows != 1 || reasonRows != 0 {
		t.Fatalf("void audit rows=%d with reason=%d; want owner/kind audit without user reason %q", auditRows, reasonRows, voidReason)
	}
	balances, err := service.Summary(ctx, admin.Principal.TenantID, created.ID, party.RoleCustomer, nil)
	if err != nil || len(balances.Balances) != 2 || balances.Balances[0].Balance.AmountCents != 0 {
		t.Fatalf("ledger after voids = %+v, %v; want zero ARS and USD balances", balances, err)
	}
	accountState, err := cashService.GetAccount(ctx, admin.Principal, *account.AccountID, nil)
	if err != nil || accountState.Balance.AmountCents != -100 || accountState.Archived || accountState.ActivityRevision != archivedActivityRevision+1 {
		t.Fatalf("cash after receipt void = %+v, %v; want restored account with -100", accountState, err)
	}
}

// T-007-B102 (R8): a mixed-currency receipt void revises every cash account exactly once.
func TestLedgerVoidCoordinatesMixedCurrencyCustomerReceipt(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	customer, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Mixed void customer", Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	service.SetCashPoster(cashService)
	service.SetCashVoidParticipant(cashService)
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location).Format("2006-01-02")
	accountIDs := make([]uuid.UUID, 0, 20)
	for i := 0; i < 20; i++ {
		currency := "USD"
		if i%2 == 0 {
			currency = "ARS"
		}
		account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: fmt.Sprintf("Mixed void %s %02d", currency, i+1), Type: "bank", Currency: currency,
			OpeningBalance: cash.Money{Currency: currency}, OpeningDate: today}, audit.Entry{})
		if err != nil {
			t.Fatal(err)
		}
		accountIDs = append(accountIDs, *account.AccountID)
	}
	createAndVoid := func(total int64, parts []ReceiptPart, label string) {
		t.Helper()
		receipt, err := service.CreateCustomerReceipt(ctx, admin.Principal, CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID,
			TotalCents: total, Currency: "USD", EffectiveOn: today, Description: label, ConfirmCredit: true, Settlements: parts}, audit.Entry{})
		if err != nil {
			t.Fatalf("create %s: %v", label, err)
		}
		beforeVoid := make(map[uuid.UUID]cash.MoneyAccount, len(parts))
		for _, part := range parts {
			state, err := cashService.GetAccount(ctx, admin.Principal, part.AccountID, nil)
			if err != nil {
				t.Fatalf("get %s account %s before void: %v", label, part.AccountID, err)
			}
			beforeVoid[part.AccountID] = state
		}
		voided, err := service.VoidOperation(ctx, admin.Principal, receipt.OperationID, operation.VoidInput{RequestID: uuid.New(), Reason: label + " correction"}, audit.Entry{})
		if err != nil {
			t.Fatalf("void %s: %v", label, err)
		}
		if len(voided.AccountRevisions) != len(parts) {
			t.Fatalf("%s account revisions=%+v, want %d", label, voided.AccountRevisions, len(parts))
		}
		seen := make(map[uuid.UUID]struct{}, len(voided.AccountRevisions))
		for _, revision := range voided.AccountRevisions {
			before, ok := beforeVoid[revision.AccountID]
			if !ok {
				t.Fatalf("%s returned unexpected account revision %+v", label, revision)
			}
			if _, duplicate := seen[revision.AccountID]; duplicate {
				t.Fatalf("%s returned duplicate account revision for %s: %+v", label, revision.AccountID, voided.AccountRevisions)
			}
			seen[revision.AccountID] = struct{}{}
			state, err := cashService.GetAccount(ctx, admin.Principal, revision.AccountID, nil)
			if err != nil || state.ActivityRevision != before.ActivityRevision+1 || revision.ActivityRevision != state.ActivityRevision || state.Balance.AmountCents != 0 {
				t.Fatalf("%s account %s after void=%+v revision=%+v err=%v; want one void activity revision and zero balance", label, revision.AccountID, state, revision, err)
			}
		}
		if len(seen) != len(parts) {
			t.Fatalf("%s revised %d distinct accounts, want %d", label, len(seen), len(parts))
		}
	}
	createAndVoid(100, []ReceiptPart{{Medium: "money_account", AccountID: accountIDs[0], CashAmountCents: 1000, CashCurrency: "ARS", SettlementAmountCents: 100, SettlementCurrency: "USD", SettlementAmountProvided: true}}, "one-account receipt")
	parts := make([]ReceiptPart, 0, 20)
	for i, id := range accountIDs {
		currency, cashAmount := "USD", int64(15)
		if i%2 == 0 {
			currency, cashAmount = "ARS", 1500
		}
		parts = append(parts, ReceiptPart{Medium: "money_account", AccountID: id, CashAmountCents: cashAmount, CashCurrency: currency,
			SettlementAmountCents: 15, SettlementCurrency: "USD", SettlementAmountProvided: true})
	}
	createAndVoid(300, parts, "twenty-account receipt")
	page, err := service.Entries(ctx, admin.Principal.TenantID, customer.ID, party.RoleCustomer, EntryFilter{Currency: "USD", Status: "all", Limit: 20})
	if err != nil || len(page.Items) != 2 || page.Items[0].Void == nil || page.Items[1].Void == nil {
		t.Fatalf("receipt ledger history=%+v err=%v; want both receipt revisions voided", page, err)
	}
}

// T-007-B102 (DD-2/R2/R8): a retroactive opening cannot make a chronological ledger prefix exceed the safe range.
func TestOpeningRejectsOutOfRangeChronologicalPrefixAfterReceipt(t *testing.T) {
	f := newReceiptScenario(t)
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

// T-007-B102 (DD-2/R8): voiding an opening that breaks a later ledger prefix rolls back every effect.
func TestVoidOpeningRejectsOutOfRangePrefixAndRollsBack(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	customer, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Void opening prefix customer", Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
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
	// The second account is in USD: two accounts holding MAX in one currency would exceed the currency total.
	accounts := make([]uuid.UUID, 2)
	currencies := []string{"ARS", "USD"}
	cashAmounts := []int64{MaxSafeAmountCents, 100}
	for i := range accounts {
		account, err := cashService.CreateAccount(ctx, admin, cash.CreateAccountCommand{RequestID: uuid.New(), Name: fmt.Sprintf("Prefix safe account %d", i+1), Type: "bank", Currency: currencies[i],
			OpeningBalance: cash.Money{Currency: currencies[i]}, OpeningDate: receiptDay}, audit.Entry{})
		if err != nil {
			t.Fatal(err)
		}
		accounts[i] = *account.AccountID
		if _, err := service.CreateCustomerReceipt(ctx, admin, CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID, TotalCents: MaxSafeAmountCents,
			Currency: "ARS", EffectiveOn: receiptDay, Description: fmt.Sprintf("Safe receipt %d", i+1), ConfirmCredit: true,
			Settlements: []ReceiptPart{{Medium: "money_account", AccountID: accounts[i], CashAmountCents: cashAmounts[i], CashCurrency: currencies[i],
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
		if err != nil || account.Balance.AmountCents != cashAmounts[i] {
			t.Fatalf("account %d after rejected void=%+v err=%v; want the received amount", i+1, account, err)
		}
	}
	if _, err := service.Summary(ctx, admin.TenantID, customer.ID, party.RoleCustomer, nil); err != nil {
		t.Fatalf("ledger after rejected void is not consultable: %v", err)
	}
}

// T-007-B102 (R2/R8): prefix validation reads the 20,002nd entry and rolls back unsafe writes.
func TestOpeningRejectsUnsafePrefixAfterTwentyThousandOneEntries(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	customer, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Large prefix customer", Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location)
	oldDate, todayDate := today.AddDate(0, 0, -1).Format("2006-01-02"), today.Format("2006-01-02")
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	service.SetCashPoster(cashService)
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Large prefix account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: oldDate}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := service.CreateCustomerReceipt(ctx, admin.Principal, CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID, TotalCents: 1, Currency: "ARS", EffectiveOn: oldDate,
		Description: "Large prefix source receipt", ConfirmCredit: true, Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID, CashAmountCents: 1, CashCurrency: "ARS", SettlementAmountCents: 1, SettlementCurrency: "ARS", SettlementAmountProvided: true}}}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	var ledgerID uuid.UUID
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		ledgerRow, err := tx.Query(ctx, `SELECT id FROM app.party_ledgers WHERE tenant_id=$1 AND party_id=$2 AND role='customer' AND currency='ARS'`, admin.Principal.TenantID, customer.ID)
		if err != nil {
			return err
		}
		if !ledgerRow.Next() {
			ledgerRow.Close()
			return errors.New("ARS ledger not found")
		}
		if err := ledgerRow.Scan(&ledgerID); err != nil {
			ledgerRow.Close()
			return err
		}
		ledgerRow.Close()
		_, err = tx.Exec(ctx, `INSERT INTO app.ledger_entries (tenant_id, ledger_id, operation_id, line_number, kind, source_id, signed_amount_cents, currency, effective_on, description)
SELECT $1, $2, $3, n::smallint, 'customer_receipt', $4, 1, 'ARS', $5::date, 'bulk prefix fixture'
FROM generate_series(2, 20001) AS n`, admin.Principal.TenantID, ledgerID, receipt.OperationID, receipt.ResourceID, oldDate)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	_, err = service.CreateOpening(ctx, admin.Principal, OpeningCommand{RequestID: uuid.New(), PartyID: customer.ID, Role: party.RoleCustomer,
		BalanceCents: MaxSafeAmountCents, Currency: "ARS", EffectiveOn: todayDate, Description: "must roll back", ConfirmResidual: true}, audit.Entry{})
	var fields party.FieldErrors
	if !errors.As(err, &fields) || fields["balance.amount_cents"] != "invalid_value" {
		t.Fatalf("opening after 20,001 entries error=%v fields=%v, want unsafe prefix validation", err, fields)
	}
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		var rows, openings int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.ledger_entries WHERE tenant_id=$1 AND ledger_id=$2`, admin.Principal.TenantID, ledgerID).Scan(&rows); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.party_openings WHERE tenant_id=$1 AND ledger_id=$2`, admin.Principal.TenantID, ledgerID).Scan(&openings); err != nil {
			return err
		}
		if rows != 20001 || openings != 0 {
			t.Fatalf("after rejected opening entries=%d openings=%d, want 20001/0", rows, openings)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// T-007-B102 (DD-2/R8): an opening void checks chronological prefixes per currency.
func TestVoidOpeningKeepsChronologicalPrefixesWithinEachCurrency(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	customer, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Void opening prefix customer", Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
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
		BalanceCents: MaxSafeAmountCents, Currency: "ARS", EffectiveOn: early, Description: "Maximum ARS opening", ConfirmResidual: true}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		account, err := cashService.CreateAccount(ctx, admin, cash.CreateAccountCommand{RequestID: uuid.New(), Name: fmt.Sprintf("Prefix safe account %d", i+1), Type: "bank", Currency: "ARS",
			OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: receiptDay}, audit.Entry{})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := service.CreateCustomerReceipt(ctx, admin, CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID, TotalCents: 1,
			Currency: "USD", EffectiveOn: receiptDay, Description: fmt.Sprintf("Small USD receipt %d", i+1), ConfirmCredit: true,
			Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID, CashAmountCents: 1, CashCurrency: "ARS",
				SettlementAmountCents: 1, SettlementCurrency: "USD", SettlementAmountProvided: true}}}, audit.Entry{}); err != nil {
			t.Fatalf("create USD receipt %d: %v", i+1, err)
		}
	}
	if _, err := service.VoidOperation(ctx, admin, opening.OperationID, operation.VoidInput{RequestID: uuid.New(), Reason: "Correct maximum opening"}, audit.Entry{}); err != nil {
		t.Fatalf("void maximum ARS opening after small USD receipts: %v", err)
	}
	summary, err := service.Summary(ctx, admin.TenantID, customer.ID, party.RoleCustomer, nil)
	if err != nil || len(summary.Balances) != 2 || summary.Balances[0].Balance.AmountCents != 0 || summary.Balances[1].Balance.AmountCents != -2 {
		t.Fatalf("ledger after opening void=%+v err=%v; want ARS 0 and USD -2", summary, err)
	}
}

// T-007-B102 (DD-2): a failed prefix read is an operational error, distinct from an invalid prefix.
func TestOpeningPrefixReadFailurePropagatesUnavailable(t *testing.T) {
	f := newReceiptScenario(t)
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
	if err != nil || len(summary.Balances) != 2 || summary.Balances[0].Balance.AmountCents != 0 || summary.Balances[1].Balance.AmountCents != 0 {
		t.Fatalf("summary after failed prefix read=%+v err=%v; want ARS/USD zero balances and no persisted opening", summary, err)
	}
	var openings int
	if err := f.Runner.InTenantTx(ctx, admin.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.party_openings WHERE tenant_id=$1 AND ledger_id IN (SELECT id FROM app.party_ledgers WHERE tenant_id=$1 AND party_id=$2)`, admin.TenantID, created.ID).Scan(&openings)
	}); err != nil {
		t.Fatal(err)
	}
	if openings != 0 {
		t.Fatalf("failed prefix write left %d opening rows, want none", openings)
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
	f := newReceiptScenario(t)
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

type committedUncertainVoidRunner struct {
	db.TxRunner
	calls int
}

func (r *committedUncertainVoidRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	r.calls++
	err := r.TxRunner.InTenantTx(ctx, tenantID, fn)
	// The first transaction is the read-only preflight; the second one writes the void.
	if r.calls == 2 && err == nil {
		return db.ErrUnavailable
	}
	return err
}

// T-007-B102 (R9): a committed void is returned after the commit response is lost.
func TestLedgerVoidCommitUncertaintyReconcilesConfirmedVoid(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	email := "void-commit-uncertain@example.test"
	created, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Void committed", Email: &email, Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	day := companyToday(t, f)
	base := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	opening, err := base.CreateOpening(ctx, admin.Principal, OpeningCommand{RequestID: uuid.New(), PartyID: created.ID, Role: party.RoleCustomer,
		BalanceCents: 123, Currency: "ARS", EffectiveOn: day, Description: "Opening to void", ConfirmResidual: true}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	runner := &committedUncertainVoidRunner{TxRunner: f.Runner}
	service := NewService(runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	service.SetCashVoidParticipant(cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects}))
	input := operation.VoidInput{RequestID: uuid.New(), Reason: "Committed correction"}
	receipt, err := service.VoidOperation(ctx, admin.Principal, opening.OperationID, input, audit.Entry{})
	if err != nil || runner.calls != 3 || receipt.OperationID == nil || *receipt.OperationID != opening.OperationID || receipt.RequestID != input.RequestID {
		t.Fatalf("void receipt=%+v err=%v calls=%d; want reconciled committed void", receipt, err, runner.calls)
	}
	state, err := base.Summary(ctx, admin.Principal.TenantID, created.ID, party.RoleCustomer, nil)
	if err != nil || len(state.Balances) != 2 || state.Balances[0].Balance.AmountCents != 0 {
		t.Fatalf("ledger after reconciled void = %+v, %v; want zero balance", state, err)
	}
}

// T-007-B102 (R9): an uncertain rolled-back void returns 503 and leaves both books active.
func TestLedgerVoidUncertainRollbackReturnsUnavailable(t *testing.T) {
	f := newReceiptScenario(t)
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
	f := newReceiptScenario(t)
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
		BalanceCents: 1, Currency: "ARS", EffectiveOn: companyToday(t, f), Description: "retired", ConfirmResidual: true}, audit.Entry{})
	if !errors.Is(err, ErrRoleUnavailable) {
		t.Fatalf("retired role opening error=%v, want unavailable", err)
	}
}

// T-007-B101 (R14): an opening cannot reveal or mutate a foreign or absent party/role.
func TestOpeningRejectsForeignAndMissingPartyRoles(t *testing.T) {
	f := newReceiptScenario(t)
	admin := f.A.Users["admin"].Principal
	foreignAdmin := f.B.Users["admin"].Principal
	foreignEmail := "foreign-opening@example.test"
	foreignParty, err := f.Parties.Create(context.Background(), foreignAdmin,
		party.NewParty{Name: "Foreign opening party", Email: &foreignEmail, Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	localEmail := "local-opening-role@example.test"
	localParty, err := f.Parties.Create(context.Background(), admin,
		party.NewParty{Name: "Local customer only", Email: &localEmail, Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	date := companyToday(t, f)
	for _, tc := range []struct {
		name    string
		partyID uuid.UUID
		role    party.Role
	}{
		{name: "foreign tenant", partyID: foreignParty.ID, role: party.RoleCustomer},
		{name: "missing party", partyID: uuid.New(), role: party.RoleCustomer},
		{name: "missing role", partyID: localParty.ID, role: party.RoleSupplier},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := service.CreateOpening(context.Background(), admin, OpeningCommand{RequestID: uuid.New(), PartyID: tc.partyID, Role: tc.role,
				BalanceCents: 100, Currency: "ARS", EffectiveOn: date, Description: "must remain private", ConfirmResidual: true}, audit.Entry{})
			if !errors.Is(err, party.ErrNotFound) {
				t.Fatalf("opening error=%v, want not found", err)
			}
		})
	}
}

func TestIneligibleRoleOpeningsAreRejectedWithoutLedgerEffects(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	email := "employee-opening@example.test"
	created, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Opening multirole party", Email: &email, Roles: []party.Role{party.RoleCustomer, party.RoleSupplier, party.RoleEmployee, party.RolePartner}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	router := chi.NewRouter()
	RegisterRoutes(router, service, nil)
	for _, role := range []party.Role{party.RoleEmployee, party.RolePartner} {
		for _, currency := range []string{"ARS", "USD"} {
			for _, amount := range []int64{100, -100} {
				input := OpeningCommand{RequestID: uuid.New(), PartyID: created.ID, Role: role, BalanceCents: amount,
					Currency: currency, EffectiveOn: companyToday(t, f), Description: "not allowed", ConfirmResidual: true}
				var fields party.FieldErrors
				if _, err := service.CreateOpening(ctx, admin, input, audit.Entry{}); !errors.As(err, &fields) || fields["role"] != "invalid_value" {
					t.Fatalf("%s %d %s opening err=%v fields=%v, want role invalid_value", role, amount, currency, err, fields)
				}
				body := fmt.Sprintf(`{"request_id":%q,"balance":{"amount_cents":%d,"currency":%q},"effective_on":%q,"description":"not allowed","confirm_residual":true}`,
					input.RequestID.String(), amount, currency, input.EffectiveOn)
				req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/parties/%s/ledgers/%s/openings", created.ID, role), strings.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				req = req.WithContext(authz.WithPrincipal(ctx, admin))
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				if rec.Code != 422 || !strings.Contains(rec.Body.String(), `"field":"role"`) || !strings.Contains(rec.Body.String(), `"code":"invalid_value"`) {
					t.Fatalf("%s %d %s HTTP status=%d body=%s; want role invalid_value", role, amount, currency, rec.Code, rec.Body.String())
				}
			}
		}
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
		t.Fatalf("rejected employee/partner openings left facts: ledgers=%d openings=%d entries=%d operations=%d commands=%d audits=%d", ledgers, openings, entries, operations, commands, audits)
	}
}

// T-007-B101 (R10/R17): status, currency, date and pagination filters retain whole-book totals and opening source identity.
func TestLedgerEntriesFiltersKeepWholeBookBalances(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	email := "history-filter@example.test"
	customer, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "History filter customer", Email: &email, Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(service)
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	service.SetCashVoidParticipant(cashService)
	service.SetCashPoster(cashService)
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location).Format("2006-01-02")
	ars, err := service.CreateOpening(ctx, admin, OpeningCommand{RequestID: uuid.New(), PartyID: customer.ID, Role: party.RoleCustomer, BalanceCents: 125,
		Currency: "ARS", EffectiveOn: today, Description: "ARS history", ConfirmResidual: true}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	usd, err := service.CreateOpening(ctx, admin, OpeningCommand{RequestID: uuid.New(), PartyID: customer.ID, Role: party.RoleCustomer, BalanceCents: -300,
		Currency: "USD", EffectiveOn: today, Description: "USD history", ConfirmResidual: true}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.VoidOperation(ctx, admin, ars.OperationID, operationVoidInput(), audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	todayDate, err := time.Parse("2006-01-02", today)
	if err != nil {
		t.Fatal(err)
	}
	priorDate := todayDate.AddDate(0, 0, -1)
	account, err := cashService.CreateAccount(ctx, admin, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "History order account", Type: "bank", Currency: "ARS",
		OpeningBalance: cash.Money{AmountCents: 1000, Currency: "ARS"}, OpeningDate: todayDate.AddDate(0, 0, -3).Format("2006-01-02")}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	createReceipt := func(effectiveOn string, amount int64) CommandReceipt {
		receipt, err := service.CreateCustomerReceipt(ctx, admin, CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID, TotalCents: amount,
			Currency: "ARS", EffectiveOn: effectiveOn, Description: "History order receipt", ConfirmCredit: true,
			Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID, CashAmountCents: amount, CashCurrency: "ARS",
				SettlementAmountCents: amount, SettlementCurrency: "ARS", SettlementAmountProvided: true}}}, audit.Entry{})
		if err != nil {
			t.Fatal(err)
		}
		return receipt
	}
	olderReceipt := createReceipt(todayDate.AddDate(0, 0, -2).Format("2006-01-02"), 10)
	firstSameDayReceipt := createReceipt(priorDate.Format("2006-01-02"), 20)
	secondSameDayReceipt := createReceipt(priorDate.Format("2006-01-02"), 30)
	todayPage, err := service.Entries(ctx, admin.TenantID, customer.ID, party.RoleCustomer,
		EntryFilter{Currency: "ARS", Status: "all", From: &todayDate, To: &todayDate, Limit: 10})
	if err != nil || len(todayPage.Items) != 1 || todayPage.Items[0].Void == nil || todayPage.CurrentBalance.AmountCents != -60 {
		t.Fatalf("today date-filtered entries=%+v err=%v; want voided row and whole-book balance -60", todayPage, err)
	}
	priorPage, err := service.Entries(ctx, admin.TenantID, customer.ID, party.RoleCustomer,
		EntryFilter{Currency: "ARS", Status: "all", From: &priorDate, To: &priorDate, Limit: 10})
	if err != nil || len(priorPage.Items) != 2 || priorPage.CurrentBalance.AmountCents != -60 {
		t.Fatalf("prior date-filtered entries=%+v err=%v; want two rows and whole-book balance -60", priorPage, err)
	}
	allARS, err := service.Entries(ctx, admin.TenantID, customer.ID, party.RoleCustomer, EntryFilter{Currency: "ARS", Status: "all", Limit: 10})
	if err != nil || len(allARS.Items) != 4 || allARS.CurrentBalance.AmountCents != -60 {
		t.Fatalf("all ARS entries=%+v err=%v, want three receipts and voided opening with full balance -60", allARS, err)
	}
	expected := []uuid.UUID{olderReceipt.ResourceID, firstSameDayReceipt.ResourceID, secondSameDayReceipt.ResourceID, ars.ResourceID}
	ordered := append([]EntryView(nil), allARS.Items...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].EffectiveOn != ordered[j].EffectiveOn {
			return ordered[i].EffectiveOn < ordered[j].EffectiveOn
		}
		if !ordered[i].CreatedAt.Equal(ordered[j].CreatedAt) {
			return ordered[i].CreatedAt.Before(ordered[j].CreatedAt)
		}
		return ordered[i].ID.String() < ordered[j].ID.String()
	})
	for i := range ordered {
		if allARS.Items[i].ID != ordered[i].ID || allARS.Items[i].SourceID != expected[i] {
			t.Fatalf("history order=%+v; expected source order=%v", allARS.Items, expected)
		}
	}
	firstPage, err := service.Entries(ctx, admin.TenantID, customer.ID, party.RoleCustomer, EntryFilter{Currency: "ARS", Status: "all", Limit: 2})
	secondPage, err2 := service.Entries(ctx, admin.TenantID, customer.ID, party.RoleCustomer, EntryFilter{Currency: "ARS", Status: "all", Limit: 2, Offset: 2})
	if err != nil || err2 != nil || len(firstPage.Items) != 2 || len(secondPage.Items) != 2 ||
		firstPage.Items[0].SourceID != expected[0] || firstPage.Items[1].SourceID != expected[1] ||
		secondPage.Items[0].SourceID != expected[2] || secondPage.Items[1].SourceID != expected[3] {
		t.Fatalf("ordered pagination first=%+v err=%v second=%+v err=%v expected=%v", firstPage, err, secondPage, err2, expected)
	}
	activeARS, err := service.Entries(ctx, admin.TenantID, customer.ID, party.RoleCustomer, EntryFilter{Currency: "ARS", Status: "active", Limit: 10})
	if err != nil || len(activeARS.Items) != 3 || activeARS.CurrentBalance.AmountCents != -60 {
		t.Fatalf("active ARS entries=%+v err=%v, want three rows and balance -60", activeARS, err)
	}
	voidedARS, err := service.Entries(ctx, admin.TenantID, customer.ID, party.RoleCustomer, EntryFilter{Currency: "ARS", Status: "voided", Limit: 10})
	if err != nil || len(voidedARS.Items) != 1 || voidedARS.Items[0].SourceID != ars.ResourceID {
		t.Fatalf("voided ARS entries=%+v err=%v, want opening source %s", voidedARS, err, ars.ResourceID)
	}
	usdPage, err := service.Entries(ctx, admin.TenantID, customer.ID, party.RoleCustomer, EntryFilter{Currency: "USD", Status: "all", Limit: 1, Offset: 1})
	if err != nil || len(usdPage.Items) != 0 || usdPage.CurrentBalance.AmountCents != -300 {
		t.Fatalf("offset USD entries=%+v err=%v, want empty page with full balance -300", usdPage, err)
	}
	if usd.ResourceID == uuid.Nil {
		t.Fatal("USD opening has no resource id")
	}
}

// T-007-B101 (R10): history uses entry id as the final stable ordering key when date and timestamp tie.
func TestLedgerEntriesOrdersExactDateTimestampTiesByIDAcrossPages(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	customer := newHistoryCustomer(t, f, admin, "History tie customer")
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(service)
	today := companyToday(t, f)
	opening, err := service.CreateOpening(ctx, admin, OpeningCommand{RequestID: uuid.New(), PartyID: customer, Role: party.RoleCustomer,
		BalanceCents: 40, Currency: "ARS", EffectiveOn: today, Description: "Opening after tie rows", ConfirmResidual: true}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	todayDate, err := time.Parse("2006-01-02", today)
	if err != nil {
		t.Fatal(err)
	}
	tiedDate := todayDate.AddDate(0, 0, -1)
	tiedCreatedAt := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	entryIDs := []uuid.UUID{uuid.New(), uuid.New()}
	if entryIDs[1].String() < entryIDs[0].String() {
		entryIDs[0], entryIDs[1] = entryIDs[1], entryIDs[0]
	}
	operationIDs := []uuid.UUID{uuid.New(), uuid.New()}
	sourceIDs := []uuid.UUID{uuid.New(), uuid.New()}
	if err := f.Runner.InTenantTx(ctx, admin.TenantID, func(ctx context.Context, tx db.Tx) error {
		var ledgerID uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT id FROM app.party_ledgers WHERE tenant_id=$1 AND party_id=$2 AND role='customer' AND currency='ARS'`, admin.TenantID, customer).Scan(&ledgerID); err != nil {
			return err
		}
		for i := 1; i >= 0; i-- { // insert larger entry id first so the final key determines the observed order
			if _, err := tx.Exec(ctx, `INSERT INTO app.operations (id, tenant_id, owner, kind, effective_on, actor_user_id, created_at)
				VALUES ($1,$2,'ledger','party_opening',$3,$4,$5)`, operationIDs[i], admin.TenantID, tiedDate, admin.UserID, tiedCreatedAt); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO app.ledger_entries (id, tenant_id, ledger_id, operation_id, line_number, kind, source_id,
				signed_amount_cents, currency, effective_on, description, created_at)
				VALUES ($1,$2,$3,$4,1,'party_opening',$5,$6,'ARS',$7,'same timestamp fixture',$8)`,
				entryIDs[i], admin.TenantID, ledgerID, operationIDs[i], sourceIDs[i], int64(10*(i+1)), tiedDate, tiedCreatedAt); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	firstPage, err := service.Entries(ctx, admin.TenantID, customer, party.RoleCustomer,
		EntryFilter{Currency: "ARS", Status: "all", Limit: 1})
	if err != nil || len(firstPage.Items) != 1 || firstPage.Items[0].ID != entryIDs[0] || firstPage.Items[0].SourceID != sourceIDs[0] || !firstPage.Items[0].CreatedAt.Equal(tiedCreatedAt) {
		t.Fatalf("first tied history page=%+v err=%v; want smallest id %s", firstPage, err, entryIDs[0])
	}
	secondPage, err := service.Entries(ctx, admin.TenantID, customer, party.RoleCustomer,
		EntryFilter{Currency: "ARS", Status: "all", Limit: 1, Offset: 1})
	if err != nil || len(secondPage.Items) != 1 || secondPage.Items[0].ID != entryIDs[1] || secondPage.Items[0].SourceID != sourceIDs[1] || !secondPage.Items[0].CreatedAt.Equal(tiedCreatedAt) {
		t.Fatalf("second tied history page=%+v err=%v; want larger id %s", secondPage, err, entryIDs[1])
	}
	thirdPage, err := service.Entries(ctx, admin.TenantID, customer, party.RoleCustomer,
		EntryFilter{Currency: "ARS", Status: "all", Limit: 1, Offset: 2})
	if err != nil || len(thirdPage.Items) != 1 || thirdPage.Items[0].SourceID != opening.ResourceID {
		t.Fatalf("third history page=%+v err=%v; want later opening source %s", thirdPage, err, opening.ResourceID)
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
	f := newReceiptScenario(t)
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
