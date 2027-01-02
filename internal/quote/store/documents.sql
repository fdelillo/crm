-- The documents of the emissions and their public links (005/data-model §3.5, §3.6). Every query filters by the company (INV-04 of
-- 001), the public download included: it runs as the company its signature names.

-- name: InsertQuoteDocument :one
-- T-005-B502 (005/plan §4.3, ADR-038): everything the emission froze. It is never updated nor deleted.
INSERT INTO app.quote_documents (id, tenant_id, quote_id, quote_revision, customer_id, currency, snapshot_version, snapshot, total_cents, total_currency,
                                 object_key, content_type, byte_size, page_count, content_digest, issued_on, valid_until, document_timezone,
                                 sent_at, sent_by)
VALUES (@id, @tenant_id, @quote_id, @quote_revision, @customer_id, @currency, @snapshot_version, @snapshot, @total_cents, @currency,
        @object_key, 'application/pdf', @byte_size, @page_count, @content_digest, @issued_on, @valid_until, @document_timezone,
        @sent_at, @sent_by)
RETURNING id;

-- name: InsertQuoteLink :one
INSERT INTO app.quote_links (tenant_id, document_id, key_version, created_by, created_at)
VALUES (@tenant_id, @document_id, @key_version, @created_by, @now)
RETURNING id;

-- name: ListQuoteEmissions :many
-- The document and the link of some quotes, read in one query for a whole page: what the sheet says of them, without the snapshot, the
-- digest nor the key of the object.
SELECT d.quote_id, d.id AS document_id, d.customer_id, d.currency, d.sent_at, d.issued_on, d.valid_until, d.document_timezone, d.byte_size,
       d.page_count, l.id AS link_id, l.revoked_at
FROM app.quote_documents AS d
JOIN app.quote_links AS l ON l.tenant_id = d.tenant_id AND l.document_id = d.id
WHERE d.tenant_id = @tenant_id AND l.tenant_id = @tenant_id AND d.quote_id = ANY(@quote_ids::uuid[]);

-- name: GetQuoteDocumentObject :one
-- The object of the document of a quote, for its private download: also when the quote is over or its link is revoked.
SELECT object_key, byte_size FROM app.quote_documents WHERE tenant_id = @tenant_id AND quote_id = @quote_id;

-- name: GetPublicQuoteDocument :one
-- T-005-B502 (005/plan §4.4, ADR-039): the object a public link gives. The link has to be active and, even if a bug had left it so, the
-- quote sent or approved and never invalidated. Its expiry and the archive of its project close nothing (P-2).
SELECT d.quote_id, d.object_key, d.byte_size, q.number
FROM app.quote_links AS l
JOIN app.quote_documents AS d ON d.tenant_id = l.tenant_id AND d.id = l.document_id
JOIN app.quotes AS q ON q.tenant_id = d.tenant_id AND q.id = d.quote_id
WHERE l.tenant_id = @tenant_id AND d.tenant_id = @tenant_id AND q.tenant_id = @tenant_id AND l.id = @id
  AND l.revoked_at IS NULL AND q.stored_status IN ('sent', 'approved') AND q.invalidated_at IS NULL;

-- name: GetQuoteShare :one
-- T-005-B506 (005/FR-006, P-5): what sharing a quote needs, under the same conditions as the public download.
SELECT l.id AS link_id, l.key_version, d.customer_id, d.snapshot_version, d.snapshot, q.number
FROM app.quotes AS q
JOIN app.quote_documents AS d ON d.tenant_id = q.tenant_id AND d.quote_id = q.id
JOIN app.quote_links AS l ON l.tenant_id = d.tenant_id AND l.document_id = d.id
WHERE q.tenant_id = @tenant_id AND d.tenant_id = @tenant_id AND l.tenant_id = @tenant_id AND q.id = @quote_id
  AND l.revoked_at IS NULL AND q.stored_status IN ('sent', 'approved') AND q.invalidated_at IS NULL;

-- name: CountActiveQuoteLinks :many
-- T-005-B602 (005/plan §12.3 D-3, ADR-039): how many links of the company are open with each version of the key. It names no link.
SELECT key_version, count(*) AS links FROM app.quote_links WHERE tenant_id = @tenant_id AND revoked_at IS NULL GROUP BY key_version ORDER BY key_version;

-- name: RevokeQuoteLink :many
-- T-005-B502 (005/plan §4.4, data-model §3.6): closes the active link of a quote, once and for good: a link that was already closed keeps
-- its first retirement and is not in the answer.
UPDATE app.quote_links AS l
SET revoked_at = @now::timestamptz, revoked_by = @actor_user_id::uuid, revocation_code = @code::text, revocation_reason = @reason
FROM app.quote_documents AS d
WHERE l.tenant_id = @tenant_id AND d.tenant_id = @tenant_id AND d.id = l.document_id AND d.quote_id = @quote_id AND l.revoked_at IS NULL
RETURNING l.id;

-- name: ProjectHasDocuments :one
-- T-005-B504 (005/DD-16, INV-6): whether a quote of the project was ever sent, whatever happened to it later.
SELECT EXISTS (
    SELECT 1
    FROM app.quote_documents AS d
    JOIN app.quotes AS q ON q.tenant_id = d.tenant_id AND q.id = d.quote_id
    WHERE d.tenant_id = @tenant_id AND q.tenant_id = @tenant_id AND q.project_id = @project_id
);
