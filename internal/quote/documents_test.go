package quote

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/google/uuid"
)

// T-005-B401 (005/P-3, plan §13): the limits of a finished document, whatever its number of items. Each one is accepted to the last
// byte and page, and one more is refused, never cut.
func TestDocumentLimits(t *testing.T) {
	for _, c := range []struct {
		bytes, pages int
		want         error
	}{
		{15<<20 - 1, 1, nil}, {15 << 20, 1, nil}, {15<<20 + 1, 1, ErrDocumentTooLarge},
		{1, 99, nil}, {1, 100, nil}, {1, 101, ErrDocumentTooLarge}, {15 << 20, 100, nil},
	} {
		if err := checkDocument(RenderedPDF{Data: make([]byte, c.bytes), Pages: c.pages}); !errors.Is(err, c.want) {
			t.Errorf("%d bytes, %d pages: %v, want %v", c.bytes, c.pages, err, c.want)
		}
	}
	for _, empty := range []RenderedPDF{{}, {Pages: 1}, {Data: []byte("%PDF")}} {
		if err := checkDocument(empty); err == nil || errors.Is(err, ErrDocumentTooLarge) {
			t.Errorf("an empty document: %v", err)
		}
	}
}

// T-005-B401 (005/BR-03, DD-6): a document is issued on the day of its company, not of the server, and is valid to the last day counted
// from it, over the end of a month, of a year and a leap day.
func TestDocumentDates(t *testing.T) {
	buenosAires, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		now          time.Time
		zone         *time.Location
		days         int
		issued, last string
	}{
		{time.Date(2027, 1, 1, 2, 59, 59, 0, time.UTC), buenosAires, 1, "2026-12-31", "2027-01-01"},
		{time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC), buenosAires, 1, "2027-01-01", "2027-01-02"},
		{time.Date(2027, 1, 1, 2, 59, 59, 0, time.UTC), time.UTC, 365, "2027-01-01", "2028-01-01"},
		{time.Date(2028, 2, 28, 12, 0, 0, 0, time.UTC), buenosAires, 1, "2028-02-28", "2028-02-29"},
		{time.Date(2028, 2, 28, 12, 0, 0, 0, time.UTC), buenosAires, 365, "2028-02-28", "2029-02-27"},
	} {
		issued, last := documentDates(c.now, c.zone, c.days)
		if issued.Format(dateLayout) != c.issued || last.Format(dateLayout) != c.last {
			t.Errorf("%s in %s, %d days: %s to %s, want %s to %s", c.now, c.zone, c.days, issued.Format(dateLayout), last.Format(dateLayout), c.issued, c.last)
		}
	}
}

// T-005-B401, T-005-B403 (005/INV-4): what is not a document yet says which field it lacks.
func TestIncompleteContent(t *testing.T) {
	item := Item{Quantity: 100}
	for name, c := range map[string]struct {
		q     Quote
		field string
		code  string
	}{
		"no items":        {Quote{}, "items", "required"},
		"a total of zero": {Quote{Items: []Item{item}}, "total", "invalid_value"},
		"complete":        {Quote{Items: []Item{item}, Totals: Totals{Total: Money{AmountCents: 1}}}, "", ""},
	} {
		got := incompleteContent(c.q)
		if (c.field == "") != (got == nil) || got[c.field] != c.code {
			t.Errorf("%s: %v", name, got)
		}
	}
}

type brandingFunc func(context.Context, authz.Principal) (references.DocumentBranding, error)

func (f brandingFunc) BrandingDocument(ctx context.Context, p authz.Principal) (references.DocumentBranding, error) {
	return f(ctx, p)
}

type rendererFunc func(context.Context, DocumentSnapshot) (RenderedPDF, error)

func (f rendererFunc) Render(ctx context.Context, s DocumentSnapshot) (RenderedPDF, error) {
	return f(ctx, s)
}

