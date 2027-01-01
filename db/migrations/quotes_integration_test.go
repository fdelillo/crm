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

var quoteTables = []string{"quote_counters", "quotes", "quote_commands"}

const insertQuote = `INSERT INTO app.quotes (tenant_id, project_id, number, title, currency, validity_days, created_by, updated_by)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $7)`

const insertQuoteCommand = `INSERT INTO app.quote_commands (tenant_id, request_id, actor_user_id, command_kind, quote_id, project_id,
		fingerprint_version, fingerprint, result_quote_revision, result_project_revision, result_status, result_warning_code)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 1, 1, $9, $10)`

// quoteRefs are a project of the company (in tx, as its role) and a quote of it.
type quoteRefs struct {
	projectRefs
	projectID, quoteID uuid.UUID
}

func newQuoteRefs(t *testing.T, tx pgx.Tx, c fixture.Company, number int64) quoteRefs {
	t.Helper()
	ctx := context.Background()
	refs := quoteRefs{projectRefs: newProjectRefs(t, tx, c)}
	if err := tx.QueryRow(ctx, insertProject+` RETURNING id`, c.ID, 900+number, refs.partyID, refs.stageID, uuid.New(), refs.userID).Scan(&refs.projectID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, insertQuote+` RETURNING id`, c.ID, refs.projectID, 1000+number, "Propuesta", "ARS", 15, refs.userID).Scan(&refs.quoteID); err != nil {
		t.Fatal(err)
	}
	return refs
}

// T-005-B101 (005/data-model §3.2, §5, INV-1, INV-16): the three tables are forced under RLS, the company role reads and inserts
// them, never deletes, and updates only the columns a command of 005 changes: the receipts are append-only.
func TestQuotesSchemaAndTenantPrivileges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for _, name := range quoteTables {
		if !forced(t, "app."+name) {
			t.Errorf("app.%s: RLS is not enabled and forced", name)
		}
	}
	want := map[string]map[string]bool{
		"quote_counters": {"last_number": true, "updated_at": true},
		"quotes": {
			"title": true, "currency": true, "stored_status": true, "revision": true, "validity_days": true, "terms": true,
			"observations": true, "discount_kind": true, "discount_basis_points": true, "discount_input_cents": true, "vat_kind": true,
			"vat_basis_points": true, "subtotal_cents": true, "discount_cents": true, "net_cents": true, "vat_cents": true,
			"total_cents": true, "invalidated_at": true, "invalidation_code": true, "invalidated_by": true, "updated_by": true,
			"updated_at": true,
		},
		"quote_commands": {},
	}
	pool := pgtest.OwnerPool(t)
	for table, mutable := range want {
		if queryBool(t, pool, `SELECT has_table_privilege('crm_tenant', $1, 'DELETE') OR has_table_privilege('crm_tenant', $1, 'TRUNCATE')`, "app."+table) {
			t.Errorf("crm_tenant may delete from app.%s", table)
		}
		if !queryBool(t, pool, `SELECT has_table_privilege('crm_tenant', $1, 'SELECT') AND has_table_privilege('crm_tenant', $1, 'INSERT')`, "app."+table) {
			t.Errorf("crm_tenant cannot read and insert app.%s", table)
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
		seen := map[string]bool{}
		for rows.Next() {
			var column string
			var hasUpdate bool
			if err := rows.Scan(&column, &hasUpdate); err != nil {
				rows.Close()
				t.Fatal(err)
			}
			seen[column] = true
			if hasUpdate != mutable[column] {
				t.Errorf("crm_tenant UPDATE on app.%s.%s = %v, want %v", table, column, hasUpdate, mutable[column])
			}
		}
		rows.Close()
		for column := range mutable {
			if !seen[column] {
				t.Errorf("app.%s.%s is not a column", table, column)
			}
		}
	}
}

