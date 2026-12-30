-- +goose Up
-- Shared operation identity and the first cash account slice (006, ADR-042–044).
CREATE TABLE app.operations (
    id uuid NOT NULL DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    owner text NOT NULL,
    kind text NOT NULL,
    effective_on date NOT NULL,
    actor_user_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT operations_pkey PRIMARY KEY (id),
    CONSTRAINT operations_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT operations_tenant_id_key UNIQUE (tenant_id, id),
    CONSTRAINT operations_tenant_owner_id_key UNIQUE (tenant_id, owner, id),
    CONSTRAINT operations_actor_fk FOREIGN KEY (tenant_id, actor_user_id) REFERENCES app.users (tenant_id, id),
    CONSTRAINT operations_owner_kind_chk CHECK (
        (owner = 'cash' AND kind IN ('opening', 'direct_income', 'direct_expense', 'transfer', 'cash_count'))
    )
);
CREATE INDEX operations_created_idx ON app.operations (tenant_id, created_at, id);

CREATE TABLE app.operation_voids (
    id uuid NOT NULL DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    actor_user_id uuid NOT NULL,
    reason text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT operation_voids_pkey PRIMARY KEY (id),
    CONSTRAINT operation_voids_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT operation_voids_operation_fk FOREIGN KEY (tenant_id, operation_id) REFERENCES app.operations (tenant_id, id),
    CONSTRAINT operation_voids_actor_fk FOREIGN KEY (tenant_id, actor_user_id) REFERENCES app.users (tenant_id, id),
    CONSTRAINT operation_voids_once UNIQUE (tenant_id, operation_id),
    CONSTRAINT operation_voids_reason_chk CHECK (char_length(reason) BETWEEN 1 AND 2000)
);

CREATE TABLE app.operation_commands (
    id uuid NOT NULL DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    request_id uuid NOT NULL,
    actor_user_id uuid NOT NULL,
    command_kind text NOT NULL,
    target_type text NOT NULL,
    target_id uuid NOT NULL,
    operation_id uuid,
    fingerprint_version smallint NOT NULL,
    fingerprint bytea NOT NULL,
    receipt jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT operation_commands_pkey PRIMARY KEY (id),
    CONSTRAINT operation_commands_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT operation_commands_actor_fk FOREIGN KEY (tenant_id, actor_user_id) REFERENCES app.users (tenant_id, id),
    CONSTRAINT operation_commands_operation_fk FOREIGN KEY (tenant_id, operation_id) REFERENCES app.operations (tenant_id, id),
    CONSTRAINT operation_commands_request_key UNIQUE (tenant_id, request_id),
    CONSTRAINT operation_commands_kind_chk CHECK (command_kind IN ('money_account.create', 'operation.void')),
    CONSTRAINT operation_commands_target_chk CHECK (target_type IN ('money_account', 'operation')),
    CONSTRAINT operation_commands_fingerprint_chk CHECK (fingerprint_version = 1 AND octet_length(fingerprint) = 32),
    CONSTRAINT operation_commands_receipt_chk CHECK (jsonb_typeof(receipt) = 'object')
);

CREATE TABLE app.cash_books (
    tenant_id uuid NOT NULL,
    lock_anchor boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT cash_books_pkey PRIMARY KEY (tenant_id),
    CONSTRAINT cash_books_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT cash_books_anchor_chk CHECK (lock_anchor)
);

CREATE TABLE app.money_accounts (
    id uuid NOT NULL DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    name text NOT NULL,
    type text NOT NULL,
    currency text NOT NULL,
    system_key text,
    opening_date date,
    revision bigint NOT NULL DEFAULT 1,
    activity_revision bigint NOT NULL DEFAULT 1,
    archived_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by uuid,
    CONSTRAINT money_accounts_pkey PRIMARY KEY (id),
    CONSTRAINT money_accounts_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT money_accounts_tenant_id_key UNIQUE (tenant_id, id),
    CONSTRAINT money_accounts_actor_fk FOREIGN KEY (tenant_id, created_by) REFERENCES app.users (tenant_id, id),
    CONSTRAINT money_accounts_type_chk CHECK (type IN ('cash', 'bank', 'wallet', 'other')),
    CONSTRAINT money_accounts_currency_chk CHECK (currency IN ('ARS', 'USD')),
    CONSTRAINT money_accounts_system_key_chk CHECK (system_key IS NULL OR system_key = 'default_cash'),
    CONSTRAINT money_accounts_opening_key_chk CHECK ((opening_date IS NULL) = (system_key IS NOT DISTINCT FROM 'default_cash')),
    CONSTRAINT money_accounts_name_chk CHECK (name = btrim(name) AND char_length(name) BETWEEN 1 AND 120),
    CONSTRAINT money_accounts_revision_chk CHECK (revision BETWEEN 1 AND 9007199254740991),
    CONSTRAINT money_accounts_activity_revision_chk CHECK (activity_revision BETWEEN 1 AND 9007199254740991)
);
CREATE UNIQUE INDEX money_accounts_active_name_key ON app.money_accounts (tenant_id, lower(name)) WHERE archived_at IS NULL;
CREATE UNIQUE INDEX money_accounts_system_key ON app.money_accounts (tenant_id, system_key) WHERE system_key IS NOT NULL;
CREATE INDEX money_accounts_panel_idx ON app.money_accounts (tenant_id, archived_at, lower(name), id);

