-- Quotes, first slice (005/data-model §3.1, §3.2, §3.7). Every query filters by the company (INV-04 of 001). No query of this
-- file reads a table of another module: the project is reached through its own service.

-- name: QuoteCounterExists :one
-- Whether the company already has its counter: the command never creates it (005/DD-5, INV-18).
SELECT EXISTS (SELECT 1 FROM app.quote_counters WHERE tenant_id = @tenant_id);

-- name: EnsureQuoteCounter :exec
-- The counter of a company created after migration 00017, in a short transaction of its own before the first command. Two
-- concurrent first quotes wait on the unique key and do nothing the second time: it is idempotent and has no business effect.
INSERT INTO app.quote_counters (tenant_id) VALUES (@tenant_id) ON CONFLICT (tenant_id) DO NOTHING;

-- name: LockQuoteCounter :one
-- Only NO KEY UPDATE, which is not a write: the number moves after the project is locked.
SELECT * FROM app.quote_counters WHERE tenant_id = @tenant_id FOR NO KEY UPDATE;

-- name: AdvanceQuoteCounter :exec
UPDATE app.quote_counters SET last_number = @last_number, updated_at = @now WHERE tenant_id = @tenant_id;

-- name: InsertQuote :one
-- A new draft: empty, with no discount, no VAT and its totals in zero (005/plan §4.2).
INSERT INTO app.quotes (id, tenant_id, project_id, number, title, currency, validity_days, terms, created_by, updated_by, created_at, updated_at)
VALUES (@id, @tenant_id, @project_id, @number, @title, @currency, @validity_days, @terms, @actor_user_id, @actor_user_id, @now, @now)
RETURNING *;

-- name: InsertQuoteCommand :one
INSERT INTO app.quote_commands (tenant_id, request_id, actor_user_id, command_kind, quote_id, project_id, fingerprint_version, fingerprint,
                                result_quote_revision, result_project_revision, result_status, result_warning_code, document_id, created_at)
VALUES (@tenant_id, @request_id, @actor_user_id, @command_kind, @quote_id, @project_id, @fingerprint_version, @fingerprint,
        @result_quote_revision, @result_project_revision, @result_status, @result_warning_code, @document_id, @now)
RETURNING *;

-- name: FindQuoteCommand :one
-- The receipt of a request, if it was confirmed. It never takes a lock: a reconciliation waits for the project first (INV-18).
SELECT * FROM app.quote_commands WHERE tenant_id = @tenant_id AND request_id = @request_id;

-- name: GetQuote :one
SELECT * FROM app.quotes WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListQuotesByID :many
-- The current rows of some quotes of the company: a read compares their revisions after reading their lines and terms.
SELECT * FROM app.quotes WHERE tenant_id = @tenant_id AND id = ANY(@quote_ids::uuid[]);

-- name: ListQuotes :many
-- The quotes of one project, newest number first, with one row more than the page asks for to tell whether there is another
-- page (005/DD-5). The status is the observable one (005/BR-03, INV-17): a sent quote is 'expired' from the day after its validity, in the
-- zone its document froze, and only 'sent' until then.
SELECT q.* FROM app.quotes AS q
LEFT JOIN app.quote_documents AS d ON d.tenant_id = q.tenant_id AND d.quote_id = q.id AND d.tenant_id = @tenant_id
WHERE q.tenant_id = @tenant_id
  AND q.project_id = @project_id
  AND (NOT @has_status::boolean
       OR (@status::text IN ('draft', 'approved', 'discarded', 'cancelled') AND q.stored_status = @status::text)
       OR (@status::text = 'expired' AND q.stored_status = 'sent' AND timezone(d.document_timezone, @now::timestamptz)::date > d.valid_until)
       OR (@status::text = 'sent' AND q.stored_status = 'sent'
           AND (d.id IS NULL OR timezone(d.document_timezone, @now::timestamptz)::date <= d.valid_until)))
ORDER BY q.number DESC, q.id DESC
LIMIT @row_limit OFFSET @row_offset;

-- name: ProjectHasUnsupportedQuotes :one
-- T-005-B108, T-005-B504 (005/DD-16): a quote of the project in a status the provider of links does not handle yet: approved, until phase
-- 7 extends it.
SELECT EXISTS (
    SELECT 1 FROM app.quotes
    WHERE tenant_id = @tenant_id AND project_id = @project_id AND stored_status NOT IN ('draft', 'sent', 'discarded', 'cancelled')
);

-- name: LockProjectOpenQuotes :many
-- T-005-B108, T-005-B504 (005/DD-16, ADR-043): the drafts and the sent quotes of the project that a change of currency touches, locked in
-- the order of their ids, after the project. A discarded or cancelled quote is over, and an invalidated one already was touched.
SELECT id, currency, stored_status
FROM app.quotes
WHERE tenant_id = @tenant_id AND project_id = @project_id AND stored_status IN ('draft', 'sent') AND invalidated_at IS NULL
ORDER BY id
FOR NO KEY UPDATE;

