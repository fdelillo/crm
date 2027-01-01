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
	created, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Opening customer", Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Clock)
	f.Parties.SetRoleBalances(service)
	input := OpeningCommand{RequestID: uuid.New(), PartyID: created.ID, Role: party.RoleCustomer, BalanceCents: 12345,
		Currency: "ARS", EffectiveOn: time.Now().UTC().Format("2006-01-02"), Description: "Residual informado", ConfirmResidual: true}
	first, err := service.CreateOpening(ctx, admin, input, audit.Entry{})
	if err != nil {
		t.Fatal(err)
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
	other, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Second opening customer", Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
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
				BalanceCents: 777, Currency: "USD", EffectiveOn: time.Now().UTC().Format("2006-01-02"), Description: "idempotent collision", ConfirmResidual: true}, audit.Entry{})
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

func operationVoidInput() operation.VoidInput {
	return operation.VoidInput{RequestID: uuid.New(), Reason: "corrección"}
}
