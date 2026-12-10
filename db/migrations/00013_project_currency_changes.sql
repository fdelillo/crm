-- +goose Up
-- Currency history of a project (specs/004-proyectos/data-model.md §2.6, FR-016, INV-5, INV-16): one row per effective
-- change of the currency, written in the same transaction as the project, with the previous and the new currency, who
-- changed it, when and why. Append-only: crm_tenant gets no UPDATE and no DELETE. The reason is internal free text shared
-- by both roles of the company and never goes to the audit log.
CREATE TABLE app.project_currency_changes (
    id               uuid        NOT NULL DEFAULT uuidv7(),
    tenant_id        uuid        NOT NULL,
    project_id       uuid        NOT NULL,
    from_currency    text        NOT NULL,
    to_currency      text        NOT NULL,
    project_revision bigint      NOT NULL,
    actor_user_id    uuid        NOT NULL,
    reason           text        NOT NULL,
    created_at       timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT project_currency_changes_pkey PRIMARY KEY (id),
    CONSTRAINT project_currency_changes_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT project_currency_changes_project_fk FOREIGN KEY (tenant_id, project_id) REFERENCES app.projects (tenant_id, id),
    CONSTRAINT project_currency_changes_actor_fk FOREIGN KEY (tenant_id, actor_user_id) REFERENCES app.users (tenant_id, id),
    -- The revision the project got with the change: two changes can never claim the same one.
    CONSTRAINT project_currency_changes_project_revision_key UNIQUE (tenant_id, project_id, project_revision),
    CONSTRAINT project_currency_changes_from_chk CHECK (from_currency IN ('ARS', 'USD')),
    CONSTRAINT project_currency_changes_to_chk CHECK (to_currency IN ('ARS', 'USD')),
    CONSTRAINT project_currency_changes_distinct_chk CHECK (from_currency <> to_currency),
    CONSTRAINT project_currency_changes_revision_chk CHECK (project_revision BETWEEN 1 AND 9007199254740991),
    CONSTRAINT project_currency_changes_reason_chk CHECK (char_length(reason) BETWEEN 1 AND 2000)
);
CREATE INDEX project_currency_changes_idx ON app.project_currency_changes (tenant_id, project_id, created_at DESC, id DESC);

ALTER TABLE app.project_currency_changes ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.project_currency_changes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.project_currency_changes FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id()))
    WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));
-- SELECT and INSERT for crm_tenant come from the default privileges of 00001; no UPDATE and no DELETE.

-- +goose Down
DROP TABLE app.project_currency_changes;
