-- +goose Up
ALTER TABLE app.cash_movements DROP CONSTRAINT cash_movements_classification_chk;
ALTER TABLE app.cash_movements ADD CONSTRAINT cash_movements_classification_chk CHECK (classification IN (
    'opening', 'direct_income', 'direct_expense', 'internal_transfer', 'cash_count', 'customer_receipt'
));
ALTER TABLE app.cash_movements ADD CONSTRAINT cash_movements_receipt_fk_key UNIQUE (tenant_id, operation_id, account_id, id);
ALTER TABLE app.ledger_entries ADD COLUMN project_id uuid;
ALTER TABLE app.ledger_entries ADD CONSTRAINT ledger_entries_project_fk
    FOREIGN KEY (tenant_id, project_id) REFERENCES app.projects (tenant_id, id);
ALTER TABLE app.ledger_entries ADD CONSTRAINT ledger_entries_project_kind_chk CHECK (
    (kind IN ('project_base', 'project_previous_collection', 'project_adjustment') AND project_id IS NOT NULL)
    OR (kind NOT IN ('project_base', 'project_previous_collection', 'project_adjustment'))
);
CREATE INDEX ledger_entries_project_history_idx
    ON app.ledger_entries (tenant_id, project_id, effective_on, created_at, id) WHERE project_id IS NOT NULL;

ALTER TABLE app.operation_commands DROP CONSTRAINT operation_commands_kind_chk;
ALTER TABLE app.operation_commands ADD CONSTRAINT operation_commands_kind_chk CHECK (command_kind IN (
    'money_account.create', 'money_account.update', 'money_account.archive', 'money_account.restore',
    'operation.void', 'cash.income.create', 'cash.expense.create', 'cash.transfer.create', 'cash.opening.create',
    'party.opening.create', 'customer.receipt.create'
));
ALTER TABLE app.operation_commands DROP CONSTRAINT operation_commands_target_chk;
ALTER TABLE app.operation_commands ADD CONSTRAINT operation_commands_target_chk CHECK (
    target_type IN ('money_account', 'operation', 'party', 'customer_receipt')
);

CREATE TABLE app.customer_receipts (
    id uuid NOT NULL DEFAULT uuidv7(), tenant_id uuid NOT NULL, operation_id uuid NOT NULL,
    ledger_id uuid NOT NULL, project_id uuid, total_cents bigint NOT NULL, currency text NOT NULL,
    description text NOT NULL, credit_confirmed boolean NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT customer_receipts_pkey PRIMARY KEY (id),
    CONSTRAINT customer_receipts_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT customer_receipts_operation_fk FOREIGN KEY (tenant_id, operation_id) REFERENCES app.operations (tenant_id, id),
    CONSTRAINT customer_receipts_ledger_fk FOREIGN KEY (tenant_id, ledger_id) REFERENCES app.party_ledgers (tenant_id, id),
    CONSTRAINT customer_receipts_project_fk FOREIGN KEY (tenant_id, project_id) REFERENCES app.projects (tenant_id, id),
    CONSTRAINT customer_receipts_operation_key UNIQUE (tenant_id, operation_id),
    CONSTRAINT customer_receipts_id_tenant_key UNIQUE (tenant_id, id),
    CONSTRAINT customer_receipts_total_chk CHECK (total_cents BETWEEN 1 AND 9007199254740991),
    CONSTRAINT customer_receipts_currency_chk CHECK (currency IN ('ARS', 'USD')),
    CONSTRAINT customer_receipts_description_chk CHECK (char_length(description) BETWEEN 1 AND 2000)
);
CREATE INDEX customer_receipts_ledger_history_idx ON app.customer_receipts (tenant_id, ledger_id, created_at, id);
CREATE INDEX customer_receipts_project_idx ON app.customer_receipts (tenant_id, project_id) WHERE project_id IS NOT NULL;