// T-005-B101 (005/data-model §3.2, DD-5, INV-2): the database defends the stored shape of the draft, the number per company and
// the receipt of a command.
func TestQuoteConstraints(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	tx := beginAs(t, c)
	refs := newQuoteRefs(t, tx, c, 1)
	user := refs.userID
	if _, err := tx.Exec(ctx, insertQuote, c.ID, refs.projectID, 9007199254740991, strings.Repeat("ñ", 120), "USD", 365, user); err != nil {
		t.Fatalf("the largest valid quote: %v", err)
	}
	for _, shape := range []string{
		`discount_kind, discount_basis_points) VALUES ($1, $2, $4, 'x', 'ARS', 15, $3, $3, 'percent', 1000)`,
		`discount_kind, discount_input_cents) VALUES ($1, $2, $4, 'x', 'ARS', 15, $3, $3, 'amount', 0)`,
		`vat_kind, vat_basis_points) VALUES ($1, $2, $4, 'x', 'ARS', 15, $3, $3, 'rate', 0)`,
	} {
		number := 3000 + len(shape)
		if _, err := tx.Exec(ctx, `INSERT INTO app.quotes (tenant_id, project_id, number, title, currency, validity_days, created_by, updated_by, `+shape,
			c.ID, refs.projectID, user, number); err != nil {
			t.Fatalf("a valid discount or VAT (%s): %v", shape, err)
		}
	}
	var defaults string
	if err := tx.QueryRow(ctx, `SELECT stored_status || '|' || revision || '|' || vat_kind || '|' || total_cents FROM app.quotes WHERE id = $1`, refs.quoteID).Scan(&defaults); err != nil {
		t.Fatal(err)
	}
	if defaults != "draft|1|none|0" {
		t.Errorf("defaults of a new quote = %s", defaults)
	}
	fp := make([]byte, 32)
	for _, tc := range []struct {
		name, constraint, code, sql string
		args                        []any
	}{
		{"number zero", "quotes_number_chk", "23514", insertQuote, []any{c.ID, refs.projectID, 0, "x", "ARS", 15, user}},
		{"number repeated in the company", "quotes_tenant_number_key", "23505", insertQuote, []any{c.ID, refs.projectID, 1001, "x", "ARS", 15, user}},
		{"empty title", "quotes_title_chk", "23514", insertQuote, []any{c.ID, refs.projectID, 2000, "", "ARS", 15, user}},
		{"long title", "quotes_title_chk", "23514", insertQuote, []any{c.ID, refs.projectID, 2000, strings.Repeat("ñ", 121), "ARS", 15, user}},
		{"unknown currency", "quotes_currency_chk", "23514", insertQuote, []any{c.ID, refs.projectID, 2000, "x", "EUR", 15, user}},
		{"validity zero", "quotes_validity_days_chk", "23514", insertQuote, []any{c.ID, refs.projectID, 2000, "x", "ARS", 0, user}},
		{"validity over a year", "quotes_validity_days_chk", "23514", insertQuote, []any{c.ID, refs.projectID, 2000, "x", "ARS", 366, user}},
		{"project of nobody", "quotes_project_fk", "23503", insertQuote, []any{c.ID, uuid.New(), 2000, "x", "ARS", 15, user}},
		{"author of nobody", "quotes_created_by_fk", "23503", insertQuote, []any{c.ID, refs.projectID, 2000, "x", "ARS", 15, uuid.New()}},
		{"invalidated draft", "quotes_draft_not_invalidated_chk", "23514",
			`INSERT INTO app.quotes (tenant_id, project_id, number, title, currency, validity_days, created_by, updated_by, invalidated_at, invalidation_code, invalidated_by)
			 VALUES ($1, $2, 2000, 'x', 'ARS', 15, $3, $3, now(), 'currency_change', $3)`, []any{c.ID, refs.projectID, user}},
		{"totals that do not add up", "quotes_totals_chk", "23514",
			`INSERT INTO app.quotes (tenant_id, project_id, number, title, currency, validity_days, created_by, updated_by, subtotal_cents, net_cents, total_cents)
			 VALUES ($1, $2, 2000, 'x', 'ARS', 15, $3, $3, 100, 100, 99)`, []any{c.ID, refs.projectID, user}},
		// A CHECK whose expression is NULL passes: a kind without its value has to be refused all the same (Codex review of PR 155).
		{"percent discount without its rate", "quotes_discount_chk", "23514",
			`INSERT INTO app.quotes (tenant_id, project_id, number, title, currency, validity_days, created_by, updated_by, discount_kind)
			 VALUES ($1, $2, 2000, 'x', 'ARS', 15, $3, $3, 'percent')`, []any{c.ID, refs.projectID, user}},
		{"amount discount without its amount", "quotes_discount_chk", "23514",
			`INSERT INTO app.quotes (tenant_id, project_id, number, title, currency, validity_days, created_by, updated_by, discount_kind)
			 VALUES ($1, $2, 2000, 'x', 'ARS', 15, $3, $3, 'amount')`, []any{c.ID, refs.projectID, user}},
		{"unknown discount kind", "quotes_discount_chk", "23514",
			`INSERT INTO app.quotes (tenant_id, project_id, number, title, currency, validity_days, created_by, updated_by, discount_kind)
			 VALUES ($1, $2, 2000, 'x', 'ARS', 15, $3, $3, 'other')`, []any{c.ID, refs.projectID, user}},
		{"VAT rate without its rate", "quotes_vat_chk", "23514",
			`INSERT INTO app.quotes (tenant_id, project_id, number, title, currency, validity_days, created_by, updated_by, vat_kind)
			 VALUES ($1, $2, 2000, 'x', 'ARS', 15, $3, $3, 'rate')`, []any{c.ID, refs.projectID, user}},
		{"VAT rate that is not offered", "quotes_vat_chk", "23514",
			`INSERT INTO app.quotes (tenant_id, project_id, number, title, currency, validity_days, created_by, updated_by, vat_kind, vat_basis_points)
			 VALUES ($1, $2, 2000, 'x', 'ARS', 15, $3, $3, 'rate', 500)`, []any{c.ID, refs.projectID, user}},
		{"no VAT with a rate", "quotes_vat_chk", "23514",
			`INSERT INTO app.quotes (tenant_id, project_id, number, title, currency, validity_days, created_by, updated_by, vat_basis_points)
			 VALUES ($1, $2, 2000, 'x', 'ARS', 15, $3, $3, 2100)`, []any{c.ID, refs.projectID, user}},
		{"second counter of the company", "quote_counters_tenant_id_key", "23505", `INSERT INTO app.quote_counters (tenant_id) VALUES ($1)`, []any{c.ID}},
		{"negative counter", "quote_counters_last_number_chk", "23514", `UPDATE app.quote_counters SET last_number = -1 WHERE tenant_id = $1`, []any{c.ID}},
		{"unknown command", "quote_commands_kind_chk", "23514", insertQuoteCommand, []any{c.ID, uuid.New(), user, "publish", refs.quoteID, refs.projectID, 1, fp, "draft", nil}},
		{"fingerprint version", "quote_commands_fingerprint_version_chk", "23514", insertQuoteCommand, []any{c.ID, uuid.New(), user, "create", refs.quoteID, refs.projectID, 2, fp, "draft", nil}},
		{"short fingerprint", "quote_commands_fingerprint_chk", "23514", insertQuoteCommand, []any{c.ID, uuid.New(), user, "create", refs.quoteID, refs.projectID, 1, fp[:31], "draft", nil}},
		{"unknown status", "quote_commands_result_status_chk", "23514", insertQuoteCommand, []any{c.ID, uuid.New(), user, "create", refs.quoteID, refs.projectID, 1, fp, "lost", nil}},
		{"unknown warning", "quote_commands_result_warning_chk", "23514", insertQuoteCommand, []any{c.ID, uuid.New(), user, "create", refs.quoteID, refs.projectID, 1, fp, "draft", "other"}},
		{"quote of another project", "quote_commands_quote_fk", "23503", insertQuoteCommand, []any{c.ID, uuid.New(), user, "create", refs.quoteID, uuid.New(), 1, fp, "draft", nil}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expectSQLState(t, tx, tc.code, tc.constraint, tc.sql, tc.args...)
		})
	}
	requestID := uuid.New()
	if _, err := tx.Exec(ctx, insertQuoteCommand, c.ID, requestID, user, "create", refs.quoteID, refs.projectID, 1, fp, "draft", nil); err != nil {
		t.Fatalf("a receipt: %v", err)
	}
	expectSQLState(t, tx, "23505", "quote_commands_tenant_request_key", insertQuoteCommand, c.ID, requestID, user, "replace", refs.quoteID, refs.projectID, 1, fp, "draft", nil)
	for _, statement := range []string{
		`UPDATE app.quote_commands SET result_status = 'sent' WHERE request_id = $1`,
		`DELETE FROM app.quote_commands WHERE request_id = $1`,
	} {
		expectSQLState(t, tx, "42501", "", statement, requestID)
	}
	expectSQLState(t, tx, "42501", "", `UPDATE app.quotes SET number = 5 WHERE id = $1`, refs.quoteID)
	expectSQLState(t, tx, "42501", "", `UPDATE app.quotes SET project_id = project_id WHERE id = $1`, refs.quoteID)
	expectSQLState(t, tx, "42501", "", `DELETE FROM app.quotes WHERE id = $1`, refs.quoteID)
}

