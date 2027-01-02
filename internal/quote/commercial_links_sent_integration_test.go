//go:build integration

package quote_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/google/uuid"
)

// T-005-B503 (005/US-4.9, FR-010, INV-6, INV-14): the first emission fixes the customer of the project for good, whatever happens to the
// quote later. A wrong customer is solved by cancelling, archiving and opening another project: nothing of the first one moves.
func TestFirstEmissionFixesTheCustomerForGood(t *testing.T) {
	for name, later := range map[string]func(e *env, projectID, quoteID uuid.UUID){
		"sent":      func(*env, uuid.UUID, uuid.UUID) {},
		"expired":   func(e *env, _, _ uuid.UUID) { e.clk.advance(400 * 24 * time.Hour) },
		"discarded": func(e *env, _, id uuid.UUID) { e.discard(id, ptr("No va")) },
		"cancelled": func(e *env, _, id uuid.UUID) { e.cancel(id, "Cliente equivocado") },
		"revoked":   func(e *env, _, id uuid.UUID) { e.revokeLink(id, "Error") },
		"invalidated": func(e *env, projectID, _ uuid.UUID) {
			if _, err := e.changeCurrency(e.projects, projectID, "USD"); err != nil {
				e.t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			projectID, q := e.draftWithLines()
			other := e.project("Otro cliente", "ARS")
			if err := e.changeCustomer(projectID, other.ID); err != nil {
				t.Fatalf("change of customer with a draft = %v", err)
			}
			e.send(q.ID)
			later(e, projectID, q.ID)
			third := e.project("Tercero", "ARS")
			before, projectBefore := e.everything(), e.projectCurrency(projectID)
			if err := e.changeCustomer(projectID, third.ID); !errors.Is(err, project.ErrInvalidState) {
				t.Fatalf("change of customer = %v, want its 409", err)
			}
			if e.everything() != before || e.projectCurrency(projectID) != projectBefore {
				t.Fatal("a refused change of customer wrote something")
			}
			if err := e.changeCustomer(other.ID, third.ID); err != nil {
				t.Fatalf("change of customer of another project = %v", err)
			}
		})
	}
	t.Run("the way out", func(t *testing.T) {
		e := newEnv(t)
		projectID, q := e.draftWithLines()
		e.send(q.ID)
		e.cancel(q.ID, "Cliente equivocado")
		e.archive(projectID)
		before := e.rowsOf(q.ID)
		right := e.project("El correcto", "ARS")
		if got := e.create(e.input(right.ID, "De nuevo")).Quote; got.ProjectID != right.ID || e.rowsOf(q.ID) != before {
			t.Fatalf("quote of the new project = %+v, or the first one changed", got)
		}
	})
}