-- name: RecodeDraft :one
-- T-005-B108 (005/DD-16): the draft follows the new currency of its project, without converting any amount.
UPDATE app.quotes
SET currency = @currency, revision = revision + 1, updated_by = @actor_user_id, updated_at = @now
WHERE tenant_id = @tenant_id AND id = @id AND stored_status = 'draft'
RETURNING revision;

-- name: LockQuote :one
-- T-005-B204 (005/plan §4.2, ADR-043): the quote a replacement changes, locked after its project and never before.
SELECT * FROM app.quotes WHERE tenant_id = @tenant_id AND id = @id FOR NO KEY UPDATE;

-- name: ReplaceQuoteContent :one
-- T-005-B204 (005/plan §4.2, DD-2): the whole content and the totals of a draft, with the next revision. Only a draft: the service
-- checked it under the lock, and the WHERE makes a quote in another status change nothing.
UPDATE app.quotes
SET title = @title, validity_days = @validity_days, terms = @terms, observations = @observations, discount_kind = @discount_kind,
    discount_basis_points = @discount_basis_points, discount_input_cents = @discount_input_cents, vat_kind = @vat_kind,
    vat_basis_points = @vat_basis_points, subtotal_cents = @subtotal_cents, discount_cents = @discount_cents, net_cents = @net_cents,
    vat_cents = @vat_cents, total_cents = @total_cents, revision = revision + 1, updated_by = @actor_user_id, updated_at = @now
WHERE tenant_id = @tenant_id AND id = @id AND stored_status = 'draft'
RETURNING *;

-- name: InsertQuoteCopy :one
-- T-005-B302 (005/DD-6): the draft a duplication creates, with its own number and creation, the content and the totals of its origin
-- in the current currency of the project, and nothing of its emission, retirement or invalidation.
INSERT INTO app.quotes (id, tenant_id, project_id, number, title, currency, duplicated_from_id, validity_days, terms, observations, discount_kind,
                        discount_basis_points, discount_input_cents, vat_kind, vat_basis_points, subtotal_cents, discount_cents, net_cents,
                        vat_cents, total_cents, created_by, updated_by, created_at, updated_at)
VALUES (@id, @tenant_id, @project_id, @number, @title, @currency, @duplicated_from_id, @validity_days, @terms, @observations, @discount_kind,
        @discount_basis_points, @discount_input_cents, @vat_kind, @vat_basis_points, @subtotal_cents, @discount_cents, @net_cents, @vat_cents,
        @total_cents, @actor_user_id, @actor_user_id, @now, @now)
RETURNING *;

-- name: RetireQuote :one
-- T-005-B302 (005/plan §4.5, ADR-038): the discard or the cancellation of a draft or a sent quote, with the next revision. The content,
-- the number and an invalidation stay as they are. The service checked the status under the lock; the WHERE makes a quote that is
-- already over, or an approved one, change nothing.
UPDATE app.quotes
SET stored_status = @to_status, revision = revision + 1, updated_by = @actor_user_id, updated_at = @now
WHERE tenant_id = @tenant_id AND id = @id AND stored_status IN ('draft', 'sent')
RETURNING *;

-- name: MarkQuoteSent :one
-- T-005-B502 (005/plan §4.3, ADR-038): the emission of a draft, with the next revision. The service checked it under the lock; the WHERE
-- makes a quote in another status change nothing.
UPDATE app.quotes
SET stored_status = 'sent', revision = revision + 1, updated_by = @actor_user_id, updated_at = @now
WHERE tenant_id = @tenant_id AND id = @id AND stored_status = 'draft'
RETURNING *;

-- name: TouchQuote :one
-- T-005-B502 (005/plan §4.4): the next revision of a quote whose link was revoked: its status and its content stay.
UPDATE app.quotes
SET revision = revision + 1, updated_by = @actor_user_id, updated_at = @now
WHERE tenant_id = @tenant_id AND id = @id
RETURNING *;

-- name: InvalidateSentQuote :one
-- T-005-B504 (005/plan §4.5, INV-7): a sent quote whose project changed its currency can never be approved, not even if the currency comes
-- back. Its status, its content and its currency stay.
UPDATE app.quotes
SET invalidated_at = @now::timestamptz, invalidation_code = 'currency_change', invalidated_by = @actor_user_id::uuid,
    revision = revision + 1, updated_by = @actor_user_id::uuid, updated_at = @now::timestamptz
WHERE tenant_id = @tenant_id AND id = @id AND stored_status = 'sent' AND invalidated_at IS NULL
RETURNING revision;
