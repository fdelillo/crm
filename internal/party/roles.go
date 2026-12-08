package party

import (
	"context"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

// Role is one of the supported roles a party can hold.
type Role string

const (
	RoleCustomer Role = "customer"
	RoleSupplier Role = "supplier"
	RoleEmployee Role = "employee"
	RolePartner  Role = "partner"
)

// Balance is a role's current account balance in one currency. Positive means the party owes us;
// negative means we owe the party. NonZeroBalances must never return a zero AmountCents.
type Balance struct {
	// AmountCents is the signed amount in the currency's minor unit.
	AmountCents int64
	// Currency is the ISO 4217 currency code for AmountCents.
	Currency string
}

// RoleBalances is the port to the account ledger implemented by spec 007.
type RoleBalances interface {
	// NonZeroBalances reads this party role's non-zero balances using the caller's transaction.
	// RemoveRole calls it inside its transaction after LockPartyRole; implementations must use tx
	// and must not open a transaction of their own.
	NonZeroBalances(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID, role Role) ([]Balance, error)
}

// NoLedgers is the 003 implementation, before spec 007 provides account balances; internal/app
// replaces it with 007's implementation.
type NoLedgers struct{}

func (NoLedgers) NonZeroBalances(context.Context, db.Tx, uuid.UUID, uuid.UUID, Role) ([]Balance, error) {
	return nil, nil
}

// RoleHasBalanceError means a role has non-zero balances and cannot be removed; nothing is written.
// It maps to 409 in 007; in 003 it is unreachable with NoLedgers and http.go does not map it yet.
type RoleHasBalanceError struct {
	// Role identifies the role that cannot be removed.
	Role Role
	// Balances contains the non-zero balances that prevent removal.
	Balances []Balance
}

func (e *RoleHasBalanceError) Error() string { return "party: role has non-zero balance" }
