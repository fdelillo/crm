//go:build integration

package cash

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func revisionErrorMatches(err error, wantInvalidState bool) bool {
	if wantInvalidState {
		return errors.Is(err, ErrAccountInvalidState)
	}
	var fields AccountFields
	return errors.As(err, &fields) && fields["expected_revision"] == "invalid_value"
}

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
	created, err := service.CreateAccount(ctx, p, CreateAccountCommand{RequestID: uuid.New(), Name: "Cuenta banco USD", Type: "bank", Currency: "USD",
		OpeningBalance: Money{AmountCents: 0, Currency: "USD"}, OpeningDate: time.Now().UTC().Format("2006-01-02")}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	command := TransferCommand{RequestID: uuid.New(), EffectiveOn: time.Now().UTC().Format("2006-01-02"),
		SourceAccountID: *created.AccountID, DestinationAccountID: sourceID, SourceAmount: Money{AmountCents: 10, Currency: "USD"},
		DestinationAmount: Money{AmountCents: 14500, Currency: "ARS"}}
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
	var legs, usdOut, arsIn int
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.cash_movements WHERE tenant_id=$1 AND operation_id=$2 AND classification='internal_transfer'`, p.TenantID, *transfer.OperationID).Scan(&legs); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.cash_movements WHERE tenant_id=$1 AND operation_id=$2 AND account_id=$3 AND direction='out' AND amount_cents=10 AND amount_currency='USD'`, p.TenantID, *transfer.OperationID, *created.AccountID).Scan(&usdOut); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.cash_movements WHERE tenant_id=$1 AND operation_id=$2 AND account_id=$3 AND direction='in' AND amount_cents=14500 AND amount_currency='ARS'`, p.TenantID, *transfer.OperationID, sourceID).Scan(&arsIn)
	}); err != nil {
		t.Fatal(err)
	}
	if legs != 2 || usdOut != 1 || arsIn != 1 {
		t.Fatalf("persisted transfer legs=%d USD out=%d ARS in=%d; want 2, 1, 1", legs, usdOut, arsIn)
	}
	voided, err := service.VoidOperation(ctx, p, *transfer.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "Corrección"}, audit.Entry{})
	if err != nil || len(voided.AccountRevisions) != 2 {
		t.Fatalf("void receipt = %+v, %v; want both account revisions", voided, err)
	}
}

// T-006-B301 (M1, M4): income and a same-day transfer share chronological movement order and derived balances.
func TestTransferKeepsSameDayMovementOrderAndRunningBalances(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	ctx := context.Background()
	var sourceID, incomeCategoryID uuid.UUID
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, p.TenantID).Scan(&sourceID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Same day income','income') RETURNING id`, p.TenantID).Scan(&incomeCategoryID)
	}); err != nil {
		t.Fatal(err)
	}
	day := time.Now().UTC().Format("2006-01-02")
	destination, err := service.CreateAccount(ctx, p, CreateAccountCommand{RequestID: uuid.New(), Name: "Same day destination", Type: "bank", Currency: "ARS",
		OpeningBalance: Money{Currency: "ARS"}, OpeningDate: day}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateIncome(ctx, p, DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: day, AccountID: sourceID,
		Amount: Money{AmountCents: 100, Currency: "ARS"}, CategoryID: incomeCategoryID, Description: "Ingreso previo"}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateTransfer(ctx, p, TransferCommand{RequestID: uuid.New(), EffectiveOn: day, SourceAccountID: sourceID, DestinationAccountID: *destination.AccountID,
		SourceAmount: Money{AmountCents: 40, Currency: "ARS"}, DestinationAmount: Money{AmountCents: 40, Currency: "ARS"}}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id   uuid.UUID
		want []int64
	}{
		{sourceID, []int64{60, 100}}, {*destination.AccountID, []int64{40}},
	} {
		page, err := service.MovementHistory(ctx, p, tc.id, HistoryFilter{})
		if err != nil || len(page.Items) != len(tc.want) {
			t.Fatalf("history for %s = %+v, %v; want balances %v", tc.id, page.Items, err, tc.want)
		}
		for i, want := range tc.want {
			if page.Items[i].RunningBalance.AmountCents != want {
				t.Errorf("history[%d] balance=%d; want %d", i, page.Items[i].RunningBalance.AmountCents, want)
			}
			if i > 0 && !page.Items[i-1].CreatedAt.After(page.Items[i].CreatedAt) {
				t.Errorf("same-day created_at order is not strict: %s then %s", page.Items[i-1].CreatedAt, page.Items[i].CreatedAt)
			}
		}
	}
}

