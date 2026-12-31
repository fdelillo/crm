-- +goose Up
-- Quotes, commercial history (specs/005-presupuestos/data-model.md §3.8, plan §4.5, ADR-038, FR-015): one immutable row per
-- commercial fact of a quote, with who did it, when and why. The discard and the cancellation write it now; the invalidation by
-- currency, the revocation of a link and the approval with its void arrive with their phases and use the same closed vocabulary.
-- Version 00021 is left free on purpose: it belongs to phase 4 of the cash accounts of 006, which is merged before this one.
--
-- The reason of a retirement lives only here: never in the audit, in a log nor in a receipt (data-model §7).
CREATE TABLE app.quote_events (
    id            uuid        NOT NULL DEFAULT uuidv7(),
    tenant_id     uuid        NOT NULL,
    quote_id      uuid        NOT NULL,
    kind          text        NOT NULL,
    from_status   text        NOT NULL,
    to_status     text        NOT NULL,
    reason        text,
    -- The approval, link or event the fact is about. The phases that write it validate it by kind; a discard and a cancellation
    -- have none.
    related_id    uuid,
    actor_user_id uuid        NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT quote_events_pkey PRIMARY KEY (id),
    CONSTRAINT quote_events_tenant_fk FOREIGN KEY (tenant_id) REFERENCES app.tenants (id),
    CONSTRAINT quote_events_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT quote_events_quote_fk FOREIGN KEY (tenant_id, quote_id) REFERENCES app.quotes (tenant_id, id),
    CONSTRAINT quote_events_actor_fk FOREIGN KEY (tenant_id, actor_user_id) REFERENCES app.users (tenant_id, id),
    CONSTRAINT quote_events_kind_chk CHECK (kind IN
        ('discarded', 'cancelled', 'currency_invalidated', 'approved', 'approval_voided', 'link_revoked')),
    CONSTRAINT quote_events_status_chk CHECK (
        from_status IN ('draft', 'sent', 'approved', 'discarded', 'cancelled')
        AND to_status IN ('draft', 'sent', 'approved', 'discarded', 'cancelled')),
    -- Only the transitions of the state diagram (plan §4.5). An expired quote is stored as sent. An invalidation and a revocation
    -- keep the status.
    CONSTRAINT quote_events_transition_chk CHECK (
        (kind = 'discarded' AND from_status IN ('draft', 'sent') AND to_status = 'discarded')
        OR (kind = 'cancelled' AND from_status IN ('draft', 'sent') AND to_status = 'cancelled')
        OR (kind = 'currency_invalidated' AND from_status = 'sent' AND to_status = 'sent')
        OR (kind = 'approved' AND from_status = 'sent' AND to_status = 'approved')
        OR (kind = 'approval_voided' AND from_status = 'approved' AND to_status = 'sent')
        OR (kind = 'link_revoked' AND to_status = from_status)),
    CONSTRAINT quote_events_reason_length_chk CHECK (char_length(reason) BETWEEN 1 AND 2000),
    -- Discarding a draft may have no reason; discarding a quote that was sent, cancelling, revoking a link and voiding an approval
    -- always say why.
    CONSTRAINT quote_events_reason_required_chk CHECK (
        reason IS NOT NULL OR kind IN ('currency_invalidated', 'approved') OR (kind = 'discarded' AND from_status = 'draft'))
);
-- The last retirement of the quotes of a page, newest first.
CREATE INDEX quote_events_quote_idx ON app.quote_events (tenant_id, quote_id, created_at DESC, id DESC);

-- Row level security, exactly like the other company tables (001 data-model.md §3.1).
ALTER TABLE app.quote_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.quote_events FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.quote_events FOR ALL TO PUBLIC
    USING (tenant_id = (SELECT app.current_tenant_id()))
    WITH CHECK (tenant_id = (SELECT app.current_tenant_id()));

-- SELECT and INSERT for crm_tenant come from the default privileges of 00001. The history is append-only: no UPDATE and no DELETE
-- (data-model §5). The columns of app.quotes a retirement changes (stored_status, revision, updated_by, updated_at) are already
-- granted by 00017, and the kinds of command and the warning of a copy are already in the CHECKs of its receipts.

-- +goose Down
DROP TABLE app.quote_events;
