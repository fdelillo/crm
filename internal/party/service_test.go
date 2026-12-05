package party

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

type serviceTestRunner struct{}

func (serviceTestRunner) InTenantTx(context.Context, uuid.UUID, func(context.Context, db.Tx) error) error {
	return nil
}
func (serviceTestRunner) InSystemTx(context.Context, db.SystemRole, func(context.Context, db.Tx) error) error {
	return nil
}

// T-003-B203 (003/DD-16): wiring rejects every missing dependency.
func TestNewServiceRequiresDependencies(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	valid := []any{db.TxRunner(serviceTestRunner{}), audit.NewRecorder(), RoleBalances(NoLedgers{}), clock.Real{}, logger}
	for missing := range valid {
		t.Run(string(rune('a'+missing)), func(t *testing.T) {
			args := append([]any(nil), valid...)
			args[missing] = nil
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic for nil dependency")
				}
			}()
			NewService(args[0].(db.TxRunner), args[1].(audit.Recorder), args[2].(RoleBalances), args[3].(clock.Clock), args[4].(*slog.Logger))
		})
	}
}

// T-003-B203 (003/DD-16): no ledger integration exists in 003.
func TestNoLedgersHasNoBalances(t *testing.T) {
	for _, role := range []Role{RoleCustomer, RoleSupplier, RoleEmployee, RolePartner} {
		balances, err := (NoLedgers{}).NonZeroBalances(context.Background(), nil, uuid.UUID{}, uuid.UUID{}, role)
		if err != nil || len(balances) != 0 {
			t.Errorf("role %q balances=%v err=%v", role, balances, err)
		}
	}
}
