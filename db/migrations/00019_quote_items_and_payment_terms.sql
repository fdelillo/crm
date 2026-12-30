-- +goose Up
-- Quotes, items and payment terms (specs/005-presupuestos/data-model.md §3.3 and §3.4, plan DD-3, DD-4, DD-9, INV-3, INV-4): the
-- content a draft is edited with. Both are copies owned by the quote: an item keeps its catalog item only as an optional origin,
-- never as a live price, and a payment term is a rule of the proposal, never an instalment of 004. Version 00018 is left free on
-- purpose: it belongs to phase 2 of the cash accounts of 006, which is merged before this one.
--
-- The replacement of a draft (PUT) deletes and inserts its rows under the lock of the project and of the quote (data-model §5): the
-- company role may DELETE them, but a quote that is not a draft never gets them changed, a rule of the service tested end to end.

-- The items of a quote (data-model §3.3). Quantities and measures are integers at a scale of 100 (0.01 to 1,000,000.00) and the
-- money is in cents of the currency of the quote: never a float nor a numeric (ADR-029). The id is the primary key, like the other
-- tables of 005, so the generic sweeps of the isolation tests (WHERE id = ...) cover it; (tenant_id, id) is unique for the composite
-- references.
CREATE TABLE app.quote_items (
    id                  uuid    NOT NULL DEFAULT uuidv7(),
    tenant_id           uuid    NOT NULL,
    quote_id            uuid    NOT NULL,
    position            integer NOT NULL,
    catalog_item_id     uuid,
    description         text    NOT NULL,
    unit                text    NOT NULL,
    unit_label          text,
    quantity_scaled     bigint  NOT NULL,
    width_scaled        bigint,
    height_scaled       bigint,
    length_scaled       bigint,
    unit_price_cents    bigint  NOT NULL,
    unit_price_currency text    NOT NULL,
    subtotal_cents      bigint  NOT NULL,
    subtotal_currency   text    NOT NULL,
    CONSTRAINT quote_items_pkey PRIMARY KEY (id),
    CONSTRAINT quote_items_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT quote_items_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT quote_items_tenant_quote_id_key UNIQUE (tenant_id, quote_id, id),
    CONSTRAINT quote_items_quote_position_key UNIQUE (tenant_id, quote_id, position),
    CONSTRAINT quote_items_quote_fk FOREIGN KEY (tenant_id, quote_id) REFERENCES app.quotes (tenant_id, id),
    -- An optional origin: a catalog item of the same company, archived or not. The price is never read from it again (INV-4).
    CONSTRAINT quote_items_catalog_item_fk FOREIGN KEY (tenant_id, catalog_item_id) REFERENCES app.catalog_items (tenant_id, id),
    CONSTRAINT quote_items_position_chk CHECK (position BETWEEN 1 AND 50),
    CONSTRAINT quote_items_description_chk CHECK (char_length(description) BETWEEN 1 AND 500),
    CONSTRAINT quote_items_unit_chk CHECK (unit IN ('unit', 'square_meter', 'linear_meter', 'hour', 'other')),
    -- other needs its label and no other unit has one, like the catalog of 002.
    CONSTRAINT quote_items_unit_label_chk CHECK ((unit = 'other') = (unit_label IS NOT NULL)),
    CONSTRAINT quote_items_unit_label_length_chk CHECK (char_length(unit_label) BETWEEN 1 AND 20),
    CONSTRAINT quote_items_quantity_chk CHECK (quantity_scaled BETWEEN 1 AND 100000000),
    CONSTRAINT quote_items_measures_range_chk CHECK (
        (width_scaled IS NULL OR width_scaled BETWEEN 1 AND 100000000)
        AND (height_scaled IS NULL OR height_scaled BETWEEN 1 AND 100000000)
        AND (length_scaled IS NULL OR length_scaled BETWEEN 1 AND 100000000)),
    -- A square metre needs a width and a height and no length; a linear metre a length and no width nor height; every other unit
    -- has no measure. A missing measure is never taken as 1 (plan DD-3).
    CONSTRAINT quote_items_measures_chk CHECK (
        (unit = 'square_meter' AND width_scaled IS NOT NULL AND height_scaled IS NOT NULL AND length_scaled IS NULL)
        OR (unit = 'linear_meter' AND width_scaled IS NULL AND height_scaled IS NULL AND length_scaled IS NOT NULL)
        OR (unit NOT IN ('square_meter', 'linear_meter') AND width_scaled IS NULL AND height_scaled IS NULL AND length_scaled IS NULL)),
    -- 2^53 - 1 is the largest integer a JSON number carries (ADR-029). The currency of the line is the one of its price; that both
    -- are the currency of the quote is checked under the lock of the quote, because a CHECK cannot read another table.
    CONSTRAINT quote_items_money_chk CHECK (
        unit_price_cents BETWEEN 0 AND 9007199254740991 AND subtotal_cents BETWEEN 0 AND 9007199254740991
        AND unit_price_currency IN ('ARS', 'USD') AND subtotal_currency = unit_price_currency)
);

