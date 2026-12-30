-- +goose Up
-- Quotes, first slice (specs/005-presupuestos/data-model.md §3.1, §3.2 and §3.7, plan §4.2, DD-2, DD-5, INV-2, INV-18): the
-- number counter of each company, the quotes themselves and the receipts of their commands. Items, payment terms, documents,
-- links and events arrive with the migrations of the phases that write them, like the tables of 004 did.
--
-- The number 00016 is reserved for the cash accounts of 006, which are developed at the same time: this one may have to be
-- renumbered when both are integrated.
--
-- Nothing is ever deleted physically: crm_tenant gets no DELETE, UPDATE only per column, and the receipts have no UPDATE at all.

-- One row per company (data-model §3.1). It exists BEFORE any quote is created: this migration creates it for the companies
-- that already exist and, for a new one, EnsureQuoteCounter inserts it in a short transaction of its own, before the command.
-- The command that creates a quote only locks it and moves it, after it locked the project, so a reconciliation can wait for
-- the project and never for a row the command created (INV-18). It has an id like project_counters so the generic sweeps of
-- the isolation tests (WHERE id = ...) cover it.
CREATE TABLE app.quote_counters (
    id          uuid        NOT NULL DEFAULT uuidv7(),
    tenant_id   uuid        NOT NULL,
    last_number bigint      NOT NULL DEFAULT 0,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT quote_counters_pkey PRIMARY KEY (id),
    CONSTRAINT quote_counters_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT quote_counters_tenant_id_key UNIQUE (tenant_id),
    -- 2^53 - 1 is the largest integer a JSON number carries.
    CONSTRAINT quote_counters_last_number_chk CHECK (last_number BETWEEN 0 AND 9007199254740991)
);

