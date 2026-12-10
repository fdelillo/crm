-- +goose Up
-- Projects, first slice (specs/004-proyectos/data-model.md §2.1 to §2.3, ADR-034): the number counter, the projects
-- themselves and the stage-change history. Nothing is ever deleted physically (INV-16): crm_tenant gets no DELETE,
-- UPDATE only per column, and the history table has no UPDATE at all (INV-5). Notes, attachments and the
-- currency history arrive in the migrations of their own phases.

-- One row per company, created by the first project (data-model.md §2.1). It has an id like tenant_settings, the
-- other table that holds exactly one row per company, so the generic sweeps of the isolation tests (WHERE id = ...)
-- cover it.
CREATE TABLE app.project_counters (
    id          uuid        NOT NULL DEFAULT uuidv7(),
    tenant_id   uuid        NOT NULL,
    last_number bigint      NOT NULL DEFAULT 0,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT project_counters_pkey PRIMARY KEY (id),
    CONSTRAINT project_counters_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT project_counters_tenant_id_key UNIQUE (tenant_id),
    -- 2^53 - 1 is the largest integer a JSON number carries.
    CONSTRAINT project_counters_last_number_chk CHECK (last_number BETWEEN 0 AND 9007199254740991)
);

CREATE TABLE app.projects (
    id                      uuid        NOT NULL DEFAULT uuidv7(),
    tenant_id               uuid        NOT NULL,
    number                  bigint      NOT NULL,
    name                    text        NOT NULL,
    search_name             text        NOT NULL,
    customer_id             uuid        NOT NULL,
    customer_role           text        NOT NULL DEFAULT 'customer',
    stage_id                uuid        NOT NULL,
    currency                text        NOT NULL,
    address                 text,
    search_address          text,
    estimated_delivery_date date,
    description             text,
    origin                  text        NOT NULL,
    revision                bigint      NOT NULL DEFAULT 1,
    request_id              uuid        NOT NULL,
    request_actor_id        uuid        NOT NULL,
    request_hash            text        NOT NULL,
    archived_at             timestamptz,
    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT projects_pkey PRIMARY KEY (id),
    CONSTRAINT projects_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    -- Target of the composite foreign keys of the later tables of 004 and of 005 to 010.
    CONSTRAINT projects_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT projects_tenant_number_key UNIQUE (tenant_id, number),
    CONSTRAINT projects_tenant_request_key UNIQUE (tenant_id, request_id),
    -- The reference is to the role row, which is retired logically and never deleted: the history survives its
    -- removal. That the customer is active is checked under lock by the service, not by this key (data-model.md §2.2).
    CONSTRAINT projects_customer_fk FOREIGN KEY (tenant_id, customer_id, customer_role) REFERENCES app.party_roles (tenant_id, party_id, role),
    CONSTRAINT projects_stage_fk FOREIGN KEY (tenant_id, stage_id) REFERENCES app.stages (tenant_id, id),
    CONSTRAINT projects_request_actor_fk FOREIGN KEY (tenant_id, request_actor_id) REFERENCES app.users (tenant_id, id),
    CONSTRAINT projects_number_chk CHECK (number BETWEEN 1 AND 9007199254740991),
    CONSTRAINT projects_name_chk CHECK (char_length(name) BETWEEN 1 AND 120),
    CONSTRAINT projects_search_name_chk CHECK (char_length(search_name) BETWEEN 1 AND 480),
    CONSTRAINT projects_customer_role_chk CHECK (customer_role = 'customer'),
    CONSTRAINT projects_currency_chk CHECK (currency IN ('ARS', 'USD')),
    CONSTRAINT projects_address_chk CHECK (char_length(address) BETWEEN 1 AND 300),
    CONSTRAINT projects_search_address_chk CHECK (char_length(search_address) BETWEEN 1 AND 1200),
    CONSTRAINT projects_search_address_pair_chk CHECK ((address IS NULL) = (search_address IS NULL)),
    CONSTRAINT projects_description_chk CHECK (char_length(description) BETWEEN 1 AND 2000),
    CONSTRAINT projects_origin_chk CHECK (origin IN ('normal', 'ongoing')),
    CONSTRAINT projects_revision_chk CHECK (revision BETWEEN 1 AND 9007199254740991),
    CONSTRAINT projects_request_hash_chk CHECK (char_length(request_hash) = 64)
);
CREATE INDEX projects_number_idx ON app.projects (tenant_id, number DESC, id);
CREATE INDEX projects_stage_idx ON app.projects (tenant_id, stage_id, number DESC, id) WHERE archived_at IS NULL;
CREATE INDEX projects_customer_idx ON app.projects (tenant_id, customer_id, number DESC, id);
CREATE INDEX projects_search_name_idx ON app.projects (tenant_id, search_name, id);
CREATE INDEX projects_delivery_date_idx ON app.projects (tenant_id, estimated_delivery_date, id) WHERE archived_at IS NULL;

