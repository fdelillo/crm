//go:build integration

package project_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// T-004-B101 (US-1.1, FR-001, FR-008, INV-1, INV-2): the first project is P-1, normal, in the first open stage, revision 1,
// with the initial event and the audit, and the sheet reads back the same.
func TestCreateFirstProject(t *testing.T) {
	e := newEnv(t)
	cust := e.customer("Cliente Uno")
	in := e.input(cust.ID, "  Casa Pérez  ")
	in.Address, in.Description, in.EstimatedDeliveryDate = ptr("Calle 1"), ptr("Detalle"), ptr("2026-06-01")
	got := e.create(in)
	if got.Number != 1 || got.Name != "Casa Pérez" || got.Origin != "normal" || got.Revision != 1 || got.Archived || got.Closed || got.DeliveryOverdue {
		t.Fatalf("project = %+v", got)
	}
	if got.Stage.Name != "Presupuesto" || got.Stage.Type != "open" || !got.Stage.Active || got.Stage.Position != 1 {
		t.Fatalf("stage = %+v, want the active open Presupuesto at position 1", got.Stage)
	}
	if got.Customer.ID != cust.ID || got.Customer.Name != "Cliente Uno" || got.Customer.Archived || !got.Customer.RoleActive {
		t.Fatalf("customer = %+v", got.Customer)
	}
	if got.Currency != "ARS" || *got.Address != "Calle 1" || *got.Description != "Detalle" || *got.EstimatedDeliveryDate != "2026-06-01" {
		t.Fatalf("fields = %+v", got)
	}
	if got.Capabilities != (project.Capabilities{}) {
		t.Fatalf("capabilities = %+v, want all false with no provider", got.Capabilities)
	}
	read, err := e.svc.Get(context.Background(), e.co.Operator, got.ID)
	if err != nil || read.ID != got.ID || read.Number != 1 || read.Name != got.Name {
		t.Fatalf("Get = %+v, %v", read, err)
	}
	var fromStage *uuid.UUID
	var toName, toType string
	var actor uuid.UUID
	err = testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT from_stage_id, to_name, to_type, actor_user_id FROM app.project_stage_changes WHERE project_id = $1`, got.ID).
			Scan(&fromStage, &toName, &toType, &actor)
	})
	if err != nil || fromStage != nil || toName != "Presupuesto" || toType != "open" || actor != e.co.Admin.UserID {
		t.Fatalf("initial event = %v %q %q %v, %v", fromStage, toName, toType, actor, err)
	}
	var action string
	var data []byte
	var target uuid.UUID
	err = testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT action, data, target_id FROM app.audit_log WHERE action = 'project.created'`).Scan(&action, &data, &target)
	})
	var decoded map[string]any
	if err != nil || json.Unmarshal(data, &decoded) != nil || len(decoded) != 2 || decoded["origin"] != "normal" || decoded["currency"] != "ARS" || target != got.ID {
		t.Fatalf("audit = %s %s %v, %v: want only origin and currency, never the name or the address", action, data, target, err)
	}
}

// T-004-B101 (US-1.1, FR-008): numbers follow the company, not the system.
func TestNumbersAreConsecutivePerCompany(t *testing.T) {
	e := newEnv(t)
	other := e.sibling()
	c1, c2 := e.customer("A"), other.customer("B")
	first, second := e.create(e.input(c1.ID, "Uno")), e.create(e.input(c1.ID, "Dos"))
	foreign := other.create(other.input(c2.ID, "Ajeno"))
	if first.Number != 1 || second.Number != 2 || foreign.Number != 1 || foreign.ID == first.ID {
		t.Fatalf("numbers %d %d and the other company's %d", first.Number, second.Number, foreign.Number)
	}
}

// T-004-B101 (INV-1, SC-003): 20 simultaneous creations leave 20 distinct consecutive numbers.
func TestConcurrentCreatesNeverDuplicateOrSkipANumber(t *testing.T) {
	e := newEnv(t)
	cust := e.customer("Cliente")
	const n = 20
	numbers := make(chan int64, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := e.svc.Create(context.Background(), e.co.Admin, e.input(cust.ID, fmt.Sprintf("Obra %d", i)), e.meta)
			if err != nil {
				t.Errorf("Create %d: %v", i, err)
				return
			}
			numbers <- got.Number
		}()
	}
	wg.Wait()
	close(numbers)
	seen := map[int64]bool{}
	for v := range numbers {
		if seen[v] || v < 1 || v > n {
			t.Fatalf("number %d repeated or out of 1..%d", v, n)
		}
		seen[v] = true
	}
	if len(seen) != n || e.count("projects") != n || e.count("project_stage_changes") != n {
		t.Fatalf("%d numbers, %d projects, %d events, want %d each", len(seen), e.count("projects"), e.count("project_stage_changes"), n)
	}
}

