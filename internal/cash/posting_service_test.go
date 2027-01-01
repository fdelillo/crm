package cash

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

var errStopAfterPostingValidation = errors.New("stop after PostInTx category validation")

// postingTx supplies only the reads needed to exercise PostInTx's validation boundary. The
// eventual read sentinel proves category validation completed before any cash insert.
type postingTx struct {
	tenantID    uuid.UUID
	operationID uuid.UUID
	accountID   uuid.UUID
	calls       []string
	inserts     int
}

func (tx *postingTx) Exec(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
	tx.calls = append(tx.calls, sql)
	if strings.Contains(sql, "INSERT INTO app.cash_movements") || strings.Contains(sql, "UPDATE app.money_accounts") {
		tx.inserts++
	}
	return pgconn.CommandTag{}, nil
}

func (tx *postingTx) Query(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
	tx.calls = append(tx.calls, sql)
	if strings.Contains(sql, "FROM app.money_accounts") {
		return &postingRows{values: []any{tx.accountID, tx.tenantID, "Caja", "cash", "ARS", pgtype.Text{}, pgtype.Date{}, int64(1), int64(1), (*time.Time)(nil), time.Now(), time.Now(), uuid.NullUUID{}}}, nil
	}
	if strings.Contains(sql, "FROM app.cash_movements") {
		return nil, errStopAfterPostingValidation
	}
	return nil, errors.New("unexpected posting query: " + sql)
}

func (tx *postingTx) QueryRow(_ context.Context, sql string, _ ...any) pgx.Row {
	tx.calls = append(tx.calls, sql)
	switch {
	case strings.Contains(sql, "INSERT INTO app.operations"):
		return postingRow{values: []any{tx.operationID, tx.tenantID, string(operation.OwnerLedger), string(operation.KindCashPurchase), pgtype.Date{Time: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Valid: true}, uuid.New(), time.Now()}}
	case strings.Contains(sql, "app.cash_books"):
		return postingRow{values: []any{tx.tenantID}}
	case strings.Contains(sql, "transaction_timestamp"):
		return postingRow{values: []any{time.Now()}}
	case strings.Contains(sql, "operation_commands"):
		return postingRow{err: pgx.ErrNoRows}
	default:
		return postingRow{err: errors.New("unexpected posting query row: " + sql)}
	}
}

func (tx *postingTx) TenantID() (uuid.UUID, bool)                { return tx.tenantID, true }
func (*postingTx) AsTenant(context.Context, uuid.UUID) error     { return nil }
func (*postingTx) AsSystem(context.Context, db.SystemRole) error { return nil }

type postingRow struct {
	values []any
	err    error
}

func (row postingRow) Scan(dest ...any) error {
	if row.err != nil {
		return row.err
	}
	return assignPostingValues(dest, row.values)
}

type postingRows struct {
	values []any
	done   bool
}

func (rows *postingRows) Close()                                       {}
func (rows *postingRows) Err() error                                   { return nil }
func (rows *postingRows) CommandTag() pgconn.CommandTag                { return pgconn.CommandTag{} }
func (rows *postingRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (rows *postingRows) Next() bool {
	if rows.done {
		return false
	}
	rows.done = true
	return true
}
func (rows *postingRows) Scan(dest ...any) error { return assignPostingValues(dest, rows.values) }
func (rows *postingRows) Values() ([]any, error) { return rows.values, nil }
func (rows *postingRows) RawValues() [][]byte    { return nil }
func (rows *postingRows) Conn() *pgx.Conn        { return nil }
func (rows *postingRows) TypeMap() *pgtype.Map   { return nil }

func assignPostingValues(dest []any, values []any) error {
	if len(dest) != len(values) {
		return errors.New("posting fake scan arity mismatch")
	}
	for i := range dest {
		value := reflect.ValueOf(dest[i])
		if value.Kind() != reflect.Pointer || value.IsNil() {
			return errors.New("posting fake scan destination must be a pointer")
		}
		source := reflect.ValueOf(values[i])
		if !source.IsValid() {
			value.Elem().Set(reflect.Zero(value.Elem().Type()))
			continue
		}
		if !source.Type().AssignableTo(value.Elem().Type()) {
			return errors.New("posting fake scan type mismatch: " + source.Type().String() + " to " + value.Elem().Type().String())
		}
		value.Elem().Set(source)
	}
	return nil
}

type postingCategories struct{ category settings.Category }

func (c postingCategories) CategoriesInTx(_ context.Context, _ db.Tx, _ uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]settings.Category, error) {
	categories := make(map[uuid.UUID]settings.Category, len(ids))
	for _, id := range ids {
		categories[id] = c.category
	}
	return categories, nil
}
func (postingCategories) LockCategoriesInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) (map[uuid.UUID]settings.Category, error) {
	panic("PostInTx must not lock categories")
}
func (c postingCategories) SystemCategoryInTx(context.Context, db.Tx, uuid.UUID, settings.SystemKey) (settings.Category, error) {
	return c.category, nil
}

