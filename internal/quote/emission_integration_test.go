//go:build integration

package quote_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/testsupport/s3test"
	"github.com/google/uuid"
)

// emission is the command that sends a quote as it stands now.
func (e *env) emission(id uuid.UUID) quote.NewEmission {
	e.t.Helper()
	q := e.get(id)
	p, err := e.projects.Get(context.Background(), e.co.Admin, q.ProjectID)
	if err != nil {
		e.t.Fatal(err)
	}
	return quote.NewEmission{RequestID: uuid.New(), ExpectedRevision: q.Revision, ExpectedProjectRevision: p.Revision}
}

func (e *env) send(id uuid.UUID) quote.Result {
	e.t.Helper()
	got, err := e.svc.Send(context.Background(), e.co.Operator, id, e.emission(id), e.meta)
	if err != nil {
		e.t.Fatalf("Send: %v", err)
	}
	return got
}

func (e *env) revokeLink(id uuid.UUID, reason string) quote.Result {
	e.t.Helper()
	got, err := e.svc.RevokeLink(context.Background(), e.co.Admin, id, e.retirement(id, &reason), e.meta)
	if err != nil {
		e.t.Fatalf("RevokeLink: %v", err)
	}
	return got
}

// publicLink is the verified link of a quote that was sent, whatever happened to it later.
func (e *env) publicLink(id uuid.UUID) quote.PublicLink {
	e.t.Helper()
	link := e.get(id).Link
	if link == nil {
		e.t.Fatal("the quote has no link")
	}
	return quote.SignedLink(e.co.ID, link.ID)
}

func readPDF(t *testing.T, pdf quote.StoredPDF, err error) []byte {
	t.Helper()
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	data, err := io.ReadAll(pdf.Body)
	if closeErr := pdf.Body.Close(); err != nil || closeErr != nil || int64(len(data)) != pdf.Size {
		t.Fatalf("read %d bytes of %d: %v %v", len(data), pdf.Size, err, closeErr)
	}
	return data
}

// T-005-B501 (005/US-3.2, US-3.3, US-3.8, FR-005, FR-017, P-2, DD-6, INV-5, INV-6, INV-8): an emission confirms together the document with
// what it says, its link, the status, the receipt and the audit. Nothing is open while the PDF is rendered or stored. The dates are the
// ones of the company's day, the revision of the project does not move, and the key of the object, its digest and the amounts are in no
// answer, audit nor log. Both roles and the public link download exactly those bytes, also after the company and the customer changed.
func TestSendQuote_ConfirmsEverythingTogether(t *testing.T) {
	e, spy := newEnv(t).withSpy()
	e.storage.using = func() {
		if n := spy.runner.open.Load(); n != 0 {
			t.Errorf("%d transactions open while the store is used", n)
		}
	}
	projectID, q := e.fullDraft()
	before, err := e.projects.Get(context.Background(), e.co.Admin, projectID)
	if err != nil {
		t.Fatal(err)
	}
	e.clk.advance(time.Date(2027, 1, 1, 2, 30, 0, 0, time.UTC).Sub(e.clk.Now())) // still December 31 for the company
	in := e.emission(q.ID)
	res, err := e.svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta)
	if err != nil {
		t.Fatal(err)
	}
	got := res.Quote
	if got.Status != quote.StatusSent || got.Revision != q.Revision+1 || got.Document == nil || got.Link == nil || got.Link.RevokedAt != nil ||
		got.LastRetirement != nil || !got.Capabilities.DownloadPDF || !got.Capabilities.Share || got.Capabilities.Edit || got.Capabilities.Send {
		t.Fatalf("sent quote = %+v", got)
	}
	if d := *got.Document; d.CustomerID != before.Customer.ID || d.Currency != "ARS" || !d.SentAt.Equal(e.clk.Now()) || d.IssuedOn != "2026-12-31" ||
		d.ValidUntil != "2027-02-14" || d.Timezone != "America/Argentina/Buenos_Aires" || d.ByteSize != 4 || d.PageCount != 1 {
		t.Fatalf("document = %+v", d)
	}
	r := res.Receipt
	if r.Kind != quote.CommandSend || r.RequestID != in.RequestID || r.Status != quote.StatusSent || r.QuoteRevision != got.Revision ||
		r.ProjectRevision != before.Revision || r.DocumentID == nil || *r.DocumentID != got.Document.ID || len(res.Warnings) != 0 {
		t.Fatalf("receipt = %+v", r)
	}
	after, err := e.projects.Get(context.Background(), e.co.Admin, projectID)
	if err != nil || after.Revision != before.Revision {
		t.Fatalf("revision of the project = %d, %v; want %d", after.Revision, err, before.Revision)
	}
	if len(spy.snapshots) != 1 || spy.snapshots[0].Draft {
		t.Fatalf("documents rendered = %d, or marked as a draft", len(spy.snapshots))
	}
	keys := e.storage.keys()
	prefix := "tenants/" + e.co.ID.String() + "/quotes/" + q.ID.String() + "/"
	if len(keys) != 1 || !strings.HasPrefix(keys[0], prefix) || !strings.HasSuffix(keys[0], ".pdf") {
		t.Fatalf("objects = %v", keys)
	}
	digest := sha256.Sum256([]byte("%PDF"))
	stored := e.text(`SELECT object_key || '|' || encode(content_digest, 'hex') || '|' || quote_revision || '|' || total_cents || '|' || (snapshot->'quote'->>'title')
		|| '|' || (snapshot->'quote'->>'valid_until') || '|' || (snapshot->'company'->>'name') || '|' || jsonb_array_length(snapshot->'items')
		FROM app.quote_documents WHERE quote_id = $1`, q.ID)
	if want := fmt.Sprintf("%s|%s|%d|%d|%s|2027-02-14|Aberturas Ñandú|3", keys[0], hex.EncodeToString(digest[:]), q.Revision, q.Totals.Total.AmountCents, q.Title); stored != want {
		t.Fatalf("stored document = %s, want %s", stored, want)
	}
	audits := e.text(`SELECT coalesce(string_agg(data::text, '|'), '') FROM app.audit_log WHERE action = 'quote.sent'`)
	if e.auditCount("quote.sent") != 1 || !strings.Contains(audits, got.Document.ID.String()) || strings.Contains(audits, "cents") {
		t.Fatalf("audit = %s", audits)
	}
	for name, where := range map[string]string{"audit": audits, "log": e.logs.String(), "quote": fmt.Sprintf("%+v %+v", got, *got.Document)} {
		if strings.Contains(where, prefix) || strings.Contains(where, hex.EncodeToString(digest[:])) {
			t.Errorf("the %s has the key or the digest of the object", name)
		}
	}

	spy.branding.Company.Name = "Otro nombre"
	e.exec(`UPDATE app.parties SET name = 'Otra persona' WHERE id = $1`, before.Customer.ID)
	e.archive(projectID)
	link := e.publicLink(q.ID)
	for name, download := range map[string]func() (quote.StoredPDF, error){
		"administrator": func() (quote.StoredPDF, error) { return e.svc.DownloadPDF(context.Background(), e.co.Admin, q.ID) },
		"operator":      func() (quote.StoredPDF, error) { return e.svc.DownloadPDF(context.Background(), e.co.Operator, q.ID) },
		"public":        func() (quote.StoredPDF, error) { return e.svc.DownloadPublicPDF(context.Background(), link) },
	} {
		pdf, err := download()
		if data := readPDF(t, pdf, err); string(data) != "%PDF" || pdf.FileName != "PR-0001.pdf" {
			t.Errorf("%s: %q as %s", name, data, pdf.FileName)
		}
	}
	if e.storage.puts != 1 {
		t.Errorf("the PDF was written %d times", e.storage.puts)
	}
}

