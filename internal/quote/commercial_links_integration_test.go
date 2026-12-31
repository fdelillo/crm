//go:build integration

package quote_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/google/uuid"
)

// projectsWith is another projects service over the same company, with other collaborators.
func (e *env) projectsWith(opts ...func(*project.Deps)) *project.Service {
	e.t.Helper()
	d := e.projectDeps
	for _, o := range opts {
		o(&d)
	}
	return project.NewService(d)
}

// changeCurrency is the PATCH of 004 that moves the project to another currency, as the administrator, with its current revision.
func (e *env) changeCurrency(ps *project.Service, projectID uuid.UUID, to string) (project.Result, error) {
	e.t.Helper()
	current, err := e.projects.Get(context.Background(), e.co.Admin, projectID)
	if err != nil {
		e.t.Fatal(err)
	}
	reason := "El cliente paga en otra moneda"
	return ps.Update(context.Background(), e.co.Admin, projectID, project.ProjectChanges{ExpectedRevision: current.Revision, Currency: &to,
		CurrencyChangeReason: &reason}, project.RequestMeta{})
}

// draftsFollowTheirProjects is INV-24: every draft of the company has the current currency of its project, and so has every line of
// it (T-005-B203).
func (e *env) draftsFollowTheirProjects() {
	e.t.Helper()
	var off int
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.quotes q JOIN app.projects p ON p.tenant_id = q.tenant_id AND p.id = q.project_id
			WHERE q.stored_status = 'draft' AND (q.currency <> p.currency OR EXISTS (SELECT 1 FROM app.quote_items i
				WHERE i.tenant_id = q.tenant_id AND i.quote_id = q.id AND (i.unit_price_currency <> p.currency OR i.subtotal_currency <> p.currency)))`).Scan(&off)
	})
	if err != nil {
		e.t.Fatal(err)
	}
	if off != 0 {
		e.t.Fatalf("INV-24: %d drafts have a currency other than the one of their project", off)
	}
}

// quoteState is what a recoding changes on a quote.
func (e *env) quoteState(id uuid.UUID) string {
	e.t.Helper()
	var s string
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT currency || '|' || revision || '|' || updated_at::text FROM app.quotes WHERE id = $1`, id).Scan(&s)
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return s
}