func postingFixture(t *testing.T, owner operation.Owner, kind operation.Kind) (*Service, *postingTx, authz.Principal, operation.OperationDraft) {
	t.Helper()
	tx := &postingTx{tenantID: uuid.New(), operationID: uuid.New(), accountID: uuid.New()}
	p := authz.Principal{TenantID: tx.tenantID, UserID: uuid.New(), Role: authz.RoleAdmin}
	// The fake transaction materializes an opaque draft through the production constructor.
	draft, err := (operation.Operations{}).CreateInTx(context.Background(), tx, p.TenantID, owner, kind,
		time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), p.UserID)
	if err != nil {
		t.Fatal(err)
	}
	service := &Service{categories: postingCategories{category: settings.Category{Type: "expense"}}}
	return service, tx, p, draft
}

func postingMovement(accountID, categoryID uuid.UUID, direction Direction) PostingMovement {
	return PostingMovement{AccountID: accountID, Direction: direction, Amount: Money{AmountCents: 100, Currency: "ARS"}, CategoryID: &categoryID, Description: "compra"}
}

// T-006-B403 (W2): PostInTx rejects mismatched owner/kind, direction, category family/system key,
// and movement cardinality without writing any cash movement or account revision.
func TestPostInTxRejectsInvalidPostingWithoutCashWrites(t *testing.T) {
	wrongKey := settings.SystemKey("supplier_payments")
	wrongCases := []struct {
		name      string
		owner     operation.Owner
		kind      operation.Kind
		class     string
		movement  func(uuid.UUID, uuid.UUID) []PostingMovement
		category  settings.Category
		wantEarly bool
	}{
		{name: "owner kind classification mismatch", owner: operation.OwnerLedger, kind: operation.KindSupplierPayment, class: "cash_purchase", movement: func(a, c uuid.UUID) []PostingMovement { return []PostingMovement{postingMovement(a, c, DirectionOut)} }, category: settings.Category{Type: "expense"}, wantEarly: true},
		{name: "inverse movement direction", owner: operation.OwnerLedger, kind: operation.KindCashPurchase, class: "cash_purchase", movement: func(a, c uuid.UUID) []PostingMovement { return []PostingMovement{postingMovement(a, c, DirectionIn)} }, category: settings.Category{Type: "expense"}},
		{name: "category from other family", owner: operation.OwnerLedger, kind: operation.KindDirectEmployeePayment, class: "direct_employee_payment", movement: func(a, c uuid.UUID) []PostingMovement { return []PostingMovement{postingMovement(a, c, DirectionOut)} }, category: settings.Category{Type: "income"}},
		{name: "incorrect system category key", owner: operation.OwnerLedger, kind: operation.KindCustomerReceipt, class: "customer_receipt", movement: func(a, c uuid.UUID) []PostingMovement { return []PostingMovement{postingMovement(a, c, DirectionIn)} }, category: settings.Category{Type: "income", SystemKey: &wrongKey}},
		{name: "invalid transfer cardinality", owner: operation.OwnerCash, kind: operation.KindTransfer, class: "internal_transfer", movement: func(a, c uuid.UUID) []PostingMovement { return []PostingMovement{postingMovement(a, c, DirectionOut)} }, category: settings.Category{}, wantEarly: true},
	}
	for _, tc := range wrongCases {
		t.Run(tc.name, func(t *testing.T) {
			service, tx, p, draft := postingFixture(t, tc.owner, tc.kind)
			service.categories = postingCategories{category: tc.category}
			if tc.class == "internal_transfer" {
				service, tx, p, draft = postingFixture(t, operation.OwnerCash, operation.KindTransfer)
			}
			beforeCalls := len(tx.calls)
			_, err := service.PostInTx(context.Background(), tx, p, Posting{Operation: draft, Owner: tc.owner, Kind: tc.kind,
				EffectiveOn: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Classification: tc.class,
				Movements: tc.movement(tx.accountID, uuid.New())})
			if !errors.Is(err, ErrInvalidPosting) {
				t.Fatalf("PostInTx error = %v; want ErrInvalidPosting", err)
			}
			if tx.inserts != 0 {
				t.Fatalf("PostInTx executed %d cash writes", tx.inserts)
			}
			if tc.wantEarly && len(tx.calls) != beforeCalls {
				t.Fatalf("early validation made %d transaction calls; want none", len(tx.calls)-beforeCalls)
			}
		})
	}
}