// T-005-B501 (005/US-3.2, INV-1, INV-4, INV-8): what cannot be sent and is known beforehand is refused before anything is rendered or
// stored, and writes nothing.
func TestSendQuote_KnownRefusalsTouchNoStorage(t *testing.T) {
	e, spy := newEnv(t).withSpy()
	_, draft := e.draftWithLines()
	empty := e.create(e.input(draft.ProjectID, "Vacía")).Quote
	free := e.create(e.input(draft.ProjectID, "Sin cargo")).Quote
	in := replacement(free)
	in.Items = []quote.ItemInput{{Description: "Visita", Unit: quote.UnitUnit, Quantity: "1", UnitPrice: ars(0)}}
	free = e.replace(free.ID, in).Quote
	customerOf := func(q quote.Quote) uuid.UUID {
		p, err := e.projects.Get(context.Background(), e.co.Admin, q.ProjectID)
		if err != nil {
			t.Fatal(err)
		}
		return p.Customer.ID
	}
	_, archivedCustomer := e.draftWithLines()
	e.exec(`UPDATE app.parties SET archived_at = now() WHERE id = $1`, customerOf(archivedCustomer))
	_, notCustomer := e.draftWithLines()
	e.exec(`UPDATE app.party_roles SET removed_at = now() WHERE party_id = $1`, customerOf(notCustomer))
	archivedProject, archived := e.draftWithLines()
	e.archive(archivedProject)
	_, discarded := e.draftWithLines()
	e.discard(discarded.ID, nil)
	_, cancelled := e.draftWithLines()
	e.cancel(cancelled.ID, "Error")
	_, sent := e.draftWithLines()
	e.send(sent.ID)
	other := e.sibling()
	_, foreign := other.draftWithLines()
	puts, rendered := e.storage.puts, len(spy.snapshots)

	now := func(id uuid.UUID) quote.NewEmission { return e.emission(id) }
	field := func(name, code string) func(error) bool {
		return func(err error) bool {
			var fields quote.FieldErrors
			return errors.As(err, &fields) && len(fields) == 1 && fields[name] == code
		}
	}
	is := func(want error) func(error) bool { return func(err error) bool { return errors.Is(err, want) } }
	change := func(id uuid.UUID, f func(*quote.NewEmission)) quote.NewEmission {
		in := now(id)
		f(&in)
		return in
	}
	for name, c := range map[string]struct {
		id      uuid.UUID
		in      quote.NewEmission
		refused func(error) bool
	}{
		"no items":                    {empty.ID, now(empty.ID), field("items", "required")},
		"a total of zero":             {free.ID, now(free.ID), field("total", "invalid_value")},
		"old revision":                {draft.ID, change(draft.ID, func(in *quote.NewEmission) { in.ExpectedRevision-- }), is(quote.ErrInvalidState)},
		"a revision to come":          {draft.ID, change(draft.ID, func(in *quote.NewEmission) { in.ExpectedRevision++ }), is(quote.ErrInvalidState)},
		"another project revision":    {draft.ID, change(draft.ID, func(in *quote.NewEmission) { in.ExpectedProjectRevision++ }), is(quote.ErrInvalidState)},
		"revision out of range":       {draft.ID, change(draft.ID, func(in *quote.NewEmission) { in.ExpectedRevision = 0 }), field("expected_revision", "invalid_value")},
		"project revision of zero":    {draft.ID, change(draft.ID, func(in *quote.NewEmission) { in.ExpectedProjectRevision = 0 }), field("expected_project_revision", "invalid_value")},
		"no request id":               {draft.ID, change(draft.ID, func(in *quote.NewEmission) { in.RequestID = uuid.Nil }), field("request_id", "required")},
		"archived customer":           {archivedCustomer.ID, now(archivedCustomer.ID), is(quote.ErrInvalidState)},
		"customer without its role":   {notCustomer.ID, now(notCustomer.ID), is(quote.ErrInvalidState)},
		"archived project":            {archived.ID, now(archived.ID), is(quote.ErrInvalidState)},
		"discarded":                   {discarded.ID, now(discarded.ID), is(quote.ErrInvalidState)},
		"cancelled":                   {cancelled.ID, now(cancelled.ID), is(quote.ErrInvalidState)},
		"already sent":                {sent.ID, now(sent.ID), is(quote.ErrInvalidState)},
		"another company":             {foreign.ID, now(draft.ID), is(quote.ErrNotFound)},
		"another company, a bad body": {foreign.ID, quote.NewEmission{RequestID: uuid.New()}, is(quote.ErrNotFound)},
		"absent":                      {uuid.New(), now(draft.ID), is(quote.ErrNotFound)},
	} {
		t.Run(name, func(t *testing.T) {
			before, theirs := e.everything(), other.everything()
			if got, err := e.svc.Send(context.Background(), e.co.Admin, c.id, c.in, e.meta); !c.refused(err) || got.Quote.ID != uuid.Nil {
				t.Fatalf("send = %+v, %v", got, err)
			}
			if e.everything() != before || other.everything() != theirs {
				t.Error("a refused emission wrote something")
			}
		})
	}
	if e.storage.puts != puts || len(spy.snapshots) != rendered {
		t.Errorf("%d objects were written and %d documents rendered for refusals that were known", e.storage.puts-puts, len(spy.snapshots)-rendered)
	}
}

