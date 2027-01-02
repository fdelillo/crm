package quote

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/quote/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Replace is the PUT of a draft: its whole content replaces the stored one and the server computes every total, in one transaction
// with the receipt of its request (005/plan §4.2, DD-2, INV-18):
//
//  1. a body that is not valid is answered by RejectInvalidCommand (the 404 of the quote, then the conflict of a used request id,
//     then the fields);
//  2. with no lock, the quote has to be the company's (ErrNotFound) and a request that already committed is answered with its
//     receipt, before any precondition of a new command: a draft, its revision or an active project are not required of a replay;
//  3. the catalog items the lines name are read before the project, with no lock (EXIST-5): one that is not the company's is the
//     404 of the replacement;
//  4. the project is locked, then the quote; the request is looked up again under those locks, and only then the draft, the active
//     project and the expected revision are checked (409), then what depends on the draft (its currency, the lines it already has,
//     the catalog items a line selects anew);
//  5. a content equal to the stored one with the current revision changes nothing and is not audited, but its receipt is recorded
//     with the current revision; otherwise lines and terms are written again, the quote takes the next revision and is audited.
//
// Nothing is written before the project is locked, so a COMMIT whose answer is lost is reconciled by waiting for that project.
// T-005-B204, T-005-B206 (005/US-1.2–1.10, US-4.3, FR-002, FR-003, FR-004, FR-012, FR-013, FR-016, BR-02, BR-04, DD-2, DD-3, DD-4,
// DD-9, INV-3, INV-4, INV-14, INV-18)
func (s *Service) Replace(ctx context.Context, p authz.Principal, quoteID uuid.UUID, in Replacement, meta RequestMeta) (Result, error) {
	if !canManage(p) {
		return Result{}, authz.ErrForbidden
	}
	norm, fields := normalizeReplacement(in)
	if fields != nil {
		return Result{}, s.RejectInvalidCommand(ctx, p, quoteID, in.RequestID, fields)
	}
	fp := replaceFingerprint(p, quoteID, norm)
	var out Result
	var projectID uuid.UUID
	completed := false
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		current, err := q.GetQuote(ctx, store.GetQuoteParams{TenantID: p.TenantID, ID: quoteID})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("quote: get quote: %w", db.MapError(err))
		}
		projectID = current.ProjectID // it never changes: the lock and the reconciliation can take it from this read
		if res, found, err := s.replay(ctx, tx, p, norm.RequestID, fp); err != nil || found {
			out = res
			return err
		}
		catalog, err := s.catalogOf(ctx, tx, p, norm.Content.Items)
		if err != nil {
			return err
		}
		ref, err := s.d.Projects.LockCommercialProjectInTx(ctx, tx, p, projectID)
		if err != nil {
			return projectError(err)
		}
		row, err := q.LockQuote(ctx, store.LockQuoteParams{TenantID: p.TenantID, ID: quoteID})
		if err != nil {
			return fmt.Errorf("quote: lock quote: %w", db.MapError(err))
		}
		// The same request may have committed while this one waited for the locks.
		if res, found, err := s.replay(ctx, tx, p, norm.RequestID, fp); err != nil || found {
			out = res
			return err
		}
		if row.StoredStatus != string(StatusDraft) || ref.Archived || row.Revision != norm.ExpectedRevision {
			return ErrInvalidState // an emitted quote never changes; a stale revision never overwrites (INV-14)
		}
		items, err := q.ListQuoteItems(ctx, store.ListQuoteItemsParams{TenantID: p.TenantID, QuoteIds: []uuid.UUID{quoteID}})
		if err != nil {
			return fmt.Errorf("quote: list items: %w", db.MapError(err))
		}
		terms, err := q.ListQuotePaymentTerms(ctx, store.ListQuotePaymentTermsParams{TenantID: p.TenantID, QuoteIds: []uuid.UUID{quoteID}})
		if err != nil {
			return fmt.Errorf("quote: list payment terms: %w", db.MapError(err))
		}
		if err := checkAgainstDraft(norm.Content, row.Currency, items, catalog); err != nil {
			return err
		}
		now := storedInstant(s.d.Clock.Now())
		if contentOf(row, items, terms).canonical() != norm.Content.canonical() {
			if row, items, terms, err = s.writeContent(ctx, q, p, row, norm, now); err != nil {
				return err
			}
			// The audit names the quote, its project, the request and the revision: never a text, a price or a total (data-model §7).
			if err := s.d.Audit.Record(ctx, tx, audit.Entry{TenantID: p.TenantID, ActorUserID: &p.UserID, Action: "quote.content_updated",
				TargetType: "quote", TargetID: &row.ID, Data: map[string]any{"command_id": norm.RequestID.String(), "project_id": row.ProjectID.String(),
					"revision": row.Revision}, IP: meta.IP, UserAgent: meta.UserAgent}); err != nil {
				return fmt.Errorf("quote: audit content updated: %w", err)
			}
		}
		cmd, err := insertReceipt(ctx, q, store.InsertQuoteCommandParams{TenantID: p.TenantID, RequestID: norm.RequestID, ActorUserID: p.UserID,
			CommandKind: string(CommandReplace), QuoteID: row.ID, ProjectID: row.ProjectID, FingerprintVersion: fingerprintVersion, Fingerprint: fp,
			ResultQuoteRevision: row.Revision, ResultProjectRevision: ref.Revision, ResultStatus: string(StatusDraft), ResultWarningCode: pgtype.Text{}, Now: now})
		if err != nil {
			return err
		}
		out = Result{Quote: s.quoteOf(p, row, items, terms, nil, false), Receipt: receiptOf(cmd), Warnings: warningsOf(cmd)}
		completed = true
		return nil
	})
	switch {
	case err == nil:
		if completed {
			s.commandCommitted(ctx, p, out.Receipt)
		}
		return out, nil
	case !completed:
		return Result{}, err // the function failed (or never ran): the rollback is certain
	default:
		return s.reconcile(ctx, p, projectID, norm.RequestID, fp, err)
	}
}

