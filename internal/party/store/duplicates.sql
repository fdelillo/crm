-- Possible duplicates of a party being loaded (003/DD-9, DD-21). Reads only; every query filters by the company
-- (INV-04 of 001). They include archived parties and return every coincidence, with visible telling whether the user
-- has an active role among @roles (the ones it can see): the service lists the visible ones and counts the rest.
-- exclude_id is the party being edited, when there is one.

-- name: FindPartiesByPhoneKeys :many
-- A party with a phone whose notice key (party_phones.match_key) is among @keys.
SELECT p.id, p.search_name, p.name, p.kind, p.email, p.archived_at,
       EXISTS (SELECT 1 FROM app.party_roles r
               WHERE r.tenant_id = @tenant_id AND r.party_id = p.id AND r.removed_at IS NULL AND r.role = ANY(@roles::text[])) AS visible
FROM app.parties p
WHERE p.tenant_id = @tenant_id
  AND (sqlc.narg(exclude_id)::uuid IS NULL OR p.id <> sqlc.narg(exclude_id)::uuid)
  AND EXISTS (SELECT 1 FROM app.party_phones ph
              WHERE ph.tenant_id = @tenant_id AND ph.party_id = p.id AND ph.match_key = ANY(@keys::text[]));

-- name: FindPartiesByEmail :many
-- A party with that email; the stored email is already in lower case and @email comes the same way.
SELECT p.id, p.search_name, p.name, p.kind, p.email, p.archived_at,
       EXISTS (SELECT 1 FROM app.party_roles r
               WHERE r.tenant_id = @tenant_id AND r.party_id = p.id AND r.removed_at IS NULL AND r.role = ANY(@roles::text[])) AS visible
FROM app.parties p
WHERE p.tenant_id = @tenant_id
  AND (sqlc.narg(exclude_id)::uuid IS NULL OR p.id <> sqlc.narg(exclude_id)::uuid)
  AND p.email = @email::text;

-- name: FindPartiesByDocumentKey :many
-- A party whose document_key (the DNI inside a CUIT or a CUIL, or the DNI itself) is @document_key.
SELECT p.id, p.search_name, p.name, p.kind, p.email, p.archived_at,
       EXISTS (SELECT 1 FROM app.party_roles r
               WHERE r.tenant_id = @tenant_id AND r.party_id = p.id AND r.removed_at IS NULL AND r.role = ANY(@roles::text[])) AS visible
FROM app.parties p
WHERE p.tenant_id = @tenant_id
  AND (sqlc.narg(exclude_id)::uuid IS NULL OR p.id <> sqlc.narg(exclude_id)::uuid)
  AND p.document_key = @document_key::text;
