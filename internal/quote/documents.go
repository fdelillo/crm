package quote

import (
	"context"
	"errors"
	"expvar"
	"fmt"
	"log/slog"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/quote/store"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
)

const (
	// MaxDocumentBytes and MaxDocumentPages are the limits of a document, whatever its number of items: long texts, payment terms and
	// the logo weigh more than the items (005/P-3, plan §13). Both values are accepted; one more byte or page is not.
	MaxDocumentBytes = 15 << 20
	MaxDocumentPages = 100
)

var (
	// ErrDocumentTooLarge is a document past MaxDocumentBytes or MaxDocumentPages. It is never cut to fit: the preview answers it as
	// the 422 of its content.
	ErrDocumentTooLarge = errors.New("quote: the document is past its limits")
	// ErrUnreadableLogo is a logo whose image cannot be decoded, or a JPEG with too many scans to try. The company has a logo, so the
	// document is not made without it, and trying again gives the same: it is the 422 of the logo, until an administrator replaces or
	// removes it. A logo that the storage does not give is ErrProviderFailed instead (005/plan §4.3, contract 0.2.1).
	ErrUnreadableLogo = errors.New("quote: the logo of the company cannot be decoded")
)

// The counters of the documents, with closed keys and nothing of a company, a quote or a text (005/plan §12.1).
var (
	documentsTotal          = expvar.NewMap("quote_document_total")              // "preview/<outcome>"
	documentRenderDurations = expvar.NewMap("quote_document_render_duration_ms") // "<bucket>": renders per bucket
)

// DocumentProject is the project a document names: nothing of its costs, its margin or its balance.
type DocumentProject struct {
	ID     uuid.UUID
	Number string
	Name   string
}

// DocumentSnapshot is everything a document says, already read and computed: the renderer reads nothing else and computes no amount.
// The dates are days of the company, with no time. Valid until is inclusive (005/plan §4.3, DD-6, data-model §3.5).
type DocumentSnapshot struct {
	// Draft marks every page as a draft that was not sent.
	Draft        bool
	Labels       settings.Labels
	Company      references.DocumentContact
	Logo         *references.DocumentLogo // nil: the company has none
	Customer     references.DocumentContact
	CustomerID   uuid.UUID
	Project      DocumentProject
	Number       string
	Title        string
	Currency     string
	IssuedOn     time.Time
	ValidUntil   time.Time
	Terms        *string
	Observations *string
	Discount     *Discount
	VAT          VAT
	Items        []Item
	PaymentTerms []PaymentTerm
	Totals       Totals
}

// RenderedPDF is a document ready to be given.
type RenderedPDF struct {
	Data  []byte
	Pages int
}

// DocumentRenderer writes a snapshot as a PDF, with no network and interpreting no text of the user. It never cuts: a document with
// more than MaxDocumentPages is ErrDocumentTooLarge, and a logo that is not an image is ErrUnreadableLogo (ADR-040).
type DocumentRenderer interface {
	Render(ctx context.Context, snapshot DocumentSnapshot) (RenderedPDF, error)
}

// CompanyDocuments gives the identity of the company of the caller with its logo already read. It is called outside every transaction
// because it may wait for the storage. A logo that exists and cannot be read is an error, never a company without one.
type CompanyDocuments interface {
	BrandingDocument(ctx context.Context, p authz.Principal) (references.DocumentBranding, error)
}

// CustomerDocuments gives the identity and contact of a customer, in the caller's transaction and with no lock: never its other roles,
// notes or pay.
type CustomerDocuments interface {
	DocumentContactInTx(ctx context.Context, tx db.Tx, tenantID, customerID uuid.UUID) (references.DocumentContact, error)
}

// Preview is the PDF of a draft and the name it is downloaded with, which carries no personal data.
type Preview struct {
	PDF      RenderedPDF
	FileName string
}

