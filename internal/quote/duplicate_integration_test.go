//go:build integration

package quote_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
)

// copyOf is the duplication of a quote as it stands, with a new request and the current revisions of the quote and its project.
func (e *env) copyOf(id uuid.UUID) quote.NewCopy {
	e.t.Helper()
	q := e.get(id)
	p, err := e.projects.Get(context.Background(), e.co.Admin, q.ProjectID)
	if err != nil {
		e.t.Fatal(err)
	}
	return quote.NewCopy{RequestID: uuid.New(), ExpectedRevision: q.Revision, ExpectedProjectRevision: p.Revision}
}

func (e *env) duplicate(id uuid.UUID, in quote.NewCopy) quote.Result {
	e.t.Helper()
	got, err := e.svc.Duplicate(context.Background(), e.co.Operator, id, in, e.meta)
	if err != nil {
		e.t.Fatalf("Duplicate: %v", err)
	}
	return got
}

// rowsOf is every stored field of a quote, its lines, its payment terms and its history, to prove that a quote was not touched.
func (e *env) rowsOf(id uuid.UUID) string {
	e.t.Helper()
	return e.text(`SELECT (SELECT to_jsonb(q) FROM app.quotes q WHERE q.id = $1)::text || '|' ||
		coalesce((SELECT jsonb_agg(to_jsonb(i) ORDER BY i.position) FROM app.quote_items i WHERE i.quote_id = $1), '[]')::text || '|' ||
		coalesce((SELECT jsonb_agg(to_jsonb(t) ORDER BY t.position) FROM app.quote_payment_terms t WHERE t.quote_id = $1), '[]')::text || '|' ||
		coalesce((SELECT jsonb_agg(to_jsonb(v) ORDER BY v.id) FROM app.quote_events v WHERE v.quote_id = $1), '[]')::text`, id)
}

// everything is every row a command of quotes writes in the company, to prove that a refused one wrote nothing.
func (e *env) everything() string {
	e.t.Helper()
	parts := make([]string, 0, 9)
	for _, table := range []string{"quotes", "quote_items", "quote_payment_terms", "quote_events", "quote_commands", "quote_documents", "quote_links", "quote_counters",
		"audit_log"} {
		parts = append(parts, e.text(`SELECT coalesce(jsonb_agg(to_jsonb(r) ORDER BY r.id), '[]')::text FROM app.`+table+` r`))
	}
	return strings.Join(parts, "\n")
}

func (e *env) text(sql string, args ...any) string {
	e.t.Helper()
	var s string
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, sql, args...).Scan(&s)
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return s
}

// fullDraft is a draft with everything a copy has to carry: three lines (one with an origin in the catalog, archived since), a discount
// by amount, a VAT, a validity of its own, both texts and two payment terms.
func (e *env) fullDraft() (uuid.UUID, quote.Quote) {
	e.t.Helper()
	projectID, q := e.draftWithLines()
	origin := e.catalogItem("Perfil")
	in := replacement(q)
	in.Items[0].CatalogItemID = &origin
	in.ValidityDays, in.Terms, in.Observations = 45, ptr("Seña del 50 %"), ptr("Incluye colocación")
	in.Discount = &quote.Discount{Kind: "amount", Amount: ptr(ars(3500))}
	in.VAT = quote.VAT{Kind: "rate", BasisPoints: ptr(1050)}
	in.PaymentTerms = []quote.PaymentTerm{{Description: ptr("Seña"), BasisPoints: 5000, DueKind: quote.DueApprovalOffset, OffsetDays: ptr(0)},
		{BasisPoints: 5000, DueKind: quote.DueFixedDate, DueDate: ptr("2027-03-31")}}
	full := e.replace(q.ID, in).Quote
	if _, err := e.settings.ArchiveCatalogItem(context.Background(), e.co.Admin, origin, settings.RequestMeta{}); err != nil {
		e.t.Fatal(err)
	}
	return projectID, full
}

// contentOf is the content of a quote with no identity: what a copy has to have equal to its origin.
func contentOf(q quote.Quote) quote.Replacement {
	r := replacement(q)
	r.RequestID, r.ExpectedRevision = uuid.Nil, 0
	for i := range r.Items {
		r.Items[i].ID = nil
	}
	return r
}

