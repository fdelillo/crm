-- +goose Up
ALTER TABLE app.operations DROP CONSTRAINT operations_owner_kind_chk;
ALTER TABLE app.operations ADD CONSTRAINT operations_owner_kind_chk CHECK (
    (owner = 'cash' AND kind IN ('opening', 'direct_income', 'direct_expense', 'transfer', 'cash_count'))
    OR (owner = 'ledger' AND kind IN ('party_opening', 'customer_receipt', 'supplier_purchase', 'cash_purchase', 'supplier_payment', 'supplier_credit_application', 'employee_charge', 'employee_payment', 'direct_employee_payment', 'partner_contribution', 'partner_withdrawal'))
);
ALTER TABLE app.operation_commands DROP CONSTRAINT operation_commands_kind_chk;
ALTER TABLE app.operation_commands ADD CONSTRAINT operation_commands_kind_chk CHECK (command_kind IN (
    'money_account.create', 'money_account.update', 'money_account.archive', 'money_account.restore',
    'operation.void', 'cash.income.create', 'cash.expense.create', 'cash.transfer.create', 'cash.opening.create',
    'party.opening.create', 'customer.receipt.create', 'supplier.purchase.create', 'supplier.payment.create',
    'supplier.credit_application.create', 'employee.charge.create', 'employee.payment.create', 'partner.movement.create'
));
ALTER TABLE app.operation_commands DROP CONSTRAINT operation_commands_target_chk;
ALTER TABLE app.operation_commands ADD CONSTRAINT operation_commands_target_chk CHECK (
    target_type IN ('money_account', 'operation', 'party', 'customer_receipt', 'purchase', 'cash_purchase', 'supplier_payment', 'supplier_credit_application', 'employee_charge', 'employee_payment', 'partner_movement')
);
ALTER TABLE app.ledger_entries DROP CONSTRAINT ledger_entries_kind_chk;
ALTER TABLE app.ledger_entries ADD CONSTRAINT ledger_entries_kind_chk CHECK (kind IN (
    'party_opening', 'customer_receipt', 'supplier_purchase', 'cash_purchase', 'supplier_payment', 'employee_charge', 'employee_payment', 'partner_contribution', 'partner_withdrawal', 'project_base', 'project_previous_collection', 'project_adjustment'
));

CREATE TABLE app.purchases (
    id uuid NOT NULL DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    ledger_id uuid NOT NULL,
    total_cents bigint NOT NULL,
    currency text NOT NULL,
    category_id uuid NOT NULL,
    receipt_number text,
    due_on date,
    description text NOT NULL,
    effective_on date NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT purchases_pkey PRIMARY KEY (id),
    CONSTRAINT purchases_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT purchases_operation_fk FOREIGN KEY (tenant_id, operation_id) REFERENCES app.operations (tenant_id, id),
    CONSTRAINT purchases_ledger_fk FOREIGN KEY (tenant_id, ledger_id) REFERENCES app.party_ledgers (tenant_id, id),
    CONSTRAINT purchases_category_fk FOREIGN KEY (tenant_id, category_id) REFERENCES app.categories (tenant_id, id),
    CONSTRAINT purchases_operation_key UNIQUE (tenant_id, operation_id),
    CONSTRAINT purchases_id_tenant_key UNIQUE (tenant_id, id),
    CONSTRAINT purchases_amount_chk CHECK (total_cents BETWEEN 1 AND 9007199254740991),
    CONSTRAINT purchases_currency_chk CHECK (currency IN ('ARS', 'USD')),
    CONSTRAINT purchases_receipt_number_chk CHECK (receipt_number IS NULL OR char_length(receipt_number) <= 120),
    CONSTRAINT purchases_description_chk CHECK (char_length(description) BETWEEN 1 AND 2000)
);
CREATE INDEX purchases_ledger_history_idx ON app.purchases (tenant_id, ledger_id, effective_on, created_at, id);
CREATE INDEX purchases_operation_idx ON app.purchases (tenant_id, operation_id);

