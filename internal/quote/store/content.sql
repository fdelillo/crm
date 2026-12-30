-- The items and the payment terms of quotes (005/data-model §3.3, §3.4). Every query filters by the company (INV-04 of 001). They
-- are written only by the replacement of a draft, under the lock of its project and of the quote, and recoded with the draft.

-- name: ListQuoteItems :many
-- The lines of some quotes in their order, read in one query for a whole page (no N+1, 005/plan §13).
SELECT * FROM app.quote_items WHERE tenant_id = @tenant_id AND quote_id = ANY(@quote_ids::uuid[]) ORDER BY quote_id, position;

-- name: ListQuotePaymentTerms :many
SELECT * FROM app.quote_payment_terms WHERE tenant_id = @tenant_id AND quote_id = ANY(@quote_ids::uuid[]) ORDER BY quote_id, position;

-- name: DeleteQuoteItems :exec
-- T-005-B204: the replacement writes the lines again; a kept line gets its id back.
DELETE FROM app.quote_items WHERE tenant_id = @tenant_id AND quote_id = @quote_id;

-- name: DeleteQuotePaymentTerms :exec
DELETE FROM app.quote_payment_terms WHERE tenant_id = @tenant_id AND quote_id = @quote_id;

-- name: InsertQuoteItem :exec
INSERT INTO app.quote_items (id, tenant_id, quote_id, position, catalog_item_id, description, unit, unit_label, quantity_scaled,
                             width_scaled, height_scaled, length_scaled, unit_price_cents, unit_price_currency, subtotal_cents,
                             subtotal_currency)
VALUES (@id, @tenant_id, @quote_id, @position, @catalog_item_id, @description, @unit, @unit_label, @quantity_scaled, @width_scaled,
        @height_scaled, @length_scaled, @unit_price_cents, @currency, @subtotal_cents, @currency);

-- name: InsertQuotePaymentTerm :exec
INSERT INTO app.quote_payment_terms (tenant_id, quote_id, position, description, basis_points, due_kind, due_date, offset_days)
VALUES (@tenant_id, @quote_id, @position, @description, @basis_points, @due_kind, @due_date, @offset_days);

-- name: RecodeDraftItems :exec
-- T-005-B204 (005/DD-16, INV-24): the lines of a draft follow its new currency without converting any amount, in the transaction of
-- the change of currency of 004, after the draft is locked.
UPDATE app.quote_items SET unit_price_currency = @currency, subtotal_currency = @currency
WHERE tenant_id = @tenant_id AND quote_id = @quote_id;