// Preview renders a draft as its document would be if it were sent now, marked as a draft. It saves nothing: no document, link, object,
// receipt, audit nor change of status, also when it fails, so it has no request id (005/plan §4.3, DD-6, contract).
//
//  1. one read transaction, with no lock, checks the quote and takes everything the document says: a quote that is not the company's is
//     ErrNotFound; one that is not a draft, that has another revision or whose project is archived is ErrInvalidState; one with no items
//     or with a total of zero is refused with its fields;
//  2. with no connection held, the company and its logo are read and the PDF is rendered.
//
// The dates are the candidate ones: today in the time zone of the company, and the last day of the validity counted from it.
// T-005-B404 (005/US-3.1, FR-005, INV-1, INV-5, INV-8)
func (s *Service) Preview(ctx context.Context, p authz.Principal, id uuid.UUID, expectedRevision int64) (Preview, error) {
	if !canManage(p) {
		return Preview{}, authz.ErrForbidden
	}
	if !validRevision(expectedRevision) {
		return Preview{}, s.RejectInvalidCommand(ctx, p, id, uuid.Nil, FieldErrors{"expected_revision": "invalid_value"})
	}
	snapshot, validityDays, err := s.draftSnapshot(ctx, p, id, expectedRevision)
	if err != nil {
		return Preview{}, err
	}
	snapshot.Draft = true
	pdf, err := s.renderDocument(ctx, p, snapshot, validityDays)
	if err != nil {
		return Preview{}, err
	}
	return Preview{PDF: pdf, FileName: previewFileName(snapshot.Number)}, nil
}

// previewFileName says that the file is a draft, so it is not taken for the document the customer gets.
func previewFileName(number string) string { return number + "-borrador.pdf" }

// draftSnapshot reads what the document of a draft says, except for the company and the dates, and how many days it is valid.
func (s *Service) draftSnapshot(ctx context.Context, p authz.Principal, id uuid.UUID, expectedRevision int64) (DocumentSnapshot, int, error) {
	var out DocumentSnapshot
	validityDays := 0
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		row, err := store.New(tx).GetQuote(ctx, store.GetQuoteParams{TenantID: p.TenantID, ID: id})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("quote: get quote: %w", db.MapError(err))
		}
		q, err := s.readQuote(ctx, tx, p, row)
		if err != nil {
			return err
		}
		ref, err := s.d.Projects.CommercialProjectInTx(ctx, tx, p, q.ProjectID)
		if err != nil {
			return projectError(err)
		}
		if q.Status != StatusDraft || q.Revision != expectedRevision || ref.Archived {
			return ErrInvalidState
		}
		if fields := incompleteContent(q); fields != nil {
			return fields
		}
		customer, err := s.d.Customers.DocumentContactInTx(ctx, tx, p.TenantID, ref.CustomerID)
		if err != nil {
			return fmt.Errorf("quote: customer of the document: %w", integrityOf(err))
		}
		labels, err := s.d.Defaults.LabelsInTx(ctx, tx, p.TenantID)
		if err != nil {
			return fmt.Errorf("quote: names of the company: %w", err)
		}
		validityDays = q.ValidityDays
		out = DocumentSnapshot{Labels: labels, Customer: customer, CustomerID: ref.CustomerID,
			Project: DocumentProject{ID: ref.ID, Number: ref.Number, Name: ref.Name}, Number: FormatNumber(q.Number), Title: q.Title, Currency: q.Currency,
			Terms: q.Terms, Observations: q.Observations, Discount: q.Discount, VAT: q.VAT, Items: q.Items, PaymentTerms: q.PaymentTerms, Totals: q.Totals}
		return nil
	})
	return out, validityDays, err
}

// integrityOf keeps the "not found" of a provider from reading as the 404 of a quote that does exist: the customer of a project is
// never deleted, so one that is missing is broken data (the 500).
func integrityOf(err error) error {
	if errors.Is(err, db.ErrUnavailable) || errors.Is(err, db.ErrCanceled) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return errors.New(err.Error())
}