-- The cost source table is schema-only in this tranche; the employee-charge route arrives later.
CREATE TABLE app.employee_charges (
    id uuid NOT NULL DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    ledger_id uuid NOT NULL,
    total_cents bigint NOT NULL,
    currency text NOT NULL,
    category_id uuid NOT NULL,
    description text NOT NULL,
    effective_on date NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT employee_charges_pkey PRIMARY KEY (id),
    CONSTRAINT employee_charges_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT employee_charges_operation_fk FOREIGN KEY (tenant_id, operation_id) REFERENCES app.operations (tenant_id, id),
    CONSTRAINT employee_charges_ledger_fk FOREIGN KEY (tenant_id, ledger_id) REFERENCES app.party_ledgers (tenant_id, id),
    CONSTRAINT employee_charges_category_fk FOREIGN KEY (tenant_id, category_id) REFERENCES app.categories (tenant_id, id),
    CONSTRAINT employee_charges_operation_key UNIQUE (tenant_id, operation_id),
    CONSTRAINT employee_charges_id_tenant_key UNIQUE (tenant_id, id),
    CONSTRAINT employee_charges_amount_chk CHECK (total_cents BETWEEN 1 AND 9007199254740991),
    CONSTRAINT employee_charges_currency_chk CHECK (currency IN ('ARS', 'USD')),
    CONSTRAINT employee_charges_description_chk CHECK (char_length(description) BETWEEN 1 AND 2000)
);
CREATE INDEX employee_charges_ledger_history_idx ON app.employee_charges (tenant_id, ledger_id, effective_on, created_at, id);
CREATE INDEX employee_charges_operation_idx ON app.employee_charges (tenant_id, operation_id);

CREATE TABLE app.ledger_cost_allocations (
    id uuid NOT NULL DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    project_id uuid NOT NULL,
    origin_kind text NOT NULL,
    purchase_id uuid,
    employee_charge_id uuid,
    amount_cents bigint NOT NULL,
    currency text NOT NULL,
    mode text NOT NULL,
    basis_points integer,
    effective_on date NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT ledger_cost_allocations_pkey PRIMARY KEY (id),
    CONSTRAINT ledger_cost_allocations_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT ledger_cost_allocations_operation_fk FOREIGN KEY (tenant_id, operation_id) REFERENCES app.operations (tenant_id, id),
    CONSTRAINT ledger_cost_allocations_project_fk FOREIGN KEY (tenant_id, project_id) REFERENCES app.projects (tenant_id, id),
    CONSTRAINT ledger_cost_allocations_purchase_fk FOREIGN KEY (tenant_id, purchase_id) REFERENCES app.purchases (tenant_id, id),
    CONSTRAINT ledger_cost_allocations_employee_charge_fk FOREIGN KEY (tenant_id, employee_charge_id) REFERENCES app.employee_charges (tenant_id, id),
    CONSTRAINT ledger_cost_allocations_origin_kind_chk CHECK (origin_kind IN ('purchase','employee_charge')),
    CONSTRAINT ledger_cost_allocations_origin_chk CHECK ((origin_kind = 'purchase' AND purchase_id IS NOT NULL AND employee_charge_id IS NULL) OR (origin_kind = 'employee_charge' AND purchase_id IS NULL AND employee_charge_id IS NOT NULL)),
    CONSTRAINT ledger_cost_allocations_amount_chk CHECK (amount_cents BETWEEN 1 AND 9007199254740991),
    CONSTRAINT ledger_cost_allocations_currency_chk CHECK (currency IN ('ARS', 'USD')),
    CONSTRAINT ledger_cost_allocations_mode_chk CHECK ((mode = 'amount' AND basis_points IS NULL) OR (mode = 'percentage' AND basis_points IS NOT NULL AND basis_points BETWEEN 1 AND 10000)),
    CONSTRAINT ledger_cost_allocations_purchase_project_key UNIQUE (tenant_id, purchase_id, project_id)
);
CREATE INDEX ledger_cost_allocations_project_history_idx ON app.ledger_cost_allocations (tenant_id, project_id, effective_on, created_at, id);
CREATE INDEX ledger_cost_allocations_operation_idx ON app.ledger_cost_allocations (tenant_id, operation_id);
CREATE UNIQUE INDEX ledger_cost_allocations_employee_charge_project_key ON app.ledger_cost_allocations (tenant_id, employee_charge_id, project_id) WHERE employee_charge_id IS NOT NULL;

