-- Queries of the roles of a party (003, data-model.md §4). Every one filters by the company (INV-04 of 001).

-- name: InsertPartyRoles :exec
-- One statement for all the roles of a new party. The reference pay only applies to the employee role (the table's
-- CHECK keeps it so); its three values are all set or all null.
INSERT INTO app.party_roles (tenant_id, party_id, role, reference_pay_cents, reference_pay_currency, reference_pay_period, created_at, updated_at)
SELECT @tenant_id, @party_id, r.role,
       CASE WHEN r.role = 'employee' THEN sqlc.narg(employee_pay_cents)::bigint END,
       CASE WHEN r.role = 'employee' THEN sqlc.narg(employee_pay_currency)::text END,
       CASE WHEN r.role = 'employee' THEN sqlc.narg(employee_pay_period)::text END,
       @now::timestamptz, @now::timestamptz
FROM unnest(@roles::text[]) AS r(role);

-- name: ListPartyRoles :many
-- Active roles of one party, in the order customer, supplier, employee, partner.
SELECT * FROM app.party_roles
WHERE tenant_id = @tenant_id AND party_id = @party_id AND removed_at IS NULL
ORDER BY CASE role WHEN 'customer' THEN 1 WHEN 'supplier' THEN 2 WHEN 'employee' THEN 3 ELSE 4 END;