// T-005-B501 (005/US-3.4, DD-2, INV-18): the same request is its receipt again whatever happened since, with the logo, the renderer and the
// store down and nothing read from them: the quote moved, its link was closed, its project and its customer were archived. It opens no link
// again. Another actor or content with that id, or another request for the quote, is a conflict that writes nothing.
func TestSendQuote_ReplayComesBeforeEverything(t *testing.T) {
	e, spy := newEnv(t).withSpy()
	projectID, q := e.draftWithLines()
	in := e.emission(q.ID)
	first, err := e.svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta)
	if err != nil {
		t.Fatal(err)
	}
	e.revokeLink(q.ID, "Se mandó a otra persona")
	e.archive(projectID)
	e.exec(`UPDATE app.parties SET archived_at = now()`)
	e.exec(`UPDATE app.party_roles SET removed_at = now()`)
	spy.brandingErr, spy.renderErr = objectstore.ErrUnavailable, errors.New("test: the renderer is broken")
	e.storage.putErr, e.storage.getErr, e.storage.deleteErr = objectstore.ErrUnavailable, objectstore.ErrUnavailable, objectstore.ErrUnavailable
	before, rendered, puts, gets := e.everything(), len(spy.snapshots), e.storage.puts, e.storage.gets
	again, err := e.svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta)
	if err != nil || !sameReceipt(again.Receipt, first.Receipt) || again.Quote.Link.RevokedAt == nil || again.Quote.Document.ID != first.Quote.Document.ID {
		t.Fatalf("replay = %+v, %v; want the receipt %+v", again, err, first.Receipt)
	}
	if _, err := e.svc.Share(context.Background(), e.co.Operator, q.ID); !errors.Is(err, quote.ErrInvalidState) {
		t.Errorf("share after the replay = %v, want the link still closed", err)
	}
	other := in
	other.ExpectedRevision++
	fresh := in
	fresh.RequestID = uuid.New()
	for name, c := range map[string]struct {
		who  authz.Principal
		in   quote.NewEmission
		want error
	}{
		"another actor":   {e.co.Admin, in, quote.ErrRequestConflict},
		"another content": {e.co.Operator, other, quote.ErrRequestConflict},
		"another request": {e.co.Operator, fresh, quote.ErrInvalidState},
	} {
		if _, err := e.svc.Send(context.Background(), c.who, q.ID, c.in, e.meta); !errors.Is(err, c.want) {
			t.Errorf("%s = %v, want %v", name, err, c.want)
		}
	}
	if e.everything() != before || len(spy.snapshots) != rendered || e.storage.puts != puts || e.storage.gets != gets {
		t.Error("a replay or a conflict wrote, rendered or read something")
	}
}

// T-005-B501 (005/US-3.4, plan §4.3, INV-8, INV-18): two attempts of the same request prepare a PDF each; the first one to confirm is the
// emission. The other one finds its receipt under the locks, before it looks at a customer and a project that were archived meanwhile, and
// deletes its own object and no other.
func TestSendQuote_TwoAttemptsOfTheSameRequest(t *testing.T) {
	e := newEnv(t)
	projectID, q := e.draftWithLines()
	in := e.emission(q.ID)
	var winner quote.Result
	e.storage.afterPut = func() {
		var err error
		if winner, err = e.svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta); err != nil {
			t.Errorf("the attempt in between: %v", err)
			return
		}
		e.archive(projectID)
		e.exec(`UPDATE app.parties SET archived_at = now()`)
	}
	late, err := e.svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta)
	if err != nil || !sameReceipt(late.Receipt, winner.Receipt) {
		t.Fatalf("the late attempt = %+v, %v; want %+v", late.Receipt, err, winner.Receipt)
	}
	if keys := e.storage.keys(); len(keys) != 1 || keys[0] != e.text(`SELECT object_key FROM app.quote_documents`) || e.storage.puts != 2 || e.storage.deletes != 1 {
		t.Fatalf("objects = %v after %d puts and %d deletes", keys, e.storage.puts, e.storage.deletes)
	}
	if e.count("quote_documents") != 1 || e.count("quote_links") != 1 || e.auditCount("quote.sent") != 1 {
		t.Fatal("the request was applied twice")
	}
}

// T-005-B501 (005/US-3.6, plan §4.3, INV-6, INV-8): whatever changed between the PDF and its confirmation makes it a document of something
// that is not any more: nothing is confirmed, its object is deleted and the customer stays free.
func TestSendQuote_ChangesWhileTheDocumentWasPrepared(t *testing.T) {
	for name, change := range map[string]func(e *env, projectID uuid.UUID, q quote.Quote){
		"the project was archived": func(e *env, projectID uuid.UUID, _ quote.Quote) { e.archive(projectID) },
		"the customer was archived": func(e *env, _ uuid.UUID, _ quote.Quote) {
			e.exec(`UPDATE app.parties SET archived_at = now()`)
		},
		"the customer lost its role": func(e *env, _ uuid.UUID, _ quote.Quote) {
			e.exec(`UPDATE app.party_roles SET removed_at = now()`)
		},
		"the project has another customer": func(e *env, projectID uuid.UUID, _ quote.Quote) {
			if err := e.changeCustomer(projectID, e.project("Otro", "ARS").ID); err != nil {
				e.t.Error(err)
			}
		},
		"the project has another currency": func(e *env, projectID uuid.UUID, _ quote.Quote) {
			if _, err := e.changeCurrency(e.projects, projectID, "USD"); err != nil {
				e.t.Error(err)
			}
		},
		"the draft was edited":        func(e *env, _ uuid.UUID, q quote.Quote) { e.replace(q.ID, replacementWithTitle(q, "Editada")) },
		"the draft was discarded":     func(e *env, _ uuid.UUID, q quote.Quote) { e.discard(q.ID, nil) },
		"another request sent it":     func(e *env, _ uuid.UUID, q quote.Quote) { e.send(q.ID) },
		"the day of the company over": func(e *env, _ uuid.UUID, _ quote.Quote) { e.clk.advance(24 * time.Hour) },
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			projectID, q := e.draftWithLines()
			in := e.emission(q.ID)
			var changed string
			var kept []string
			e.storage.afterPut = func() {
				mine := e.storage.keys()
				change(e, projectID, q)
				changed = e.everything()
				kept = slices.DeleteFunc(e.storage.keys(), func(k string) bool { return slices.Contains(mine, k) })
			}
			if got, err := e.svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta); !errors.Is(err, quote.ErrInvalidState) {
				t.Fatalf("send = %+v, %v; want ErrInvalidState", got, err)
			}
			if e.everything() != changed {
				t.Error("the refused emission wrote something")
			}
			if keys := e.storage.keys(); !slices.Equal(keys, kept) {
				t.Errorf("objects = %v, want only %v", keys, kept)
			}
		})
	}
}

