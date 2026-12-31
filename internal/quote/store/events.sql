-- The commercial history of quotes (005/data-model §3.8). Every query filters by the company (INV-04 of 001). It is append-only: a fact
-- is never corrected nor removed, a later one keeps its own reason.

-- name: InsertQuoteEvent :one
INSERT INTO app.quote_events (tenant_id, quote_id, kind, from_status, to_status, reason, actor_user_id, created_at)
VALUES (@tenant_id, @quote_id, @kind, @from_status, @to_status, @reason, @actor_user_id, @now)
RETURNING *;

-- name: ListLastRetirements :many
-- The last retirement of some quotes, read in one query for a whole page. An approval is not a retirement.
SELECT DISTINCT ON (quote_id) *
FROM app.quote_events
WHERE tenant_id = @tenant_id AND quote_id = ANY(@quote_ids::uuid[]) AND kind <> 'approved'
ORDER BY quote_id, created_at DESC, id DESC;

-- name: ProjectHasRetiredSentQuotes :one
-- T-005-B304 (005/DD-16, INV-6): a quote of the project that was sent before it was discarded or cancelled. Its retirement hides the
-- status it had, so the history is what tells that the customer is fixed; the documents of phase 5 replace this evidence.
SELECT EXISTS (
    SELECT 1
    FROM app.quote_events AS e
    JOIN app.quotes AS q ON q.tenant_id = e.tenant_id AND q.id = e.quote_id
    WHERE e.tenant_id = @tenant_id AND q.tenant_id = @tenant_id AND q.project_id = @project_id
      AND e.kind IN ('discarded', 'cancelled') AND e.from_status = 'sent'
);
