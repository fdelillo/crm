package operation

import (
	"context"
	"errors"
	"testing"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type draftTestTx struct{ tenant uuid.UUID }

func (*draftTestTx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}
func (*draftTestTx) Query(context.Context, string, ...any) (pgx.Rows, error) { return nil, nil }
func (*draftTestTx) QueryRow(context.Context, string, ...any) pgx.Row        { return nil }
func (tx *draftTestTx) TenantID() (uuid.UUID, bool)                          { return tx.tenant, true }
func (*draftTestTx) AsTenant(context.Context, uuid.UUID) error               { return nil }
func (*draftTestTx) AsSystem(context.Context, db.SystemRole) error           { return nil }

// T-006-B202 (ADR-042, data-model §3.1): publication handles are bound to tx, tenant, actor and owner identity.
func TestOperationDraftRequiresItsTransactionAndIdentity(t *testing.T) {
	tx := &draftTestTx{}
	tenantID, actorID, id := uuid.New(), uuid.New(), uuid.New()
	draft := OperationDraft{id: id, tx: tx, tenantID: tenantID, actorID: actorID, owner: OwnerCash, kind: KindDirectExpense}

	if err := draft.ValidateFor(tx, tenantID, actorID, OwnerCash, KindDirectExpense); err != nil {
		t.Fatalf("valid draft rejected: %v", err)
	}
	for _, tc := range []struct {
		name              string
		tx                db.Tx
		tenantID, actorID uuid.UUID
		owner             Owner
		kind              Kind
	}{
		{name: "different transaction", tx: &draftTestTx{}, tenantID: tenantID, actorID: actorID, owner: OwnerCash, kind: KindDirectExpense},
		{name: "different tenant", tx: tx, tenantID: uuid.New(), actorID: actorID, owner: OwnerCash, kind: KindDirectExpense},
		{name: "different actor", tx: tx, tenantID: tenantID, actorID: uuid.New(), owner: OwnerCash, kind: KindDirectExpense},
		{name: "different owner", tx: tx, tenantID: tenantID, actorID: actorID, owner: OwnerLedger, kind: KindDirectExpense},
		{name: "different kind", tx: tx, tenantID: tenantID, actorID: actorID, owner: OwnerCash, kind: KindDirectIncome},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := draft.ValidateFor(tc.tx, tc.tenantID, tc.actorID, tc.owner, tc.kind); !errors.Is(err, ErrInvalidOperationDraft) {
				t.Fatalf("ValidateFor() = %v; want ErrInvalidOperationDraft", err)
			}
		})
	}
}