func replacementWithTitle(q quote.Quote, title string) quote.Replacement {
	in := replacement(q)
	in.Title = title
	return in
}

// T-005-B501 (005/US-3.6, INV-6, INV-8, plan §9): a failure of the logo, the render, the store or any write confirms nothing: the draft stays
// as it was, no object stays, the customer is not fixed and the next emission works. Only an object that the store refuses to delete stays
// behind, private, and the log says it without its key.
func TestSendQuote_FailuresConfirmNothing(t *testing.T) {
	failing := func(fragment string) func(*env, *documentSpy) *env {
		return func(e *env, _ *documentSpy) *env {
			runner := &faultyRunner{TxRunner: e.deps.Runner, fragment: fragment}
			runner.armed.Store(true)
			return e.with(func(d *quote.Deps) { d.Runner = runner })
		}
	}
	for name, c := range map[string]struct {
		breakIt func(*env, *documentSpy) *env
		want    error // nil: any other error
		orphan  bool
	}{
		"logo":                 {func(e *env, s *documentSpy) *env { s.brandingErr = objectstore.ErrUnavailable; return e }, quote.ErrProviderFailed, false},
		"render":               {func(e *env, s *documentSpy) *env { s.renderErr = errInjected; return e }, errInjected, false},
		"too big":              {func(e *env, s *documentSpy) *env { s.renderErr = quote.ErrDocumentTooLarge; return e }, nil, false},
		"put":                  {func(e *env, _ *documentSpy) *env { e.storage.putErr = objectstore.ErrUnavailable; return e }, quote.ErrProviderFailed, false},
		"lock of the customer": {failing("FROM app.party_roles"), nil, false}, // party classifies the errors of its statements
		"document":             {failing("INSERT INTO app.quote_documents"), errInjected, false},
		"link":                 {failing("INSERT INTO app.quote_links"), errInjected, false},
		"status":               {failing("-- name: MarkQuoteSent"), errInjected, false},
		"receipt":              {failing("INSERT INTO app.quote_commands"), errInjected, false},
		"audit": {func(e *env, _ *documentSpy) *env {
			return e.with(func(d *quote.Deps) { d.Audit = failingRecorder{Recorder: audit.NewRecorder(), action: "quote.sent"} })
		}, errInjected, false},
		"receipt, and the store cannot delete": {func(e *env, s *documentSpy) *env {
			e.storage.deleteErr = objectstore.ErrUnavailable
			return failing("INSERT INTO app.quote_commands")(e, s)
		}, errInjected, true},
	} {
		t.Run(name, func(t *testing.T) {
			e, spy := newEnv(t).withSpy()
			projectID, q := e.draftWithLines()
			in, before := e.emission(q.ID), e.everything()
			_, err := c.breakIt(e, spy).svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta)
			if err == nil || errors.Is(err, quote.ErrOutcomeUnknown) || c.want != nil && !errors.Is(err, c.want) {
				t.Fatalf("send = %v, want %v", err, c.want)
			}
			if e.everything() != before {
				t.Error("a failed emission wrote something")
			}
			keys := e.storage.keys()
			if (len(keys) == 1) != c.orphan || len(keys) > 1 {
				t.Errorf("objects = %v", keys)
			}
			if c.orphan && (!strings.Contains(e.logs.String(), "event=quote_document_cleanup_failed phase=compensation reason=unavailable") || strings.Contains(e.logs.String(), keys[0])) {
				t.Errorf("log of the orphan = %s", e.logs.String())
			}
			if strings.Contains(e.logs.String(), "tenants/") {
				t.Error("the log has the key of an object")
			}
			spy.brandingErr, spy.renderErr, e.storage.putErr, e.storage.deleteErr = nil, nil, nil, nil
			if err := e.changeCustomer(projectID, e.project("Otro", "ARS").ID); err != nil {
				t.Errorf("the failed emission fixed the customer: %v", err)
			}
			if got := e.send(q.ID); got.Quote.Status != quote.StatusSent {
				t.Errorf("the next emission = %+v", got.Quote)
			}
		})
	}
}

// T-005-B501 (005/US-3.4, ADR-036, INV-8, INV-18): what a lost answer of COMMIT does to the object: a confirmed emission keeps it, a proved
// rollback deletes it, and an outcome nobody can tell keeps it, private, until the same request is sent again.
func TestSendQuote_UncertainCommitAndItsObject(t *testing.T) {
	for _, fault := range []commitFault{commitConfirmed, commitRolledBack, commitUnknown} {
		t.Run(string(fault), func(t *testing.T) {
			var runner *uncertainRunner
			e := newEnv(t, func(d *quote.Deps) {
				runner = &uncertainRunner{TxRunner: d.Runner, fault: fault}
				d.Runner = runner
			})
			_, q := e.draftWithLines()
			in := e.emission(q.ID)
			runner.request = in.RequestID
			_, err := e.svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta)
			keys := e.storage.keys()
			switch {
			case fault == commitConfirmed && (err != nil || len(keys) != 1 || e.storage.deletes != 0),
				fault == commitRolledBack && (!errors.Is(err, db.ErrUnavailable) || errors.Is(err, quote.ErrOutcomeUnknown) || len(keys) != 0),
				fault == commitUnknown && (!errors.Is(err, quote.ErrOutcomeUnknown) || len(keys) != 1 || e.storage.deletes != 0):
				t.Fatalf("send = %v, %d objects, %d deletes", err, len(keys), e.storage.deletes)
			}
			runner.fault = "" // the database is back
			resent, err := e.svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta)
			if err != nil || resent.Quote.Status != quote.StatusSent || e.count("quote_documents") != 1 {
				t.Fatalf("resend = %+v, %v", resent.Quote, err)
			}
			pdf, err := e.svc.DownloadPDF(context.Background(), e.co.Admin, q.ID)
			if data := readPDF(t, pdf, err); !bytes.HasPrefix(data, []byte("%PDF-")) || len(e.storage.keys()) != 1 {
				t.Errorf("%d bytes, %d objects", len(data), len(e.storage.keys()))
			}
		})
	}
}

