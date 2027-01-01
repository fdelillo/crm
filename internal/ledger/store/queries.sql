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
    signed_amount_cents, currency, effective_on, description)
VALUES (@tenant_id, @ledger_id, @operation_id, @line_number, @kind, @source_id, @signed_amount_cents, @currency, @effective_on, @description)
RETURNING id, tenant_id, ledger_id, operation_id, line_number, kind, source_id, signed_amount_cents,
    currency, effective_on, description, created_at;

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
