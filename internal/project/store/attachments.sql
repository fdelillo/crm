-- Attachments of a project (004/data-model.md §2.5). The row is never deleted: a retired one only gets its three columns of
-- retirement and cleanup. No query locks a row of this table: the project is the lock that serializes it (004/DD-4).

-- name: FindProjectAttachmentByRequest :one
-- The attachment a command already created, for the idempotent replay (004/DD-6). Looked up by company and request id alone, so
-- the caller can tell a replay from a request id taken by another project, actor or content.
SELECT * FROM app.project_attachments WHERE tenant_id = @tenant_id AND request_id = @request_id;

-- name: GetProjectAttachment :one
SELECT * FROM app.project_attachments WHERE tenant_id = @tenant_id AND project_id = @project_id AND id = @id;

-- name: InsertProjectAttachment :one
INSERT INTO app.project_attachments (id, tenant_id, project_id, author_user_id, object_key, content_type, size_bytes, sha256, width, height,
                                     request_id, request_hash, created_at)
VALUES (@id, @tenant_id, @project_id, @author_user_id, @object_key, @content_type, @size_bytes, @sha256, @width, @height,
        @request_id, @request_hash, @now)
RETURNING *;

-- name: ListProjectAttachments :many
-- The active files of a project, newest first.
SELECT * FROM app.project_attachments
WHERE tenant_id = @tenant_id AND project_id = @project_id AND removed_at IS NULL
ORDER BY created_at DESC, id DESC
LIMIT @row_limit OFFSET @row_offset;

-- name: ListProjectAttachmentsWithRemoved :many
-- The files of a project with the retired ones, for the administrator who reviews the pending cleanups.
SELECT * FROM app.project_attachments
WHERE tenant_id = @tenant_id AND project_id = @project_id
ORDER BY created_at DESC, id DESC
LIMIT @row_limit OFFSET @row_offset;

-- name: RetireProjectAttachment :one
-- The retirement, once: a row already retired does not match, so two concurrent retirements leave one author and one instant.
UPDATE app.project_attachments SET removed_at = @now, removed_by_user_id = @removed_by_user_id
WHERE tenant_id = @tenant_id AND project_id = @project_id AND id = @id AND removed_at IS NULL
RETURNING *;

-- name: MarkProjectAttachmentObjectDeleted :execrows
-- The object store confirmed the Delete of a retired file; a second confirmation changes nothing. Never before the retirement
-- itself, whatever the clocks of two instances say.
UPDATE app.project_attachments SET object_deleted_at = GREATEST(@now::timestamptz, removed_at)
WHERE tenant_id = @tenant_id AND project_id = @project_id AND id = @id AND removed_at IS NOT NULL AND object_deleted_at IS NULL;

-- name: ListAttachmentCleanupCandidates :many
-- The retired files whose object is still in the store and whose retirement is old enough that its own Delete is over, oldest
-- retirement first (ADR-037). A file that is not retired never matches. Served by project_attachments_cleanup_idx. No lock.
SELECT id, project_id, object_key, removed_at FROM app.project_attachments
WHERE tenant_id = @tenant_id AND removed_at IS NOT NULL AND removed_at <= @cutoff AND object_deleted_at IS NULL
ORDER BY removed_at, id
LIMIT @row_limit;

-- name: AttachmentCleanupBacklog :one
-- How many retired files of the company still have their cleanup pending, and since when the oldest does (ADR-037). The oldest is
-- null when there are none. Served by project_attachments_cleanup_idx. No lock.
SELECT count(*)::bigint AS pending, min(removed_at) AS oldest_removed_at FROM app.project_attachments
WHERE tenant_id = @tenant_id AND removed_at IS NOT NULL AND object_deleted_at IS NULL;