// T-005-B501 (005/US-3.3, US-3.7, FR-014, P-2, ADR-039, INV-15): a link opens its PDF and nothing else while its quote is sent, also once
// it expired and once its project was archived. One that was revoked, whose quote is over or invalidated, that is another company's, that
// does not exist or whose company is not in this database is the same not found, even if the row of the link had been left open.
func TestPublicDownload_OpenAndClosedLinks(t *testing.T) {
	e := newEnv(t)
	open := func(link quote.PublicLink) error {
		pdf, err := e.svc.DownloadPublicPDF(context.Background(), link)
		if err == nil {
			err = pdf.Body.Close()
		}
		return err
	}
	for name, c := range map[string]struct {
		change func(projectID uuid.UUID, q quote.Quote)
		open   bool
	}{
		"just sent":        {func(uuid.UUID, quote.Quote) {}, true},
		"archived project": {func(projectID uuid.UUID, _ quote.Quote) { e.archive(projectID) }, true},
		"revoked":          {func(_ uuid.UUID, q quote.Quote) { e.revokeLink(q.ID, "Error") }, false},
		"discarded":        {func(_ uuid.UUID, q quote.Quote) { e.discard(q.ID, ptr("No va")) }, false},
		"cancelled":        {func(_ uuid.UUID, q quote.Quote) { e.cancel(q.ID, "Error") }, false},
		"invalidated": {func(projectID uuid.UUID, _ quote.Quote) {
			if _, err := e.changeCurrency(e.projects, projectID, "USD"); err != nil {
				t.Error(err)
			}
		}, false},
		"discarded, with the link left open": {func(_ uuid.UUID, q quote.Quote) {
			e.exec(`UPDATE app.quotes SET stored_status = 'discarded' WHERE id = $1`, q.ID)
		}, false},
		"invalidated, with the link left open": {func(_ uuid.UUID, q quote.Quote) {
			e.exec(`UPDATE app.quotes SET invalidated_at = now(), invalidation_code = 'currency_change', invalidated_by = created_by WHERE id = $1`, q.ID)
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			projectID, q := e.draftWithLines()
			e.send(q.ID)
			link := e.publicLink(q.ID)
			c.change(projectID, q)
			if err := open(link); c.open && err != nil || !c.open && !errors.Is(err, quote.ErrNotFound) {
				t.Errorf("open = %v, want %v", err, c.open)
			}
			pdf, err := e.svc.DownloadPDF(context.Background(), e.co.Operator, q.ID)
			if data := readPDF(t, pdf, err); len(data) == 0 {
				t.Error("the company lost its copy")
			}
		})
	}
	_, q := e.draftWithLines()
	e.send(q.ID)
	own, other := e.get(q.ID).Link.ID, e.sibling()
	_, theirs := other.draftWithLines()
	other.send(theirs.ID)
	for name, link := range map[string]quote.PublicLink{
		"nobody verified it":                {},
		"absent":                            quote.SignedLink(e.co.ID, uuid.New()),
		"our link in another company":       quote.SignedLink(other.co.ID, own),
		"the link of another company here":  quote.SignedLink(e.co.ID, other.get(theirs.ID).Link.ID),
		"a company that is not provisioned": quote.SignedLink(uuid.New(), own),
	} {
		if err := open(link); !errors.Is(err, quote.ErrNotFound) {
			t.Errorf("%s = %v, want ErrNotFound", name, err)
		}
	}
	// The expiry closes nothing: the quote shows as expired and its PDF is still there.
	e.clk.advance(400 * 24 * time.Hour)
	if got := e.get(q.ID); got.Status != quote.StatusExpired || !got.Capabilities.Share || open(e.publicLink(q.ID)) != nil {
		t.Errorf("expired quote = %s, share %v, open %v", got.Status, got.Capabilities.Share, open(e.publicLink(q.ID)))
	}
}

// T-005-B501 (005/plan §8.2, §12.1, INV-5, INV-16): an object that is referenced and is not there, or is not what was stored, is the
// recoverable error and an alert of integrity, never another PDF. The alert says the quote only when a session asked; the key is never in it.
func TestDownloads_MissingObject(t *testing.T) {
	e := newEnv(t)
	_, q := e.draftWithLines()
	e.send(q.ID)
	link, key := e.publicLink(q.ID), e.storage.keys()[0]
	private := func() error { _, err := e.svc.DownloadPDF(context.Background(), e.co.Admin, q.ID); return err }
	public := func() error { _, err := e.svc.DownloadPublicPDF(context.Background(), link); return err }
	for name, breakIt := range map[string]func(){
		"missing": func() { delete(e.storage.objects, key) },
		"cut":     func() { e.storage.objects[key] = []byte("%PDF") },
	} {
		whole := e.storage.objects[key]
		breakIt()
		for access, download := range map[string]func() error{"private": private, "public": public} {
			logged := len(e.logs.String())
			if err := download(); !errors.Is(err, quote.ErrProviderFailed) || errors.Is(err, quote.ErrNotFound) {
				t.Errorf("%s, %s = %v, want ErrProviderFailed", name, access, err)
			}
			line := e.logs.String()[logged:]
			if !strings.Contains(line, "event=quote_document_missing access="+access) || strings.Contains(line, key) ||
				strings.Contains(line, q.ID.String()) != (access == "private") || strings.Contains(line, e.co.ID.String()) != (access == "private") {
				t.Errorf("%s, %s: log = %s", name, access, line)
			}
		}
		e.storage.objects[key] = whole
	}
	e.storage.getErr = objectstore.ErrUnavailable
	if !errors.Is(private(), quote.ErrProviderFailed) || !errors.Is(public(), quote.ErrProviderFailed) {
		t.Error("the store down is not the recoverable error")
	}
	e.storage.getErr = nil
	if private() != nil || public() != nil || e.storage.puts != 1 {
		t.Errorf("after the failures: %v, %v, %d puts", private(), public(), e.storage.puts)
	}
	draft := e.create(e.input(q.ProjectID, "Borrador")).Quote
	other := e.sibling()
	for name, c := range map[string]struct {
		who authz.Principal
		id  uuid.UUID
	}{"a draft": {e.co.Admin, draft.ID}, "another company": {other.co.Admin, q.ID}, "absent": {e.co.Admin, uuid.New()}} {
		if _, err := e.svc.DownloadPDF(context.Background(), c.who, c.id); !errors.Is(err, quote.ErrNotFound) {
			t.Errorf("%s = %v, want ErrNotFound", name, err)
		}
	}
}

