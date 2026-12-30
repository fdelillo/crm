//go:build integration

package quote_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/testsupport/fixture"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
)

func ptr[T any](v T) *T { return &v }

// T-005-B101: the generic tenant fixture aligns its quote counter with all seeded quotes before service creation. The fixture
// seeds one quote for each table that hangs from a quote (T-005-B202, T-005-B206 add items and payment terms), so the test reads
// how many there are instead of fixing the number.
func TestCreateQuoteAfterGenericCompanyFixtureUsesNextNumber(t *testing.T) {
	e := newEnv(t)
	seeded := fixture.NewCompany(t, pgtest.AppPool(t))
	admin := authz.Principal{TenantID: seeded.ID, UserID: seeded.UserID, SessionID: uuid.New(), Role: authz.RoleAdmin}
	e.co = company{ID: seeded.ID, Admin: admin, Operator: admin}
	var count, highest int64
	err := testRunner(t).InTenantTx(context.Background(), seeded.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*), coalesce(max(number), 0) FROM app.quotes`).Scan(&count, &highest)
	})
	if err != nil {
		t.Fatal(err)
	}
	if count < 2 || highest != count {
		t.Fatalf("seeded quotes: %d numbered up to %d, want at least two numbered 1..n", count, highest)
	}

	p := e.project("After generic fixture", "ARS")
	created := e.create(e.input(p.ID, "Next quote"))
	if int64(created.Quote.Number) != highest+1 {
		t.Fatalf("first service quote number = %d, want %d after %d seeded quotes", created.Quote.Number, highest+1, count)
	}
}

// T-005-B101 (005/US-1.1, FR-001, FR-010, BR-01, DD-5, DD-9, INV-2, INV-4): a draft is created empty in the currency of its project,
// with a copy of the validity and the terms of the company, no discount, no VAT, its totals in zero, its own UUID and the number
// PR-0001; the receipt says create/draft with revision 1 and the revision of the project. A later change of the defaults does not
// touch it, and a company with no terms gives a draft with none.
func TestCreateQuote_EmptyDraftWithTheDefaultsOfTheCompany(t *testing.T) {
	e := newEnv(t)
	if _, err := e.settings.ReplaceQuoteDefaults(context.Background(), e.co.Admin, settings.QuoteDefaults{ValidityDays: 30, Terms: ptr("Pago a 30 días")}, settings.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	for _, currency := range []string{"ARS", "USD"} {
		t.Run(currency, func(t *testing.T) {
			p := e.project("Casa "+currency, currency)
			in := e.input(p.ID, "  Portón corredizo  ")
			got := e.create(in)
			q := got.Quote
			if q.ID == uuid.Nil || q.ID == p.ID || q.ProjectID != p.ID || q.Title != "Portón corredizo" || q.Currency != currency || q.Status != quote.StatusDraft ||
				q.Revision != 1 || q.ValidityDays != 30 || q.Terms == nil || *q.Terms != "Pago a 30 días" || q.Observations != nil || q.Discount != nil ||
				q.VAT.Kind != "none" || q.DuplicatedFromID != nil || q.InvalidatedAt != nil || q.InvalidationCode != nil {
				t.Fatalf("draft = %+v", q)
			}
			zero := quote.Money{AmountCents: 0, Currency: currency}
			if q.Totals != (quote.Totals{Subtotal: zero, Discount: zero, Net: zero, VAT: zero, Total: zero}) {
				t.Fatalf("totals = %+v, want zero in %s", q.Totals, currency)
			}
			r := got.Receipt
			if r.RequestID != in.RequestID || r.Kind != quote.CommandCreate || r.QuoteID != q.ID || r.Status != quote.StatusDraft || r.QuoteRevision != 1 ||
				r.ProjectRevision != p.Revision || r.DocumentID != nil || r.ApprovalID != nil || r.OperationID != nil || r.ScheduleID != nil || len(got.Warnings) != 0 {
				t.Fatalf("receipt = %+v, warnings %v", r, got.Warnings)
			}
		})
	}
	first, err := e.svc.Get(context.Background(), e.co.Admin, e.create(e.input(e.project("Otra", "ARS").ID, "Tercera")).Quote.ID)
	if err != nil {
		t.Fatal(err)
	}
	if quote.FormatNumber(first.Number) != "PR-0003" {
		t.Fatalf("third quote of the company is %s, want PR-0003", quote.FormatNumber(first.Number))
	}
	// The copy does not follow the configuration (INV-4).
	if _, err := e.settings.ReplaceQuoteDefaults(context.Background(), e.co.Admin, settings.QuoteDefaults{ValidityDays: 7}, settings.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	again, err := e.svc.Get(context.Background(), e.co.Admin, first.ID)
	if err != nil || again.ValidityDays != 30 || again.Terms == nil || *again.Terms != "Pago a 30 días" {
		t.Fatalf("after the defaults changed = %+v, %v", again, err)
	}
	none := e.create(e.input(e.project("Sin términos", "ARS").ID, "Sin términos")).Quote
	if none.ValidityDays != 7 || none.Terms != nil {
		t.Fatalf("with no terms = %+v", none)
	}
	if e.auditCount("quote.created") != 4 || e.count("quote_commands") != 4 {
		t.Fatalf("audits %d receipts %d, want 4 each", e.auditCount("quote.created"), e.count("quote_commands"))
	}
}

// T-005-B101 (005/BR-04, DD-2, INV-2): the same request again, by the same actor and with the same content, is the same quote with
// the same number and receipt, and writes nothing; the same request id with another title, another project or another actor is
// ErrRequestConflict and creates nothing.
func TestCreateQuote_ReplayAndConflict(t *testing.T) {
	e := newEnv(t)
	p, other := e.project("Casa", "ARS"), e.project("Otra", "ARS")
	in := e.input(p.ID, "Propuesta A")
	first := e.create(in)
	again := e.create(in)
	if again.Quote.ID != first.Quote.ID || again.Quote.Number != first.Quote.Number || again.Receipt != first.Receipt {
		t.Fatalf("replay = %+v, want %+v", again, first)
	}
	if e.count("quotes") != 1 || e.count("quote_commands") != 1 || e.lastNumber() != 1 || e.auditCount("quote.created") != 1 {
		t.Fatalf("a replay wrote: quotes %d receipts %d counter %d", e.count("quotes"), e.count("quote_commands"), e.lastNumber())
	}
	for name, call := range map[string]func() error{
		"another title": func() error {
			_, err := e.svc.Create(context.Background(), e.co.Operator, quote.NewQuote{RequestID: in.RequestID, ProjectID: p.ID, Title: "Propuesta B"}, e.meta)
			return err
		},
		"another project": func() error {
			_, err := e.svc.Create(context.Background(), e.co.Operator, quote.NewQuote{RequestID: in.RequestID, ProjectID: other.ID, Title: "Propuesta A"}, e.meta)
			return err
		},
		"another actor": func() error { _, err := e.svc.Create(context.Background(), e.co.Admin, in, e.meta); return err },
	} {
		if err := call(); !errors.Is(err, quote.ErrRequestConflict) {
			t.Errorf("%s = %v, want ErrRequestConflict", name, err)
		}
	}
	if e.count("quotes") != 1 || e.count("quote_commands") != 1 || e.lastNumber() != 1 {
		t.Fatalf("a conflict wrote: quotes %d receipts %d counter %d", e.count("quotes"), e.count("quote_commands"), e.lastNumber())
	}
	// A replay is recognized before the project is checked again: an archived project still answers it.
	e.archive(p.ID)
	if late, err := e.svc.Create(context.Background(), e.co.Operator, in, e.meta); err != nil || late.Quote.ID != first.Quote.ID {
		t.Fatalf("replay after the archive = %+v, %v", late, err)
	}
	// A confirmed request id with a body that is not valid is the conflict, not the fields: the request already happened.
	for _, title := range []string{"", "   ", strings.Repeat("x", 121)} {
		bad := in
		bad.Title = title
		if _, err := e.svc.Create(context.Background(), e.co.Operator, bad, e.meta); !errors.Is(err, quote.ErrRequestConflict) {
			t.Errorf("replay with title %q = %v, want ErrRequestConflict", title, err)
		}
	}

}

// T-005-B101 (005/DD-5, INV-2): concurrent creations in one company get distinct numbers with no gap, and a second company starts
// again at 1.
func TestCreateQuote_ConcurrentNumbersPerCompany(t *testing.T) {
	e := newEnv(t)
	other := e.sibling()
	pa, pb := e.project("Casa", "ARS"), other.project("Casa", "USD")
	const n = 8
	var wg sync.WaitGroup
	numbers := make(chan int64, 2*n)
	errs := make(chan error, 2*n)
	for i := 0; i < n; i++ {
		for _, side := range []struct {
			e   *env
			pid uuid.UUID
		}{{e, pa.ID}, {other, pb.ID}} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				got, err := side.e.svc.Create(context.Background(), side.e.co.Operator, side.e.input(side.pid, fmt.Sprintf("Propuesta %d", i)), side.e.meta)
				if err != nil {
					errs <- err
					return
				}
				if side.e == e {
					numbers <- got.Quote.Number
				}
			}()
		}
	}
	wg.Wait()
	close(errs)
	close(numbers)
	for err := range errs {
		t.Fatalf("concurrent create: %v", err)
	}
	var got []int64
	for n := range numbers {
		got = append(got, n)
	}
	slices.Sort(got)
	if !slices.Equal(got, []int64{1, 2, 3, 4, 5, 6, 7, 8}) {
		t.Fatalf("numbers of A = %v, want 1..8", got)
	}
	if other.lastNumber() != n {
		t.Fatalf("counter of B = %d, want %d: each company counts its own", other.lastNumber(), n)
	}
}

// T-005-B101 (005/DD-5, Q8): a counter at the largest safe integer refuses the next quote with ErrInvalidState, creating nothing.
func TestCreateQuote_ExhaustedCounter(t *testing.T) {
	e := newEnv(t)
	p := e.project("Casa", "ARS")
	e.create(e.input(p.ID, "Primera"))
	e.exec(`UPDATE app.quote_counters SET last_number = 9007199254740991`)
	if _, err := e.svc.Create(context.Background(), e.co.Operator, e.input(p.ID, "Otra"), e.meta); !errors.Is(err, quote.ErrInvalidState) {
		t.Fatalf("exhausted counter = %v, want ErrInvalidState", err)
	}
	if e.count("quotes") != 1 || e.count("quote_commands") != 1 {
		t.Fatalf("an exhausted counter created something: %d quotes", e.count("quotes"))
	}
	e.exec(`UPDATE app.quote_counters SET last_number = 9007199254740990`)
	last := e.create(e.input(p.ID, "Última"))
	if quote.FormatNumber(last.Quote.Number) != "PR-9007199254740991" {
		t.Fatalf("last number = %d", last.Quote.Number)
	}
}

// T-005-B101 (005/plan §4.5, PA-1, FR-010): an archived project takes no new quote (409); a project of another company or one that
// does not exist is a 404, the same for both; a project with origin ongoing may have quotes.
func TestCreateQuote_ProjectStates(t *testing.T) {
	e := newEnv(t)
	archived := e.project("Archivado", "ARS")
	e.archive(archived.ID)
	if _, err := e.svc.Create(context.Background(), e.co.Operator, e.input(archived.ID, "Propuesta"), e.meta); !errors.Is(err, quote.ErrInvalidState) {
		t.Fatalf("archived project = %v, want ErrInvalidState", err)
	}
	foreign := e.sibling().project("Ajeno", "ARS")
	for name, id := range map[string]uuid.UUID{"another company's": foreign.ID, "absent": uuid.New()} {
		if _, err := e.svc.Create(context.Background(), e.co.Operator, e.input(id, "Propuesta"), e.meta); !errors.Is(err, quote.ErrNotFound) {
			t.Errorf("%s project = %v, want ErrNotFound", name, err)
		}
	}
	// With content that is not even valid, the project of another company is still the 404 first.
	if _, err := e.svc.Create(context.Background(), e.co.Operator, e.input(foreign.ID, ""), e.meta); !errors.Is(err, quote.ErrNotFound) {
		t.Errorf("another company's project with no title = %v, want ErrNotFound", err)
	}
	if e.count("quotes") != 0 || e.count("quote_commands") != 0 || e.lastNumber() != -1 {
		t.Fatalf("a refused creation wrote: %d quotes, counter %d", e.count("quotes"), e.lastNumber())
	}
	// An ongoing project cannot be created until 007 exists: it is written as the module of 004 would.
	ongoing := e.ongoingProject("USD")
	got := e.create(e.input(ongoing, "Propuesta comercial"))
	if got.Quote.Currency != "USD" || got.Quote.Status != quote.StatusDraft {
		t.Fatalf("quote of an ongoing project = %+v", got.Quote)
	}
}

// T-005-B101 (005/DD-5, INV-18): a company created after the migration has no counter; its first quote gets it from a short
// transaction of its own, before the transaction of the command, and the command never creates it.
func TestCreateQuote_CounterExistsBeforeTheCommand(t *testing.T) {
	var rec *recordingRunner
	e := newEnv(t, func(d *quote.Deps) {
		rec = &recordingRunner{TxRunner: d.Runner}
		d.Runner = rec
	})
	if e.lastNumber() != -1 {
		t.Fatal("a new company already has a quote counter")
	}
	p := e.project("Casa", "ARS")
	rec.reset()
	got := e.create(e.input(p.ID, "Primera"))
	if got.Quote.Number != 1 {
		t.Fatalf("first number = %d", got.Quote.Number)
	}
	seen := rec.snapshot()
	// The early read, the counter's own transaction and the command, in that order; the command already found the counter.
	if len(seen) != 3 || seen[0] || seen[1] || !seen[2] {
		t.Fatalf("counter present at the start of each transaction = %v, want [false false true]", seen)
	}
	rec.reset()
	e.create(e.input(p.ID, "Segunda"))
	if seen := rec.snapshot(); len(seen) != 2 || !seen[0] || !seen[1] {
		t.Fatalf("with the counter there = %v, want the early read and the command only", seen)
	}
}

// recordingRunner notes, for each transaction, whether the counter of the company existed when it started.
type recordingRunner struct {
	db.TxRunner
	mu   sync.Mutex
	seen []bool
}

func (r *recordingRunner) reset() { r.mu.Lock(); r.seen = nil; r.mu.Unlock() }

func (r *recordingRunner) snapshot() []bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.seen)
}

func (r *recordingRunner) InTenantTx(ctx context.Context, id uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InTenantTx(ctx, id, func(ctx context.Context, tx db.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app.quote_counters)`).Scan(&exists); err != nil {
			return err
		}
		r.mu.Lock()
		r.seen = append(r.seen, exists)
		r.mu.Unlock()
		return fn(ctx, tx)
	})
}

