//go:build integration

package quote_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var errForcedRollback = errors.New("test: rollback instead of commit")

// barrierRunner stops the transaction of a command after all its writes and before its COMMIT, and hands it to hold: what hold
// returns decides the end (nil commits, an error rolls back). Only the transaction that wrote the receipt of request is stopped.
type barrierRunner struct {
	db.TxRunner
	request uuid.UUID
	hold    func(ctx context.Context, tx db.Tx, pid int32) error
	armed   atomic.Bool
}

func (r *barrierRunner) InTenantTx(ctx context.Context, id uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InTenantTx(ctx, id, func(ctx context.Context, tx db.Tx) error {
		if err := fn(ctx, tx); err != nil {
			return err
		}
		var wrote bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app.quote_commands WHERE request_id = $1)`, r.request).Scan(&wrote); err != nil {
			return err
		}
		if !wrote || !r.armed.CompareAndSwap(true, false) {
			return nil
		}
		var pid int32
		if err := tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
			return err
		}
		return r.hold(ctx, tx, pid)
	})
}

// monitor is a connection of its own, out of the pool the service uses, that watches the backends.
func monitor(t *testing.T) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(context.Background(), pgtest.AppURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	return conn
}

// waitBlockedBy waits until a backend is blocked by pid, the transaction in flight. It never sleeps a fixed time: it polls
// PostgreSQL, and a call that does not wait for the lock is reported by done.
func waitBlockedBy(t *testing.T, conn *pgx.Conn, pid int32, done <-chan struct{}) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return errors.New("the reconciliation answered before the transaction in flight ended: it does not wait for the project")
		case <-ticker.C:
			var blocked int
			if err := conn.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity WHERE $1 = ANY(pg_blocking_pids(pid))`, pid).Scan(&blocked); err != nil {
				return err
			}
			if blocked > 0 {
				return nil
			}
		case <-ctx.Done():
			return fmt.Errorf("no backend blocked by the transaction in flight: %w", ctx.Err())
		}
	}
}

type reconciled struct {
	res quote.Result
	err error
}

