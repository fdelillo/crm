-- The commercial history of quotes (005/data-model §3.8). Every query filters by the company (INV-04 of 001). It is append-only: a fact
-- is never corrected nor removed, a later one keeps its own reason.

-- name: InsertQuoteEvent :one
INSERT INTO app.quote_events (tenant_id, quote_id, kind, from_status, to_status, reason, related_id, actor_user_id, created_at)
VALUES (@tenant_id, @quote_id, @kind, @from_status, @to_status, @reason, @related_id, @actor_user_id, @now)
RETURNING *;

-- name: ListLastRetirements :many
-- The last retirement of some quotes, read in one query for a whole page. An approval is not a retirement.
SELECT DISTINCT ON (quote_id) *
FROM app.quote_events
WHERE tenant_id = @tenant_id AND quote_id = ANY(@quote_ids::uuid[]) AND kind <> 'approved'
ORDER BY quote_id, created_at DESC, id DESC;
