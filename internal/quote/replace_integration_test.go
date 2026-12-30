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
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
)

func ars(cents int64) quote.Money { return quote.Money{AmountCents: cents, Currency: "ARS"} }

// threeLines are the lines of the independent test of phase 2: a unit, square metres and linear metres.
func threeLines() []quote.ItemInput {
	return []quote.ItemInput{
		{Description: "Portón", Unit: quote.UnitUnit, Quantity: "1", UnitPrice: ars(150000)},
		{Description: "Ventana", Unit: quote.UnitSquareMeter, Quantity: "2", Width: ptr("1.5"), Height: ptr("2.2"), UnitPrice: ars(10000)},
		{Description: "Zócalo", Unit: quote.UnitLinearMeter, Quantity: "3", Length: ptr("1.25"), UnitPrice: ars(2000)},
	}
}

// replacement is the PUT of a quote as it stands, with a new request: the current revision and content, lines kept by their ids.
func replacement(q quote.Quote) quote.Replacement {
	r := quote.Replacement{RequestID: uuid.New(), ExpectedRevision: q.Revision, Title: q.Title, ValidityDays: q.ValidityDays, Terms: q.Terms,
		Observations: q.Observations, Discount: q.Discount, VAT: q.VAT, PaymentTerms: q.PaymentTerms}
	for _, it := range q.Items {
		id := it.ID
		in := quote.ItemInput{ID: &id, CatalogItemID: it.CatalogItemID, Description: it.Description, Unit: it.Unit, UnitLabel: it.UnitLabel,
			Quantity: it.Quantity.String(), UnitPrice: it.UnitPrice}
		for _, m := range []struct {
			from *quote.Decimal
			to   **string
		}{{it.Width, &in.Width}, {it.Height, &in.Height}, {it.Length, &in.Length}} {
			if m.from != nil {
				s := m.from.String()
				*m.to = &s
			}
		}
		r.Items = append(r.Items, in)
	}
	return r
}

func (e *env) replace(id uuid.UUID, in quote.Replacement) quote.Result {
	e.t.Helper()
	got, err := e.svc.Replace(context.Background(), e.co.Operator, id, in, e.meta)
	if err != nil {
		e.t.Fatalf("Replace: %v", err)
	}
	return got
}

func (e *env) get(id uuid.UUID) quote.Quote {
	e.t.Helper()
	q, err := e.svc.Get(context.Background(), e.co.Operator, id)
	if err != nil {
		e.t.Fatal(err)
	}
	return q
}

// draftWithLines is a draft of a project in ARS with the three lines of the phase.
func (e *env) draftWithLines() (uuid.UUID, quote.Quote) {
	e.t.Helper()
	p := e.project("Casa", "ARS")
	created := e.create(e.input(p.ID, "Propuesta")).Quote
	in := replacement(created)
	in.Items = threeLines()
	return p.ID, e.replace(created.ID, in).Quote
}

