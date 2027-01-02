//go:build integration

package quote_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
)

// openTx counts the transactions that are open, so a test can prove that none is while the network or the renderer works.
type openTx struct {
	db.TxRunner
	open atomic.Int32
}

func (r *openTx) InTenantTx(ctx context.Context, id uuid.UUID, fn func(context.Context, db.Tx) error) error {
	r.open.Add(1)
	defer r.open.Add(-1)
	return r.TxRunner.InTenantTx(ctx, id, fn)
}

// documentSpy stands for the company and the renderer: it keeps the snapshot the document would be written from, and fails when asked.
type documentSpy struct {
	t           *testing.T
	runner      *openTx
	branding    references.DocumentBranding
	brandingErr error
	renderErr   error
	snapshots   []quote.DocumentSnapshot
}

func (d *documentSpy) BrandingDocument(context.Context, authz.Principal) (references.DocumentBranding, error) {
	if n := d.runner.open.Load(); n != 0 {
		d.t.Errorf("%d transactions open while the company is read", n)
	}
	return d.branding, d.brandingErr
}

func (d *documentSpy) Render(_ context.Context, s quote.DocumentSnapshot) (quote.RenderedPDF, error) {
	if n := d.runner.open.Load(); n != 0 {
		d.t.Errorf("%d transactions open while the document is rendered", n)
	}
	d.snapshots = append(d.snapshots, s)
	return quote.RenderedPDF{Data: []byte("%PDF"), Pages: 1}, d.renderErr
}

// withSpy is the same company with a spy in place of its identity and of the renderer.
func (e *env) withSpy() (*env, *documentSpy) {
	e.t.Helper()
	zone, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		e.t.Fatal(err)
	}
	spy := &documentSpy{t: e.t, runner: &openTx{TxRunner: e.deps.Runner}, branding: references.DocumentBranding{
		Company: references.DocumentContact{Name: "Aberturas Ñandú"}, Location: zone}}
	return e.with(func(d *quote.Deps) { d.Runner, d.Company, d.Renderer = spy.runner, spy, spy }), spy
}

