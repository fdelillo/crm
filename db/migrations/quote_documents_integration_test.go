//go:build integration

package migrations_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/fdelillo/crm/db/migrations"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/testsupport/fixture"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3"
)

// T-005-B502 (005/data-model §3.5, §3.6, §5, INV-5): documents and links are forced under RLS. A document is append-only; of a link only
// its retirement can be written, and nothing of both is ever deleted. crm_app has nothing.
func TestQuoteDocumentsSchemaAndTenantPrivileges(t *testing.T) {
	t.Parallel()
	pool := pgtest.OwnerPool(t)
	for _, table := range []string{"app.quote_documents", "app.quote_links"} {
		if !forced(t, table) {
			t.Errorf("%s: RLS is not enabled and forced", table)
		}
		if !queryBool(t, pool, `SELECT has_table_privilege('crm_tenant', $1, 'SELECT') AND has_table_privilege('crm_tenant', $1, 'INSERT')
			AND NOT has_table_privilege('crm_tenant', $1, 'DELETE') AND NOT has_table_privilege('crm_tenant', $1, 'TRUNCATE')
			AND NOT has_table_privilege('crm_tenant', $1, 'UPDATE')`, table) {
			t.Errorf("crm_tenant must read and insert %s, with no DELETE nor UPDATE of the whole row", table)
		}
		if queryBool(t, pool, `SELECT has_table_privilege('crm_app', $1, 'SELECT') OR has_table_privilege('crm_app', $1, 'INSERT')
			OR has_any_column_privilege('crm_app', $1, 'UPDATE') OR has_table_privilege('crm_app', $1, 'DELETE')`, table) {
			t.Errorf("crm_app has a privilege on %s", table)
		}
	}
	if queryBool(t, pool, `SELECT has_any_column_privilege('crm_tenant', 'app.quote_documents', 'UPDATE')`) {
		t.Error("a document can be updated")
	}
	var columns string
	if err := pool.QueryRow(context.Background(), `SELECT string_agg(attname, ',' ORDER BY attname) FROM pg_attribute
		WHERE attrelid = 'app.quote_links'::regclass AND attnum > 0 AND NOT attisdropped
		  AND has_column_privilege('crm_tenant', 'app.quote_links', attname, 'UPDATE')`).Scan(&columns); err != nil {
		t.Fatal(err)
	}
	if columns != "revocation_code,revocation_reason,revoked_at,revoked_by" {
		t.Errorf("columns of a link the company can update = %q, want only its retirement", columns)
	}
}

const insertQuoteDocument = `INSERT INTO app.quote_documents (tenant_id, quote_id, quote_revision, customer_id, currency, snapshot_version, snapshot, total_cents,
		total_currency, object_key, content_type, byte_size, page_count, content_digest, issued_on, valid_until, document_timezone, sent_at, sent_by)
	SELECT $1, $2, 1, $3, 'ARS', 1,
		'{"company":{},"customer":{},"project":{},"quote":{},"items":[],"totals":{},"payment_terms":[]}'::jsonb, 1000,
		'ARS', 'tenants/' || gen_random_uuid(), 'application/pdf', 10, 1, decode(repeat('00', 32), 'hex'), DATE '2027-01-02', DATE '2027-01-17', 'UTC', now(), $4`

