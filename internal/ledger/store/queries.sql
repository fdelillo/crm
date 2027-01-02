-- name: LockPartyRole :one
SELECT party_id, role, removed_at
FROM app.party_roles
WHERE tenant_id = @tenant_id AND party_id = @party_id AND role = @role
FOR NO KEY UPDATE;

-- name: GetPartyRole :one
SELECT party_id, role, removed_at
FROM app.party_roles
WHERE tenant_id = @tenant_id AND party_id = @party_id AND role = @role;

-- name: EnsureLedger :one
INSERT INTO app.party_ledgers (tenant_id, party_id, role, currency)
VALUES (@tenant_id, @party_id, @role, @currency)
RETURNING id, tenant_id, party_id, role, currency, created_at;

-- name: InsertOpening :one
INSERT INTO app.party_openings (tenant_id, operation_id, ledger_id, signed_balance_cents, currency,
    effective_on, description, residual_confirmed)
VALUES (@tenant_id, @operation_id, @ledger_id, @signed_balance_cents, @currency, @effective_on, @description, true)
RETURNING id, tenant_id, operation_id, ledger_id, signed_balance_cents, currency, effective_on,
    description, residual_confirmed, created_at;

-- name: InsertEntry :one
INSERT INTO app.ledger_entries (tenant_id, ledger_id, operation_id, line_number, kind, source_id,
    signed_amount_cents, currency, effective_on, description, project_id)
VALUES (@tenant_id, @ledger_id, @operation_id, @line_number, @kind, @source_id, @signed_amount_cents, @currency, @effective_on, @description, @project_id)
RETURNING id, tenant_id, ledger_id, operation_id, line_number, kind, source_id, signed_amount_cents,
    currency, effective_on, description, created_at, project_id;

-- name: InsertCustomerReceipt :one
INSERT INTO app.customer_receipts (tenant_id, operation_id, ledger_id, project_id, total_cents, currency, description, credit_confirmed)
VALUES (@tenant_id, @operation_id, @ledger_id, @project_id, @total_cents, @currency, @description, @credit_confirmed)
RETURNING id, tenant_id, operation_id, ledger_id, project_id, total_cents, currency, description, credit_confirmed, created_at;

-- name: InsertSettlementPart :one
INSERT INTO app.settlement_parts (tenant_id, operation_id, position, medium, account_id, cash_movement_id,
    cash_amount_cents, cash_currency, settlement_amount_cents, settlement_currency)
VALUES (@tenant_id, @operation_id, @position, 'money_account', @account_id, @cash_movement_id,
    @cash_amount_cents, @cash_currency, @settlement_amount_cents, @settlement_currency)
RETURNING id, tenant_id, operation_id, position, medium, account_id, cash_movement_id,
    cash_amount_cents, cash_currency, settlement_amount_cents, settlement_currency, created_at;

-- name: GetCustomerReceipt :one
SELECT cr.id, cr.tenant_id, cr.operation_id, cr.ledger_id, pl.party_id, cr.project_id,
    cr.total_cents, cr.currency, cr.description, cr.credit_confirmed, cr.created_at
FROM app.customer_receipts cr
JOIN app.party_ledgers pl ON pl.tenant_id = cr.tenant_id AND pl.id = cr.ledger_id
WHERE cr.tenant_id = @tenant_id AND cr.id = @id;

-- name: GetVoidReferenceByOperation :one
SELECT pl.party_id, pl.role, pl.id AS ledger_id
FROM app.party_openings po
JOIN app.party_ledgers pl ON pl.tenant_id = po.tenant_id AND pl.id = po.ledger_id
WHERE po.tenant_id = @tenant_id AND po.operation_id = @operation_id
UNION ALL
SELECT pl.party_id, pl.role, pl.id AS ledger_id
FROM app.customer_receipts cr
JOIN app.party_ledgers pl ON pl.tenant_id = cr.tenant_id AND pl.id = cr.ledger_id
WHERE cr.tenant_id = @tenant_id AND cr.operation_id = @operation_id;

-- name: ListSettlementParts :many
SELECT id, tenant_id, operation_id, position, medium, account_id, cash_movement_id,
    cash_amount_cents, cash_currency, settlement_amount_cents, settlement_currency, created_at
FROM app.settlement_parts
WHERE tenant_id = @tenant_id AND operation_id = @operation_id
ORDER BY position;