func sameContent(t *testing.T, got, want quote.Quote) {
	t.Helper()
	a, b := contentOf(got), contentOf(want)
	sameText := func(x, y *string) bool { return (x == nil) == (y == nil) && (x == nil || *x == *y) }
	if a.Title != b.Title || a.ValidityDays != b.ValidityDays || !sameText(a.Terms, b.Terms) || !sameText(a.Observations, b.Observations) ||
		a.VAT.Kind != b.VAT.Kind || *a.VAT.BasisPoints != *b.VAT.BasisPoints || a.Discount.Kind != b.Discount.Kind ||
		*a.Discount.Amount != *b.Discount.Amount || got.Totals != want.Totals || len(a.Items) != len(b.Items) || len(a.PaymentTerms) != len(b.PaymentTerms) {
		t.Fatalf("content = %+v\nwant %+v", got, want)
	}
	for i := range got.Items {
		x, y := got.Items[i], want.Items[i]
		if x.ID == y.ID || x.ID == uuid.Nil {
			t.Fatalf("line %d has the id %v, want a new one", i, x.ID)
		}
		if x.Position != y.Position || x.Description != y.Description || x.Unit != y.Unit || !sameText(x.UnitLabel, y.UnitLabel) || x.Quantity != y.Quantity ||
			(x.Width == nil) != (y.Width == nil) || (x.Length == nil) != (y.Length == nil) || x.UnitPrice != y.UnitPrice || x.Subtotal != y.Subtotal ||
			(x.CatalogItemID == nil) != (y.CatalogItemID == nil) || (x.CatalogItemID != nil && *x.CatalogItemID != *y.CatalogItemID) {
			t.Fatalf("line %d = %+v, want %+v", i, x, y)
		}
	}
	for i := range got.PaymentTerms {
		x, y := got.PaymentTerms[i], want.PaymentTerms[i]
		if !sameText(x.Description, y.Description) || x.BasisPoints != y.BasisPoints || x.DueKind != y.DueKind || !sameText(x.DueDate, y.DueDate) ||
			(x.OffsetDays == nil) != (y.OffsetDays == nil) {
			t.Fatalf("payment term %d = %+v, want %+v", i, x, y)
		}
	}
}

// T-005-B301 (005/US-4.1, FR-009, FR-012, P-2, DD-6, ADR-038, INV-2, INV-4): a copy of a draft, a sent, a discarded, a cancelled or an
// invalidated quote is a new editable draft of the same project with its own id, number, revision and creation and new ids for its
// lines; it carries every line, the discount, the VAT, the validity, the terms and the texts, and nothing of the emission, the
// retirement or the invalidation. The defaults and the catalog are not applied again. The origin stays exactly as it was, also after
// the copy is edited: that is how a sent quote is corrected.
func TestDuplicateQuote_IsANewDraftWithTheWholeContent(t *testing.T) {
	for name, retire := range map[string]func(e *env, id uuid.UUID){
		"draft":     func(*env, uuid.UUID) {},
		"sent":      func(e *env, id uuid.UUID) { e.markSent(id) },
		"discarded": func(e *env, id uuid.UUID) { e.discard(id, nil) },
		"cancelled": func(e *env, id uuid.UUID) { e.cancel(id, "Cliente equivocado") },
		"invalidated": func(e *env, id uuid.UUID) {
			e.markSent(id)
			e.exec(`UPDATE app.quotes SET invalidated_at = now(), invalidation_code = 'currency_change', invalidated_by = $2 WHERE id = $1`, id, e.co.Admin.UserID)
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			projectID, origin := e.fullDraft()
			retire(e, origin.ID)
			if _, err := e.settings.ReplaceQuoteDefaults(context.Background(), e.co.Admin, settings.QuoteDefaults{ValidityDays: 7}, settings.RequestMeta{}); err != nil {
				t.Fatal(err)
			}
			before := e.rowsOf(origin.ID)
			e.clk.advance(48 * time.Hour)
			in := e.copyOf(origin.ID)
			got := e.duplicate(origin.ID, in)
			q := got.Quote
			if q.ID == origin.ID || q.ProjectID != projectID || q.Number != origin.Number+1 || q.Status != quote.StatusDraft || q.Revision != 1 ||
				q.DuplicatedFromID == nil || *q.DuplicatedFromID != origin.ID || !q.CreatedAt.Equal(e.clk.Now()) || !q.UpdatedAt.Equal(e.clk.Now()) ||
				q.InvalidatedAt != nil || q.InvalidationCode != nil || q.LastRetirement != nil || !q.Capabilities.Edit {
				t.Fatalf("copy = %+v", q)
			}
			sameContent(t, q, origin)
			sameContent(t, e.get(q.ID), origin)
			if r := got.Receipt; r.RequestID != in.RequestID || r.Kind != quote.CommandDuplicate || r.QuoteID != q.ID || r.Status != quote.StatusDraft ||
				r.QuoteRevision != 1 || r.ProjectRevision != in.ExpectedProjectRevision || len(got.Warnings) != 0 {
				t.Fatalf("receipt = %+v, warnings %v", r, got.Warnings)
			}
			edit := replacement(q)
			edit.Title, edit.Items = "Corregida", edit.Items[:1]
			edit.Discount = nil
			if edited := e.replace(q.ID, edit).Quote; edited.Revision != 2 || len(edited.Items) != 1 {
				t.Fatalf("edited copy = %+v", edited)
			}
			if after := e.rowsOf(origin.ID); after != before {
				t.Fatalf("the origin changed:\n%s\nwant\n%s", after, before)
			}
			if data := e.text(`SELECT data::text FROM app.audit_log WHERE action = 'quote.duplicated' AND target_id = $1`, q.ID); strings.Contains(data, "Portón") ||
				strings.Contains(data, "3500") || !strings.Contains(data, in.RequestID.String()) || !strings.Contains(data, origin.ID.String()) {
				t.Fatalf("audit data = %s, want ids and the revision only", data)
			}
		})
	}
}