// T-005-B503 (005/US-4.8, CL-11, AU-11, FR-010, FR-015, DD-16, INV-7, INV-24): a change of currency recodes the drafts without converting a cent and
// invalidates what was sent, expired included: it keeps its currency, its content, its document and its PDF, its link closes, and its
// history and its audit say so, with who changed the currency as the actor and not who wrote the quote. 004 answers with both warnings. Coming back to the first currency opens nothing again, and a copy made
// then is a quote of its own, with its number, its dates, its document and its link.
func TestCurrencyChangeInvalidatesWhatWasSent(t *testing.T) {
	e := newEnv(t)
	projectID, expired := e.draftWithLines()
	fresh, draft := e.duplicate(expired.ID, e.copyOf(expired.ID)).Quote, e.duplicate(expired.ID, e.copyOf(expired.ID)).Quote
	e.send(expired.ID)
	e.clk.advance(100 * 24 * time.Hour)
	e.send(fresh.ID)
	if a, b := e.get(expired.ID).Status, e.get(fresh.ID).Status; a != quote.StatusExpired || b != quote.StatusSent {
		t.Fatalf("status before the change = %s and %s", a, b)
	}
	content := `SELECT string_agg(md5(d::text), ',' ORDER BY d.id) || (SELECT string_agg(md5(i::text), ',' ORDER BY i.id) FROM app.quote_items i WHERE i.quote_id <> $1)
		FROM app.quote_documents d`
	documents := e.text(content, draft.ID)
	cents := e.get(draft.ID).Totals.Total.AmountCents
	e.clk.advance(time.Hour)
	res, err := e.changeCurrency(e.projects, projectID, "USD")
	if err != nil || len(res.Warnings) != 2 || !slices.Contains(res.Warnings, project.WarningDraftQuotesCurrencyChanged) || !slices.Contains(res.Warnings, project.WarningSentQuotesInvalidated) {
		t.Fatalf("change = %v, %v; want both warnings", res.Warnings, err)
	}
	if got := e.get(draft.ID); got.Currency != "USD" || got.Totals.Total.AmountCents != cents || got.Status != quote.StatusDraft {
		t.Fatalf("draft = %+v", got)
	}
	if e.text(content, draft.ID) != documents {
		t.Fatal("a document or a line of a sent quote changed")
	}
	invalidated := func(when string) {
		t.Helper()
		for id, status := range map[uuid.UUID]quote.Status{expired.ID: quote.StatusExpired, fresh.ID: quote.StatusSent} {
			got := e.get(id)
			if got.Status != status || got.Currency != "ARS" || got.InvalidatedAt == nil || got.Link.RevokedAt == nil || got.Capabilities.Share || got.Capabilities.RevokeLink ||
				got.Capabilities.Approve || !got.Capabilities.DownloadPDF || !got.Capabilities.Duplicate || got.LastRetirement == nil || got.LastRetirement.Kind != quote.RetirementCurrencyInvalidated ||
				got.LastRetirement.Actor.ID != e.co.Admin.UserID {
				t.Errorf("%s: %s quote = %+v", when, status, got)
			}
			if _, err := e.svc.DownloadPublicPDF(context.Background(), e.publicLink(id)); !errors.Is(err, quote.ErrNotFound) {
				t.Errorf("%s: the link of the %s quote = %v", when, status, err)
			}
			pdf, err := e.svc.DownloadPDF(context.Background(), e.co.Operator, id)
			readPDF(t, pdf, err)
		}
	}
	invalidated("in dollars")
	if s := e.text(`SELECT string_agg(DISTINCT revocation_code || coalesce(revocation_reason, '-'), ',') FROM app.quote_links`); s != "currency_change-" {
		t.Errorf("links = %s", s)
	}
	audits := e.text(`SELECT string_agg(data::text, '|') FROM app.audit_log WHERE action = 'quote.currency_invalidated'`)
	if e.auditCount("quote.currency_invalidated") != 2 || e.auditCount("quote.currency_recoded") != 1 || strings.Contains(audits, "moneda") || strings.Contains(audits, "cents") {
		t.Errorf("audits = %s", audits)
	}

	before := e.rowsOf(expired.ID) + e.rowsOf(fresh.ID)
	res, err = e.changeCurrency(e.projects, projectID, "ARS")
	if err != nil || slices.Contains(res.Warnings, project.WarningSentQuotesInvalidated) || e.rowsOf(expired.ID)+e.rowsOf(fresh.ID) != before {
		t.Fatalf("back to pesos = %v, %v; want the sent quotes as they were", res.Warnings, err)
	}
	invalidated("back in pesos")
	e.clk.advance(time.Hour)
	copied := e.duplicate(fresh.ID, e.copyOf(fresh.ID)).Quote
	again := e.send(copied.ID).Quote
	first := e.get(fresh.ID)
	if again.ID == first.ID || again.Number == first.Number || again.Document.ID == first.Document.ID || again.Link.ID == first.Link.ID || !again.CreatedAt.Equal(e.clk.Now()) ||
		!again.Document.SentAt.Equal(e.clk.Now()) || again.InvalidatedAt != nil || again.Link.RevokedAt != nil || again.Document.ValidUntil <= again.Document.IssuedOn {
		t.Fatalf("emission of the copy = %+v", again)
	}
}

// T-005-B503 (005/US-4.8, CL-08, CL-09, INV-7, INV-24): with a draft and a sent quote, a failure of any write of either module takes
// back the whole change: currency, history, revisions, links and audits.
func TestCurrencyChangeFailureKeepsWhatWasSent(t *testing.T) {
	quoteAudit := func(action string) func(*env) *project.Service {
		return func(e *env) *project.Service {
			return e.projectsWith(func(d *project.Deps) {
				d.Links = quote.NewProjectLinks(failingRecorder{Recorder: audit.NewRecorder(), action: action}, e.clk)
			})
		}
	}
	statement := func(fragment string) func(*env) *project.Service {
		return func(e *env) *project.Service { return e.faultyProjects(fragment) }
	}
	for name, build := range map[string]func(e *env) *project.Service{
		"lock of the quotes":           statement("-- name: LockProjectOpenQuotes"),
		"draft":                        statement("-- name: RecodeDraft :"),
		"lines of the draft":           statement("-- name: RecodeDraftItems"),
		"invalidation":                 statement("-- name: InvalidateSentQuote"),
		"link":                         statement("UPDATE app.quote_links"),
		"history of the quote":         statement("INSERT INTO app.quote_events"),
		"audit of the recoding":        quoteAudit("quote.currency_recoded"),
		"audit of the invalidation":    quoteAudit("quote.currency_invalidated"),
		"update of the project of 004": statement("UPDATE app.projects"),
		"currency history of 004":      statement("INSERT INTO app.project_currency_changes"),
		"audit of 004": func(e *env) *project.Service {
			return e.projectsWith(func(d *project.Deps) {
				d.Audit = failingRecorder{Recorder: audit.NewRecorder(), action: "project.currency_changed"}
			})
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			projectID, q := e.draftWithLines()
			e.duplicate(q.ID, e.copyOf(q.ID))
			e.send(q.ID)
			before, projectBefore := e.everything(), e.projectCurrency(projectID)
			if res, err := e.changeCurrency(build(e), projectID, "USD"); err == nil {
				t.Fatalf("the change succeeded with %v", res.Warnings)
			}
			if e.everything() != before || e.projectCurrency(projectID) != projectBefore {
				t.Fatal("a failed change left something")
			}
			if _, err := e.svc.Share(context.Background(), e.co.Operator, q.ID); err != nil {
				t.Errorf("the link after the failure = %v, want it open", err)
			}
		})
	}
}

