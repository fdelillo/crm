//go:build integration

package ledger

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/ledger/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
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