-- The structured payment terms of a quote (data-model §3.4, plan DD-9). They are the rules the approval preloads, never
-- instalments nor amounts: 004 materializes them only when an approval exists. The sum of 10000 basis points of a list is a rule of
-- the aggregate, checked by the service under the lock of the quote.
CREATE TABLE app.quote_payment_terms (
    id           uuid    NOT NULL DEFAULT uuidv7(),
    tenant_id    uuid    NOT NULL,
    quote_id     uuid    NOT NULL,
    position     integer NOT NULL,
    description  text,
    basis_points integer NOT NULL,
    due_kind     text    NOT NULL,
    due_date     date,
    offset_days  integer,
    CONSTRAINT quote_payment_terms_pkey PRIMARY KEY (id),
    CONSTRAINT quote_payment_terms_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT quote_payment_terms_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT quote_payment_terms_quote_position_key UNIQUE (tenant_id, quote_id, position),
    CONSTRAINT quote_payment_terms_quote_fk FOREIGN KEY (tenant_id, quote_id) REFERENCES app.quotes (tenant_id, id),
    CONSTRAINT quote_payment_terms_position_chk CHECK (position BETWEEN 1 AND 60),
    CONSTRAINT quote_payment_terms_description_chk CHECK (char_length(description) <= 120),
    CONSTRAINT quote_payment_terms_basis_points_chk CHECK (basis_points BETWEEN 1 AND 10000),
    CONSTRAINT quote_payment_terms_due_kind_chk CHECK (due_kind IN ('fixed_date', 'approval_offset', 'delivery_offset')),
    -- A fixed date has its date and no offset; the offsets have their days and no date: the modes never mix.
    CONSTRAINT quote_payment_terms_due_chk CHECK (
        (due_kind = 'fixed_date' AND due_date IS NOT NULL AND offset_days IS NULL)
        OR (due_kind <> 'fixed_date' AND due_date IS NULL AND offset_days IS NOT NULL
            AND offset_days BETWEEN 0 AND 3650))
);

-- Row level security, exactly like the other company tables (001 data-model.md §3.1).
ALTER TABLE app.quote_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.quote_items FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.quote_items FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id()))
    WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));
ALTER TABLE app.quote_payment_terms ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.quote_payment_terms FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.quote_payment_terms FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id()))
    WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));

-- SELECT and INSERT for crm_tenant come from the default privileges of 00001. The replacement of a draft deletes and inserts its
-- rows (data-model §5); the only UPDATE is the currency of the items, which the change of currency of a project recodes without
-- converting any amount (plan DD-16). A payment term is never updated: the replacement writes the list again.
GRANT DELETE ON app.quote_items, app.quote_payment_terms TO crm_tenant;
GRANT UPDATE (unit_price_currency, subtotal_currency) ON app.quote_items TO crm_tenant;

-- +goose Down
DROP TABLE app.quote_payment_terms;
DROP TABLE app.quote_items;
