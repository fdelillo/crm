//go:build integration

package project_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
)

func (e *env) deleteStage(id uuid.UUID) error {
	e.t.Helper()
	return e.settings.DeleteStage(context.Background(), e.co.Admin, id, settings.RequestMeta{})
}

func (e *env) updateStage(id uuid.UUID, ch settings.StageChanges) error {
	e.t.Helper()
	_, err := e.settings.UpdateStage(context.Background(), e.co.Admin, id, ch, settings.RequestMeta{})
	return err
}

func (e *env) stageActive(id uuid.UUID) bool {
	e.t.Helper()
	var active bool
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT deleted_at IS NULL FROM app.stages WHERE id = $1`, id).Scan(&active)
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return active
}

// T-004-B203 (US-1.7, FR-002, EXIST-3, INV-4): the stage a project is in cannot be retired or change its type, archived project
// included, and nothing changes: the stage is still in the pipeline and the project in the stage.
func TestCurrentStageCannotBeRetiredOrChangeType(t *testing.T) {
	e := newEnv(t)
	live, _ := e.base("Viva")
	archived, _ := e.base("Archivada")
	closed, _ := e.base("Cerrada")
	e.mustMove(live.ID, 1, e.stageID("En curso"))
	e.mustMove(archived.ID, 1, e.stageID("Aprobado"))
	e.mustMove(closed.ID, 1, e.stageID("Perdido"))
	e.exec(`UPDATE app.projects SET archived_at = now() WHERE id = $1`, archived.ID)
	// Presupuesto is empty now (everything moved on), Perdido is not the pipeline's last, so the pipeline rules alone allow them.
	for _, name := range []string{"En curso", "Aprobado", "Perdido"} {
		id := e.stageID(name)
		before := e.auditActions()
		if err := e.deleteStage(id); !errors.Is(err, settings.ErrStageInUse) {
			t.Errorf("delete %s: %v, want ErrStageInUse", name, err)
		}
		other := settings.StageType("lost")
		if name == "Perdido" {
			other = "open"
		}
		if err := e.updateStage(id, settings.StageChanges{Type: &other}); !errors.Is(err, settings.ErrStageInUse) {
			t.Errorf("change the type of %s: %v, want ErrStageInUse", name, err)
		}
		if !e.stageActive(id) || len(e.auditActions()) != len(before) {
			t.Errorf("%s: the refusal changed the pipeline (active=%v, audits %d -> %d)", name, e.stageActive(id), len(before), len(e.auditActions()))
		}
	}
	for _, p := range []project.Project{live, archived, closed} {
		if read, err := e.svc.Get(context.Background(), e.co.Admin, p.ID); err != nil || !read.Stage.Active {
			t.Errorf("%s: %+v, %v", p.Name, read.Stage, err)
		}
	}
}

// T-004-B203 (US-1.7, DD-3): renaming, recoloring, reordering or keeping the type of a stage in use is allowed, adds no event to
// any history and leaves the snapshots of the past as they were.
func TestStageInUseCanBeRenamedRecoloredAndReordered(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	id := p.Stage.ID
	events := e.count("project_stage_changes")
	if err := e.updateStage(id, settings.StageChanges{Name: ptr("Cotizando"), Color: ptr(settings.Color("red"))}); err != nil {
		t.Fatalf("rename and recolor: %v", err)
	}
	same := p.Stage.Type
	if err := e.updateStage(id, settings.StageChanges{Type: &same}); err != nil {
		t.Fatalf("the same type: %v", err)
	}
	if _, err := e.settings.MoveStage(context.Background(), e.co.Admin, id, 3, settings.RequestMeta{}); err != nil {
		t.Fatalf("reorder: %v", err)
	}
	read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID)
	if read.Stage.Name != "Cotizando" || read.Stage.Position != 3 || read.Revision != 1 || e.count("project_stage_changes") != events {
		t.Fatalf("project = %+v events %d (was %d)", read, e.count("project_stage_changes"), events)
	}
	page, _ := e.svc.StageHistory(context.Background(), e.co.Admin, p.ID, project.Paging{Limit: 20})
	if len(page.Items) != 1 || page.Items[0].To.Name != "Presupuesto" {
		t.Fatalf("history = %+v: the snapshot keeps the name of the creation", page.Items)
	}
}

// T-004-B203 (US-1.7, DD-3): history alone does not hold a stage: once the projects moved on, it can be retired, and the
// history still tells where they were.
func TestStageThatOnlyHasHistoryCanBeRetired(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	e.mustMove(p.ID, 1, e.stageID("Aprobado"))
	if err := e.deleteStage(e.stageID("Presupuesto")); err != nil {
		t.Fatalf("delete a stage with only history: %v", err)
	}
	page, _ := e.svc.StageHistory(context.Background(), e.co.Admin, p.ID, project.Paging{Limit: 20})
	if len(page.Items) != 2 || page.Items[1].To.Name != "Presupuesto" {
		t.Fatalf("history = %+v", page.Items)
	}
}

// T-004-B203 (US-1.7, INV-4): a stage of another company in use does not hold the stage of this one, and a stage nobody uses
// is retired with the pipeline rules of 002 intact.
func TestStageGuardOnlyLooksAtItsOwnCompany(t *testing.T) {
	e := newEnv(t)
	other := e.sibling()
	foreign, _ := other.base("Ajena")
	other.mustMove(foreign.ID, 1, other.stageID("En curso"))
	if err := e.deleteStage(e.stageID("En curso")); err != nil {
		t.Fatalf("delete a stage that only another company uses: %v", err)
	}
	// The pipeline rule of 002 still answers first for what it forbids: the only won stage cannot go, in use or not.
	e.mustMove(e.mustCreateProject().ID, 1, e.stageID("Finalizado"))
	if err := e.deleteStage(e.stageID("Finalizado")); !errors.Is(err, settings.ErrPipelineRule) && !errors.Is(err, settings.ErrStageInUse) {
		t.Fatalf("delete the won stage: %v", err)
	}
}

// spyBalances is the ledger of 007 seen by RemoveRole: it says what balances a role has and counts how often it was asked.
type spyBalances struct {
	balances []party.Balance
	calls    atomic.Int32
}

func (s *spyBalances) NonZeroBalances(context.Context, db.Tx, uuid.UUID, uuid.UUID, party.Role) ([]party.Balance, error) {
	s.calls.Add(1)
	return s.balances, nil
}

// rolesEnv is the company of e with a party service that has the real guard of the projects and a ledger the test controls.
func rolesEnv(e *env, balances party.RoleBalances) *party.Service {
	return party.NewService(testRunner(e.t), audit.NewRecorder(), balances, project.Usage{}, e.clk, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

// T-004-B203 (US-1.8, P-3, EXIST-4, INV-4): a customer role with a project that is not archived, closed ones included, is not
// removed and keeps its row; the ledger is still asked, before the guard of projects, and its answer still blocks.
func TestCustomerRoleWithUnarchivedProjectsIsNotRemoved(t *testing.T) {
	e := newEnv(t)
	ledger := &spyBalances{}
	parties := rolesEnv(e, ledger)
	cust := e.customer("Doble", party.RoleCustomer, party.RoleSupplier)
	p := e.create(e.input(cust.ID, "Obra"))
	remove := func() error {
		return parties.RemoveRole(context.Background(), e.co.Admin, cust.ID, party.RoleCustomer, e.partyMet)
	}
	if err := remove(); !errors.Is(err, party.ErrRoleInUse) {
		t.Fatalf("open project: %v, want ErrRoleInUse", err)
	}
	e.mustMove(p.ID, 1, e.stageID("Finalizado"))
	if err := remove(); !errors.Is(err, party.ErrRoleInUse) {
		t.Fatalf("closed project: %v, want ErrRoleInUse", err)
	}
	if ledger.calls.Load() != 2 {
		t.Fatalf("the ledger was asked %d times, want 2: the guard of projects goes next to RoleBalances, never instead", ledger.calls.Load())
	}
	read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID)
	if !read.Customer.RoleActive || countOf(e.auditActions(), "party.role_removed") != 0 {
		t.Fatalf("customer = %+v, audits %v: nothing may be removed", read.Customer, e.auditActions())
	}
	// With a balance the ledger answers first, as before 004.
	ledger.balances = []party.Balance{{AmountCents: 100, Currency: "ARS"}}
	var hasBalance *party.RoleHasBalanceError
	if err := remove(); !errors.As(err, &hasBalance) {
		t.Fatalf("balance and project: %v, want RoleHasBalanceError", err)
	}
}

// T-004-B203 (US-1.8, P-3, DD-5): when every project of the customer is archived and it owes nothing, the role goes; the
// projects keep pointing at it (the history survives) and the balance of the ledger is a separate block.
func TestCustomerRoleWithOnlyArchivedProjectsCanBeRemoved(t *testing.T) {
	e := newEnv(t)
	ledger := &spyBalances{}
	parties := rolesEnv(e, ledger)
	cust := e.customer("Doble", party.RoleCustomer, party.RoleSupplier)
	p := e.create(e.input(cust.ID, "Obra"))
	e.exec(`UPDATE app.projects SET archived_at = now() WHERE id = $1`, p.ID)
	ledger.balances = []party.Balance{{AmountCents: -250, Currency: "USD"}}
	var hasBalance *party.RoleHasBalanceError
	if err := parties.RemoveRole(context.Background(), e.co.Admin, cust.ID, party.RoleCustomer, e.partyMet); !errors.As(err, &hasBalance) {
		t.Fatalf("archived project with a balance: %v, want RoleHasBalanceError: the ledger is not replaced by the guard of projects", err)
	}
	ledger.balances = nil
	if err := parties.RemoveRole(context.Background(), e.co.Admin, cust.ID, party.RoleCustomer, e.partyMet); err != nil {
		t.Fatalf("archived projects and no balance: %v", err)
	}
	read, err := e.svc.Get(context.Background(), e.co.Admin, p.ID)
	if err != nil || read.Customer.RoleActive || read.Customer.ID != cust.ID {
		t.Fatalf("project = %+v, %v: it keeps pointing at the retired role", read.Customer, err)
	}
}

// T-004-B203 (EXIST-4): the guard asks about the customer role only, and a customer of another company with projects does not
// hold this one's role.
func TestRoleGuardIsAboutTheCustomerOfTheCompany(t *testing.T) {
	e := newEnv(t)
	other := e.sibling()
	parties := rolesEnv(e, &spyBalances{})
	both := e.customer("Doble", party.RoleCustomer, party.RoleSupplier)
	e.create(e.input(both.ID, "Obra"))
	if err := parties.RemoveRole(context.Background(), e.co.Admin, both.ID, party.RoleSupplier, e.partyMet); err != nil {
		t.Fatalf("remove the supplier role of a customer with projects: %v", err)
	}
	free := e.customer("Libre", party.RoleCustomer, party.RoleSupplier)
	other.base("Ajena")
	if err := parties.RemoveRole(context.Background(), e.co.Admin, free.ID, party.RoleCustomer, e.partyMet); err != nil {
		t.Fatalf("a customer with no projects: %v", err)
	}
}

// T-004-B203 (DD-4, INV-3, INV-4): creating or moving a project into a stage while that stage is being retired is serial:
// either the project is there and the retirement is refused, or the stage is retired and the project is refused. Never a
// project in a retired stage, never a deadlock.
func TestRetiringAStageAndPlacingProjectsIsSerial(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	for round := range 12 {
		target, err := e.settings.CreateStage(context.Background(), e.co.Admin, settings.NewStage{Name: "Etapa " + string(rune('A'+round)), Type: "open", Color: "blue"}, settings.RequestMeta{})
		if err != nil {
			t.Fatal(err)
		}
		read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID)
		var moveErr, deleteErr error
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); _, moveErr = e.move(p.ID, read.Revision, target.ID) }()
		go func() { defer wg.Done(); deleteErr = e.deleteStage(target.ID) }()
		wg.Wait()
		moved, deleted := moveErr == nil, deleteErr == nil
		switch {
		case moved && !deleted && errors.Is(deleteErr, settings.ErrStageInUse):
		case !moved && deleted && errors.Is(moveErr, project.ErrInvalidState):
		default:
			t.Fatalf("round %d: move=%v delete=%v: exactly one must win, with its own refusal for the other", round, moveErr, deleteErr)
		}
		if n := e.projectsInRetiredStages(); n != 0 {
			t.Fatalf("round %d: %d projects are in a retired stage", round, n)
		}
		// Back to an open stage that stays, for the next round.
		cur, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID)
		if cur.Stage.ID == target.ID {
			e.mustMove(p.ID, cur.Revision, e.stageID("Presupuesto"))
		}
	}
}

func (e *env) projectsInRetiredStages() int {
	e.t.Helper()
	var n int
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.projects p JOIN app.stages s ON s.tenant_id = p.tenant_id AND s.id = p.stage_id WHERE s.deleted_at IS NOT NULL`).Scan(&n)
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return n
}

