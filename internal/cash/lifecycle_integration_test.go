//go:build integration

package cash

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var errSecondTransferLeg = errors.New("test: second transfer leg rejected")

type lifecycleFailingRow struct{ err error }

func (r lifecycleFailingRow) Scan(...any) error { return r.err }

type lifecycleFailingTransferTx struct {
	db.Tx
	insertCount int
}

func (tx *lifecycleFailingTransferTx) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	if strings.Contains(query, "INSERT INTO app.cash_movements") {
		tx.insertCount++
		if tx.insertCount == 2 {
			return lifecycleFailingRow{err: errSecondTransferLeg}
		}
	}
	return tx.Tx.QueryRow(ctx, query, args...)
}

type lifecycleFailingTransferRunner struct{ db.TxRunner }

func (r lifecycleFailingTransferRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		return fn(ctx, &lifecycleFailingTransferTx{Tx: tx})
	})
}

// T-006-B301 (M1, M3): a cross-currency transfer stores two exact legs and void removes both atomically.
func TestCrossCurrencyTransferPersistsAndVoidsBothLegs(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	ctx := context.Background()
	var sourceID uuid.UUID
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, p.TenantID).Scan(&sourceID)
	}); err != nil {
		t.Fatal(err)
	}
	created, err := service.CreateAccount(ctx, p, CreateAccountCommand{RequestID: uuid.New(), Name: "Cuenta USD Fase 3", Type: "bank", Currency: "USD",
		OpeningBalance: Money{AmountCents: 0, Currency: "USD"}, OpeningDate: time.Now().UTC().Format("2006-01-02")}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	command := TransferCommand{RequestID: uuid.New(), EffectiveOn: time.Now().UTC().Format("2006-01-02"),
		SourceAccountID: sourceID, DestinationAccountID: *created.AccountID, SourceAmount: Money{AmountCents: 14500, Currency: "ARS"},
		DestinationAmount: Money{AmountCents: 10, Currency: "USD"}}
	results := make(chan CommandReceipt, 2)
	failures := make(chan error, 2)
	var group sync.WaitGroup
	for i := 0; i < 2; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			receipt, err := service.CreateTransfer(ctx, p, command, audit.Entry{})
			if err != nil {
				failures <- err
				return
			}
			results <- receipt
		}()
	}
	group.Wait()
	close(results)
	close(failures)
	for err := range failures {
		t.Fatal(err)
	}
	receipts := make([]CommandReceipt, 0, 2)
	for receipt := range results {
		receipts = append(receipts, receipt)
	}
	if len(receipts) != 2 || receipts[0].OperationID == nil || receipts[1].OperationID == nil || *receipts[0].OperationID != *receipts[1].OperationID {
		t.Fatalf("simultaneous transfer receipts = %+v", receipts)
	}
	transfer := receipts[0]
	if transfer.OperationID == nil || len(transfer.AccountRevisions) != 2 {
		t.Fatalf("transfer receipt = %+v", transfer)
	}
	var legs int
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.cash_movements WHERE tenant_id=$1 AND operation_id=$2 AND classification='internal_transfer'`, p.TenantID, *transfer.OperationID).Scan(&legs)
	}); err != nil {
		t.Fatal(err)
	}
	if legs != 2 {
		t.Fatalf("persisted transfer legs = %d; want 2", legs)
	}
	voided, err := service.VoidOperation(ctx, p, *transfer.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "Corrección"}, audit.Entry{})
	if err != nil || len(voided.AccountRevisions) != 2 {
		t.Fatalf("void receipt = %+v, %v; want both account revisions", voided, err)
	}
}

// T-006-B301 (M5, M7): an empty account can be archived and restored with an expected revision.
func TestEmptyMoneyAccountCanBeArchivedAndRestored(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	created, err := service.CreateAccount(context.Background(), p, CreateAccountCommand{RequestID: uuid.New(), Name: "Cuenta ciclo", Type: "bank", Currency: "ARS",
		OpeningBalance: Money{AmountCents: 0, Currency: "ARS"}, OpeningDate: time.Now().UTC().Format("2006-01-02")}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	account, err := service.GetAccount(context.Background(), p, *created.AccountID, nil)
	if err != nil {
		t.Fatal(err)
	}
	archived, err := service.ArchiveAccount(context.Background(), p, *created.AccountID, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: account.Revision}, audit.Entry{})
	if err != nil || archived.AccountRevisions[0].Revision != account.Revision+1 {
		t.Fatalf("archive = %+v, %v", archived, err)
	}
	restored, err := service.RestoreAccount(context.Background(), p, *created.AccountID, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: archived.AccountRevisions[0].Revision}, audit.Entry{})
	if err != nil || restored.AccountRevisions[0].Revision != archived.AccountRevisions[0].Revision+1 {
		t.Fatalf("restore = %+v, %v", restored, err)
	}
}

// T-006-B301 (M13): a blocked transfer void leaves no tombstone until the archived account is renamed and restored atomically.
func TestTransferVoidWithOccupiedArchivedNameIsAtomic(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	create := func(name string) uuid.UUID {
		t.Helper()
		receipt, err := service.CreateAccount(context.Background(), p, CreateAccountCommand{RequestID: uuid.New(), Name: name, Type: "bank", Currency: "ARS",
			OpeningBalance: Money{AmountCents: 0, Currency: "ARS"}, OpeningDate: time.Now().UTC().Format("2006-01-02")}, audit.Entry{})
		if err != nil {
			t.Fatal(err)
		}
		return *receipt.AccountID
	}
	sourceID, archivedID := create("Transfer source"), create("Occupied destination")
	first, err := service.CreateTransfer(context.Background(), p, TransferCommand{RequestID: uuid.New(), EffectiveOn: time.Now().UTC().Format("2006-01-02"),
		SourceAccountID: sourceID, DestinationAccountID: archivedID, SourceAmount: Money{AmountCents: 10, Currency: "ARS"}, DestinationAmount: Money{AmountCents: 10, Currency: "ARS"}}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.CreateTransfer(context.Background(), p, TransferCommand{RequestID: uuid.New(), EffectiveOn: time.Now().UTC().Format("2006-01-02"),
		SourceAccountID: archivedID, DestinationAccountID: sourceID, SourceAmount: Money{AmountCents: 10, Currency: "ARS"}, DestinationAmount: Money{AmountCents: 10, Currency: "ARS"}}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	account, err := service.GetAccount(context.Background(), p, archivedID, nil)
	if err != nil {
		t.Fatal(err)
	}
	archived, err := service.ArchiveAccount(context.Background(), p, archivedID, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: account.Revision}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	_ = create("Occupied destination")
	if _, err := service.RestoreAccount(context.Background(), p, archivedID, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: archived.AccountRevisions[0].Revision}, audit.Entry{}); !errors.Is(err, ErrAccountNameTaken) {
		t.Fatalf("restore with occupied name error = %v; want name taken", err)
	}
	if _, err := service.VoidOperation(context.Background(), p, *first.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "Ajuste"}, audit.Entry{}); !errors.Is(err, ErrVoidInvalidState) {
		t.Fatalf("first void error = %v; want invalid state", err)
	}
	account, err = service.GetAccount(context.Background(), p, archivedID, nil)
	if err != nil || !account.Archived {
		t.Fatalf("account changed after rejected void: %+v, %v", account, err)
	}
	updated, err := service.UpdateAccount(context.Background(), p, archivedID, AccountUpdateCommand{RequestID: uuid.New(), ExpectedRevision: archived.AccountRevisions[0].Revision, Name: ptrString("Renamed archived")}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	voided, err := service.VoidOperation(context.Background(), p, *first.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "Ajuste"}, audit.Entry{})
	accountRestored := false
	for _, warning := range voided.Warnings {
		accountRestored = accountRestored || warning == "account_restored"
	}
	if err != nil || len(voided.AccountRevisions) != 2 || !accountRestored {
		t.Fatalf("second void = %+v, %v; want restored transfer accounts and warning", voided, err)
	}
	account, err = service.GetAccount(context.Background(), p, archivedID, nil)
	if err != nil || account.Archived {
		t.Fatalf("account after successful transfer void = %+v, %v; want restored", account, err)
	}
	if updated.AccountRevisions[0].Revision != archived.AccountRevisions[0].Revision+1 {
		t.Fatalf("archived rename receipt = %+v", updated)
	}
}

// T-006-B301 (M5): even a voidable zero opening permanently fixes account type and currency.
func TestAccountCurrencyAndTypeRemainFixedAfterExplicitOpening(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	created, err := service.CreateAccount(context.Background(), p, CreateAccountCommand{RequestID: uuid.New(), Name: "Historical account", Type: "bank", Currency: "ARS",
		OpeningBalance: Money{AmountCents: 0, Currency: "ARS"}, OpeningDate: time.Now().UTC().Format("2006-01-02")}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	account, err := service.GetAccount(context.Background(), p, *created.AccountID, nil)
	if err != nil {
		t.Fatal(err)
	}
	changed, err := service.UpdateAccount(context.Background(), p, *created.AccountID, AccountUpdateCommand{RequestID: uuid.New(), ExpectedRevision: account.Revision, Currency: ptrCurrency(CurrencyUSD)}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	if changed.AccountRevisions[0].Revision != account.Revision+1 {
		t.Fatalf("currency change receipt = %+v", changed)
	}
	account, err = service.GetAccount(context.Background(), p, *created.AccountID, nil)
	if err != nil {
		t.Fatal(err)
	}
	opening, err := service.CreateOpening(context.Background(), p, *created.AccountID, OpeningCommand{RequestID: uuid.New(), ExpectedRevision: account.Revision,
		Balance: Money{AmountCents: 0, Currency: "USD"}, EffectiveOn: time.Now().UTC().Format("2006-01-02")}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.VoidOperation(context.Background(), p, *opening.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "Corrección"}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	account, err = service.GetAccount(context.Background(), p, *created.AccountID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateAccount(context.Background(), p, *created.AccountID, AccountUpdateCommand{RequestID: uuid.New(), ExpectedRevision: account.Revision, Type: ptrType(AccountOther)}, audit.Entry{}); !errors.Is(err, ErrAccountInvalidState) {
		t.Fatalf("type change after voided opening = %v; want invalid state", err)
	}
}

// T-006-B301 (M5): regular accounts accept all regular types before history, while only active names collide.
func TestAccountUpdateTypesAndCaseInsensitiveNameOccupancy(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	create := func(name string) uuid.UUID {
		t.Helper()
		receipt, err := service.CreateAccount(context.Background(), p, CreateAccountCommand{RequestID: uuid.New(), Name: name, Type: "bank", Currency: "ARS",
			OpeningBalance: Money{Currency: "ARS"}, OpeningDate: time.Now().UTC().Format("2006-01-02")}, audit.Entry{})
		if err != nil {
			t.Fatal(err)
		}
		return *receipt.AccountID
	}
	activeID, otherID, archivedOneID, archivedTwoID := create("Case-sensitive name"), create("Occupied Name"), create("Archived one"), create("Archived two")
	active, err := service.GetAccount(context.Background(), p, activeID, nil)
	if err != nil {
		t.Fatal(err)
	}
	updated, err := service.UpdateAccount(context.Background(), p, activeID, AccountUpdateCommand{RequestID: uuid.New(), ExpectedRevision: active.Revision,
		Type: ptrType(AccountCash), Currency: ptrCurrency(CurrencyUSD)}, audit.Entry{})
	if err != nil || updated.AccountRevisions[0].Revision != active.Revision+1 {
		t.Fatalf("pre-history type/currency update = %+v, %v; want cash/USD", updated, err)
	}
	active, err = service.GetAccount(context.Background(), p, activeID, nil)
	if err != nil || active.Type != string(AccountCash) || active.Currency != string(CurrencyUSD) {
		t.Fatalf("updated account = %+v, %v; want cash/USD", active, err)
	}
	if _, err := service.UpdateAccount(context.Background(), p, activeID, AccountUpdateCommand{RequestID: uuid.New(), ExpectedRevision: active.Revision,
		Name: ptrString("occupied name")}, audit.Entry{}); !errors.Is(err, ErrAccountNameTaken) {
		t.Fatalf("case-insensitive active name collision = %v; want name taken", err)
	}
	activeAfter, err := service.GetAccount(context.Background(), p, activeID, nil)
	if err != nil || activeAfter.Name != "Case-sensitive name" || activeAfter.Revision != active.Revision {
		t.Fatalf("account changed after name conflict: %+v, %v", activeAfter, err)
	}
	for _, id := range []uuid.UUID{archivedOneID, archivedTwoID} {
		account, err := service.GetAccount(context.Background(), p, id, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := service.ArchiveAccount(context.Background(), p, id, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: account.Revision}, audit.Entry{}); err != nil {
			t.Fatal(err)
		}
	}
	archivedOne, err := service.GetAccount(context.Background(), p, archivedOneID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateAccount(context.Background(), p, archivedOneID, AccountUpdateCommand{RequestID: uuid.New(), ExpectedRevision: archivedOne.Revision,
		Name: ptrString("Occupied Name"), Type: ptrType(AccountWallet), Currency: ptrCurrency(CurrencyUSD)}, audit.Entry{}); err != nil {
		t.Fatalf("archived account rename to active name = %v; want success", err)
	}
	archivedTwo, err := service.GetAccount(context.Background(), p, archivedTwoID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateAccount(context.Background(), p, archivedTwoID, AccountUpdateCommand{RequestID: uuid.New(), ExpectedRevision: archivedTwo.Revision,
		Name: ptrString("occupied name")}, audit.Entry{}); err != nil {
		t.Fatalf("archived account rename to another archived name = %v; want success", err)
	}
	if otherID == activeID {
		t.Fatal("test accounts must be distinct")
	}
}

// T-006-B301 (M7): the cash-book lock serializes posting against archiving a zero-balance account.
func TestTransferRacingAccountArchiveLeavesOneValidState(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	create := func(name string) uuid.UUID {
		t.Helper()
		receipt, err := service.CreateAccount(context.Background(), p, CreateAccountCommand{RequestID: uuid.New(), Name: name, Type: "bank", Currency: "ARS",
			OpeningBalance: Money{Currency: "ARS"}, OpeningDate: time.Now().UTC().Format("2006-01-02")}, audit.Entry{})
		if err != nil {
			t.Fatal(err)
		}
		return *receipt.AccountID
	}
	sourceID, destinationID := create("Race source"), create("Race destination")
	destination, err := service.GetAccount(context.Background(), p, destinationID, nil)
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	transferResult := make(chan error, 1)
	archiveResult := make(chan error, 1)
	go func() {
		<-start
		_, err := service.CreateTransfer(context.Background(), p, TransferCommand{RequestID: uuid.New(), EffectiveOn: time.Now().UTC().Format("2006-01-02"),
			SourceAccountID: sourceID, DestinationAccountID: destinationID, SourceAmount: Money{AmountCents: 10, Currency: "ARS"},
			DestinationAmount: Money{AmountCents: 10, Currency: "ARS"}}, audit.Entry{})
		transferResult <- err
	}()
	go func() {
		<-start
		_, err := service.ArchiveAccount(context.Background(), p, destinationID, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: destination.Revision}, audit.Entry{})
		archiveResult <- err
	}()
	close(start)
	transferErr, archiveErr := <-transferResult, <-archiveResult
	account, err := service.GetAccount(context.Background(), p, destinationID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if transferErr == nil {
		if !errors.Is(archiveErr, ErrAccountInvalidState) || account.Archived || account.Balance.AmountCents != 10 {
			t.Fatalf("transfer won race: transfer=%v archive=%v account=%+v", transferErr, archiveErr, account)
		}
	} else if isArchivedDestinationError(transferErr) {
		if archiveErr != nil || !account.Archived || account.Balance.AmountCents != 0 {
			t.Fatalf("archive won race: transfer=%v archive=%v account=%+v", transferErr, archiveErr, account)
		}
	} else {
		t.Fatalf("unexpected transfer race error: %v", transferErr)
	}
}

// T-006-B301 (M7): nonzero balances block archive; restore requires the latest revision after archived rename.
func TestArchiveRejectsBalanceThenRenameAndRestoreUseLatestRevision(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	create := func(name string) uuid.UUID {
		t.Helper()
		receipt, err := service.CreateAccount(context.Background(), p, CreateAccountCommand{RequestID: uuid.New(), Name: name, Type: "bank", Currency: "ARS",
			OpeningBalance: Money{Currency: "ARS"}, OpeningDate: time.Now().UTC().Format("2006-01-02")}, audit.Entry{})
		if err != nil {
			t.Fatal(err)
		}
		return *receipt.AccountID
	}
	sourceID, targetID := create("Nonzero archive source"), create("Nonzero archive target")
	target, err := service.GetAccount(context.Background(), p, targetID, nil)
	if err != nil {
		t.Fatal(err)
	}
	transfer, err := service.CreateTransfer(context.Background(), p, TransferCommand{RequestID: uuid.New(), EffectiveOn: time.Now().UTC().Format("2006-01-02"),
		SourceAccountID: sourceID, DestinationAccountID: targetID, SourceAmount: Money{AmountCents: 15, Currency: "ARS"}, DestinationAmount: Money{AmountCents: 15, Currency: "ARS"}}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ArchiveAccount(context.Background(), p, targetID, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: target.Revision}, audit.Entry{}); !errors.Is(err, ErrAccountInvalidState) {
		t.Fatalf("archive nonzero account error = %v; want invalid state", err)
	}
	if _, err := service.VoidOperation(context.Background(), p, *transfer.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "Dejar cuenta vacía"}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	target, err = service.GetAccount(context.Background(), p, targetID, nil)
	if err != nil || target.Balance.AmountCents != 0 {
		t.Fatalf("target after void = %+v, %v; want zero", target, err)
	}
	archived, err := service.ArchiveAccount(context.Background(), p, targetID, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: target.Revision}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.RestoreAccount(context.Background(), p, targetID, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: target.Revision}, audit.Entry{}); !errors.Is(err, ErrAccountInvalidState) {
		t.Fatalf("restore with stale revision error = %v; want invalid state", err)
	}
	renamed, err := service.UpdateAccount(context.Background(), p, targetID, AccountUpdateCommand{RequestID: uuid.New(), ExpectedRevision: archived.AccountRevisions[0].Revision,
		Name: ptrString("Renamed after archive")}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	restored, err := service.RestoreAccount(context.Background(), p, targetID, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: renamed.AccountRevisions[0].Revision}, audit.Entry{})
	if err != nil || restored.AccountRevisions[0].Revision != renamed.AccountRevisions[0].Revision+1 {
		t.Fatalf("restore with renamed revision = %+v, %v; want success", restored, err)
	}
	account, err := service.GetAccount(context.Background(), p, targetID, nil)
	if err != nil || account.Archived || account.Name != "Renamed after archive" {
		t.Fatalf("restored account = %+v, %v; want active renamed account", account, err)
	}
}

func isArchivedDestinationError(err error) bool {
	var fields AccountFields
	return errors.As(err, &fields) && fields["destination_account_id"] == "invalid_state"
}

func ptrCurrency(value Currency) *Currency { return &value }

// T-006-B301 (M6): a zero opening is a current opening without a movement and can be replaced only after its void.
func TestExplicitOpeningMustBeVoidedBeforeCorrection(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	created, err := service.CreateAccount(context.Background(), p, CreateAccountCommand{RequestID: uuid.New(), Name: "Opening correction", Type: "bank", Currency: "ARS",
		OpeningBalance: Money{AmountCents: 0, Currency: "ARS"}, OpeningDate: time.Now().UTC().Format("2006-01-02")}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	account, err := service.GetAccount(context.Background(), p, *created.AccountID, nil)
	if err != nil {
		t.Fatal(err)
	}
	opening, err := service.CreateOpening(context.Background(), p, *created.AccountID, OpeningCommand{RequestID: uuid.New(), ExpectedRevision: account.Revision,
		Balance: Money{AmountCents: 0, Currency: "ARS"}, EffectiveOn: time.Now().UTC().Format("2006-01-02")}, audit.Entry{})
	if err != nil || opening.OperationID == nil {
		t.Fatalf("zero opening = %+v, %v", opening, err)
	}
	account, err = service.GetAccount(context.Background(), p, *created.AccountID, nil)
	if err != nil || account.CurrentOpening == nil || account.CurrentOpening.OperationID != *opening.OperationID {
		t.Fatalf("current opening = %+v, %v", account.CurrentOpening, err)
	}
	if _, err := service.CreateOpening(context.Background(), p, *created.AccountID, OpeningCommand{RequestID: uuid.New(), ExpectedRevision: account.Revision,
		Balance: Money{AmountCents: 10, Currency: "ARS"}, EffectiveOn: time.Now().UTC().Format("2006-01-02")}, audit.Entry{}); !errors.Is(err, ErrAccountInvalidState) {
		t.Fatalf("second live opening error = %v", err)
	}
	if _, err := service.VoidOperation(context.Background(), p, *opening.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "Corregir apertura"}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	corrected, err := service.CreateOpening(context.Background(), p, *created.AccountID, OpeningCommand{RequestID: uuid.New(), ExpectedRevision: account.Revision,
		Balance: Money{AmountCents: 10, Currency: "ARS"}, EffectiveOn: time.Now().UTC().Format("2006-01-02")}, audit.Entry{})
	if err != nil || corrected.OperationID == nil || *corrected.OperationID == *opening.OperationID {
		t.Fatalf("corrected opening = %+v, %v", corrected, err)
	}
}

// T-006-B301 (M4): an audit failure after both transfer legs rolls back the operation, legs and request receipt.
func TestTransferAuditFailureRollsBackBothLegs(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	service := NewService(f.Runner, failingOpeningAudit{}, f.Companies, f.Users, f.Settings, f.Clock, LabelProviders{Parties: f.Parties, Projects: f.Projects})
	created := func(name string) uuid.UUID {
		t.Helper()
		receipt, err := openingService(f, f.Runner, audit.NewRecorder()).CreateAccount(context.Background(), p, CreateAccountCommand{RequestID: uuid.New(), Name: name, Type: "bank", Currency: "ARS",
			OpeningBalance: Money{AmountCents: 0, Currency: "ARS"}, OpeningDate: time.Now().UTC().Format("2006-01-02")}, audit.Entry{})
		if err != nil {
			t.Fatal(err)
		}
		return *receipt.AccountID
	}
	sourceID, destinationID := created("Audit source"), created("Audit destination")
	requestID := uuid.New()
	_, err := service.CreateTransfer(context.Background(), p, TransferCommand{RequestID: requestID, EffectiveOn: time.Now().UTC().Format("2006-01-02"),
		SourceAccountID: sourceID, DestinationAccountID: destinationID, SourceAmount: Money{AmountCents: 1, Currency: "ARS"}, DestinationAmount: Money{AmountCents: 1, Currency: "ARS"}}, audit.Entry{})
	if err == nil {
		t.Fatal("transfer succeeded despite injected audit failure")
	}
	var transfers, legs, commands int
	if err := f.Runner.InTenantTx(context.Background(), p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.operations WHERE tenant_id=$1 AND kind='transfer'`, p.TenantID).Scan(&transfers); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.cash_movements WHERE tenant_id=$1 AND classification='internal_transfer'`, p.TenantID).Scan(&legs); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.operation_commands WHERE tenant_id=$1 AND request_id=$2`, p.TenantID, requestID).Scan(&commands)
	}); err != nil {
		t.Fatal(err)
	}
	if transfers != 0 || legs != 0 || commands != 0 {
		t.Fatalf("partial transfer persisted: operations=%d legs=%d commands=%d", transfers, legs, commands)
	}
}