-- name: ListLedgerBalanceEntries :many
SELECT operation_id, signed_amount_cents
FROM app.ledger_entries
WHERE tenant_id = @tenant_id AND ledger_id = @ledger_id AND currency = @currency
ORDER BY effective_on, created_at, id;

-- name: ListOpeningsForLedger :many
SELECT id, operation_id
FROM app.party_openings
WHERE tenant_id = @tenant_id AND ledger_id = @ledger_id AND currency = @currency
ORDER BY created_at, id;

-- name: ListLedgerEntries :many
SELECT e.id, e.tenant_id, e.ledger_id, e.operation_id, e.line_number, e.kind, e.source_id,
    e.signed_amount_cents, e.currency, e.effective_on, e.description, e.created_at
FROM app.ledger_entries e
WHERE e.tenant_id = @tenant_id AND e.ledger_id = @ledger_id
ORDER BY e.effective_on, e.created_at, e.id
LIMIT 20001;

-- name: ListLedgerEntriesForValidation :many
SELECT e.id, e.tenant_id, e.ledger_id, e.operation_id, e.line_number, e.kind, e.source_id,
    e.signed_amount_cents, e.currency, e.effective_on, e.description, e.created_at
FROM app.ledger_entries e
WHERE e.tenant_id = @tenant_id AND e.ledger_id = @ledger_id
ORDER BY e.effective_on, e.created_at, e.id;

-- name: ListLedgersForParty :many
SELECT id, tenant_id, party_id, role, currency, created_at
FROM app.party_ledgers
WHERE tenant_id = @tenant_id AND party_id = @party_id AND role = @role
ORDER BY currency;

-- name: GetOpeningByEntrySource :one
SELECT id, operation_id, signed_balance_cents, currency, effective_on, description
FROM app.party_openings
WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListOpeningPayables :many
SELECT po.id, po.operation_id, abs(po.signed_balance_cents)::bigint AS amount_cents,
    po.currency, po.effective_on, po.created_at
FROM app.party_openings po
JOIN app.party_ledgers pl ON pl.tenant_id = po.tenant_id AND pl.id = po.ledger_id
WHERE po.tenant_id = @tenant_id AND po.ledger_id = @ledger_id AND pl.role = 'supplier'
    AND po.signed_balance_cents < 0 AND (@as_of::date IS NULL OR po.effective_on <= @as_of::date)
ORDER BY po.currency;

-- name: GetOperationSource :one
SELECT pl.party_id, pl.role, po.description, po.id, po.effective_on
FROM app.party_openings po
JOIN app.party_ledgers pl ON pl.tenant_id = po.tenant_id AND pl.id = po.ledger_id
WHERE po.tenant_id = @tenant_id AND po.operation_id = @operation_id
UNION ALL
SELECT pl.party_id, pl.role, cr.description, cr.id, op.effective_on
FROM app.customer_receipts cr
JOIN app.party_ledgers pl ON pl.tenant_id = cr.tenant_id AND pl.id = cr.ledger_id
JOIN app.operations op ON op.tenant_id = cr.tenant_id AND op.id = cr.operation_id
WHERE cr.tenant_id = @tenant_id AND cr.operation_id = @operation_id;

-- name: ListOperationEntries :many
-- The running balance of each row is the sum of the active entries of its book up to it.
SELECT e.id, e.operation_id, e.kind, e.source_id, e.signed_amount_cents, e.currency, e.effective_on,
    e.created_at, e.description, e.project_id,
    (SELECT COALESCE(SUM(prior.signed_amount_cents), 0)
        FROM app.ledger_entries prior
        LEFT JOIN app.operation_voids ov ON ov.tenant_id = prior.tenant_id AND ov.operation_id = prior.operation_id
        WHERE prior.tenant_id = e.tenant_id AND prior.ledger_id = e.ledger_id AND prior.currency = e.currency
            AND ov.id IS NULL
            AND (prior.effective_on, prior.created_at, prior.id) <= (e.effective_on, e.created_at, e.id))::text AS running_balance
FROM app.ledger_entries e
JOIN app.party_ledgers pl ON pl.tenant_id = e.tenant_id AND pl.id = e.ledger_id
WHERE e.tenant_id = @tenant_id AND e.operation_id = @operation_id AND pl.party_id = @party_id AND pl.role = @role
ORDER BY e.effective_on, e.created_at, e.id;
