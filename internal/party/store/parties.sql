-- Queries of the party agenda (003, data-model.md §4). Every one filters by the company (INV-04 of 001).

-- name: InsertParty :exec
-- search_name and email_search are written in the same statement as name and email (003/INV-5).
INSERT INTO app.parties (id, tenant_id, name, search_name, kind, tax_id, email, email_search, address, notes, created_at, updated_at)
VALUES (@id, @tenant_id, @name, @search_name, @kind, sqlc.narg(tax_id), sqlc.narg(email), sqlc.narg(email_search),
        sqlc.narg(address), sqlc.narg(notes), @now, @now);

-- name: GetParty :one
-- Other company or no row: pgx.ErrNoRows, which the use case turns into ErrNotFound. Archived parties are returned.
SELECT * FROM app.parties WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListPartyLabels :many
SELECT id, name, archived_at FROM app.parties
WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[])
ORDER BY id;

-- name: LockParty :one
-- First statement of every write on an existing party (003/INV-7). It is an FK target: only FOR NO KEY UPDATE.
SELECT * FROM app.parties WHERE tenant_id = @tenant_id AND id = @id FOR NO KEY UPDATE;

-- name: UpdatePartyFields :exec
-- Writes only the groups whose set_* flag is true; the rest keeps its value. The search column of a field travels
-- with it (003/INV-5). updated_at always moves: a call to this query means something changed (003/INV-10).
UPDATE app.parties SET
    name         = CASE WHEN @set_name::boolean THEN @name::text ELSE name END,
    search_name  = CASE WHEN @set_name::boolean THEN @search_name::text ELSE search_name END,
    kind         = CASE WHEN @set_kind::boolean THEN @kind::text ELSE kind END,
    tax_id       = CASE WHEN @set_tax_id::boolean THEN sqlc.narg(tax_id)::text ELSE tax_id END,
    email        = CASE WHEN @set_email::boolean THEN sqlc.narg(email)::text ELSE email END,
    email_search = CASE WHEN @set_email::boolean THEN sqlc.narg(email_search)::text ELSE email_search END,
    address      = CASE WHEN @set_address::boolean THEN sqlc.narg(address)::text ELSE address END,
    notes        = CASE WHEN @set_notes::boolean THEN sqlc.narg(notes)::text ELSE notes END,
    updated_at   = @now::timestamptz
WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListPartyPhones :many
SELECT * FROM app.party_phones WHERE tenant_id = @tenant_id AND party_id = @party_id ORDER BY position;

-- name: DeletePartyPhones :exec
DELETE FROM app.party_phones WHERE tenant_id = @tenant_id AND party_id = @party_id;

-- name: InsertPartyPhones :exec
-- One statement for the whole list: position is the place in the arrays (1 = primary). An empty label is no label;
-- the service never sends an empty text as a label.
INSERT INTO app.party_phones (tenant_id, party_id, position, number, label, normalized_number, created_at)
SELECT @tenant_id, @party_id, p.position::integer, p.number, NULLIF(p.label, ''), p.normalized_number, @now::timestamptz
FROM ROWS FROM (unnest(@numbers::text[]), unnest(@labels::text[]), unnest(@normalized_numbers::text[])) WITH ORDINALITY AS p (number, label, normalized_number, position);

-- name: SetPartyArchived :exec
-- Archives (archived_at = the instant) or restores (null) the party and moves updated_at: a call to this query means the
-- state changed, the service skips it for an archive of an archived party or a restore of an active one (003/INV-10).
UPDATE app.parties SET archived_at = sqlc.narg(archived_at)::timestamptz, updated_at = @now::timestamptz
WHERE tenant_id = @tenant_id AND id = @id;