// contentState is everything a replacement writes, to prove that a refused one wrote nothing.
func (e *env) contentState(id uuid.UUID) string {
	e.t.Helper()
	var s string
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT (SELECT to_jsonb(q) FROM app.quotes q WHERE q.id = $1)::text || '|' ||
				coalesce((SELECT jsonb_agg(to_jsonb(i) ORDER BY i.position) FROM app.quote_items i WHERE i.quote_id = $1), '[]')::text || '|' ||
				coalesce((SELECT jsonb_agg(to_jsonb(t) ORDER BY t.position) FROM app.quote_payment_terms t WHERE t.quote_id = $1), '[]')::text || '|' ||
				(SELECT count(*) FROM app.quote_commands)::text || '|' || (SELECT count(*) FROM app.audit_log WHERE action = 'quote.content_updated')::text`,
			id).Scan(&s)
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return s
}

// T-005-B203 (005/US-1.2–1.8, FR-002, FR-003, FR-004, DD-3, DD-4, INV-3): the independent test of the phase. Three lines (a unit,
// square metres and linear metres) are totalled by the server; a discount and the VAT follow; the draft keeps its lines in order with
// their positions, the receipt is the revision the command left and the audit has ids only.
func TestReplaceQuote_ComputesTheDraft(t *testing.T) {
	e := newEnv(t)
	p := e.project("Casa", "ARS")
	created := e.create(e.input(p.ID, "Propuesta")).Quote
	in := replacement(created)
	in.Title, in.Items = "  Propuesta con aberturas ", threeLines()
	in.Discount = &quote.Discount{Kind: "percent", BasisPoints: ptr(1000)}
	in.VAT = quote.VAT{Kind: "rate", BasisPoints: ptr(2100)}
	in.PaymentTerms = []quote.PaymentTerm{
		{Description: ptr("Seña"), BasisPoints: 5000, DueKind: quote.DueApprovalOffset, OffsetDays: ptr(0)},
		{BasisPoints: 5000, DueKind: quote.DueDeliveryOffset, OffsetDays: ptr(10)},
	}
	e.clk.advance(time.Minute)
	got := e.replace(created.ID, in)
	q := got.Quote
	// 1 × 1500 + 2 × 1.5 × 2.2 × 100 + 3 × 1.25 × 20 = 1500 + 660 + 75 = 2235; 10 % off = 223.50; net 2011.50; VAT 422.415 → 422.42.
	want := quote.Totals{Subtotal: ars(223500), Discount: ars(22350), Net: ars(201150), VAT: ars(42242), Total: ars(243392)}
	if q.Totals != want || q.Revision != 2 || q.Title != "Propuesta con aberturas" || !q.UpdatedAt.Equal(e.clk.Now()) {
		t.Fatalf("replaced draft = %+v, want totals %+v and revision 2", q, want)
	}
	if len(q.Items) != 3 || q.Items[0].Subtotal != ars(150000) || q.Items[1].Subtotal != ars(66000) || q.Items[2].Subtotal != ars(7500) {
		t.Fatalf("lines = %+v", q.Items)
	}
	for i, it := range q.Items {
		if it.Position != i+1 || it.ID == uuid.Nil {
			t.Fatalf("line %d = %+v, want position %d and an id of the server", i, it, i+1)
		}
	}
	if q.Items[1].Width.String() != "1.5" || q.Items[1].Height.String() != "2.2" || q.Items[2].Length.String() != "1.25" || q.Items[0].Width != nil {
		t.Fatalf("measures = %+v", q.Items)
	}
	if len(q.PaymentTerms) != 2 || *q.PaymentTerms[0].Description != "Seña" || *q.PaymentTerms[1].OffsetDays != 10 {
		t.Fatalf("payment terms = %+v", q.PaymentTerms)
	}
	if got.Receipt.Kind != quote.CommandReplace || got.Receipt.QuoteRevision != 2 || got.Receipt.Status != quote.StatusDraft ||
		got.Receipt.RequestID != in.RequestID || len(got.Warnings) != 0 || !q.Capabilities.Edit {
		t.Fatalf("receipt = %+v, warnings %v, capabilities %+v", got.Receipt, got.Warnings, q.Capabilities)
	}
	if again := e.get(created.ID); again.Totals != want || len(again.Items) != 3 || len(again.PaymentTerms) != 2 {
		t.Fatalf("sheet after the replacement = %+v", again)
	}
	var data string
	if err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT data::text FROM app.audit_log WHERE action = 'quote.content_updated'`).Scan(&data)
	}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(data, "Portón") || strings.Contains(data, "150000") || !strings.Contains(data, in.RequestID.String()) {
		t.Fatalf("audit data = %s, want ids and the revision only", data)
	}
}

// T-005-B203 (005/data-model §3.3, DD-3): a line with an id keeps it; the order of the request gives the positions 1..n; a line that is
// left out is gone; a line of another quote is refused (never taken), and no row is shared between quotes.
func TestReplaceQuote_KeepsReordersAndDropsLines(t *testing.T) {
	e := newEnv(t)
	_, q := e.draftWithLines()
	in := replacement(q)
	in.Items = []quote.ItemInput{in.Items[2], {Description: "Nueva", Unit: quote.UnitHour, Quantity: "1.5", UnitPrice: ars(1000)}, in.Items[0]}
	got := e.replace(q.ID, in).Quote
	if len(got.Items) != 3 || got.Items[0].ID != q.Items[2].ID || got.Items[2].ID != q.Items[0].ID || got.Items[1].ID == q.Items[1].ID ||
		got.Items[0].Position != 1 || got.Items[2].Position != 3 || got.Totals.Subtotal != ars(7500+1500+150000) {
		t.Fatalf("lines after the reorder = %+v", got.Items)
	}
	if e.count("quote_items") != 3 {
		t.Fatalf("rows of lines = %d, want the 3 of the draft", e.count("quote_items"))
	}
	other := e.create(e.input(q.ProjectID, "Otra")).Quote
	steal := replacement(other)
	id := got.Items[0].ID
	steal.Items = []quote.ItemInput{{ID: &id, Description: "Ajena", Unit: quote.UnitUnit, Quantity: "1", UnitPrice: ars(1)}}
	before := e.contentState(other.ID)
	_, err := e.svc.Replace(context.Background(), e.co.Operator, other.ID, steal, e.meta)
	var fields quote.FieldErrors
	if !errors.As(err, &fields) || fields["items.0.id"] != "invalid_value" || e.contentState(other.ID) != before {
		t.Fatalf("a line of another quote = %v", err)
	}
}

