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

const insertProjectAttachment = `INSERT INTO app.project_attachments (tenant_id, project_id, author_user_id, object_key, content_type, size_bytes, sha256, width, height, request_id, request_hash)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, repeat('b', 64))`

func attachmentKeyOf(tenantID, projectID uuid.UUID) string {
	return "tenants/" + tenantID.String() + "/projects/" + projectID.String() + "/attachments/" + uuid.NewString() + ".png"
}

// T-004-B402 (004/data-model §2.5, §5, ADR-036, INV-13, INV-16): the shape of a file reference is defended by the database: the type,
// the size, the digest, the dimensions of an image and the absence of them in a PDF, a key that belongs to the project and is never
// reused, a request id that names one file per company and the pair of columns of a retirement.
func TestProjectAttachmentsAreWellFormed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	tx := beginAs(t, c)
	refs := newProjectRefs(t, tx, c)
	var projectID uuid.UUID
	if err := tx.QueryRow(ctx, insertProject+` RETURNING id`, c.ID, 100, refs.partyID, refs.stageID, uuid.New(), refs.userID).Scan(&projectID); err != nil {
		t.Fatal(err)
	}
	sha := strings.Repeat("a", 64)
	key, requestID := attachmentKeyOf(c.ID, projectID), uuid.New()
	if _, err := tx.Exec(ctx, insertProjectAttachment, c.ID, projectID, refs.userID, key, "image/png", 15728640, sha, 12000, 3333, requestID); err != nil {
		t.Fatalf("a file at the limits: %v", err)
	}
	if _, err := tx.Exec(ctx, insertProjectAttachment, c.ID, projectID, refs.userID, strings.Replace(attachmentKeyOf(c.ID, projectID), ".png", ".pdf", 1), "application/pdf", 1, sha, nil, nil, uuid.New()); err != nil {
		t.Fatalf("a PDF with no dimensions: %v", err)
	}
	if _, err := tx.Exec(ctx, insertProjectAttachment, c.ID, projectID, refs.userID, attachmentKeyOf(c.ID, projectID), "image/jpeg", 10, sha, 8000, 5000, uuid.New()); err != nil {
		t.Fatalf("an image of exactly 40 million pixels: %v", err)
	}
	fresh := func() string { return attachmentKeyOf(c.ID, projectID) }
	nobody := uuid.New()
	for _, tc := range []struct {
		name, constraint, code string
		args                   []any
	}{
		{"type outside the three", "project_attachments_content_type_chk", "23514", []any{c.ID, projectID, refs.userID, fresh(), "image/gif", 10, sha, 1, 1, uuid.New()}},
		{"empty file", "project_attachments_size_chk", "23514", []any{c.ID, projectID, refs.userID, fresh(), "image/png", 0, sha, 1, 1, uuid.New()}},
		{"one byte over 15 MiB", "project_attachments_size_chk", "23514", []any{c.ID, projectID, refs.userID, fresh(), "image/png", 15728641, sha, 1, 1, uuid.New()}},
		{"digest that is not hex", "project_attachments_sha256_chk", "23514", []any{c.ID, projectID, refs.userID, fresh(), "image/png", 10, strings.Repeat("A", 64), 1, 1, uuid.New()}},
		{"short digest", "project_attachments_sha256_chk", "23514", []any{c.ID, projectID, refs.userID, fresh(), "image/png", 10, "abc", 1, 1, uuid.New()}},
		{"image with no dimensions", "project_attachments_dimensions_chk", "23514", []any{c.ID, projectID, refs.userID, fresh(), "image/png", 10, sha, nil, nil, uuid.New()}},
		{"PDF with dimensions", "project_attachments_dimensions_chk", "23514", []any{c.ID, projectID, refs.userID, fresh(), "application/pdf", 10, sha, 10, 10, uuid.New()}},
		{"a side of 12001", "project_attachments_dimensions_chk", "23514", []any{c.ID, projectID, refs.userID, fresh(), "image/png", 10, sha, 12001, 1, uuid.New()}},
		{"over 40 million pixels", "project_attachments_dimensions_chk", "23514", []any{c.ID, projectID, refs.userID, fresh(), "image/png", 10, sha, 4001, 10000, uuid.New()}},
		{"zero side", "project_attachments_dimensions_chk", "23514", []any{c.ID, projectID, refs.userID, fresh(), "image/png", 10, sha, 0, 10, uuid.New()}},
		{"key of another project", "project_attachments_object_key_chk", "23514", []any{c.ID, projectID, refs.userID, attachmentKeyOf(c.ID, uuid.New()), "image/png", 10, sha, 1, 1, uuid.New()}},
		{"key of another company", "project_attachments_object_key_chk", "23514", []any{c.ID, projectID, refs.userID, attachmentKeyOf(uuid.New(), projectID), "image/png", 10, sha, 1, 1, uuid.New()}},
		{"key already used", "project_attachments_object_key_key", "23505", []any{c.ID, projectID, refs.userID, key, "image/png", 10, sha, 1, 1, uuid.New()}},
		{"request id already used in the company", "project_attachments_request_key", "23505", []any{c.ID, projectID, refs.userID, fresh(), "image/png", 10, sha, 1, 1, requestID}},
		{"project of nobody", "project_attachments_project_fk", "23503", []any{c.ID, nobody, refs.userID, attachmentKeyOf(c.ID, nobody), "image/png", 10, sha, 1, 1, uuid.New()}},
		{"author of nobody", "project_attachments_author_fk", "23503", []any{c.ID, projectID, uuid.New(), fresh(), "image/png", 10, sha, 1, 1, uuid.New()}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expectSQLState(t, tx, tc.code, tc.constraint, insertProjectAttachment, tc.args...)
		})
	}
}

