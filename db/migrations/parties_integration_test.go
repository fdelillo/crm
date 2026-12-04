//go:build integration

package migrations_test

import (
	"context"
	"errors"
	"testing"

	"github.com/fdelillo/crm/internal/testsupport/fixture"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestPartiesSchemaAndTenantPrivileges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	company := fixture.NewCompany(t, pgtest.AppPool(t))
	tx, err := pgtest.AppPool(t).Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fixture.SetRole(ctx, tx, company.Role); err != nil {
		t.Fatal(err)
	}

	var partyID uuid.UUID
	err = tx.QueryRow(ctx, `INSERT INTO app.parties (tenant_id, name, search_name, kind)
		VALUES ($1, 'Fixture', 'fixture', 'person') RETURNING id`, company.ID).Scan(&partyID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO app.party_roles (tenant_id, party_id, role)
		VALUES ($1, $2, 'customer')`, company.ID, partyID); err != nil {
		t.Fatal(err)
	}
	var phoneID uuid.UUID
	var matchKey string
	err = tx.QueryRow(ctx, `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number)
		VALUES ($1, $2, 1, '011 15 4567-8901', '0111545678901') RETURNING id, match_key`, company.ID, partyID).Scan(&phoneID, &matchKey)
	if err != nil || matchKey != "45678901" {
		t.Fatalf("insert exact phone: match_key=%q err=%v, want 45678901", matchKey, err)
	}
	for i, number := range []string{"+12125550199", "+442025550199"} {
		var got string
		err := tx.QueryRow(ctx, `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number)
			VALUES ($1, $2, $3, $4, $4) RETURNING match_key`, company.ID, partyID, 2+i, number).Scan(&got)
		if err != nil || got != "25550199" {
			t.Errorf("insert %q: match_key=%q err=%v, want 25550199", number, got, err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM app.parties WHERE id = $1`, partyID); sqlState(err) != "42501" {
		t.Errorf("DELETE app.parties error = %v, want SQLSTATE 42501", err)
	}
	_ = tx.Rollback(ctx)
	tx, err = pgtest.AppPool(t).Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fixture.SetRole(ctx, tx, company.Role); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM app.party_roles WHERE tenant_id = $1 AND party_id = $2`, company.ID, partyID); sqlState(err) != "42501" {
		t.Errorf("DELETE app.party_roles error = %v, want SQLSTATE 42501", err)
	}
	_ = tx.Rollback(ctx)
	tx, err = pgtest.AppPool(t).Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fixture.SetRole(ctx, tx, company.Role); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM app.party_phones WHERE id = $1`, phoneID); err != nil {
		t.Errorf("DELETE own party phone: %v, want allowed", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE app.party_phones SET number = number WHERE id = $1`, partyID); sqlState(err) != "42501" {
		t.Errorf("UPDATE app.party_phones error = %v, want SQLSTATE 42501", err)
	}
}

// T-003-B101 (INV-4): tenant updates are limited to the exact mutable columns; role identity stays immutable.
func TestPartyUpdateColumnPrivilegesAreExact(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	want := map[string]map[string]bool{
		"parties": {
			"name": true, "search_name": true, "kind": true, "tax_id": true, "email": true,
			"email_search": true, "address": true, "notes": true, "archived_at": true, "updated_at": true,
		},
		"party_roles": {
			"removed_at": true, "reference_pay_cents": true, "reference_pay_currency": true,
			"reference_pay_period": true, "updated_at": true,
		},
		"party_phones": {},
	}
	pool := pgtest.OwnerPool(t)
	for table, mutable := range want {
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
		if err := rows.Err(); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		rows.Close()
		for column := range mutable {
			if !seen[column] {
				t.Errorf("app.%s.%s is not a column", table, column)
			}
		}
	}
}

// T-003-B101 (INV-4): neither FK component of the future party-role target key may be updated.
func TestPartyRoleTargetKeyColumnsAreImmutable(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	company := fixture.NewCompany(t, pgtest.AppPool(t))
	tx, err := pgtest.AppPool(t).Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fixture.SetRole(ctx, tx, company.Role); err != nil {
		t.Fatal(err)
	}
	roleID := company.Rows["party_roles"]
	expectSQLState(t, tx, "42501", `UPDATE app.party_roles SET party_id = party_id WHERE id = $1`, roleID)
	expectSQLState(t, tx, "42501", `UPDATE app.party_roles SET role = role WHERE id = $1`, roleID)
}

func TestPartyPhoneMatchKeyAllowsNonUniqueSuffixes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	company := fixture.NewCompany(t, pgtest.AppPool(t))
	tx, err := pgtest.AppPool(t).Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fixture.SetRole(ctx, tx, company.Role); err != nil {
		t.Fatal(err)
	}
	id := company.Rows["parties"]
	for i, number := range []string{"+12125550199", "+442025550199"} {
		var key string
		err := tx.QueryRow(ctx, `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number)
			VALUES ($1, $2, $3, $4, $4) RETURNING match_key`, company.ID, id, i+2, number).Scan(&key)
		if err != nil || key != "25550199" {
			t.Fatalf("phone %q: key=%q err=%v", number, key, err)
		}
	}
}

// T-003-B101 (INV-4, INV-5, INV-8, INV-12): database constraints defend the stored shape and immutable keys.
func TestPartyConstraints(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	company := fixture.NewCompany(t, pgtest.AppPool(t))
	tx, err := pgtest.AppPool(t).Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fixture.SetRole(ctx, tx, company.Role); err != nil {
		t.Fatal(err)
	}
	partyID := company.Rows["parties"]
	expectSQLState(t, tx, "23514", `INSERT INTO app.parties (tenant_id, name, search_name, kind, tax_id)
		VALUES ($1, 'bad tax id', 'bad tax id', 'person', '123456')`, company.ID)
	expectSQLState(t, tx, "23514", `INSERT INTO app.parties (tenant_id, name, search_name, kind, email)
		VALUES ($1, 'email pair', 'email pair', 'person', 'user@example.test')`, company.ID)
	expectSQLState(t, tx, "23514", `INSERT INTO app.party_roles (tenant_id, party_id, role)
		VALUES ($1, $2, 'owner')`, company.ID, partyID)
	expectSQLState(t, tx, "23514", `INSERT INTO app.party_roles (tenant_id, party_id, role, reference_pay_cents)
		VALUES ($1, $2, 'employee', 100)`, company.ID, partyID)
	expectSQLState(t, tx, "23514", `INSERT INTO app.party_roles (tenant_id, party_id, role, reference_pay_cents, reference_pay_currency, reference_pay_period)
		VALUES ($1, $2, 'customer', 100, 'ARS', 'day')`, company.ID, partyID)
	if _, err := tx.Exec(ctx, `INSERT INTO app.party_roles (tenant_id, party_id, role) VALUES ($1, $2, 'customer')`, company.ID, partyID); err != nil {
		t.Fatal(err)
	}
	expectSQLState(t, tx, "23514", `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number)
		VALUES ($1, $2, 2, 'invalid', '12a45678')`, company.ID, partyID)
	expectSQLState(t, tx, "23505", `INSERT INTO app.party_roles (tenant_id, party_id, role)
		VALUES ($1, $2, 'customer')`, company.ID, partyID)
	expectSQLState(t, tx, "23503", `INSERT INTO app.party_roles (tenant_id, party_id, role)
		VALUES ($1, $2, 'supplier')`, company.ID, uuid.New())
	var key string
	if err := tx.QueryRow(ctx, `INSERT INTO app.parties (tenant_id, name, search_name, kind, tax_id)
		VALUES ($1, 'CUIT', 'cuit', 'company', '20123456786') RETURNING document_key`, company.ID).Scan(&key); err != nil || key != "12345678" {
		t.Fatalf("document_key = %q, err = %v, want 12345678", key, err)
	}
}

func expectSQLState(t *testing.T, tx pgx.Tx, want string, query string, args ...any) {
	t.Helper()
	ctx := context.Background()
	if _, err := tx.Exec(ctx, "SAVEPOINT expected_failure"); err != nil {
		t.Fatal(err)
	}
	_, err := tx.Exec(ctx, query, args...)
	if got := sqlState(err); got != want {
		t.Fatalf("SQLSTATE = %q (err %v), want %q", got, err, want)
	}
	if _, err := tx.Exec(ctx, "ROLLBACK TO SAVEPOINT expected_failure"); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "RELEASE SAVEPOINT expected_failure"); err != nil {
		t.Fatal(err)
	}
}

func sqlState(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}