// catalogOf reads the catalog items the lines name, before the project is locked and with no lock (005/DD-3, EXIST-5). One that is
// not a catalog item of the company is the 404 of the replacement: it is never kept as an origin nor ignored.
func (s *Service) catalogOf(ctx context.Context, tx db.Tx, p authz.Principal, items []itemContent) (map[uuid.UUID]bool, error) {
	var ids []uuid.UUID
	seen := map[uuid.UUID]bool{}
	for _, item := range items {
		if item.CatalogItemID != nil && !seen[*item.CatalogItemID] {
			seen[*item.CatalogItemID] = true
			ids = append(ids, *item.CatalogItemID)
		}
	}
	archived := map[uuid.UUID]bool{}
	if len(ids) == 0 {
		return archived, nil
	}
	found, err := s.d.Defaults.CatalogItemsInTx(ctx, tx, p.TenantID, ids)
	if err != nil {
		return nil, fmt.Errorf("quote: catalog items: %w", err)
	}
	for _, c := range found {
		archived[c.ID] = c.Archived
	}
	for _, id := range ids {
		if _, ok := archived[id]; !ok {
			return nil, ErrNotFound
		}
	}
	return archived, nil
}

// checkAgainstDraft checks what depends on the locked draft: every price and the discount by amount are in the currency of the
// quote (never converted: there is no rate, DD-3), a line with an id is one the draft has, and a line that selects a catalog item
// anew (a new line, or a kept one whose origin changes) needs it active: an archived one is a 409. A line that keeps its origin
// stays valid even if the catalog item was archived since (INV-4).
func checkAgainstDraft(c draftContent, currency string, current []store.AppQuoteItem, archived map[uuid.UUID]bool) error {
	fields := FieldErrors{}
	origin := map[uuid.UUID]uuid.NullUUID{}
	for _, it := range current {
		origin[it.ID] = it.CatalogItemID
	}
	if c.Discount != nil && c.Discount.Kind == "amount" && *c.Discount.Currency != currency {
		fields["discount.amount"] = "invalid_value"
	}
	selectsArchived := false
	for i, item := range c.Items {
		path := "items." + strconv.Itoa(i) + "."
		if item.Currency != currency {
			fields[path+"unit_price"] = "invalid_value"
		}
		kept, isKept := uuid.NullUUID{}, false
		if item.InputID != nil {
			if kept, isKept = origin[*item.InputID]; !isKept {
				fields[path+"id"] = "invalid_value" // not a line of this draft: it is never taken from another quote
			}
		}
		if item.CatalogItemID != nil && archived[*item.CatalogItemID] {
			keepsOrigin := isKept && kept.Valid && kept.UUID == *item.CatalogItemID
			selectsArchived = selectsArchived || !keepsOrigin
		}
	}
	if len(fields) > 0 {
		return fields
	}
	if selectsArchived {
		return ErrInvalidState
	}
	return nil
}

