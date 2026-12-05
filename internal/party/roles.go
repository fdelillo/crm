package party

import (
	"context"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

type Role string

const (
	RoleCustomer Role = "customer"
	RoleSupplier Role = "supplier"
	RoleEmployee Role = "employee"
	RolePartner  Role = "partner"
)

type Balance struct {
	AmountCents int64
	Currency    string
}

type RoleBalances interface {
	NonZeroBalances(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID, role Role) ([]Balance, error)
}

type NoLedgers struct{}

func (NoLedgers) NonZeroBalances(context.Context, db.Tx, uuid.UUID, uuid.UUID, Role) ([]Balance, error) {
	return nil, nil
}

type RoleHasBalanceError struct {
	Role     Role
	Balances []Balance
}

func (e *RoleHasBalanceError) Error() string { return "party: role has non-zero balance" }
