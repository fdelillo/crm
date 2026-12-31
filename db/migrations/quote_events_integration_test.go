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

const insertQuoteEvent = `INSERT INTO app.quote_events (tenant_id, quote_id, kind, from_status, to_status, reason, actor_user_id)
	VALUES ($1, $2, $3, $4, $5, $6, $7)`

// T-005-B302 (005/data-model §3.8, §5, INV-1): the commercial history is forced under RLS and append-only: the company role reads and
// inserts it and has no UPDATE, not even on a column, nor DELETE. crm_app has nothing.
func TestQuoteEventsSchemaAndTenantPrivileges(t *testing.T) {
	t.Parallel()
	pool := pgtest.OwnerPool(t)
	if !forced(t, "app.quote_events") {
		t.Error("app.quote_events: RLS is not enabled and forced")
	}
	if !queryBool(t, pool, `SELECT has_table_privilege('crm_tenant', 'app.quote_events', 'SELECT') AND has_table_privilege('crm_tenant', 'app.quote_events', 'INSERT')
		AND NOT has_table_privilege('crm_tenant', 'app.quote_events', 'DELETE') AND NOT has_table_privilege('crm_tenant', 'app.quote_events', 'TRUNCATE')
		AND NOT has_any_column_privilege('crm_tenant', 'app.quote_events', 'UPDATE')`) {
		t.Error("crm_tenant must only read and insert app.quote_events")
	}
	if queryBool(t, pool, `SELECT has_table_privilege('crm_app', 'app.quote_events', 'SELECT') OR has_table_privilege('crm_app', 'app.quote_events', 'INSERT')
		OR has_any_column_privilege('crm_app', 'app.quote_events', 'UPDATE') OR has_table_privilege('crm_app', 'app.quote_events', 'DELETE')`) {
		t.Error("crm_app has a privilege on app.quote_events")
	}
}

// T-005-B301 (005/US-4.9, FR-015, plan §4.5, data-model §3.8): the closed vocabulary, the transitions of the state diagram and the
// reason, which only the discard of a draft and the automatic facts may omit; and no reference to another company.
func TestQuoteEventsConstraints(t *testing.T) {
	t.Parallel()
	a, b := fixture.NewCompany(t, pgtest.AppPool(t)), fixture.NewCompany(t, pgtest.AppPool(t))
	tx := beginAs(t, a)
	var quoteA uuid.UUID
	if err := tx.QueryRow(context.Background(), `SELECT id FROM app.quotes ORDER BY id LIMIT 1`).Scan(&quoteA); err != nil {
		t.Fatal(err)
	}
	quoteB := b.Rows["quotes"]
	long := strings.Repeat("ñ", 2000)
	for _, tc := range []struct {
		name, state, constraint string
		tenant, quote, actor    uuid.UUID
		kind, from, to          string
		reason                  any
	}{
		{"discard of a draft with no reason", "", "", a.ID, quoteA, a.UserID, "discarded", "draft", "discarded", nil},
		{"discard of a draft with a reason", "", "", a.ID, quoteA, a.UserID, "discarded", "draft", "discarded", "No va"},
		{"discard of a sent quote with a reason", "", "", a.ID, quoteA, a.UserID, "discarded", "sent", "discarded", "No va"},
		{"cancellation of a draft", "", "", a.ID, quoteA, a.UserID, "cancelled", "draft", "cancelled", "Cliente equivocado"},
		{"reason of 2000 characters", "", "", a.ID, quoteA, a.UserID, "cancelled", "sent", "cancelled", long},
		{"invalidation with no reason", "", "", a.ID, quoteA, a.UserID, "currency_invalidated", "sent", "sent", nil},
		{"approval", "", "", a.ID, quoteA, a.UserID, "approved", "sent", "approved", nil},
		{"void of an approval", "", "", a.ID, quoteA, a.UserID, "approval_voided", "approved", "sent", "Error"},
		{"revocation of a link", "", "", a.ID, quoteA, a.UserID, "link_revoked", "sent", "sent", "Error"},
		{"unknown kind", "23514", "quote_events_kind_chk", a.ID, quoteA, a.UserID, "deleted", "draft", "draft", "x"},
		{"expired is not a stored status", "23514", "quote_events_status_chk", a.ID, quoteA, a.UserID, "discarded", "expired", "discarded", "x"},
		{"discard of an approved quote", "23514", "quote_events_transition_chk", a.ID, quoteA, a.UserID, "discarded", "approved", "discarded", "x"},
		{"cancellation of a discarded quote", "23514", "quote_events_transition_chk", a.ID, quoteA, a.UserID, "cancelled", "discarded", "cancelled", "x"},
		{"cancellation that ends discarded", "23514", "quote_events_transition_chk", a.ID, quoteA, a.UserID, "cancelled", "draft", "discarded", "x"},
		{"discard of a sent quote with no reason", "23514", "quote_events_reason_required_chk", a.ID, quoteA, a.UserID, "discarded", "sent", "discarded", nil},
		{"cancellation with no reason", "23514", "quote_events_reason_required_chk", a.ID, quoteA, a.UserID, "cancelled", "draft", "cancelled", nil},
		{"void with no reason", "23514", "quote_events_reason_required_chk", a.ID, quoteA, a.UserID, "approval_voided", "approved", "sent", nil},
		{"revocation with no reason", "23514", "quote_events_reason_required_chk", a.ID, quoteA, a.UserID, "link_revoked", "sent", "sent", nil},
		{"empty reason", "23514", "quote_events_reason_length_chk", a.ID, quoteA, a.UserID, "cancelled", "draft", "cancelled", ""},
		{"reason of 2001 characters", "23514", "quote_events_reason_length_chk", a.ID, quoteA, a.UserID, "cancelled", "draft", "cancelled", long + "x"},
		{"row of B written by A", "42501", "", b.ID, quoteB, b.UserID, "discarded", "draft", "discarded", nil},
		{"B's quote in A's event", "23503", "quote_events_quote_fk", a.ID, quoteB, a.UserID, "discarded", "draft", "discarded", nil},
		{"B's user in A's event", "23503", "quote_events_actor_fk", a.ID, quoteA, b.UserID, "discarded", "draft", "discarded", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []any{tc.tenant, tc.quote, tc.kind, tc.from, tc.to, tc.reason, tc.actor}
			if tc.state != "" {
				expectSQLState(t, tx, tc.state, tc.constraint, insertQuoteEvent, args...)
				return
			}
			if _, err := tx.Exec(context.Background(), insertQuoteEvent, args...); err != nil {
				t.Fatalf("a valid event was refused: %v", err)
			}
		})
	}
}

