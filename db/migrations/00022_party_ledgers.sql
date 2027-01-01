-- +goose Up
-- First 007 slice: role ledgers and residual openings. Facts are append-only; a shared
-- operation tombstone controls their current validity (ADR-045, data-model §3.1–3.3).
ALTER TABLE app.operations DROP CONSTRAINT operations_owner_kind_chk;
ALTER TABLE app.operations ADD CONSTRAINT operations_owner_kind_chk CHECK (
    (owner = 'cash' AND kind IN ('opening', 'direct_income', 'direct_expense', 'transfer', 'cash_count'))
    OR (owner = 'ledger' AND kind IN ('party_opening', 'customer_receipt'))
);

ALTER TABLE app.operation_commands DROP CONSTRAINT operation_commands_target_chk;
ALTER TABLE app.operation_commands ADD CONSTRAINT operation_commands_target_chk CHECK (
    target_type IN ('money_account', 'operation', 'party')
);
ALTER TABLE app.operation_commands DROP CONSTRAINT operation_commands_kind_chk;
ALTER TABLE app.operation_commands ADD CONSTRAINT operation_commands_kind_chk CHECK (command_kind IN (
    'money_account.create', 'money_account.update', 'money_account.archive', 'money_account.restore',
    'operation.void', 'cash.income.create', 'cash.expense.create', 'cash.transfer.create', 'cash.opening.create',
    'party.opening.create', 'customer.receipt.create'
));

CREATE TABLE app.party_ledgers (
    id uuid NOT NULL DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    party_id uuid NOT NULL,
    role text NOT NULL,
    currency text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT party_ledgers_pkey PRIMARY KEY (id),
    CONSTRAINT party_ledgers_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT party_ledgers_tenant_id_key UNIQUE (tenant_id, id),
    CONSTRAINT party_ledgers_party_role_fk FOREIGN KEY (tenant_id, party_id, role)
        REFERENCES app.party_roles (tenant_id, party_id, role),
    CONSTRAINT party_ledgers_currency_chk CHECK (currency IN ('ARS', 'USD')),
    CONSTRAINT party_ledgers_role_chk CHECK (role IN ('customer', 'supplier', 'employee', 'partner')),
    CONSTRAINT party_ledgers_party_role_currency_key UNIQUE (tenant_id, party_id, role, currency)
);

CREATE TABLE app.ledger_entries (
    id uuid NOT NULL DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    ledger_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    line_number smallint NOT NULL,
    kind text NOT NULL,
    source_id uuid NOT NULL,
    signed_amount_cents bigint NOT NULL,
    currency text NOT NULL,
    effective_on date NOT NULL,
    description text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT ledger_entries_pkey PRIMARY KEY (id),
    CONSTRAINT ledger_entries_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT ledger_entries_ledger_fk FOREIGN KEY (tenant_id, ledger_id) REFERENCES app.party_ledgers (tenant_id, id),
    CONSTRAINT ledger_entries_operation_fk FOREIGN KEY (tenant_id, operation_id) REFERENCES app.operations (tenant_id, id),
    CONSTRAINT ledger_entries_line_key UNIQUE (tenant_id, operation_id, line_number),
    CONSTRAINT ledger_entries_line_chk CHECK (line_number > 0),
    CONSTRAINT ledger_entries_amount_chk CHECK (signed_amount_cents BETWEEN -9007199254740991 AND 9007199254740991 AND signed_amount_cents <> 0),
    CONSTRAINT ledger_entries_currency_chk CHECK (currency IN ('ARS', 'USD')),
    CONSTRAINT ledger_entries_kind_chk CHECK (kind IN ('party_opening', 'customer_receipt')),
    CONSTRAINT ledger_entries_description_chk CHECK (char_length(description) BETWEEN 1 AND 2000)
);
CREATE INDEX ledger_entries_history_idx ON app.ledger_entries (tenant_id, ledger_id, effective_on, created_at, id);
CREATE INDEX ledger_entries_operation_idx ON app.ledger_entries (tenant_id, operation_id);

CREATE TABLE app.party_openings (
    id uuid NOT NULL DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    ledger_id uuid NOT NULL,
    signed_balance_cents bigint NOT NULL,
    currency text NOT NULL,
    effective_on date NOT NULL,
    description text NOT NULL,
    residual_confirmed boolean NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT party_openings_pkey PRIMARY KEY (id),
    CONSTRAINT party_openings_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT party_openings_operation_fk FOREIGN KEY (tenant_id, operation_id) REFERENCES app.operations (tenant_id, id),
    CONSTRAINT party_openings_ledger_fk FOREIGN KEY (tenant_id, ledger_id) REFERENCES app.party_ledgers (tenant_id, id),
    CONSTRAINT party_openings_operation_key UNIQUE (tenant_id, operation_id),
    CONSTRAINT party_openings_amount_chk CHECK (signed_balance_cents BETWEEN -9007199254740991 AND 9007199254740991 AND signed_balance_cents <> 0),
    CONSTRAINT party_openings_currency_chk CHECK (currency IN ('ARS', 'USD')),
    CONSTRAINT party_openings_description_chk CHECK (char_length(description) BETWEEN 1 AND 2000),
    CONSTRAINT party_openings_residual_chk CHECK (residual_confirmed)
);

ALTER TABLE app.party_ledgers ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.party_ledgers FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.party_ledgers FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id())) WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));
ALTER TABLE app.ledger_entries ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.ledger_entries FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.ledger_entries FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id())) WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));
ALTER TABLE app.party_openings ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.party_openings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.party_openings FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id())) WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));

-- crm_tenant receives SELECT and INSERT from the default privileges in 00001. No UPDATE or
-- DELETE grant is added: openings and entries are append-only and operation_voids is the tombstone.

-- +goose Down
-- The owner is subject to FORCE RLS: lift it so that the guard sees every company's rows.
ALTER TABLE app.party_openings NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.ledger_entries NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.party_ledgers NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.operations NO FORCE ROW LEVEL SECURITY;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM app.party_openings)
       OR EXISTS (SELECT 1 FROM app.ledger_entries)
       OR EXISTS (SELECT 1 FROM app.party_ledgers)
       OR EXISTS (SELECT 1 FROM app.operations WHERE owner = 'ledger') THEN
        RAISE EXCEPTION 'cannot roll back migration 00022 while party ledger data exists';
    END IF;
END;
$$;
-- +goose StatementEnd
ALTER TABLE app.operations FORCE ROW LEVEL SECURITY;
DROP TABLE app.party_openings;
DROP TABLE app.ledger_entries;
DROP TABLE app.party_ledgers;
ALTER TABLE app.operations DROP CONSTRAINT operations_owner_kind_chk;
ALTER TABLE app.operations ADD CONSTRAINT operations_owner_kind_chk CHECK (
    owner = 'cash' AND kind IN ('opening', 'direct_income', 'direct_expense', 'transfer', 'cash_count')
);
ALTER TABLE app.operation_commands DROP CONSTRAINT operation_commands_kind_chk;
ALTER TABLE app.operation_commands ADD CONSTRAINT operation_commands_kind_chk CHECK (
    command_kind IN ('money_account.create', 'money_account.update', 'money_account.archive',
        'money_account.restore', 'operation.void', 'cash.income.create', 'cash.expense.create',
        'cash.transfer.create', 'cash.opening.create')
);
ALTER TABLE app.operation_commands DROP CONSTRAINT operation_commands_target_chk;
ALTER TABLE app.operation_commands ADD CONSTRAINT operation_commands_target_chk CHECK (
    target_type IN ('money_account', 'operation')
);