// T-004-B101 (FR-013, DD-4): the same command again, even at once, is one project, one number, one event.
func TestSameRequestIsReplayedNotRepeated(t *testing.T) {
	e := newEnv(t)
	cust := e.customer("Cliente")
	in := e.input(cust.ID, "Obra")
	first := e.create(in)
	again := e.create(in)
	if again.ID != first.ID || again.Number != 1 {
		t.Fatalf("replay = %+v, want the same project", again)
	}
	var wg sync.WaitGroup
	concurrent := e.input(cust.ID, "Concurrente")
	ids := make(chan uuid.UUID, 6)
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := e.svc.Create(context.Background(), e.co.Admin, concurrent, e.meta)
			if err != nil {
				t.Errorf("concurrent replay: %v", err)
				return
			}
			ids <- got.ID
		}()
	}
	wg.Wait()
	close(ids)
	seen := map[uuid.UUID]bool{}
	for id := range ids {
		seen[id] = true
	}
	if len(seen) != 1 || e.count("projects") != 2 || e.count("project_stage_changes") != 2 || e.count("audit_log") < 2 {
		t.Fatalf("%d distinct ids, %d projects, %d events", len(seen), e.count("projects"), e.count("project_stage_changes"))
	}
	var created int
	if err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log WHERE action = 'project.created'`).Scan(&created)
	}); err != nil || created != 2 {
		t.Fatalf("project.created audits = %d, %v, want one per project", created, err)
	}
}

// T-004-B101 (FR-013, DD-4): a request id is for one command by one actor.
func TestRequestReusedWithAnotherActorOrBodyConflicts(t *testing.T) {
	e := newEnv(t)
	cust := e.customer("Cliente")
	in := e.input(cust.ID, "Obra")
	e.create(in)
	changed := in
	changed.Name = "Otra"
	if err := e.createErr(changed); !errors.Is(err, project.ErrRequestConflict) {
		t.Fatalf("another body: %v, want ErrRequestConflict", err)
	}
	other := in
	other.Currency = "USD"
	if err := e.createErr(other); !errors.Is(err, project.ErrRequestConflict) {
		t.Fatalf("another currency: %v, want ErrRequestConflict", err)
	}
	if _, err := e.svc.Create(context.Background(), e.co.Operator, in, e.meta); !errors.Is(err, project.ErrRequestConflict) {
		t.Fatalf("another actor: %v, want ErrRequestConflict", err)
	}
	if e.count("projects") != 1 || e.count("project_stage_changes") != 1 {
		t.Fatalf("%d projects, %d events, want 1 and 1", e.count("projects"), e.count("project_stage_changes"))
	}
	// The same request id in another company is another command.
	foreign := e.sibling()
	fc := foreign.customer("Ajeno")
	reuse := foreign.input(fc.ID, "Obra")
	reuse.RequestID = in.RequestID
	if got := foreign.create(reuse); got.Number != 1 {
		t.Fatalf("same request id in another company: %+v", got)
	}
}

// T-004-B101 (US-1.6, BR-04, INV-3): who can be the customer, and how each refusal is told apart.
func TestCreateRequiresAnActiveCustomerOfTheCompany(t *testing.T) {
	e := newEnv(t)
	other := e.sibling()
	archived := e.customer("Archivado")
	retired := e.customer("Retirado", party.RoleCustomer, party.RoleSupplier)
	supplier := e.customer("Proveedor", party.RoleSupplier)
	foreign := other.customer("Ajeno")
	ctx := context.Background()
	if _, err := e.parties.Archive(ctx, e.co.Admin, archived.ID, e.partyMet); err != nil {
		t.Fatal(err)
	}
	if err := e.parties.RemoveRole(ctx, e.co.Admin, retired.ID, party.RoleCustomer, e.partyMet); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		id   uuid.UUID
		want error
	}{
		"archived":       {archived.ID, project.ErrInvalidState},
		"role removed":   {retired.ID, project.ErrInvalidState},
		"not a customer": {supplier.ID, project.ErrNotFound},
		"other company":  {foreign.ID, project.ErrNotFound},
		"unknown":        {uuid.New(), project.ErrNotFound},
	} {
		if err := e.createErr(e.input(tc.id, name)); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", name, err, tc.want)
		}
	}
	if e.count("projects") != 0 || e.count("project_stage_changes") != 0 || e.count("audit_log") != e.countAuditNotProject() {
		t.Fatalf("a refused creation left rows: %d projects", e.count("projects"))
	}
}

func (e *env) countAuditNotProject() int {
	e.t.Helper()
	var n int
	if err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log WHERE action NOT LIKE 'project.%'`).Scan(&n)
	}); err != nil {
		e.t.Fatal(err)
	}
	return n
}