-- Future phase tables are present now so their foreign keys and append-only tenant model are stable.
CREATE TABLE app.supplier_payments (
    id uuid NOT NULL DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    ledger_id uuid NOT NULL,
    total_cents bigint NOT NULL,
    currency text NOT NULL,
    category_id uuid NOT NULL,
    category_mode text NOT NULL,
    application_mode text NOT NULL,
    description text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT supplier_payments_pkey PRIMARY KEY (id),
    CONSTRAINT supplier_payments_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT supplier_payments_operation_fk FOREIGN KEY (tenant_id, operation_id) REFERENCES app.operations (tenant_id, id),
    CONSTRAINT supplier_payments_ledger_fk FOREIGN KEY (tenant_id, ledger_id) REFERENCES app.party_ledgers (tenant_id, id),
    CONSTRAINT supplier_payments_category_fk FOREIGN KEY (tenant_id, category_id) REFERENCES app.categories (tenant_id, id),
    CONSTRAINT supplier_payments_operation_key UNIQUE (tenant_id, operation_id),
    CONSTRAINT supplier_payments_id_tenant_key UNIQUE (tenant_id, id),
    CONSTRAINT supplier_payments_amount_chk CHECK (total_cents BETWEEN 1 AND 9007199254740991),
    CONSTRAINT supplier_payments_currency_chk CHECK (currency IN ('ARS', 'USD')),
    CONSTRAINT supplier_payments_category_mode_chk CHECK (category_mode IN ('suggested', 'explicit')),
    CONSTRAINT supplier_payments_application_mode_chk CHECK (application_mode IN ('automatic', 'explicit', 'cash_purchase')),
    CONSTRAINT supplier_payments_description_chk CHECK (char_length(description) BETWEEN 1 AND 2000)
);
CREATE TABLE app.supplier_credit_applications (
    id uuid NOT NULL DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    ledger_id uuid NOT NULL,
    amount_cents bigint NOT NULL,
    currency text NOT NULL,
    application_mode text NOT NULL,
    description text NOT NULL,
    effective_on date NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT supplier_credit_applications_pkey PRIMARY KEY (id),
    CONSTRAINT supplier_credit_applications_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT supplier_credit_applications_operation_fk FOREIGN KEY (tenant_id, operation_id) REFERENCES app.operations (tenant_id, id),
    CONSTRAINT supplier_credit_applications_ledger_fk FOREIGN KEY (tenant_id, ledger_id) REFERENCES app.party_ledgers (tenant_id, id),
    CONSTRAINT supplier_credit_applications_operation_key UNIQUE (tenant_id, operation_id),
    CONSTRAINT supplier_credit_applications_id_tenant_key UNIQUE (tenant_id, id),
    CONSTRAINT supplier_credit_applications_amount_chk CHECK (amount_cents BETWEEN 1 AND 9007199254740991),
    CONSTRAINT supplier_credit_applications_currency_chk CHECK (currency IN ('ARS', 'USD')),
    CONSTRAINT supplier_credit_applications_mode_chk CHECK (application_mode IN ('automatic', 'explicit')),
    CONSTRAINT supplier_credit_applications_description_chk CHECK (char_length(description) BETWEEN 1 AND 2000)
);
-- Composite key the application rows reference; the opening table did not need it until now.
ALTER TABLE app.party_openings ADD CONSTRAINT party_openings_id_tenant_key UNIQUE (tenant_id, id);
CREATE TABLE app.payment_applications (
    id uuid NOT NULL DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    ledger_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    source_payment_id uuid,
    source_opening_id uuid,
    target_purchase_id uuid,
    target_opening_id uuid,
    amount_cents bigint NOT NULL,
    currency text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT payment_applications_pkey PRIMARY KEY (id),
    CONSTRAINT payment_applications_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT payment_applications_ledger_fk FOREIGN KEY (tenant_id, ledger_id) REFERENCES app.party_ledgers (tenant_id, id),
    CONSTRAINT payment_applications_operation_fk FOREIGN KEY (tenant_id, operation_id) REFERENCES app.operations (tenant_id, id),
    CONSTRAINT payment_applications_source_payment_fk FOREIGN KEY (tenant_id, source_payment_id) REFERENCES app.supplier_payments (tenant_id, id),
    CONSTRAINT payment_applications_source_opening_fk FOREIGN KEY (tenant_id, source_opening_id) REFERENCES app.party_openings (tenant_id, id),
    CONSTRAINT payment_applications_target_purchase_fk FOREIGN KEY (tenant_id, target_purchase_id) REFERENCES app.purchases (tenant_id, id),
    CONSTRAINT payment_applications_target_opening_fk FOREIGN KEY (tenant_id, target_opening_id) REFERENCES app.party_openings (tenant_id, id),
    CONSTRAINT payment_applications_amount_chk CHECK (amount_cents BETWEEN 1 AND 9007199254740991),
    CONSTRAINT payment_applications_currency_chk CHECK (currency IN ('ARS', 'USD')),
    CONSTRAINT payment_applications_endpoints_chk CHECK (num_nonnulls(source_payment_id, source_opening_id) = 1 AND num_nonnulls(target_purchase_id, target_opening_id) = 1 AND NOT (source_opening_id IS NOT NULL AND target_opening_id IS NOT NULL))
);
CREATE UNIQUE INDEX payment_applications_operation_pair_key ON app.payment_applications (tenant_id, operation_id, source_payment_id, source_opening_id, target_purchase_id, target_opening_id) NULLS NOT DISTINCT;
CREATE INDEX payment_applications_source_idx ON app.payment_applications (tenant_id, source_payment_id, source_opening_id);
CREATE INDEX payment_applications_target_idx ON app.payment_applications (tenant_id, target_purchase_id, target_opening_id);
CREATE INDEX payment_applications_operation_idx ON app.payment_applications (tenant_id, operation_id);

