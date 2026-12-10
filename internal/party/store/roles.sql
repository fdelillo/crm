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

-- name: LockPartyRole :one
-- Second lock of a role write, after LockParty (003/INV-7): FOR NO KEY UPDATE on the role row, active or removed. It is
-- the lock the account ledger of spec 007 takes before it moves a balance, so a removal that asks for the balances
-- sees a state that holds until the commit (003/INV-14, ADR-031 §4).
SELECT * FROM app.party_roles
WHERE tenant_id = @tenant_id AND party_id = @party_id AND role = @role
FOR NO KEY UPDATE;

-- name: ActivatePartyRole :exec
-- Gives the party the role: a new row, or the same row of a removed role with its history (003/DD-4). The reference pay
-- is written only when set_reference_pay is true (null clears it); otherwise a reactivated role keeps what it had.
INSERT INTO app.party_roles (tenant_id, party_id, role, reference_pay_cents, reference_pay_currency, reference_pay_period, created_at, updated_at)
VALUES (@tenant_id, @party_id, @role,
        CASE WHEN @set_reference_pay::boolean THEN sqlc.narg(reference_pay_cents)::bigint END,
        CASE WHEN @set_reference_pay::boolean THEN sqlc.narg(reference_pay_currency)::text END,
        CASE WHEN @set_reference_pay::boolean THEN sqlc.narg(reference_pay_period)::text END,
        @now::timestamptz, @now::timestamptz)
ON CONFLICT (tenant_id, party_id, role) DO UPDATE SET
    removed_at             = NULL,
    reference_pay_cents    = CASE WHEN @set_reference_pay::boolean THEN EXCLUDED.reference_pay_cents ELSE app.party_roles.reference_pay_cents END,
    reference_pay_currency = CASE WHEN @set_reference_pay::boolean THEN EXCLUDED.reference_pay_currency ELSE app.party_roles.reference_pay_currency END,
    reference_pay_period   = CASE WHEN @set_reference_pay::boolean THEN EXCLUDED.reference_pay_period ELSE app.party_roles.reference_pay_period END,
    updated_at             = EXCLUDED.updated_at;

-- name: RemovePartyRole :exec
-- Logical removal: the row, its reference pay and its history stay (003/DD-4, ADR-031).
UPDATE app.party_roles SET removed_at = @now::timestamptz, updated_at = @now::timestamptz
WHERE tenant_id = @tenant_id AND party_id = @party_id AND role = @role AND removed_at IS NULL;

-- name: SetPartyRoleReferencePay :exec
-- Replaces the reference pay of an active role; null in the three values clears it (003/INV-8).
UPDATE app.party_roles SET
    reference_pay_cents    = sqlc.narg(reference_pay_cents)::bigint,
    reference_pay_currency = sqlc.narg(reference_pay_currency)::text,
    reference_pay_period   = sqlc.narg(reference_pay_period)::text,
    updated_at             = @now::timestamptz
WHERE tenant_id = @tenant_id AND party_id = @party_id AND role = @role AND removed_at IS NULL;

-- name: ListCustomerReferences :many
-- The customers among the given ids in one query, archived party or removed role included (004: a project keeps pointing at
-- them). Only the reference columns, nothing of the contact or of the other roles.
SELECT p.id, p.name, (p.archived_at IS NOT NULL)::boolean AS archived, (r.removed_at IS NULL)::boolean AS role_active
FROM app.parties p
JOIN app.party_roles r ON r.tenant_id = p.tenant_id AND r.party_id = p.id AND r.role = 'customer'
WHERE p.tenant_id = @tenant_id AND p.id = ANY(@ids::uuid[])
ORDER BY p.name, p.id;
