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

// noRoleUsage is a customer with no projects: the tests of 003 do not import project (depguard). The guard of 004 is tested
// in role_usage_integration_test.go.
type noRoleUsage struct{}

func (noRoleUsage) HasUnarchivedProjects(context.Context, db.Tx, uuid.UUID, uuid.UUID) (bool, error) {
	return false, nil
}

// T-003-B203 (003/DD-16): a missing dependency fails at construction, not on the first request.
func TestNewServicePanicsOnNilDependency(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if NewService(serviceTestRunner{}, audit.NewRecorder(), NoLedgers{}, noRoleUsage{}, clock.Real{}, logger) == nil {
		t.Fatal("NewService returned nil with valid dependencies")
	}
	for _, tc := range []struct {
		name  string
		build func()
	}{
		{"runner", func() { NewService(nil, audit.NewRecorder(), NoLedgers{}, noRoleUsage{}, clock.Real{}, logger) }},
		{"recorder", func() { NewService(serviceTestRunner{}, nil, NoLedgers{}, noRoleUsage{}, clock.Real{}, logger) }},
		{"balances", func() { NewService(serviceTestRunner{}, audit.NewRecorder(), nil, noRoleUsage{}, clock.Real{}, logger) }},
		{"role usage", func() { NewService(serviceTestRunner{}, audit.NewRecorder(), NoLedgers{}, nil, clock.Real{}, logger) }},
		{"clock", func() { NewService(serviceTestRunner{}, audit.NewRecorder(), NoLedgers{}, noRoleUsage{}, nil, logger) }},
		{"logger", func() {
			NewService(serviceTestRunner{}, audit.NewRecorder(), NoLedgers{}, noRoleUsage{}, clock.Real{}, nil)
		}},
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