// T-006-B301 (M4–M7): a consumed request id conflicts before an invalid resend is validated.
func TestLifecycleCommandReplayConflictPrecedesValidation(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	ctx := context.Background()
	day := time.Now().UTC().Format("2006-01-02")
	create := func(name string) uuid.UUID {
		t.Helper()
		receipt, err := service.CreateAccount(ctx, p, CreateAccountCommand{RequestID: uuid.New(), Name: name, Type: "bank", Currency: "ARS",
			OpeningBalance: Money{Currency: "ARS"}, OpeningDate: day}, audit.Entry{})
		if err != nil {
			t.Fatal(err)
		}
		return *receipt.AccountID
	}
	a, b := create("Replay source"), create("Replay destination")
	var replayArchiveID uuid.UUID
	account, err := service.GetAccount(ctx, p, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("opening", func(t *testing.T) {
		request := uuid.New()
		valid := OpeningCommand{RequestID: request, ExpectedRevision: account.Revision, Balance: Money{AmountCents: 10, Currency: "ARS"}, EffectiveOn: day}
		if _, err := service.CreateOpening(ctx, p, a, valid, audit.Entry{}); err != nil {
			t.Fatal(err)
		}
		valid.Balance.Currency = "EUR"
		if _, err := service.CreateOpening(ctx, p, a, valid, audit.Entry{}); !errors.Is(err, ErrCommandConflict) {
			t.Fatalf("invalid replay error=%v; want conflict", err)
		}
	})
	t.Run("transfer", func(t *testing.T) {
		request := uuid.New()
		valid := TransferCommand{RequestID: request, EffectiveOn: day, SourceAccountID: a, DestinationAccountID: b,
			SourceAmount: Money{AmountCents: 1, Currency: "ARS"}, DestinationAmount: Money{AmountCents: 1, Currency: "ARS"}}
		if _, err := service.CreateTransfer(ctx, p, valid, audit.Entry{}); err != nil {
			t.Fatal(err)
		}
		valid.DestinationAmount.AmountCents = 0
		if _, err := service.CreateTransfer(ctx, p, valid, audit.Entry{}); !errors.Is(err, ErrCommandConflict) {
			t.Fatalf("invalid replay error=%v; want conflict", err)
		}
	})
	t.Run("account update", func(t *testing.T) {
		fresh, err := service.GetAccount(ctx, p, a, nil)
		if err != nil {
			t.Fatal(err)
		}
		request := uuid.New()
		valid := AccountUpdateCommand{RequestID: request, ExpectedRevision: fresh.Revision, Name: ptrString("Replay renamed")}
		if _, err := service.UpdateAccount(ctx, p, a, valid, audit.Entry{}); err != nil {
			t.Fatal(err)
		}
		valid.Name = nil
		if _, err := service.UpdateAccount(ctx, p, a, valid, audit.Entry{}); !errors.Is(err, ErrCommandConflict) {
			t.Fatalf("invalid replay error=%v; want conflict", err)
		}
	})
	t.Run("archive", func(t *testing.T) {
		replayArchiveID = create("Replay archive")
		fresh, err := service.GetAccount(ctx, p, replayArchiveID, nil)
		if err != nil {
			t.Fatal(err)
		}
		request := uuid.New()
		valid := RevisionCommand{RequestID: request, ExpectedRevision: fresh.Revision}
		if _, err := service.ArchiveAccount(ctx, p, replayArchiveID, valid, audit.Entry{}); err != nil {
			t.Fatal(err)
		}
		valid.ExpectedRevision = 0
		if _, err := service.ArchiveAccount(ctx, p, replayArchiveID, valid, audit.Entry{}); !errors.Is(err, ErrCommandConflict) {
			t.Fatalf("invalid replay error=%v; want conflict", err)
		}
	})
	t.Run("restore", func(t *testing.T) {
		fresh, err := service.GetAccount(ctx, p, replayArchiveID, nil)
		if err != nil {
			t.Fatal(err)
		}
		request := uuid.New()
		valid := RevisionCommand{RequestID: request, ExpectedRevision: fresh.Revision}
		if _, err := service.RestoreAccount(ctx, p, replayArchiveID, valid, audit.Entry{}); err != nil {
			t.Fatal(err)
		}
		valid.ExpectedRevision = 0
		if _, err := service.RestoreAccount(ctx, p, replayArchiveID, valid, audit.Entry{}); !errors.Is(err, ErrCommandConflict) {
			t.Fatalf("invalid replay error=%v; want conflict", err)
		}
	})
}

// T-006-B301 (M8): command revision limits fail as conflicts; transfer date and balance bounds stay enforced.
func TestLifecycleRevisionAndTransferBounds(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	ctx := context.Background()
	service := openingService(f, f.Runner, audit.NewRecorder())
	var location *time.Location
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		var err error
		location, err = service.locations.LocationInTx(ctx, tx, p.TenantID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	localNow := service.clock.Now().In(location)
	today := localNow.Format("2006-01-02")
	create := func(name string, amount int64) uuid.UUID {
		t.Helper()
		created, err := service.CreateAccount(ctx, p, CreateAccountCommand{RequestID: uuid.New(), Name: name, Type: "bank", Currency: "ARS",
			OpeningBalance: Money{AmountCents: amount, Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
		if err != nil || created.AccountID == nil {
			t.Fatalf("create %s: receipt=%+v err=%v", name, created, err)
		}
		return *created.AccountID
	}
	a, b := create("Revision source", 5), create("Revision destination", 0)
	for _, revision := range []int64{MaxSafeAmount, MaxSafeAmount + 1} {
		wantInvalidState := revision == MaxSafeAmount
		if _, err := service.CreateOpening(ctx, p, a, OpeningCommand{RequestID: uuid.New(), ExpectedRevision: revision, Balance: Money{AmountCents: 1, Currency: "ARS"}, EffectiveOn: today}, audit.Entry{}); !revisionErrorMatches(err, wantInvalidState) {
			t.Errorf("opening revision %d error=%v; want invalid_state=%v", revision, err, wantInvalidState)
		}
		if _, err := service.UpdateAccount(ctx, p, a, AccountUpdateCommand{RequestID: uuid.New(), ExpectedRevision: revision, Name: ptrString("too far")}, audit.Entry{}); !revisionErrorMatches(err, wantInvalidState) {
			t.Errorf("PATCH revision %d error=%v; want invalid_state=%v", revision, err, wantInvalidState)
		}
		// Restaurar una cuenta activa es no-op; solo se rechaza una revisión fuera de rango.
		if revision > MaxSafeAmount {
			if _, err := service.RestoreAccount(ctx, p, a, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: revision}, audit.Entry{}); !revisionErrorMatches(err, wantInvalidState) {
				t.Errorf("restore revision %d error=%v; want invalid_state=%v", revision, err, wantInvalidState)
			}
		}
		for name, command := range map[string]func() error{
			"archive": func() error {
				_, err := service.ArchiveAccount(ctx, p, a, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: revision}, audit.Entry{})
				return err
			},
		} {
			if err := command(); !revisionErrorMatches(err, wantInvalidState) {
				t.Errorf("%s revision %d error=%v; want invalid_state=%v", name, revision, err, wantInvalidState)
			}
		}
	}
	overflowSource := create("Transfer overflow source", -10)
	maxAccount := create("Transfer maximum destination", MaxSafeAmount-5)
	overflow := TransferCommand{RequestID: uuid.New(), EffectiveOn: today, SourceAccountID: overflowSource, DestinationAccountID: maxAccount,
		SourceAmount: Money{AmountCents: 10, Currency: "ARS"}, DestinationAmount: Money{AmountCents: 10, Currency: "ARS"}}
	beforeSource, err := service.GetAccount(ctx, p, overflowSource, nil)
	if err != nil {
		t.Fatal(err)
	}
	beforeDestination, err := service.GetAccount(ctx, p, maxAccount, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateTransfer(ctx, p, overflow, audit.Entry{}); err == nil {
		t.Fatal("transfer beyond MAX_SAFE balance succeeded")
	} else {
		var fields AccountFields
		if !errors.As(err, &fields) || fields["destination_amount"] != "out_of_range" {
			t.Fatalf("transfer overflow error=%v; want destination_amount out_of_range", err)
		}
	}
	afterSource, err := service.GetAccount(ctx, p, overflowSource, nil)
	if err != nil {
		t.Fatal(err)
	}
	afterDestination, err := service.GetAccount(ctx, p, maxAccount, nil)
	if err != nil || beforeSource.Balance.AmountCents != afterSource.Balance.AmountCents || beforeSource.Revision != afterSource.Revision ||
		beforeDestination.Balance.AmountCents != afterDestination.Balance.AmountCents || beforeDestination.Revision != afterDestination.Revision {
		t.Fatalf("failed overflow transfer changed state: before=%+v/%+v after=%+v/%+v err=%v", beforeSource, beforeDestination, afterSource, afterDestination, err)
	}
	dateBound := TransferCommand{RequestID: uuid.New(), EffectiveOn: localNow.AddDate(0, 0, -1).Format("2006-01-02"), SourceAccountID: a, DestinationAccountID: b,
		SourceAmount: Money{AmountCents: 1, Currency: "ARS"}, DestinationAmount: Money{AmountCents: 1, Currency: "ARS"}}
	if _, err := service.CreateTransfer(ctx, p, dateBound, audit.Entry{}); err == nil {
		t.Fatal("transfer before account opening date succeeded")
	} else {
		var fields AccountFields
		if !errors.As(err, &fields) || fields["effective_on"] != "before_opening" {
			t.Fatalf("before-opening transfer error=%v; want effective_on before_opening", err)
		}
	}
	dateBound.RequestID = uuid.New()
	dateBound.EffectiveOn = localNow.AddDate(0, 0, 2).Format("2006-01-02")
	if _, err := service.CreateTransfer(ctx, p, dateBound, audit.Entry{}); err == nil {
		t.Fatal("transfer after tomorrow succeeded")
	} else {
		var fields AccountFields
		if !errors.As(err, &fields) || fields["effective_on"] != "after_tomorrow" {
			t.Fatalf("past-tomorrow transfer error=%v; want effective_on after_tomorrow", err)
		}
	}
	dateBound.RequestID = uuid.New()
	dateBound.EffectiveOn = localNow.AddDate(0, 0, 1).Format("2006-01-02")
	if _, err := service.CreateTransfer(ctx, p, dateBound, audit.Entry{}); err != nil {
		t.Fatalf("transfer on upper supported date boundary failed: %v", err)
	}
}

// T-006-B301 (M8): attempting to advance a real MAX_SAFE account revision is a controlled invalid state.
func TestAdvancingMaxSafeAccountRevisionReturnsInvalidState(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	ctx := context.Background()
	service := openingService(f, f.Runner, audit.NewRecorder())
	day := time.Now().UTC().Format("2006-01-02")
	create := func(name string) uuid.UUID {
		t.Helper()
		created, err := service.CreateAccount(ctx, p, CreateAccountCommand{RequestID: uuid.New(), Name: name, Type: "bank", Currency: "ARS",
			OpeningBalance: Money{Currency: "ARS"}, OpeningDate: day}, audit.Entry{})
		if err != nil || created.AccountID == nil {
			t.Fatalf("create %s: receipt=%+v err=%v", name, created, err)
		}
		return *created.AccountID
	}
	updateID, archiveID, restoreID := create("MAX_SAFE update"), create("MAX_SAFE archive"), create("MAX_SAFE restore")
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		for _, id := range []uuid.UUID{updateID, archiveID} {
			if _, err := tx.Exec(ctx, `UPDATE app.money_accounts SET revision=$3 WHERE tenant_id=$1 AND id=$2`, p.TenantID, id, MaxSafeAmount); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `UPDATE app.money_accounts SET archived_at=now(), revision=$3 WHERE tenant_id=$1 AND id=$2`, p.TenantID, restoreID, MaxSafeAmount)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateAccount(ctx, p, updateID, AccountUpdateCommand{RequestID: uuid.New(), ExpectedRevision: MaxSafeAmount, Name: ptrString("should not advance")}, audit.Entry{}); !errors.Is(err, ErrAccountInvalidState) {
		t.Fatalf("MAX_SAFE PATCH error=%v; want invalid state", err)
	}
	if _, err := service.ArchiveAccount(ctx, p, archiveID, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: MaxSafeAmount}, audit.Entry{}); !errors.Is(err, ErrAccountInvalidState) {
		t.Fatalf("MAX_SAFE archive error=%v; want invalid state", err)
	}
	if _, err := service.RestoreAccount(ctx, p, restoreID, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: MaxSafeAmount}, audit.Entry{}); !errors.Is(err, ErrAccountInvalidState) {
		t.Fatalf("MAX_SAFE restore error=%v; want invalid state", err)
	}
}

// T-006-B301 (M8): lifecycle commands reconcile a committed command when the first COMMIT result is uncertain.
func TestLifecycleCommandsReconcileCommitUncertainty(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	ctx := context.Background()
	service := openingService(f, f.Runner, audit.NewRecorder())
	day := time.Now().UTC().Format("2006-01-02")
	create := func(name string, amount int64) uuid.UUID {
		t.Helper()
		result, err := service.CreateAccount(ctx, p, CreateAccountCommand{RequestID: uuid.New(), Name: name, Type: "bank", Currency: "ARS",
			OpeningBalance: Money{AmountCents: amount, Currency: "ARS"}, OpeningDate: day}, audit.Entry{})
		if err != nil || result.AccountID == nil {
			t.Fatalf("create %s: receipt=%+v err=%v", name, result, err)
		}
		return *result.AccountID
	}
	assertReconciled := func(name string, run func(*uncertainOpeningRunner) error) {
		t.Helper()
		runner := &uncertainOpeningRunner{TxRunner: f.Runner}
		if err := run(runner); err != nil || runner.calls != 2 {
			t.Fatalf("%s uncertain commit: err=%v calls=%d; want receipt reconciliation", name, err, runner.calls)
		}
	}
	openingID := create("Uncertain opening", 0)
	openingAccount, _ := service.GetAccount(ctx, p, openingID, nil)
	assertReconciled("opening", func(r *uncertainOpeningRunner) error {
		_, err := openingService(f, r, audit.NewRecorder()).CreateOpening(ctx, p, openingID, OpeningCommand{RequestID: uuid.New(), ExpectedRevision: openingAccount.Revision,
			Balance: Money{AmountCents: 5, Currency: "ARS"}, EffectiveOn: day}, audit.Entry{})
		return err
	})
	updateID := create("Uncertain update", 0)
	updateAccount, _ := service.GetAccount(ctx, p, updateID, nil)
	assertReconciled("update", func(r *uncertainOpeningRunner) error {
		_, err := openingService(f, r, audit.NewRecorder()).UpdateAccount(ctx, p, updateID, AccountUpdateCommand{RequestID: uuid.New(), ExpectedRevision: updateAccount.Revision,
			Name: ptrString("Updated after uncertain commit")}, audit.Entry{})
		return err
	})
	archiveID := create("Uncertain archive", 0)
	archiveAccount, _ := service.GetAccount(ctx, p, archiveID, nil)
	var archived CommandReceipt
	assertReconciled("archive", func(r *uncertainOpeningRunner) error {
		var err error
		archived, err = openingService(f, r, audit.NewRecorder()).ArchiveAccount(ctx, p, archiveID, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: archiveAccount.Revision}, audit.Entry{})
		return err
	})
	assertReconciled("restore", func(r *uncertainOpeningRunner) error {
		_, err := openingService(f, r, audit.NewRecorder()).RestoreAccount(ctx, p, archiveID, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: archived.AccountRevisions[0].Revision}, audit.Entry{})
		return err
	})
	transferSource, transferDestination := create("Uncertain transfer source", 5), create("Uncertain transfer destination", 0)
	assertReconciled("transfer", func(r *uncertainOpeningRunner) error {
		_, err := openingService(f, r, audit.NewRecorder()).CreateTransfer(ctx, p, TransferCommand{RequestID: uuid.New(), EffectiveOn: day,
			SourceAccountID: transferSource, DestinationAccountID: transferDestination, SourceAmount: Money{AmountCents: 1, Currency: "ARS"},
			DestinationAmount: Money{AmountCents: 1, Currency: "ARS"}}, audit.Entry{})
		return err
	})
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

// T-006-B301 (M5): an untouched default cash account may change type and currency before it has cash history.
func TestUntouchedDefaultCashAccountCanChangeTypeAndCurrency(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	var id uuid.UUID
	if err := f.Runner.InTenantTx(context.Background(), p.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, p.TenantID).Scan(&id)
	}); err != nil {
		t.Fatal(err)
	}
	updated, err := service.UpdateAccount(context.Background(), p, id, AccountUpdateCommand{RequestID: uuid.New(), ExpectedRevision: 1,
		Type: ptrType(AccountBank), Currency: ptrCurrency(CurrencyUSD)}, audit.Entry{})
	if err != nil || len(updated.AccountRevisions) != 1 {
		t.Fatalf("default cash update=%+v err=%v", updated, err)
	}
	account, err := service.GetAccount(context.Background(), p, id, nil)
	if err != nil || account.Type != string(AccountBank) || account.Currency != string(CurrencyUSD) {
		t.Fatalf("updated default account=%+v err=%v", account, err)
	}
}

