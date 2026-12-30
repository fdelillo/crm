package quote

import (
	"crypto/sha256"
	"encoding/binary"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/fdelillo/crm/internal/authz"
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
// it and the status admits it: the edition, the copy, the retirements, the PDF, the emission and the link arrive with their
// phases, so in this one every action is off. Approving and voiding stay off while their providers are not real, and even
// then until the approval flow of 005 exists (005/DD-1, DD-8, INV-10).
func (s *Service) capabilities(authz.Principal, store.AppQuote) Capabilities {
	return Capabilities{}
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

func intFrom(v pgtype.Int4) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int32)
	return &n
}

// quoteOf builds the aggregate of a row. The money is in the currency of the quote.
func (s *Service) quoteOf(p authz.Principal, row store.AppQuote) Quote {
	money := func(cents int64) Money { return Money{AmountCents: cents, Currency: row.Currency} }
	q := Quote{ID: row.ID, ProjectID: row.ProjectID, Number: row.Number, Title: row.Title, Currency: row.Currency,
		Status: observableStatus(row.StoredStatus), Revision: row.Revision, ValidityDays: int(row.ValidityDays),
		Terms: textFrom(row.Terms), Observations: textFrom(row.Observations), VAT: VAT{Kind: row.VatKind, BasisPoints: intFrom(row.VatBasisPoints)},
		Totals: Totals{Subtotal: money(row.SubtotalCents), Discount: money(row.DiscountCents), Net: money(row.NetCents),
			VAT: money(row.VatCents), Total: money(row.TotalCents)},
		InvalidatedAt: row.InvalidatedAt, InvalidationCode: textFrom(row.InvalidationCode), Capabilities: s.capabilities(p, row),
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
	return q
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
