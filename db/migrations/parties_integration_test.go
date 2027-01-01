//go:build integration

package migrations_test

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/testsupport/fixture"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// T-003-B101 (003/INV-3, 003/INV-4, 003/INV-12): company roles retain and manage only their party data.
func TestPartiesSchemaAndTenantPrivileges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	company := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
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
	if _, err := tx.Exec(ctx, `UPDATE app.party_phones SET number = number WHERE id = $1`, phoneID); sqlState(err) != "42501" {
		t.Errorf("UPDATE app.party_phones error = %v, want SQLSTATE 42501", err)
	}
}

// T-003-B101 (003/INV-4): tenant updates are limited to the exact mutable columns; role identity stays immutable.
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

// T-003-B101 (003/INV-4): neither FK component of the future party-role target key may be updated.
func TestPartyRoleTargetKeyColumnsAreImmutable(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	company := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	tx, err := pgtest.AppPool(t).Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fixture.SetRole(ctx, tx, company.Role); err != nil {
		t.Fatal(err)
	}
	roleID := company.Rows["party_roles"]
	expectSQLState(t, tx, "42501", "", `UPDATE app.party_roles SET party_id = party_id WHERE id = $1`, roleID)
	expectSQLState(t, tx, "42501", "", `UPDATE app.party_roles SET role = role WHERE id = $1`, roleID)
}