// T-006-B301 (M2): both account creation and a later opening report a negative current balance.
func TestNegativeOpeningBalancesReturnWarning(t *testing.T) {
	f := newCashScenario(t)
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	day := time.Now().UTC().Format("2006-01-02")
	created, err := service.CreateAccount(context.Background(), p, CreateAccountCommand{RequestID: uuid.New(), Name: "Saldo inicial negativo", Type: "bank", Currency: "ARS",
		OpeningBalance: Money{AmountCents: -100, Currency: "ARS"}, OpeningDate: day}, audit.Entry{})
	if err != nil || !slices.Equal(created.Warnings, []string{"negative_balance"}) {
		t.Fatalf("negative account opening=%+v err=%v", created, err)
	}
	second, err := service.CreateAccount(context.Background(), p, CreateAccountCommand{RequestID: uuid.New(), Name: "Apertura negativa posterior", Type: "bank", Currency: "ARS",
		OpeningBalance: Money{Currency: "ARS"}, OpeningDate: day}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	account, err := service.GetAccount(context.Background(), p, *second.AccountID, nil)
	if err != nil {
		t.Fatal(err)
	}
	opening, err := service.CreateOpening(context.Background(), p, *second.AccountID, OpeningCommand{RequestID: uuid.New(), ExpectedRevision: account.Revision,
		Balance: Money{AmountCents: -50, Currency: "ARS"}, EffectiveOn: day}, audit.Entry{})
	if err != nil || !slices.Equal(opening.Warnings, []string{"negative_balance"}) {
		t.Fatalf("negative later opening=%+v err=%v", opening, err)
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
	return errors.Is(err, ErrMovementInvalidState)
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

// T-006-B303 (M10): a transfer that only breaks a total or an earlier prefix is a 422, not a 500.
func TestTransferOutOfRangeByTotalOrEarlierPrefix(t *testing.T) {
	_, p, service, _, categoryID := directExpenseSetup(t)
	ctx := context.Background()
	today := time.Now().UTC().Format("2006-01-02")
	yesterday := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")
	create := func(name string, currency Currency, balance int64) uuid.UUID {
		created, err := service.CreateAccount(ctx, p, CreateAccountCommand{RequestID: uuid.New(), Name: name, Type: "bank", Currency: string(currency),
			OpeningBalance: Money{AmountCents: balance, Currency: string(currency)}, OpeningDate: yesterday}, audit.Entry{})
		if err != nil || created.AccountID == nil {
			t.Fatalf("create %s: %+v, %v", name, created, err)
		}
		return *created.AccountID
	}
	assertRejected := func(name string, command TransferCommand) {
		_, err := service.CreateTransfer(ctx, p, command, audit.Entry{})
		var fields AccountFields
		if !errors.As(err, &fields) || fields["source_amount"] != "out_of_range" {
			t.Errorf("%s: error=%v; want source_amount out_of_range", name, err)
		}
	}
	full := create("Total full", "ARS", MaxSafeAmount)
	empty := create("Total empty", "ARS", 0)
	dollars := create("Total dollars", "USD", 1)
	assertRejected("currency total", TransferCommand{RequestID: uuid.New(), EffectiveOn: today, SourceAccountID: dollars, DestinationAccountID: empty,
		SourceAmount: Money{AmountCents: 1, Currency: "USD"}, DestinationAmount: Money{AmountCents: 1, Currency: "ARS"}})

	// Yesterday the destination is at the maximum; today's expense leaves room only for the final balance.
	if _, err := service.CreateExpense(ctx, p, DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: today, AccountID: full,
		Amount: Money{AmountCents: 10, Currency: "ARS"}, CategoryID: categoryID, Description: "Baja posterior"}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	source := create("Prefix source", "ARS", -10)
	assertRejected("earlier prefix", TransferCommand{RequestID: uuid.New(), EffectiveOn: yesterday, SourceAccountID: source, DestinationAccountID: full,
		SourceAmount: Money{AmountCents: 5, Currency: "ARS"}, DestinationAmount: Money{AmountCents: 5, Currency: "ARS"}})
}