// T-005-B301 (005/US-4.1, DD-6): the title of the request replaces the one of the origin only in the copy, trimmed like any title.
func TestDuplicateQuote_WithItsOwnTitle(t *testing.T) {
	e := newEnv(t)
	_, origin := e.draftWithLines()
	in := e.copyOf(origin.ID)
	in.Title = ptr("  Alternativa B ")
	if got := e.duplicate(origin.ID, in).Quote; got.Title != "Alternativa B" || e.get(origin.ID).Title != origin.Title {
		t.Fatalf("titles = %q and %q", got.Title, e.get(origin.ID).Title)
	}
}

// T-005-B301 (005/US-4.8, DD-6, DD-16, INV-24): a retired quote keeps the currency it had; its copy is born in the current currency of the
// project with the same cents in every price, in the discount by amount and in the totals, and warns that the prices have to be
// reviewed. The warning belongs to the receipt: a replay gives it again after the project went back to the first currency.
func TestDuplicateQuote_InTheCurrentCurrencyOfTheProject(t *testing.T) {
	e := newEnv(t)
	projectID, origin := e.fullDraft()
	e.discard(origin.ID, nil)
	if _, err := e.changeCurrency(e.projects, projectID, "USD"); err != nil {
		t.Fatal(err)
	}
	in := e.copyOf(origin.ID)
	got := e.duplicate(origin.ID, in)
	usd := func(m quote.Money) quote.Money { return quote.Money{AmountCents: m.AmountCents, Currency: "USD"} }
	want := quote.Totals{Subtotal: usd(origin.Totals.Subtotal), Discount: usd(origin.Totals.Discount), Net: usd(origin.Totals.Net),
		VAT: usd(origin.Totals.VAT), Total: usd(origin.Totals.Total)}
	if got.Quote.Currency != "USD" || got.Quote.Totals != want || *got.Quote.Discount.Amount != usd(*origin.Discount.Amount) {
		t.Fatalf("copy in the new currency = %+v, want the same cents in USD", got.Quote)
	}
	for i, it := range got.Quote.Items {
		if it.UnitPrice != usd(origin.Items[i].UnitPrice) || it.Subtotal != usd(origin.Items[i].Subtotal) {
			t.Fatalf("line %d = %+v", i, it)
		}
	}
	if !slices.Equal(got.Warnings, []string{"draft_quotes_currency_changed"}) {
		t.Fatalf("warnings = %v, want draft_quotes_currency_changed", got.Warnings)
	}
	if e.get(origin.ID).Currency != "ARS" {
		t.Fatal("the origin lost its currency")
	}
	e.draftsFollowTheirProjects()
	if _, err := e.changeCurrency(e.projects, projectID, "ARS"); err != nil {
		t.Fatal(err)
	}
	replay := e.duplicate(origin.ID, in)
	if replay.Receipt != got.Receipt || !slices.Equal(replay.Warnings, got.Warnings) || replay.Quote.Currency != "ARS" || replay.Quote.Revision != 2 {
		t.Fatalf("replay after the change back = %+v, warnings %v", replay.Quote, replay.Warnings)
	}
	if plain := e.duplicate(origin.ID, e.copyOf(origin.ID)); len(plain.Warnings) != 0 {
		t.Fatalf("a copy in the currency of its origin warns %v", plain.Warnings)
	}
}