// T-004-B402 (004/data-model §5, INV-5, INV-16): the company role never deletes a file reference and rewrites only the three
// columns of the retirement and of the cleanup; the retirement is the pair of its author and its instant, and the object is deleted
// only after it. The bytes, the key, the digest and the request of a file can never be changed.
func TestProjectAttachmentsOnlyRetirementColumnsChange(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	tx := beginAs(t, c)
	refs := newProjectRefs(t, tx, c)
	var projectID, id uuid.UUID
	if err := tx.QueryRow(ctx, insertProject+` RETURNING id`, c.ID, 100, refs.partyID, refs.stageID, uuid.New(), refs.userID).Scan(&projectID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, insertProjectAttachment+` RETURNING id`, c.ID, projectID, refs.userID, attachmentKeyOf(c.ID, projectID), "image/png", 10,
		strings.Repeat("a", 64), 1, 1, uuid.New()).Scan(&id); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`DELETE FROM app.project_attachments WHERE id = $1`,
		`UPDATE app.project_attachments SET object_key = object_key || 'x' WHERE id = $1`,
		`UPDATE app.project_attachments SET sha256 = repeat('c', 64) WHERE id = $1`,
		`UPDATE app.project_attachments SET size_bytes = 11 WHERE id = $1`,
		`UPDATE app.project_attachments SET content_type = 'application/pdf' WHERE id = $1`,
		`UPDATE app.project_attachments SET author_user_id = author_user_id WHERE id = $1`,
		`UPDATE app.project_attachments SET request_id = gen_random_uuid() WHERE id = $1`,
		`UPDATE app.project_attachments SET created_at = now() WHERE id = $1`,
	} {
		expectSQLState(t, tx, "42501", "", statement, id)
	}
	// A cleanup recorded before any retirement, and a retirement that names nobody or nobody's instant, are refused.
	expectSQLState(t, tx, "23514", "project_attachments_object_deleted_chk", `UPDATE app.project_attachments SET object_deleted_at = now() WHERE id = $1`, id)
	expectSQLState(t, tx, "23514", "project_attachments_removal_chk", `UPDATE app.project_attachments SET removed_at = now() WHERE id = $1`, id)
	expectSQLState(t, tx, "23514", "project_attachments_removal_chk", `UPDATE app.project_attachments SET removed_by_user_id = $2 WHERE id = $1`, id, refs.userID)
	expectSQLState(t, tx, "23503", "project_attachments_removed_by_fk", `UPDATE app.project_attachments SET removed_at = now(), removed_by_user_id = $2 WHERE id = $1`, id, uuid.New())
	if _, err := tx.Exec(ctx, `UPDATE app.project_attachments SET removed_at = now(), removed_by_user_id = $2 WHERE id = $1`, id, refs.userID); err != nil {
		t.Fatalf("the retirement: %v", err)
	}
	expectSQLState(t, tx, "23514", "project_attachments_object_deleted_chk", `UPDATE app.project_attachments SET object_deleted_at = removed_at - interval '1 second' WHERE id = $1`, id)
	if _, err := tx.Exec(ctx, `UPDATE app.project_attachments SET object_deleted_at = now() WHERE id = $1`, id); err != nil {
		t.Fatalf("the confirmation of the cleanup: %v", err)
	}
}

// T-004-B402 (004/INV-1, 001/INV-07): a company never reads or writes the files of another one, and a project or an author of
// another company is refused by the composite keys.
func TestProjectAttachmentsAreIsolatedPerCompany(t *testing.T) {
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
	if _, err := setupB.Exec(ctx, insertProjectAttachment, b.ID, projectB, refsB.userID, attachmentKeyOf(b.ID, projectB), "image/png", 10, strings.Repeat("a", 64), 1, 1, uuid.New()); err != nil {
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
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.project_attachments WHERE project_id = $1`, projectB).Scan(&visible); err != nil || visible != 0 {
		t.Errorf("A sees %d files of B's project (err %v), want 0", visible, err)
	}
	sha := strings.Repeat("c", 64)
	expectSQLState(t, tx, "42501", "", insertProjectAttachment, b.ID, projectB, refsB.userID, attachmentKeyOf(b.ID, projectB), "image/png", 10, sha, 1, 1, uuid.New())
	expectSQLState(t, tx, "23503", "project_attachments_project_fk", insertProjectAttachment, a.ID, projectB, a.UserID, attachmentKeyOf(a.ID, projectB), "image/png", 10, sha, 1, 1, uuid.New())
	expectSQLState(t, tx, "23503", "project_attachments_author_fk", insertProjectAttachment, a.ID, projectA, refsB.userID, attachmentKeyOf(a.ID, projectA), "image/png", 10, sha, 1, 1, uuid.New())
}
