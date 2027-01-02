package quote

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote/store"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func testRow() store.AppQuote {
	return store.AppQuote{ID: uuid.New(), ProjectID: uuid.New(), Number: 7, Title: "Propuesta", Currency: "USD", StoredStatus: "draft", Revision: 1,
		ValidityDays: 15, DiscountKind: "none", VatKind: "none", CreatedAt: time.Now(), UpdatedAt: time.Now()}
}

// noRunner fails the test if a transaction is opened: a refusal by permission happens before anything is looked up.
type noRunner struct{ t *testing.T }

func (r noRunner) InTenantTx(context.Context, uuid.UUID, func(context.Context, db.Tx) error) error {
	r.t.Error("a transaction was opened")
	return errors.New("no transaction expected")
}

func (r noRunner) InSystemTx(context.Context, db.SystemRole, func(context.Context, db.Tx) error) error {
	r.t.Error("a system transaction was opened")
	return errors.New("no transaction expected")
}

type noProjects struct{}

func (noProjects) LockCommercialProjectInTx(context.Context, db.Tx, authz.Principal, uuid.UUID) (project.CommercialReference, error) {
	return project.CommercialReference{}, errors.New("not expected")
}

func (noProjects) CommercialProjectInTx(context.Context, db.Tx, authz.Principal, uuid.UUID) (project.CommercialReference, error) {
	return project.CommercialReference{}, errors.New("not expected")
}

func (noProjects) CoversLinksOf(src project.LinkSource) bool { return src == project.LinkSourceQuotes }

// uncoveredProjects are projects whose guard of links does not read quotes (NoCommercialLinks, or one of the ledger or cash only).
type uncoveredProjects struct{ noProjects }

func (uncoveredProjects) CoversLinksOf(project.LinkSource) bool { return false }

type noDefaults struct{}

func (noDefaults) QuoteDefaultsInTx(context.Context, db.Tx, uuid.UUID) (settings.QuoteDefaults, error) {
	return settings.QuoteDefaults{}, errors.New("not expected")
}

func (noDefaults) CatalogItemsInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]settings.CatalogItem, error) {
	return nil, errors.New("not expected")
}

type noAuthors struct{}

func (noAuthors) AuthorNamesInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) (map[uuid.UUID]string, error) {
	return nil, errors.New("not expected")
}

func (noDefaults) LabelsInTx(context.Context, db.Tx, uuid.UUID) (settings.Labels, error) {
	return settings.Labels{}, errors.New("not expected")
}

type noCustomers struct{}

func (noCustomers) DocumentContactInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (references.DocumentContact, error) {
	return references.DocumentContact{}, errors.New("not expected")
}

func (noCustomers) LockCustomerForQuoteInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (references.CustomerState, error) {
	return references.CustomerState{}, errors.New("not expected")
}

func (noCustomers) CustomerChannelsInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (references.CustomerChannels, error) {
	return references.CustomerChannels{}, errors.New("not expected")
}

type noStorage struct{}

func (noStorage) Put(context.Context, string, io.Reader, int64, string) error {
	return errors.New("not expected")
}

func (noStorage) Get(context.Context, string) (io.ReadCloser, objectstore.ObjectInfo, error) {
	return nil, objectstore.ObjectInfo{}, errors.New("not expected")
}

func (noStorage) Delete(context.Context, string) error { return errors.New("not expected") }

type noCompany struct{}

func (noCompany) BrandingDocument(context.Context, authz.Principal) (references.DocumentBranding, error) {
	return references.DocumentBranding{}, errors.New("not expected")
}

type noRenderer struct{}

func (noRenderer) Render(context.Context, DocumentSnapshot) (RenderedPDF, error) {
	return RenderedPDF{}, errors.New("not expected")
}

func unitDeps(t *testing.T) Deps {
	return Deps{Runner: noRunner{t}, Audit: audit.NewRecorder(), Clock: clock.Real{}, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Projects: noProjects{}, Defaults: noDefaults{}, Authors: noAuthors{},
		Customers: noCustomers{}, Company: noCompany{}, Renderer: noRenderer{}, Storage: noStorage{},
		Links: testLinks(t, LinkKey{"v1", testKey('a')}), Ledger: UnavailableApprovalLedger{}, ProjectApprovals: UnavailableProjectApprovals{}}
}

