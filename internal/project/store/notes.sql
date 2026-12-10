-- Notes of a project (004/data-model.md §2.4). Append-only: there is no query that updates or deletes a note.

-- name: FindProjectNoteByRequest :one
-- The note a command already created, for the idempotent replay (004/DD-6). Looked up by company and request id alone, so the
-- caller can tell a replay from a request id taken by another project, actor or content.
SELECT * FROM app.project_notes WHERE tenant_id = @tenant_id AND request_id = @request_id;

-- name: InsertProjectNote :one
INSERT INTO app.project_notes (tenant_id, project_id, author_user_id, body, request_id, request_hash, created_at)
VALUES (@tenant_id, @project_id, @author_user_id, @body, @request_id, @request_hash, @now)
RETURNING *;

-- name: ListProjectNotes :many
SELECT * FROM app.project_notes
WHERE tenant_id = @tenant_id AND project_id = @project_id
ORDER BY created_at DESC, id DESC
LIMIT @row_limit OFFSET @row_offset;
