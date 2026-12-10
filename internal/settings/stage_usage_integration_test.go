//go:build integration

package settings_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"

	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
)

// stageUsageSpy is the guard of the projects as settings consumes it: the test says which stages are in use and sees how and
// when it is asked. It runs in the transaction of the caller, so a test can also ask the database from it.
type stageUsageSpy struct {
	mu     sync.Mutex
	inUse  map[uuid.UUID]bool
	err    error
	asked  []uuid.UUID
	locked func(ctx context.Context, tx db.Tx) bool
	sawLck []bool
}

func (s *stageUsageSpy) HasCurrentProjects(ctx context.Context, tx db.Tx, _ uuid.UUID, stageID uuid.UUID) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.asked = append(s.asked, stageID)
	if s.locked != nil {
		s.sawLck = append(s.sawLck, s.locked(ctx, tx))
	}
	return s.inUse[stageID], s.err
}

func (e *stagesEnv) withUsage(usage settings.StageUsage) *settings.Service {
	e.t.Helper()
	return settings.NewService(testRunner(e.t), audit.NewRecorder(), usage, e.clk, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

// T-004-B203 (004/US-1.7, DD-3, EXIST-3, INV-4): a stage in use is not retired and does not change type: ErrStageInUse, with the
// pipeline and the audit exactly as they were.
func TestStageInUseIsNotRetiredNorRetyped(t *testing.T) {
	e := newStagesEnv(t)
	inUse := e.id("En curso")
	spy := &stageUsageSpy{inUse: map[uuid.UUID]bool{inUse: true}}
	svc := e.withUsage(spy)
	ctx := context.Background()
	before := e.summary()
	if err := svc.DeleteStage(ctx, e.co.Admin, inUse, e.meta); !errors.Is(err, settings.ErrStageInUse) {
		t.Fatalf("DeleteStage: %v, want ErrStageInUse", err)
	}
	won := settings.StageType("won")
	if _, err := svc.UpdateStage(ctx, e.co.Admin, inUse, settings.StageChanges{Type: &won}, e.meta); !errors.Is(err, settings.ErrStageInUse) {
		t.Fatalf("UpdateStage type: %v, want ErrStageInUse", err)
	}
	if got := e.summary(); len(got) != len(before) || got[2] != before[2] {
		t.Fatalf("pipeline = %v, want %v", got, before)
	}
	if err := svc.DeleteStage(ctx, e.co.Admin, e.id("Aprobado"), e.meta); err != nil {
		t.Fatalf("a stage nobody uses: %v", err)
	}
}

// T-004-B203 (004/US-1.7, DD-3): renaming, recoloring, the same type and reordering do not consult the projects at all.
func TestStageEditsThatKeepProjectsWhereTheyAreDoNotAskTheGuard(t *testing.T) {
	e := newStagesEnv(t)
	inUse := e.id("En curso")
	spy := &stageUsageSpy{inUse: map[uuid.UUID]bool{inUse: true}}
	svc := e.withUsage(spy)
	ctx := context.Background()
	same := settings.StageType("open")
	if _, err := svc.UpdateStage(ctx, e.co.Admin, inUse, settings.StageChanges{Name: ptr("En obra"), Color: ptr(settings.Color("red")), Type: &same}, e.meta); err != nil {
		t.Fatalf("rename, recolor, same type: %v", err)
	}
	if _, err := svc.MoveStage(ctx, e.co.Admin, inUse, 1, e.meta); err != nil {
		t.Fatalf("reorder: %v", err)
	}
	if _, err := svc.CreateStage(ctx, e.co.Admin, settings.NewStage{Name: "Nueva", Type: "open", Color: "blue"}, e.meta); err != nil {
		t.Fatalf("create: %v", err)
	}
	if len(spy.asked) != 0 {
		t.Fatalf("the guard was asked about %v: only retiring or retyping a stage depends on projects", spy.asked)
	}
}

// T-004-B203 (EXIST-3, DD-4): the guard is asked once, about the stage, inside the lock of the pipeline, so what it sees cannot
// be changed by a project that waits behind that lock.
func TestStageGuardIsAskedUnderThePipelineLock(t *testing.T) {
	e := newStagesEnv(t)
	target := e.id("En curso")
	spy := &stageUsageSpy{locked: func(ctx context.Context, tx db.Tx) bool {
		// Another transaction cannot take the row now: SKIP LOCKED returns nothing if this one holds it.
		var free int
		err := testRunner(e.t).InTenantTx(ctx, e.co.ID, func(ctx context.Context, other db.Tx) error {
			return other.QueryRow(ctx, `SELECT count(*) FROM (SELECT 1 FROM app.tenant_settings WHERE tenant_id = $1 FOR NO KEY UPDATE SKIP LOCKED) s`, e.co.ID).Scan(&free)
		})
		return err == nil && free == 0
	}}
	if err := e.withUsage(spy).DeleteStage(context.Background(), e.co.Admin, target, e.meta); err != nil {
		t.Fatalf("DeleteStage: %v", err)
	}
	if len(spy.asked) != 1 || spy.asked[0] != target || len(spy.sawLck) != 1 || !spy.sawLck[0] {
		t.Fatalf("asked %v, lock held while asking %v", spy.asked, spy.sawLck)
	}
}

// T-004-B203 (EXIST-3, INV-8): a guard that fails is not "not in use": the deletion fails with its error and nothing is written.
func TestStageGuardFailureChangesNothing(t *testing.T) {
	e := newStagesEnv(t)
	boom := errors.New("projects unreadable")
	svc := e.withUsage(&stageUsageSpy{err: boom})
	before := e.summary()
	if err := svc.DeleteStage(context.Background(), e.co.Admin, e.id("En curso"), e.meta); !errors.Is(err, boom) {
		t.Fatalf("DeleteStage: %v, want the guard's error", err)
	}
	if got := e.summary(); len(got) != len(before) {
		t.Fatalf("pipeline = %v", got)
	}
}