-- +goose StatementBegin
DO $$ DECLARE tab text; BEGIN
    FOREACH tab IN ARRAY ARRAY['purchases','employee_charges','ledger_cost_allocations','supplier_payments','supplier_credit_applications','payment_applications'] LOOP
        EXECUTE format('ALTER TABLE app.%I ENABLE ROW LEVEL SECURITY', tab);
        EXECUTE format('ALTER TABLE app.%I FORCE ROW LEVEL SECURITY', tab);
        EXECUTE format('CREATE POLICY tenant_isolation ON app.%I FOR ALL TO PUBLIC USING (tenant_id = (SELECT app.current_tenant_id())) WITH CHECK (tenant_id = (SELECT app.current_tenant_id()))', tab);
    END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
-- The guard must see every company: relax FORCE RLS first; a refusal rolls the whole migration back.
ALTER TABLE app.purchases NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.purchases DISABLE ROW LEVEL SECURITY;
ALTER TABLE app.employee_charges NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.employee_charges DISABLE ROW LEVEL SECURITY;
ALTER TABLE app.ledger_cost_allocations NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.ledger_cost_allocations DISABLE ROW LEVEL SECURITY;
ALTER TABLE app.supplier_payments NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.supplier_payments DISABLE ROW LEVEL SECURITY;
ALTER TABLE app.supplier_credit_applications NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.supplier_credit_applications DISABLE ROW LEVEL SECURITY;
ALTER TABLE app.payment_applications NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.payment_applications DISABLE ROW LEVEL SECURITY;
ALTER TABLE app.ledger_entries NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.ledger_entries DISABLE ROW LEVEL SECURITY;
ALTER TABLE app.operations NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.operations DISABLE ROW LEVEL SECURITY;
ALTER TABLE app.operation_commands NO FORCE ROW LEVEL SECURITY;
ALTER TABLE app.operation_commands DISABLE ROW LEVEL SECURITY;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM app.payment_applications) OR EXISTS (SELECT 1 FROM app.supplier_credit_applications)
       OR EXISTS (SELECT 1 FROM app.supplier_payments) OR EXISTS (SELECT 1 FROM app.ledger_cost_allocations)
       OR EXISTS (SELECT 1 FROM app.employee_charges) OR EXISTS (SELECT 1 FROM app.purchases)
       OR EXISTS (SELECT 1 FROM app.ledger_entries WHERE kind NOT IN ('party_opening','customer_receipt'))
       OR EXISTS (SELECT 1 FROM app.operations WHERE owner = 'ledger' AND kind NOT IN ('party_opening','customer_receipt'))
       OR EXISTS (SELECT 1 FROM app.operation_commands WHERE command_kind IN ('supplier.purchase.create','supplier.payment.create','supplier.credit_application.create','employee.charge.create','employee.payment.create','partner.movement.create')) THEN
        RAISE EXCEPTION 'cannot roll back migration 00024 while supplier purchase facts exist';
    END IF;
