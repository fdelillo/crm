//go:build integration

package project_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// holdRowLock takes the row lock lockSQL asks for in a transaction of its own, starts the calls, waits until PostgreSQL reports
// every one of them blocked behind that transaction, and then releases it. So the calls really overlap with the lock, with
// no sleeps: a call that never asks for the lock returns before the release and the wait fails. It returns the error of each
// call, in order, once all of them finished.
func holdRowLock(t *testing.T, tenantID uuid.UUID, lockSQL string, lockArgs []any, calls ...func(context.Context) error) []error {
	t.Helper()
	if maxConns := pgtest.AppPool(t).Config().MaxConns; len(calls)+1 > int(maxConns) {
		t.Fatalf("app pool has %d connections: not enough for the holder plus %d calls", maxConns, len(calls))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	// A separate connection watches the backends: it must not use the pool the calls compete for.
	monitor, err := pgx.Connect(ctx, pgtest.AppURL(t))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		closeCtx, closeCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer closeCancel()
		_ = monitor.Close(closeCtx)
	}()

	type outcome struct {
		index int
		err   error
	}
	done := make(chan outcome, len(calls))
	errs := make([]error, len(calls))
	returned := 0
	release := errors.New("test: release the lock")
	err = testRunner(t).InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, lockSQL, lockArgs...); err != nil {
			return err
		}
		var pid int32
		if err := tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
			return err
		}
		for i, call := range calls {
			go func() { done <- outcome{i, call(ctx)} }()
		}
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case o := <-done:
				errs[o.index] = o.err
				returned++
				return errors.New("a call returned before the lock was released: it does not wait for the lock")
			case <-ticker.C:
				var blocked int
				if err := monitor.QueryRow(ctx, `WITH RECURSIVE waiting(pid) AS (
						SELECT pid FROM pg_stat_activity WHERE $1 = ANY(pg_blocking_pids(pid))
						UNION SELECT a.pid FROM pg_stat_activity a JOIN waiting w ON w.pid = ANY(pg_blocking_pids(a.pid))
					) SELECT count(*) FROM waiting`, pid).Scan(&blocked); err != nil {
					return err
				}
				if blocked == len(calls) {
					return release
				}
			case <-ctx.Done():
				return fmt.Errorf("waiting for %d blocked backends: %w", len(calls), ctx.Err())
			}
		}
	})
	for ; returned < len(calls); returned++ {
		select {
		case o := <-done:
			errs[o.index] = o.err
		case <-time.After(10 * time.Second):
			t.Fatal("a call never returned")
		}
	}
	if !errors.Is(err, release) {
		t.Fatal(err)
	}
	return errs
}
