package quote

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/fdelillo/crm/internal/quote/store"
	"github.com/google/uuid"
)

// Share is how a sent quote is given to its customer: the public link, the channels already filled with it and where the PDF is
// downloaded to attach it by hand. A channel the customer does not have is nil. It is a secret: it is never logged.
type Share struct {
	PublicPDFURL           string
	WhatsAppURL            *string
	EmailURL               *string
	AttachmentDownloadPath string
}

// Share answers the active link of a quote and the channels of its customer as they are now. It sends nothing and proves no delivery: the
// person opens WhatsApp or the mail. A quote with no document, one that is over or invalidated, or a link that was revoked is
// ErrInvalidState, and nothing is created nor opened again. An expired quote and one of an archived project are still shared.
// T-005-B506 (005/US-3.5, FR-006, FR-017, FR-018, P-5, plan §8.2, INV-9, INV-16)
func (s *Service) Share(ctx context.Context, p authz.Principal, id uuid.UUID) (Share, error) {
	if !canManage(p) {
		return Share{}, authz.ErrForbidden
	}
	var out Share
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		if _, err := q.GetQuote(ctx, store.GetQuoteParams{TenantID: p.TenantID, ID: id}); err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("quote: get quote: %w", db.MapError(err))
		}
		row, err := q.GetQuoteShare(ctx, store.GetQuoteShareParams{TenantID: p.TenantID, QuoteID: id})
		if err != nil {
			if isNotFound(err) {
				return ErrInvalidState
			}
			return fmt.Errorf("quote: get share: %w", db.MapError(err))
		}
		link, ok := s.d.Links.url(row.KeyVersion, p.TenantID, row.LinkID)
		if !ok {
			// The key of the link was taken out of the configuration: the link does not open either, and only the operation can solve it.
			integrityFailures.Add("link_key_missing", 1)
			s.d.Logger.LogAttrs(ctx, slog.LevelError, "quote link key missing", slog.String("event", "quote_link_key_missing"),
				slog.String("tenant_id", p.TenantID.String()), slog.String("quote_id", id.String()), slog.String("request_id", httpx.RequestIDFrom(ctx)))
			return fmt.Errorf("%w: the key of the link is not configured", ErrProviderFailed)
		}
		snapshot, err := decodeSnapshot(int(row.SnapshotVersion), row.Snapshot)
		if err != nil {
			return err
		}
		channels, err := s.d.Customers.CustomerChannelsInTx(ctx, tx, p.TenantID, row.CustomerID)
		if err != nil {
			return fmt.Errorf("quote: channels of the customer: %w", integrityOf(err))
		}
		labels, err := s.d.Defaults.LabelsInTx(ctx, tx, p.TenantID)
		if err != nil {
			return fmt.Errorf("quote: names of the company: %w", err)
		}
		number := FormatNumber(row.Number)
		message := shareMessage(labels.Quote.Singular, number, snapshot.Company.Name, link)
		out = Share{PublicPDFURL: link, WhatsAppURL: whatsAppURL(channels.WhatsApp, message),
			EmailURL: emailURL(channels.Email, shareSubject(labels.Quote.Singular, number, snapshot.Company.Name), message), AttachmentDownloadPath: "/api/v1/quotes/" + id.String() + "/pdf"}
		return nil
	})
	if err != nil {
		return Share{}, err
	}
	return out, nil
}

// shareSubject names the quote as the company does, with no article, so it reads well whatever the gender of the name.
func shareSubject(label, number, company string) string {
	return capitalized(oneLine(label)) + " " + number + " de " + oneLine(company)
}

func shareMessage(label, number, company, link string) string {
	return shareSubject(label, number, company) + ": " + link
}

// oneLine keeps a name in one line: a line break would be another header in a mail.
func oneLine(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
}

func capitalized(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

// whatsAppURL opens a chat with the message written, or is nil with no number.
func whatsAppURL(number *string, message string) *string {
	if number == nil {
		return nil
	}
	out := "https://wa.me/" + percentEncoded(*number) + "?text=" + percentEncoded(message)
	return &out
}

// emailURL opens a mail with its recipient, subject and body written (RFC 6068), or is nil with no address. It cannot carry the PDF.
func emailURL(address *string, subject, body string) *string {
	if address == nil {
		return nil
	}
	user, domain, _ := cutLast(*address, "@")
	out := "mailto:" + percentEncoded(user) + "@" + percentEncoded(domain) + "?subject=" + percentEncoded(subject) + "&body=" + percentEncoded(body)
	return &out
}

func cutLast(s, sep string) (before, after string, found bool) {
	if i := strings.LastIndex(s, sep); i >= 0 {
		return s[:i], s[i+len(sep):], true
	}
	return s, "", false
}

// percentEncoded leaves only the unreserved characters of RFC 3986: a space is %20, never the "+" of a form, which a mail shows as it is.
func percentEncoded(s string) string {
	const hexadecimal = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '.' || c == '_' || c == '~' {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hexadecimal[c>>4])
		b.WriteByte(hexadecimal[c&15])
	}
	return b.String()
}
