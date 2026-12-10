-- +goose Up
-- Notes of a project (specs/004-proyectos/data-model.md §2.4, US-6.1, FR-006, P-5, INV-5, INV-16): the log of a project, one row
-- per note, written in the same transaction that moves the revision of the project. Append-only: crm_tenant gets no UPDATE and no
-- DELETE, a correction is another note. The author is a user of the company by composite key, so a deactivated user keeps being
-- the author of what was written; the body is plain text that never goes to the audit log.
CREATE TABLE app.project_notes (
    id             uuid        NOT NULL DEFAULT uuidv7(),
    tenant_id      uuid        NOT NULL,
    project_id     uuid        NOT NULL,
    author_user_id uuid        NOT NULL,
    body           text        NOT NULL,
    -- The client's request id and the SHA-256 (hex) of project, author and normalized body: a replay is recognized by them.
    request_id     uuid        NOT NULL,
    request_hash   text        NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT project_notes_pkey PRIMARY KEY (id),
    CONSTRAINT project_notes_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT project_notes_project_fk FOREIGN KEY (tenant_id, project_id) REFERENCES app.projects (tenant_id, id),
    CONSTRAINT project_notes_author_fk FOREIGN KEY (tenant_id, author_user_id) REFERENCES app.users (tenant_id, id),
    CONSTRAINT project_notes_request_key UNIQUE (tenant_id, request_id),
    CONSTRAINT project_notes_body_chk CHECK (char_length(body) BETWEEN 1 AND 2000),
    CONSTRAINT project_notes_request_hash_chk CHECK (char_length(request_hash) = 64)
);
CREATE INDEX project_notes_idx ON app.project_notes (tenant_id, project_id, created_at DESC, id DESC);

ALTER TABLE app.project_notes ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.project_notes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.project_notes FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id()))
    WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));
-- SELECT and INSERT for crm_tenant come from the default privileges of 00001; no UPDATE and no DELETE.

-- +goose Down
DROP TABLE app.project_notes;