// T-005-B501 (005/data-model §3.5, §3.6, §3.7, INV-5): the limits of a document, one document per quote and one link per document, a
// retirement that is all or nothing and says why when it is the one of an administrator, the document in the receipt of an emission,
// and no reference to another company.
func TestQuoteDocumentsConstraints(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, b := fixture.NewCompany(t, pgtest.AppPool(t)), fixture.NewCompany(t, pgtest.AppPool(t))
	tx := beginAs(t, a)
	link := a.Rows["quote_links"]
	var document, quoteOfDocument, customer, free, project uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT d.id, d.quote_id, d.customer_id FROM app.quote_documents d JOIN app.quote_links l ON l.document_id = d.id WHERE l.id = $1`,
		link).Scan(&document, &quoteOfDocument, &customer); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT id, project_id FROM app.quotes q WHERE NOT EXISTS (SELECT 1 FROM app.quote_documents d WHERE d.quote_id = q.id) ORDER BY id LIMIT 1`).Scan(&free, &project); err != nil {
		t.Fatal(err)
	}
	with := func(column, value string) string {
		return strings.Replace(strings.Replace(insertQuoteDocument, "INSERT INTO", "WITH d AS (INSERT INTO", 1)+" RETURNING id) SELECT 1", column, value, 1)
	}
	for name, c := range map[string]struct{ state, constraint, sql string }{
		"currency":          {"23514", "quote_documents_currency_chk", with("$3, 'ARS', 1,", "$3, 'EUR', 1,")},
		"snapshot version":  {"23514", "quote_documents_snapshot_version_chk", with("$3, 'ARS', 1,", "$3, 'ARS', 2,")},
		"snapshot sections": {"23514", "quote_documents_snapshot_chk", with(`"customer":{},`, "")},
		"total of zero":     {"23514", "quote_documents_total_chk", with("::jsonb, 1000,", "::jsonb, 0,")},
		"two currencies":    {"23514", "quote_documents_total_chk", with("'ARS', 'tenants/'", "'USD', 'tenants/'")},
		"another type":      {"23514", "quote_documents_content_type_chk", with("'application/pdf'", "'text/html'")},
		"past 15 MiB":       {"23514", "quote_documents_byte_size_chk", with("'application/pdf', 10,", "'application/pdf', 15728641,")},
		"past 100 pages":    {"23514", "quote_documents_page_count_chk", with("'application/pdf', 10, 1,", "'application/pdf', 10, 101,")},
		"short digest":      {"23514", "quote_documents_digest_chk", with("'00', 32", "'00', 31")},
		"ends before":       {"23514", "quote_documents_dates_chk", with("DATE '2027-01-17'", "DATE '2027-01-01'")},
		"no zone":           {"23514", "quote_documents_timezone_chk", with("'UTC'", "''")},
	} {
		t.Run(name, func(t *testing.T) {
			expectSQLState(t, tx, c.state, c.constraint, c.sql, a.ID, free, customer, a.UserID)
		})
	}
	expectSQLState(t, tx, "23505", "quote_documents_quote_key", insertQuoteDocument, a.ID, quoteOfDocument, customer, a.UserID)
	expectSQLState(t, tx, "42501", "", insertQuoteDocument, b.ID, b.Rows["quotes"], customer, b.UserID)
	expectSQLState(t, tx, "23503", "quote_documents_quote_fk", insertQuoteDocument, a.ID, b.Rows["quotes"], customer, a.UserID)
	expectSQLState(t, tx, "23503", "quote_documents_sent_by_fk", insertQuoteDocument, a.ID, free, customer, b.UserID)
	expectSQLState(t, tx, "23503", "quote_documents_customer_fk", insertQuoteDocument, a.ID, free, uuid.New(), a.UserID)

	insertLink := `INSERT INTO app.quote_links (tenant_id, document_id, key_version, created_by) VALUES ($1, $2, $3, $4)`
	expectSQLState(t, tx, "23505", "quote_links_document_key", insertLink, a.ID, document, "v1", a.UserID)
	expectSQLState(t, tx, "23503", "quote_links_document_fk", insertLink, a.ID, b.Rows["quote_documents"], "v1", a.UserID)
	expectSQLState(t, tx, "23514", "quote_links_key_version_chk", insertLink, a.ID, document, "v.1", a.UserID)
	expectSQLState(t, tx, "42501", "", `UPDATE app.quote_links SET key_version = 'v2' WHERE id = $1`, link)
	expectSQLState(t, tx, "42501", "", `UPDATE app.quote_documents SET total_cents = 1 WHERE id = $1`, document)
	expectSQLState(t, tx, "42501", "", `DELETE FROM app.quote_links WHERE id = $1`, link)
	retire := `UPDATE app.quote_links SET revoked_at = $2, revoked_by = $3, revocation_code = $4, revocation_reason = $5 WHERE id = $1`
	expectSQLState(t, tx, "23514", "quote_links_revocation_chk", retire, link, nil, a.UserID, "discarded", nil)
	expectSQLState(t, tx, "23514", "quote_links_revocation_chk", retire, link, "2027-01-02T10:00:00Z", a.UserID, "admin", nil)
	expectSQLState(t, tx, "23514", "quote_links_revocation_chk", retire, link, "2027-01-02T10:00:00Z", a.UserID, "discarded", "No va")
	expectSQLState(t, tx, "23514", "quote_links_revocation_code_chk", retire, link, "2027-01-02T10:00:00Z", a.UserID, "expired", nil)
	expectSQLState(t, tx, "23503", "quote_links_revoked_by_fk", retire, link, "2027-01-02T10:00:00Z", b.UserID, "discarded", nil)
	if _, err := tx.Exec(ctx, retire, link, "2027-01-02T10:00:00Z", a.UserID, "currency_change", nil); err != nil {
		t.Fatalf("a valid retirement was refused: %v", err)
	}

	receipt := `INSERT INTO app.quote_commands (tenant_id, request_id, actor_user_id, command_kind, quote_id, project_id, fingerprint_version, fingerprint,
			result_quote_revision, result_project_revision, result_status, document_id)
		SELECT $1, gen_random_uuid(), $2, $3, q.id, q.project_id, 1, decode(repeat('00', 32), 'hex'), 2, 1, 'sent', $5 FROM app.quotes q WHERE q.id = $4`
	expectSQLState(t, tx, "23514", "quote_commands_document_chk", receipt, a.ID, a.UserID, "send", quoteOfDocument, nil)
	expectSQLState(t, tx, "23514", "quote_commands_document_chk", receipt, a.ID, a.UserID, "discard", quoteOfDocument, document)
	expectSQLState(t, tx, "23503", "quote_commands_document_fk", receipt, a.ID, a.UserID, "send", free, document)
	if _, err := tx.Exec(ctx, receipt, a.ID, a.UserID, "send", quoteOfDocument, document); err != nil {
		t.Fatalf("the receipt of an emission was refused: %v", err)
	}
}