// T-005-B501 (005/US-3.7, AU-10, FR-014, FR-015, FR-017, P-2, data-model §3.6, §3.8, INV-9, INV-15): an administrator closes the link once, with a
// reason that lives in the link and in the history and nowhere else; the quote keeps its status and its PDF, and its project may be
// archived. A download that had started ends; the next one is not found. Nothing opens it again, and a later retirement or change of
// currency keeps the first reason.
func TestRevokeLink(t *testing.T) {
	const reason = "Se mandó a otra persona"
	e := newEnv(t)
	projectID, q := e.draftWithLines()
	e.send(q.ID)
	link := e.publicLink(q.ID)
	started, err := e.svc.DownloadPublicPDF(context.Background(), link)
	if err != nil {
		t.Fatal(err)
	}
	e.archive(projectID)
	in := e.retirement(q.ID, ptr("  "+reason+" "))
	if _, err := e.svc.RevokeLink(context.Background(), e.co.Operator, q.ID, in, e.meta); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("an Operator = %v", err)
	}
	e.clk.advance(time.Hour)
	res, err := e.svc.RevokeLink(context.Background(), e.co.Admin, q.ID, in, e.meta)
	if err != nil {
		t.Fatal(err)
	}
	got := res.Quote
	if got.Status != quote.StatusSent || got.Revision != q.Revision+2 || got.Link.RevokedAt == nil || !got.Link.RevokedAt.Equal(e.clk.Now()) || got.Document == nil ||
		got.LastRetirement == nil || got.LastRetirement.Kind != quote.RetirementLinkRevoked || *got.LastRetirement.Reason != reason || got.LastRetirement.Actor.ID != e.co.Admin.UserID ||
		got.Capabilities.Share || got.Capabilities.RevokeLink || !got.Capabilities.DownloadPDF {
		t.Fatalf("revoked quote = %+v", got)
	}
	if res.Receipt.Kind != quote.CommandRevokeLink || res.Receipt.QuoteRevision != got.Revision || res.Receipt.DocumentID != nil {
		t.Fatalf("receipt = %+v", res.Receipt)
	}
	stored := `SELECT l.revocation_code || '|' || l.revocation_reason || '|' || (SELECT count(*) FROM app.quote_events v WHERE v.kind = 'link_revoked' AND v.related_id = l.id)
		FROM app.quote_links l JOIN app.quote_documents d ON d.id = l.document_id WHERE d.quote_id = $1`
	if s := e.text(stored, q.ID); s != "admin|"+reason+"|1" {
		t.Fatalf("stored retirement = %s", s)
	}
	if audits := e.text(`SELECT string_agg(data::text, '|') FROM app.audit_log WHERE action = 'quote.link_revoked'`); strings.Contains(audits, reason) ||
		e.auditCount("quote.link_revoked") != 1 || strings.Contains(e.logs.String(), reason) {
		t.Fatalf("the reason is in the audit or in the log: %s", audits)
	}
	if data := readPDF(t, started, nil); len(data) == 0 {
		t.Error("the download that had started was cut")
	}
	if _, err := e.svc.DownloadPublicPDF(context.Background(), link); !errors.Is(err, quote.ErrNotFound) {
		t.Errorf("a new download = %v, want ErrNotFound", err)
	}

	before := e.everything()
	again, err := e.svc.RevokeLink(context.Background(), e.co.Admin, q.ID, in, e.meta)
	if err != nil || !sameReceipt(again.Receipt, res.Receipt) {
		t.Errorf("replay = %+v, %v", again.Receipt, err)
	}
	old := e.retirement(q.ID, ptr("Otra causa"))
	if _, err := e.svc.RevokeLink(context.Background(), e.co.Admin, q.ID, old, e.meta); !errors.Is(err, quote.ErrInvalidState) {
		t.Errorf("a second revocation = %v, want ErrInvalidState", err)
	}
	if e.everything() != before {
		t.Error("a replay or a second revocation wrote something")
	}
	e.cancel(q.ID, "Cliente equivocado")
	if s := e.text(stored, q.ID); s != "admin|"+reason+"|1" {
		t.Errorf("the cancellation changed the first retirement: %s", s)
	}
}

// T-005-B501 (005/FR-015, INV-1, INV-8, INV-9): what has no link to close, and what a failure leaves: nothing.
func TestRevokeLink_RefusalsAndFailures(t *testing.T) {
	e := newEnv(t)
	_, draft := e.draftWithLines()
	_, q := e.draftWithLines()
	e.send(q.ID)
	_, discarded := e.draftWithLines()
	e.send(discarded.ID)
	e.discard(discarded.ID, ptr("No va"))
	other := e.sibling()
	_, foreign := other.draftWithLines()
	other.send(foreign.ID)
	reason := ptr("Error")
	in := func(id uuid.UUID, f func(*quote.NewRetirement)) quote.NewRetirement {
		out := e.retirement(id, reason)
		f(&out)
		return out
	}
	same := func(*quote.NewRetirement) {}
	before := e.everything()
	for name, c := range map[string]struct {
		id   uuid.UUID
		in   quote.NewRetirement
		want error
	}{
		"a draft":         {draft.ID, in(draft.ID, same), quote.ErrInvalidState},
		"discarded":       {discarded.ID, in(discarded.ID, same), quote.ErrInvalidState},
		"old revision":    {q.ID, in(q.ID, func(r *quote.NewRetirement) { r.ExpectedRevision-- }), quote.ErrInvalidState},
		"another company": {foreign.ID, in(q.ID, same), quote.ErrNotFound},
		"absent":          {uuid.New(), in(q.ID, same), quote.ErrNotFound},
	} {
		if _, err := e.svc.RevokeLink(context.Background(), e.co.Admin, c.id, c.in, e.meta); !errors.Is(err, c.want) {
			t.Errorf("%s = %v, want %v", name, err, c.want)
		}
	}
	var fields quote.FieldErrors
	if _, err := e.svc.RevokeLink(context.Background(), e.co.Admin, q.ID, in(q.ID, func(r *quote.NewRetirement) { r.Reason = nil }), e.meta); !errors.As(err, &fields) || fields["reason"] != "required" {
		t.Errorf("no reason = %v", err)
	}
	for _, fragment := range []string{"UPDATE app.quote_links", "-- name: TouchQuote", "INSERT INTO app.quote_events", "INSERT INTO app.quote_commands"} {
		runner := &faultyRunner{TxRunner: e.deps.Runner, fragment: fragment}
		runner.armed.Store(true)
		broken := e.with(func(d *quote.Deps) { d.Runner = runner })
		if _, err := broken.svc.RevokeLink(context.Background(), e.co.Admin, q.ID, in(q.ID, same), e.meta); !errors.Is(err, errInjected) {
			t.Errorf("%s: %v", fragment, err)
		}
	}
	broken := e.with(func(d *quote.Deps) {
		d.Audit = failingRecorder{Recorder: audit.NewRecorder(), action: "quote.link_revoked"}
	})
	if _, err := broken.svc.RevokeLink(context.Background(), e.co.Admin, q.ID, in(q.ID, same), e.meta); !errors.Is(err, errInjected) {
		t.Errorf("audit: %v", err)
	}
	if e.everything() != before {
		t.Error("a refused or failed revocation wrote something")
	}
}

