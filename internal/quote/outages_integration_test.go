//go:build integration

package quote_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// slowParts are the collaborators of a document that wait for something: each one calls at with its name while it works.
type slowParts struct {
	quote.CompanyDocuments
	quote.DocumentRenderer
	at func(stage string)
}

func (s slowParts) BrandingDocument(ctx context.Context, p authz.Principal) (references.DocumentBranding, error) {
	s.at("company")
	return s.CompanyDocuments.BrandingDocument(ctx, p)
}

func (s slowParts) Render(ctx context.Context, d quote.DocumentSnapshot) (quote.RenderedPDF, error) {
	s.at("render")
	return s.DocumentRenderer.Render(ctx, d)
}

// whileWaiting is the same company with at called in each stage of a document that is not the database.
func (e *env) whileWaiting(at func(stage string), opts ...func(*quote.Deps)) *env {
	e.t.Helper()
	e.storage.using = func() { at("store") }
	e.t.Cleanup(func() { e.storage.using = nil })
	return e.with(append(opts, func(d *quote.Deps) {
		parts := slowParts{d.Company, d.Renderer, at}
		d.Company, d.Renderer = parts, parts
	})...)
}

// T-005-B605 (005/plan §4.3, ADR-036, INV-8): with a pool of a single connection, that connection is free while the company is read, the PDF is rendered,
// the store is written and read, and a client takes a download: whatever the network takes, the rest of the application works.
func TestDocuments_HoldNoConnectionWhileTheyWait(t *testing.T) {
	config, err := pgxpool.ParseConfig(pgtest.AppURL(t))
	if err != nil {
		t.Fatal(err)
	}
	config.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var stages []string
	free := func(stage string) {
		stages = append(stages, stage)
		if n := pool.Stat().AcquiredConns(); n != 0 {
			t.Errorf("%s: %d connections taken", stage, n)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			t.Errorf("%s: nobody else can use the database: %v", stage, err)
		}
	}
	e := newEnv(t)
	_, q := e.draftWithLines()
	e = e.whileWaiting(free, func(d *quote.Deps) { d.Runner = db.NewTxRunner(pool) })
	if _, err := e.svc.Preview(context.Background(), e.co.Operator, q.ID, q.Revision); err != nil {
		t.Fatal(err)
	}
	e.send(q.ID)
	for _, open := range map[string]func() (quote.StoredPDF, error){
		"private": func() (quote.StoredPDF, error) { return e.svc.DownloadPDF(context.Background(), e.co.Operator, q.ID) },
		"public": func() (quote.StoredPDF, error) {
			return e.svc.DownloadPublicPDF(context.Background(), e.publicLink(q.ID))
		},
	} {
		pdf, err := open()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.CopyN(io.Discard, pdf.Body, 100); err != nil {
			t.Fatal(err)
		}
		free("client")
		_ = pdf.Body.Close()
	}
	want := []string{"company", "render", "company", "render", "store", "store", "client", "store", "client"}
	if !slices.Equal(stages, want) {
		t.Errorf("stages = %v, want %v", stages, want)
	}
}

// T-005-B605 (005/plan §4.3, §9, INV-8): a client that leaves while its document is prepared confirms nothing: no row, no status, and the
// object that was already in the store is deleted although the request is gone. The same request sends the quote once afterwards.
func TestSendQuote_AClientThatLeavesConfirmsNothing(t *testing.T) {
	for _, stage := range []string{"company", "render", "store"} {
		t.Run(stage, func(t *testing.T) {
			e := newEnv(t)
			_, q := e.draftWithLines()
			in, before := e.emission(q.ID), e.everything()
			ctx, leave := context.WithCancel(context.Background())
			defer leave()
			leaving := e.whileWaiting(func(at string) {
				if at == stage {
					leave()
				}
			})
			if got, err := leaving.svc.Send(ctx, e.co.Operator, q.ID, in, e.meta); err == nil || errors.Is(err, quote.ErrOutcomeUnknown) || ctx.Err() == nil {
				t.Fatalf("send = %+v, %v", got.Quote, err)
			}
			if e.everything() != before || len(e.storage.keys()) != 0 {
				t.Errorf("it left %v", e.storage.keys())
			}
			if got, err := e.svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta); err != nil || got.Quote.Status != quote.StatusSent || e.count("quote_documents") != 1 {
				t.Errorf("the same request = %+v, %v", got.Quote, err)
			}
		})
	}
}

// countedRunner counts the transactions of a service and how many times each function runs, and fails on demand: before the transaction
// (the database is down) or with an error of PostgreSQL after the function.
type countedRunner struct {
	db.TxRunner
	mu    sync.Mutex
	calls []int // times the function of each transaction ran
	down  func(call int) error
	after func(call int) error
}

func (r *countedRunner) InTenantTx(ctx context.Context, id uuid.UUID, fn func(context.Context, db.Tx) error) error {
	r.mu.Lock()
	call := len(r.calls)
	r.calls = append(r.calls, 0)
	r.mu.Unlock()
	if r.down != nil {
		if err := r.down(call); err != nil {
			return err
		}
	}
	return r.TxRunner.InTenantTx(ctx, id, func(ctx context.Context, tx db.Tx) error {
		r.mu.Lock()
		r.calls[call]++
		r.mu.Unlock()
		if err := fn(ctx, tx); err != nil {
			return err
		}
		if r.after != nil {
			return r.after(call)
		}
		return nil
	})
}

