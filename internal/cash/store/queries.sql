-- CashBook is the serialization row for all cash writers and readers.

-- name: LockCashBookForShare :one
SELECT tenant_id FROM app.cash_books WHERE tenant_id = @tenant_id FOR SHARE;

-- name: LockCashBookForNoKeyUpdate :one
SELECT tenant_id FROM app.cash_books WHERE tenant_id = @tenant_id FOR NO KEY UPDATE;

-- name: GetMoneyAccount :one
SELECT id, tenant_id, name, type, currency, system_key, opening_date, revision, activity_revision,
       archived_at, created_at, updated_at, created_by
FROM app.money_accounts WHERE tenant_id = @tenant_id AND id = @id;

-- name: CreateMoneyAccount :one
INSERT INTO app.money_accounts (tenant_id, name, type, currency, system_key, opening_date, created_by)
VALUES (@tenant_id, @name, @type, @currency, NULL, @opening_date, @created_by)
RETURNING id, tenant_id, name, type, currency, system_key, opening_date, revision, activity_revision,
          archived_at, created_at, updated_at, created_by;

-- name: InsertCashOpening :one
INSERT INTO app.cash_openings (tenant_id, operation_id, account_id, signed_balance_cents, currency, effective_on)
VALUES (@tenant_id, @operation_id, @account_id, @signed_balance_cents, @currency, @effective_on)
RETURNING *;

-- name: GetCashOpeningByOperation :one
SELECT * FROM app.cash_openings WHERE tenant_id = @tenant_id AND operation_id = @operation_id;

-- name: ListCashOpeningsForAccounts :many
SELECT id, tenant_id, operation_id, account_id, signed_balance_cents, currency, effective_on
FROM app.cash_openings
WHERE tenant_id = @tenant_id AND account_id = ANY(@account_ids::uuid[])
ORDER BY account_id, effective_on, operation_id;

-- name: InsertCashOpeningMovement :one
INSERT INTO app.cash_movements (tenant_id, operation_id, account_id, line_number, direction, amount_cents,
                                amount_currency, effective_on, classification)
VALUES (@tenant_id, @operation_id, @account_id, 1, @direction, @amount_cents, @amount_currency,
        @effective_on, 'opening')
RETURNING *;

-- name: InsertCashMovement :one
INSERT INTO app.cash_movements (id, tenant_id, operation_id, account_id, line_number, direction, amount_cents,
                                amount_currency, effective_on, classification, category_id, party_id, project_id, description, created_at)
VALUES (@id, @tenant_id, @operation_id, @account_id, @line_number, @direction, @amount_cents,
        @amount_currency, @effective_on, @classification, sqlc.narg(category_id), sqlc.narg(party_id), sqlc.narg(project_id), @description, @created_at)
RETURNING *;

-- name: InsertCashCostAllocation :one
INSERT INTO app.cash_cost_allocations (tenant_id, movement_id, operation_id, project_id, amount_cents,
                                       amount_currency, mode, basis_points, effective_on)
VALUES (@tenant_id, @movement_id, @operation_id, @project_id, @amount_cents, @amount_currency,
        @mode, sqlc.narg(basis_points), @effective_on)
RETURNING *;

-- name: ListCashCostAllocationsForMovementIDs :many
SELECT id, tenant_id, movement_id, operation_id, project_id, amount_cents, amount_currency,
       mode, basis_points, effective_on, created_at
FROM app.cash_cost_allocations
WHERE tenant_id = @tenant_id AND movement_id = ANY(@movement_ids::uuid[])
ORDER BY movement_id, project_id, id;

-- name: ListCashMovementIDsForProjectAllocations :many
SELECT movement_id FROM app.cash_cost_allocations
WHERE tenant_id = @tenant_id AND project_id = @project_id AND movement_id = ANY(@movement_ids::uuid[]);

-- name: ListCashCostAllocationsForOperation :many
SELECT id, tenant_id, movement_id, operation_id, project_id, amount_cents, amount_currency,
       mode, basis_points, effective_on, created_at
FROM app.cash_cost_allocations
WHERE tenant_id = @tenant_id AND operation_id = @operation_id
ORDER BY project_id, id;

-- name: IncrementAccountActivity :one
UPDATE app.money_accounts SET activity_revision = activity_revision + 1, updated_at = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING id, tenant_id, name, type, currency, system_key, opening_date, revision, activity_revision,
          archived_at, created_at, updated_at, created_by;

-- name: UpdateMoneyAccount :one
UPDATE app.money_accounts
SET name = @name, type = @type, currency = @currency, revision = revision + 1, updated_at = now()
WHERE tenant_id = @tenant_id AND id = @id AND revision = @expected_revision
RETURNING id, tenant_id, name, type, currency, system_key, opening_date, revision, activity_revision,
          archived_at, created_at, updated_at, created_by;

-- name: SetMoneyAccountArchived :one
UPDATE app.money_accounts
SET archived_at = CASE WHEN @archived::boolean THEN now() ELSE NULL END,
    revision = revision + 1, updated_at = now()
WHERE tenant_id = @tenant_id AND id = @id AND revision = @expected_revision
RETURNING id, tenant_id, name, type, currency, system_key, opening_date, revision, activity_revision,
          archived_at, created_at, updated_at, created_by;

-- name: MoneyAccountHasHistory :one
SELECT EXISTS (
    SELECT 1 FROM app.cash_movements m WHERE m.tenant_id = @tenant_id AND m.account_id = @id
    UNION ALL
    SELECT 1 FROM app.cash_openings o WHERE o.tenant_id = @tenant_id AND o.account_id = @id
) AS has_history;

-- name: ListMoneyAccounts :many
SELECT id, tenant_id, name, type, currency, system_key, opening_date, revision, activity_revision,
       archived_at, created_at, updated_at, created_by
FROM app.money_accounts
WHERE tenant_id = @tenant_id AND (@include_archived::boolean OR archived_at IS NULL)
ORDER BY lower(name), id;

-- name: ListMoneyAccountOptions :many
SELECT id, name, type, currency
FROM app.money_accounts
WHERE tenant_id = @tenant_id AND archived_at IS NULL
  AND (NOT @has_currency::boolean OR currency = @currency)
ORDER BY lower(name), id
LIMIT @row_limit OFFSET @row_offset;

-- name: GetMoneyAccountsForBalances :many
SELECT id, currency
FROM app.money_accounts
WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]);

-- name: ListCashMovementsForAccounts :many
SELECT id, tenant_id, operation_id, account_id, line_number, direction, amount_cents,
       amount_currency, effective_on, classification, category_id, party_id, project_id,
       description, created_at
FROM app.cash_movements
WHERE tenant_id = @tenant_id AND account_id = ANY(@account_ids::uuid[])
ORDER BY effective_on, created_at, id;

-- name: ListCashMovementsForOperation :many
SELECT id, tenant_id, operation_id, account_id, line_number, direction, amount_cents,
       amount_currency, effective_on, classification, category_id, party_id, project_id,
       description, created_at
FROM app.cash_movements
WHERE tenant_id = @tenant_id AND operation_id = @operation_id
ORDER BY line_number, id;