// T-005-B302 (005/data-model §8): migration 00022 on a database already migrated to the version before it keeps every quote and receipt
// as they were and adds the empty history, forced under RLS; a quote that existed before can be retired afterwards. It applies with
// 00021 absent, the number left free for the cash accounts. Down removes only the table. It is sequential on purpose: it moves the
// whole database down and back.
func TestMigration00022_OnAMigratedDatabase(t *testing.T) {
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
	c := fixture.NewCompany(t, pgtest.AppPool(t))
	quotesOf := func() string {
		var s string
		asCompany(t, c, func(ctx context.Context, tx pgx.Tx) {
			s = strings.Join(readRows(t, ctx, tx, `SELECT to_jsonb(q)::text FROM app.quotes q ORDER BY id`), "\n") + "|" +
				strings.Join(readRows(t, ctx, tx, `SELECT to_jsonb(r)::text FROM app.quote_commands r ORDER BY id`), "\n")
		})
		return s
	}
	if _, err := provider.DownTo(ctx, 21); err != nil {
		t.Fatalf("down to 00021: %v", err)
	}
	if tableExists(t, "app.quote_events") {
		t.Fatal("app.quote_events exists before version 00022")
	}
	before := quotesOf()
	results, err := provider.UpTo(ctx, 22)
	if err != nil {
		t.Fatalf("up to 00022: %v", err)
	}
	if len(results) != 1 || !strings.HasSuffix(results[0].Source.Path, "00022_quote_events.sql") {
		t.Fatalf("applied %v, want only 00022", results)
	}
	if after := quotesOf(); after != before {
		t.Fatalf("the quotes changed with the migration:\n%s\nwant\n%s", after, before)
	}
	if !forced(t, "app.quote_events") {
		t.Error("app.quote_events: RLS is not enabled and forced after the migration")
	}
	asCompany(t, c, func(ctx context.Context, tx pgx.Tx) {
		if _, err := tx.Exec(ctx, insertQuoteEvent, c.ID, c.Rows["quotes"], "discarded", "draft", "discarded", nil, c.UserID); err != nil {
			t.Fatalf("an event for a quote that existed before the migration: %v", err)
		}
	})
}
