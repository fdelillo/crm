package quote

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/quote/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	// maxSafeInteger is the largest integer a JSON number carries; numbers and revisions never go past it (005/data-model §2).
	maxSafeInteger int64 = 1<<53 - 1
	maxTitleRunes        = 120
	// fingerprintVersion is the version of the representation the fingerprints are computed from. Changing the normalization
	// needs a new version, so the receipts already confirmed keep answering their replays (005/data-model §3.7).
	fingerprintVersion = 1
	defaultListLimit   = 20
)

// canManage is the base permission of every route of quotes: quotes.manage and projects.manage (005/DD-8, ADR-041).
func canManage(p authz.Principal) bool {
	return authz.Can(p.Role, authz.QuotesManage) && authz.Can(p.Role, authz.ProjectsManage)
}

func storedInstant(t time.Time) time.Time { return t.UTC().Truncate(time.Microsecond) }

// normalizeNewQuote validates the title of a new draft: 1 to 120 characters once trimmed, valid UTF-8 and no NUL (005/data-model
// §2). The value is never kept in the error.
func normalizeNewQuote(in NewQuote) (NewQuote, FieldErrors) {
	fields := FieldErrors{}
	out := NewQuote{RequestID: in.RequestID, ProjectID: in.ProjectID}
	if in.RequestID == uuid.Nil {
		fields["request_id"] = "required"
	}
	trimmed := strings.TrimSpace(in.Title)
	switch {
	case trimmed == "":
		fields["title"] = "required"
	case !utf8.ValidString(in.Title) || strings.ContainsRune(in.Title, 0):
		fields["title"] = "invalid_value"
	case utf8.RuneCountInString(trimmed) > maxTitleRunes:
		fields["title"] = "too_long"
	default:
		out.Title = trimmed
	}
	if len(fields) > 0 {
		return NewQuote{}, fields
	}
	return out, nil
}

// fingerprint is the SHA-256 of the typed, normalized representation of a command: its version, the company, the actor, the
// kind, the request and its content, each field written with its length so no two commands share a representation. It never
// includes the time of the server nor anything read after the command (005/DD-2, data-model §3.7). It is not logged.
func fingerprint(tenantID, actorID uuid.UUID, kind CommandKind, requestID uuid.UUID, content ...string) []byte {
	h := sha256.New()
	field := func(s string) {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(s)))
		h.Write(n[:])
		h.Write([]byte(s))
	}
	field(strconv.Itoa(fingerprintVersion))
	field(tenantID.String())
	field(actorID.String())
	field(string(kind))
	field(requestID.String())
	for _, c := range content {
		field(c)
	}
	return h.Sum(nil)
}

// createFingerprint is the fingerprint of the creation of a draft: the project and the title are its content.
func createFingerprint(p authz.Principal, in NewQuote) []byte {
	return fingerprint(p.TenantID, p.UserID, CommandCreate, in.RequestID, in.ProjectID.String(), in.Title)
}

// FormatNumber is the commercial number of a quote, PR-0001, with at least four digits and no limit (005/BR-01).
func FormatNumber(n int64) string {
	digits := strconv.FormatInt(n, 10)
	return "PR-" + strings.Repeat("0", max(0, 4-len(digits))) + digits
}

// observableStatus is the status a quote shows. A sent quote is expired from the day after its validity in the zone of its
// document; the document arrives with the emission, so until then a stored status is shown as it is (005/INV-17).
func observableStatus(stored string) Status { return Status(stored) }

// capabilities is what the caller can do with a quote. Each action is on only when its operation is delivered, the role allows
// it and the status admits it: the edition of a draft is delivered, both roles may do it (quotes.manage and projects.manage); the
// copy, the retirements, the PDF, the emission and the link arrive with their phases. Approving and voiding stay off while their
// providers are not real, and even then until the approval flow of 005 exists (005/DD-1, DD-8, INV-10). The draft of an archived project
// cannot be edited: the replacement answers 409 (005/ui.md §9).
// T-005-B204 (005/FR-012, FR-017, DD-8)
func (s *Service) capabilities(p authz.Principal, row store.AppQuote, projectArchived bool) Capabilities {
	return Capabilities{Edit: canManage(p) && !projectArchived && row.StoredStatus == string(StatusDraft)}
}

func textFrom(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func textColumn(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func int4Column(v *int) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*v), Valid: true}
}

func int8Column(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func nullUUID(id *uuid.UUID) uuid.NullUUID {
	if id == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *id, Valid: true}
}

func intFrom(v pgtype.Int4) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int32)
	return &n
}

