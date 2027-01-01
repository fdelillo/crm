//go:build integration

package migrations_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/fdelillo/crm/db/migrations"
	"github.com/fdelillo/crm/internal/testsupport/fixture"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3"
)

const insertQuoteItem = `INSERT INTO app.quote_items (tenant_id, quote_id, position, description, unit, unit_label, quantity_scaled,
		width_scaled, height_scaled, length_scaled, unit_price_cents, unit_price_currency, subtotal_cents, subtotal_currency, catalog_item_id)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`

const insertQuotePaymentTerm = `INSERT INTO app.quote_payment_terms (tenant_id, quote_id, position, description, basis_points, due_kind,
		due_date, offset_days)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

// itemRow is one row of app.quote_items, so each case changes only what it tests.
type itemRow struct {
	position              int
	description, unit     string
	label                 any
	quantity              int64
	width, height, length any
	price, subtotal       int64
	priceCur, subtotalCur string
	catalogItem           any
}

func (r itemRow) args(tenantID, quoteID uuid.UUID) []any {
	return []any{tenantID, quoteID, r.position, r.description, r.unit, r.label, r.quantity, r.width, r.height, r.length, r.price,
		r.priceCur, r.subtotal, r.subtotalCur, r.catalogItem}
}

func unitItem(position int) itemRow {
	return itemRow{position: position, description: "Portón", unit: "unit", quantity: 100, price: 1000, subtotal: 1000, priceCur: "ARS", subtotalCur: "ARS"}
}

// T-005-B202, T-005-B206 (005/data-model §3.3, §3.4, §5, INV-1): the items and the payment terms of a quote are forced under RLS; the
// company role reads, inserts and deletes them (the replacement of a draft writes them again) and updates only the currency of an
// item, which the change of currency of the project recodes (DD-16). crm_app has nothing.
func TestQuoteContentSchemaAndTenantPrivileges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := pgtest.OwnerPool(t)
	want := map[string]map[string]bool{
		"quote_items":         {"unit_price_currency": true, "subtotal_currency": true},
		"quote_payment_terms": {},
	}
	for table, mutable := range want {
		if !forced(t, "app."+table) {
			t.Errorf("app.%s: RLS is not enabled and forced", table)
		}
		if !queryBool(t, pool, `SELECT has_table_privilege('crm_tenant', $1, 'SELECT') AND has_table_privilege('crm_tenant', $1, 'INSERT')
			AND has_table_privilege('crm_tenant', $1, 'DELETE') AND NOT has_table_privilege('crm_tenant', $1, 'TRUNCATE')`, "app."+table) {
			t.Errorf("crm_tenant cannot read, insert and delete app.%s, or can truncate it", table)
		}
		if queryBool(t, pool, `SELECT has_table_privilege('crm_app', $1, 'SELECT') OR has_table_privilege('crm_app', $1, 'INSERT')
			OR has_table_privilege('crm_app', $1, 'UPDATE') OR has_table_privilege('crm_app', $1, 'DELETE')`, "app."+table) {
			t.Errorf("crm_app has a privilege on app.%s", table)
		}
		rows, err := pool.Query(ctx, `SELECT a.attname, has_column_privilege('crm_tenant', c.oid, a.attnum, 'UPDATE')
			FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE n.nspname = 'app' AND c.relname = $1 AND a.attnum > 0 AND NOT a.attisdropped`, table)
		if err != nil {
			t.Fatal(err)
		}
		seen := 0
		for rows.Next() {
			var column string
			var hasUpdate bool
			if err := rows.Scan(&column, &hasUpdate); err != nil {
				rows.Close()
				t.Fatal(err)
			}
			seen++
			if hasUpdate != mutable[column] {
				t.Errorf("crm_tenant UPDATE on app.%s.%s = %v, want %v", table, column, hasUpdate, mutable[column])
			}
		}
		rows.Close()
		if seen == 0 {
			t.Errorf("app.%s has no columns", table)
		}
	}
	for _, name := range []string{"quote_items_quote_position_key", "quote_payment_terms_quote_position_key"} {
		if !queryBool(t, pool, `SELECT to_regclass($1) IS NOT NULL`, "app."+name) {
			t.Errorf("index app.%s does not exist", name)
		}
	}
}

// T-005-B201, T-005-B202, T-005-B205 (005/data-model §3.3, §3.4, DD-3, DD-9, INV-3): the database defends the shape of an item
// (unit, label, measures that never default to 1, ranges at a scale of 100, money in cents with one currency per line) and of a
// payment term (basis points, a mode that never mixes a date and an offset).
func TestQuoteContentConstraints(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	tx := beginAs(t, c)
	refs := newQuoteRefs(t, tx, c, 31)
	var catalogItem uuid.UUID
	if err := tx.QueryRow(ctx, `INSERT INTO app.catalog_items (tenant_id, name, unit) VALUES ($1, 'Perfil', 'unit') RETURNING id`, c.ID).Scan(&catalogItem); err != nil {
		t.Fatal(err)
	}
	valid := []itemRow{
		unitItem(1),
		{position: 2, description: strings.Repeat("ñ", 500), unit: "square_meter", quantity: 1, width: int64(1), height: int64(100000000),
			price: 9007199254740991, subtotal: 0, priceCur: "USD", subtotalCur: "USD", catalogItem: catalogItem},
		{position: 3, description: "Zócalo", unit: "linear_meter", quantity: 100000000, length: int64(250), price: 0, subtotal: 0, priceCur: "ARS", subtotalCur: "ARS"},
		{position: 4, description: "Viaje", unit: "other", label: strings.Repeat("v", 20), quantity: 150, price: 1, subtotal: 2, priceCur: "ARS", subtotalCur: "ARS"},
		{position: 50, description: "Hora", unit: "hour", quantity: 50, price: 3, subtotal: 2, priceCur: "ARS", subtotalCur: "ARS"},
	}
	for _, r := range valid {
		if _, err := tx.Exec(ctx, insertQuoteItem, r.args(c.ID, refs.quoteID)...); err != nil {
			t.Fatalf("a valid item at %d: %v", r.position, err)
		}
	}
	for _, args := range [][]any{
		{c.ID, refs.quoteID, 1, nil, 10000, "fixed_date", "2027-01-31", nil},
		{c.ID, refs.quoteID, 2, strings.Repeat("ñ", 120), 1, "approval_offset", nil, 0},
		{c.ID, refs.quoteID, 60, "", 1, "delivery_offset", nil, 3650},
	} {
		if _, err := tx.Exec(ctx, insertQuotePaymentTerm, args...); err != nil {
			t.Fatalf("a valid payment term %v: %v", args, err)
		}
	}
	item := func(change func(*itemRow)) []any {
		r := unitItem(10)
		change(&r)
		return r.args(c.ID, refs.quoteID)
	}
	for _, tc := range []struct {
		name, constraint, code string
		args                   []any
	}{
		{"position zero", "quote_items_position_chk", "23514", item(func(r *itemRow) { r.position = 0 })},
		{"position 51", "quote_items_position_chk", "23514", item(func(r *itemRow) { r.position = 51 })},
		{"position repeated in the quote", "quote_items_quote_position_key", "23505", item(func(r *itemRow) { r.position = 1 })},
		{"empty description", "quote_items_description_chk", "23514", item(func(r *itemRow) { r.description = "" })},
		{"description of 501 characters", "quote_items_description_chk", "23514", item(func(r *itemRow) { r.description = strings.Repeat("ñ", 501) })},
		{"unknown unit", "quote_items_unit_chk", "23514", item(func(r *itemRow) { r.unit = "kilogram" })},
		{"other without its label", "quote_items_unit_label_chk", "23514", item(func(r *itemRow) { r.unit = "other" })},
		{"label on another unit", "quote_items_unit_label_chk", "23514", item(func(r *itemRow) { r.label = "u" })},
		{"label of 21 characters", "quote_items_unit_label_length_chk", "23514", item(func(r *itemRow) { r.unit, r.label = "other", strings.Repeat("v", 21) })},
		{"quantity zero", "quote_items_quantity_chk", "23514", item(func(r *itemRow) { r.quantity = 0 })},
		{"quantity over a million", "quote_items_quantity_chk", "23514", item(func(r *itemRow) { r.quantity = 100000001 })},
		{"square metre without its height", "quote_items_measures_chk", "23514", item(func(r *itemRow) { r.unit, r.width = "square_meter", int64(100) })},
		{"square metre with a length", "quote_items_measures_chk", "23514", item(func(r *itemRow) {
			r.unit, r.width, r.height, r.length = "square_meter", int64(100), int64(100), int64(100)
		})},
		{"linear metre without its length", "quote_items_measures_chk", "23514", item(func(r *itemRow) { r.unit = "linear_meter" })},
		{"linear metre with a width", "quote_items_measures_chk", "23514", item(func(r *itemRow) { r.unit, r.length, r.width = "linear_meter", int64(100), int64(100) })},
		{"unit with a measure", "quote_items_measures_chk", "23514", item(func(r *itemRow) { r.length = int64(100) })},
		{"measure zero", "quote_items_measures_range_chk", "23514", item(func(r *itemRow) { r.unit, r.length = "linear_meter", int64(0) })},
		{"measure over a million", "quote_items_measures_range_chk", "23514", item(func(r *itemRow) {
			r.unit, r.width, r.height = "square_meter", int64(100), int64(100000001)
		})},
		{"negative price", "quote_items_money_chk", "23514", item(func(r *itemRow) { r.price = -1 })},
		{"price past 2^53 - 1", "quote_items_money_chk", "23514", item(func(r *itemRow) { r.price = 9007199254740992 })},
		{"subtotal past 2^53 - 1", "quote_items_money_chk", "23514", item(func(r *itemRow) { r.subtotal = 9007199254740992 })},
		{"unknown currency", "quote_items_money_chk", "23514", item(func(r *itemRow) { r.priceCur, r.subtotalCur = "EUR", "EUR" })},
		{"line in two currencies", "quote_items_money_chk", "23514", item(func(r *itemRow) { r.subtotalCur = "USD" })},
		{"quote of nobody", "quote_items_quote_fk", "23503", unitItem(10).args(c.ID, uuid.New())},
		{"catalog item of nobody", "quote_items_catalog_item_fk", "23503", item(func(r *itemRow) { r.catalogItem = uuid.New() })},
	} {
		t.Run("item/"+tc.name, func(t *testing.T) {
			expectSQLState(t, tx, tc.code, tc.constraint, insertQuoteItem, tc.args...)
		})
	}
	for _, tc := range []struct {
		name, constraint, code string
		args                   []any
	}{
		{"position zero", "quote_payment_terms_position_chk", "23514", []any{c.ID, refs.quoteID, 0, nil, 1, "approval_offset", nil, 0}},
		{"position 61", "quote_payment_terms_position_chk", "23514", []any{c.ID, refs.quoteID, 61, nil, 1, "approval_offset", nil, 0}},
		{"position repeated", "quote_payment_terms_quote_position_key", "23505", []any{c.ID, refs.quoteID, 1, nil, 1, "approval_offset", nil, 0}},
		{"description of 121 characters", "quote_payment_terms_description_chk", "23514", []any{c.ID, refs.quoteID, 9, strings.Repeat("ñ", 121), 1, "approval_offset", nil, 0}},
		{"zero basis points", "quote_payment_terms_basis_points_chk", "23514", []any{c.ID, refs.quoteID, 9, nil, 0, "approval_offset", nil, 0}},
		{"more than all", "quote_payment_terms_basis_points_chk", "23514", []any{c.ID, refs.quoteID, 9, nil, 10001, "approval_offset", nil, 0}},
		{"unknown mode", "quote_payment_terms_due_kind_chk", "23514", []any{c.ID, refs.quoteID, 9, nil, 1, "next_month", nil, 0}},
		{"fixed date without its date", "quote_payment_terms_due_chk", "23514", []any{c.ID, refs.quoteID, 9, nil, 1, "fixed_date", nil, nil}},
		{"fixed date with an offset", "quote_payment_terms_due_chk", "23514", []any{c.ID, refs.quoteID, 9, nil, 1, "fixed_date", "2027-01-31", 3}},
		{"offset without its days", "quote_payment_terms_due_chk", "23514", []any{c.ID, refs.quoteID, 9, nil, 1, "approval_offset", nil, nil}},
		{"offset with a date", "quote_payment_terms_due_chk", "23514", []any{c.ID, refs.quoteID, 9, nil, 1, "delivery_offset", "2027-01-31", 3}},
		{"offset of 3651 days", "quote_payment_terms_due_chk", "23514", []any{c.ID, refs.quoteID, 9, nil, 1, "approval_offset", nil, 3651}},
		{"negative offset", "quote_payment_terms_due_chk", "23514", []any{c.ID, refs.quoteID, 9, nil, 1, "delivery_offset", nil, -1}},
		{"quote of nobody", "quote_payment_terms_quote_fk", "23503", []any{c.ID, uuid.New(), 9, nil, 1, "approval_offset", nil, 0}},
	} {
		t.Run("payment term/"+tc.name, func(t *testing.T) {
			expectSQLState(t, tx, tc.code, tc.constraint, insertQuotePaymentTerm, tc.args...)
		})
	}
	// The recoding of a draft moves the currency of its lines and nothing else; the company role may not touch the rest of an item,
	// nor update a payment term: the replacement writes them again.
	if _, err := tx.Exec(ctx, `UPDATE app.quote_items SET unit_price_currency = 'USD', subtotal_currency = 'USD' WHERE position = 1`); err != nil {
		t.Fatalf("recode an item: %v", err)
	}
	expectSQLState(t, tx, "42501", "", `UPDATE app.quote_items SET unit_price_cents = 1 WHERE position = 1`)
	expectSQLState(t, tx, "42501", "", `UPDATE app.quote_payment_terms SET basis_points = 1 WHERE position = 1`)
	if _, err := tx.Exec(ctx, `DELETE FROM app.quote_items WHERE position = 1`); err != nil {
		t.Fatalf("delete an item of a draft: %v", err)
	}
}

// T-005-B202 (005/INV-1, 001/INV-07): a company never reads or writes the items and terms of another one, and an item can never
// point at the quote or the catalog item of another company.
func TestQuoteContentTenantIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	b := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	setupB := beginAs(t, b)
	refsB := newQuoteRefs(t, setupB, b, 41)
	var catalogB uuid.UUID
	if err := setupB.QueryRow(ctx, `INSERT INTO app.catalog_items (tenant_id, name, unit) VALUES ($1, 'Perfil', 'unit') RETURNING id`, b.ID).Scan(&catalogB); err != nil {
		t.Fatal(err)
	}
	if _, err := setupB.Exec(ctx, insertQuoteItem, unitItem(1).args(b.ID, refsB.quoteID)...); err != nil {
		t.Fatal(err)
	}
	if _, err := setupB.Exec(ctx, insertQuotePaymentTerm, b.ID, refsB.quoteID, 1, nil, 10000, "approval_offset", nil, 0); err != nil {
		t.Fatal(err)
	}
	if err := setupB.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx := beginAs(t, a)
	refsA := newQuoteRefs(t, tx, a, 41)
	for _, table := range []string{"quote_items", "quote_payment_terms"} {
		var foreign int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.`+table+` WHERE tenant_id = $1`, b.ID).Scan(&foreign); err != nil {
			t.Fatal(err)
		}
		if foreign != 0 {
			t.Errorf("A sees %d rows of B in app.%s", foreign, table)
		}
		if tag, err := tx.Exec(ctx, `DELETE FROM app.`+table+` WHERE quote_id = $1`, refsB.quoteID); err != nil || tag.RowsAffected() != 0 {
			t.Errorf("A deleted B's rows of app.%s: %v %v", table, tag, err)
		}
	}
	for _, tc := range []struct {
		name, code, constraint string
		args                   []any
	}{
		{"row of B written by A", "42501", "", unitItem(2).args(b.ID, refsB.quoteID)},
		{"B's quote in A's item", "23503", "quote_items_quote_fk", unitItem(2).args(a.ID, refsB.quoteID)},
		{"B's catalog item in A's item", "23503", "quote_items_catalog_item_fk", func() []any {
			r := unitItem(2)
			r.catalogItem = catalogB
			return r.args(a.ID, refsA.quoteID)
		}()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expectSQLState(t, tx, tc.code, tc.constraint, insertQuoteItem, tc.args...)
		})
	}
}