// T-006-B403 (W3/W4): cash_purchase keeps its expense category, and PostInTx accepts that
// historical category even when it became archived after owner validation. Direct C2 remains
// guarded by the direct movement owner before PostInTx.
func TestPostInTxPurchaseCategoryBoundary(t *testing.T) {
	supplierKey := settings.SystemKey("supplier_payments")
	cases := []struct {
		name           string
		classification string
		kind           operation.Kind
		category       settings.Category
		wantErr        error
	}{
		{name: "cash purchase uses purchase expense", classification: "cash_purchase", kind: operation.KindCashPurchase, category: settings.Category{Type: "expense"}, wantErr: errStopAfterPostingValidation},
		{name: "cash purchase rejects supplier payments", classification: "cash_purchase", kind: operation.KindCashPurchase, category: settings.Category{Type: "expense", SystemKey: &supplierKey}, wantErr: ErrInvalidPosting},
		{name: "supplier payment accepts supplier payments", classification: "supplier_payment", kind: operation.KindSupplierPayment, category: settings.Category{Type: "expense", SystemKey: &supplierKey}, wantErr: errStopAfterPostingValidation},
		{name: "archived expense after owner validation", classification: "cash_purchase", kind: operation.KindCashPurchase, category: settings.Category{Type: "expense", Archived: true}, wantErr: errStopAfterPostingValidation},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			owner := operation.OwnerLedger
			if tc.classification == "direct_expense" {
				owner = operation.OwnerCash
			}
			service, tx, p, draft := postingFixture(t, owner, tc.kind)
			service.categories = postingCategories{category: tc.category}
			_, err := service.PostInTx(context.Background(), tx, p, Posting{Operation: draft, Owner: owner, Kind: tc.kind,
				EffectiveOn: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Classification: tc.classification,
				Movements: []PostingMovement{postingMovement(tx.accountID, uuid.New(), DirectionOut)}})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("PostInTx error = %v, want %v", err, tc.wantErr)
			}
			if tx.inserts != 0 {
				t.Fatalf("PostInTx executed %d cash writes before scripted stop/rejection", tx.inserts)
			}
		})
	}
}

// T-006-B403 (W4/C2): direct commands keep rejecting a category already archived when the owner
// locks/validates it, even though PostInTx accepts an archived reference after that validation.
func TestDirectCategoryValidationKeepsC2ForArchivedCategory(t *testing.T) {
	if err := validateDirectCategory(settings.Category{Type: "expense", Archived: true}, false); !errors.Is(err, ErrMovementInvalidState) {
		t.Fatalf("direct archived category validation = %v, want ErrMovementInvalidState", err)
	}
	if err := validateDirectCategory(settings.Category{Type: "expense"}, false); err != nil {
		t.Fatalf("active direct expense category validation = %v", err)
	}
}
