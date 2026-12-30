-- +goose Up
ALTER TABLE app.operation_commands DROP CONSTRAINT operation_commands_kind_chk;
ALTER TABLE app.operation_commands ADD CONSTRAINT operation_commands_kind_chk
    CHECK (command_kind IN ('money_account.create', 'operation.void', 'cash.income.create', 'cash.expense.create'));

-- The allocation foreign key is tenant-scoped, so its target needs a matching key.
ALTER TABLE app.cash_movements ADD CONSTRAINT cash_movements_tenant_id_id_key UNIQUE (tenant_id, id);

CREATE TABLE app.cash_cost_allocations (
    id uuid NOT NULL DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    movement_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    project_id uuid NOT NULL,
    amount_cents bigint NOT NULL,
    amount_currency text NOT NULL,
    mode text NOT NULL,
    basis_points integer,
    effective_on date NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT cash_cost_allocations_pkey PRIMARY KEY (id),
    CONSTRAINT cash_cost_allocations_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT cash_cost_allocations_movement_fk FOREIGN KEY (tenant_id, movement_id) REFERENCES app.cash_movements (tenant_id, id),
    CONSTRAINT cash_cost_allocations_operation_fk FOREIGN KEY (tenant_id, operation_id) REFERENCES app.operations (tenant_id, id),
    CONSTRAINT cash_cost_allocations_project_fk FOREIGN KEY (tenant_id, project_id) REFERENCES app.projects (tenant_id, id),
    CONSTRAINT cash_cost_allocations_currency_chk CHECK (amount_currency IN ('ARS', 'USD')),
    CONSTRAINT cash_cost_allocations_amount_chk CHECK (amount_cents BETWEEN 1 AND 9007199254740991),
    CONSTRAINT cash_cost_allocations_mode_chk CHECK (
        (mode = 'amount' AND basis_points IS NULL) OR
        (mode = 'percentage' AND basis_points IS NOT NULL AND basis_points BETWEEN 1 AND 10000)
    ),
    CONSTRAINT cash_cost_allocations_project_once UNIQUE (tenant_id, movement_id, project_id)
);
CREATE INDEX cash_cost_allocations_project_idx ON app.cash_cost_allocations (tenant_id, project_id, effective_on, id);
CREATE INDEX cash_cost_allocations_operation_idx ON app.cash_cost_allocations (tenant_id, operation_id);

ALTER TABLE app.cash_cost_allocations ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.cash_cost_allocations FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.cash_cost_allocations FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id()))
    WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));

GRANT SELECT, INSERT ON app.cash_cost_allocations TO crm_tenant;

-- +goose Down
DROP TABLE app.cash_cost_allocations;
ALTER TABLE app.cash_movements DROP CONSTRAINT cash_movements_tenant_id_id_key;
ALTER TABLE app.operation_commands DROP CONSTRAINT operation_commands_kind_chk;
ALTER TABLE app.operation_commands ADD CONSTRAINT operation_commands_kind_chk
    CHECK (command_kind IN ('money_account.create', 'operation.void'));