// T-005-B202 (005/data-model §8): migration 00019 on a database already migrated to 00018 keeps every quote, counter and receipt as
// they were and adds the two empty tables, forced under RLS; a quote that existed before can take lines and terms afterwards. Down
// removes only the two tables. It is sequential on purpose: it moves the whole database down to 00018 and back.
func TestMigration00019_OnAMigratedDatabase(t *testing.T) {
	ctx := context.Background()
	migrationDB, err := sql.Open("pgx", pgtest.OwnerURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = migrationDB.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, migrationDB, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := provider.Up(context.Background()); err != nil {
			t.Error(err)
		}
	})
	c := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	quotesOf := func() string {
		var s string
		asCompany(t, c, func(ctx context.Context, tx pgx.Tx) {
			s = strings.Join(readRows(t, ctx, tx, `SELECT to_jsonb(q)::text FROM app.quotes q ORDER BY id`), "\n") + "|" +
				strings.Join(readRows(t, ctx, tx, `SELECT to_jsonb(r)::text FROM app.quote_commands r ORDER BY id`), "\n") + "|" +
				strings.Join(readRows(t, ctx, tx, `SELECT to_jsonb(k)::text FROM app.quote_counters k ORDER BY id`), "\n")
		})
		return s
	}
	if _, err := provider.DownTo(ctx, 18); err != nil {
		t.Fatalf("down to 00018: %v", err)
	}
	for _, name := range []string{"quote_items", "quote_payment_terms"} {
		if tableExists(t, "app."+name) {
			t.Fatalf("app.%s exists at version 00018", name)
		}
	}
	before := quotesOf()
	results, err := provider.UpTo(ctx, 19)
	if err != nil {
		t.Fatalf("up to 00019: %v", err)
	}
	if len(results) != 1 || !strings.HasSuffix(results[0].Source.Path, "00019_quote_items_and_payment_terms.sql") {
		t.Fatalf("applied %v, want only 00019", results)
	}
	if after := quotesOf(); after != before {
		t.Fatalf("the quotes changed with the migration:\n%s\nwant\n%s", after, before)
	}
	for _, name := range []string{"quote_items", "quote_payment_terms"} {
		if !forced(t, "app."+name) {
			t.Errorf("app.%s: RLS is not enabled and forced after the migration", name)
		}
	}
	asCompany(t, c, func(ctx context.Context, tx pgx.Tx) {
		var quoteID uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT id FROM app.quotes ORDER BY id LIMIT 1`).Scan(&quoteID); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, insertQuoteItem, unitItem(1).args(c.ID, quoteID)...); err != nil {
			t.Fatalf("a line for a quote that existed before the migration: %v", err)
		}
		if _, err := tx.Exec(ctx, insertQuotePaymentTerm, c.ID, quoteID, 1, nil, 10000, "approval_offset", nil, 0); err != nil {
			t.Fatalf("a payment term for a quote that existed before the migration: %v", err)
		}
	})
}