-- A commercial proposal of a project (data-model §3.2). The money is in cents of the currency of the quote and is never a
-- balance: the debt of an approval lives only in the ledger of 007 (INV-21). expired is not stored: it is derived from a sent
-- quote, its document and the local day (INV-17).
CREATE TABLE app.quotes (
    id                    uuid        NOT NULL DEFAULT uuidv7(),
    tenant_id             uuid        NOT NULL,
    project_id            uuid        NOT NULL,
    number                bigint      NOT NULL,
    title                 text        NOT NULL,
    currency              text        NOT NULL,
    stored_status         text        NOT NULL DEFAULT 'draft',
    revision              bigint      NOT NULL DEFAULT 1,
    duplicated_from_id    uuid,
    validity_days         integer     NOT NULL,
    terms                 text,
    observations          text,
    discount_kind         text        NOT NULL DEFAULT 'none',
    discount_basis_points integer,
    discount_input_cents  bigint,
    vat_kind              text        NOT NULL DEFAULT 'none',
    vat_basis_points      integer,
    subtotal_cents        bigint      NOT NULL DEFAULT 0,
    discount_cents        bigint      NOT NULL DEFAULT 0,
    net_cents             bigint      NOT NULL DEFAULT 0,
    vat_cents             bigint      NOT NULL DEFAULT 0,
    total_cents           bigint      NOT NULL DEFAULT 0,
    invalidated_at        timestamptz,
    invalidation_code     text,
    invalidated_by        uuid,
    created_by            uuid        NOT NULL,
    updated_by            uuid        NOT NULL,
    created_at            timestamptz NOT NULL DEFAULT now(),
    updated_at            timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT quotes_pkey PRIMARY KEY (id),
    CONSTRAINT quotes_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    -- Target of the composite foreign keys of the later tables of 005 and of the sources of 007.
    CONSTRAINT quotes_tenant_id_id_key UNIQUE (tenant_id, id),
    -- Target of the receipts: a command names a quote together with the project it belongs to.
    CONSTRAINT quotes_tenant_id_project_key UNIQUE (tenant_id, id, project_id),
    CONSTRAINT quotes_tenant_number_key UNIQUE (tenant_id, number),
    CONSTRAINT quotes_project_fk FOREIGN KEY (tenant_id, project_id) REFERENCES app.projects (tenant_id, id),
    CONSTRAINT quotes_duplicated_from_fk FOREIGN KEY (tenant_id, duplicated_from_id) REFERENCES app.quotes (tenant_id, id),
    CONSTRAINT quotes_invalidated_by_fk FOREIGN KEY (tenant_id, invalidated_by) REFERENCES app.users (tenant_id, id),
    CONSTRAINT quotes_created_by_fk FOREIGN KEY (tenant_id, created_by) REFERENCES app.users (tenant_id, id),
    CONSTRAINT quotes_updated_by_fk FOREIGN KEY (tenant_id, updated_by) REFERENCES app.users (tenant_id, id),
    CONSTRAINT quotes_number_chk CHECK (number BETWEEN 1 AND 9007199254740991),
    CONSTRAINT quotes_title_chk CHECK (char_length(title) BETWEEN 1 AND 120),
    CONSTRAINT quotes_currency_chk CHECK (currency IN ('ARS', 'USD')),
    CONSTRAINT quotes_stored_status_chk CHECK (stored_status IN ('draft', 'sent', 'approved', 'discarded', 'cancelled')),
    CONSTRAINT quotes_revision_chk CHECK (revision BETWEEN 1 AND 9007199254740991),
    CONSTRAINT quotes_validity_days_chk CHECK (validity_days BETWEEN 1 AND 365),
    CONSTRAINT quotes_terms_chk CHECK (char_length(terms) <= 2000),
    CONSTRAINT quotes_observations_chk CHECK (char_length(observations) <= 2000),
    -- The two kinds of discount exclude each other; none has no value at all (plan DD-4). Every value is required with IS NOT
    -- NULL: a CHECK whose expression is NULL passes, so a kind without its value would be accepted otherwise.
    CONSTRAINT quotes_discount_chk CHECK (
        (discount_kind = 'none' AND discount_basis_points IS NULL AND discount_input_cents IS NULL)
        OR (discount_kind = 'percent' AND discount_basis_points IS NOT NULL AND discount_basis_points BETWEEN 0 AND 10000
            AND discount_input_cents IS NULL)
        OR (discount_kind = 'amount' AND discount_basis_points IS NULL AND discount_input_cents IS NOT NULL
            AND discount_input_cents BETWEEN 0 AND 9007199254740991)),
    -- No VAT is not a rate of 0 %: it shows only the total (plan DD-4). The rate is required with IS NOT NULL for the same reason.
    CONSTRAINT quotes_vat_chk CHECK (
        (vat_kind = 'none' AND vat_basis_points IS NULL AND vat_cents = 0)
        OR (vat_kind = 'rate' AND vat_basis_points IS NOT NULL AND vat_basis_points IN (0, 1050, 2100))),
    CONSTRAINT quotes_amounts_chk CHECK (
        subtotal_cents BETWEEN 0 AND 9007199254740991 AND discount_cents BETWEEN 0 AND 9007199254740991
        AND net_cents BETWEEN 0 AND 9007199254740991 AND vat_cents BETWEEN 0 AND 9007199254740991
        AND total_cents BETWEEN 0 AND 9007199254740991),
    -- The discount goes before the VAT and never past the subtotal (INV-3).
    CONSTRAINT quotes_totals_chk CHECK (
        discount_cents <= subtotal_cents AND net_cents = subtotal_cents - discount_cents AND total_cents = net_cents + vat_cents),
    -- The invalidation by a change of currency is all or nothing, and a draft is never invalidated: it is recoded (INV-7).
    CONSTRAINT quotes_invalidation_chk CHECK (
        (invalidated_at IS NULL) = (invalidation_code IS NULL) AND (invalidated_at IS NULL) = (invalidated_by IS NULL)),
    CONSTRAINT quotes_invalidation_code_chk CHECK (invalidation_code = 'currency_change'),
    CONSTRAINT quotes_draft_not_invalidated_chk CHECK (stored_status <> 'draft' OR invalidated_at IS NULL)
);
-- The list of a project, newest number first (plan DD-5).
CREATE INDEX quotes_project_number_idx ON app.quotes (tenant_id, project_id, number DESC, id DESC);
-- The guards of currency, alternatives and status of a project, with no sweep of the whole company.
CREATE INDEX quotes_project_status_idx ON app.quotes (tenant_id, project_id, stored_status, id);
-- A second line of defence against two approved quotes in a project; the source of 007 has its own guard (data-model §3.2).
CREATE UNIQUE INDEX quotes_one_approved_per_project_key ON app.quotes (tenant_id, project_id) WHERE stored_status = 'approved';
CREATE INDEX quotes_duplicated_from_idx ON app.quotes (tenant_id, duplicated_from_id) WHERE duplicated_from_id IS NOT NULL;

