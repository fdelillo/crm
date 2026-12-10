package party

import (
	"context"
	"fmt"
	"slices"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party/store"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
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

// RoleUsage is the port to the projects (004): whether a customer still has projects that are not archived, closed ones
// included. It is asked for the customer role only, inside RemoveRole's transaction after LockPartyRole and next to
// RoleBalances, and takes no lock of its own. It never replaces RoleBalances: both must allow the removal. Party declares it
// and project implements it, so party never imports project (004/DD-5, EXIST-4).
type RoleUsage interface {
	HasUnarchivedProjects(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID) (bool, error)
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

// RoleData is the body of PUT /parties/{id}/roles/{role}: the data of the role. Only the employee role has any.
type RoleData struct {
	// ReferencePay: not Set leaves it as it is; Set with a nil value clears it. Any Set value is invalid in a role that
	// is not employee.
	ReferencePay Patch[*ReferencePay]
}

// AssignRole gives the party a role, reactivates a removed one with its history, or changes the data of an active one,
// and returns the party as the caller may see it. The caller must be able to give the role (authz.ErrForbidden, decided
// before the fields and before reading anything: 003/DD-10), the data must be valid (FieldErrors with the contract paths:
// reference_pay only on employee, and complete), and the party must be visible (ErrNotFound). An unknown role is
// ErrNotFound. Assigning an active role with no data that changes writes and audits nothing (003/INV-10); the audit says
// party.role_assigned for a new or reactivated role and party.role_updated for the pay of an active employee, and never
// carries the amount (003/INV-9). An archived party takes roles.
// T-003-B602 (003/FR-002, FR-008, DD-4, DD-5, DD-11, INV-1, INV-7, INV-8, INV-10)
func (s *Service) AssignRole(ctx context.Context, p authz.Principal, id uuid.UUID, role Role, data RoleData, meta RequestMeta) (Party, error) {
	if !validRole(role) {
		return Party{}, ErrNotFound
	}
	if !canManage(p.Role, role) {
		return Party{}, authz.ErrForbidden
	}
	if fields := validateRoleData(role, data); fields != nil {
		return Party{}, fields
	}
	pay := data.ReferencePay
	always := func(authz.Role, Party) bool { return true } // the permission is the role of the call, already decided
	return s.writeParty(ctx, p, id, meta, always, func(ctx context.Context, w partyWriter, current Party) (bool, error) {
		held := slices.IndexFunc(current.Roles, func(r RoleAssignment) bool { return r.Role == role })
		if held < 0 {
			params := store.ActivatePartyRoleParams{TenantID: p.TenantID, PartyID: id, Role: string(role), SetReferencePay: pay.Set, Now: w.now}
			params.ReferencePayCents, params.ReferencePayCurrency, params.ReferencePayPeriod = payColumns(pay.Value)
			if err := w.q.ActivatePartyRole(ctx, params); err != nil {
				return false, fmt.Errorf("party: activate party role: %w", db.MapError(err))
			}
			return true, w.record(ctx, w.tx, "party.role_assigned", map[string]any{"role": string(role)})
		}
		if !pay.Set || equalPay(pay.Value, current.Roles[held].ReferencePay) {
			return false, nil
		}
		if _, err := w.q.LockPartyRole(ctx, store.LockPartyRoleParams{TenantID: p.TenantID, PartyID: id, Role: string(role)}); err != nil {
			return false, fmt.Errorf("party: lock party role: %w", db.MapError(err))
		}
		set := store.SetPartyRoleReferencePayParams{TenantID: p.TenantID, PartyID: id, Role: string(role), Now: w.now}
		set.ReferencePayCents, set.ReferencePayCurrency, set.ReferencePayPeriod = payColumns(pay.Value)
		if err := w.q.SetPartyRoleReferencePay(ctx, set); err != nil {
			return false, fmt.Errorf("party: set party role reference pay: %w", db.MapError(err))
		}
		return true, w.record(ctx, w.tx, "party.role_updated", map[string]any{"role": string(role), "fields": []string{"reference_pay"}})
	})
}

// RemoveRole takes a role off the party (logically: the row and its data stay). The caller must be able to retire the role
// (authz.ErrForbidden, before reading anything) and see the party (ErrNotFound; an unknown role too). A role the party
// does not hold active is no change (nil, no write, no audit). The only active role, counting those the caller cannot
// see, is ErrLastRole. Under the party lock and the role lock it asks RoleBalances in the same transaction: balances
// different from zero are *RoleHasBalanceError and nothing is written; a failure of RoleBalances is returned wrapped.
// T-003-B602 (003/FR-002, FR-009, DD-4, DD-5, DD-16, INV-1, INV-7, INV-10, INV-14)
func (s *Service) RemoveRole(ctx context.Context, p authz.Principal, id uuid.UUID, role Role, meta RequestMeta) error {
	if !validRole(role) {
		return ErrNotFound
	}
	if !canRetire(p.Role, role) {
		return authz.ErrForbidden
	}
	always := func(authz.Role, Party) bool { return true }
	_, err := s.writeParty(ctx, p, id, meta, always, func(ctx context.Context, w partyWriter, current Party) (bool, error) {
		if !slices.ContainsFunc(current.Roles, func(r RoleAssignment) bool { return r.Role == role }) {
			return false, nil
		}
		if len(current.Roles) == 1 { // current has every active role, the ones the caller does not see included
			return false, ErrLastRole
		}
		if _, err := w.q.LockPartyRole(ctx, store.LockPartyRoleParams{TenantID: p.TenantID, PartyID: id, Role: string(role)}); err != nil {
			return false, fmt.Errorf("party: lock party role: %w", db.MapError(err))
		}
		balances, err := s.balances.NonZeroBalances(ctx, w.tx, p.TenantID, id, role)
		if err != nil {
			return false, fmt.Errorf("party: role balances: %w", err)
		}
		if len(balances) > 0 {
			return false, &RoleHasBalanceError{Role: role, Balances: balances}
		}
		if role == RoleCustomer {
			// After the ledger and never instead of it: both must allow the removal (004/DD-5, EXIST-4).
			inUse, err := s.usage.HasUnarchivedProjects(ctx, w.tx, p.TenantID, id)
			if err != nil {
				return false, fmt.Errorf("party: role usage: %w", err)
			}
			if inUse {
				return false, ErrRoleInUse
			}
		}
		if err := w.q.RemovePartyRole(ctx, store.RemovePartyRoleParams{TenantID: p.TenantID, PartyID: id, Role: string(role), Now: w.now}); err != nil {
			return false, fmt.Errorf("party: remove party role: %w", db.MapError(err))
		}
		return true, w.record(ctx, w.tx, "party.role_removed", map[string]any{"role": string(role)})
	})
	return err
}

// validateRoleData applies the rules of the data of a role: reference_pay exists only on employee (any value, null
// included, is invalid_value elsewhere) and a pay is complete and in range.
func validateRoleData(role Role, data RoleData) FieldErrors {
	if !data.ReferencePay.Set {
		return nil
	}
	if role != RoleEmployee {
		return FieldErrors{"reference_pay": "invalid_value"}
	}
	if data.ReferencePay.Value == nil {
		return nil
	}
	if fields := validateReferencePay(*data.ReferencePay.Value, "reference_pay"); len(fields) > 0 {
		return fields
	}
	return nil
}

// payColumns are the three columns of a reference pay, all null for none (003/INV-8).
func payColumns(pay *ReferencePay) (pgtype.Int8, pgtype.Text, pgtype.Text) {
	if pay == nil {
		return pgtype.Int8{}, pgtype.Text{}, pgtype.Text{}
	}
	return pgtype.Int8{Int64: pay.Amount.AmountCents, Valid: true}, pgtype.Text{String: pay.Amount.Currency, Valid: true},
		pgtype.Text{String: string(pay.Period), Valid: true}
}

func equalPay(a, b *ReferencePay) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