// T-003-B101 (003/INV-4, 003/INV-5, 003/INV-8, 003/INV-12): database constraints defend the stored shape and immutable keys.
func TestPartyConstraints(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	company := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	partyID := company.Rows["parties"]
	otherTenantPartyID := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t)).Rows["parties"]
	var otherPartyID uuid.UUID
	fixtureTx, err := pgtest.AppPool(t).Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := fixture.SetRole(ctx, fixtureTx, company.Role); err != nil {
		t.Fatal(err)
	}
	if err := fixtureTx.QueryRow(ctx, `INSERT INTO app.parties (tenant_id, name, search_name, kind) VALUES ($1, 'Second fixture party', 'second fixture party', 'person') RETURNING id`, company.ID).Scan(&otherPartyID); err != nil {
		t.Fatal(err)
	}
	if err := fixtureTx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, setup, sql, code, constraint string
	}{
		{name: "duplicate party role", setup: `INSERT INTO app.party_roles (tenant_id, party_id, role) VALUES ($1, $2, 'customer')`, sql: `INSERT INTO app.party_roles (tenant_id, party_id, role) VALUES ($1, $2, 'customer')`, code: "23505", constraint: "party_roles_party_role_key"},
		{name: "duplicate role on different party", setup: `INSERT INTO app.party_roles (tenant_id, party_id, role) VALUES ($1, $2, 'customer')`, sql: `INSERT INTO app.party_roles (tenant_id, party_id, role) VALUES ($1, $3, 'customer')`, code: "", constraint: ""},
		{name: "invalid role", sql: `INSERT INTO app.party_roles (tenant_id, party_id, role) VALUES ($1, $2, 'owner')`, code: "23514", constraint: "party_roles_role_chk"},
		{name: "invalid party kind", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind) VALUES ($1, 'Other kind', 'other kind', 'other')`, code: "23514", constraint: "parties_kind_chk"},
		{name: "invalid reference period", sql: `INSERT INTO app.party_roles (tenant_id, party_id, role, reference_pay_cents, reference_pay_currency, reference_pay_period) VALUES ($1, $2, 'employee', 1, 'ARS', 'year')`, code: "23514", constraint: "party_roles_reference_pay_period_chk"},
		{name: "invalid reference currency", sql: `INSERT INTO app.party_roles (tenant_id, party_id, role, reference_pay_cents, reference_pay_currency, reference_pay_period) VALUES ($1, $2, 'employee', 1, 'EUR', 'day')`, code: "23514", constraint: "party_roles_reference_pay_currency_chk"},
		{name: "reference cents without currency and period", sql: `INSERT INTO app.party_roles (tenant_id, party_id, role, reference_pay_cents) VALUES ($1, $2, 'employee', 1)`, code: "23514", constraint: "party_roles_reference_pay_complete_chk"},
		{name: "reference currency and cents without period", sql: `INSERT INTO app.party_roles (tenant_id, party_id, role, reference_pay_cents, reference_pay_currency) VALUES ($1, $2, 'employee', 1, 'ARS')`, code: "23514", constraint: "party_roles_reference_pay_complete_chk"},
		{name: "reference pay on customer", sql: `INSERT INTO app.party_roles (tenant_id, party_id, role, reference_pay_cents, reference_pay_currency, reference_pay_period) VALUES ($1, $2, 'customer', 1, 'ARS', 'day')`, code: "23514", constraint: "party_roles_reference_pay_employee_chk"},
		{name: "negative reference cents", sql: `INSERT INTO app.party_roles (tenant_id, party_id, role, reference_pay_cents, reference_pay_currency, reference_pay_period) VALUES ($1, $2, 'employee', -1, 'ARS', 'day')`, code: "23514", constraint: "party_roles_reference_pay_cents_chk"},
		{name: "reference cents above exact integer range", sql: `INSERT INTO app.party_roles (tenant_id, party_id, role, reference_pay_cents, reference_pay_currency, reference_pay_period) VALUES ($1, $2, 'employee', 9007199254740992, 'ARS', 'day')`, code: "23514", constraint: "party_roles_reference_pay_cents_chk"},
		{name: "maximum exact reference cents", sql: `INSERT INTO app.party_roles (tenant_id, party_id, role, reference_pay_cents, reference_pay_currency, reference_pay_period) VALUES ($1, $2, 'employee', 9007199254740991, 'ARS', 'day')`, code: "", constraint: ""},
		{name: "zero reference cents", sql: `INSERT INTO app.party_roles (tenant_id, party_id, role, reference_pay_cents, reference_pay_currency, reference_pay_period) VALUES ($1, $2, 'employee', 0, 'ARS', 'day')`, code: "", constraint: ""},
		{name: "tax id 6 digits", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind, tax_id) VALUES ($1, 'Tax 6', 'tax 6', 'person', '123456')`, code: "23514", constraint: "parties_tax_id_chk"},
		{name: "tax id 9 digits", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind, tax_id) VALUES ($1, 'Tax 9', 'tax 9', 'person', '123456789')`, code: "23514", constraint: "parties_tax_id_chk"},
		{name: "tax id 10 digits", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind, tax_id) VALUES ($1, 'Tax 10', 'tax 10', 'person', '1234567890')`, code: "23514", constraint: "parties_tax_id_chk"},
		{name: "tax id with symbols", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind, tax_id) VALUES ($1, 'Tax symbols', 'tax symbols', 'person', '20-12345678-6')`, code: "23514", constraint: "parties_tax_id_chk"},
		{name: "tax id 7 digits", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind, tax_id) VALUES ($1, 'Tax 7', 'tax 7', 'person', '1234567')`, code: "", constraint: ""},
		{name: "tax id 8 digits", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind, tax_id) VALUES ($1, 'Tax 8', 'tax 8', 'person', '12345678')`, code: "", constraint: ""},
		{name: "tax id 11 digits", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind, tax_id) VALUES ($1, 'Tax 11', 'tax 11', 'company', '20123456786')`, code: "", constraint: ""},
		{name: "document key DNI 7 digits", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind, tax_id) VALUES ($1, 'Document 7', 'document 7', 'person', '1234567') RETURNING document_key`, code: "", constraint: ""},
		{name: "document key DNI 8 digits", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind, tax_id) VALUES ($1, 'Document 8', 'document 8', 'person', '12345678') RETURNING document_key`, code: "", constraint: ""},
		{name: "document key from 20 CUIT", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind, tax_id) VALUES ($1, 'Document CUIT 20', 'document cuit 20', 'company', '20123456786') RETURNING document_key`, code: "", constraint: ""},
		{name: "document key from 30 CUIT", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind, tax_id) VALUES ($1, 'Document CUIT 30', 'document cuit 30', 'company', '30712345671') RETURNING document_key`, code: "", constraint: ""},
		{name: "invalid normalized number short", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '12345', '12345')`, code: "23514", constraint: "party_phones_normalized_number_chk"},
		{name: "invalid normalized number too long", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '1234567890123456', '1234567890123456')`, code: "23514", constraint: "party_phones_normalized_number_chk"},
		{name: "invalid normalized number letters", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '12a45678', '12a45678')`, code: "23514", constraint: "party_phones_normalized_number_chk"},
		{name: "invalid normalized number double plus", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '++123456', '++123456')`, code: "23514", constraint: "party_phones_normalized_number_chk"},
		{name: "invalid normalized number embedded plus", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '12+3456', '12+3456')`, code: "23514", constraint: "party_phones_normalized_number_chk"},
		{name: "valid normalized number 6 digits", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '123456', '123456')`, code: "", constraint: ""},
		{name: "valid normalized number with plus", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '+123456', '+123456')`, code: "", constraint: ""},
		{name: "valid normalized number 15 digits", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '123456789012345', '123456789012345')`, code: "", constraint: ""},
		{name: "valid normalized number with plus and 15 digits", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '+123456789012345', '+123456789012345')`, code: "", constraint: ""},
		{name: "match key 6 digits", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '123456', '123456') RETURNING match_key`, code: "", constraint: ""},
		{name: "match key 7 digits", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '+1234567', '+1234567') RETURNING match_key`, code: "", constraint: ""},
		{name: "match key 8 digits", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '12345678', '12345678') RETURNING match_key`, code: "", constraint: ""},
		{name: "match key 10 digits", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '1145678901', '1145678901') RETURNING match_key`, code: "", constraint: ""},
		{name: "match key international", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '+5491145678901', '+5491145678901') RETURNING match_key`, code: "", constraint: ""},
		{name: "duplicate exact phone form", setup: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '1145678901', '1145678901')`, sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 3, '1145678901', '1145678901')`, code: "23505", constraint: "party_phones_normalized_number_key"},
		{name: "exact phone form on other party", setup: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '1145678901', '1145678901')`, sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $3, 2, '1145678901', '1145678901')`, code: "", constraint: ""},
		{name: "distinct forms with same suffix", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '+12125550199', '+12125550199'), ($1, $2, 3, '+442025550199', '+442025550199')`, code: "", constraint: ""},
		{name: "alternate exact forms of same number", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '11 4567-8901', '1145678901'), ($1, $2, 3, '011 4567-8901', '01145678901')`, code: "", constraint: ""},
		{name: "national and international forms of same number", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '1145678901', '1145678901'), ($1, $2, 3, '+541145678901', '+541145678901')`, code: "", constraint: ""},
		{name: "repeated position", setup: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '1234567', '1234567')`, sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '7654321', '7654321')`, code: "23505", constraint: "party_phones_position_key"},
		{name: "position zero", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 0, '1234567', '1234567')`, code: "23514", constraint: "party_phones_position_chk"},
		{name: "position six", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 6, '1234567', '1234567')`, code: "23514", constraint: "party_phones_position_chk"},
		{name: "email without email_search", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind, email) VALUES ($1, 'Email pair', 'email pair', 'person', 'user@example.test')`, code: "23514", constraint: "parties_email_search_pair_chk"},
		{name: "email_search without email", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind, email_search) VALUES ($1, 'Email pair', 'email pair', 'person', 'user@example.test')`, code: "23514", constraint: "parties_email_search_pair_chk"},
		{name: "name over limit", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind) VALUES ($1, repeat('n', 121), 'name', 'person')`, code: "23514", constraint: "parties_name_chk"},
		{name: "address over limit", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind, address) VALUES ($1, 'Address', 'address', 'person', repeat('a', 301))`, code: "23514", constraint: "parties_address_chk"},
		{name: "notes over limit", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind, notes) VALUES ($1, 'Notes', 'notes', 'person', repeat('n', 2001))`, code: "23514", constraint: "parties_notes_chk"},
		{name: "number over limit", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, repeat('1', 31), '123456')`, code: "23514", constraint: "party_phones_number_chk"},
		{name: "label over limit", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, label, normalized_number) VALUES ($1, $2, 2, '123456', repeat('l', 31), '123456')`, code: "23514", constraint: "party_phones_label_chk"},
		{name: "email below minimum", sql: `INSERT INTO app.parties (tenant_id, name, search_name, kind, email, email_search) VALUES ($1, 'Email', 'email', 'person', 'ab', 'ab')`, code: "23514", constraint: "parties_email_chk"},
		{name: "party role foreign key", sql: `INSERT INTO app.party_roles (tenant_id, party_id, role) VALUES ($1, $4, 'supplier')`, code: "23503", constraint: "party_roles_party_fk"},
		{name: "party phone foreign key", sql: `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $4, 2, '123456', '123456')`, code: "23503", constraint: "party_phones_party_fk"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := pgtest.AppPool(t).Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(ctx) }()
			if err := fixture.SetRole(ctx, tx, company.Role); err != nil {
				t.Fatal(err)
			}
			args := []any{company.ID, partyID, otherPartyID, otherTenantPartyID}
			for _, setup := range strings.Split(tc.setup, "\n") {
				if strings.TrimSpace(setup) == "" {
					continue
				}
				if _, err := tx.Exec(ctx, setup, sqlArgs(setup, args)...); err != nil {
					t.Fatalf("setup %q: %v", setup, err)
				}
			}
			sql := tc.sql
			switch tc.name {
			case "party role foreign key", "party phone foreign key":
				sql = strings.ReplaceAll(sql, "$4", "$2")
				args = []any{company.ID, otherTenantPartyID}
			case "duplicate role on different party", "exact phone form on other party":
				sql = strings.ReplaceAll(sql, "$3", "$2")
				args = []any{company.ID, otherPartyID}
			}
			if tc.code == "" {
				if strings.Contains(tc.sql, "RETURNING") {
					var got string
					err := tx.QueryRow(ctx, sql, sqlArgs(sql, args)...).Scan(&got)
					want := map[string]string{
						"document key DNI 7 digits": "01234567", "document key DNI 8 digits": "12345678",
						"document key from 20 CUIT": "12345678", "document key from 30 CUIT": "71234567",
						"match key 6 digits": "123456", "match key 7 digits": "1234567", "match key 8 digits": "12345678",
						"match key 10 digits": "45678901", "match key international": "45678901",
					}[tc.name]
					if err != nil || got != want {
						t.Errorf("generated key=%q err=%v, want %q", got, err, want)
					}
				} else if _, err := tx.Exec(ctx, sql, sqlArgs(sql, args)...); err != nil {
					t.Errorf("%s: %v, want success", tc.sql, err)
				}
				return
			}
			expectSQLState(t, tx, tc.code, tc.constraint, sql, sqlArgs(sql, args)...)
		})
	}
}