// A service with a missing collaborator is a bug of the startup: it does not start.
func TestNewServiceRefusesMissingDependencies(t *testing.T) {
	for name, drop := range map[string]func(*Deps){
		"runner": func(d *Deps) { d.Runner = nil }, "audit": func(d *Deps) { d.Audit = nil }, "clock": func(d *Deps) { d.Clock = nil },
		"logger": func(d *Deps) { d.Logger = nil }, "projects": func(d *Deps) { d.Projects = nil }, "defaults": func(d *Deps) { d.Defaults = nil },
		"authors": func(d *Deps) { d.Authors = nil }, "customers": func(d *Deps) { d.Customers = nil }, "company": func(d *Deps) { d.Company = nil },
		"renderer": func(d *Deps) { d.Renderer = nil }, "storage": func(d *Deps) { d.Storage = nil }, "public links": func(d *Deps) { d.Links = nil },
		"ledger": func(d *Deps) { d.Ledger = nil }, "project approvals": func(d *Deps) { d.ProjectApprovals = nil },
		// T-005-B107 (005/CL-13, ADR-048, INV-23): projects whose guard of links does not read quotes.
		"projects without the guard of quotes": func(d *Deps) { d.Projects = uncoveredProjects{} },
	} {
		t.Run(name, func(t *testing.T) {
			d := unitDeps(t)
			drop(&d)
			defer func() {
				if recover() == nil {
					t.Fatal("NewService accepted a missing dependency")
				}
			}()
			NewService(d)
		})
	}
}

// T-005-B103, T-005-B105 (005/DD-8, ADR-041, INV-9): every use case checks its permissions before it opens a transaction, so a
// role without them learns nothing of an id, real or invented. An Operator keeps quotes.manage and is refused only the
// cancellation (T-005-B301), the revocation of a link (T-005-B505), the approval and its void; nobody without projects.manage gets anything.
func TestUseCasesCheckPermissionsBeforeAnyLookup(t *testing.T) {
	s := NewService(unitDeps(t))
	ctx := context.Background()
	operator := authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleOperator}
	nobody := authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.Role("otro")}
	calls := map[string]func(authz.Principal) error{
		"create": func(p authz.Principal) error {
			_, err := s.Create(ctx, p, NewQuote{RequestID: uuid.New(), ProjectID: uuid.New(), Title: "Propuesta"}, RequestMeta{})
			return err
		},
		"get": func(p authz.Principal) error { _, err := s.Get(ctx, p, uuid.New()); return err },
		"list": func(p authz.Principal) error {
			_, err := s.List(ctx, p, uuid.New(), ListFilter{})
			return err
		},
		"reject an invalid creation": func(p authz.Principal) error {
			return s.RejectInvalidCreate(ctx, p, uuid.New(), uuid.New(), FieldErrors{"title": "required"})
		},
		"replace": func(p authz.Principal) error {
			_, err := s.Replace(ctx, p, uuid.New(), Replacement{RequestID: uuid.New(), ExpectedRevision: 1, Title: "Propuesta", ValidityDays: 15,
				VAT: VAT{Kind: "none"}}, RequestMeta{})
			return err
		},
		"reject an invalid replacement": func(p authz.Principal) error {
			return s.RejectInvalidCommand(ctx, p, uuid.New(), uuid.New(), FieldErrors{"title": "required"})
		},
		"duplicate": func(p authz.Principal) error {
			_, err := s.Duplicate(ctx, p, uuid.New(), NewCopy{RequestID: uuid.New(), ExpectedRevision: 1, ExpectedProjectRevision: 1}, RequestMeta{})
			return err
		},
		"preview": func(p authz.Principal) error { _, err := s.Preview(ctx, p, uuid.New(), 1); return err },
		"discard": func(p authz.Principal) error {
			_, err := s.Discard(ctx, p, uuid.New(), NewRetirement{RequestID: uuid.New(), ExpectedRevision: 1}, RequestMeta{})
			return err
		},
		"cancel": func(p authz.Principal) error {
			reason := "Cliente equivocado"
			_, err := s.Cancel(ctx, p, uuid.New(), NewRetirement{RequestID: uuid.New(), ExpectedRevision: 1, Reason: &reason}, RequestMeta{})
			return err
		},
		"send": func(p authz.Principal) error {
			_, err := s.Send(ctx, p, uuid.New(), NewEmission{RequestID: uuid.New(), ExpectedRevision: 1, ExpectedProjectRevision: 1}, RequestMeta{})
			return err
		},
		"download": func(p authz.Principal) error { _, err := s.DownloadPDF(ctx, p, uuid.New()); return err },
		"share":    func(p authz.Principal) error { _, err := s.Share(ctx, p, uuid.New()); return err },
		"revoke link": func(p authz.Principal) error {
			reason := "Se mandó por error"
			_, err := s.RevokeLink(ctx, p, uuid.New(), NewRetirement{RequestID: uuid.New(), ExpectedRevision: 1, Reason: &reason}, RequestMeta{})
			return err
		},
		"approve":       func(p authz.Principal) error { return s.Approve(ctx, p, uuid.New()) },
		"void approval": func(p authz.Principal) error { return s.VoidApproval(ctx, p, uuid.New()) },
	}
	for name, call := range calls {
		if err := call(nobody); !errors.Is(err, authz.ErrForbidden) {
			t.Errorf("%s without permissions = %v, want ErrForbidden", name, err)
		}
	}
	for _, name := range []string{"cancel", "revoke link", "approve", "void approval"} {
		if err := calls[name](operator); !errors.Is(err, authz.ErrForbidden) {
			t.Errorf("%s by an Operator = %v, want ErrForbidden", name, err)
		}
	}
}

