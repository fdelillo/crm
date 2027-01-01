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

const insertProjectNote = `INSERT INTO app.project_notes (tenant_id, project_id, author_user_id, body, request_id, request_hash)
	VALUES ($1, $2, $3, $4, $5, $6)`

// T-004-B301 (004/US-6.1, FR-006, INV-5, INV-16): the notes are append-only for the company role, their shape is defended by the
// database, a request id names one note per company and the author must be a user of the company.
func TestProjectNotesAreAppendOnlyAndWellFormed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	tx := beginAs(t, c)
	refs := newProjectRefs(t, tx, c)
	var projectID uuid.UUID
	if err := tx.QueryRow(ctx, insertProject+` RETURNING id`, c.ID, 100, refs.partyID, refs.stageID, uuid.New(), refs.userID).Scan(&projectID); err != nil {
		t.Fatal(err)
	}
	hash := strings.Repeat("a", 64)
	requestID := uuid.New()
	if _, err := tx.Exec(ctx, insertProjectNote, c.ID, projectID, refs.userID, "Medir el vano de nuevo", requestID, hash); err != nil {
		t.Fatalf("insert note: %v", err)
	}
	if _, err := tx.Exec(ctx, insertProjectNote, c.ID, projectID, refs.userID, strings.Repeat("ñ", 2000), uuid.New(), hash); err != nil {
		t.Fatalf("a note of 2000 characters: %v", err)
	}
	for _, tc := range []struct {
		name, constraint, code string
		args                   []any
	}{
		{"empty body", "project_notes_body_chk", "23514", []any{c.ID, projectID, refs.userID, "", uuid.New(), hash}},
		{"body over the limit", "project_notes_body_chk", "23514", []any{c.ID, projectID, refs.userID, strings.Repeat("ñ", 2001), uuid.New(), hash}},
		{"short request hash", "project_notes_request_hash_chk", "23514", []any{c.ID, projectID, refs.userID, "x", uuid.New(), "abc"}},
		{"request id already used in the company", "project_notes_request_key", "23505", []any{c.ID, projectID, refs.userID, "otra", requestID, hash}},
		{"project of nobody", "project_notes_project_fk", "23503", []any{c.ID, uuid.New(), refs.userID, "x", uuid.New(), hash}},
		{"author of nobody", "project_notes_author_fk", "23503", []any{c.ID, projectID, uuid.New(), "x", uuid.New(), hash}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expectSQLState(t, tx, tc.code, tc.constraint, insertProjectNote, tc.args...)
		})
	}
	for _, statement := range []string{
		`UPDATE app.project_notes SET body = 'x' WHERE project_id = $1`,
		`DELETE FROM app.project_notes WHERE project_id = $1`,
	} {
		expectSQLState(t, tx, "42501", "", statement, projectID)
	}
}

// T-004-B301 (004/INV-1, 001/INV-07): a company never reads or writes the notes of another one, and an author of another company
// is refused by the composite key.
func TestProjectNotesAreIsolatedPerCompany(t *testing.T) {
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
	hash := strings.Repeat("b", 64)
	if _, err := setupB.Exec(ctx, insertProjectNote, b.ID, projectB, refsB.userID, "nota de B", uuid.New(), hash); err != nil {
		t.Fatal(err)
	}
	if err := setupB.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx := beginAs(t, a)
	refsA := newProjectRefs(t, tx, a)
	var projectA uuid.UUID
	if err := tx.QueryRow(ctx, insertProject+` RETURNING id`, a.ID, 100, refsA.partyID, refsA.stageID, uuid.New(), refsA.userID).Scan(&projectA); err != nil {
		t.Fatal(err)
	}
	var visible int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.project_notes WHERE project_id = $1`, projectB).Scan(&visible); err != nil || visible != 0 {
		t.Errorf("A sees %d notes of B's project (err %v), want 0", visible, err)
	}
	expectSQLState(t, tx, "42501", "", insertProjectNote, b.ID, projectB, refsB.userID, "intruso", uuid.New(), hash)
	expectSQLState(t, tx, "23503", "project_notes_project_fk", insertProjectNote, a.ID, projectB, a.UserID, "intruso", uuid.New(), hash)
	expectSQLState(t, tx, "23503", "project_notes_author_fk", insertProjectNote, a.ID, projectA, refsB.userID, "intruso", uuid.New(), hash)
}
