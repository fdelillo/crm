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

type voidTokenTestTx struct{ marker byte }

func (*voidTokenTestTx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}
func (*voidTokenTestTx) Query(context.Context, string, ...any) (pgx.Rows, error) { return nil, nil }
func (*voidTokenTestTx) QueryRow(context.Context, string, ...any) pgx.Row        { return nil }
func (*voidTokenTestTx) TenantID() (uuid.UUID, bool)                             { return uuid.Nil, false }
func (*voidTokenTestTx) AsTenant(context.Context, uuid.UUID) error               { return nil }
func (*voidTokenTestTx) AsSystem(context.Context, db.SystemRole) error           { return nil }

// T-006-B102 (DD-8, DD-12): operation void capabilities are tenant, actor, operation, and transaction bound.
func TestVoidTokenIsBoundAndSingleUse(t *testing.T) {
	tx := &voidTokenTestTx{marker: 1}
	token := VoidToken{operationID: uuid.New(), tenantID: uuid.New(), actorID: uuid.New(), tx: tx}
	if err := token.ConsumeFor(&voidTokenTestTx{marker: 2}, token.tenantID, token.actorID, token.operationID); !errors.Is(err, ErrInvalidVoidToken) {
		t.Fatalf("foreign transaction error=%v", err)
	}
	if err := token.ConsumeFor(tx, uuid.New(), token.actorID, token.operationID); !errors.Is(err, ErrInvalidVoidToken) {
		t.Fatalf("foreign tenant error=%v", err)
	}
	if err := token.ConsumeFor(tx, token.tenantID, uuid.New(), token.operationID); !errors.Is(err, ErrInvalidVoidToken) {
		t.Fatalf("foreign actor error=%v", err)
	}
	if err := token.ConsumeFor(tx, token.tenantID, token.actorID, uuid.New()); !errors.Is(err, ErrInvalidVoidToken) {
		t.Fatalf("foreign operation error=%v", err)
	}
	if err := token.ConsumeFor(tx, token.tenantID, token.actorID, token.operationID); err != nil {
		t.Fatalf("valid token error=%v", err)
	}
	if err := token.ConsumeFor(tx, token.tenantID, token.actorID, token.operationID); !errors.Is(err, ErrInvalidVoidToken) {
		t.Fatalf("reused token error=%v", err)
	}
}