// T-005-B101 (005/plan §8.1, INV-3): the aggregate of a row carries its money in the currency of the quote, a discount of either kind
// or none, and a VAT of none or a rate; a new draft has no discount, no VAT and its totals in zero.
func TestQuoteOfRow(t *testing.T) {
	s := NewService(unitDeps(t))
	row := testRow()
	q := s.quoteOf(authz.Principal{Role: authz.RoleAdmin}, row, nil, nil, nil, false)
	if q.Discount != nil || q.VAT.Kind != "none" || q.VAT.BasisPoints != nil || q.Totals.Total != (Money{0, "USD"}) || q.Status != StatusDraft ||
		q.DuplicatedFromID != nil || q.Terms != nil {
		t.Fatalf("new draft = %+v", q)
	}
	row.DiscountKind, row.DiscountBasisPoints = "percent", pgtype.Int4{Int32: 1000, Valid: true}
	row.VatKind, row.VatBasisPoints = "rate", pgtype.Int4{Int32: 2100, Valid: true}
	row.SubtotalCents, row.DiscountCents, row.NetCents, row.VatCents, row.TotalCents = 10000, 1000, 9000, 1890, 10890
	q = s.quoteOf(authz.Principal{Role: authz.RoleAdmin}, row, nil, nil, nil, false)
	if q.Discount == nil || q.Discount.Kind != "percent" || *q.Discount.BasisPoints != 1000 || q.Discount.Amount != nil || *q.VAT.BasisPoints != 2100 ||
		q.Totals.Net != (Money{9000, "USD"}) || q.Totals.VAT != (Money{1890, "USD"}) || q.Totals.Total != (Money{10890, "USD"}) {
		t.Fatalf("percent and rate = %+v", q)
	}
	row.DiscountKind, row.DiscountBasisPoints, row.DiscountInputCents = "amount", pgtype.Int4{}, pgtype.Int8{Int64: 500, Valid: true}
	q = s.quoteOf(authz.Principal{Role: authz.RoleAdmin}, row, nil, nil, nil, false)
	if q.Discount == nil || q.Discount.Kind != "amount" || q.Discount.BasisPoints != nil || *q.Discount.Amount != (Money{500, "USD"}) {
		t.Fatalf("amount = %+v", q.Discount)
	}
}