// projectCurrency is the currency, the revision and the number of changes of currency of a project.
func (e *env) projectCurrency(id uuid.UUID) string {
	e.t.Helper()
	var s string
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT p.currency || '|' || p.revision || '|' || (SELECT count(*) FROM app.project_currency_changes c WHERE c.project_id = p.id)
			FROM app.projects p WHERE p.id = $1`, id).Scan(&s)
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return s
}

// failingRecorder records like the real one, except the entry of one action, which fails.
type failingRecorder struct {
	audit.Recorder
	action string
}

func (r failingRecorder) Record(ctx context.Context, tx db.Tx, en audit.Entry) error {
	if en.Action == r.action {
		return errInjected
	}
	return r.Recorder.Record(ctx, tx, en)
}

// T-005-B107 (005/CL-01, US-4.8, DD-16, INV-7, INV-24): the change of currency of the project recodes its draft in the same
// transaction: 004 answers with draft_quotes_currency_changed, the draft is in USD with the next revision and zero totals, and the
// audit of 004 and one quote.currency_recoded per draft (ids and currencies only) share the instant of the transaction.
func TestCurrencyChangeRecodesTheDrafts(t *testing.T) {
	e := newEnv(t)
	p := e.project("Casa", "ARS")
	created := e.create(e.input(p.ID, "Propuesta"))
	e.clk.advance(time.Hour)
	res, err := e.changeCurrency(e.projects, p.ID, "USD")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(res.Warnings, project.WarningDraftQuotesCurrencyChanged) {
		t.Fatalf("warnings = %v, want draft_quotes_currency_changed", res.Warnings)
	}
	got, err := e.svc.Get(context.Background(), e.co.Operator, created.Quote.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Currency != "USD" || got.Revision != 2 || got.Totals.Total.AmountCents != 0 || got.Totals.Total.Currency != "USD" || !got.UpdatedAt.Equal(e.clk.Now()) {
		t.Fatalf("recoded draft = %+v", got)
	}
	var rows []string
	err = testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		r, err := tx.Query(ctx, `SELECT action || '|' || coalesce(target_id::text, '') || '|' || data::text || '|' || (occurred_at = (SELECT occurred_at FROM app.audit_log
			WHERE action = 'project.currency_changed'))::text FROM app.audit_log WHERE action IN ('project.currency_changed', 'quote.currency_recoded') ORDER BY action`)
		if err != nil {
			return err
		}
		defer r.Close()
		for r.Next() {
			var s string
			if err := r.Scan(&s); err != nil {
				return err
			}
			rows = append(rows, s)
		}
		return r.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf(`quote.currency_recoded|%s|{"revision": 2, "project_id": "%s", "to_currency": "USD", "from_currency": "ARS"}|true`, created.Quote.ID, p.ID)
	if len(rows) != 2 || rows[1] != want || rows[0][len(rows[0])-5:] != "|true" {
		t.Fatalf("audit = %q, want the change of 004 and %q", rows, want)
	}
	e.draftsFollowTheirProjects()
}

// T-005-B107 (005/CL-02, CL-03, CL-04): every draft of the project follows each change, and nothing else moves: a draft of another
// project of the company, one of another company and a project with no quotes, which gets no warning and no audit of quote.
func TestCurrencyChangeTouchesOnlyTheDraftsOfTheProject(t *testing.T) {
	e := newEnv(t)
	p, other, empty := e.project("Casa", "ARS"), e.project("Otra", "ARS"), e.project("Vacía", "ARS")
	ids := []uuid.UUID{}
	for i := range 3 {
		ids = append(ids, e.create(e.input(p.ID, fmt.Sprintf("Propuesta %d", i))).Quote.ID)
	}
	mine := e.create(e.input(other.ID, "Ajena")).Quote.ID
	foreign := e.sibling()
	theirs := foreign.create(foreign.input(foreign.project("De B", "ARS").ID, "De B")).Quote.ID
	before, theirsBefore := e.quoteState(mine), foreign.quoteState(theirs)
	for round, to := range []string{"USD", "ARS"} {
		res, err := e.changeCurrency(e.projects, p.ID, to)
		if err != nil || !slices.Contains(res.Warnings, project.WarningDraftQuotesCurrencyChanged) {
			t.Fatalf("change to %s = %v, %v", to, res.Warnings, err)
		}
		for _, id := range ids {
			got, err := e.svc.Get(context.Background(), e.co.Admin, id)
			if err != nil || got.Currency != to || got.Revision != int64(round+2) {
				t.Fatalf("draft after the change to %s = %+v, %v", to, got, err)
			}
		}
		e.draftsFollowTheirProjects()
	}
	if e.quoteState(mine) != before || foreign.quoteState(theirs) != theirsBefore {
		t.Fatal("a draft of another project or of another company changed")
	}
	if n := e.auditCount("quote.currency_recoded"); n != 6 {
		t.Fatalf("recoding audits = %d, want 6 (3 drafts, 2 changes)", n)
	}
	res, err := e.changeCurrency(e.projects, empty.ID, "USD")
	if err != nil || slices.Contains(res.Warnings, project.WarningDraftQuotesCurrencyChanged) {
		t.Fatalf("change of a project with no quotes = %v, %v", res.Warnings, err)
	}
	if n := e.auditCount("quote.currency_recoded"); n != 6 {
		t.Fatalf("a project with no quotes audited a recoding: %d", n)
	}
}

// T-005-B107 (005/CL-05, CL-06, CL-14): drafts fix neither the customer nor the currency; the replay of a creation confirmed before
// the change is its original receipt with the current quote; an archived project is refused by 004 before the provider.
func TestCurrencyChangeKeepsTheRestOfTheRules(t *testing.T) {
	e := newEnv(t)
	p := e.project("Casa", "ARS")
	in := e.input(p.ID, "Propuesta")
	created := e.create(in)
	first := e.project("Otro cliente", "ARS")
	customers := make([]uuid.UUID, 0, 2)
	for _, id := range []uuid.UUID{first.ID, p.ID} {
		got, err := e.projects.Get(context.Background(), e.co.Admin, id)
		if err != nil {
			t.Fatal(err)
		}
		customers = append(customers, got.Customer.ID)
	}
	// First the customer alone, then the customer back with the currency in the same PATCH: both allowed with drafts only.
	for i, withCurrency := range []bool{false, true} {
		current, err := e.projects.Get(context.Background(), e.co.Admin, p.ID)
		if err != nil {
			t.Fatal(err)
		}
		ch := project.ProjectChanges{ExpectedRevision: current.Revision, CustomerID: &customers[i]}
		if withCurrency {
			to, reason := "USD", "En dólares"
			ch.Currency, ch.CurrencyChangeReason = &to, &reason
		}
		res, err := e.projects.Update(context.Background(), e.co.Admin, p.ID, ch, project.RequestMeta{})
		if err != nil || res.Project.Customer.ID != customers[i] {
			t.Fatalf("change of customer (with the currency: %v) with drafts = %+v, %v", withCurrency, res.Project.Customer, err)
		}
		if got := e.quoteState(created.Quote.ID)[:3]; got != map[bool]string{false: "ARS", true: "USD"}[withCurrency] {
			t.Fatalf("draft currency after the change of customer (with the currency: %v) = %s", withCurrency, got)
		}
	}
	replay := e.create(in)
	if replay.Receipt != created.Receipt || replay.Receipt.QuoteRevision != 1 || replay.Quote.Currency != "USD" || replay.Quote.Revision != 2 {
		t.Fatalf("replay after the change = %+v", replay)
	}
	e.draftsFollowTheirProjects()
	archived := e.project("Archivado", "ARS")
	draft := e.create(e.input(archived.ID, "Propuesta")).Quote.ID
	e.archive(archived.ID)
	before := e.quoteState(draft)
	if _, err := e.changeCurrency(e.projects, archived.ID, "USD"); !errors.Is(err, project.ErrInvalidState) {
		t.Fatalf("change of an archived project = %v, want its 409", err)
	}
	if e.quoteState(draft) != before {
		t.Fatal("a draft of an archived project changed")
	}
}

// holdingRunner stops the transaction it is armed for after its function and before its COMMIT, and hands it to hold.
type holdingRunner struct {
	db.TxRunner
	hold  func(ctx context.Context, tx db.Tx, pid int32) error
	armed atomic.Bool
}

func (r *holdingRunner) InTenantTx(ctx context.Context, id uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InTenantTx(ctx, id, func(ctx context.Context, tx db.Tx) error {
		if err := fn(ctx, tx); err != nil {
			return err
		}
		if !r.armed.CompareAndSwap(true, false) {
			return nil
		}
		var pid int32
		if err := tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
			return err
		}
		return r.hold(ctx, tx, pid)
	})
}

// T-005-B107 (005/CL-07, INV-18, INV-24): a creation and a change of currency of the same project are serial through the lock of
// the project, in both orders: a draft confirmed before the change is recoded by it, and one that waited for the change is born
// in the new currency. Neither deadlocks.
func TestCurrencyChangeAndCreationAreSerial(t *testing.T) {
	t.Run("the creation commits first", func(t *testing.T) {
		var runner *barrierRunner
		e := newEnv(t, func(d *quote.Deps) {
			runner = &barrierRunner{TxRunner: d.Runner}
			d.Runner = runner
		})
		p := e.project("Casa", "ARS")
		in := e.input(p.ID, "Propuesta")
		runner.request = in.RequestID
		watch := monitor(t)
		done := make(chan struct{})
		var changeErr error
		runner.hold = func(ctx context.Context, tx db.Tx, pid int32) error {
			go func() {
				_, changeErr = e.changeCurrency(e.projects, p.ID, "USD")
				close(done)
			}()
			return waitBlockedBy(t, watch, pid, done)
		}
		runner.armed.Store(true)
		created := e.create(in)
		<-done
		if changeErr != nil {
			t.Fatal(changeErr)
		}
		got, err := e.svc.Get(context.Background(), e.co.Admin, created.Quote.ID)
		if err != nil || got.Currency != "USD" || got.Revision != 2 {
			t.Fatalf("draft confirmed before the change = %+v, %v", got, err)
		}
		e.draftsFollowTheirProjects()
	})
	t.Run("the change commits first", func(t *testing.T) {
		e := newEnv(t)
		p := e.project("Casa", "ARS")
		earlier := e.create(e.input(p.ID, "Anterior")).Quote.ID
		runner := &holdingRunner{TxRunner: e.projectDeps.Runner}
		ps := e.projectsWith(func(d *project.Deps) { d.Runner = runner })
		watch := monitor(t)
		done := make(chan struct{})
		var created quote.Result
		var createErr error
		runner.hold = func(ctx context.Context, tx db.Tx, pid int32) error {
			go func() {
				created, createErr = e.svc.Create(context.Background(), e.co.Operator, e.input(p.ID, "Posterior"), e.meta)
				close(done)
			}()
			return waitBlockedBy(t, watch, pid, done)
		}
		runner.armed.Store(true)
		if _, err := e.changeCurrency(ps, p.ID, "USD"); err != nil {
			t.Fatal(err)
		}
		<-done
		if createErr != nil || created.Quote.Currency != "USD" || created.Quote.Revision != 1 {
			t.Fatalf("creation that waited for the change = %+v, %v", created.Quote, createErr)
		}
		if got := e.quoteState(earlier)[:5]; got != "USD|2" {
			t.Fatalf("draft before the change = %s", got)
		}
		e.draftsFollowTheirProjects()
	})
}

// T-005-B107 (005/CL-08, CL-09, INV-7, INV-24): the provider writes in the transaction of 004. A failure of the provider (its audit,
// the update of a draft, the look for unsupported quotes) is the error of the PATCH, never "no drafts"; a failure of a write of 004
// after the provider takes the drafts back too. Nothing of either module stays.
func TestCurrencyChangeFailureRollsBackBothModules(t *testing.T) {
	for name, build := range map[string]func(e *env) *project.Service{
		"audit of the recoding": func(e *env) *project.Service {
			return e.projectsWith(func(d *project.Deps) {
				d.Links = quote.NewProjectLinks(failingRecorder{Recorder: audit.NewRecorder(), action: "quote.currency_recoded"}, e.clk)
			})
		},
		"update of a draft":            func(e *env) *project.Service { return e.faultyProjects("UPDATE app.quotes") },
		"look for unsupported quotes":  func(e *env) *project.Service { return e.faultyProjects("stored_status NOT IN") },
		"look for retired sent quotes": func(e *env) *project.Service { return e.faultyProjects("FROM app.quote_events") },
		"update of the project of 004": func(e *env) *project.Service { return e.faultyProjects("UPDATE app.projects") },
		"currency history of 004":      func(e *env) *project.Service { return e.faultyProjects("INSERT INTO app.project_currency_changes") },
		"audit of 004": func(e *env) *project.Service {
			return e.projectsWith(func(d *project.Deps) {
				d.Audit = failingRecorder{Recorder: audit.NewRecorder(), action: "project.currency_changed"}
			})
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			p := e.project("Casa", "ARS")
			draft := e.create(e.input(p.ID, "Propuesta")).Quote.ID
			quoteBefore, projectBefore := e.quoteState(draft), e.projectCurrency(p.ID)
			audits := e.auditCount("quote.currency_recoded") + e.auditCount("project.currency_changed")
			res, err := e.changeCurrency(build(e), p.ID, "USD")
			if err == nil {
				t.Fatalf("the change succeeded with %v", res.Warnings)
			}
			if e.quoteState(draft) != quoteBefore || e.projectCurrency(p.ID) != projectBefore ||
				e.auditCount("quote.currency_recoded")+e.auditCount("project.currency_changed") != audits {
				t.Fatalf("a failed change left something: quote %s -> %s, project %s -> %s", quoteBefore, e.quoteState(draft), projectBefore, e.projectCurrency(p.ID))
			}
			e.draftsFollowTheirProjects()
		})
	}
}

// faultyProjects is a projects service whose transactions fail on the statement that matches fragment.
func (e *env) faultyProjects(fragment string) *project.Service {
	runner := &faultyRunner{TxRunner: e.projectDeps.Runner, fragment: fragment}
	runner.armed.Store(true)
	return e.projectsWith(func(d *project.Deps) { d.Runner = runner })
}

// T-005-B107 (005/CL-10, ADR-043, INV-18): called directly in a transaction that already took the project, the provider locks only
// rows of app.quotes and inserts into audit_log: no settings, counter, parties or roles. It opens no transaction of its own: its
// writes are not visible to another session before the COMMIT of the caller and go away with its ROLLBACK.
func TestProjectLinksStayInTheTransactionOfTheCaller(t *testing.T) {
	e := newEnv(t)
	p := e.project("Casa", "ARS")
	draft := e.create(e.input(p.ID, "Propuesta")).Quote.ID
	links := quote.NewProjectLinks(audit.NewRecorder(), e.clk)
	rollback := errors.New("test: roll back")
	var touched []string
	err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT id FROM app.projects WHERE id = $1 FOR NO KEY UPDATE`, p.ID); err != nil {
			return err
		}
		res, err := links.ChangeProjectCurrencyInTx(ctx, tx, e.co.Admin, p.ID, project.CurrencyChangeInput{FromCurrency: "ARS", ToCurrency: "USD", Reason: "x"})
		if err != nil || !res.DraftsChanged {
			return fmt.Errorf("direct call = %+v: %w", res, err)
		}
		if got := e.quoteState(draft)[:3]; got != "ARS" {
			return fmt.Errorf("another session sees the draft in %s before the COMMIT", got)
		}
		rows, err := tx.Query(ctx, `SELECT DISTINCT c.relname FROM pg_locks l JOIN pg_class c ON c.oid = l.relation
			JOIN pg_namespace n ON n.oid = c.relnamespace WHERE l.pid = pg_backend_pid() AND n.nspname = 'app' AND c.relkind = 'r'`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				return err
			}
			touched = append(touched, name)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	for _, name := range touched {
		if slices.Contains([]string{"tenant_settings", "quote_counters", "parties", "party_roles", "quote_commands"}, name) {
			t.Errorf("the provider locked app.%s (locks of the transaction: %v)", name, touched)
		}
	}
	if !slices.Contains(touched, "quotes") || !slices.Contains(touched, "audit_log") {
		t.Errorf("locks of the transaction = %v, want quotes and audit_log among them", touched)
	}
	if got := e.quoteState(draft)[:5]; got != "ARS|1" {
		t.Fatalf("the draft after the ROLLBACK of the caller = %s", got)
	}
}