-- Snapshots of the names and types at the time of the change: renaming a stage never rewrites the history (INV-5).
CREATE TABLE app.project_stage_changes (
    id            uuid        NOT NULL DEFAULT uuidv7(),
    tenant_id     uuid        NOT NULL,
    project_id    uuid        NOT NULL,
    from_stage_id uuid,
    to_stage_id   uuid        NOT NULL,
    from_name     text,
    from_type     text,
    to_name       text        NOT NULL,
    to_type       text        NOT NULL,
    actor_user_id uuid        NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT project_stage_changes_pkey PRIMARY KEY (id),
    CONSTRAINT project_stage_changes_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT project_stage_changes_project_fk FOREIGN KEY (tenant_id, project_id) REFERENCES app.projects (tenant_id, id),
    CONSTRAINT project_stage_changes_from_stage_fk FOREIGN KEY (tenant_id, from_stage_id) REFERENCES app.stages (tenant_id, id),
    CONSTRAINT project_stage_changes_to_stage_fk FOREIGN KEY (tenant_id, to_stage_id) REFERENCES app.stages (tenant_id, id),
    CONSTRAINT project_stage_changes_actor_fk FOREIGN KEY (tenant_id, actor_user_id) REFERENCES app.users (tenant_id, id),
    -- The creation event has no origin: the stage and both snapshot values are there together or not at all.
    CONSTRAINT project_stage_changes_from_snapshot_chk CHECK (
        (from_stage_id IS NULL) = (from_name IS NULL) AND (from_stage_id IS NULL) = (from_type IS NULL)),
    CONSTRAINT project_stage_changes_from_name_chk CHECK (char_length(from_name) BETWEEN 1 AND 60),
    CONSTRAINT project_stage_changes_from_type_chk CHECK (from_type IN ('open', 'won', 'lost')),
    CONSTRAINT project_stage_changes_to_name_chk CHECK (char_length(to_name) BETWEEN 1 AND 60),
    CONSTRAINT project_stage_changes_to_type_chk CHECK (to_type IN ('open', 'won', 'lost'))
);
CREATE INDEX project_stage_changes_idx ON app.project_stage_changes (tenant_id, project_id, created_at DESC, id DESC);

-- Row level security, exactly like the other company tables (001 data-model.md §3.1).
ALTER TABLE app.project_counters ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.project_counters FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.project_counters FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id()))
    WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));
ALTER TABLE app.projects ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.projects FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.projects FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id()))
    WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));
ALTER TABLE app.project_stage_changes ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.project_stage_changes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.project_stage_changes FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id()))
    WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));

-- SELECT and INSERT for crm_tenant come from the default privileges of 00001. UPDATE is per column: never id,
-- tenant_id, number, origin, the request columns or created_at (data-model.md §5). DELETE is never granted.
GRANT UPDATE (last_number, updated_at) ON app.project_counters TO crm_tenant;
GRANT UPDATE (name, search_name, customer_id, currency, stage_id, address, search_address, estimated_delivery_date,
              description, revision, archived_at, updated_at)
    ON app.projects TO crm_tenant;

-- +goose Down
DROP TABLE app.project_stage_changes;
DROP TABLE app.projects;
DROP TABLE app.project_counters;