// T-004-B203 (DD-4, EXIST-3): with the pipeline lock held by another change, the retirement and the move both wait behind it
// (the same mutex 002 already has) and then run one after the other.
func TestRetiringAStageAndMovingWaitForThePipelineLock(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	target, err := e.settings.CreateStage(context.Background(), e.co.Admin, settings.NewStage{Name: "Destino", Type: "open", Color: "blue"}, settings.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	errs := holdRowLock(t, e.co.ID, `SELECT 1 FROM app.tenant_settings WHERE tenant_id = $1 FOR NO KEY UPDATE`, []any{e.co.ID},
		func(ctx context.Context) error {
			_, err := e.svc.MoveStage(ctx, e.co.Admin, p.ID, 1, target.ID, e.meta)
			return err
		},
		func(ctx context.Context) error {
			return e.settings.DeleteStage(ctx, e.co.Admin, target.ID, settings.RequestMeta{})
		})
	moved, deleted := errs[0] == nil, errs[1] == nil
	if moved == deleted || (moved && !errors.Is(errs[1], settings.ErrStageInUse)) || (deleted && !errors.Is(errs[0], project.ErrInvalidState)) {
		t.Fatalf("move=%v delete=%v: exactly one wins, the other with its own refusal", errs[0], errs[1])
	}
	if e.projectsInRetiredStages() != 0 {
		t.Fatal("a project is in a retired stage")
	}
}

// T-004-B203 (DD-4, INV-3, INV-4): creating a project for a customer while their role is removed is serial too: the project
// exists and the removal is refused, or the role is gone and the creation is refused.
func TestRemovingTheCustomerRoleAndCreatingProjectsIsSerial(t *testing.T) {
	e := newEnv(t)
	parties := rolesEnv(e, party.NoLedgers{})
	for round := range 12 {
		cust := e.customer("Doble "+string(rune('A'+round)), party.RoleCustomer, party.RoleSupplier)
		var createErr, removeErr error
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); createErr = e.createErr(e.input(cust.ID, "Obra")) }()
		go func() {
			defer wg.Done()
			removeErr = parties.RemoveRole(context.Background(), e.co.Admin, cust.ID, party.RoleCustomer, e.partyMet)
		}()
		wg.Wait()
		created, removed := createErr == nil, removeErr == nil
		switch {
		case created && !removed && errors.Is(removeErr, party.ErrRoleInUse):
		case !created && removed && errors.Is(createErr, project.ErrInvalidState):
		default:
			t.Fatalf("round %d: create=%v remove=%v: exactly one must win, with its own refusal for the other", round, createErr, removeErr)
		}
	}
	var onRetiredRole int
	err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.projects p JOIN app.party_roles r ON r.tenant_id = p.tenant_id AND r.party_id = p.customer_id AND r.role = 'customer'
			WHERE r.removed_at IS NOT NULL AND p.archived_at IS NULL`).Scan(&onRetiredRole)
	})
	if err != nil || onRetiredRole != 0 {
		t.Fatalf("%d unarchived projects on a retired customer role (%v)", onRetiredRole, err)
	}
}