// T-005-B107 (005/CL-11, DD-16, INV-7): a quote of the project that is not a draft (sent or approved, written by SQL because no route
// makes them before phases 5 and 7) is an error for both methods: the change of currency and the change of customer fail and roll
// back, never "no links".
func TestCurrencyChangeRefusesQuotesThatAreNotDrafts(t *testing.T) {
	for _, status := range []string{"sent", "approved"} {
		t.Run(status, func(t *testing.T) {
			e := newEnv(t)
			p := e.project("Casa", "ARS")
			other := e.project("Otro", "ARS")
			draft := e.create(e.input(p.ID, "Borrador")).Quote.ID
			fixed := e.create(e.input(p.ID, "Fija")).Quote.ID
			e.exec(`UPDATE app.quotes SET stored_status = $1 WHERE id = $2`, status, fixed)
			quoteBefore, projectBefore := e.quoteState(draft), e.projectCurrency(p.ID)
			if _, err := e.changeCurrency(e.projects, p.ID, "USD"); !errors.Is(err, quote.ErrUnsupportedQuoteState) {
				t.Fatalf("change of currency = %v, want ErrUnsupportedQuoteState", err)
			}
			current, err := e.projects.Get(context.Background(), e.co.Admin, p.ID)
			if err != nil {
				t.Fatal(err)
			}
			otherProject, err := e.projects.Get(context.Background(), e.co.Admin, other.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := e.projects.Update(context.Background(), e.co.Admin, p.ID, project.ProjectChanges{ExpectedRevision: current.Revision,
				CustomerID: &otherProject.Customer.ID}, project.RequestMeta{}); !errors.Is(err, quote.ErrUnsupportedQuoteState) {
				t.Fatalf("change of customer = %v, want ErrUnsupportedQuoteState", err)
			}
			if e.quoteState(draft) != quoteBefore || e.projectCurrency(p.ID) != projectBefore {
				t.Fatal("a refused change left something")
			}
		})
	}
}

// T-005-B107 (005/CL-13, ADR-048, INV-23): quote does not start over projects whose guard of links does not read quotes.
func TestQuotesNeedTheGuardOfTheirLinks(t *testing.T) {
	e := newEnv(t)
	uncovered := e.projectsWith(func(d *project.Deps) { d.Links = project.NoCommercialLinks{} })
	defer func() {
		if recover() == nil {
			t.Fatal("quote.NewService started over projects with NoCommercialLinks")
		}
	}()
	d := e.deps
	d.Projects = uncovered
	quote.NewService(d)
}

// changeCustomer is the PATCH of 004 that gives the project the customer of another one.
func (e *env) changeCustomer(projectID, customerOf uuid.UUID) error {
	e.t.Helper()
	current, err := e.projects.Get(context.Background(), e.co.Admin, projectID)
	if err != nil {
		e.t.Fatal(err)
	}
	other, err := e.projects.Get(context.Background(), e.co.Admin, customerOf)
	if err != nil {
		e.t.Fatal(err)
	}
	_, err = e.projects.Update(context.Background(), e.co.Admin, projectID, project.ProjectChanges{ExpectedRevision: current.Revision,
		CustomerID: &other.Customer.ID}, project.RequestMeta{})
	return err
}

// T-005-B303 (005/US-4.8, US-4.9, DD-6, DD-16, INV-6, INV-7, INV-24): a discarded and a cancelled quote do not follow a change of currency:
// they keep their currency, their revision and their rows, with no audit, and they do not make it fail; a draft next to them is
// recoded. If they were never sent they do not fix the customer.
func TestCurrencyChangeLeavesRetiredQuotesAsTheyAre(t *testing.T) {
	e := newEnv(t)
	projectID, discarded := e.draftWithLines()
	cancelled, draft := e.duplicate(discarded.ID, e.copyOf(discarded.ID)).Quote, e.duplicate(discarded.ID, e.copyOf(discarded.ID)).Quote
	other := e.project("Otro cliente", "ARS")
	e.discard(discarded.ID, nil)
	e.cancel(cancelled.ID, "Cliente equivocado")
	before := e.rowsOf(discarded.ID) + e.rowsOf(cancelled.ID)
	res, err := e.changeCurrency(e.projects, projectID, "USD")
	if err != nil || !slices.Contains(res.Warnings, project.WarningDraftQuotesCurrencyChanged) {
		t.Fatalf("change of currency with retired quotes = %v, %v", res.Warnings, err)
	}
	if err := e.changeCustomer(projectID, other.ID); err != nil {
		t.Fatalf("change of customer with retired quotes that were never sent = %v", err)
	}
	if e.rowsOf(discarded.ID)+e.rowsOf(cancelled.ID) != before {
		t.Fatal("a retired quote changed")
	}
	if got := e.get(draft.ID); got.Currency != "USD" || got.Revision != 2 || e.auditCount("quote.currency_recoded") != 1 {
		t.Fatalf("draft = %+v, %d audits; want it recoded alone", got, e.auditCount("quote.currency_recoded"))
	}
	e.draftsFollowTheirProjects()
	// With no draft left the change moves only the project.
	e.discard(draft.ID, nil)
	if res, err := e.changeCurrency(e.projects, projectID, "ARS"); err != nil || len(res.Warnings) != 0 {
		t.Fatalf("change of currency with retired quotes only = %v, %v", res.Warnings, err)
	}
}

// T-005-B303 (005/US-4.9, DD-6, DD-16, INV-6): a quote that was sent and then discarded or cancelled keeps fixing the customer of its
// project: its retirement does not make 004 believe that nothing was ever sent. The currency can still change.
func TestRetiringASentQuoteDoesNotFreeTheCustomer(t *testing.T) {
	for name, retire := range map[string]func(*env, uuid.UUID) quote.Result{
		"discarded": func(e *env, id uuid.UUID) quote.Result { return e.discard(id, ptr("No va")) },
		"cancelled": func(e *env, id uuid.UUID) quote.Result { return e.cancel(id, "Cliente equivocado") },
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			projectID, q := e.draftWithLines()
			other := e.project("Otro cliente", "ARS")
			e.markSent(q.ID)
			retire(e, q.ID)
			before := e.rowsOf(q.ID)
			if err := e.changeCustomer(projectID, other.ID); !errors.Is(err, project.ErrInvalidState) {
				t.Fatalf("change of customer = %v, want its 409", err)
			}
			if err := e.changeCustomer(other.ID, projectID); err != nil {
				t.Fatalf("change of customer of another project = %v", err)
			}
			if res, err := e.changeCurrency(e.projects, projectID, "USD"); err != nil || len(res.Warnings) != 0 {
				t.Fatalf("change of currency = %v, %v", res.Warnings, err)
			}
			if e.rowsOf(q.ID) != before {
				t.Fatal("the retired quote changed")
			}
		})
	}
}