// T-005-B101 (005/plan §4.2, DD-2, INV-18; 007/INV-20): a reconciliation of a creation that starts while the transaction of the command
// is stopped after all its writes and before its COMMIT waits for the project, and answers only after that transaction ended:
//   - with a COMMIT, the original quote and receipt (and again once the project was archived since);
//   - with a ROLLBACK, the proved absence: no number and no row stay, and resending the same request creates exactly one quote;
//   - with the transaction held past five seconds, ErrOutcomeUnknown, and the request is kept: resending it after the COMMIT is the
//     replay of the same quote.
//
// The control: during the barrier, a lock on the new quote answers no rows at once, which is why the quote cannot be the row a
// reconciliation waits for.
func TestReconcileCreate_WaitsForTheProject(t *testing.T) {
	for _, variant := range []string{"commit", "rollback", "held past the timeout"} {
		t.Run(variant, func(t *testing.T) {
			var runner *barrierRunner
			e := newEnv(t, func(d *quote.Deps) {
				runner = &barrierRunner{TxRunner: d.Runner}
				d.Runner = runner
			})
			p := e.project("Casa", "ARS")
			e.create(e.input(p.ID, "Inicial"))
			in := e.input(p.ID, "Propuesta")
			runner.request = in.RequestID
			watch := monitor(t)
			outcome := make(chan reconciled, 1)
			done := make(chan struct{})
			controlRows := -1
			var controlTook time.Duration
			runner.hold = func(ctx context.Context, tx db.Tx, pid int32) error {
				var quoteID uuid.UUID
				if err := tx.QueryRow(ctx, `SELECT id FROM app.quotes WHERE title = 'Propuesta'`).Scan(&quoteID); err != nil {
					return err
				}
				go func() {
					res, err := e.svc.ReconcileCreate(context.Background(), e.co.Operator, in)
					outcome <- reconciled{res, err}
					close(done)
				}()
				if err := waitBlockedBy(t, watch, pid, done); err != nil {
					return err
				}
				// The control: the new quote is not visible to another transaction, so locking it waits for nothing.
				started := time.Now()
				err := testRunner(t).InTenantTx(ctx, e.co.ID, func(ctx context.Context, other db.Tx) error {
					rows, err := other.Query(ctx, `SELECT id FROM app.quotes WHERE id = $1 FOR NO KEY UPDATE`, quoteID)
					if err != nil {
						return err
					}
					defer rows.Close()
					controlRows = 0
					for rows.Next() {
						controlRows++
					}
					return rows.Err()
				})
				controlTook = time.Since(started)
				if err != nil {
					return err
				}
				switch variant {
				case "rollback":
					return errForcedRollback
				case "held past the timeout":
					<-done // the reconciliation gave up while this transaction still holds the project
				}
				return nil
			}
			runner.armed.Store(true)
			created, err := e.svc.Create(context.Background(), e.co.Operator, in, e.meta)
			got := <-outcome
			if controlRows != 0 || controlTook > 3*time.Second {
				t.Fatalf("control: locking the new quote returned %d rows in %v, want none at once", controlRows, controlTook)
			}
			switch variant {
			case "commit":
				if err != nil {
					t.Fatalf("the command = %v", err)
				}
				if got.err != nil || got.res.Quote.ID != created.Quote.ID || got.res.Receipt != created.Receipt {
					t.Fatalf("reconciliation = %+v, %v; want the committed quote %v", got.res, got.err, created.Quote.ID)
				}
				e.archive(p.ID)
				late, err := e.svc.ReconcileCreate(context.Background(), e.co.Operator, in)
				if err != nil || late.Quote.ID != created.Quote.ID {
					t.Fatalf("reconciliation after the archive = %+v, %v", late, err)
				}
				if !strings.Contains(e.logs.String(), "outcome=committed") {
					t.Fatalf("no committed outcome in the log: %s", e.logs.String())
				}
			case "rollback":
				if !errors.Is(err, errForcedRollback) {
					t.Fatalf("the command = %v, want the rollback", err)
				}
				if !errors.Is(got.err, quote.ErrCommitAnswerLost) || errors.Is(got.err, quote.ErrOutcomeUnknown) {
					t.Fatalf("reconciliation = %v, want the proved absence (the commit error, not unknown)", got.err)
				}
				if e.count("quotes") != 1 || e.count("quote_commands") != 1 || e.lastNumber() != 1 {
					t.Fatalf("a rolled back command left rows: quotes %d receipts %d counter %d", e.count("quotes"), e.count("quote_commands"), e.lastNumber())
				}
				resent := e.create(in)
				again := e.create(in)
				if resent.Quote.Number != 2 || again.Quote.ID != resent.Quote.ID || e.count("quotes") != 2 {
					t.Fatalf("the resend = %+v and %+v, want one quote with number 2", resent.Quote, again.Quote)
				}
				if !strings.Contains(e.logs.String(), "outcome=rolled_back") {
					t.Fatalf("no rolled back outcome in the log: %s", e.logs.String())
				}
			case "held past the timeout":
				if err != nil {
					t.Fatalf("the command = %v", err)
				}
				if !errors.Is(got.err, quote.ErrOutcomeUnknown) {
					t.Fatalf("reconciliation = %v, want ErrOutcomeUnknown", got.err)
				}
				// The request was kept: once the command committed, the same request is its replay.
				replay := e.create(in)
				if replay.Quote.ID != created.Quote.ID || e.count("quotes") != 2 {
					t.Fatalf("resend after the unknown outcome = %+v", replay.Quote)
				}
				if !strings.Contains(e.logs.String(), "outcome=unknown") {
					t.Fatalf("no unknown outcome in the log: %s", e.logs.String())
				}
			}
		})
	}
}

// commitFault says how the transaction that was armed ends: the function of the service ran to its end and then the answer of
// COMMIT was lost.
type commitFault string

const (
	commitConfirmed  commitFault = "confirmed"   // the commit happened and the service gets an error
	commitRolledBack commitFault = "rolled_back" // the transaction rolled back and the service gets an error
	commitUnknown    commitFault = "unknown"     // the service gets an error and cannot read the database afterwards
)

// uncertainRunner breaks the commit of the transaction that writes the receipt of request; the reconciliation after it reads
// normally, except for commitUnknown, where the database cannot be read.
type uncertainRunner struct {
	db.TxRunner
	request uuid.UUID
	fault   commitFault
	broken  atomic.Bool
}

