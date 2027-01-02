package quote

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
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

// canCancel is the permission of a cancellation: only an administrator has quotes.cancel (005/DD-8, INV-9).
func canCancel(p authz.Principal) bool { return canManage(p) && authz.Can(p.Role, authz.QuotesCancel) }

// canRevokeLinks is the permission to close a public link: only an administrator has quotes.links.revoke (005/DD-8, INV-9).
func canRevokeLinks(p authz.Principal) bool {
	return canManage(p) && authz.Can(p.Role, authz.QuotesLinksRevoke)
}

// validRevision is a revision a client can have read: from 1 to the largest integer of a JSON number.
func validRevision(n int64) bool { return n >= 1 && n <= maxSafeInteger }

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

// optionalText is an optional text in a fingerprint: whether it came goes apart from what it says, so none is never an empty one.
func optionalText(s *string) []string {
	if s == nil {
		return []string{"absent"}
	}
	return []string{"present", *s}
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

// validity is until when an emitted quote is valid, as its document froze it: the last day and the zone the company had then. A later
// change of the zone of the company moves nothing (005/BR-03, INV-17).
type validity struct {
	until time.Time // the date alone counts
	zone  *time.Location
}

// observableStatus is the status a quote shows. A sent quote is expired from the day after its validity in the zone of its document. It
// is read off the clock and never written; no other status expires. v is nil for a quote with no document (005/BR-03, INV-17).
// T-005-B303 (005/BR-03, DD-6, INV-17)
func observableStatus(stored string, v *validity, now time.Time) Status {
	if stored == string(StatusSent) && v != nil && now.In(v.zone).Format(dateLayout) > v.until.Format(dateLayout) {
		return StatusExpired
	}
	return Status(stored)
}

// emission is the document and the link of a quote that was sent, with its validity read.
type emission struct {
	document Document
	link     Link
	validity validity
}

// emissionOf reads the emission of a row. Its zone is one the company had: a name that cannot be loaded is broken data.
func emissionOf(r store.ListQuoteEmissionsRow) (*emission, error) {
	zone, err := time.LoadLocation(r.DocumentTimezone)
	if err != nil {
		return nil, fmt.Errorf("quote: zone of document %s: %w", r.DocumentID, err)
	}
	return &emission{validity: validity{until: r.ValidUntil.Time, zone: zone}, link: Link{ID: r.LinkID, RevokedAt: r.RevokedAt},
		document: Document{ID: r.DocumentID, CustomerID: r.CustomerID, Currency: r.Currency, SentAt: r.SentAt, IssuedOn: r.IssuedOn.Time.Format(dateLayout),
			ValidUntil: r.ValidUntil.Time.Format(dateLayout), Timezone: r.DocumentTimezone, ByteSize: r.ByteSize, PageCount: int(r.PageCount)}}, nil
}

// capabilities is what the caller can do with a quote. Each action is on only when its operation is delivered, the role allows
// it, the status admits it and so does the project: both roles edit a draft, copy a quote that is not approved and discard a draft or a
// sent one, always in an active project; only an administrator cancels, also in an archived one. Both preview and send a draft of an active
// project; one with no items or with a total of zero keeps the capability and is refused with its fields, like the form that lacks
// them. Both download the PDF of a quote that was sent, whatever happened to it later, and share it while its link is open and the quote is
// neither over nor invalidated, also in an archived project; only an administrator closes the link. It says the same as the commands, which
// check it again under their locks. e is nil for a quote that was never sent. Approving and voiding stay off
// while their providers are not real, and even then until the approval flow of 005 exists (005/DD-1, DD-8, INV-10, ui.md §9).
// T-005-B204, T-005-B302, T-005-B404, T-005-B502, T-005-B506 (005/FR-005, FR-006, FR-012, FR-014, FR-015, FR-017, P-2, DD-8)
func (s *Service) capabilities(p authz.Principal, row store.AppQuote, e *emission, projectArchived bool) Capabilities {
	active := canManage(p) && !projectArchived
	open := e != nil && e.link.RevokedAt == nil && row.InvalidatedAt == nil &&
		(row.StoredStatus == string(StatusSent) || row.StoredStatus == string(StatusApproved))
	return Capabilities{
		Edit:        active && row.StoredStatus == string(StatusDraft),
		Duplicate:   active && canBeCopied(row.StoredStatus),
		Discard:     active && canBeRetired(row.StoredStatus),
		Preview:     active && row.StoredStatus == string(StatusDraft),
		Send:        active && row.StoredStatus == string(StatusDraft),
		DownloadPDF: canManage(p) && e != nil,
		Share:       canManage(p) && open,
		RevokeLink:  canRevokeLinks(p) && open,
		Cancel:      canCancel(p) && canBeRetired(row.StoredStatus),
	}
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

// quoteOf builds the aggregate of a row with its lines and payment terms, in their order, and its emission, nil for a quote that was never
// sent. The money is in the currency of the quote.
func (s *Service) quoteOf(p authz.Principal, row store.AppQuote, items []store.AppQuoteItem, terms []store.AppQuotePaymentTerm, e *emission, projectArchived bool) Quote {
	var valid *validity
	if e != nil {
		valid = &e.validity
	}
	money := func(cents int64) Money { return Money{AmountCents: cents, Currency: row.Currency} }
	q := Quote{ID: row.ID, ProjectID: row.ProjectID, Number: row.Number, Title: row.Title, Currency: row.Currency,
		Status: observableStatus(row.StoredStatus, valid, s.d.Clock.Now()), Revision: row.Revision, ValidityDays: int(row.ValidityDays),
		Terms: textFrom(row.Terms), Observations: textFrom(row.Observations), VAT: VAT{Kind: row.VatKind, BasisPoints: intFrom(row.VatBasisPoints)},
		Totals: Totals{Subtotal: money(row.SubtotalCents), Discount: money(row.DiscountCents), Net: money(row.NetCents),
			VAT: money(row.VatCents), Total: money(row.TotalCents)},
		InvalidatedAt: row.InvalidatedAt, InvalidationCode: textFrom(row.InvalidationCode), Capabilities: s.capabilities(p, row, e, projectArchived),
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
	if e != nil {
		document, link := e.document, e.link
		q.Document, q.Link = &document, &link
	}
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

// readQuotes builds the aggregates of some rows of the company, reading their lines, payment terms, emissions and last retirements in one
// query each for all of them.
//
// Under READ COMMITTED each query sees what was committed by then, and the reads take no lock. Every change of the content or
// the status of a quote moves its revision in the same transaction, so the rows are read again after the rest: if no revision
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
		retirements, err := q.ListLastRetirements(ctx, store.ListLastRetirementsParams{TenantID: p.TenantID, QuoteIds: ids})
		if err != nil {
			return nil, fmt.Errorf("quote: list retirements: %w", db.MapError(err))
		}
		emissions, err := q.ListQuoteEmissions(ctx, store.ListQuoteEmissionsParams{TenantID: p.TenantID, QuoteIds: ids})
		if err != nil {
			return nil, fmt.Errorf("quote: list documents: %w", db.MapError(err))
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
			return s.assemble(ctx, tx, p, rows, items, terms, emissions, retirements)
		}
	}
	return nil, fmt.Errorf("quote: the quotes kept changing while they were read: %w", db.ErrUnavailable)
}

// assemble joins rows with their lines, terms, emission and last retirement, and asks each project once whether it is archived.
func (s *Service) assemble(ctx context.Context, tx db.Tx, p authz.Principal, rows []store.AppQuote, items []store.AppQuoteItem, terms []store.AppQuotePaymentTerm,
	emissions []store.ListQuoteEmissionsRow, retirements []store.AppQuoteEvent) ([]Quote, error) {
	retirementOf, err := s.retirementsOf(ctx, tx, p.TenantID, retirements)
	if err != nil {
		return nil, err
	}
	itemsOf := map[uuid.UUID][]store.AppQuoteItem{}
	for _, it := range items {
		itemsOf[it.QuoteID] = append(itemsOf[it.QuoteID], it)
	}
	termsOf := map[uuid.UUID][]store.AppQuotePaymentTerm{}
	for _, t := range terms {
		termsOf[t.QuoteID] = append(termsOf[t.QuoteID], t)
	}
	emissionsOf := map[uuid.UUID]*emission{}
	for _, r := range emissions {
		if emissionsOf[r.QuoteID], err = emissionOf(r); err != nil {
			return nil, err
		}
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
		out[i] = s.quoteOf(p, r, itemsOf[r.ID], termsOf[r.ID], emissionsOf[r.ID], archived)
		if last, ok := retirementOf[r.ID]; ok {
			out[i].LastRetirement = &last
		}
	}
	return out, nil
}

// retirementsOf names who did each retirement, by quote, with one read of the users for all of them. With no retirement it reads
// nothing. A user is never deleted, so one that is missing is broken data: the provider says it with a "not found" of its own, which
// here is ErrHistoryIntegrity and does not wrap it, because outside it would read as the 404 of a quote that does exist. Neither is
// there an answer with a blank name. Any other error of the provider is given as it came (a provider that is down is the 503).
// T-005-B302, T-005-B305 AU-04 (005/FR-015, data-model §3.8)
func (s *Service) retirementsOf(ctx context.Context, tx db.Tx, tenantID uuid.UUID, events []store.AppQuoteEvent) (map[uuid.UUID]Retirement, error) {
	if len(events) == 0 {
		return nil, nil
	}
	var actors []uuid.UUID
	for _, e := range events {
		if !slices.Contains(actors, e.ActorUserID) {
			actors = append(actors, e.ActorUserID)
		}
	}
	names, err := s.d.Authors.AuthorNamesInTx(ctx, tx, tenantID, actors)
	if errors.Is(err, db.ErrNotFound) {
		return nil, ErrHistoryIntegrity
	}
	if err != nil {
		return nil, fmt.Errorf("quote: author names: %w", err)
	}
	out := make(map[uuid.UUID]Retirement, len(events))
	for _, e := range events {
		name := names[e.ActorUserID]
		if name == "" {
			return nil, fmt.Errorf("%w: %s", ErrHistoryIntegrity, e.ActorUserID)
		}
		out[e.QuoteID] = Retirement{EventID: e.ID, Kind: RetirementKind(e.Kind), Reason: textFrom(e.Reason), CreatedAt: e.CreatedAt,
			Actor: Author{ID: e.ActorUserID, Name: name}}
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

// insertReceipt writes the receipt of a command. When the request id is the one that fails, it was taken at the same time by another
// command, of this project or of another one: a conflict.
func insertReceipt(ctx context.Context, q *store.Queries, args store.InsertQuoteCommandParams) (store.AppQuoteCommand, error) {
	cmd, err := q.InsertQuoteCommand(ctx, args)
	if err == nil {
		return cmd, nil
	}
	var taken *db.ConstraintError
	if errors.As(db.MapError(err), &taken) && taken.Constraint == requestKey {
		return store.AppQuoteCommand{}, ErrRequestConflict
	}
	return store.AppQuoteCommand{}, fmt.Errorf("quote: insert receipt: %w", db.MapError(err))
}

// receiptOf is the receipt a confirmed command left.
func receiptOf(row store.AppQuoteCommand) Receipt {
	out := Receipt{RequestID: row.RequestID, Kind: CommandKind(row.CommandKind), QuoteID: row.QuoteID, Status: Status(row.ResultStatus),
		QuoteRevision: row.ResultQuoteRevision, ProjectRevision: row.ResultProjectRevision}
	if row.DocumentID.Valid {
		id := row.DocumentID.UUID
		out.DocumentID = &id
	}
	return out
}

// warningsOf are the warnings the command confirmed, kept for its replays.
func warningsOf(row store.AppQuoteCommand) []string {
	if !row.ResultWarningCode.Valid {
		return []string{}
	}
	return []string{row.ResultWarningCode.String}
}