// writeContent writes the lines and terms again and the content of the quote with the next revision. A kept line gets its id back;
// a new one gets a new id from the server. Positions follow the order of the request (005/data-model §3.3).
func (s *Service) writeContent(ctx context.Context, q *store.Queries, p authz.Principal, row store.AppQuote, r replacement, now time.Time) (
	store.AppQuote, []store.AppQuoteItem, []store.AppQuotePaymentTerm, error) {
	if err := q.DeleteQuoteItems(ctx, store.DeleteQuoteItemsParams{TenantID: p.TenantID, QuoteID: row.ID}); err != nil {
		return row, nil, nil, fmt.Errorf("quote: delete items: %w", db.MapError(err))
	}
	if err := q.DeleteQuotePaymentTerms(ctx, store.DeleteQuotePaymentTermsParams{TenantID: p.TenantID, QuoteID: row.ID}); err != nil {
		return row, nil, nil, fmt.Errorf("quote: delete payment terms: %w", db.MapError(err))
	}
	c := r.Content
	if err := insertContent(ctx, q, row, c, r.Lines); err != nil {
		return row, nil, nil, err
	}
	discountKind, discountBasisPoints, discountCents := discountColumns(c.Discount)
	args := store.ReplaceQuoteContentParams{Title: c.Title, ValidityDays: int32(c.ValidityDays), Terms: textColumn(c.Terms), Observations: textColumn(c.Observations),
		DiscountKind: discountKind, DiscountBasisPoints: discountBasisPoints, DiscountInputCents: discountCents,
		VatKind: c.VAT.Kind, VatBasisPoints: int4Column(c.VAT.BasisPoints), SubtotalCents: r.Amounts.subtotal,
		DiscountCents: r.Amounts.discount, NetCents: r.Amounts.net, VatCents: r.Amounts.vat, TotalCents: r.Amounts.total, ActorUserID: p.UserID, Now: now,
		TenantID: p.TenantID, ID: row.ID}
	updated, err := q.ReplaceQuoteContent(ctx, args)
	if err != nil {
		return row, nil, nil, fmt.Errorf("quote: replace content: %w", db.MapError(err))
	}
	items, err := q.ListQuoteItems(ctx, store.ListQuoteItemsParams{TenantID: p.TenantID, QuoteIds: []uuid.UUID{row.ID}})
	if err != nil {
		return row, nil, nil, fmt.Errorf("quote: list items: %w", db.MapError(err))
	}
	terms, err := q.ListQuotePaymentTerms(ctx, store.ListQuotePaymentTermsParams{TenantID: p.TenantID, QuoteIds: []uuid.UUID{row.ID}})
	if err != nil {
		return row, nil, nil, fmt.Errorf("quote: list payment terms: %w", db.MapError(err))
	}
	return updated, items, terms, nil
}

// insertContent writes the lines and payment terms of a quote that has none. A line with an id keeps it; a new one gets its id from the
// server. Positions follow the order of the content (005/data-model §3.3).
func insertContent(ctx context.Context, q *store.Queries, row store.AppQuote, c draftContent, lines []int64) error {
	for i, item := range c.Items {
		var id uuid.UUID
		if item.InputID != nil {
			id = *item.InputID
		} else {
			var err error
			if id, err = uuid.NewV7(); err != nil {
				return fmt.Errorf("quote: new item id: %w", err)
			}
		}
		if err := q.InsertQuoteItem(ctx, store.InsertQuoteItemParams{ID: id, TenantID: row.TenantID, QuoteID: row.ID, Position: int32(i + 1),
			CatalogItemID: nullUUID(item.CatalogItemID), Description: item.Description, Unit: string(item.Unit), UnitLabel: textColumn(item.UnitLabel),
			QuantityScaled: item.Quantity, WidthScaled: int8Column(item.Width), HeightScaled: int8Column(item.Height), LengthScaled: int8Column(item.Length),
			UnitPriceCents: item.PriceCents, Currency: row.Currency, SubtotalCents: lines[i]}); err != nil {
			return fmt.Errorf("quote: insert item: %w", db.MapError(err))
		}
	}
	for i, term := range c.PaymentTerms {
		var due pgtype.Date
		if term.DueDate != nil {
			day, err := time.Parse(dateLayout, *term.DueDate) // already checked by normalizeReplacement
			if err != nil {
				return fmt.Errorf("quote: due date: %w", err)
			}
			due = pgtype.Date{Time: day, Valid: true}
		}
		if err := q.InsertQuotePaymentTerm(ctx, store.InsertQuotePaymentTermParams{TenantID: row.TenantID, QuoteID: row.ID, Position: int32(i + 1),
			Description: textColumn(term.Description), BasisPoints: int32(term.BasisPoints), DueKind: string(term.DueKind), DueDate: due,
			OffsetDays: int4Column(term.OffsetDays)}); err != nil {
			return fmt.Errorf("quote: insert payment term: %w", db.MapError(err))
		}
	}
	return nil
}

// discountColumns is a discount as its three columns keep it; no discount is none with no value.
func discountColumns(d *discountContent) (kind string, basisPoints pgtype.Int4, cents pgtype.Int8) {
	if d == nil {
		return "none", pgtype.Int4{}, pgtype.Int8{}
	}
	return d.Kind, int4Column(d.BasisPoints), int8Column(d.AmountCents)
}

// RejectInvalidCommand answers a command on a quote (a replacement, a copy or a retirement) whose body is not a valid command:
// ErrNotFound unless the quote belongs to the company of the caller, then ErrRequestConflict if requestID (uuid.Nil when the body has none that can be read) already has its receipt
// (another body under a request that already happened is a conflict, never a 422 that invites to send it again), and otherwise
// fields. Nothing is written.
// T-005-B204, T-005-B302 (005/DD-2, plan §8.1)
func (s *Service) RejectInvalidCommand(ctx context.Context, p authz.Principal, quoteID, requestID uuid.UUID, fields FieldErrors) error {
	if !canManage(p) {
		return authz.ErrForbidden
	}
	return s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		if _, err := q.GetQuote(ctx, store.GetQuoteParams{TenantID: p.TenantID, ID: quoteID}); err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("quote: get quote: %w", db.MapError(err))
		}
		return s.invalidRequest(ctx, q, p, requestID, fields)
	})
}
