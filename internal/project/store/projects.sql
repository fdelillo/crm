-- Projects, first slice (004/data-model.md §2). Every query filters by the company (INV-04 of 001).

-- name: FindProjectByRequest :one
-- The project a command already created, for the idempotent replay (004/DD-4).
SELECT * FROM app.projects WHERE tenant_id = @tenant_id AND request_id = @request_id;

-- name: EnsureProjectCounter :exec
-- The first project of a company creates its counter; concurrent first projects wait on the unique key, not fail.
INSERT INTO app.project_counters (tenant_id) VALUES (@tenant_id) ON CONFLICT (tenant_id) DO NOTHING;

-- name: LockProjectCounter :one
SELECT * FROM app.project_counters WHERE tenant_id = @tenant_id FOR NO KEY UPDATE;

-- name: AdvanceProjectCounter :exec
UPDATE app.project_counters SET last_number = @last_number, updated_at = @now WHERE tenant_id = @tenant_id;

-- name: InsertProject :one
INSERT INTO app.projects (id, tenant_id, number, name, search_name, customer_id, stage_id, currency, address, search_address,
                          estimated_delivery_date, description, origin, request_id, request_actor_id, request_hash, created_at, updated_at)
VALUES (@id, @tenant_id, @number, @name, @search_name, @customer_id, @stage_id, @currency, @address, @search_address,
        @estimated_delivery_date, @description, @origin, @request_id, @request_actor_id, @request_hash, @now, @now)
RETURNING *;

-- name: InsertProjectStageChange :exec
INSERT INTO app.project_stage_changes (tenant_id, project_id, from_stage_id, to_stage_id, from_name, from_type, to_name, to_type, actor_user_id, created_at)
VALUES (@tenant_id, @project_id, @from_stage_id, @to_stage_id, @from_name, @from_type, @to_name, @to_type, @actor_user_id, @now);

-- name: GetProject :one
SELECT * FROM app.projects WHERE tenant_id = @tenant_id AND id = @id;

-- name: LockCostProjects :many
SELECT id, number, currency, archived_at FROM app.projects
WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[])
ORDER BY id FOR NO KEY UPDATE;

-- name: ListProjectLabels :many
SELECT id, number, name, archived_at FROM app.projects
WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[])
ORDER BY id;

-- name: ListProjects :many
-- Intersection of every filter; a term matches the folded name or address, or the number exactly. The pattern and the
-- number come from the service (textsearch.Fold and EscapeLike, 004/DD-7). The stage ids by type come from the one reading of
-- the pipeline the service also builds the answer from, so the filter and the sheets never disagree (004/plan §4.1, §7). One row more than the page asks for tells whether
-- there is another page. overdue is computed against @today, the local day of the company, never stored.
SELECT p.* FROM app.projects p
WHERE p.tenant_id = @tenant_id
  AND (NOT @has_query::boolean
       OR p.search_name LIKE @pattern::text ESCAPE '\'
       OR p.search_address LIKE @pattern::text ESCAPE '\'
       OR (@has_number::boolean AND p.number = @number::bigint))
  AND (NOT @has_customer::boolean OR p.customer_id = @customer_id::uuid)
  AND (NOT @has_stage::boolean OR p.stage_id = @stage_id::uuid)
  AND (@status::text = 'all'
       OR (@status::text = 'open' AND p.stage_id = ANY(@open_stage_ids::uuid[]))
       OR (@status::text = 'closed' AND p.stage_id = ANY(@closed_stage_ids::uuid[])))
  AND (@archived::text = 'include'
       OR (@archived::text = 'exclude' AND p.archived_at IS NULL)
       OR (@archived::text = 'only' AND p.archived_at IS NOT NULL))
  AND (NOT @overdue::boolean
       OR (p.estimated_delivery_date < @today::date AND p.stage_id = ANY(@open_stage_ids::uuid[]) AND p.archived_at IS NULL))