// T-005-B301 (005/US-1.9, FR-013, plan §4.5, §8.1, INV-1, INV-14): an archived project, a stale revision of the quote or of the project
// and an approved quote (not among the origins of P-2) are a 409, a counter at its end too; another company's quote and one that does
// not exist are a 404; a bad title or revision is its field. Nothing is written.
func TestDuplicateQuote_Refusals(t *testing.T) {
	e := newEnv(t)
	_, q := e.draftWithLines()
	archivedProject, archived := e.draftWithLines()
	e.archive(archivedProject)
	approved := e.create(e.input(q.ProjectID, "Aprobada")).Quote
	e.exec(`UPDATE app.quotes SET stored_status = 'approved' WHERE id = $1`, approved.ID)
	foreign := e.sibling()
	_, theirs := foreign.draftWithLines()
	change := func(id uuid.UUID, edit func(*quote.NewCopy)) (uuid.UUID, quote.NewCopy) {
		in := e.copyOf(id)
		edit(&in)
		return id, in
	}
	none := func(*quote.NewCopy) {}
	refused := func(name string, id uuid.UUID, in quote.NewCopy, check func(error) bool) {
		t.Helper()
		before := e.everything()
		if _, err := e.svc.Duplicate(context.Background(), e.co.Operator, id, in, e.meta); !check(err) {
			t.Errorf("%s = %v", name, err)
		}
		if e.everything() != before {
			t.Errorf("%s wrote something", name)
		}
	}
	is := func(want error) func(error) bool { return func(err error) bool { return errors.Is(err, want) } }
	hasField := func(name, code string) func(error) bool {
		return func(err error) bool {
			var fields quote.FieldErrors
			return errors.As(err, &fields) && len(fields) == 1 && fields[name] == code
		}
	}
	id, in := change(archived.ID, none)
	refused("archived project", id, in, is(quote.ErrInvalidState))
	id, in = change(approved.ID, none)
	refused("approved quote", id, in, is(quote.ErrInvalidState))
	id, in = change(q.ID, func(c *quote.NewCopy) { c.ExpectedRevision-- })
	refused("stale revision", id, in, is(quote.ErrInvalidState))
	id, in = change(q.ID, func(c *quote.NewCopy) { c.ExpectedProjectRevision++ })
	refused("another revision of the project", id, in, is(quote.ErrInvalidState))
	id, in = change(q.ID, func(c *quote.NewCopy) { c.Title = ptr("   ") })
	refused("blank title", id, in, hasField("title", "required"))
	id, in = change(q.ID, func(c *quote.NewCopy) { c.Title = ptr(strings.Repeat("ñ", 121)) })
	refused("title of 121 characters", id, in, hasField("title", "too_long"))
	id, in = change(q.ID, func(c *quote.NewCopy) { c.ExpectedRevision = 0 })
	refused("revision zero", id, in, hasField("expected_revision", "invalid_value"))
	id, in = change(q.ID, func(c *quote.NewCopy) { c.ExpectedProjectRevision = 1 << 53 })
	refused("project revision past 2^53 - 1", id, in, hasField("expected_project_revision", "invalid_value"))
	_, in = change(q.ID, none)
	refused("another company's quote", theirs.ID, in, is(quote.ErrNotFound))
	in.Title = ptr("")
	refused("another company's quote with an invalid body", theirs.ID, in, is(quote.ErrNotFound))
	in.Title = nil
	refused("absent quote", uuid.New(), in, is(quote.ErrNotFound))
	e.exec(`UPDATE app.quote_counters SET last_number = 9007199254740991`)
	id, in = change(q.ID, none)
	refused("counter at its end", id, in, is(quote.ErrInvalidState))
}

