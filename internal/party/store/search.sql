-- Search and listing of parties (003/DD-6, ADR-032). Every query filters by the company (INV-04 of 001).

-- name: ListParties :many
-- Parties with an active role among @roles (the roles the user can see), archived ones only with include_archived.
-- With a term (has_query), a pattern built by the service from textsearch.Fold and EscapeLike (003/INV-15) matches the
-- folded name or email; with a numeric term (numeric_query) the digits also match the tax id and the exact form of
-- a phone. Names that start with the term come first, then alphabetical order, then id. One more row than the page
-- asks for tells whether there is another page.
SELECT p.* FROM app.parties p
WHERE p.tenant_id = @tenant_id
  AND (@include_archived::boolean OR p.archived_at IS NULL)
  AND EXISTS (SELECT 1 FROM app.party_roles r
              WHERE r.tenant_id = @tenant_id AND r.party_id = p.id AND r.removed_at IS NULL AND r.role = ANY(@roles::text[]))
  AND (NOT @has_query::boolean
       OR p.search_name LIKE @pattern::text ESCAPE '\'
       OR p.email_search LIKE @pattern::text ESCAPE '\'
       OR (@numeric_query::boolean
           AND (p.tax_id LIKE @digits_pattern::text ESCAPE '\'
                OR EXISTS (SELECT 1 FROM app.party_phones ph
                           WHERE ph.tenant_id = @tenant_id AND ph.party_id = p.id AND ph.normalized_number LIKE @digits_pattern::text ESCAPE '\'))))
ORDER BY (@has_query::boolean AND p.search_name LIKE @prefix_pattern::text ESCAPE '\') DESC, p.search_name, p.id
LIMIT @row_limit OFFSET @row_offset;

-- name: ListRolesForParties :many
-- Active roles of a page of parties in one query, not one per row.
SELECT party_id, role FROM app.party_roles
WHERE tenant_id = @tenant_id AND party_id = ANY(@party_ids::uuid[]) AND removed_at IS NULL
ORDER BY party_id, CASE role WHEN 'customer' THEN 1 WHEN 'supplier' THEN 2 WHEN 'employee' THEN 3 ELSE 4 END;

-- name: PrimaryPhonesForParties :many
-- The phone in position 1 of a page of parties.
SELECT * FROM app.party_phones
WHERE tenant_id = @tenant_id AND party_id = ANY(@party_ids::uuid[]) AND position = 1;