// T-005-B605 (005/plan §4.3, ADR-036, INV-8, INV-14): the database that goes down with the document already in the store leaves nothing
// behind, and the same request works when it is back. Neither that nor an error that PostgreSQL calls retryable runs a command twice by itself.
func TestSendQuote_TheDatabaseFailsAfterThePut(t *testing.T) {
	serialization := &pgconn.PgError{Code: "40001", Message: "could not serialize access"}
	for name, c := range map[string]struct {
		breakIt func(*countedRunner)
		calls   []int
	}{
		"down": {func(r *countedRunner) {
			r.down = func(call int) error {
				if call > 0 {
					return fmt.Errorf("%w: test", db.ErrUnavailable)
				}
				return nil
			}
		}, []int{1, 0}},
		// The function of the emission ended, so nobody knows by the error alone that nothing was confirmed: the third one is the reconciliation.
		"a serialization failure": {func(r *countedRunner) {
			r.after = func(call int) error {
				if call == 1 {
					return fmt.Errorf("%w: %w", quote.ErrCommitAnswerLost, serialization)
				}
				return nil
			}
		}, []int{1, 1, 1}},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			_, q := e.draftWithLines()
			in, before := e.emission(q.ID), e.everything()
			runner := &countedRunner{TxRunner: e.deps.Runner}
			c.breakIt(runner)
			if _, err := e.with(func(d *quote.Deps) { d.Runner = runner }).svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta); err == nil || errors.Is(err, quote.ErrOutcomeUnknown) {
				t.Fatalf("send = %v, want a failure that is known", err)
			}
			if !slices.Equal(runner.calls, c.calls) {
				t.Errorf("the functions of the transactions ran %v times, want %v", runner.calls, c.calls)
			}
			if e.everything() != before || len(e.storage.keys()) != 0 || e.storage.puts != 1 || e.storage.deletes != 1 {
				t.Errorf("%d puts, %d deletes, objects %v", e.storage.puts, e.storage.deletes, e.storage.keys())
			}
			if got, err := e.svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta); err != nil || got.Quote.Status != quote.StatusSent {
				t.Errorf("the same request = %+v, %v", got.Quote, err)
			}
		})
	}
}

// T-005-B605 (005/plan §9, §12.2, INV-8): an emission waits for a project that somebody else holds as long as the database lets it, and
// then it is the recoverable failure, with no object left behind. The same request works once the project is free.
func TestSendQuote_TheProjectIsHeldTooLong(t *testing.T) {
	e := newEnv(t)
	projectID, q := e.draftWithLines()
	in, before := e.emission(q.ID), e.everything()
	err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM app.projects WHERE id = $1 FOR NO KEY UPDATE`, projectID); err != nil {
			return err
		}
		started := time.Now()
		_, err := e.svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta)
		if took := time.Since(started); !errors.Is(err, db.ErrUnavailable) || errors.Is(err, quote.ErrOutcomeUnknown) || took < 4*time.Second || took > 15*time.Second {
			t.Errorf("send = %v after %s, want the unavailable of the database after five seconds", err, took)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if e.everything() != before || len(e.storage.keys()) != 0 {
		t.Errorf("it left %v", e.storage.keys())
	}
	if got, err := e.svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta); err != nil || got.Quote.Status != quote.StatusSent {
		t.Errorf("the same request = %+v, %v", got.Quote, err)
	}
}

// T-005-B605 (005/US-3.6, INV-5, INV-6, INV-8): of several requests that send the same draft at the same time, with their documents ready at once, one
// wins; the others are refused and each one deletes its own object.
func TestSendQuote_ConcurrentRequestsPublishOnce(t *testing.T) {
	const attempts = 5
	e := newEnv(t)
	_, q := e.draftWithLines()
	var ready sync.WaitGroup
	ready.Add(attempts)
	leaving := e.with(func(d *quote.Deps) {
		parts := slowParts{d.Company, d.Renderer, func(stage string) {
			if stage == "render" { // nobody goes on until every attempt read the draft
				ready.Done()
				ready.Wait()
			}
		}}
		d.Company, d.Renderer = parts, parts
	})
	var won, refused atomic.Int32
	var wg sync.WaitGroup
	for range attempts {
		in := e.emission(q.ID)
		wg.Go(func() {
			switch _, err := leaving.svc.Send(context.Background(), e.co.Operator, q.ID, in, e.meta); {
			case err == nil:
				won.Add(1)
			case errors.Is(err, quote.ErrInvalidState):
				refused.Add(1)
			default:
				t.Errorf("send = %v", err)
			}
		})
	}
	wg.Wait()
	if won.Load() != 1 || refused.Load() != attempts-1 {
		t.Errorf("%d won and %d were refused", won.Load(), refused.Load())
	}
	if keys := e.storage.keys(); len(keys) != 1 || keys[0] != e.text(`SELECT object_key FROM app.quote_documents`) || e.count("quote_documents") != 1 || e.count("quote_links") != 1 {
		t.Errorf("objects = %v, %d documents, %d links", keys, e.count("quote_documents"), e.count("quote_links"))
	}
}
