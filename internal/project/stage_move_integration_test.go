//go:build integration

package project_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
)

func warningsOf(r project.Result) []project.WarningCode { return r.Warnings }

// T-004-B201 (US-1.3, FR-002, DD-3, INV-6): a move changes the stage and the revision once and leaves the event with the
// origin and the destination as they are named now, the author and the instant, and one audit with only the two ids.
func TestMoveStageRecordsTheEvent(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	target := e.stageID("En curso")
	e.advance()
	got := e.mustMove(p.ID, 1, target)
	if got.Project.Stage.ID != target || got.Project.Stage.Name != "En curso" || got.Project.Revision != 2 || got.Project.Closed || len(got.Warnings) != 0 ||
		!got.Project.UpdatedAt.Equal(e.clk.Now()) {
		t.Fatalf("project = %+v warnings %v", got.Project, got.Warnings)
	}
	page, err := e.svc.StageHistory(context.Background(), e.co.Admin, p.ID, project.Paging{Limit: 20})
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("history = %+v, %v", page, err)
	}
	moved := page.Items[0]
	if moved.From == nil || moved.From.Name != "Presupuesto" || moved.From.Type != "open" || moved.To.ID != target || moved.To.Name != "En curso" ||
		moved.Author.ID != e.co.Admin.UserID || page.Items[1].From != nil {
		t.Fatalf("event = %+v", moved)
	}
	var data string
	if err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT data::text FROM app.audit_log WHERE action = 'project.stage_changed'`).Scan(&data)
	}); err != nil || len(data) == 0 {
		t.Fatalf("audit: %q, %v", data, err)
	}
	for _, leak := range []string{"En curso", "Presupuesto", "Casa"} {
		if strings.Contains(data, leak) {
			t.Errorf("audit data %s carries %q", data, leak)
		}
	}
}

// T-004-B201 (US-1.3, DD-7): the list and its filters see the project in its new stage and not in the old one.
func TestMoveStageUpdatesTheListFilters(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	from, to := p.Stage.ID, e.stageID("Aprobado")
	e.mustMove(p.ID, 1, to)
	for id, want := range map[uuid.UUID][]int64{from: {}, to: {p.Number}} {
		page, err := e.svc.List(context.Background(), e.co.Admin, project.ListFilter{StageID: &id})
		if err != nil || !equalInts(numbersOf(page), want) {
			t.Errorf("stage %s lists %v, %v, want %v", id, numbersOf(page), err, want)
		}
	}
}

// T-004-B201 (US-1.3, INV-6, BR-09): the stage it already is in is a 200 with nothing written.
func TestMoveToTheCurrentStageIsANoOp(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	e.advance()
	before, events := e.auditActions(), e.count("project_stage_changes")
	got := e.mustMove(p.ID, 1, p.Stage.ID)
	if got.Project.Revision != 1 || !got.Project.UpdatedAt.Equal(p.UpdatedAt) || len(got.Warnings) != 0 || e.count("project_stage_changes") != events || len(e.auditActions()) != len(before) {
		t.Fatalf("revision %d, %d events, %d audits: a move to the same stage writes nothing", got.Project.Revision, e.count("project_stage_changes"), len(e.auditActions()))
	}
	// A closed project asked for its own closing stage is a no-op as well, and carries no warning of a closing that did not happen.
	won := e.mustMove(p.ID, 1, e.stageID("Finalizado"))
	if again := e.mustMove(p.ID, 2, won.Project.Stage.ID); again.Project.Revision != 2 || len(again.Warnings) != 0 {
		t.Fatalf("again = %+v", again)
	}
}

// T-004-B201 (US-1.3, FR-013, INV-7): what a move may be refused for, each with its own error and nothing written.
func TestMoveStageRefusals(t *testing.T) {
	e := newEnv(t)
	other := e.sibling()
	p, _ := e.base("Casa")
	archivedProject, _ := e.base("Archivado")
	e.exec(`UPDATE app.projects SET archived_at = now() WHERE id = $1`, archivedProject.ID)
	retired := e.stageID("En curso")
	if err := e.settings.DeleteStage(context.Background(), e.co.Admin, retired, settings.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	foreignStage := other.stageID("Presupuesto")
	for _, tc := range []struct {
		name     string
		id       uuid.UUID
		revision int64
		stage    uuid.UUID
		want     error
	}{
		{"old revision", p.ID, 7, e.stageID("Aprobado"), project.ErrInvalidState},
		{"retired stage", p.ID, 1, retired, project.ErrInvalidState},
		{"stage of another company", p.ID, 1, foreignStage, project.ErrNotFound},
		{"unknown stage", p.ID, 1, uuid.New(), project.ErrNotFound},
		{"archived project", archivedProject.ID, 1, e.stageID("Aprobado"), project.ErrInvalidState},
		{"project of another company", other.mustCreateProject().ID, 1, e.stageID("Aprobado"), project.ErrNotFound},
		{"unknown project", uuid.New(), 1, e.stageID("Aprobado"), project.ErrNotFound},
	} {
		if _, err := e.move(tc.id, tc.revision, tc.stage); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, err, tc.want)
		}
	}
	// Each project of the company has its creation event and nothing else: a refused move leaves no ghost.
	if read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID); read.Revision != 1 || read.Stage.ID != p.Stage.ID || e.count("project_stage_changes") != 2 {
		t.Fatalf("project = %+v, %d events: a refused move wrote something", read, e.count("project_stage_changes"))
	}
	if _, err := e.svc.MoveStage(context.Background(), e.co.Admin, p.ID, 1, e.stageID("Aprobado"), e.meta); err != nil {
		t.Fatalf("a valid move after the refusals: %v", err)
	}
}

func (e *env) mustCreateProject() project.Project {
	e.t.Helper()
	p, _ := e.base("De otra empresa")
	return p
}

// T-004-B201 (US-1.3, FR-007, DD-3): closing is moving to a closed stage and it is not stored: the sheet says closed and not
// overdue, and a date in the past on an open project is overdue only while it stays open.
func TestMoveStageDerivesClosedAndOverdue(t *testing.T) {
	e := newEnv(t)
	in := e.input(e.customer("Cliente").ID, "Atrasada")
	in.EstimatedDeliveryDate = ptr("2026-05-03")
	p := e.create(in)
	if !p.DeliveryOverdue || p.Closed {
		t.Fatalf("before closing: %+v", p)
	}
	closed := e.mustMove(p.ID, 1, e.stageID("Perdido")).Project
	if !closed.Closed || closed.DeliveryOverdue || closed.Stage.Type != "lost" {
		t.Fatalf("closed = %+v", closed)
	}
	reopened := e.mustMove(p.ID, 2, e.stageID("Presupuesto")).Project
	if reopened.Closed || !reopened.DeliveryOverdue || reopened.Revision != 3 {
		t.Fatalf("reopened = %+v", reopened)
	}
	// Won to lost corrects the closing.
	e.mustMove(p.ID, 3, e.stageID("Finalizado"))
	if corrected := e.mustMove(p.ID, 4, e.stageID("Perdido")).Project; corrected.Stage.Type != "lost" || corrected.Revision != 5 {
		t.Fatalf("corrected = %+v", corrected)
	}
}

// T-004-B201 (US-1.3, spec "cerrar sin finanzas"): with no financial provider a closing says so; opening or moving between
// open stages says nothing. FR-004: the warning is about what could not be checked, never an amount.
func TestMoveStageWarnsWhenTheBalanceCannotBeChecked(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	if got := e.mustMove(p.ID, 1, e.stageID("Aprobado")); len(got.Warnings) != 0 {
		t.Fatalf("between open stages: %v", got.Warnings)
	}
	got := e.mustMove(p.ID, 2, e.stageID("Finalizado"))
	if w := warningsOf(got); len(w) != 1 || w[0] != project.WarningFinancialUnavailable {
		t.Fatalf("closing: %v, want financial_unavailable", w)
	}
	if got := e.mustMove(p.ID, 3, e.stageID("Perdido")); len(got.Warnings) != 1 || got.Warnings[0] != project.WarningFinancialUnavailable {
		t.Fatalf("closing as lost: %v", got.Warnings)
	}
	if got := e.mustMove(p.ID, 4, e.stageID("Presupuesto")); len(got.Warnings) != 0 {
		t.Fatalf("reopening: %v", got.Warnings)
	}
}

// T-004-B201 (US-1.3, spec "cerrar won/lost con monto/deuda conocidos", FR-004): with a ledger, a closing with a positive balance
// warns and still closes; with zero or a balance in favor it does not warn. The ledger is read, never changed.
func TestMoveStageWarnsOfAPendingBalance(t *testing.T) {
	for _, tc := range []struct {
		name    string
		balance int64
		want    []project.WarningCode
	}{
		{"debt", 15000, []project.WarningCode{project.WarningPendingBalance}},
		{"settled", 0, nil},
		{"balance in favor", -500, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			finance := &fakeFinance{balance: tc.balance}
			e := newEnv(t).withDeps(func(d *project.Deps) { d.Finance = finance; d.Links = &fakeLinks{} })
			p, _ := e.base("Casa")
			if got := e.mustMove(p.ID, 1, e.stageID("Aprobado")); len(got.Warnings) != 0 || finance.calls.Load() != 0 {
				t.Fatalf("between open stages: %v, %d reads of the ledger", got.Warnings, finance.calls.Load())
			}
			got := e.mustMove(p.ID, 2, e.stageID("Finalizado"))
			if len(got.Warnings) != len(tc.want) || (len(tc.want) == 1 && got.Warnings[0] != tc.want[0]) {
				t.Fatalf("warnings = %v, want %v", got.Warnings, tc.want)
			}
			if !got.Project.Closed || got.Project.Revision != 3 || finance.calls.Load() != 1 {
				t.Fatalf("project = %+v after %d reads of the ledger", got.Project, finance.calls.Load())
			}
		})
	}
}

// T-004-B201 (INV-8): a ledger that is installed and fails is not "unavailable" and not zero: the move is refused whole.
func TestMoveStageWithAFailingLedgerChangesNothing(t *testing.T) {
	boom := errors.New("ledger down")
	e := newEnv(t).withDeps(func(d *project.Deps) { d.Finance = &fakeFinance{err: boom}; d.Links = &fakeLinks{} })
	p, _ := e.base("Casa")
	events, audits := e.count("project_stage_changes"), len(e.auditActions())
	if _, err := e.move(p.ID, 1, e.stageID("Finalizado")); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want the ledger's error", err)
	}
	if read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID); read.Revision != 1 || read.Stage.ID != p.Stage.ID || e.count("project_stage_changes") != events || len(e.auditActions()) != audits {
		t.Fatalf("project = %+v: nothing may be saved", read)
	}
}

// T-004-B201 (BR-04, INV-3, FR-007): reopening needs a customer that can still be given work; closing, and moving between
// open stages, do not.
func TestReopenRequiresAnActiveCustomer(t *testing.T) {
	e := newEnv(t)
	p, cust := e.base("Casa")
	closed := e.mustMove(p.ID, 1, e.stageID("Finalizado")).Project
	if _, err := e.parties.Archive(context.Background(), e.co.Admin, cust.ID, e.partyMet); err != nil {
		t.Fatal(err)
	}
	if _, err := e.move(p.ID, closed.Revision, e.stageID("Presupuesto")); !errors.Is(err, project.ErrInvalidState) {
		t.Fatalf("reopen with an archived customer: %v, want ErrInvalidState", err)
	}
	// Correcting the closing does not reopen, so it is allowed.
	lost := e.mustMove(p.ID, closed.Revision, e.stageID("Perdido")).Project
	if lost.Stage.Type != "lost" {
		t.Fatalf("lost = %+v", lost)
	}
	if read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID); read.Revision != 3 {
		t.Fatalf("revision = %d", read.Revision)
	}
	// An open project of an archived customer still moves between open stages.
	open, c2 := e.base("Otra")
	if _, err := e.parties.Archive(context.Background(), e.co.Admin, c2.ID, e.partyMet); err != nil {
		t.Fatal(err)
	}
	if got := e.mustMove(open.ID, 1, e.stageID("En curso")); got.Project.Stage.Name != "En curso" {
		t.Fatalf("open project of an archived customer: %+v", got.Project)
	}
}

// T-004-B201 (BR-04): a customer whose role was retired cannot take a reopened project either.
func TestReopenRequiresTheCustomerRole(t *testing.T) {
	e := newEnv(t)
	cust := e.customer("Doble rol", party.RoleCustomer, party.RoleSupplier)
	in := e.input(cust.ID, "Casa")
	p := e.create(in)
	closed := e.mustMove(p.ID, 1, e.stageID("Finalizado")).Project
	e.exec(`UPDATE app.party_roles SET removed_at = now() WHERE party_id = $1 AND role = 'customer'`, cust.ID)
	if _, err := e.move(p.ID, closed.Revision, e.stageID("Presupuesto")); !errors.Is(err, project.ErrInvalidState) {
		t.Fatalf("reopen with a retired customer role: %v, want ErrInvalidState", err)
	}
}

// T-004-B201 (INV-4, DD-3): renaming, recoloring or reordering a stage never moves a project and never rewrites what the
// history says about it.
func TestStageHistoryKeepsTheNamesOfTheMoment(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	approved := e.stageID("Aprobado")
	e.mustMove(p.ID, 1, approved)
	if _, err := e.settings.UpdateStage(context.Background(), e.co.Admin, approved, settings.StageChanges{Name: ptr("Aprobado por el cliente")}, settings.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	page, err := e.svc.StageHistory(context.Background(), e.co.Admin, p.ID, project.Paging{Limit: 20})
	if err != nil || len(page.Items) != 2 || page.Items[0].To.Name != "Aprobado" {
		t.Fatalf("history = %+v, %v: the old name must stay", page.Items, err)
	}
	read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID)
	if read.Stage.Name != "Aprobado por el cliente" || read.Revision != 2 || e.count("project_stage_changes") != 2 {
		t.Fatalf("project = %+v with %d events: the current name follows the rename and no event is added", read.Stage, e.count("project_stage_changes"))
	}
}

// T-004-B201 (FR-013, INV-7): two moves from the same revision leave one event and a conflict for the other.
func TestConcurrentMovesLeaveOneEvent(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	targets := []uuid.UUID{e.stageID("Aprobado"), e.stageID("En curso"), e.stageID("Finalizado"), e.stageID("Perdido")}
	results := make(chan error, len(targets))
	var wg sync.WaitGroup
	for _, target := range targets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := e.move(p.ID, 1, target)
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	won := 0
	for err := range results {
		switch {
		case err == nil:
			won++
		case !errors.Is(err, project.ErrInvalidState):
			t.Errorf("unexpected error: %v", err)
		}
	}
	read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID)
	if won != 1 || read.Revision != 2 || e.count("project_stage_changes") != 2 || countOf(e.auditActions(), "project.stage_changed") != 1 {
		t.Fatalf("%d won, revision %d, %d events, %d audits, want 1, 2, 2, 1", won, read.Revision, e.count("project_stage_changes"), countOf(e.auditActions(), "project.stage_changed"))
	}
}

// T-004-B201 (US-1.3, DD-4, EXIST-3): a move takes the pipeline lock first, the one that retiring a stage needs, so it
// waits for a change of the pipeline that is in flight instead of passing under it.
func TestMoveStageWaitsForThePipelineLock(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	target := e.stageID("Aprobado")
	errs := holdRowLock(t, e.co.ID, `SELECT 1 FROM app.tenant_settings WHERE tenant_id = $1 FOR NO KEY UPDATE`, []any{e.co.ID}, func(ctx context.Context) error {
		_, err := e.svc.MoveStage(ctx, e.co.Admin, p.ID, 1, target, e.meta)
		return err
	})
	if errs[0] != nil {
		t.Fatalf("MoveStage: %v", errs[0])
	}
}
