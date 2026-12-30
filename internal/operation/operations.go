package operation

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/operation/store"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

var ErrIntegrity = errors.New("operation: operation reference is missing")

type OperationValidity struct {
	OperationID uuid.UUID
	Exists      bool
	Voided      bool
}

type VoidReference struct {
	ID        uuid.UUID
	Reason    string
	ActorID   uuid.UUID
	CreatedAt time.Time
}

type OperationReference struct {
	ID          uuid.UUID
	Owner       Owner
	Kind        Kind
	EffectiveOn time.Time
	ActorID     uuid.UUID
	CreatedAt   time.Time
	Void        *VoidReference
}

// Operations reads shared operation validity in the caller's transaction; it never opens a transaction or locks rows.
type Operations struct{}

func (Operations) ValidityInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) ([]OperationValidity, error) {
	unique := make([]uuid.UUID, 0, len(ids))
	seen := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	if len(unique) == 0 {
		return []OperationValidity{}, nil
	}
	found := make(map[uuid.UUID]bool, len(unique))
	q := store.New(tx)
	for _, batch := range BatchIDs(unique) {
		rows, err := q.GetOperationValidity(ctx, store.GetOperationValidityParams{TenantID: tenantID, Ids: batch})
		if err != nil {
			return nil, fmt.Errorf("operation: read validity batch: %w", db.MapError(err))
		}
		for _, row := range rows {
			found[row.ID] = row.Voided
		}
	}
	result := make([]OperationValidity, 0, len(unique))
	for _, id := range unique {
		voided, ok := found[id]
		if !ok {
			return nil, fmt.Errorf("operation: missing operation for a valid cash reference: %w", ErrIntegrity)
		}
		result = append(result, OperationValidity{OperationID: id, Exists: true, Voided: voided})
	}
	return result, nil
}

// ReferencesInTx reads operation and tombstone facts in bounded batches without opening a transaction or taking locks.
func (Operations) ReferencesInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]OperationReference, error) {
	unique := make([]uuid.UUID, 0, len(ids))
	seen := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	result := make(map[uuid.UUID]OperationReference, len(unique))
	q := store.New(tx)
	for _, batch := range BatchIDs(unique) {
		rows, err := q.GetOperationReferences(ctx, store.GetOperationReferencesParams{TenantID: tenantID, Ids: batch})
		if err != nil {
			return nil, fmt.Errorf("operation: read reference batch: %w", db.MapError(err))
		}
		for _, row := range rows {
			ref := OperationReference{ID: row.ID, Owner: Owner(row.Owner), Kind: Kind(row.Kind), EffectiveOn: row.EffectiveOn.Time,
				ActorID: row.ActorUserID, CreatedAt: row.CreatedAt}
			if row.VoidID.Valid {
				ref.Void = &VoidReference{ID: row.VoidID.UUID, ActorID: row.VoidActorUserID.UUID, Reason: row.VoidReason.String, CreatedAt: *row.VoidCreatedAt}
			}
			result[row.ID] = ref
		}
	}
	if len(result) != len(unique) {
		return nil, fmt.Errorf("operation: missing operation references: %w", ErrIntegrity)
	}
	return result, nil
}