END;
$$;
-- +goose StatementEnd
ALTER TABLE app.purchases ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.purchases FORCE ROW LEVEL SECURITY;
ALTER TABLE app.employee_charges ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.employee_charges FORCE ROW LEVEL SECURITY;
ALTER TABLE app.ledger_cost_allocations ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.ledger_cost_allocations FORCE ROW LEVEL SECURITY;
ALTER TABLE app.supplier_payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.supplier_payments FORCE ROW LEVEL SECURITY;
ALTER TABLE app.supplier_credit_applications ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.supplier_credit_applications FORCE ROW LEVEL SECURITY;
ALTER TABLE app.payment_applications ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.payment_applications FORCE ROW LEVEL SECURITY;
ALTER TABLE app.ledger_entries ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.ledger_entries FORCE ROW LEVEL SECURITY;
ALTER TABLE app.operations ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.operations FORCE ROW LEVEL SECURITY;
ALTER TABLE app.operation_commands ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.operation_commands FORCE ROW LEVEL SECURITY;
DROP TABLE app.payment_applications;
DROP TABLE app.supplier_credit_applications;
DROP TABLE app.supplier_payments;
DROP TABLE app.ledger_cost_allocations;
DROP TABLE app.employee_charges;
DROP TABLE app.purchases;
ALTER TABLE app.party_openings DROP CONSTRAINT party_openings_id_tenant_key;
ALTER TABLE app.ledger_entries DROP CONSTRAINT ledger_entries_kind_chk;
ALTER TABLE app.ledger_entries ADD CONSTRAINT ledger_entries_kind_chk CHECK (kind IN ('party_opening', 'customer_receipt'));
ALTER TABLE app.operation_commands DROP CONSTRAINT operation_commands_target_chk;
ALTER TABLE app.operation_commands ADD CONSTRAINT operation_commands_target_chk CHECK (target_type IN ('money_account', 'operation', 'party', 'customer_receipt'));
ALTER TABLE app.operation_commands DROP CONSTRAINT operation_commands_kind_chk;
ALTER TABLE app.operation_commands ADD CONSTRAINT operation_commands_kind_chk CHECK (command_kind IN (
    'money_account.create', 'money_account.update', 'money_account.archive', 'money_account.restore',
    'operation.void', 'cash.income.create', 'cash.expense.create', 'cash.transfer.create', 'cash.opening.create',
    'party.opening.create', 'customer.receipt.create'
));
ALTER TABLE app.operations DROP CONSTRAINT operations_owner_kind_chk;
ALTER TABLE app.operations ADD CONSTRAINT operations_owner_kind_chk CHECK (
    (owner = 'cash' AND kind IN ('opening', 'direct_income', 'direct_expense', 'transfer', 'cash_count'))
    OR (owner = 'ledger' AND kind IN ('party_opening', 'customer_receipt'))
);
