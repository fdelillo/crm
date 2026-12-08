-- +goose Up
-- Third parties (specs/003-terceros/data-model.md §2, ADR-031): parties and role history are
-- retained; contact phones are replaceable and are the only table with company DELETE.
CREATE TABLE app.parties (
    id           uuid        NOT NULL DEFAULT uuidv7(),
    tenant_id    uuid        NOT NULL,
    name         text        NOT NULL,
    search_name  text        NOT NULL,
    kind         text        NOT NULL,
    tax_id       text,
    document_key text GENERATED ALWAYS AS (
        CASE WHEN tax_id IS NULL THEN NULL
             WHEN char_length(tax_id) = 11 THEN substr(tax_id, 3, 8)
             ELSE lpad(tax_id, 8, '0') END
    ) STORED,
    email        text,
    email_search text,
    address      text,
    notes        text,
    archived_at  timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT parties_pkey PRIMARY KEY (id),
    CONSTRAINT parties_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT parties_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT parties_name_chk CHECK (char_length(name) BETWEEN 1 AND 120),
    CONSTRAINT parties_search_name_chk CHECK (char_length(search_name) BETWEEN 1 AND 480),
    CONSTRAINT parties_kind_chk CHECK (kind IN ('person', 'company')),
    CONSTRAINT parties_tax_id_chk CHECK (tax_id ~ '^([0-9]{7,8}|[0-9]{11})$'),
    CONSTRAINT parties_email_chk CHECK (char_length(email) BETWEEN 3 AND 254),
    CONSTRAINT parties_email_search_chk CHECK (char_length(email_search) BETWEEN 3 AND 1016),
    CONSTRAINT parties_email_search_pair_chk CHECK ((email IS NULL) = (email_search IS NULL)),
    CONSTRAINT parties_address_chk CHECK (char_length(address) BETWEEN 1 AND 300),
    CONSTRAINT parties_notes_chk CHECK (char_length(notes) BETWEEN 1 AND 2000)
);
CREATE INDEX parties_search_name_idx ON app.parties (tenant_id, search_name, id);
CREATE INDEX parties_email_idx ON app.parties (tenant_id, email) WHERE email IS NOT NULL;
CREATE INDEX parties_document_key_idx ON app.parties (tenant_id, document_key) WHERE document_key IS NOT NULL;

CREATE TABLE app.party_roles (
    id                       uuid        NOT NULL DEFAULT uuidv7(),
    tenant_id                uuid        NOT NULL,
    party_id                 uuid        NOT NULL,
    role                     text        NOT NULL,
    removed_at               timestamptz,
    reference_pay_cents      bigint,
    reference_pay_currency   text,
    reference_pay_period     text,
    created_at               timestamptz NOT NULL DEFAULT now(),
    updated_at               timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT party_roles_pkey PRIMARY KEY (id),
    CONSTRAINT party_roles_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT party_roles_party_fk FOREIGN KEY (tenant_id, party_id) REFERENCES app.parties (tenant_id, id),
    CONSTRAINT party_roles_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT party_roles_party_role_key UNIQUE (tenant_id, party_id, role),
    CONSTRAINT party_roles_role_chk CHECK (role IN ('customer', 'supplier', 'employee', 'partner')),
    CONSTRAINT party_roles_reference_pay_cents_chk CHECK (reference_pay_cents BETWEEN 0 AND 9007199254740991),
    CONSTRAINT party_roles_reference_pay_currency_chk CHECK (reference_pay_currency IN ('ARS', 'USD')),
    CONSTRAINT party_roles_reference_pay_period_chk CHECK (reference_pay_period IN ('hour', 'day', 'week', 'fortnight', 'month')),
    CONSTRAINT party_roles_reference_pay_complete_chk CHECK (
        (reference_pay_cents IS NOT NULL) = (reference_pay_currency IS NOT NULL)
        AND (reference_pay_cents IS NOT NULL) = (reference_pay_period IS NOT NULL)),
    CONSTRAINT party_roles_reference_pay_employee_chk CHECK (reference_pay_cents IS NULL OR role = 'employee')
);
CREATE INDEX party_roles_active_role_idx ON app.party_roles (tenant_id, role, party_id) WHERE removed_at IS NULL;

CREATE TABLE app.party_phones (
    id                uuid        NOT NULL DEFAULT uuidv7(),
    tenant_id         uuid        NOT NULL,
    party_id          uuid        NOT NULL,
    position          integer     NOT NULL,
    number            text        NOT NULL,
    label             text,
    normalized_number text        NOT NULL,
    match_key         text        NOT NULL GENERATED ALWAYS AS (right(replace(normalized_number, '+', ''), 8)) STORED,
    created_at        timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT party_phones_pkey PRIMARY KEY (id),
    CONSTRAINT party_phones_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT party_phones_party_fk FOREIGN KEY (tenant_id, party_id) REFERENCES app.parties (tenant_id, id),
    CONSTRAINT party_phones_position_chk CHECK (position BETWEEN 1 AND 5),
    CONSTRAINT party_phones_number_chk CHECK (char_length(number) BETWEEN 1 AND 30),
    CONSTRAINT party_phones_label_chk CHECK (char_length(label) BETWEEN 1 AND 30),
    CONSTRAINT party_phones_normalized_number_chk CHECK (normalized_number ~ '^\+?[0-9]{6,15}$'),
    CONSTRAINT party_phones_position_key UNIQUE (tenant_id, party_id, position),
    CONSTRAINT party_phones_normalized_number_key UNIQUE (tenant_id, party_id, normalized_number)
);
CREATE INDEX party_phones_match_key_idx ON app.party_phones (tenant_id, match_key);

-- FORCE also subjects the table owner to RLS, so maintenance queries must set the tenant context explicitly.
ALTER TABLE app.parties ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.parties FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.parties FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id()))
    WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));
ALTER TABLE app.party_roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.party_roles FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.party_roles FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id()))
    WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));
ALTER TABLE app.party_phones ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.party_phones FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.party_phones FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id()))
    WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));

GRANT UPDATE (name, search_name, kind, tax_id, email, email_search, address, notes, archived_at, updated_at)
    ON app.parties TO crm_tenant;
GRANT UPDATE (removed_at, reference_pay_cents, reference_pay_currency, reference_pay_period, updated_at)
    ON app.party_roles TO crm_tenant;
GRANT DELETE ON app.party_phones TO crm_tenant;

-- +goose Down
DROP TABLE app.party_phones;
DROP TABLE app.party_roles;
DROP TABLE app.parties;