// T-005-B301 (005/US-1.9, BR-04, DD-2, INV-2): the replay of a duplication is the same copy with the same receipt, also after the copy
// was edited, its origin retired and the project archived; the same request with another title (or with the same one written out),
// another revision, another origin, another actor, another kind of command or a body that is not valid is a conflict.
func TestDuplicateQuote_ReplaysAndConflicts(t *testing.T) {
	e := newEnv(t)
	projectID, origin := e.draftWithLines()
	other := e.create(e.input(projectID, "Otra")).Quote
	in := e.copyOf(origin.ID)
	first := e.duplicate(origin.ID, in)
	quotes, number := e.count("quotes"), e.lastNumber()
	if again := e.duplicate(origin.ID, in); again.Quote.ID != first.Quote.ID || again.Receipt != first.Receipt {
		t.Fatalf("replay = %+v", again)
	}
	edit := replacement(first.Quote)
	edit.Title = "Editada"
	e.replace(first.Quote.ID, edit)
	e.cancel(origin.ID, "Cliente equivocado")
	e.archive(projectID)
	if again := e.duplicate(origin.ID, in); again.Receipt != first.Receipt || again.Quote.Title != "Editada" || again.Quote.Revision != 2 {
		t.Fatalf("replay after later changes = %+v", again)
	}
	before := e.everything()
	for name, bad := range map[string]func() error{
		"another title": func() error {
			c := in
			c.Title = ptr("Distinta")
			_, err := e.svc.Duplicate(context.Background(), e.co.Operator, origin.ID, c, e.meta)
			return err
		},
		"the title of the origin written out": func() error {
			c := in
			c.Title = &origin.Title
			_, err := e.svc.Duplicate(context.Background(), e.co.Operator, origin.ID, c, e.meta)
			return err
		},
		"another revision": func() error {
			c := in
			c.ExpectedRevision++
			_, err := e.svc.Duplicate(context.Background(), e.co.Operator, origin.ID, c, e.meta)
			return err
		},
		"another project revision": func() error {
			c := in
			c.ExpectedProjectRevision++
			_, err := e.svc.Duplicate(context.Background(), e.co.Operator, origin.ID, c, e.meta)
			return err
		},
		"another origin": func() error {
			_, err := e.svc.Duplicate(context.Background(), e.co.Operator, other.ID, in, e.meta)
			return err
		},
		"another actor": func() error {
			_, err := e.svc.Duplicate(context.Background(), e.co.Admin, origin.ID, in, e.meta)
			return err
		},
		"an invalid title": func() error {
			c := in
			c.Title = ptr("")
			_, err := e.svc.Duplicate(context.Background(), e.co.Operator, origin.ID, c, e.meta)
			return err
		},
		"another command": func() error {
			_, err := e.svc.Discard(context.Background(), e.co.Operator, origin.ID, quote.NewRetirement{RequestID: in.RequestID, ExpectedRevision: in.ExpectedRevision}, e.meta)
			return err
		},
	} {
		if err := bad(); !errors.Is(err, quote.ErrRequestConflict) {
			t.Errorf("same request with %s = %v, want ErrRequestConflict", name, err)
		}
	}
	if e.everything() != before || e.count("quotes") != quotes || e.lastNumber() != number {
		t.Fatal("a replay or a conflict wrote something")
	}
}