ORDER BY p.number DESC, p.id DESC
LIMIT @row_limit OFFSET @row_offset;

-- name: LockProject :one
-- The project row that serializes every change of the project (004/DD-4). Only NO KEY UPDATE, like the other tables that
-- are the target of a foreign key.
SELECT * FROM app.projects WHERE tenant_id = @tenant_id AND id = @id FOR NO KEY UPDATE;

-- name: UpdateProjectFields :one
-- A correction with the values already normalized: each column carries its final value. The revision moves by one and the
-- search columns are rewritten with the fields they derive from, so a search never sees an older name or address.
UPDATE app.projects SET
    name                    = @name,
    search_name             = @search_name,
    customer_id             = @customer_id,
    currency                = @currency,
    address                 = @address,
    search_address          = @search_address,
    estimated_delivery_date = @estimated_delivery_date,
    description             = @description,
    revision                = revision + 1,
    updated_at              = @now
WHERE tenant_id = @tenant_id AND id = @id
RETURNING *;

-- name: UpdateProjectStage :one
UPDATE app.projects SET stage_id = @stage_id, revision = revision + 1, updated_at = @now
WHERE tenant_id = @tenant_id AND id = @id
RETURNING *;

-- name: BumpProjectRevision :one
-- A mutation of what hangs from the project and not of the project itself (a note): the revision moves by one and so does
-- updated_at, under the lock the caller already holds (004/INV-6).
UPDATE app.projects SET revision = revision + 1, updated_at = @now
WHERE tenant_id = @tenant_id AND id = @id
RETURNING *;

-- name: ArchiveProject :one
-- The project leaves the default lists and becomes read-only (004/FR-011): the revision moves by one, under the lock the
-- caller already holds. Nothing else of the project changes.
UPDATE app.projects SET archived_at = @now, revision = revision + 1, updated_at = @now
WHERE tenant_id = @tenant_id AND id = @id
RETURNING *;

-- name: RestoreProject :one
UPDATE app.projects SET archived_at = NULL, revision = revision + 1, updated_at = @now
WHERE tenant_id = @tenant_id AND id = @id
RETURNING *;

-- name: ListProjectStageChanges :many
SELECT * FROM app.project_stage_changes
WHERE tenant_id = @tenant_id AND project_id = @project_id
ORDER BY created_at DESC, id DESC
LIMIT @row_limit OFFSET @row_offset;

-- name: InsertProjectCurrencyChange :one
INSERT INTO app.project_currency_changes (tenant_id, project_id, from_currency, to_currency, project_revision, actor_user_id, reason, created_at)
VALUES (@tenant_id, @project_id, @from_currency, @to_currency, @project_revision, @actor_user_id, @reason, @now)
RETURNING *;

-- name: ListProjectCurrencyChanges :many
SELECT * FROM app.project_currency_changes
WHERE tenant_id = @tenant_id AND project_id = @project_id
ORDER BY created_at DESC, id DESC
LIMIT @row_limit OFFSET @row_offset;

-- name: ListAuthors :many
-- The names of the users who made the changes of a page, in one query, active or not. Only the id and the name: the
-- history shows who did it, never their email or role. A user that never set a name has none to show.
SELECT id, coalesce(name, '')::text AS name FROM app.users
WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]);

-- name: StageHasProjects :one
-- Whether any project, archived or not, is in the stage now: no lock on projects, the caller holds the pipeline lock.
SELECT EXISTS (SELECT 1 FROM app.projects WHERE tenant_id = @tenant_id AND stage_id = @stage_id)::boolean;

-- name: CustomerHasUnarchivedProjects :one
-- Whether any project that is not archived, closed ones included, has the party as customer.
SELECT EXISTS (SELECT 1 FROM app.projects WHERE tenant_id = @tenant_id AND customer_id = @customer_id AND archived_at IS NULL)::boolean;
