package operation

import (
	"context"
	"errors"
	"reflect"
	"time"

	"github.com/fdelillo/crm/internal/operation/store"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// OperationDraft is a transaction-bound capability for publishing effects on a newly
// created operation. Its identity cannot be reconstructed from a UUID.
type OperationDraft struct {
	id       uuid.UUID
	tx       db.Tx
	tenantID uuid.UUID
	actorID  uuid.UUID
	owner    Owner
	kind     Kind
}

func (d OperationDraft) ID() uuid.UUID { return d.id }

var ErrInvalidOperationDraft = errors.New("operation: invalid operation draft")

// ValidateFor checks that a draft belongs to the current transaction and operation
// identity requested by its publisher.
func (d OperationDraft) ValidateFor(tx db.Tx, tenantID, actorID uuid.UUID, owner Owner, kind Kind) error {
	if d.id == uuid.Nil || !sameTransaction(d.tx, tx) || d.tenantID != tenantID || d.actorID != actorID || d.owner != owner || d.kind != kind {
		return ErrInvalidOperationDraft
	}
	return nil
}

var ErrInvalidVoidToken = errors.New("operation: invalid or consumed void token")

// VoidToken is an opaque, transaction-bound capability returned only after a tombstone is written.
type VoidToken struct {
	operationID uuid.UUID
	tenantID    uuid.UUID
	actorID     uuid.UUID
	tx          db.Tx
	consumed    bool
}

func (t *VoidToken) OperationID() uuid.UUID {
	if t == nil {
		return uuid.Nil
	}
	return t.operationID
}

// ConsumeFor validates the token's transaction and ownership, and makes it single-use.
func (t *VoidToken) ConsumeFor(tx db.Tx, tenantID, actorID, operationID uuid.UUID) error {
	if t == nil || t.consumed || !sameTransaction(t.tx, tx) || t.tenantID != tenantID || t.actorID != actorID || t.operationID != operationID {
		return ErrInvalidVoidToken
	}
	t.consumed = true
	return nil
}

func sameTransaction(a, b db.Tx) bool {
	if a == nil || b == nil {
		return false
	}
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	return va.IsValid() && vb.IsValid() && va.Type() == vb.Type() && va.Kind() == reflect.Pointer && va.Pointer() == vb.Pointer()
}

type Command struct {
	RequestID          uuid.UUID
	ActorID            uuid.UUID
	Kind               string
	TargetType         string
	TargetID           uuid.UUID
	OperationID        uuid.NullUUID
	FingerprintVersion int16
	Fingerprint        []byte
	Receipt            []byte
}

type OwnerCount struct {
	Owner Owner
	Count int64
}

func (Operations) OwnerCountsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID) ([]OwnerCount, error) {
	rows, err := store.New(tx).ListOperationOwnerCounts(ctx, tenantID)
	if err != nil {
		return nil, db.MapError(err)
	}
	counts := make([]OwnerCount, len(rows))
	for i, row := range rows {
		counts[i] = OwnerCount{Owner: Owner(row.Owner), Count: row.OperationCount}
	}
	return counts, nil
}

func (Operations) CreateInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, owner Owner, kind Kind, date time.Time, actorID uuid.UUID) (OperationDraft, error) {
	row, err := store.New(tx).CreateOperation(ctx, store.CreateOperationParams{TenantID: tenantID, Owner: string(owner), Kind: string(kind),
		EffectiveOn: pgtype.Date{Time: date, Valid: true}, ActorUserID: actorID})
	if err != nil {
		return OperationDraft{}, db.MapError(err)
	}
	return OperationDraft{id: row.ID, tx: tx, tenantID: tenantID, actorID: actorID, owner: owner, kind: kind}, nil
}

func (Operations) GetInTx(ctx context.Context, tx db.Tx, tenantID, id uuid.UUID) (OperationReference, error) {
	row, err := store.New(tx).GetOperation(ctx, store.GetOperationParams{TenantID: tenantID, ID: id})
	if err != nil {
		return OperationReference{}, db.MapError(err)
	}
	ref := OperationReference{ID: row.ID, Owner: Owner(row.Owner), Kind: Kind(row.Kind), EffectiveOn: row.EffectiveOn.Time,
		ActorID: row.ActorUserID, CreatedAt: row.CreatedAt}
	if row.VoidID.Valid {
		ref.Void = &VoidReference{ID: row.VoidID.UUID, ActorID: row.VoidActorUserID.UUID, Reason: row.VoidReason.String, CreatedAt: *row.VoidCreatedAt}
	}
	return ref, nil
}

func (Operations) FindCommandInTx(ctx context.Context, tx db.Tx, tenantID, requestID uuid.UUID) (Command, error) {
	row, err := store.New(tx).FindCommand(ctx, store.FindCommandParams{TenantID: tenantID, RequestID: requestID})
	if err != nil {
		return Command{}, db.MapError(err)
	}
	return Command{RequestID: row.RequestID, ActorID: row.ActorUserID, Kind: row.CommandKind, TargetType: row.TargetType,
		TargetID: row.TargetID, OperationID: row.OperationID, FingerprintVersion: row.FingerprintVersion,
		Fingerprint: row.Fingerprint, Receipt: row.Receipt}, nil
}

func (Operations) RecordCommandInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, command Command) error {
	return db.MapError(store.New(tx).CreateCommand(ctx, store.CreateCommandParams{TenantID: tenantID, RequestID: command.RequestID,
		ActorUserID: command.ActorID, CommandKind: command.Kind, TargetType: command.TargetType, TargetID: command.TargetID,
		OperationID: command.OperationID, FingerprintVersion: command.FingerprintVersion, Fingerprint: command.Fingerprint, Receipt: command.Receipt}))
}

func (Operations) MarkVoidedInTx(ctx context.Context, tx db.Tx, tenantID, operationID, actorID uuid.UUID, reason string) (VoidToken, error) {
	_, err := store.New(tx).MarkOperationVoided(ctx, store.MarkOperationVoidedParams{TenantID: tenantID, OperationID: operationID, ActorUserID: actorID, Reason: reason})
	if err != nil {
		return VoidToken{}, db.MapError(err)
	}
	return VoidToken{operationID: operationID, tenantID: tenantID, actorID: actorID, tx: tx}, nil
}