CREATE TABLE app.cash_openings (
    id uuid NOT NULL DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    account_id uuid NOT NULL,
    signed_balance_cents bigint NOT NULL,
    currency text NOT NULL,
    effective_on date NOT NULL,
    CONSTRAINT cash_openings_pkey PRIMARY KEY (id),
    CONSTRAINT cash_openings_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT cash_openings_operation_fk FOREIGN KEY (tenant_id, operation_id) REFERENCES app.operations (tenant_id, id),
    CONSTRAINT cash_openings_account_fk FOREIGN KEY (tenant_id, account_id) REFERENCES app.money_accounts (tenant_id, id),
    CONSTRAINT cash_openings_operation_key UNIQUE (tenant_id, operation_id),
    CONSTRAINT cash_openings_currency_chk CHECK (currency IN ('ARS', 'USD')),
    CONSTRAINT cash_openings_amount_chk CHECK (signed_balance_cents BETWEEN -9007199254740991 AND 9007199254740991)
);
CREATE INDEX cash_openings_account_idx ON app.cash_openings (tenant_id, account_id, effective_on, id);

CREATE TABLE app.cash_movements (
    id uuid NOT NULL DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    account_id uuid NOT NULL,
    line_number integer NOT NULL,
    direction text NOT NULL,
    amount_cents bigint NOT NULL,
    amount_currency text NOT NULL,
    effective_on date NOT NULL,
    classification text NOT NULL,
    category_id uuid,
    party_id uuid,
    project_id uuid,
    description text,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT cash_movements_pkey PRIMARY KEY (id),
    CONSTRAINT cash_movements_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT cash_movements_operation_fk FOREIGN KEY (tenant_id, operation_id) REFERENCES app.operations (tenant_id, id),
    CONSTRAINT cash_movements_account_fk FOREIGN KEY (tenant_id, account_id) REFERENCES app.money_accounts (tenant_id, id),
    CONSTRAINT cash_movements_category_fk FOREIGN KEY (tenant_id, category_id) REFERENCES app.categories (tenant_id, id),
    CONSTRAINT cash_movements_party_fk FOREIGN KEY (tenant_id, party_id) REFERENCES app.parties (tenant_id, id),
    CONSTRAINT cash_movements_project_fk FOREIGN KEY (tenant_id, project_id) REFERENCES app.projects (tenant_id, id),
    CONSTRAINT cash_movements_line_key UNIQUE (tenant_id, operation_id, line_number),
    CONSTRAINT cash_movements_line_chk CHECK (line_number BETWEEN 1 AND 1000),
    CONSTRAINT cash_movements_direction_chk CHECK (direction IN ('in', 'out')),
    CONSTRAINT cash_movements_amount_chk CHECK (amount_cents BETWEEN 1 AND 9007199254740991),
    CONSTRAINT cash_movements_currency_chk CHECK (amount_currency IN ('ARS', 'USD')),
    CONSTRAINT cash_movements_classification_chk CHECK (classification IN ('opening', 'direct_income', 'direct_expense', 'internal_transfer', 'cash_count')),
    CONSTRAINT cash_movements_description_chk CHECK (char_length(description) BETWEEN 1 AND 2000)
);
CREATE INDEX cash_movements_history_idx ON app.cash_movements (tenant_id, account_id, effective_on, created_at, id);
CREATE INDEX cash_movements_operation_idx ON app.cash_movements (tenant_id, operation_id);

-- +goose StatementBegin
ALTER TABLE app.tenants NO FORCE ROW LEVEL SECURITY;
DO $$
DECLARE t record;
BEGIN
    FOR t IN SELECT id, base_currency FROM app.tenants LOOP
        INSERT INTO app.cash_books (tenant_id) VALUES (t.id) ON CONFLICT DO NOTHING;
        INSERT INTO app.money_accounts (tenant_id, name, type, currency, system_key, opening_date)
        VALUES (t.id, 'Caja efectivo', 'cash', t.base_currency, 'default_cash', NULL)
        ON CONFLICT (tenant_id, system_key) WHERE system_key IS NOT NULL DO NOTHING;
    END LOOP;
END $$;
-- +goose StatementEnd
ALTER TABLE app.tenants FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
DECLARE tbl text;
BEGIN
    FOREACH tbl IN ARRAY ARRAY['operations', 'operation_voids', 'operation_commands', 'cash_books', 'money_accounts', 'cash_openings', 'cash_movements'] LOOP
        EXECUTE format('ALTER TABLE app.%I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('ALTER TABLE app.%I FORCE ROW LEVEL SECURITY', tbl);
        EXECUTE format('CREATE POLICY tenant_isolation ON app.%I FOR ALL TO PUBLIC USING (tenant_id = (SELECT app.current_tenant_id())) WITH CHECK (tenant_id = (SELECT app.current_tenant_id()))', tbl);
    END LOOP;
END $$;
-- +goose StatementEnd

GRANT UPDATE (lock_anchor) ON app.cash_books TO crm_tenant;
GRANT UPDATE (name, type, currency, revision, activity_revision, archived_at, updated_at) ON app.money_accounts TO crm_tenant;

-- +goose Down
DROP TABLE app.cash_movements;
DROP TABLE app.cash_openings;
DROP TABLE app.money_accounts;
DROP TABLE app.cash_books;
DROP TABLE app.operation_commands;
DROP TABLE app.operation_voids;
DROP TABLE app.operations;