// T-005-B203 (005/DD-3, INV-4): a line that selects an active catalog item keeps it as its origin with its own copy; a catalog item of
// another company or none is a 404; a new selection of an archived one is a 409. A reference with no price or in another currency asks
// for the final price in the currency of the quote; no rate is kept. Changing or archiving the catalog afterwards changes no copy, and
// a line that keeps its archived origin stays valid.
func TestReplaceQuote_Catalog(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	newItem := func(name string, price *settings.Money) settings.CatalogItem {
		item, err := e.settings.CreateCatalogItem(ctx, e.co.Admin, settings.NewCatalogItem{Name: name, Unit: "unit", ReferencePrice: price}, settings.RequestMeta{})
		if err != nil {
			t.Fatal(err)
		}
		return item
	}
	priced := newItem("Perfil", &settings.Money{AmountCents: 5000, Currency: "ARS"})
	inDollars := newItem("Herraje importado", &settings.Money{AmountCents: 300, Currency: "USD"})
	toQuote := newItem("A cotizar", nil)
	archived := newItem("Discontinuado", nil)
	if _, err := e.settings.ArchiveCatalogItem(ctx, e.co.Admin, archived.ID, settings.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	p := e.project("Casa", "ARS")
	q := e.create(e.input(p.ID, "Propuesta")).Quote
	in := replacement(q)
	in.Items = []quote.ItemInput{
		{CatalogItemID: &priced.ID, Description: "Perfil reforzado", Unit: quote.UnitUnit, Quantity: "2", UnitPrice: ars(5500)},
		{CatalogItemID: &inDollars.ID, Description: "Herraje importado", Unit: quote.UnitUnit, Quantity: "1", UnitPrice: ars(330000)},
		{CatalogItemID: &toQuote.ID, Description: "A cotizar", Unit: quote.UnitUnit, Quantity: "1", UnitPrice: ars(0)},
	}
	got := e.replace(q.ID, in).Quote
	if *got.Items[0].CatalogItemID != priced.ID || got.Items[0].Description != "Perfil reforzado" || got.Items[1].UnitPrice != ars(330000) ||
		got.Totals.Total != ars(341000) {
		t.Fatalf("copies of the catalog = %+v", got.Items)
	}
	for name, bad := range map[string]uuid.UUID{"none": uuid.New(), "another company's": e.sibling().catalogItem("Ajeno")} {
		t.Run("catalog item of "+name, func(t *testing.T) {
			r := replacement(got)
			r.Items = append(r.Items, quote.ItemInput{CatalogItemID: &bad, Description: "x", Unit: quote.UnitUnit, Quantity: "1", UnitPrice: ars(1)})
			before := e.contentState(q.ID)
			if _, err := e.svc.Replace(ctx, e.co.Operator, q.ID, r, e.meta); !errors.Is(err, quote.ErrNotFound) || e.contentState(q.ID) != before {
				t.Fatalf("= %v, want ErrNotFound and nothing written", err)
			}
		})
	}
	t.Run("new selection of an archived item", func(t *testing.T) {
		r := replacement(got)
		r.Items = append(r.Items, quote.ItemInput{CatalogItemID: &archived.ID, Description: "x", Unit: quote.UnitUnit, Quantity: "1", UnitPrice: ars(1)})
		before := e.contentState(q.ID)
		if _, err := e.svc.Replace(ctx, e.co.Operator, q.ID, r, e.meta); !errors.Is(err, quote.ErrInvalidState) || e.contentState(q.ID) != before {
			t.Fatalf("= %v, want ErrInvalidState and nothing written", err)
		}
		r.Items[0].CatalogItemID = &archived.ID // a kept line that changes its origin is a new selection too
		r.Items = r.Items[:3]
		if _, err := e.svc.Replace(ctx, e.co.Operator, q.ID, r, e.meta); !errors.Is(err, quote.ErrInvalidState) {
			t.Fatalf("a kept line moved to an archived item = %v, want ErrInvalidState", err)
		}
	})
	// The catalog changes and the origin of the first line is archived: the copies stay, and keeping the line is still valid.
	newPrice := &settings.Money{AmountCents: 9999, Currency: "ARS"}
	if _, err := e.settings.UpdateCatalogItem(ctx, e.co.Admin, priced.ID, settings.CatalogItemChanges{Name: settings.Patch[string]{Set: true, Value: "Otro"},
		ReferencePrice: settings.Patch[*settings.Money]{Set: true, Value: newPrice}}, settings.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.settings.ArchiveCatalogItem(ctx, e.co.Admin, priced.ID, settings.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	if after := e.get(q.ID); after.Items[0].Description != "Perfil reforzado" || after.Items[0].UnitPrice != ars(5500) {
		t.Fatalf("a copy changed with the catalog: %+v", after.Items[0])
	}
	keep := replacement(got)
	keep.Title = "Con origen archivado"
	if res := e.replace(q.ID, keep); *res.Quote.Items[0].CatalogItemID != priced.ID || res.Quote.Revision != got.Revision+1 {
		t.Fatalf("keeping a line whose origin was archived = %+v", res.Quote.Items[0])
	}
	var rates int
	if err := testRunner(t).InTenantTx(ctx, e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns WHERE table_schema = 'app' AND table_name LIKE 'quote%'
			AND (column_name LIKE '%rate%' OR column_name LIKE '%exchange%' OR column_name LIKE '%conversion%')`).Scan(&rates)
	}); err != nil || rates != 0 {
		t.Fatalf("columns of a rate in the quotes: %d (%v)", rates, err)
	}
}

// catalogItem creates an active catalog item of the company.
func (e *env) catalogItem(name string) uuid.UUID {
	e.t.Helper()
	item, err := e.settings.CreateCatalogItem(context.Background(), e.co.Admin, settings.NewCatalogItem{Name: name, Unit: "unit"}, settings.RequestMeta{})
	if err != nil {
		e.t.Fatal(err)
	}
	return item.ID
}

// T-005-B203 (005/US-1.10, FR-013, BR-04, DD-2, INV-14): a stale revision never overwrites; an identical content with the current
// revision and a new request changes nothing and is not audited, but its receipt is recorded with the current revision; the replay of a
// request is its receipt again, even after another edition, after the project was archived or once the quote is not a draft, and it
// never applies the content again; the same request with another body or by another actor is a 409 that reveals nothing.
func TestReplaceQuote_RevisionsReplaysAndConflicts(t *testing.T) {
	e := newEnv(t)
	projectID, q := e.draftWithLines()
	t.Run("stale revision", func(t *testing.T) {
		in := replacement(q)
		in.ExpectedRevision, in.Title = q.Revision-1, "Vieja"
		before := e.contentState(q.ID)
		if _, err := e.svc.Replace(context.Background(), e.co.Operator, q.ID, in, e.meta); !errors.Is(err, quote.ErrInvalidState) || e.contentState(q.ID) != before {
			t.Fatalf("= %v, want ErrInvalidState and nothing written", err)
		}
	})
	same := replacement(q)
	noop := e.replace(q.ID, same)
	if noop.Quote.Revision != q.Revision || noop.Receipt.QuoteRevision != q.Revision || noop.Quote.UpdatedAt != q.UpdatedAt ||
		e.auditCount("quote.content_updated") != 1 || e.count("quote_commands") != 3 {
		t.Fatalf("identical content = %+v (audits %d, receipts %d), want a receipt at revision %d and nothing else",
			noop.Receipt, e.auditCount("quote.content_updated"), e.count("quote_commands"), q.Revision)
	}
	edit := replacement(q)
	edit.Title = "Editada"
	first := e.replace(q.ID, edit)
	later := replacement(first.Quote)
	later.Observations = ptr("Otra edición")
	e.replace(q.ID, later)
	replay := e.replace(q.ID, edit)
	if replay.Receipt != first.Receipt || replay.Quote.Revision != first.Quote.Revision+1 || *replay.Quote.Observations != "Otra edición" {
		t.Fatalf("replay after another edition = %+v, want the first receipt and the current quote", replay)
	}
	for name, bad := range map[string]func() error{
		"another body": func() error {
			other := edit
			other.Title = "Distinta"
			_, err := e.svc.Replace(context.Background(), e.co.Operator, q.ID, other, e.meta)
			return err
		},
		"another actor": func() error {
			_, err := e.svc.Replace(context.Background(), e.co.Admin, q.ID, edit, e.meta)
			return err
		},
		"another quote": func() error {
			other := e.create(e.input(projectID, "Otra")).Quote
			_, err := e.svc.Replace(context.Background(), e.co.Operator, other.ID, edit, e.meta)
			return err
		},
		"an invalid body": func() error {
			return e.svc.RejectInvalidReplace(context.Background(), e.co.Operator, q.ID, edit.RequestID, quote.FieldErrors{"title": "required"})
		},
	} {
		if err := bad(); !errors.Is(err, quote.ErrRequestConflict) {
			t.Errorf("same request with %s = %v, want ErrRequestConflict", name, err)
		}
	}
	e.exec(`UPDATE app.quotes SET stored_status = 'sent' WHERE id = $1`, q.ID) // as phase 5 will: no route emits yet
	if again := e.replace(q.ID, edit); again.Receipt != first.Receipt {
		t.Fatalf("replay of a quote that is not a draft any more = %+v", again.Receipt)
	}
	e.exec(`UPDATE app.quotes SET stored_status = 'draft' WHERE id = $1`, q.ID)
	e.archive(projectID)
	if again := e.replace(q.ID, edit); again.Receipt != first.Receipt {
		t.Fatalf("replay after the archive = %+v", again.Receipt)
	}
}

// T-005-B203 (005/FR-012, plan §4.5, INV-14): a quote that is not a draft (written by SQL, as phases 3, 5 and 7 will) and a draft of an
// archived project refuse a new replacement with 409 and keep their content.
func TestReplaceQuote_OnlyDraftsOfActiveProjects(t *testing.T) {
	for _, status := range []string{"sent", "approved", "discarded", "cancelled", "archived project"} {
		t.Run(status, func(t *testing.T) {
			e := newEnv(t)
			projectID, q := e.draftWithLines()
			if status == "archived project" {
				e.archive(projectID)
			} else {
				e.exec(`UPDATE app.quotes SET stored_status = $2 WHERE id = $1`, q.ID, status)
			}
			in := replacement(q)
			in.Title = "Cambio"
			before := e.contentState(q.ID)
			if _, err := e.svc.Replace(context.Background(), e.co.Operator, q.ID, in, e.meta); !errors.Is(err, quote.ErrInvalidState) || e.contentState(q.ID) != before {
				t.Fatalf("= %v, want ErrInvalidState and the content kept", err)
			}
		})
	}
}

// T-005-B203 (005/INV-1, plan §8.1): a quote of another company and one that does not exist are the same 404, before anything else.
func TestReplaceQuote_OtherCompany(t *testing.T) {
	e := newEnv(t)
	_, q := e.draftWithLines()
	other := e.sibling()
	for _, id := range []uuid.UUID{q.ID, uuid.New()} {
		if _, err := other.svc.Replace(context.Background(), other.co.Operator, id, replacement(q), other.meta); !errors.Is(err, quote.ErrNotFound) {
			t.Errorf("replacement of %v by another company = %v, want ErrNotFound", id, err)
		}
		if err := other.svc.RejectInvalidReplace(context.Background(), other.co.Operator, id, uuid.New(), quote.FieldErrors{"title": "required"}); !errors.Is(err, quote.ErrNotFound) {
			t.Errorf("an invalid replacement of %v by another company = %v, want ErrNotFound", id, err)
		}
	}
}

// T-005-B203 (005/INV-14): two replacements of the same revision with distinct requests have one winner; the other gets a 409 and
// changes nothing.
func TestReplaceQuote_ConcurrentReplacementsHaveOneWinner(t *testing.T) {
	e := newEnv(t)
	_, q := e.draftWithLines()
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		in := replacement(q)
		in.Title = []string{"Primera", "Segunda"}[i]
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = e.svc.Replace(context.Background(), e.co.Operator, q.ID, in, e.meta)
		}()
	}
	wg.Wait()
	won, lost := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			won++
		case errors.Is(err, quote.ErrInvalidState):
			lost++
		default:
			t.Fatalf("a concurrent replacement = %v", err)
		}
	}
	if won != 1 || lost != 1 || e.get(q.ID).Revision != q.Revision+1 {
		t.Fatalf("won %d, lost %d, revision %d; want one winner", won, lost, e.get(q.ID).Revision)
	}
}

// T-005-B203 (005/Q6, INV-3): when any write of the replacement fails (a line, the totals of the quote, a term, the receipt or the
// audit) the rollback keeps the previous content and revision and no receipt.
func TestReplaceQuote_FailureOfEachWriteRollsBackEverything(t *testing.T) {
	for name, opt := range map[string]func(*quote.Deps){
		"line":    faulty("INSERT INTO app.quote_items"),
		"totals":  faulty("UPDATE app.quotes"),
		"term":    faulty("INSERT INTO app.quote_payment_terms"),
		"receipt": faulty("INSERT INTO app.quote_commands"),
		"audit": func(d *quote.Deps) {
			d.Audit = failingRecorder{Recorder: audit.NewRecorder(), action: "quote.content_updated"}
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			_, q := e.draftWithLines()
			broken := e.with(opt)
			in := replacement(q)
			in.Title, in.Items = "Otra", in.Items[:1]
			in.PaymentTerms = []quote.PaymentTerm{{BasisPoints: 10000, DueKind: quote.DueApprovalOffset, OffsetDays: ptr(0)}}
			before := e.contentState(q.ID)
			if _, err := broken.svc.Replace(context.Background(), e.co.Operator, q.ID, in, e.meta); err == nil {
				t.Fatal("the replacement succeeded")
			}
			if e.contentState(q.ID) != before {
				t.Fatalf("a failed replacement left something: %s\nwant %s", e.contentState(q.ID), before)
			}
		})
	}
}

// faulty arms a runner whose statement matching fragment fails.
func faulty(fragment string) func(*quote.Deps) {
	return func(d *quote.Deps) {
		r := &faultyRunner{TxRunner: d.Runner, fragment: fragment}
		r.armed.Store(true)
		d.Runner = r
	}
}

// T-005-B203 (005/plan §4.2, DD-2, INV-18; 007/INV-20): a reconciliation of a replacement that starts while the transaction of the
// command is stopped after all its writes and before its COMMIT waits for the project: after a COMMIT it answers the receipt with the
// revision n + 1 (never a 409 for a stale revision); after a ROLLBACK it proves the absence, and the same request with revision n
// applies the content exactly once; held past five seconds it is ErrOutcomeUnknown and the request is kept.
func TestReconcileReplace_WaitsForTheProject(t *testing.T) {
	for _, variant := range []string{"commit", "rollback", "held past the timeout"} {
		t.Run(variant, func(t *testing.T) {
			var runner *barrierRunner
			e := newEnv(t, func(d *quote.Deps) {
				runner = &barrierRunner{TxRunner: d.Runner}
				d.Runner = runner
			})
			projectID, q := e.draftWithLines()
			in := replacement(q)
			in.Title = "Reconciliada"
			runner.request = in.RequestID
			watch := monitor(t)
			outcome := make(chan reconciled, 1)
			done := make(chan struct{})
			runner.hold = func(ctx context.Context, tx db.Tx, pid int32) error {
				go func() {
					res, err := e.svc.ReconcileReplace(context.Background(), e.co.Operator, q.ID, projectID, in)
					outcome <- reconciled{res, err}
					close(done)
				}()
				if err := waitBlockedBy(t, watch, pid, done); err != nil {
					return err
				}
				switch variant {
				case "rollback":
					return errForcedRollback
				case "held past the timeout":
					<-done
				}
				return nil
			}
			runner.armed.Store(true)
			replaced, err := e.svc.Replace(context.Background(), e.co.Operator, q.ID, in, e.meta)
			got := <-outcome
			switch variant {
			case "commit":
				if err != nil || got.err != nil || got.res.Receipt != replaced.Receipt || got.res.Receipt.QuoteRevision != q.Revision+1 {
					t.Fatalf("command %v, reconciliation %+v %v; want the receipt with revision %d", err, got.res.Receipt, got.err, q.Revision+1)
				}
			case "rollback":
				if !errors.Is(err, errForcedRollback) || !errors.Is(got.err, quote.ErrCommitAnswerLost) || errors.Is(got.err, quote.ErrOutcomeUnknown) {
					t.Fatalf("command %v, reconciliation %v; want the proved absence", err, got.err)
				}
				resent := e.replace(q.ID, in)
				again := e.replace(q.ID, in)
				if resent.Quote.Revision != q.Revision+1 || again.Receipt != resent.Receipt || e.auditCount("quote.content_updated") != 2 {
					t.Fatalf("the resend = %+v and %+v, want the content applied once", resent.Receipt, again.Receipt)
				}
			case "held past the timeout":
				if err != nil || !errors.Is(got.err, quote.ErrOutcomeUnknown) {
					t.Fatalf("command %v, reconciliation %v; want ErrOutcomeUnknown", err, got.err)
				}
				if replay := e.replace(q.ID, in); replay.Receipt != replaced.Receipt {
					t.Fatalf("resend after the unknown outcome = %+v", replay.Receipt)
				}
			}
		})
	}
}

// T-005-B203 (005/Q6, INV-18): a COMMIT whose answer was lost is resolved by Replace itself: a confirmed commit is its receipt, a proved
// rollback is the error of the commit, an outcome that cannot be read is ErrOutcomeUnknown; then the same request applies once.
func TestReplaceQuote_UncertainCommit(t *testing.T) {
	for _, fault := range []commitFault{commitConfirmed, commitRolledBack, commitUnknown} {
		t.Run(string(fault), func(t *testing.T) {
			var runner *uncertainRunner
			e := newEnv(t, func(d *quote.Deps) {
				runner = &uncertainRunner{TxRunner: d.Runner, fault: fault}
				d.Runner = runner
			})
			_, q := e.draftWithLines()
			in := replacement(q)
			in.Title = "Incierta"
			runner.request = in.RequestID
			got, err := e.svc.Replace(context.Background(), e.co.Operator, q.ID, in, e.meta)
			switch fault {
			case commitConfirmed:
				if err != nil || got.Receipt.QuoteRevision != q.Revision+1 {
					t.Fatalf("confirmed commit = %+v, %v", got.Receipt, err)
				}
			case commitRolledBack:
				if !errors.Is(err, db.ErrUnavailable) || errors.Is(err, quote.ErrOutcomeUnknown) {
					t.Fatalf("proved rollback = %v", err)
				}
			case commitUnknown:
				if !errors.Is(err, quote.ErrOutcomeUnknown) {
					t.Fatalf("unknown outcome = %v", err)
				}
			}
			resent := e.with(func(d *quote.Deps) { d.Runner = testRunner(t) }).replace(q.ID, in)
			if resent.Quote.Revision != q.Revision+1 || resent.Quote.Title != "Incierta" {
				t.Fatalf("the resend = %+v, want the content applied once", resent.Quote)
			}
		})
	}
}

// T-005-B203 (005/plan §4.2, DD-2, EXIST-5, INV-18): the replacement reads the catalog before the project and writes nothing before
// it holds the project: with the project locked by another transaction, the replacement that waits for it holds no lock of a write on
// any table and no lock at all on the quote, its lines or its terms.
func TestReplaceQuote_NothingIsWrittenBeforeTheProjectLock(t *testing.T) {
	e := newEnv(t)
	projectID, q := e.draftWithLines()
	catalogItem := e.catalogItem("Perfil")
	in := replacement(q)
	in.Items = append(in.Items, quote.ItemInput{CatalogItemID: &catalogItem, Description: "Perfil", Unit: quote.UnitUnit, Quantity: "1", UnitPrice: ars(1)})
	watch := monitor(t)
	done := make(chan struct{})
	var replaceErr error
	var locks []string
	release := errors.New("test: release the project")
	err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT id FROM app.projects WHERE id = $1 FOR NO KEY UPDATE`, projectID); err != nil {
			return err
		}
		var pid int32
		if err := tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
			return err
		}
		go func() {
			_, replaceErr = e.svc.Replace(context.Background(), e.co.Operator, q.ID, in, e.meta)
			close(done)
		}()
		if err := waitBlockedBy(t, watch, pid, done); err != nil {
			return err
		}
		rows, err := watch.Query(ctx, `SELECT c.relname || ':' || l.mode FROM pg_locks l
			JOIN pg_class c ON c.oid = l.relation JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE n.nspname = 'app' AND l.locktype = 'relation' AND l.pid = ANY(SELECT pid FROM pg_stat_activity WHERE $1 = ANY(pg_blocking_pids(pid)))
			  AND (l.mode IN ('RowExclusiveLock', 'ShareRowExclusiveLock', 'ExclusiveLock', 'AccessExclusiveLock')
			       OR (c.relname IN ('quote_items', 'quote_payment_terms') AND l.mode <> 'AccessShareLock'))`, pid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var lock string
			if err := rows.Scan(&lock); err != nil {
				return err
			}
			locks = append(locks, lock)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		return release
	})
	<-done
	if !errors.Is(err, release) {
		t.Fatal(err)
	}
	if len(locks) != 0 {
		t.Fatalf("locks held while waiting for the project: %v", locks)
	}
	if replaceErr != nil || len(e.get(q.ID).Items) != 4 {
		t.Fatalf("the replacement after the release = %v", replaceErr)
	}
}

// T-005-B203 (005/DD-16, INV-7, INV-24): a change of currency of the project recodes a draft with lines and a discount by amount: the
// unit price and the subtotal of each line and the discount keep their cents in the new currency, the totals keep their cents, the
// revision goes up by one with one quote.currency_recoded; a replacement with the revision before the change is a 409; and a failure
// recoding the lines rolls back the change of 004 too.
func TestCurrencyChangeRecodesTheLinesOfADraft(t *testing.T) {
	e := newEnv(t)
	projectID, q := e.draftWithLines()
	in := replacement(q)
	in.Discount = &quote.Discount{Kind: "amount", Amount: ptr(ars(3500))}
	in.VAT = quote.VAT{Kind: "rate", BasisPoints: ptr(1050)}
	q = e.replace(q.ID, in).Quote
	failing := e.faultyProjects("UPDATE app.quote_items")
	before, projectBefore := e.contentState(q.ID), e.projectCurrency(projectID)
	if _, err := e.changeCurrency(failing, projectID, "USD"); err == nil || e.contentState(q.ID) != before || e.projectCurrency(projectID) != projectBefore {
		t.Fatalf("a failed recoding of the lines = %v, or left something", err)
	}
	if _, err := e.changeCurrency(e.projects, projectID, "USD"); err != nil {
		t.Fatal(err)
	}
	got := e.get(q.ID)
	usd := func(m quote.Money) quote.Money { return quote.Money{AmountCents: m.AmountCents, Currency: "USD"} }
	if got.Currency != "USD" || got.Revision != q.Revision+1 || *got.Discount.Amount != usd(*q.Discount.Amount) ||
		got.Totals != (quote.Totals{Subtotal: usd(q.Totals.Subtotal), Discount: usd(q.Totals.Discount), Net: usd(q.Totals.Net), VAT: usd(q.Totals.VAT),
			Total: usd(q.Totals.Total)}) {
		t.Fatalf("recoded draft = %+v, want the same cents in USD", got)
	}
	for i, it := range got.Items {
		if it.UnitPrice != usd(q.Items[i].UnitPrice) || it.Subtotal != usd(q.Items[i].Subtotal) || it.ID != q.Items[i].ID {
			t.Fatalf("recoded line %d = %+v, want %+v in USD", i, it, q.Items[i])
		}
	}
	if e.auditCount("quote.currency_recoded") != 1 {
		t.Fatalf("audits of the recoding = %d, want one", e.auditCount("quote.currency_recoded"))
	}
	e.draftsFollowTheirProjects()
	stale := replacement(q)
	stale.Title = "Con la revisión de antes"
	if _, err := e.svc.Replace(context.Background(), e.co.Operator, q.ID, stale, e.meta); !errors.Is(err, quote.ErrInvalidState) {
		t.Fatalf("a replacement with the revision before the change = %v, want ErrInvalidState", err)
	}
	priced := replacement(got)
	priced.Items[0].UnitPrice = ars(1) // the draft is in USD now: a price in ARS is refused, never converted
	if _, err := e.svc.Replace(context.Background(), e.co.Operator, q.ID, priced, e.meta); !isField(err, "items.0.unit_price") {
		t.Fatalf("a price in the old currency = %v, want items.0.unit_price", err)
	}
	priced = replacement(got)
	priced.Discount = &quote.Discount{Kind: "amount", Amount: ptr(ars(1))}
	if _, err := e.svc.Replace(context.Background(), e.co.Operator, q.ID, priced, e.meta); !isField(err, "discount.amount") {
		t.Fatalf("a discount in the old currency = %v, want discount.amount", err)
	}
}

func isField(err error, name string) bool {
	var fields quote.FieldErrors
	return errors.As(err, &fields) && slices.Contains([]string{"invalid_value"}, fields[name])
}