// T-005-B101 (005/Q6, INV-2): when any write of the creation fails (the counter, the quote, the receipt or the audit) the whole
// transaction rolls back: no number is consumed, no quote, receipt or audit stays, and the same request creates it once afterwards
// with the number 1.
func TestCreateQuote_FailureOfEachWriteRollsBackEverything(t *testing.T) {
	for _, fragment := range []string{"UPDATE app.quote_counters", "INSERT INTO app.quotes", "INSERT INTO app.quote_commands", "audit"} {
		t.Run(fragment, func(t *testing.T) {
			var runner *faultyRunner
			e := newEnv(t, func(d *quote.Deps) {
				runner = &faultyRunner{TxRunner: d.Runner, fragment: fragment}
				d.Runner = runner
			})
			p := e.project("Casa", "ARS")
			e.create(e.input(p.ID, "Inicial")) // the counter exists and has its first number
			in := e.input(p.ID, "Propuesta")
			failing := e
			if fragment == "audit" {
				failing = e.with(func(d *quote.Deps) { d.Audit = failingAudit{} })
			} else {
				runner.armed.Store(true)
			}
			if _, err := failing.svc.Create(context.Background(), e.co.Operator, in, e.meta); !errors.Is(err, errInjected) {
				t.Fatalf("failing %s = %v, want the injected error", fragment, err)
			}
			runner.armed.Store(false)
			if e.count("quotes") != 1 || e.count("quote_commands") != 1 || e.lastNumber() != 1 || e.auditCount("quote.created") != 1 {
				t.Fatalf("after the failure: quotes %d receipts %d counter %d audits %d", e.count("quotes"), e.count("quote_commands"), e.lastNumber(), e.auditCount("quote.created"))
			}
			ok := e.create(in)
			if ok.Quote.Number != 2 || e.count("quotes") != 2 {
				t.Fatalf("the resend = %+v", ok.Quote)
			}
		})
	}
}

