//go:build integration

package migrations_test

import (
	"context"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/testsupport/fixture"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
)

// T-004-B202 (004/FR-016, INV-5, INV-16): the currency history is append-only for the company role, its shape is
// defended by the database and two changes never share a project revision.
func TestProjectCurrencyChangesAreAppendOnlyAndWellFormed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	tx := beginAs(t, c)
	refs := newProjectRefs(t, tx, c)
	var projectID uuid.UUID
	if err := tx.QueryRow(ctx, insertProject+` RETURNING id`, c.ID, 100, refs.partyID, refs.stageID, uuid.New(), refs.userID).Scan(&projectID); err != nil {
		t.Fatal(err)
	}
	const insert = `INSERT INTO app.project_currency_changes (tenant_id, project_id, from_currency, to_currency, project_revision, actor_user_id, reason)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
	if _, err := tx.Exec(ctx, insert, c.ID, projectID, "ARS", "USD", 2, refs.userID, "Se acordó cobrar en dólares"); err != nil {
		t.Fatalf("insert currency change: %v", err)
	}
	for _, tc := range []struct {
		name, constraint string
		args             []any
	}{
		{"same currency", "project_currency_changes_distinct_chk", []any{c.ID, projectID, "ARS", "ARS", 3, refs.userID, "motivo"}},
		{"currency outside the list", "project_currency_changes_to_chk", []any{c.ID, projectID, "ARS", "EUR", 3, refs.userID, "motivo"}},
		{"empty reason", "project_currency_changes_reason_chk", []any{c.ID, projectID, "ARS", "USD", 3, refs.userID, ""}},
		{"reason over limit", "project_currency_changes_reason_chk", []any{c.ID, projectID, "ARS", "USD", 3, refs.userID, strings.Repeat("a", 2001)}},
		{"revision out of range", "project_currency_changes_revision_chk", []any{c.ID, projectID, "ARS", "USD", 0, refs.userID, "motivo"}},
		{"revision already used by another change", "project_currency_changes_project_revision_key", []any{c.ID, projectID, "USD", "ARS", 2, refs.userID, "motivo"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code := "23514"
			if tc.constraint == "project_currency_changes_project_revision_key" {
				code = "23505"
			}
			expectSQLState(t, tx, code, tc.constraint, insert, tc.args...)
		})
	}
	for _, statement := range []string{
		`UPDATE app.project_currency_changes SET reason = 'x' WHERE project_id = $1`,
		`DELETE FROM app.project_currency_changes WHERE project_id = $1`,
	} {
		expectSQLState(t, tx, "42501", "", statement, projectID)
	}
	expectSQLState(t, tx, "23503", "project_currency_changes_project_fk", insert, c.ID, uuid.New(), "ARS", "USD", 9, refs.userID, "motivo")
}

// T-004-B202 (004/INV-1, 001/INV-07): a company never reads or writes the currency history of another one.
func TestProjectCurrencyChangesAreIsolatedPerCompany(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	b := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	setupB := beginAs(t, b)
	refsB := newProjectRefs(t, setupB, b)
	var projectB uuid.UUID
	if err := setupB.QueryRow(ctx, insertProject+` RETURNING id`, b.ID, 100, refsB.partyID, refsB.stageID, uuid.New(), refsB.userID).Scan(&projectB); err != nil {
		t.Fatal(err)
	}
	if _, err := setupB.Exec(ctx, `INSERT INTO app.project_currency_changes (tenant_id, project_id, from_currency, to_currency, project_revision, actor_user_id, reason)
		VALUES ($1, $2, 'ARS', 'USD', 2, $3, 'motivo')`, b.ID, projectB, refsB.userID); err != nil {
		t.Fatal(err)
	}
	if err := setupB.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx := beginAs(t, a)
	var visible int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.project_currency_changes WHERE project_id = $1`, projectB).Scan(&visible); err != nil || visible != 0 {
		t.Errorf("A sees %d currency changes of B's project (err %v), want 0", visible, err)
	}
	expectSQLState(t, tx, "42501", "", `INSERT INTO app.project_currency_changes (tenant_id, project_id, from_currency, to_currency, project_revision, actor_user_id, reason)
		VALUES ($1, $2, 'ARS', 'USD', 3, $3, 'motivo')`, b.ID, projectB, refsB.userID)
	expectSQLState(t, tx, "23503", "project_currency_changes_project_fk", `INSERT INTO app.project_currency_changes (tenant_id, project_id, from_currency, to_currency, project_revision, actor_user_id, reason)
		VALUES ($1, $2, 'ARS', 'USD', 3, $3, 'motivo')`, a.ID, projectB, a.UserID)
}