// T-005-B502 (005/data-model §8): migration 00025 on a database already migrated to the version before it keeps every quote, receipt and
// event as they were and adds the empty documents and links; a quote that existed before can be emitted afterwards. Down removes what it
// added. It is sequential on purpose: it moves the whole database down and back.
func TestMigration00025_OnAMigratedDatabase(t *testing.T) {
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
	t.Cleanup(func() { deleteEmissions(t, c.ID) })
	quotesOf := func() string {
		var s string
		asCompany(t, c, func(ctx context.Context, tx pgx.Tx) {
			for _, table := range []string{"quotes", "quote_commands", "quote_events"} {
				s += strings.Join(readRows(t, ctx, tx, `SELECT (to_jsonb(r) - 'document_id')::text FROM app.`+table+` r ORDER BY id`), "\n") + "|"
			}
		})
		return s
	}
	if _, err := provider.DownTo(ctx, 24); err != nil {
		t.Fatalf("down to the version before 00025: %v", err)
	}
	if tableExists(t, "app.quote_documents") || tableExists(t, "app.quote_links") {
		t.Fatal("the documents exist before version 00025")
	}
	before := quotesOf()
	results, err := provider.UpTo(ctx, 25)
	if err != nil {
		t.Fatalf("up to 00025: %v", err)
	}
	if len(results) != 1 || !strings.HasSuffix(results[0].Source.Path, "00025_quote_documents_and_links.sql") {
		t.Fatalf("applied %v, want only 00025", results)
	}
	if after := quotesOf(); after != before {
		t.Fatalf("the quotes changed with the migration:\n%s\nwant\n%s", after, before)
	}
	if !forced(t, "app.quote_documents") || !forced(t, "app.quote_links") {
		t.Error("RLS is not enabled and forced after the migration")
	}
	asCompany(t, c, func(ctx context.Context, tx pgx.Tx) {
		var customer uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT p.customer_id FROM app.projects p JOIN app.quotes q ON q.project_id = p.id WHERE q.id = $1`, c.Rows["quotes"]).Scan(&customer); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, insertQuoteDocument, c.ID, c.Rows["quotes"], customer, c.UserID); err != nil {
			t.Fatalf("a document for a quote that existed before the migration: %v", err)
		}
	})
}

// deleteEmissions takes back, as nobody can outside of a test, what stops migration 00025 from going down: the database is shared by the
// package and other tests move it below that version.
func deleteEmissions(t *testing.T, tenantID uuid.UUID) {
	t.Helper()
	super := pgtest.SuperuserPool(t)
	for _, query := range []string{
		`DELETE FROM app.quote_commands WHERE tenant_id = $1 AND command_kind = 'send'`,
		`DELETE FROM app.quote_links WHERE tenant_id = $1`,
		`DELETE FROM app.quote_documents WHERE tenant_id = $1`,
	} {
		if _, err := super.Exec(context.Background(), query, tenantID); err != nil {
			t.Error(err)
		}
	}
}

// T-005-B502 (005/data-model §8, INV-5): migration 00025 refuses to go down while any company has an emission, the same as 00022 and
// 00023: the document, its link and its receipt are commercial evidence, and without the document of its receipt the migration could not
// go up again. The refusal loses nothing and leaves RLS forced, and the quote is still answered, downloaded and replayed. It is sequential
// on purpose: it moves the whole database.
func TestMigration00025_DownRefusesEmissions(t *testing.T) {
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
	f := e2e.New(t, pgtest.AppPool(t))
	admin := f.A.Users["admin"].Principal
	t.Cleanup(func() { deleteEmissions(t, f.A.ID) })
	customer, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Migration guard emission", Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	work, err := f.Projects.Create(ctx, admin, project.NewProject{RequestID: uuid.New(), Name: "Migration guard", CustomerID: customer.ID, Currency: "ARS"}, project.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	draft, err := f.Quotes.Create(ctx, admin, quote.NewQuote{RequestID: uuid.New(), ProjectID: work.ID, Title: "Migration guard"}, quote.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Quotes.Replace(ctx, admin, draft.Quote.ID, quote.Replacement{RequestID: uuid.New(), ExpectedRevision: 1, Title: "Migration guard", ValidityDays: 15,
		VAT: quote.VAT{Kind: "none"}, Items: []quote.ItemInput{{Description: "Portón", Unit: quote.UnitUnit, Quantity: "1",
			UnitPrice: quote.Money{AmountCents: 1000, Currency: "ARS"}}}}, quote.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	send := quote.NewEmission{RequestID: uuid.New(), ExpectedRevision: 2, ExpectedProjectRevision: work.Revision}
	sent, err := f.Quotes.Send(ctx, admin, draft.Quote.ID, send, quote.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	everything := func() string {
		t.Helper()
		var s string
		if err := pgtest.SuperuserPool(t).QueryRow(ctx, `SELECT concat_ws('|',
			(SELECT string_agg(to_jsonb(d)::text, ',' ORDER BY d.id) FROM app.quote_documents d),
			(SELECT string_agg(to_jsonb(l)::text, ',' ORDER BY l.id) FROM app.quote_links l),
			(SELECT string_agg(to_jsonb(c)::text, ',' ORDER BY c.id) FROM app.quote_commands c),
			(SELECT string_agg(to_jsonb(q)::text, ',' ORDER BY q.id) FROM app.quotes q))`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	before := everything()
	if !strings.Contains(before, sent.Quote.Document.ID.String()) || !strings.Contains(before, send.RequestID.String()) {
		t.Fatal("the emission is not stored")
	}
	if _, err := provider.DownTo(ctx, 24); err == nil || !strings.Contains(err.Error(), "cannot roll back migration 00025 while emitted quotes exist") {
		t.Fatalf("down with an emission = %v; want the guard", err)
	}
	if version, err := provider.GetDBVersion(ctx); err != nil || version < 25 {
		t.Fatalf("version after the refusal = %d, %v", version, err)
	}
	if after := everything(); after != before {
		t.Fatalf("the refusal lost something:\n%s\nwant\n%s", after, before)
	}
	for _, table := range []string{"app.quote_documents", "app.quote_links", "app.quote_commands"} {
		if !forced(t, table) {
			t.Errorf("%s: RLS is not enabled and forced after the refusal", table)
		}
	}
	replay, err := f.Quotes.Send(ctx, admin, draft.Quote.ID, send, quote.RequestMeta{})
	if err != nil || *replay.Receipt.DocumentID != sent.Quote.Document.ID {
		t.Fatalf("replay after the refusal = %+v, %v", replay.Receipt, err)
	}
	pdf, err := f.Quotes.DownloadPDF(ctx, admin, draft.Quote.ID)
	if err != nil {
		t.Fatalf("download after the refusal: %v", err)
	}
	_ = pdf.Body.Close()

	// Without emissions it goes down and up again.
	deleteEmissions(t, f.A.ID)
	if _, err := provider.DownTo(ctx, 24); err != nil {
		t.Fatalf("down without emissions: %v", err)
	}
	if !forced(t, "app.quote_commands") {
		t.Error("RLS of the receipts is not forced after going down")
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}