// T-005-B503 (005/US-4.8, US-4.9, INV-6, INV-7, INV-18): an emission and a change of customer, a change of currency or an archive of its
// project are serial through the lock of the project, in both orders. If the emission confirms first, the other one sees it; if it
// waited, nothing is sent for a customer, a currency or a project that are not those any more, and its PDF is deleted.
func TestSendAndChangesOfTheProjectAreSerial(t *testing.T) {
	type change struct {
		// run is the change of 004, through the service it is given.
		run func(e *env, ps *project.Service, projectID, otherID uuid.UUID) error
		// afterSend is what the change finds when the emission confirmed first.
		afterSend func(t *testing.T, e *env, quoteID uuid.UUID, err error)
	}
	changes := map[string]change{
		"customer": {func(e *env, ps *project.Service, projectID, otherID uuid.UUID) error {
			current, err := e.projects.Get(context.Background(), e.co.Admin, projectID)
			if err != nil {
				return err
			}
			other, err := e.projects.Get(context.Background(), e.co.Admin, otherID)
			if err != nil {
				return err
			}
			_, err = ps.Update(context.Background(), e.co.Admin, projectID, project.ProjectChanges{ExpectedRevision: current.Revision, CustomerID: &other.Customer.ID}, project.RequestMeta{})
			return err
		}, func(t *testing.T, _ *env, _ uuid.UUID, err error) {
			if !errors.Is(err, project.ErrInvalidState) {
				t.Errorf("change of customer after the emission = %v, want its 409", err)
			}
		}},
		"currency": {func(e *env, ps *project.Service, projectID, _ uuid.UUID) error {
			_, err := e.changeCurrency(ps, projectID, "USD")
			return err
		}, func(t *testing.T, e *env, quoteID uuid.UUID, err error) {
			if got := e.get(quoteID); err != nil || got.InvalidatedAt == nil || got.Link.RevokedAt == nil {
				t.Errorf("change of currency after the emission = %v, quote %+v; want it invalidated", err, got)
			}
		}},
		"archive": {func(e *env, ps *project.Service, projectID, _ uuid.UUID) error {
			current, err := e.projects.Get(context.Background(), e.co.Admin, projectID)
			if err != nil {
				return err
			}
			_, err = ps.Archive(context.Background(), e.co.Admin, projectID, current.Revision, project.RequestMeta{})
			return err
		}, func(t *testing.T, e *env, quoteID uuid.UUID, err error) {
			if _, shared := e.svc.Share(context.Background(), e.co.Admin, quoteID); err != nil || shared != nil {
				t.Errorf("archive after the emission = %v, share %v", err, shared)
			}
		}},
	}
	for name, c := range changes {
		t.Run(name+"/the emission commits first", func(t *testing.T) {
			var runner *barrierRunner
			e := newEnv(t, func(d *quote.Deps) {
				runner = &barrierRunner{TxRunner: d.Runner}
				d.Runner = runner
			})
			projectID, q := e.draftWithLines()
			other := e.project("Otro", "ARS")
			in := e.emission(q.ID)
			runner.request = in.RequestID
			watch := monitor(t)
			done := make(chan struct{})
			var changeErr error
			runner.hold = func(_ context.Context, _ db.Tx, pid int32) error {
				go func() {
					changeErr = c.run(e, e.projects, projectID, other.ID)
					close(done)
				}()
				return waitBlockedBy(t, watch, pid, done)
			}
			runner.armed.Store(true)
			if _, err := e.svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta); err != nil || runner.armed.Load() {
				t.Fatalf("send = %v", err)
			}
			<-done
			c.afterSend(t, e, q.ID, changeErr)
		})
		t.Run(name+"/the change commits first", func(t *testing.T) {
			e := newEnv(t)
			projectID, q := e.draftWithLines()
			other := e.project("Otro", "ARS")
			in := e.emission(q.ID)
			runner := &holdingRunner{TxRunner: e.projectDeps.Runner}
			ps := e.projectsWith(func(d *project.Deps) { d.Runner = runner })
			watch := monitor(t)
			done := make(chan struct{})
			var sendErr error
			runner.hold = func(_ context.Context, _ db.Tx, pid int32) error {
				go func() {
					_, sendErr = e.svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta)
					close(done)
				}()
				return waitBlockedBy(t, watch, pid, done)
			}
			runner.armed.Store(true)
			if err := c.run(e, ps, projectID, other.ID); err != nil || runner.armed.Load() {
				t.Fatalf("change = %v", err)
			}
			<-done
			if !errors.Is(sendErr, quote.ErrInvalidState) || e.count("quote_documents") != 0 || len(e.storage.keys()) != 0 || e.storage.puts != 1 {
				t.Errorf("send after the change = %v, %d documents, %d objects after %d puts", sendErr, e.count("quote_documents"), len(e.storage.keys()), e.storage.puts)
			}
		})
	}
}