// T-005-B301 (005/US-1.7, INV-2): copies made at the same time get their own numbers.
func TestDuplicateQuote_ConcurrentCopiesHaveTheirOwnNumbers(t *testing.T) {
	e := newEnv(t)
	_, origin := e.draftWithLines()
	const n = 5
	numbers, errs := make([]int64, n), make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		in := e.copyOf(origin.ID)
		wg.Go(func() {
			got, err := e.svc.Duplicate(context.Background(), e.co.Operator, origin.ID, in, e.meta)
			numbers[i], errs[i] = got.Quote.Number, err
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
	slices.Sort(numbers)
	if !slices.Equal(numbers, []int64{2, 3, 4, 5, 6}) {
		t.Fatalf("numbers = %v, want 2 to 6", numbers)
	}
}

// T-005-B301 (005/US-1.9, INV-2): when any write of the copy fails nothing stays: no quote, no number, no receipt.
func TestDuplicateQuote_FailureOfEachWriteRollsBackEverything(t *testing.T) {
	for name, opt := range map[string]func(*quote.Deps){
		"counter": faulty("UPDATE app.quote_counters"),
		"quote":   faulty("INSERT INTO app.quotes"),
		"line":    faulty("INSERT INTO app.quote_items"),
		"term":    faulty("INSERT INTO app.quote_payment_terms"),
		"receipt": faulty("INSERT INTO app.quote_commands"),
		"audit": func(d *quote.Deps) {
			d.Audit = failingRecorder{Recorder: audit.NewRecorder(), action: "quote.duplicated"}
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			_, origin := e.fullDraft()
			in, before := e.copyOf(origin.ID), e.everything()
			if _, err := e.with(opt).svc.Duplicate(context.Background(), e.co.Operator, origin.ID, in, e.meta); !errors.Is(err, errInjected) {
				t.Fatalf("= %v, want the injected failure", err)
			}
			if e.everything() != before {
				t.Fatal("a failed copy left something")
			}
			if got := e.duplicate(origin.ID, in); got.Quote.Number != origin.Number+1 {
				t.Fatalf("the resend = %+v", got.Quote)
			}
		})
	}
}

// T-005-B303 (005/US-4.8, DD-16, INV-18, INV-24): a copy and a change of currency of the same project are serial through the lock of the
// project, in both orders: a copy confirmed before the change is recoded like any draft. One that waited for the change was asked for
// a revision of the project that no longer is: it is a 409 that writes nothing, and asked again it is born in the new currency.
func TestCurrencyChangeAndDuplicationAreSerial(t *testing.T) {
	t.Run("the copy commits first", func(t *testing.T) {
		var runner *barrierRunner
		e := newEnv(t, func(d *quote.Deps) {
			runner = &barrierRunner{TxRunner: d.Runner}
			d.Runner = runner
		})
		projectID, origin := e.draftWithLines()
		e.discard(origin.ID, nil)
		in := e.copyOf(origin.ID)
		runner.request = in.RequestID
		watch := monitor(t)
		done := make(chan struct{})
		var changeErr error
		runner.hold = func(ctx context.Context, tx db.Tx, pid int32) error {
			go func() {
				_, changeErr = e.changeCurrency(e.projects, projectID, "USD")
				close(done)
			}()
			return waitBlockedBy(t, watch, pid, done)
		}
		runner.armed.Store(true)
		copied := e.duplicate(origin.ID, in)
		if runner.armed.Load() {
			t.Fatal("the copy ended before its receipt was written")
		}
		<-done
		if changeErr != nil {
			t.Fatal(changeErr)
		}
		if got := e.get(copied.Quote.ID); got.Currency != "USD" || got.Revision != 2 || got.Items[0].UnitPrice.Currency != "USD" || len(copied.Warnings) != 0 {
			t.Fatalf("copy confirmed before the change = %+v, warnings %v", got, copied.Warnings)
		}
		if got := e.get(origin.ID); got.Currency != "ARS" || got.Revision != 3 {
			t.Fatalf("the discarded origin = %+v", got)
		}
		e.draftsFollowTheirProjects()
	})
	t.Run("the change commits first", func(t *testing.T) {
		e := newEnv(t)
		projectID, origin := e.draftWithLines()
		e.discard(origin.ID, nil)
		in := e.copyOf(origin.ID)
		runner := &holdingRunner{TxRunner: e.projectDeps.Runner}
		ps := e.projectsWith(func(d *project.Deps) { d.Runner = runner })
		watch := monitor(t)
		done := make(chan struct{})
		var copyErr error
		runner.hold = func(ctx context.Context, tx db.Tx, pid int32) error {
			go func() {
				_, copyErr = e.svc.Duplicate(context.Background(), e.co.Operator, origin.ID, in, e.meta)
				close(done)
			}()
			return waitBlockedBy(t, watch, pid, done)
		}
		runner.armed.Store(true)
		if _, err := e.changeCurrency(ps, projectID, "USD"); err != nil {
			t.Fatal(err)
		}
		<-done
		if !errors.Is(copyErr, quote.ErrInvalidState) || e.count("quotes") != 1 {
			t.Fatalf("copy that waited for the change = %v, %d quotes; want a 409 and nothing written", copyErr, e.count("quotes"))
		}
		if got := e.duplicate(origin.ID, e.copyOf(origin.ID)); got.Quote.Currency != "USD" || !slices.Equal(got.Warnings, []string{"draft_quotes_currency_changed"}) {
			t.Fatalf("copy after the change = %+v, warnings %v", got.Quote, got.Warnings)
		}
		e.draftsFollowTheirProjects()
	})
}