// T-005-B401, T-005-B403 (005/plan §4.3, §9): each way a document can fail. A logo that the storage does not give is the
// recoverable error, and the renderer is never asked for a document without it; one whose image cannot be used is its own error, since
// trying again does not help; a document past its limits is its fields; a bug of the
// renderer is neither; a database that is down stays what it is.
func TestRenderDocumentErrors(t *testing.T) {
	company := references.DocumentBranding{Company: references.DocumentContact{Name: "Taller"}, Location: time.UTC}
	small := RenderedPDF{Data: []byte("%PDF"), Pages: 1}
	bug := errors.New("test: bug")
	for name, c := range map[string]struct {
		brandingErr error
		pdf         RenderedPDF
		renderErr   error
		want        error
		not         []error
	}{
		"storage down":          {brandingErr: objectstore.ErrUnavailable, want: ErrProviderFailed},
		"object missing":        {brandingErr: objectstore.ErrNotFound, want: ErrProviderFailed, not: []error{ErrNotFound, db.ErrNotFound}},
		"database down":         {brandingErr: db.ErrUnavailable, want: db.ErrUnavailable, not: []error{ErrProviderFailed}},
		"logo that is no image": {renderErr: fmt.Errorf("test: %w", ErrUnreadableLogo), want: ErrUnreadableLogo, not: []error{ErrProviderFailed}},
		"bug of the renderer":   {renderErr: bug, want: bug, not: []error{ErrProviderFailed, ErrInvalidState}},
		"empty document":        {not: []error{ErrProviderFailed, ErrInvalidState}},
	} {
		t.Run(name, func(t *testing.T) {
			rendered := false
			deps := unitDeps(t)
			deps.Company = brandingFunc(func(context.Context, authz.Principal) (references.DocumentBranding, error) {
				return company, c.brandingErr
			})
			deps.Renderer = rendererFunc(func(context.Context, DocumentSnapshot) (RenderedPDF, error) {
				rendered = true
				return c.pdf, c.renderErr
			})
			out, _, err := NewService(deps).renderDocument(context.Background(), authz.Principal{TenantID: uuid.New()}, "send", &DocumentSnapshot{}, 15, time.Now())
			if err == nil || out.Data != nil || c.want != nil && !errors.Is(err, c.want) {
				t.Fatalf("err = %v, want %v", err, c.want)
			}
			for _, not := range c.not {
				if errors.Is(err, not) {
					t.Errorf("err = %v is also %v", err, not)
				}
			}
			if rendered != (c.brandingErr == nil) {
				t.Errorf("rendered = %v", rendered)
			}
		})
	}
	for name, c := range map[string]struct {
		pdf RenderedPDF
		err error
	}{"past its pages": {err: ErrDocumentTooLarge}, "past its bytes": {pdf: RenderedPDF{Data: make([]byte, MaxDocumentBytes+1), Pages: 1}}} {
		deps := unitDeps(t)
		deps.Company = brandingFunc(func(context.Context, authz.Principal) (references.DocumentBranding, error) { return company, nil })
		deps.Renderer = rendererFunc(func(context.Context, DocumentSnapshot) (RenderedPDF, error) { return c.pdf, c.err })
		var fields FieldErrors
		if _, _, err := NewService(deps).renderDocument(context.Background(), authz.Principal{}, "send", &DocumentSnapshot{}, 15, time.Now()); !errors.As(err, &fields) || fields["document"] != "too_long" {
			t.Errorf("%s: %v", name, err)
		}
	}
	deps := unitDeps(t)
	deps.Company = brandingFunc(func(context.Context, authz.Principal) (references.DocumentBranding, error) { return company, nil })
	deps.Renderer = rendererFunc(func(_ context.Context, s DocumentSnapshot) (RenderedPDF, error) {
		if s.Company.Name != "Taller" || s.Logo != nil || !s.ValidUntil.Equal(s.IssuedOn.AddDate(0, 0, 15)) {
			t.Errorf("snapshot = %+v", s)
		}
		return small, nil
	})
	if out, zone, err := NewService(deps).renderDocument(context.Background(), authz.Principal{}, "send", &DocumentSnapshot{}, 15, time.Now()); err != nil || out.Pages != 1 || zone != time.UTC {
		t.Fatalf("a document that is right: %v", err)
	}
}

// The name of the download is generated from the number alone: it has to stay safe in a header (005/plan §5, contract).
func TestPreviewFileNameHasNoPersonalData(t *testing.T) {
	for n, want := range map[int64]string{1: "PR-0001-borrador.pdf", 12345: "PR-12345-borrador.pdf"} {
		if got := previewFileName(FormatNumber(n)); got != want || strings.ContainsAny(got, "\"\\\r\n;") {
			t.Errorf("file name = %q, want %q", got, want)
		}
	}
}
