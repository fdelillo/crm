package party

import (
	"context"
	"errors"
	"fmt"

	"github.com/fdelillo/crm/internal/party/store"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/google/uuid"
)

// PartyLabelsInTx returns current name/archive labels for any party role, including archived parties.
func (s *Service) PartyLabelsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) ([]references.PartyLabel, error) {
	unique, err := references.UniqueIDs(ids)
	if err != nil {
		return nil, err
	}
	if len(unique) == 0 {
		return []references.PartyLabel{}, nil
	}
	rows, err := store.New(tx).ListPartyLabels(ctx, store.ListPartyLabelsParams{TenantID: tenantID, Ids: unique})
	if err != nil {
		return nil, fmt.Errorf("party: list labels: %w", db.MapError(err))
	}
	labels := make([]references.PartyLabel, len(rows))
	for i, row := range rows {
		labels[i] = references.PartyLabel{ID: row.ID, Name: row.Name, Archived: row.ArchivedAt != nil}
	}
	return labels, nil
}

// LockPartyReferenceInTx locks the descriptive party identity before cash serialization.
func (s *Service) LockPartyReferenceInTx(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID) (references.PartyLabel, error) {
	row, err := store.New(tx).LockParty(ctx, store.LockPartyParams{TenantID: tenantID, ID: partyID})
	if err != nil {
		return references.PartyLabel{}, fmt.Errorf("party: lock cash reference: %w", db.MapError(err))
	}
	return references.PartyLabel{ID: row.ID, Name: row.Name, Archived: row.ArchivedAt != nil}, nil
}

// CustomerReference is the customer of a project as the project shows it: who it is and whether it can still be given
// to new work. It has no contact data, no other role and nothing financial (004/spec, CustomerReference).
type CustomerReference struct {
	ID         uuid.UUID
	Name       string
	Archived   bool // the party is archived
	RoleActive bool // the customer role has not been removed
}

// RoleReference reports whether a party and one of its roles are available for a new
// financial command. The locks are retained by the caller's transaction.
type RoleReference struct {
	PartyID    uuid.UUID
	Role       Role
	Archived   bool
	RoleActive bool
}

// LockRoleReferenceInTx takes the party then role mutex in the project/ledger lock order.
// It returns archived/removed state instead of rejecting it so callers can resolve an
// idempotent replay before deciding whether a new command is allowed.
func (s *Service) LockRoleReferenceInTx(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID, role Role) (RoleReference, error) {
	q := store.New(tx)
	partyRow, err := q.LockParty(ctx, store.LockPartyParams{TenantID: tenantID, ID: partyID})
	if err != nil {
		return RoleReference{}, partyReadError("lock", err)
	}
	roleRow, err := q.LockPartyRole(ctx, store.LockPartyRoleParams{TenantID: tenantID, PartyID: partyID, Role: string(role)})
	if err != nil {
		return RoleReference{}, partyReadError("lock role of", err)
	}
	return RoleReference{PartyID: partyRow.ID, Role: role, Archived: partyRow.ArchivedAt != nil,
		RoleActive: roleRow.RemovedAt == nil}, nil
}

// ErrCustomerUnavailable means the party exists in the company and is or was a customer, but it is archived or its
// customer role was removed: it cannot be given to new work. It maps to 409 invalid_state (004/plan §9).
var ErrCustomerUnavailable = errors.New("party: customer archived or without an active customer role")

// RequireActiveCustomerInTx locks the party and then its customer role (NO KEY UPDATE, in the order of 004/DD-4) in the
// caller's transaction and checks that the party is a customer that can be given to new work. A party that does not
// exist, belongs to another company or never had the customer role is ErrNotFound; an archived party or a removed role is
// ErrCustomerUnavailable. The locks hold until the caller ends the transaction, so the customer cannot be archived or
// lose the role before the project that names it commits.
// T-004-B102 (004/US-1.6, BR-04, DD-4, INV-3)
func (s *Service) RequireActiveCustomerInTx(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID) error {
	q := store.New(tx)
	row, err := q.LockParty(ctx, store.LockPartyParams{TenantID: tenantID, ID: partyID})
	if err != nil {
		return partyReadError("lock", err)
	}
	role, err := q.LockPartyRole(ctx, store.LockPartyRoleParams{TenantID: tenantID, PartyID: partyID, Role: string(RoleCustomer)})
	if err != nil {
		return partyReadError("lock customer role of", err)
	}
	if row.ArchivedAt != nil || role.RemovedAt != nil {
		return ErrCustomerUnavailable
	}
	return nil
}

// CustomerSummariesInTx reads the customers with the given ids, archived or with a removed role, in one query and ordered
// by name and id. An id that is not a customer of the company is not in the result.
// T-004-B102 (004/FR-007, DD-7: references by batch)
func (s *Service) CustomerSummariesInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) ([]CustomerReference, error) {
	if len(ids) == 0 {
		return []CustomerReference{}, nil
	}
	rows, err := store.New(tx).ListCustomerReferences(ctx, store.ListCustomerReferencesParams{TenantID: tenantID, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("party: list customer references: %w", db.MapError(err))
	}
	out := make([]CustomerReference, len(rows))
	for i, r := range rows {
		out[i] = CustomerReference{ID: r.ID, Name: r.Name, Archived: r.Archived, RoleActive: r.RoleActive}
	}
	return out, nil
}