// T-006-B301 (M4): failure while inserting the second transfer leg rolls back the operation and first leg.
func TestTransferSecondLegFailureRollsBackOperationAndFirstLeg(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	service := openingService(f, lifecycleFailingTransferRunner{TxRunner: f.Runner}, audit.NewRecorder())
	create := func(name string) uuid.UUID {
		t.Helper()
		receipt, err := openingService(f, f.Runner, audit.NewRecorder()).CreateAccount(context.Background(), p, CreateAccountCommand{RequestID: uuid.New(), Name: name,
			Type: "bank", Currency: "ARS", OpeningBalance: Money{Currency: "ARS"}, OpeningDate: time.Now().UTC().Format("2006-01-02")}, audit.Entry{})
		if err != nil {
			t.Fatal(err)
		}
		return *receipt.AccountID
	}
	sourceID, destinationID := create("Second-leg source"), create("Second-leg destination")
	requestID := uuid.New()
	_, err := service.CreateTransfer(context.Background(), p, TransferCommand{RequestID: requestID, EffectiveOn: time.Now().UTC().Format("2006-01-02"),
		SourceAccountID: sourceID, DestinationAccountID: destinationID, SourceAmount: Money{AmountCents: 10, Currency: "ARS"},
		DestinationAmount: Money{AmountCents: 10, Currency: "ARS"}}, audit.Entry{})
	if !errors.Is(err, errSecondTransferLeg) {
		t.Fatalf("second-leg error = %v; want injected failure", err)
	}
	var operations, movements int
	if err := f.Runner.InTenantTx(context.Background(), p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.operations WHERE tenant_id=$1 AND owner='cash' AND kind='transfer'`, p.TenantID).Scan(&operations); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.cash_movements WHERE tenant_id=$1 AND classification='internal_transfer'`, p.TenantID).Scan(&movements)
	}); err != nil {
		t.Fatal(err)
	}
	if operations != 0 || movements != 0 {
		t.Fatalf("rollback left operations=%d movements=%d; want zero", operations, movements)
	}
}