// T-005-B401, T-005-B403, T-005-B404 (005/US-3.1, FR-005, FR-017, INV-4, plan §4.3): the document says the content and the totals the
// server saved, the customer with its contact and nothing of its other roles, its notes or its pay, the project, the names the company
// gives to them and the candidate dates in its zone. Nothing is read or held while it is rendered, and nothing at all is saved.
func TestPreviewReadsTheDraft(t *testing.T) {
	e, spy := newEnv(t).withSpy()
	projectID, q := e.fullDraft()
	p, err := e.projects.Get(context.Background(), e.co.Admin, projectID)
	if err != nil {
		t.Fatal(err)
	}
	// The customer is an employee too, with a pay and notes that no document may show.
	text := func(v string) party.Patch[*string] { return party.Patch[*string]{Set: true, Value: &v} }
	if _, err := e.parties.Update(context.Background(), e.co.Admin, p.Customer.ID, party.Changes{Name: party.Patch[string]{Set: true, Value: "María Agüero"}, TaxID: text("12345678"),
		Email: text("maria@example.test"), Address: text("Calle 1"), Notes: text("NOTA PRIVADA")}, party.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.parties.AssignRole(context.Background(), e.co.Admin, p.Customer.ID, party.RoleEmployee,
		party.RoleData{ReferencePay: party.Patch[*party.ReferencePay]{Set: true, Value: &party.ReferencePay{Amount: party.Money{AmountCents: 98765400, Currency: "ARS"}, Period: "month"}}}, party.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.settings.ReplaceLabels(context.Background(), e.co.Admin, settings.Labels{
		Project:  settings.EntityLabel{Singular: "Obra", Plural: "Obras", Gender: "feminine"},
		Customer: settings.EntityLabel{Singular: "Comitente", Plural: "Comitentes", Gender: "masculine"},
		Quote:    settings.EntityLabel{Singular: "Cotización", Plural: "Cotizaciones", Gender: "feminine"}}, settings.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	e.clk.advance(time.Date(2027, 1, 1, 2, 30, 0, 0, time.UTC).Sub(e.clk.Now())) // still December 31 for the company

	before := e.everything()
	for _, who := range []authz.Principal{e.co.Admin, e.co.Operator} {
		got, err := e.svc.Preview(context.Background(), who, q.ID, q.Revision)
		if err != nil || got.FileName != "PR-0001-borrador.pdf" || got.PDF.Pages != 1 {
			t.Fatalf("preview as %s = %+v, %v", who.Role, got, err)
		}
	}
	if after := e.everything(); after != before {
		t.Fatalf("a preview wrote something:\n%s\nbefore:\n%s", after, before)
	}
	if len(spy.snapshots) != 2 {
		t.Fatalf("documents = %d", len(spy.snapshots))
	}
	s := spy.snapshots[0]
	if !s.Draft || s.Number != "PR-0001" || s.Title != q.Title || s.Currency != "ARS" || s.Company.Name != "Aberturas Ñandú" || s.Logo != nil ||
		s.IssuedOn.Format("2006-01-02") != "2026-12-31" || s.ValidUntil.Format("2006-01-02") != "2027-02-14" ||
		s.Project != (quote.DocumentProject{ID: p.ID, Number: fmt.Sprintf("P-%04d", p.Number), Name: p.Name}) ||
		s.Labels.Quote.Singular != "Cotización" || s.Labels.Project.Singular != "Obra" || s.Labels.Customer.Singular != "Comitente" {
		t.Fatalf("snapshot = %+v", s)
	}
	if c := s.Customer; s.CustomerID != p.Customer.ID || c.Name != "María Agüero" || *c.TaxID != "12345678" || *c.Email != "maria@example.test" ||
		*c.Address != "Calle 1" || c.Phone == nil || *c.Phone == "" {
		t.Fatalf("customer = %+v", c)
	}
	shown := quote.Quote{Title: s.Title, ValidityDays: q.ValidityDays, Terms: s.Terms, Observations: s.Observations, Discount: s.Discount,
		VAT: s.VAT, Items: s.Items, PaymentTerms: s.PaymentTerms}
	if !reflect.DeepEqual(contentOf(shown), contentOf(q)) || s.Totals != q.Totals {
		t.Fatalf("content = %+v, want the one of %+v", shown, q)
	}
}

// T-005-B403 (005/US-3.1, INV-1, INV-8, plan §4.3, §8.1): what has no preview, and why. None of it writes anything nor reaches the
// renderer.
func TestPreviewRefusals(t *testing.T) {
	e, spy := newEnv(t).withSpy()
	_, draft := e.draftWithLines()
	empty := e.create(e.input(draft.ProjectID, "Vacía")).Quote
	free := e.create(e.input(draft.ProjectID, "Sin cargo")).Quote
	in := replacement(free)
	in.Items = []quote.ItemInput{{Description: "Visita", Unit: quote.UnitUnit, Quantity: "1", UnitPrice: ars(0)}}
	free = e.replace(free.ID, in).Quote
	emitted := map[string]quote.Quote{}
	for _, status := range []string{"sent", "approved", "discarded", "cancelled"} {
		_, q := e.draftWithLines()
		e.exec(`UPDATE app.quotes SET stored_status = $2 WHERE id = $1`, q.ID, status)
		emitted[status] = q
	}
	archivedProject, archived := e.draftWithLines()
	e.archive(archivedProject)
	other := e.sibling()
	_, foreign := other.draftWithLines()

	field := func(name, code string) func(error) bool {
		return func(err error) bool {
			var fields quote.FieldErrors
			return errors.As(err, &fields) && len(fields) == 1 && fields[name] == code
		}
	}
	is := func(want error) func(error) bool { return func(err error) bool { return errors.Is(err, want) } }
	for name, c := range map[string]struct {
		id       uuid.UUID
		revision int64
		refused  func(error) bool
	}{
		"old revision":                       {draft.ID, draft.Revision - 1, is(quote.ErrInvalidState)},
		"revision that does not exist yet":   {draft.ID, draft.Revision + 1, is(quote.ErrInvalidState)},
		"revision out of range":              {draft.ID, 0, field("expected_revision", "invalid_value")},
		"no items":                           {empty.ID, empty.Revision, field("items", "required")},
		"no items and an old revision":       {free.ID, 1, is(quote.ErrInvalidState)},
		"a total of zero":                    {free.ID, free.Revision, field("total", "invalid_value")},
		"sent":                               {emitted["sent"].ID, emitted["sent"].Revision, is(quote.ErrInvalidState)},
		"approved":                           {emitted["approved"].ID, emitted["approved"].Revision, is(quote.ErrInvalidState)},
		"discarded":                          {emitted["discarded"].ID, emitted["discarded"].Revision, is(quote.ErrInvalidState)},
		"cancelled":                          {emitted["cancelled"].ID, emitted["cancelled"].Revision, is(quote.ErrInvalidState)},
		"archived project":                   {archived.ID, archived.Revision, is(quote.ErrInvalidState)},
		"another company":                    {foreign.ID, foreign.Revision, is(quote.ErrNotFound)},
		"another company, a bad revision":    {foreign.ID, 0, is(quote.ErrNotFound)},
		"a quote that does not exist at all": {uuid.New(), 1, is(quote.ErrNotFound)},
	} {
		t.Run(name, func(t *testing.T) {
			before, theirs := e.everything(), other.everything()
			if got, err := e.svc.Preview(context.Background(), e.co.Admin, c.id, c.revision); !c.refused(err) || got.PDF.Data != nil {
				t.Fatalf("preview = %d bytes, %v", len(got.PDF.Data), err)
			}
			if e.everything() != before || other.everything() != theirs {
				t.Error("a refused preview wrote something")
			}
		})
	}
	if len(spy.snapshots) != 0 {
		t.Errorf("the renderer was asked for %d documents", len(spy.snapshots))
	}
}

// T-005-B403 (005/INV-8): a failure of the storage or of the render leaves the draft as it was, and the next preview works.
func TestPreviewFailuresLeaveTheDraft(t *testing.T) {
	e, spy := newEnv(t).withSpy()
	_, q := e.draftWithLines()
	before := e.everything()
	spy.brandingErr = objectstore.ErrUnavailable
	if _, err := e.svc.Preview(context.Background(), e.co.Operator, q.ID, q.Revision); !errors.Is(err, quote.ErrProviderFailed) {
		t.Fatalf("storage down: %v", err)
	}
	spy.brandingErr, spy.renderErr = nil, errors.New("test: bug of the renderer")
	if _, err := e.svc.Preview(context.Background(), e.co.Operator, q.ID, q.Revision); err == nil || errors.Is(err, quote.ErrProviderFailed) {
		t.Fatalf("renderer that fails: %v", err)
	}
	spy.renderErr = nil
	if _, err := e.svc.Preview(context.Background(), e.co.Operator, q.ID, q.Revision); err != nil {
		t.Fatalf("after the failures: %v", err)
	}
	if e.everything() != before {
		t.Error("a preview that failed wrote something")
	}
}

// brokenCustomers fails to give the customer of a document with the error of the test.
type brokenCustomers struct{ err error }

func (b brokenCustomers) DocumentContactInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (references.DocumentContact, error) {
	return references.DocumentContact{}, b.err
}

func (b brokenCustomers) LockCustomerForQuoteInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (references.CustomerState, error) {
	return references.CustomerState{}, b.err
}

func (b brokenCustomers) CustomerChannelsInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (references.CustomerChannels, error) {
	return references.CustomerChannels{}, b.err
}

// T-005-B403 (005/plan §8.1, INV-1): the customer of a project is never deleted, so one that is missing is broken data and never reads
// as a quote that does not exist; a database that is down is still the recoverable error.
func TestPreviewWithoutItsCustomer(t *testing.T) {
	e := newEnv(t)
	_, q := e.draftWithLines()
	preview := func(err error) error {
		broken := e.with(func(d *quote.Deps) { d.Customers = brokenCustomers{fmt.Errorf("test: customer: %w", err)} })
		_, got := broken.svc.Preview(context.Background(), e.co.Admin, q.ID, q.Revision)
		return got
	}
	for _, missing := range []error{db.ErrNotFound, party.ErrNotFound} {
		if err := preview(missing); err == nil || errors.Is(err, missing) || errors.Is(err, quote.ErrNotFound) {
			t.Errorf("customer missing: %v", err)
		}
	}
	if err := preview(db.ErrUnavailable); !errors.Is(err, db.ErrUnavailable) {
		t.Errorf("database down: %v", err)
	}
}

// T-005-B401 (005/US-3.8): an archived customer, or one that lost the role, still has the preview of its draft with its current data:
// only the emission asks for an active customer.
func TestPreviewOfAnArchivedCustomer(t *testing.T) {
	e, spy := newEnv(t).withSpy()
	projectID, q := e.draftWithLines()
	p, err := e.projects.Get(context.Background(), e.co.Admin, projectID)
	if err != nil {
		t.Fatal(err)
	}
	e.exec(`UPDATE app.parties SET archived_at = now() WHERE id = $1`, p.Customer.ID)
	e.exec(`UPDATE app.party_roles SET removed_at = now() WHERE party_id = $1`, p.Customer.ID)
	if _, err := e.svc.Preview(context.Background(), e.co.Admin, q.ID, q.Revision); err != nil || spy.snapshots[0].Customer.Name != p.Customer.Name {
		t.Fatalf("preview: %v", err)
	}
}
