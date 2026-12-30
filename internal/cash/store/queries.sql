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

-- name: IncrementAccountActivity :one
UPDATE app.money_accounts SET activity_revision = activity_revision + 1, updated_at = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING id, tenant_id, name, type, currency, system_key, opening_date, revision, activity_revision,
          archived_at, created_at, updated_at, created_by;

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
ORDER BY account_id, line_number, id;