func sqlArgs(sql string, args []any) []any {
	var max int
	for _, match := range regexp.MustCompile(`\$(\d+)`).FindAllStringSubmatch(sql, -1) {
		var n int
		_, _ = fmt.Sscanf(match[1], "%d", &n)
		if n > max {
			max = n
		}
	}
	return args[:max]
}

// T-003-B101 (003/INV-3, 001/INV-07): WITH CHECK rejects both a forged tenant and a cross-tenant composite FK.
func TestPartyTenantIsolationWithCheck(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	companyA := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	companyB := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	for _, tc := range []struct {
		name, table string
	}{
		{name: "party role", table: "party_roles"},
		{name: "party phone", table: "party_phones"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := pgtest.AppPool(t).Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(ctx) }()
			if err := fixture.SetRole(ctx, tx, companyA.Role); err != nil {
				t.Fatal(err)
			}
			var statement string
			if tc.table == "party_roles" {
				statement = `INSERT INTO app.party_roles (tenant_id, party_id, role) VALUES ($1, $2, 'supplier')`
			} else {
				statement = `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number) VALUES ($1, $2, 2, '123456', '123456')`
			}
			expectSQLState(t, tx, "42501", "", statement, companyB.ID, companyB.Rows["parties"])
			expectSQLState(t, tx, "23503", tc.table+"_party_fk", statement, companyA.ID, companyB.Rows["parties"])
		})
	}
}