// T-005-B101 (005/US-1.7, FR-001, DD-5): the list of a project has every parameter from this phase: status (expired matches no
// quote while none can be sent), limit, offset and has_more, newest number first; another company's project is ErrNotFound, and an
// archived project is still listed.
func TestListQuotes(t *testing.T) {
	e := newEnv(t)
	p, empty := e.project("Casa", "ARS"), e.project("Vacía", "ARS")
	for i := 1; i <= 5; i++ {
		e.create(e.input(p.ID, fmt.Sprintf("Propuesta %d", i)))
	}
	e.create(e.input(empty.ID, "De otro proyecto"))
	numbers := func(page quote.Page) []int64 {
		var out []int64
		for _, q := range page.Items {
			out = append(out, q.Number)
		}
		return out
	}
	for _, tc := range []struct {
		name    string
		f       quote.ListFilter
		want    []int64
		hasMore bool
	}{
		{"default", quote.ListFilter{}, []int64{5, 4, 3, 2, 1}, false},
		{"first page", quote.ListFilter{Limit: 2}, []int64{5, 4}, true},
		{"second page", quote.ListFilter{Limit: 2, Offset: 2}, []int64{3, 2}, true},
		{"last page", quote.ListFilter{Limit: 2, Offset: 4}, []int64{1}, false},
		{"exact page", quote.ListFilter{Limit: 5}, []int64{5, 4, 3, 2, 1}, false},
		{"past the end", quote.ListFilter{Limit: 2, Offset: 10}, nil, false},
		{"drafts", quote.ListFilter{Status: ptr(quote.StatusDraft)}, []int64{5, 4, 3, 2, 1}, false},
		{"sent", quote.ListFilter{Status: ptr(quote.StatusSent)}, nil, false},
		{"expired", quote.ListFilter{Status: ptr(quote.StatusExpired)}, nil, false},
		{"approved", quote.ListFilter{Status: ptr(quote.StatusApproved)}, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page, err := e.svc.List(context.Background(), e.co.Operator, p.ID, tc.f)
			if err != nil || !slices.Equal(numbers(page), tc.want) || page.HasMore != tc.hasMore {
				t.Fatalf("page = %v has_more=%v, %v; want %v %v", numbers(page), page.HasMore, err, tc.want, tc.hasMore)
			}
		})
	}
	e.archive(p.ID)
	if page, err := e.svc.List(context.Background(), e.co.Admin, p.ID, quote.ListFilter{}); err != nil || len(page.Items) != 5 {
		t.Fatalf("archived project = %d items, %v", len(page.Items), err)
	}
	other := e.sibling()
	if _, err := other.svc.List(context.Background(), other.co.Admin, p.ID, quote.ListFilter{}); !errors.Is(err, quote.ErrNotFound) {
		t.Fatalf("another company's project = %v, want ErrNotFound", err)
	}
	if page, err := e.svc.List(context.Background(), e.co.Admin, uuid.New(), quote.ListFilter{}); !errors.Is(err, quote.ErrNotFound) || page.Items != nil {
		t.Fatalf("absent project = %v, %v, want ErrNotFound and no page", page, err)
	}
}

// T-005-B101 (005/US-1.9, INV-1, INV-17): the sheet of a quote is the company's: another company's quote and one that does not exist
// are the same ErrNotFound. Reading it changes nothing.
func TestGetQuote(t *testing.T) {
	e := newEnv(t)
	created := e.create(e.input(e.project("Casa", "ARS").ID, "Propuesta")).Quote
	got, err := e.svc.Get(context.Background(), e.co.Admin, created.ID)
	if err != nil || got.ID != created.ID || got.Number != 1 || got.Revision != 1 || !got.UpdatedAt.Equal(created.UpdatedAt) {
		t.Fatalf("get = %+v, %v", got, err)
	}
	other := e.sibling()
	for name, id := range map[string]uuid.UUID{"another company's": created.ID, "absent": uuid.New()} {
		if _, err := other.svc.Get(context.Background(), other.co.Admin, id); !errors.Is(err, quote.ErrNotFound) {
			t.Errorf("%s quote = %v, want ErrNotFound", name, err)
		}
	}
	if again, _ := e.svc.Get(context.Background(), e.co.Operator, created.ID); again.Revision != 1 || !again.UpdatedAt.Equal(created.UpdatedAt) {
		t.Fatalf("reading changed the quote: %+v", again)
	}
}