// T-005-B501 (005/FR-015, INV-15, INV-16): discarding or cancelling a sent quote closes its link in the same transaction, with the code of
// the retirement and no reason in the link, which is the one of the event; if the link cannot be closed, the quote is not retired.
func TestRetiringASentQuoteClosesItsLink(t *testing.T) {
	e := newEnv(t)
	for code, retire := range map[string]func(uuid.UUID) quote.Result{
		"discarded": func(id uuid.UUID) quote.Result { return e.discard(id, ptr("No va")) },
		"cancelled": func(id uuid.UUID) quote.Result { return e.cancel(id, "Error") },
	} {
		_, q := e.draftWithLines()
		e.send(q.ID)
		before := e.everything()
		runner := &faultyRunner{TxRunner: e.deps.Runner, fragment: "UPDATE app.quote_links"}
		runner.armed.Store(true)
		if _, err := e.with(func(d *quote.Deps) { d.Runner = runner }).svc.Cancel(context.Background(), e.co.Admin, q.ID, e.retirement(q.ID, ptr("Error")), e.meta); !errors.Is(err, errInjected) || e.everything() != before {
			t.Errorf("%s: a link that cannot be closed = %v", code, err)
		}
		got := retire(q.ID).Quote
		if got.Link == nil || got.Link.RevokedAt == nil || got.Document == nil || !got.Capabilities.DownloadPDF {
			t.Errorf("%s: %+v", code, got)
		}
		if s := e.text(`SELECT l.revocation_code || '|' || coalesce(l.revocation_reason, '-') FROM app.quote_links l JOIN app.quote_documents d ON d.id = l.document_id WHERE d.quote_id = $1`, q.ID); s != code+"|-" {
			t.Errorf("%s: link = %s", code, s)
		}
	}
}

// T-005-B501 (005/BR-03, DD-6, INV-17): a sent quote expires the day after its validity in the zone its document froze, in the sheet and in
// the filters of the list alike, and a later change of the zone of the company moves nothing. Nothing is written.
func TestSentQuoteExpires(t *testing.T) {
	e, spy := newEnv(t).withSpy() // America/Argentina/Buenos_Aires, UTC-3
	projectID, q := e.draftWithLines()
	draft := e.create(e.input(projectID, "Borrador")).Quote
	sent := e.send(q.ID).Quote
	last, err := time.Parse("2006-01-02", sent.Document.ValidUntil)
	if err != nil {
		t.Fatal(err)
	}
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}
	spy.branding.Location = tokyo
	e.exec(`UPDATE app.tenants SET timezone = 'Asia/Tokyo'`)
	listed := func(status quote.Status) []uuid.UUID {
		page, err := e.svc.List(context.Background(), e.co.Operator, projectID, quote.ListFilter{Status: &status})
		if err != nil {
			t.Fatal(err)
		}
		ids := []uuid.UUID{}
		for _, item := range page.Items {
			if item.Status != status {
				t.Errorf("%s in the list of %s", item.Status, status)
			}
			ids = append(ids, item.ID)
		}
		return ids
	}
	before := e.everything()
	endOfDay := last.Add(24*time.Hour + 3*time.Hour) // midnight in Buenos Aires
	for _, c := range []struct {
		at   time.Time
		want quote.Status
	}{{endOfDay.Add(-time.Microsecond), quote.StatusSent}, {endOfDay, quote.StatusExpired}} {
		e.clk.advance(c.at.Sub(e.clk.Now()))
		got := e.get(q.ID)
		other := quote.StatusExpired
		if c.want == quote.StatusExpired {
			other = quote.StatusSent
		}
		if got.Status != c.want || !slices.Equal(listed(c.want), []uuid.UUID{q.ID}) || len(listed(other)) != 0 || !slices.Equal(listed(quote.StatusDraft), []uuid.UUID{draft.ID}) {
			t.Errorf("at %s: %s, want %s alone in its list", c.at, got.Status, c.want)
		}
	}
	if e.everything() != before {
		t.Error("the expiry wrote something")
	}
}

// T-005-B501 (005/ADR-011, ADR-036, INV-5): against a real store: the PDF of the renderer goes up, comes back with the same bytes by both
// doors, and a store that is down confirms nothing.
func TestSendQuote_RealStorage(t *testing.T) {
	e := newEnv(t)
	real := e.with(func(d *quote.Deps) { d.Storage = s3test.New(t) })
	_, q := real.draftWithLines()
	before := e.everything()
	down := e.with(func(d *quote.Deps) { d.Storage = s3test.Unreachable(t) })
	if _, err := down.svc.Send(context.Background(), e.co.Operator, q.ID, e.emission(q.ID), e.meta); !errors.Is(err, quote.ErrProviderFailed) || e.everything() != before {
		t.Fatalf("store down = %v", err)
	}
	sent := real.send(q.ID).Quote
	pdf, err := real.svc.DownloadPDF(context.Background(), e.co.Admin, q.ID)
	private := readPDF(t, pdf, err)
	pdf, err = real.svc.DownloadPublicPDF(context.Background(), real.publicLink(q.ID))
	public := readPDF(t, pdf, err)
	digest := sha256.Sum256(private)
	if !bytes.Equal(private, public) || !bytes.HasPrefix(private, []byte("%PDF-")) || int64(len(private)) != sent.Document.ByteSize ||
		e.text(`SELECT encode(content_digest, 'hex') FROM app.quote_documents WHERE quote_id = $1`, q.ID) != hex.EncodeToString(digest[:]) {
		t.Fatalf("%d and %d bytes, want the %d that were emitted", len(private), len(public), sent.Document.ByteSize)
	}
	if _, err := down.svc.DownloadPDF(context.Background(), e.co.Admin, q.ID); !errors.Is(err, quote.ErrProviderFailed) {
		t.Errorf("download with the store down = %v", err)
	}
}

