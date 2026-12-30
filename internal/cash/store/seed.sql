-- name: SeedCashBook :exec
INSERT INTO app.cash_books (tenant_id) VALUES (@tenant_id)
ON CONFLICT (tenant_id) DO NOTHING;

-- name: SeedDefaultCashAccount :exec
INSERT INTO app.money_accounts (tenant_id, name, type, currency, system_key, opening_date)
VALUES (@tenant_id, 'Caja efectivo', 'cash', @currency, 'default_cash', NULL)
ON CONFLICT (tenant_id, system_key) WHERE system_key IS NOT NULL DO NOTHING;
