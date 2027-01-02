package quote

import (
	"context"
	"fmt"
	"strconv"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/quote/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// normalizeCopy validates a duplication without reading anything. A title is optional; when it comes it follows the rules of any
// title. The values are never kept in the error.
func normalizeCopy(in NewCopy) (NewCopy, FieldErrors) {
	fields := FieldErrors{}
	out := in
	if in.RequestID == uuid.Nil {
		fields["request_id"] = "required"
	}
	if !validRevision(in.ExpectedRevision) {
		fields["expected_revision"] = "invalid_value"
	}
	if !validRevision(in.ExpectedProjectRevision) {
		fields["expected_project_revision"] = "invalid_value"
	}
	if in.Title != nil {
		title, code := trimmedText(*in.Title, maxTitleRunes)
		if code != "" {
			fields["title"] = code
		}
		out.Title = &title
	}
	if len(fields) > 0 {
		return NewCopy{}, fields
	}
	return out, nil
}

// copyFingerprint covers the origin, the revisions it was copied at and the title, with whether there was one (005/data-model §3.7).
func copyFingerprint(p authz.Principal, quoteID uuid.UUID, in NewCopy) []byte {
	return fingerprint(p.TenantID, p.UserID, CommandDuplicate, in.RequestID, append([]string{quoteID.String(),
		strconv.FormatInt(in.ExpectedRevision, 10), strconv.FormatInt(in.ExpectedProjectRevision, 10)}, optionalText(in.Title)...)...)
}

// Duplicate copies a quote into a new draft of the same project, in one transaction with the receipt of its request (005/plan §4.2,
// §4.5, DD-6): the next number of the company, revision 1, a new creation, new ids for the lines and duplicated_from_id. It carries
// the lines, the discount, the VAT, the validity, the terms and the texts, and nothing of the emission, the retirement or the
// invalidation. The defaults and the catalog of 002 are not read again. The origin is only read.
//
// The copy is born in the current currency of the project, which the lock keeps still until the commit, so no draft is ever left in
// another one (INV-24). When the origin had another currency its cents stay as they are, never converted, and the receipt keeps the
// warning that the prices have to be reviewed.
//
// The locks go counter, project, quote (ADR-043), and nothing is written before the project is locked, so a COMMIT whose answer is
// lost is reconciled by waiting for the project of the origin, never for the copy, which nobody can see until then (INV-18).
// T-005-B302 (005/US-4.1, US-4.8, FR-009, FR-012, FR-013, BR-04, P-2, DD-2, DD-5, DD-6, ADR-038, INV-1, INV-2, INV-4, INV-18, INV-24)
func (s *Service) Duplicate(ctx context.Context, p authz.Principal, quoteID uuid.UUID, in NewCopy, meta RequestMeta) (Result, error) {
	if !canManage(p) {
		return Result{}, authz.ErrForbidden
	}
	norm, fields := normalizeCopy(in)
	if fields != nil {
		return Result{}, s.RejectInvalidCommand(ctx, p, quoteID, in.RequestID, fields)
	}
	fp := copyFingerprint(p, quoteID, norm)
	id, err := uuid.NewV7()
	if err != nil {
		return Result{}, fmt.Errorf("quote: new quote id: %w", err)
	}
	var out Result
	var projectID uuid.UUID
	completed := false
	err = s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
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
		// The company has its counter: its first quote created it, and this one exists.
		counter, err := q.LockQuoteCounter(ctx, p.TenantID)
		if err != nil {
			if isNotFound(err) {
				return errCounterMissing
			}
			return fmt.Errorf("quote: lock counter: %w", db.MapError(err))
		}
		ref, err := s.d.Projects.LockCommercialProjectInTx(ctx, tx, p, projectID)
		if err != nil {
			return projectError(err)
		}
		origin, err := q.LockQuote(ctx, store.LockQuoteParams{TenantID: p.TenantID, ID: quoteID})
		if err != nil {
			return fmt.Errorf("quote: lock quote: %w", db.MapError(err))
		}
		// The same request may have committed while this one waited for the locks.
		if res, found, err := s.replay(ctx, tx, p, norm.RequestID, fp); err != nil || found {
			out = res
			return err
		}
		if ref.Archived || !canBeCopied(origin.StoredStatus) || origin.Revision != norm.ExpectedRevision ||
			ref.Revision != norm.ExpectedProjectRevision || counter.LastNumber >= maxSafeInteger {
			return ErrInvalidState
		}
		content, lines, totals, err := s.contentToCopy(ctx, q, p, origin, ref.Currency)
		if err != nil {
			return err
		}
		if norm.Title != nil {
			content.Title = *norm.Title
		}
		now := storedInstant(s.d.Clock.Now())
		number := counter.LastNumber + 1
		if err := q.AdvanceQuoteCounter(ctx, store.AdvanceQuoteCounterParams{TenantID: p.TenantID, LastNumber: number, Now: now}); err != nil {
			return fmt.Errorf("quote: advance counter: %w", db.MapError(err))
		}
		discountKind, discountBasisPoints, discountCents := discountColumns(content.Discount)
		row, err := q.InsertQuoteCopy(ctx, store.InsertQuoteCopyParams{ID: id, TenantID: p.TenantID, ProjectID: ref.ID, Number: number, Title: content.Title,
			Currency: ref.Currency, DuplicatedFromID: nullUUID(&origin.ID), ValidityDays: int32(content.ValidityDays), Terms: textColumn(content.Terms),
			Observations: textColumn(content.Observations), DiscountKind: discountKind, DiscountBasisPoints: discountBasisPoints, DiscountInputCents: discountCents,
			VatKind: content.VAT.Kind, VatBasisPoints: int4Column(content.VAT.BasisPoints), SubtotalCents: totals.subtotal, DiscountCents: totals.discount,
			NetCents: totals.net, VatCents: totals.vat, TotalCents: totals.total, ActorUserID: p.UserID, Now: now})
		if err != nil {
			return fmt.Errorf("quote: insert copy: %w", db.MapError(err))
		}
		if err := insertContent(ctx, q, row, content, lines); err != nil {
			return err
		}
		warning := pgtype.Text{}
		if origin.Currency != ref.Currency {
			warning = pgtype.Text{String: WarningDraftQuotesCurrencyChanged, Valid: true}
		}
		cmd, err := insertReceipt(ctx, q, store.InsertQuoteCommandParams{TenantID: p.TenantID, RequestID: norm.RequestID, ActorUserID: p.UserID,
			CommandKind: string(CommandDuplicate), QuoteID: row.ID, ProjectID: ref.ID, FingerprintVersion: fingerprintVersion, Fingerprint: fp,
			ResultQuoteRevision: row.Revision, ResultProjectRevision: ref.Revision, ResultStatus: string(StatusDraft), ResultWarningCode: warning, Now: now})
		if err != nil {
			return err
		}
		// The audit names both quotes, the project, the request and the revision: never a text, a price or a total (data-model §7).
		if err := s.d.Audit.Record(ctx, tx, audit.Entry{TenantID: p.TenantID, ActorUserID: &p.UserID, Action: "quote.duplicated", TargetType: "quote",
			TargetID: &row.ID, Data: map[string]any{"command_id": norm.RequestID.String(), "project_id": ref.ID.String(), "revision": row.Revision,
				"duplicated_from_id": origin.ID.String()}, IP: meta.IP, UserAgent: meta.UserAgent}); err != nil {
			return fmt.Errorf("quote: audit duplicated: %w", err)
		}
		copied, err := s.readQuote(ctx, tx, p, row)
		if err != nil {
			return err
		}
		out = Result{Quote: copied, Receipt: receiptOf(cmd), Warnings: warningsOf(cmd)}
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

// canBeCopied says which stored statuses are an origin: every one of P-2 (draft, sent and with it expired, discarded, cancelled), also
// when it was invalidated. An approved quote is not among them.
func canBeCopied(storedStatus string) bool { return storedStatus != string(StatusApproved) }

// contentToCopy is the content of a locked quote as a new one takes it: every line without its id, and every price and the discount by
// amount with their cents in currency. The totals are computed again by the one calculator of the module, never copied.
func (s *Service) contentToCopy(ctx context.Context, q *store.Queries, p authz.Principal, origin store.AppQuote, currency string) (draftContent, []int64, amounts, error) {
	items, err := q.ListQuoteItems(ctx, store.ListQuoteItemsParams{TenantID: p.TenantID, QuoteIds: []uuid.UUID{origin.ID}})
	if err != nil {
		return draftContent{}, nil, amounts{}, fmt.Errorf("quote: list items: %w", db.MapError(err))
	}
	terms, err := q.ListQuotePaymentTerms(ctx, store.ListQuotePaymentTermsParams{TenantID: p.TenantID, QuoteIds: []uuid.UUID{origin.ID}})
	if err != nil {
		return draftContent{}, nil, amounts{}, fmt.Errorf("quote: list payment terms: %w", db.MapError(err))
	}
	c := contentOf(origin, items, terms)
	for i := range c.Items {
		c.Items[i].InputID, c.Items[i].Currency = nil, currency
	}
	if c.Discount != nil && c.Discount.Kind == "amount" {
		c.Discount.Currency = &currency
	}
	lines, totals, fields := c.compute()
	if fields != nil {
		// The same content was computed when it was stored: a failure here is a broken invariant, not something to fix in the body.
		return draftContent{}, nil, amounts{}, fmt.Errorf("quote: the content of quote %s cannot be computed", origin.ID)
	}
	return c, lines, totals, nil
}