// T-005-B101 (005/INV-1, 001/INV-07): a company never reads or writes the quotes, counters or receipts of another one, and a
// project or an author of another company is refused by the composite keys.
func TestQuoteTenantIsolationWithCheck(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	b := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	setupB := beginAs(t, b)
	refsB := newQuoteRefs(t, setupB, b, 7)
	if err := setupB.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx := beginAs(t, a)
	refsA := newQuoteRefs(t, tx, a, 7)
	for _, table := range quoteTables {
		var foreign int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.`+table+` WHERE tenant_id = $1`, b.ID).Scan(&foreign); err != nil {
			t.Fatal(err)
		}
		if foreign != 0 {
			t.Errorf("A sees %d rows of B in app.%s", foreign, table)
		}
	}
	if tag, err := tx.Exec(ctx, `UPDATE app.quotes SET title = 'x' WHERE id = $1`, refsB.quoteID); err != nil || tag.RowsAffected() != 0 {
		t.Errorf("A updated B's quote: %v %v", tag, err)
	}
	for _, tc := range []struct {
		name, code, constraint string
		args                   []any
	}{
		{"row of B written by A", "42501", "", []any{b.ID, refsB.projectID, 8, "x", "ARS", 15, refsB.userID}},
		{"B's project in A's quote", "23503", "quotes_project_fk", []any{a.ID, refsB.projectID, 8, "x", "ARS", 15, refsA.userID}},
		{"B's user as A's author", "23503", "quotes_created_by_fk", []any{a.ID, refsA.projectID, 8, "x", "ARS", 15, refsB.userID}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expectSQLState(t, tx, tc.code, tc.constraint, insertQuote, tc.args...)
		})
	}
}

// T-005-B101 (005/data-model §3.2): the named indexes of the reads of phase 1 and the rule of one approved quote per project.
func TestQuoteTablesNamedIndexesExist(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"quotes_project_number_idx", "quotes_project_status_idx", "quotes_one_approved_per_project_key",
		"quotes_duplicated_from_idx", "quote_commands_quote_idx"} {
		if !queryBool(t, pgtest.OwnerPool(t), `SELECT to_regclass($1) IS NOT NULL`, "app."+name) {
			t.Errorf("index app.%s does not exist", name)
		}
	}
}

// T-005-B102 (005/DD-5, INV-1): migration 00017 gives every company that already existed its counter at zero, and forces RLS
// again on the tables it had to open; a company created afterwards has none until its first quote. Down removes the three
// tables. It is sequential on purpose: it moves the whole database down to 00015 and back.
func TestMigration00017_BackfillsTheCounters(t *testing.T) {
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
	if _, err := provider.DownTo(ctx, 15); err != nil {
		t.Fatalf("down to 00015: %v", err)
	}
	for _, name := range quoteTables {
		if tableExists(t, "app."+name) {
			t.Fatalf("app.%s exists at version 00015", name)
		}
	}
	companies := []fixture.Company{companyBeforeConfiguration(t), companyBeforeConfiguration(t)}
	if _, err := provider.UpTo(ctx, 17); err != nil {
		t.Fatalf("up to 00017: %v", err)
	}
	for _, name := range append([]string{"tenants"}, quoteTables...) {
		if !forced(t, "app."+name) {
			t.Errorf("app.%s: RLS is not enabled and forced after the migration", name)
		}
	}
	for _, c := range companies {
		asCompany(t, c, func(ctx context.Context, tx pgx.Tx) {
			if got := readRows(t, ctx, tx, `SELECT tenant_id::text || '|' || last_number FROM app.quote_counters`); len(got) != 1 || got[0] != c.ID.String()+"|0" {
				t.Errorf("counters of %v = %v, want one at zero", c.ID, got)
			}
		})
	}
	later := companyBeforeConfiguration(t)
	asCompany(t, later, func(ctx context.Context, tx pgx.Tx) {
		if got := readRows(t, ctx, tx, `SELECT last_number::text FROM app.quote_counters`); len(got) != 0 {
			t.Errorf("a company created after the migration has a counter: %v", got)
		}
	})
}
