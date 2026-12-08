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

// T-003-B203 (003/DD-16): a missing dependency fails at construction, not on the first request.
func TestNewServicePanicsOnNilDependency(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if NewService(serviceTestRunner{}, audit.NewRecorder(), NoLedgers{}, clock.Real{}, logger) == nil {
		t.Fatal("NewService returned nil with valid dependencies")
	}
	for _, tc := range []struct {
		name  string
		build func()
	}{
		{"runner", func() { NewService(nil, audit.NewRecorder(), NoLedgers{}, clock.Real{}, logger) }},
		{"recorder", func() { NewService(serviceTestRunner{}, nil, NoLedgers{}, clock.Real{}, logger) }},
		{"balances", func() { NewService(serviceTestRunner{}, audit.NewRecorder(), nil, clock.Real{}, logger) }},
		{"clock", func() { NewService(serviceTestRunner{}, audit.NewRecorder(), NoLedgers{}, nil, logger) }},
		{"logger", func() { NewService(serviceTestRunner{}, audit.NewRecorder(), NoLedgers{}, clock.Real{}, nil) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("NewService did not panic")
				}
			}()
			tc.build()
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
