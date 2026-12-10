//go:build integration

package party_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

// roleUsageSpy is the guard of the projects as party consumes it: the test says which parties have projects that are not
// archived and sees how often and where it is asked.
type roleUsageSpy struct {
	mu     sync.Mutex
	inUse  map[uuid.UUID]bool
	err    error
	asked  []uuid.UUID
	locked []bool
	check  func(ctx context.Context, tx db.Tx) bool
}

func (s *roleUsageSpy) HasUnarchivedProjects(ctx context.Context, tx db.Tx, _ uuid.UUID, partyID uuid.UUID) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.asked = append(s.asked, partyID)
	if s.check != nil {
		s.locked = append(s.locked, s.check(ctx, tx))
	}
	return s.inUse[partyID], s.err
}

// ledgerSpy counts how often RemoveRole asks the ledger and answers a fixed balance.
type ledgerSpy struct {
	mu       sync.Mutex
	balances []party.Balance
	calls    int
}

func (l *ledgerSpy) NonZeroBalances(context.Context, db.Tx, uuid.UUID, uuid.UUID, party.Role) ([]party.Balance, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls++
	return l.balances, nil
}

func (e *env) withGuards(balances party.RoleBalances, usage party.RoleUsage) *party.Service {
	e.t.Helper()
	return party.NewService(testRunner(e.t), audit.NewRecorder(), balances, usage, e.clk, discardLogger())
}

// T-004-B203 (004/US-1.8, P-3, EXIST-4, INV-4): a customer role that projects still use is not removed: ErrRoleInUse, the row
// keeps being active and nothing is audited. The ledger was asked first and its answer still counts.
func TestCustomerRoleInUseIsNotRemoved(t *testing.T) {
	e := newEnv(t)
	p := e.create("Doble", []string{"11 4567-8901"}, "", party.RoleCustomer, party.RoleSupplier)
	ledger := &ledgerSpy{}
	svc := e.withGuards(ledger, &roleUsageSpy{inUse: map[uuid.UUID]bool{p.ID: true}})
	ctx := context.Background()
	if err := svc.RemoveRole(ctx, e.co.Admin, p.ID, party.RoleCustomer, e.meta); !errors.Is(err, party.ErrRoleInUse) {
		t.Fatalf("RemoveRole: %v, want ErrRoleInUse", err)
	}
	if ledger.calls != 1 {
		t.Fatalf("the ledger was asked %d times, want 1", ledger.calls)
	}
	got, err := svc.Get(ctx, e.co.Admin, p.ID)
	if err != nil || len(got.Roles) != 2 {
		t.Fatalf("party = %+v, %v: both roles must still be active", got.Roles, err)
	}
	ledger.balances = []party.Balance{{AmountCents: 5, Currency: "ARS"}}
	var hasBalance *party.RoleHasBalanceError
	if err := svc.RemoveRole(ctx, e.co.Admin, p.ID, party.RoleCustomer, e.meta); !errors.As(err, &hasBalance) {
		t.Fatalf("RemoveRole with a balance: %v, want RoleHasBalanceError first", err)
	}
}

// T-004-B203 (004/EXIST-4): only the customer role asks the projects, and a role that is not held, or the last one, is
// answered as before without asking them.
func TestOnlyTheCustomerRoleAsksTheProjects(t *testing.T) {
	e := newEnv(t)
	p := e.create("Doble", []string{"11 4567-8901"}, "", party.RoleCustomer, party.RoleSupplier)
	only := e.create("Solo cliente", []string{"11 4567-8902"}, "", party.RoleCustomer)
	spy := &roleUsageSpy{inUse: map[uuid.UUID]bool{p.ID: true, only.ID: true}}
	svc := e.withGuards(&ledgerSpy{}, spy)
	ctx := context.Background()
	if err := svc.RemoveRole(ctx, e.co.Admin, p.ID, party.RoleSupplier, e.meta); err != nil {
		t.Fatalf("remove the supplier role: %v", err)
	}
	if err := svc.RemoveRole(ctx, e.co.Admin, only.ID, party.RoleCustomer, e.meta); !errors.Is(err, party.ErrLastRole) {
		t.Fatalf("the last role: %v, want ErrLastRole", err)
	}
	if len(spy.asked) != 0 {
		t.Fatalf("the projects were asked about %v", spy.asked)
	}
}

// T-004-B203 (EXIST-4, DD-4): the guard is asked once, inside the transaction and after the role is locked, so a project that
// is created for the customer waits behind this removal instead of slipping in.
func TestRoleGuardIsAskedUnderTheRoleLock(t *testing.T) {
	e := newEnv(t)
	p := e.create("Doble", []string{"11 4567-8901"}, "", party.RoleCustomer, party.RoleSupplier)
	spy := &roleUsageSpy{check: func(ctx context.Context, tx db.Tx) bool {
		var free int
		err := testRunner(e.t).InTenantTx(ctx, e.co.ID, func(ctx context.Context, other db.Tx) error {
			return other.QueryRow(ctx, `SELECT count(*) FROM (SELECT 1 FROM app.party_roles WHERE tenant_id = $1 AND party_id = $2 AND role = 'customer' FOR NO KEY UPDATE SKIP LOCKED) s`,
				e.co.ID, p.ID).Scan(&free)
		})
		return err == nil && free == 0
	}}
	if err := e.withGuards(&ledgerSpy{}, spy).RemoveRole(context.Background(), e.co.Admin, p.ID, party.RoleCustomer, e.meta); err != nil {
		t.Fatalf("RemoveRole: %v", err)
	}
	if len(spy.asked) != 1 || len(spy.locked) != 1 || !spy.locked[0] {
		t.Fatalf("asked %v, role locked while asking %v", spy.asked, spy.locked)
	}
}

// T-004-B203 (INV-8): a guard that fails is not "no projects": the removal fails with its error and the role stays.
func TestRoleGuardFailureChangesNothing(t *testing.T) {
	e := newEnv(t)
	p := e.create("Doble", []string{"11 4567-8901"}, "", party.RoleCustomer, party.RoleSupplier)
	boom := errors.New("projects unreadable")
	svc := e.withGuards(&ledgerSpy{}, &roleUsageSpy{err: boom})
	if err := svc.RemoveRole(context.Background(), e.co.Admin, p.ID, party.RoleCustomer, e.meta); !errors.Is(err, boom) {
		t.Fatalf("RemoveRole: %v, want the guard's error", err)
	}
	if got, err := svc.Get(context.Background(), e.co.Admin, p.ID); err != nil || len(got.Roles) != 2 {
		t.Fatalf("party = %+v, %v", got.Roles, err)
	}
}
