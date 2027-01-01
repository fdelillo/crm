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
	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3"
)

// T-007-B101: migration 00022 refuses to go down while a company has ledger facts, and keeps them.
func TestMigration00022_DownRefusesLedgerData(t *testing.T) {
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
	c := fixture.NewCompany(t, pgtest.AppPool(t))
	t.Cleanup(func() {
		// The database is shared by the package: leave no ledger facts behind for the other rollbacks.
		super := pgtest.SuperuserPool(t)
		for _, query := range []string{
			`DELETE FROM app.party_openings WHERE tenant_id=$1`,
			`DELETE FROM app.ledger_entries WHERE tenant_id=$1`,
			`DELETE FROM app.party_ledgers WHERE tenant_id=$1`,
			`DELETE FROM app.operation_commands WHERE tenant_id=$1 AND operation_id IN (SELECT id FROM app.operations WHERE tenant_id=$1 AND owner='ledger')`,
			`DELETE FROM app.operation_voids WHERE tenant_id=$1 AND operation_id IN (SELECT id FROM app.operations WHERE tenant_id=$1 AND owner='ledger')`,
			`DELETE FROM app.operations WHERE tenant_id=$1 AND owner='ledger'`,
		} {
			if _, err := super.Exec(context.Background(), query, c.ID); err != nil {
				t.Error(err)
			}
		}
	})
	count := func() (n int) {
		asCompany(t, c, func(ctx context.Context, tx pgx.Tx) {
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.party_ledgers`).Scan(&n); err != nil {
				t.Fatal(err)
			}
		})
		return n
	}
	before := count()
	if before == 0 {
		t.Fatal("fixture seeded no ledger")
	}
	_, err = provider.DownTo(ctx, 21)
	if err == nil || !strings.Contains(err.Error(), "cannot roll back migration 00022") {
		t.Fatalf("down = %v; want the ledger guard", err)
	}
	if after := count(); after != before || !forced(t, "app.party_ledgers") || !forced(t, "app.operations") {
		t.Fatalf("rows %d want %d; RLS must stay forced", after, before)
	}
}