// T-003-B101 (003/INV-4, 003/INV-12): named constraints and indexes are part of the SQL error contract.
func TestPartyTablesNamedConstraintsAndIndexesExist(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := pgtest.OwnerPool(t)
	want := []string{
		"parties.parties_pkey",
		"parties.parties_tenant_fk",
		"parties.parties_email_search_pair_chk",
		"parties.parties_email_chk",
		"parties.parties_kind_chk",
		"parties.parties_name_chk",
		"parties.parties_tax_id_chk",
		"party_phones.party_phones_normalized_number_key",
		"party_phones.party_phones_normalized_number_chk",
		"party_phones.party_phones_position_key",
		"party_phones.party_phones_position_chk",
		"party_roles.party_roles_party_role_key",
		"party_roles.party_roles_pkey",
		"party_roles.party_roles_party_fk",
		"party_roles.party_roles_tenant_fk",
		"party_roles.party_roles_reference_pay_complete_chk",
		"party_roles.party_roles_reference_pay_cents_chk",
		"party_roles.party_roles_reference_pay_currency_chk",
		"party_roles.party_roles_reference_pay_employee_chk",
		"party_roles.party_roles_reference_pay_period_chk",
		"party_roles.party_roles_role_chk",
		"party_phones.party_phones_pkey",
		"party_phones.party_phones_party_fk",
		"party_phones.party_phones_tenant_fk",
	}
	want = append(want, "parties.parties_address_chk", "parties.parties_email_search_chk", "parties.parties_notes_chk", "parties.parties_search_name_chk", "parties.parties_tenant_id_id_key", "party_roles.party_roles_tenant_id_id_key", "party_phones.party_phones_number_chk", "party_phones.party_phones_label_chk")
	want = append(want, "parties.parties_email_idx", "parties.parties_document_key_idx", "parties.parties_search_name_idx", "party_roles.party_roles_active_role_idx", "party_phones.party_phones_match_key_idx")
	slices.Sort(want)
	var constraintNames []string
	for _, qualified := range want {
		if strings.Contains(qualified, "_idx") {
			continue
		}
		parts := strings.Split(qualified, ".")
		constraintNames = append(constraintNames, parts[len(parts)-1])
	}
	indexes := []string{
		"parties_search_name_idx", "parties_email_idx", "parties_document_key_idx",
		"party_roles_active_role_idx", "party_phones_match_key_idx",
	}
	rows, err := pool.Query(ctx, `
		SELECT conrelid::regclass::text || '.' || conname FROM pg_constraint
		WHERE connamespace = 'app'::regnamespace AND conname = ANY($2)
		UNION
		SELECT tablename || '.' || indexname FROM pg_indexes WHERE schemaname = 'app' AND indexname = ANY($1)`, indexes, constraintNames)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		got = append(got, strings.TrimPrefix(name, "app."))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("named constraints and indexes\n got %v\nwant %v", got, want)
	}

	defs := map[string][]string{
		"parties_search_name_idx":     {"(tenant_id, search_name, id)"},
		"parties_email_idx":           {"(tenant_id, email)", "WHERE (email IS NOT NULL)"},
		"parties_document_key_idx":    {"(tenant_id, document_key)", "WHERE (document_key IS NOT NULL)"},
		"party_roles_active_role_idx": {"(tenant_id, role, party_id)", "WHERE (removed_at IS NULL)"},
		"party_phones_match_key_idx":  {"(tenant_id, match_key)"},
	}
	for name, parts := range defs {
		var def string
		if err := pool.QueryRow(ctx, `SELECT indexdef FROM pg_indexes WHERE schemaname = 'app' AND indexname = $1`, name).Scan(&def); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for _, part := range parts {
			if !strings.Contains(def, part) {
				t.Errorf("%s = %s, want to contain %s", name, def, part)
			}
		}
	}
}

func expectSQLState(t *testing.T, tx pgx.Tx, want, constraint string, query string, args ...any) {
	t.Helper()
	ctx := context.Background()
	if _, err := tx.Exec(ctx, "SAVEPOINT expected_failure"); err != nil {
		t.Fatal(err)
	}
	_, err := tx.Exec(ctx, query, args...)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("error = %v, want SQLSTATE %q constraint %q", err, want, constraint)
	}
	if pgErr.Code != want || pgErr.ConstraintName != constraint {
		t.Fatalf("SQLSTATE = %q constraint = %q (err %v), want %q %q", pgErr.Code, pgErr.ConstraintName, err, want, constraint)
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