func (r *uncertainRunner) InTenantTx(ctx context.Context, id uuid.UUID, fn func(context.Context, db.Tx) error) error {
	if r.broken.Load() && r.fault == commitUnknown {
		return fmt.Errorf("%w: the database is down", db.ErrUnavailable)
	}
	wrote := false
	err := r.TxRunner.InTenantTx(ctx, id, func(ctx context.Context, tx db.Tx) error {
		if err := fn(ctx, tx); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app.quote_commands WHERE request_id = $1)`, r.request).Scan(&wrote); err != nil {
			return err
		}
		if wrote && !r.broken.Load() && r.fault == commitRolledBack {
			return errForcedRollback
		}
		return nil
	})
	if !wrote || r.broken.Load() {
		return err
	}
	r.broken.Store(true)
	if err != nil && !errors.Is(err, errForcedRollback) {
		return err
	}
	return fmt.Errorf("%w: %w", db.ErrUnavailable, quote.ErrCommitAnswerLost)
}

// T-005-B101 (005/Q6, INV-18): a COMMIT whose answer was lost is resolved by Create itself through the reconciliation: a confirmed
// commit is answered with its quote; a proved rollback returns the error of the commit and the same request creates exactly one
// quote afterwards; an outcome that cannot be read is ErrOutcomeUnknown and the request is kept for its replay.
func TestCreateQuote_UncertainCommit(t *testing.T) {
	for _, fault := range []commitFault{commitConfirmed, commitRolledBack, commitUnknown} {
		t.Run(string(fault), func(t *testing.T) {
			var runner *uncertainRunner
			e := newEnv(t, func(d *quote.Deps) {
				runner = &uncertainRunner{TxRunner: d.Runner, fault: fault}
				d.Runner = runner
			})
			p := e.project("Casa", "ARS")
			in := e.input(p.ID, "Propuesta")
			runner.request = in.RequestID
			got, err := e.svc.Create(context.Background(), e.co.Operator, in, e.meta)
			switch fault {
			case commitConfirmed:
				if err != nil || got.Quote.Number != 1 || got.Receipt.RequestID != in.RequestID {
					t.Fatalf("confirmed commit = %+v, %v", got, err)
				}
			case commitRolledBack:
				if !errors.Is(err, db.ErrUnavailable) || errors.Is(err, quote.ErrOutcomeUnknown) {
					t.Fatalf("proved rollback = %v, want the error of the commit", err)
				}
				if e.count("quotes") != 0 || e.lastNumber() != 0 {
					t.Fatalf("rolled back rows: %d quotes, counter %d", e.count("quotes"), e.lastNumber())
				}
			case commitUnknown:
				if !errors.Is(err, quote.ErrOutcomeUnknown) {
					t.Fatalf("unknown outcome = %v, want ErrOutcomeUnknown", err)
				}
			}
			runner.fault = "" // the database is back
			resent := e.with(func(d *quote.Deps) { d.Runner = testRunner(t) }).create(in)
			if resent.Quote.Number != 1 || e.count("quotes") != 1 || e.count("quote_commands") != 1 {
				t.Fatalf("the resend = %+v with %d quotes, want the one quote", resent.Quote, e.count("quotes"))
			}
		})
	}
}

// T-005-B101 (005/plan §4.2, INV-18): the command writes nothing before it holds the project. With the project locked by another
// transaction, the creation that waits for it holds no lock of a write on any table of the application: the counter is only locked
// FOR NO KEY UPDATE, and the quote, the receipt and the audit come after.
func TestCreateQuote_NothingIsWrittenBeforeTheProjectLock(t *testing.T) {
	e := newEnv(t)
	p := e.project("Casa", "ARS")
	e.create(e.input(p.ID, "Inicial"))
	watch := monitor(t)
	done := make(chan struct{})
	var createErr error
	var writeLocks []string
	release := errors.New("test: release the project")
	err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT id FROM app.projects WHERE id = $1 FOR NO KEY UPDATE`, p.ID); err != nil {
			return err
		}
		var pid int32
		if err := tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
			return err
		}
		go func() {
			_, createErr = e.svc.Create(context.Background(), e.co.Operator, e.input(p.ID, "Propuesta"), e.meta)
			close(done)
		}()
		if err := waitBlockedBy(t, watch, pid, done); err != nil {
			return err
		}
		rows, err := watch.Query(ctx, `SELECT c.relname || ':' || l.mode FROM pg_locks l
			JOIN pg_class c ON c.oid = l.relation JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE n.nspname = 'app' AND l.locktype = 'relation' AND l.pid = ANY(SELECT pid FROM pg_stat_activity WHERE $1 = ANY(pg_blocking_pids(pid)))
			  AND l.mode IN ('RowExclusiveLock', 'ShareRowExclusiveLock', 'ExclusiveLock', 'AccessExclusiveLock')`, pid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var lock string
			if err := rows.Scan(&lock); err != nil {
				return err
			}
			writeLocks = append(writeLocks, lock)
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
	if len(writeLocks) != 0 {
		t.Fatalf("locks of a write held while waiting for the project: %v", writeLocks)
	}
	if createErr != nil || e.count("quotes") != 2 {
		t.Fatalf("the creation after the release = %v, %d quotes", createErr, e.count("quotes"))
	}
}