-- The receipt of every command of 005 that persists something (data-model §3.7, plan DD-2): a replay of the same request,
-- actor and content answers it again; another actor or content is a conflict. It stores no payload and no answer with money,
-- only a SHA-256 of the normalized command. It is the only HTTP receipt of an approval: 007 records no command of its own.
-- It has an id like the other company tables, so the generic sweeps of the isolation tests cover it; the request is unique.
CREATE TABLE app.quote_commands (
    id                      uuid        NOT NULL DEFAULT uuidv7(),
    tenant_id               uuid        NOT NULL,
    request_id              uuid        NOT NULL,
    actor_user_id           uuid        NOT NULL,
    command_kind            text        NOT NULL,
    quote_id                uuid        NOT NULL,
    project_id              uuid        NOT NULL,
    fingerprint_version     integer     NOT NULL,
    fingerprint             bytea       NOT NULL,
    result_quote_revision   bigint      NOT NULL,
    result_project_revision bigint      NOT NULL,
    result_status           text        NOT NULL,
    result_warning_code     text,
    created_at              timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT quote_commands_pkey PRIMARY KEY (id),
    CONSTRAINT quote_commands_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT quote_commands_tenant_request_key UNIQUE (tenant_id, request_id),
    CONSTRAINT quote_commands_actor_fk FOREIGN KEY (tenant_id, actor_user_id) REFERENCES app.users (tenant_id, id),
    -- The quote and the project of a receipt are the ones of the quote: a receipt cannot name a project the quote is not in.
    CONSTRAINT quote_commands_quote_fk FOREIGN KEY (tenant_id, quote_id, project_id) REFERENCES app.quotes (tenant_id, id, project_id),
    CONSTRAINT quote_commands_kind_chk CHECK (command_kind IN
        ('create', 'duplicate', 'replace', 'send', 'discard', 'cancel', 'revoke_link', 'approve', 'void_approval')),
    CONSTRAINT quote_commands_fingerprint_version_chk CHECK (fingerprint_version = 1),
    CONSTRAINT quote_commands_fingerprint_chk CHECK (octet_length(fingerprint) = 32),
    CONSTRAINT quote_commands_result_quote_revision_chk CHECK (result_quote_revision BETWEEN 1 AND 9007199254740991),
    CONSTRAINT quote_commands_result_project_revision_chk CHECK (result_project_revision BETWEEN 1 AND 9007199254740991),
    CONSTRAINT quote_commands_result_status_chk CHECK (result_status IN ('draft', 'sent', 'approved', 'discarded', 'expired', 'cancelled')),
    CONSTRAINT quote_commands_result_warning_chk CHECK (result_warning_code IN ('schedule_difference', 'draft_quotes_currency_changed'))
);
CREATE INDEX quote_commands_quote_idx ON app.quote_commands (tenant_id, quote_id, project_id);

-- Row level security, exactly like the other company tables (001 data-model.md §3.1). The counter is forced after its
-- backfill, below.
ALTER TABLE app.quote_counters ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.quote_counters FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id()))
    WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));
ALTER TABLE app.quotes ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.quotes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.quotes FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id()))
    WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));
ALTER TABLE app.quote_commands ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.quote_commands FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.quote_commands FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id()))
    WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));

-- SELECT and INSERT for crm_tenant come from the default privileges of 00001. UPDATE is per column: never the identity, the
-- company, the project, the number, the origin of a copy nor the creation (data-model §3.2, §5). The receipts are append-only.
-- DELETE is never granted.
GRANT UPDATE (last_number, updated_at) ON app.quote_counters TO crm_tenant;
GRANT UPDATE (title, currency, stored_status, revision, validity_days, terms, observations, discount_kind, discount_basis_points,
              discount_input_cents, vat_kind, vat_basis_points, subtotal_cents, discount_cents, net_cents, vat_cents, total_cents,
              invalidated_at, invalidation_code, invalidated_by, updated_by, updated_at)
    ON app.quotes TO crm_tenant;

-- Backfill (plan DD-5): every company that already exists gets its counter now, so no command ever creates it. The owner has
-- to see every company for that, so the two forced tables are opened for the statement and forced again, like 00010 does.
ALTER TABLE app.tenants NO FORCE ROW LEVEL SECURITY;
INSERT INTO app.quote_counters (tenant_id) SELECT id FROM app.tenants ON CONFLICT (tenant_id) DO NOTHING;
ALTER TABLE app.tenants FORCE ROW LEVEL SECURITY;
ALTER TABLE app.quote_counters FORCE ROW LEVEL SECURITY;

-- +goose Down
DROP TABLE app.quote_commands;
DROP TABLE app.quotes;
DROP TABLE app.quote_counters;