CREATE TABLE app.settlement_parts (
    id uuid NOT NULL DEFAULT uuidv7(), tenant_id uuid NOT NULL, operation_id uuid NOT NULL,
    position smallint NOT NULL, medium text NOT NULL, account_id uuid NOT NULL, cash_movement_id uuid NOT NULL,
    cash_amount_cents bigint NOT NULL, cash_currency text NOT NULL, settlement_amount_cents bigint NOT NULL,
    settlement_currency text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT settlement_parts_pkey PRIMARY KEY (id),
    CONSTRAINT settlement_parts_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT settlement_parts_operation_fk FOREIGN KEY (tenant_id, operation_id) REFERENCES app.operations (tenant_id, id),
    CONSTRAINT settlement_parts_receipt_fk FOREIGN KEY (tenant_id, operation_id) REFERENCES app.customer_receipts (tenant_id, operation_id),
    CONSTRAINT settlement_parts_account_fk FOREIGN KEY (tenant_id, account_id) REFERENCES app.money_accounts (tenant_id, id),
    CONSTRAINT settlement_parts_movement_fk FOREIGN KEY (tenant_id, operation_id, account_id, cash_movement_id) REFERENCES app.cash_movements (tenant_id, operation_id, account_id, id),
    CONSTRAINT settlement_parts_position_key UNIQUE (tenant_id, operation_id, position),
    CONSTRAINT settlement_parts_operation_account_key UNIQUE (tenant_id, operation_id, account_id),
    CONSTRAINT settlement_parts_movement_key UNIQUE (tenant_id, cash_movement_id),
    CONSTRAINT settlement_parts_position_chk CHECK (position BETWEEN 1 AND 20),
    CONSTRAINT settlement_parts_medium_chk CHECK (medium = 'money_account'),
    CONSTRAINT settlement_parts_amount_chk CHECK (cash_amount_cents BETWEEN 1 AND 9007199254740991 AND settlement_amount_cents BETWEEN 1 AND 9007199254740991),
    CONSTRAINT settlement_parts_currency_chk CHECK (cash_currency IN ('ARS', 'USD') AND settlement_currency IN ('ARS', 'USD')),
    CONSTRAINT settlement_parts_currency_equivalent_chk CHECK (cash_currency <> settlement_currency OR cash_amount_cents = settlement_amount_cents)
);
ALTER TABLE app.customer_receipts ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.customer_receipts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.customer_receipts FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id())) WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));
ALTER TABLE app.settlement_parts ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.settlement_parts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.settlement_parts FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id())) WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));

-- +goose Down
ALTER TABLE app.customer_receipts NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.customer_receipts DISABLE ROW LEVEL SECURITY;
ALTER TABLE app.settlement_parts NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.settlement_parts DISABLE ROW LEVEL SECURITY;
ALTER TABLE app.ledger_entries NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.ledger_entries DISABLE ROW LEVEL SECURITY;
ALTER TABLE app.operations NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.operations DISABLE ROW LEVEL SECURITY;
ALTER TABLE app.operation_commands NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.operation_commands DISABLE ROW LEVEL SECURITY;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM app.settlement_parts) OR EXISTS (SELECT 1 FROM app.customer_receipts)
       OR EXISTS (SELECT 1 FROM app.ledger_entries WHERE kind = 'customer_receipt')
       OR EXISTS (SELECT 1 FROM app.operations WHERE owner = 'ledger' AND kind = 'customer_receipt')
       OR EXISTS (SELECT 1 FROM app.operation_commands WHERE command_kind = 'customer.receipt.create') THEN
        RAISE EXCEPTION 'cannot roll back migration 00023 while customer receipt facts exist';
    END IF;
END;
$$;
-- +goose StatementEnd
ALTER TABLE app.customer_receipts ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.customer_receipts FORCE ROW LEVEL SECURITY;
ALTER TABLE app.settlement_parts ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.settlement_parts FORCE ROW LEVEL SECURITY;
ALTER TABLE app.ledger_entries ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.ledger_entries FORCE ROW LEVEL SECURITY;
ALTER TABLE app.operations ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.operations FORCE ROW LEVEL SECURITY;
ALTER TABLE app.operation_commands ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.operation_commands FORCE ROW LEVEL SECURITY;
DROP TABLE app.settlement_parts;
DROP TABLE app.customer_receipts;
ALTER TABLE app.cash_movements DROP CONSTRAINT cash_movements_receipt_fk_key;
ALTER TABLE app.cash_movements DROP CONSTRAINT cash_movements_classification_chk;
ALTER TABLE app.cash_movements ADD CONSTRAINT cash_movements_classification_chk CHECK (classification IN ('opening', 'direct_income', 'direct_expense', 'internal_transfer', 'cash_count'));
DROP INDEX app.ledger_entries_project_history_idx;
ALTER TABLE app.ledger_entries DROP CONSTRAINT ledger_entries_project_kind_chk;
ALTER TABLE app.ledger_entries DROP CONSTRAINT ledger_entries_project_fk;
ALTER TABLE app.ledger_entries DROP COLUMN project_id;
ALTER TABLE app.ledger_entries ADD CONSTRAINT ledger_entries_kind_chk CHECK (kind IN ('party_opening', 'customer_receipt'));
ALTER TABLE app.operation_commands DROP CONSTRAINT operation_commands_kind_chk;
ALTER TABLE app.operation_commands ADD CONSTRAINT operation_commands_kind_chk CHECK (command_kind IN (
    'money_account.create', 'money_account.update', 'money_account.archive', 'money_account.restore',
    'operation.void', 'cash.income.create', 'cash.expense.create', 'cash.transfer.create', 'cash.opening.create',
    'party.opening.create'
));
ALTER TABLE app.operation_commands DROP CONSTRAINT operation_commands_target_chk;
ALTER TABLE app.operation_commands ADD CONSTRAINT operation_commands_target_chk CHECK (
    target_type IN ('money_account', 'operation', 'party')
);
