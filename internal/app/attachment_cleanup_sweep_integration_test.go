//go:build integration

package app_test

import (
	"context"
	"encoding/json"
	"math"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/config"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
)

// T-004-B610 (case 2; ADR-037 §1): the dispatcher of crm serve gets the cleanup sweep of retired attachments with the tasks it already
// had, and a composition that leaves out the project service or the directory of companies does not start.
func TestPeriodicTasksIncludeTheAttachmentCleanupSweep(t *testing.T) {
	f := e2e.New(t, pgtest.AppPool(t))
	tasks := app.PeriodicTasks(f.Runner, f.Clock, f.Logger, f.Projects, f.Quotes, f.Companies)
	var names []string
	var every time.Duration
	for _, task := range tasks {
		names = append(names, task.Name())
		if task.Name() == "attachment_cleanup_sweep" {
			every = task.Every()
		}
	}
	if want := []string{"identity_cleanup", "outbox_stats", "tenant_role_inventory", "attachment_cleanup_sweep", "quote_link_key_check"}; !slices.Equal(names, want) {
		t.Fatalf("tasks = %v, want %v", names, want)
	}
	if every != time.Hour {
		t.Fatalf("the sweep runs every %s, want 1h", every)
	}
	for name, build := range map[string]func(){
		"no project service": func() { app.PeriodicTasks(f.Runner, f.Clock, f.Logger, nil, f.Quotes, f.Companies) },
		"no quote service":   func() { app.PeriodicTasks(f.Runner, f.Clock, f.Logger, f.Projects, nil, f.Companies) },
		"no directory":       func() { app.PeriodicTasks(f.Runner, f.Clock, f.Logger, f.Projects, f.Quotes, nil) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: the tasks were built", name)
				}
			}()
			build()
		}()
	}
}

// onlyCompanies is the real directory of companies restricted to the ones of a test, because the database is shared by every test.
type onlyCompanies struct {
	project.CompanyDirectory
	keep []uuid.UUID
}

func (o onlyCompanies) CompanyIDs(ctx context.Context) ([]uuid.UUID, error) {
	all, err := o.CompanyDirectory.CompanyIDs(ctx)
	if err != nil {
		return nil, err
	}
	var out []uuid.UUID
	for _, id := range all {
		if slices.Contains(o.keep, id) {
			out = append(out, id)
		}
	}
	return out, nil
}

// T-004-B610 (case 3; ADR-037 §8): the gauges of the sweep are -1 before its first pass, count what is left after the cleanup of each
// company, make the age grow between passes with no new pass, and read memory only.
func TestAttachmentCleanupGaugesAreSampledByTheSweep(t *testing.T) {
	ctx := context.Background()
	f := e2e.New(t, pgtest.AppPool(t))
	clock := &sampleClock{time.Now().UTC().Truncate(time.Second)}
	svc := project.NewService(project.Deps{Runner: f.Runner, Audit: audit.NewRecorder(), Clock: clock, Logger: f.Logger, Pipeline: f.Settings,
		Customers: f.Parties, Locations: f.Companies, Finance: project.UnavailableFinance{}, Costs: project.UnavailableCosts{},
		Links: project.NoCommercialLinks{}, Storage: f.Storage})
	sweep := svc.AttachmentCleanupSweep(onlyCompanies{f.Companies, []uuid.UUID{f.A.ID, f.B.ID}})
	scrape := func() (pending, oldest float64) {
		t.Helper()
		rec := httptest.NewRecorder()
		app.NewMetricsServer(config.Config{}).Handler.ServeHTTP(rec, httptest.NewRequest("GET", "/debug/vars", nil))
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw["attachment_cleanup_pending"], &pending); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw["attachment_cleanup_oldest_pending_seconds"], &oldest); err != nil {
			t.Fatal(err)
		}
		return pending, oldest
	}
	expect := func(step string, wantPending, wantOldest float64) {
		t.Helper()
		if pending, oldest := scrape(); pending != wantPending || math.Abs(oldest-wantOldest) > 0.001 {
			t.Fatalf("%s: pending=%v oldest=%v, want %v and %v", step, pending, oldest, wantPending, wantOldest)
		}
	}
	expect("before the first pass", -1, -1)

	customer := createPartyAs(t, f, f.A, "Cliente propio", "11 4567-8901")
	own := createProjectAs(t, f, f.A, customer.ID, "Casa propia")
	old, recent := uploadPDFAs(t, f, f.A, own.ID), uploadPDFAs(t, f, f.A, own.ID)
	retire := func(id uuid.UUID, at time.Time) {
		t.Helper()
		err := f.Runner.InTenantTx(ctx, f.A.ID, func(ctx context.Context, tx db.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE app.project_attachments SET removed_at = $2, removed_by_user_id = $3 WHERE id = $1`, id, at, f.A.Users["admin"].ID)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	retire(old, clock.now.Add(-20*time.Minute))
	retire(recent, clock.now.Add(-5*time.Minute))

	if err := sweep.Run(ctx); err != nil {
		t.Fatal(err)
	}
	expect("after the pass: the one within the grace is left", 1, 300)
	clock.now = clock.now.Add(10 * time.Minute)
	expect("ten minutes later, with no new pass", 1, 900)
	clock.now = clock.now.Add(10 * time.Minute)
	if err := sweep.Run(ctx); err != nil {
		t.Fatal(err)
	}
	expect("after the second pass", 0, 0)
}