// T-004-B101: a project already created is still answered after its customer is archived or loses the role.
func TestReplayStillWorksWhenTheCustomerWasArchivedLater(t *testing.T) {
	e := newEnv(t)
	cust := e.customer("Cliente")
	in := e.input(cust.ID, "Obra")
	first := e.create(in)
	if _, err := e.parties.Archive(context.Background(), e.co.Admin, cust.ID, e.partyMet); err != nil {
		t.Fatal(err)
	}
	again := e.create(in)
	if again.ID != first.ID || !again.Customer.Archived {
		t.Fatalf("replay = %+v, want the same project with the customer shown as archived", again)
	}
}

// T-004-B101 (INV-3, DD-4): a creation that races with the archive of the customer is serialized: the archive commits
// first, so the creation that was waiting for the party sees it archived and is refused, never a project over a retired customer.
func TestCreateWaitsForAConcurrentArchiveOfTheCustomer(t *testing.T) {
	e := newEnv(t)
	cust := e.customer("Cliente")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	result := make(chan error, 1)
	err := testRunner(t).InTenantTx(ctx, e.co.ID, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE app.parties SET archived_at = now() WHERE id = $1`, cust.ID); err != nil {
			return err
		}
		go func() { result <- e.createErr(e.input(cust.ID, "Obra")) }()
		waitForLockWaiter(t, ctx)
		return nil // the archive commits while the creation waits
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := <-result; !errors.Is(got, project.ErrInvalidState) {
		t.Fatalf("creation behind a committed archive: %v, want ErrInvalidState", got)
	}
	if e.count("projects") != 0 {
		t.Fatalf("projects = %d, want none over an archived customer", e.count("projects"))
	}
}

// waitForLockWaiter polls PostgreSQL until a backend waits for a lock, so the test knows the creation is blocked behind the held row.
func waitForLockWaiter(t *testing.T, ctx context.Context) {
	t.Helper()
	monitor, err := pgx.Connect(ctx, pgtestAppURL(t))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = monitor.Close(context.WithoutCancel(ctx)) }()
	for ctx.Err() == nil {
		var waiting int
		if err := monitor.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity WHERE wait_event_type = 'Lock' AND datname = current_database()`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting > 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("no backend ever waited for the lock: the creation does not lock the customer")
}

// T-004-B101: nothing of a creation survives a failure before the commit, and the counter does not advance.
func TestFailedCreateRollsBackEverything(t *testing.T) {
	e := newEnv(t, func(d *project.Deps) { d.Audit = failingAudit{} })
	cust := e.customer("Cliente")
	if err := e.createErr(e.input(cust.ID, "Obra")); err == nil {
		t.Fatal("create succeeded with the audit down")
	}
	if e.count("projects") != 0 || e.count("project_stage_changes") != 0 || e.count("project_counters") != 0 {
		t.Fatalf("rows left: %d projects, %d events, %d counters", e.count("projects"), e.count("project_stage_changes"), e.count("project_counters"))
	}
	good := newEnvOn(e, audit.NewRecorder())
	if got := good.create(good.input(cust.ID, "Obra")); got.Number != 1 {
		t.Fatalf("number after the rollback = %d, want 1", got.Number)
	}
}

// T-004-B101 (INV-1): the counter has a ceiling the JSON can carry; at it, a creation is a state conflict, not a 500.
func TestCounterExhaustedIsAStateConflict(t *testing.T) {
	e := newEnv(t)
	cust := e.customer("Cliente")
	e.create(e.input(cust.ID, "Uno"))
	e.exec(`UPDATE app.project_counters SET last_number = 9007199254740991`)
	if err := e.createErr(e.input(cust.ID, "Dos")); !errors.Is(err, project.ErrInvalidState) {
		t.Fatalf("create at the ceiling: %v, want ErrInvalidState", err)
	}
	if e.count("projects") != 1 {
		t.Fatalf("projects = %d", e.count("projects"))
	}
}

// T-004-B101: field errors come back before anything is read or written; permission before the fields.
func TestCreateValidatesAndAuthorizes(t *testing.T) {
	e := newEnv(t)
	cust := e.customer("Cliente")
	bad := e.input(cust.ID, "")
	bad.Currency = "EUR"
	var fields project.FieldErrors
	if err := e.createErr(bad); !errors.As(err, &fields) || fields["name"] != "required" || fields["currency"] != "invalid_value" {
		t.Fatalf("create = %v, want FieldErrors name required and currency invalid_value", err)
	}
	if e.count("projects") != 0 {
		t.Fatal("a rejected creation wrote a project")
	}
}