// T-005-B505 (005/US-3.5, FR-006, FR-017, FR-018, P-5, INV-16): sharing gives the link and the channels of the customer as they are now: a
// primary phone WhatsApp can use, one it cannot, or none, and an email or none. It sends nothing, writes nothing and leaves no trace of the
// link nor of who gets it. Only a sent quote with its link open is shared, also an expired one and one of an archived project.
func TestShareQuote(t *testing.T) {
	e := newEnv(t)
	share := func(id uuid.UUID) (quote.Share, error) { return e.svc.Share(context.Background(), e.co.Operator, id) }
	projectID, q := e.draftWithLines()
	p, err := e.projects.Get(context.Background(), e.co.Admin, projectID)
	if err != nil {
		t.Fatal(err)
	}
	e.send(q.ID)
	contact := func(email *string, phones ...string) {
		t.Helper()
		changes := party.Changes{Email: party.Patch[*string]{Set: true, Value: email}, Phones: party.Patch[[]party.PhoneInput]{Set: true}}
		for _, number := range phones {
			changes.Phones.Value = append(changes.Phones.Value, party.PhoneInput{Number: number})
		}
		if _, err := e.parties.Update(context.Background(), e.co.Admin, p.Customer.ID, changes, party.RequestMeta{}); err != nil {
			t.Fatal(err)
		}
	}
	prefix := "https://crm.example.test/api/v1/public/quotes/" + e.co.ID.String() + "/" + e.get(q.ID).Link.ID.String() + "/test."
	for name, c := range map[string]struct {
		email    *string
		phones   []string
		whatsapp string
	}{
		"both":                          {ptr("maria+obra@example.test"), []string{"0351 555-0101", "011 4567-8901"}, "5493515550101"},
		"a number that is not derived":  {ptr("maria@example.test"), []string{"555-0101"}, ""},
		"only an email":                 {ptr("maria@example.test"), nil, ""},
		"only a phone, of another land": {nil, []string{"+598 99 123 456"}, "59899123456"},
	} {
		t.Run(name, func(t *testing.T) {
			contact(c.email, c.phones...)
			before := e.everything()
			got, err := share(q.ID)
			if err != nil || !strings.HasPrefix(got.PublicPDFURL, prefix) || !strings.HasSuffix(got.PublicPDFURL, "/pdf") ||
				got.AttachmentDownloadPath != "/api/v1/quotes/"+q.ID.String()+"/pdf" {
				t.Fatalf("share = %+v, %v", got, err)
			}
			if (got.WhatsAppURL != nil) != (c.whatsapp != "") || got.WhatsAppURL != nil && !strings.HasPrefix(*got.WhatsAppURL, "https://wa.me/"+c.whatsapp+"?text=Presupuesto%20PR-0001%20de%20Empresa") {
				t.Errorf("WhatsApp = %v, want %q", got.WhatsAppURL, c.whatsapp)
			}
			if (got.EmailURL != nil) != (c.email != nil) || got.EmailURL != nil && !strings.HasPrefix(*got.EmailURL, "mailto:maria") {
				t.Errorf("email = %v", got.EmailURL)
			}
			if e.everything() != before || e.storage.gets != 0 {
				t.Error("sharing wrote or read something")
			}
		})
	}
	if s := e.logs.String(); strings.Contains(s, "wa.me") || strings.Contains(s, "test.") || strings.Contains(s, "maria") {
		t.Errorf("the log has a link or a recipient: %s", s)
	}
	e.archive(projectID)
	first, err := share(q.ID)
	if err != nil {
		t.Fatalf("archived project = %v", err)
	}
	e.clk.advance(400 * 24 * time.Hour)
	if got, err := share(q.ID); err != nil || got.PublicPDFURL != first.PublicPDFURL {
		t.Errorf("expired = %+v, %v; want the same link", got, err)
	}
	e.revokeLink(q.ID, "Error")

	_, draft := e.draftWithLines()
	usdProject, invalidated := e.draftWithLines()
	e.send(invalidated.ID)
	if _, err := e.changeCurrency(e.projects, usdProject, "USD"); err != nil {
		t.Fatal(err)
	}
	_, cancelled := e.draftWithLines()
	e.send(cancelled.ID)
	e.cancel(cancelled.ID, "Error")
	other := e.sibling()
	_, foreign := other.draftWithLines()
	other.send(foreign.ID)
	for name, c := range map[string]struct {
		id   uuid.UUID
		want error
	}{"revoked": {q.ID, quote.ErrInvalidState}, "a draft": {draft.ID, quote.ErrInvalidState}, "invalidated": {invalidated.ID, quote.ErrInvalidState},
		"cancelled": {cancelled.ID, quote.ErrInvalidState}, "another company": {foreign.ID, quote.ErrNotFound}, "absent": {uuid.New(), quote.ErrNotFound}} {
		if got, err := share(c.id); !errors.Is(err, c.want) || got.PublicPDFURL != "" {
			t.Errorf("%s = %+v, %v; want %v", name, got, err, c.want)
		}
	}
}

// T-005-B505 (005/plan §12.3 D-3, ADR-039): a link whose key was taken out of the configuration is not shared as if it opened.
func TestShareQuote_WithoutTheKeyOfItsLink(t *testing.T) {
	e := newEnv(t)
	_, q := e.draftWithLines()
	e.send(q.ID)
	rotated, err := quote.NewPublicLinks("https://crm.example.test", []quote.LinkKey{{Version: "new", Key: bytes.Repeat([]byte("n"), 32)}})
	if err != nil {
		t.Fatal(err)
	}
	after := e.with(func(d *quote.Deps) { d.Links = rotated })
	if got, err := after.svc.Share(context.Background(), e.co.Admin, q.ID); !errors.Is(err, quote.ErrProviderFailed) || got.PublicPDFURL != "" ||
		!strings.Contains(e.logs.String(), "event=quote_link_key_missing") {
		t.Errorf("share = %+v, %v", got, err)
	}
}