// quoteOf builds the aggregate of a row with its lines and payment terms, in their order. The money is in the currency of the quote.
func (s *Service) quoteOf(p authz.Principal, row store.AppQuote, items []store.AppQuoteItem, terms []store.AppQuotePaymentTerm, projectArchived bool) Quote {
	money := func(cents int64) Money { return Money{AmountCents: cents, Currency: row.Currency} }
	q := Quote{ID: row.ID, ProjectID: row.ProjectID, Number: row.Number, Title: row.Title, Currency: row.Currency,
		Status: observableStatus(row.StoredStatus), Revision: row.Revision, ValidityDays: int(row.ValidityDays),
		Terms: textFrom(row.Terms), Observations: textFrom(row.Observations), VAT: VAT{Kind: row.VatKind, BasisPoints: intFrom(row.VatBasisPoints)},
		Totals: Totals{Subtotal: money(row.SubtotalCents), Discount: money(row.DiscountCents), Net: money(row.NetCents),
			VAT: money(row.VatCents), Total: money(row.TotalCents)},
		InvalidatedAt: row.InvalidatedAt, InvalidationCode: textFrom(row.InvalidationCode), Capabilities: s.capabilities(p, row, projectArchived),
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
	if row.DuplicatedFromID.Valid {
		id := row.DuplicatedFromID.UUID
		q.DuplicatedFromID = &id
	}
	switch row.DiscountKind {
	case "percent":
		q.Discount = &Discount{Kind: "percent", BasisPoints: intFrom(row.DiscountBasisPoints)}
	case "amount":
		amount := money(row.DiscountInputCents.Int64)
		q.Discount = &Discount{Kind: "amount", Amount: &amount}
	}
	q.Items = make([]Item, len(items))
	for i, r := range items {
		q.Items[i] = itemOf(r)
	}
	q.PaymentTerms = make([]PaymentTerm, len(terms))
	for i, r := range terms {
		q.PaymentTerms[i] = paymentTermOf(r)
	}
	return q
}

func decimalFrom(v pgtype.Int8) *Decimal {
	if !v.Valid {
		return nil
	}
	d := Decimal(v.Int64)
	return &d
}

func itemOf(r store.AppQuoteItem) Item {
	item := Item{ID: r.ID, Position: int(r.Position), Description: r.Description, Unit: Unit(r.Unit), UnitLabel: textFrom(r.UnitLabel),
		Quantity: Decimal(r.QuantityScaled), Width: decimalFrom(r.WidthScaled), Height: decimalFrom(r.HeightScaled), Length: decimalFrom(r.LengthScaled),
		UnitPrice: Money{AmountCents: r.UnitPriceCents, Currency: r.UnitPriceCurrency}, Subtotal: Money{AmountCents: r.SubtotalCents, Currency: r.SubtotalCurrency}}
	if r.CatalogItemID.Valid {
		id := r.CatalogItemID.UUID
		item.CatalogItemID = &id
	}
	return item
}

func paymentTermOf(r store.AppQuotePaymentTerm) PaymentTerm {
	term := PaymentTerm{Description: textFrom(r.Description), BasisPoints: int(r.BasisPoints), DueKind: DueKind(r.DueKind), OffsetDays: intFrom(r.OffsetDays)}
	if r.DueDate.Valid {
		day := r.DueDate.Time.Format(dateLayout)
		term.DueDate = &day
	}
	return term
}

// contentOf is the stored content of a draft as a replacement would normalize it, each line with its own id: a replacement equal to
// it is a no-op (005/DD-2).
func contentOf(row store.AppQuote, items []store.AppQuoteItem, terms []store.AppQuotePaymentTerm) draftContent {
	c := draftContent{Title: row.Title, ValidityDays: int(row.ValidityDays), Terms: textFrom(row.Terms), Observations: textFrom(row.Observations),
		VAT: vatContent{Kind: row.VatKind, BasisPoints: intFrom(row.VatBasisPoints)}, Items: make([]itemContent, len(items)),
		PaymentTerms: make([]termContent, len(terms))}
	switch row.DiscountKind {
	case "percent":
		c.Discount = &discountContent{Kind: "percent", BasisPoints: intFrom(row.DiscountBasisPoints)}
	case "amount":
		cents, currency := row.DiscountInputCents.Int64, row.Currency
		c.Discount = &discountContent{Kind: "amount", AmountCents: &cents, Currency: &currency}
	}
	for i, r := range items {
		item := itemOf(r)
		id := r.ID
		c.Items[i] = itemContent{InputID: &id, CatalogItemID: item.CatalogItemID, Description: item.Description, Unit: item.Unit, UnitLabel: item.UnitLabel,
			Quantity: r.QuantityScaled, Width: int8From(r.WidthScaled), Height: int8From(r.HeightScaled), Length: int8From(r.LengthScaled),
			PriceCents: r.UnitPriceCents, Currency: r.UnitPriceCurrency}
	}
	for i, r := range terms {
		term := paymentTermOf(r)
		c.PaymentTerms[i] = termContent(term)
	}
	return c
}

func int8From(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	n := v.Int64
	return &n
}

// readAttempts bounds how many times a read starts again because a quote changed under it.
const readAttempts = 3

// readQuotes builds the aggregates of some rows of the company, reading their lines and payment terms in two queries for all of them.
//
// Under READ COMMITTED each query sees what was committed by then, and the reads take no lock. Every change of the content of a
// quote moves its revision in the same transaction, so the rows are read again after the lines and the terms: if no revision
// moved, all of it belongs to the same version; otherwise the read starts again from the new rows (005/BR-02, FR-012).
func (s *Service) readQuotes(ctx context.Context, tx db.Tx, p authz.Principal, rows []store.AppQuote) ([]Quote, error) {
	q := store.New(tx)
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	for attempt := 0; attempt < readAttempts; attempt++ {
		items, err := q.ListQuoteItems(ctx, store.ListQuoteItemsParams{TenantID: p.TenantID, QuoteIds: ids})
		if err != nil {
			return nil, fmt.Errorf("quote: list items: %w", db.MapError(err))
		}
		terms, err := q.ListQuotePaymentTerms(ctx, store.ListQuotePaymentTermsParams{TenantID: p.TenantID, QuoteIds: ids})
		if err != nil {
			return nil, fmt.Errorf("quote: list payment terms: %w", db.MapError(err))
		}
		current, err := q.ListQuotesByID(ctx, store.ListQuotesByIDParams{TenantID: p.TenantID, QuoteIds: ids})
		if err != nil {
			return nil, fmt.Errorf("quote: check revisions: %w", db.MapError(err))
		}
		currentOf := map[uuid.UUID]store.AppQuote{}
		for _, r := range current {
			currentOf[r.ID] = r
		}
		moved := false
		for i, r := range rows {
			if c, ok := currentOf[r.ID]; ok && c.Revision != r.Revision {
				rows[i], moved = c, true
			}
		}
		if !moved {
			return s.assemble(ctx, tx, p, rows, items, terms)
		}
	}
	return nil, fmt.Errorf("quote: the quotes kept changing while they were read: %w", db.ErrUnavailable)
}

// assemble joins rows with their lines and terms, and asks each project once whether it is archived.
func (s *Service) assemble(ctx context.Context, tx db.Tx, p authz.Principal, rows []store.AppQuote, items []store.AppQuoteItem, terms []store.AppQuotePaymentTerm) ([]Quote, error) {
	itemsOf := map[uuid.UUID][]store.AppQuoteItem{}
	for _, it := range items {
		itemsOf[it.QuoteID] = append(itemsOf[it.QuoteID], it)
	}
	termsOf := map[uuid.UUID][]store.AppQuotePaymentTerm{}
	for _, t := range terms {
		termsOf[t.QuoteID] = append(termsOf[t.QuoteID], t)
	}
	archivedOf := map[uuid.UUID]bool{}
	out := make([]Quote, len(rows))
	for i, r := range rows {
		archived, known := archivedOf[r.ProjectID]
		if !known {
			ref, err := s.d.Projects.CommercialProjectInTx(ctx, tx, p, r.ProjectID)
			if err != nil {
				return nil, projectError(err)
			}
			archived = ref.Archived
			archivedOf[r.ProjectID] = archived
		}
		out[i] = s.quoteOf(p, r, itemsOf[r.ID], termsOf[r.ID], archived)
	}
	return out, nil
}

// readQuote is readQuotes for one row.
func (s *Service) readQuote(ctx context.Context, tx db.Tx, p authz.Principal, row store.AppQuote) (Quote, error) {
	out, err := s.readQuotes(ctx, tx, p, []store.AppQuote{row})
	if err != nil {
		return Quote{}, err
	}
	return out[0], nil
}

// receiptOf is the receipt a confirmed command left.
func receiptOf(row store.AppQuoteCommand) Receipt {
	return Receipt{RequestID: row.RequestID, Kind: CommandKind(row.CommandKind), QuoteID: row.QuoteID, Status: Status(row.ResultStatus),
		QuoteRevision: row.ResultQuoteRevision, ProjectRevision: row.ResultProjectRevision}
}

// warningsOf are the warnings the command confirmed, kept for its replays.
func warningsOf(row store.AppQuoteCommand) []string {
	if !row.ResultWarningCode.Valid {
		return []string{}
	}
	return []string{row.ResultWarningCode.String}
}