// incompleteContent says what a draft lacks to be a document: at least one item and a total above zero (005/P-3, INV-4).
func incompleteContent(q Quote) FieldErrors {
	switch {
	case len(q.Items) == 0:
		return FieldErrors{"items": "required"}
	case q.Totals.Total.AmountCents <= 0:
		return FieldErrors{"total": "invalid_value"}
	}
	return nil
}

// renderDocument completes a snapshot with the company and the dates and renders it, outside every transaction.
func (s *Service) renderDocument(ctx context.Context, p authz.Principal, snapshot DocumentSnapshot, validityDays int) (RenderedPDF, error) {
	branding, err := s.d.Company.BrandingDocument(ctx, p)
	if err != nil {
		if errors.Is(err, objectstore.ErrNotFound) || errors.Is(err, objectstore.ErrUnavailable) {
			return RenderedPDF{}, s.documentFailed(ctx, "branding", fmt.Errorf("%w: %w", ErrProviderFailed, err))
		}
		return RenderedPDF{}, s.documentFailed(ctx, "branding", fmt.Errorf("quote: company of the document: %w", err))
	}
	snapshot.Company, snapshot.Logo = branding.Company, branding.Logo
	snapshot.IssuedOn, snapshot.ValidUntil = documentDates(s.d.Clock.Now(), branding.Location, validityDays)

	started := time.Now()
	pdf, err := s.d.Renderer.Render(ctx, snapshot)
	documentRenderDurations.Add(renderBucket(time.Since(started)), 1)
	if err == nil {
		err = checkDocument(pdf)
	}
	switch {
	case err == nil:
		documentsTotal.Add("preview/ok", 1)
		return pdf, nil
	case errors.Is(err, ErrDocumentTooLarge):
		documentsTotal.Add("preview/too_large", 1)
		return RenderedPDF{}, FieldErrors{"document": "too_long"}
	case errors.Is(err, ErrUnreadableLogo):
		return RenderedPDF{}, s.documentFailed(ctx, "logo", fmt.Errorf("quote: logo of the document: %w", err))
	default:
		return RenderedPDF{}, s.documentFailed(ctx, "render", fmt.Errorf("quote: render document: %w", err))
	}
}

// documentFailed counts and logs a document that could not be made, by the stage that failed: never the cause, which may name a key
// (005/plan §12.1). A client that left is not a failure.
func (s *Service) documentFailed(ctx context.Context, stage string, err error) error {
	if ctx.Err() != nil {
		documentsTotal.Add("preview/canceled", 1)
		return err
	}
	documentsTotal.Add("preview/"+stage+"_failed", 1)
	s.d.Logger.LogAttrs(ctx, slog.LevelError, "quote document failed", slog.String("event", "quote_document_failed"), slog.String("operation", "preview"),
		slog.String("stage", stage), slog.String("request_id", httpx.RequestIDFrom(ctx)))
	return err
}

// documentDates are the day a document is issued, in the zone of its company, and its last valid day (005/BR-03, DD-6).
func documentDates(now time.Time, zone *time.Location, validityDays int) (issuedOn, validUntil time.Time) {
	y, m, d := now.In(zone).Date()
	issuedOn = time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	return issuedOn, issuedOn.AddDate(0, 0, validityDays)
}

// checkDocument applies the limits to a finished document.
func checkDocument(pdf RenderedPDF) error {
	switch {
	case len(pdf.Data) == 0 || pdf.Pages < 1:
		return errors.New("quote: the renderer gave an empty document")
	case len(pdf.Data) > MaxDocumentBytes || pdf.Pages > MaxDocumentPages:
		return ErrDocumentTooLarge
	}
	return nil
}

// renderBucket places the time of a render among the targets of the design (005/SC-002: under 3 s).
func renderBucket(d time.Duration) string {
	switch {
	case d <= 300*time.Millisecond:
		return "le_300ms"
	case d <= time.Second:
		return "le_1s"
	case d <= 3*time.Second:
		return "le_3s"
	default:
		return "gt_3s"
	}
}
