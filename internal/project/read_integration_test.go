//go:build integration

package project_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type projectLabelQuerySpyTx struct {
	db.Tx
	queries int
}

type projectLabelCountingTx struct {
	db.Tx
	queries int
}

func (tx *projectLabelCountingTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	tx.queries++
	return tx.Tx.Query(ctx, sql, args...)
}

func (tx *projectLabelQuerySpyTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	tx.queries++
	return nil, errors.New("unexpected query")
}

// T-006-B107 (A21–A22): project labels preserve current identity and archive state without exposing unrelated fields.
func TestProjectLabelsInTx(t *testing.T) {
	e := newEnv(t)
	other := e.sibling()
	w := newListWorld(t)
	// Ongoing-origin projects are created by the future financial route, so seed that legal state directly for this read test.
	if _, err := pgtest.SuperuserPool(t).Exec(context.Background(),
		`UPDATE app.projects SET origin='ongoing' WHERE tenant_id=$1 AND id=$2`, w.e.co.ID, w.casa.ID); err != nil {
		t.Fatal(err)
	}
	ongoing, err := w.e.svc.Get(context.Background(), w.e.co.Admin, w.casa.ID)
	if err != nil || ongoing.Origin != "ongoing" {
		t.Fatalf("ongoing project fixture = %+v, %v; want origin ongoing", ongoing, err)
	}
	foreign := other.create(other.input(other.customer("Ajena").ID, "Proyecto ajeno"))
	ids := []uuid.UUID{w.casa.ID, w.closed.ID, w.arch.ID, foreign.ID, uuid.New(), w.closed.ID}
	for len(ids) < 1000 {
		ids = append(ids, uuid.New())
	}
	var labels []references.ProjectLabel
	var queryCount int
	if err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		var err error
		spy := &projectLabelCountingTx{Tx: tx}
		labels, err = e.svc.ProjectLabelsInTx(ctx, spy, e.co.ID, ids)
		queryCount = spy.queries
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(labels) != 3 {
		t.Fatalf("labels = %+v; want the three local projects only", labels)
	}
	if queryCount != 1 {
		t.Fatalf("1000 project labels ran %d queries; want one batch query", queryCount)
	}
	zeroSpy := &projectLabelQuerySpyTx{}
	if empty, err := e.svc.ProjectLabelsInTx(context.Background(), zeroSpy, e.co.ID, nil); err != nil || len(empty) != 0 || zeroSpy.queries != 0 {
		t.Fatalf("zero project labels = %v, %v after %d queries; want empty without query", empty, err, zeroSpy.queries)
	}
	if err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		spy := &projectLabelCountingTx{Tx: tx}
		single, err := e.svc.ProjectLabelsInTx(ctx, spy, e.co.ID, []uuid.UUID{w.casa.ID})
		if err == nil && (len(single) != 1 || single[0].ID != w.casa.ID || spy.queries != 1) {
			err = errors.New("single project label did not use exactly one batch query")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	byID := map[uuid.UUID]references.ProjectLabel{}
	for _, label := range labels {
		byID[label.ID] = label
	}
	if !byID[w.arch.ID].Archived || byID[w.closed.ID].Archived || byID[w.arch.ID].Number == "" || byID[w.arch.ID].Name != "Obra archivada" || byID[w.casa.ID].Name != "Casa Pérez" {
		t.Fatalf("project labels = %+v", labels)
	}
}

// T-006-B107 (A22): oversized label batches are rejected before touching the supplied transaction.
func TestProjectLabelsOverLimitDoesNotQuery(t *testing.T) {
	e := newEnv(t)
	ids := make([]uuid.UUID, 1001)
	for i := range ids {
		ids[i] = uuid.New()
	}
	spy := &projectLabelQuerySpyTx{}
	if _, err := e.svc.ProjectLabelsInTx(context.Background(), spy, e.co.ID, ids); !errors.Is(err, references.ErrTooManyLabelIDs) {
		t.Fatalf("ProjectLabelsInTx(1001) = %v; want ErrTooManyLabelIDs", err)
	}
	if spy.queries != 0 {
		t.Fatalf("oversized project labels executed %d queries; want 0", spy.queries)
	}
}

// T-004-B101 (FR-007, INV-4): a project is read inside its company only; the three kinds of "not there" look the same.
func TestGetIsScopedToTheCompany(t *testing.T) {
	e := newEnv(t)
	other := e.sibling()
	mine := e.create(e.input(e.customer("A").ID, "Mia"))
	theirs := other.create(other.input(other.customer("B").ID, "Ajena"))
	ctx := context.Background()
	if got, err := e.svc.Get(ctx, e.co.Operator, mine.ID); err != nil || got.ID != mine.ID {
		t.Fatalf("Get own = %+v, %v", got, err)
	}
	if _, err := e.svc.Get(ctx, e.co.Admin, theirs.ID); !errors.Is(err, project.ErrNotFound) {
		t.Fatalf("Get of another company's project: %v, want ErrNotFound", err)
	}
	if _, err := e.svc.Get(ctx, e.co.Admin, uuid.New()); !errors.Is(err, project.ErrNotFound) {
		t.Fatalf("Get of an unknown id: %v, want ErrNotFound", err)
	}
	if err := e.svc.Exists(ctx, e.co.Admin, theirs.ID); !errors.Is(err, project.ErrNotFound) {
		t.Fatalf("Exists of another company's project: %v, want ErrNotFound", err)
	}
	if err := e.svc.Exists(ctx, e.co.Admin, mine.ID); err != nil {
		t.Fatalf("Exists of own project: %v", err)
	}
}

type listWorld struct {
	e                                 *env
	ana, beto                         party.Party
	casa, taller, local, closed, arch project.Project
}

// newListWorld has five projects: the numbers 1 to 5 are Casa Pérez (Ana), Taller 50%_off (Beto), Local comercial (Ana),
// Obra cerrada (Beto, in a won stage) and Obra archivada (Ana, archived).
func newListWorld(t *testing.T, opts ...envOption) listWorld {
	t.Helper()
	e := newEnv(t, opts...)
	w := listWorld{e: e, ana: e.customer("Ana Gómez"), beto: e.customer("Beto Ruiz")}
	mk := func(c party.Party, name string, address *string, date *string) project.Project {
		in := e.input(c.ID, name)
		in.Address, in.EstimatedDeliveryDate = address, date
		return e.create(in)
	}
	w.casa = mk(w.ana, "Casa Pérez", ptr("Av. Rivadavia 123"), ptr("2026-05-01"))
	w.taller = mk(w.beto, "Taller 50%_off", nil, nil)
	w.local = mk(w.ana, "Local comercial", ptr("Calle Ñandú 9"), ptr("2026-05-04"))
	w.closed = mk(w.beto, "Obra cerrada", nil, ptr("2026-01-01"))
	w.arch = mk(w.ana, "Obra archivada", nil, ptr("2026-01-01"))
	e.exec(`UPDATE app.projects SET stage_id = $1 WHERE id = $2`, e.stageID("Finalizado"), w.closed.ID)
	e.exec(`UPDATE app.projects SET archived_at = now() WHERE id = $1`, w.arch.ID)
	return w
}

func numbersOf(page project.Page) []int64 {
	out := make([]int64, len(page.Items))
	for i, it := range page.Items {
		out[i] = it.Number
	}
	return out
}

func equalInts(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// T-004-B101 (US-1.5, FR-007, DD-7): every filter alone and combined, the order, the term in its four forms.
func TestListFilters(t *testing.T) {
	w := newListWorld(t)
	foreignStage := w.e.sibling().stageID("Presupuesto")
	archivedExtra := project.ListFilter{Archived: "include"}
	for _, tc := range []struct {
		name   string
		filter project.ListFilter
		want   []int64
	}{
		{"default excludes archived, newest first", project.ListFilter{}, []int64{4, 3, 2, 1}},
		{"include archived", archivedExtra, []int64{5, 4, 3, 2, 1}},
		{"only archived", project.ListFilter{Archived: "only"}, []int64{5}},
		{"customer", project.ListFilter{CustomerID: &w.ana.ID}, []int64{3, 1}},
		{"customer with archived", project.ListFilter{CustomerID: &w.ana.ID, Archived: "include"}, []int64{5, 3, 1}},
		{"stage", project.ListFilter{StageID: &w.closed.Stage.ID}, []int64{3, 2, 1}},
		{"status open", project.ListFilter{Status: "open"}, []int64{3, 2, 1}},
		{"status closed", project.ListFilter{Status: "closed"}, []int64{4}},
		{"status closed and customer without match", project.ListFilter{Status: "closed", CustomerID: &w.ana.ID}, []int64{}},
		{"overdue", project.ListFilter{Overdue: true}, []int64{1}},
		{"overdue with archived is not overdue", project.ListFilter{Overdue: true, Archived: "include"}, []int64{1}},
		{"term in the name, with accent and case", project.ListFilter{Query: "PEREZ"}, []int64{1}},
		{"term in the address", project.ListFilter{Query: "nandu"}, []int64{3}},
		{"percent is literal", project.ListFilter{Query: "50%"}, []int64{2}},
		{"underscore is literal", project.ListFilter{Query: "_of"}, []int64{2}},
		{"percent alone matches only a literal percent", project.ListFilter{Query: "%"}, []int64{2}},
		{"number with prefix", project.ListFilter{Query: "P-0003"}, []int64{3}},
		{"number bare is also a text term", project.ListFilter{Query: "2"}, []int64{2, 1}}, // P-2, and the 2 in "Rivadavia 123"
		{"number with zeros", project.ListFilter{Query: "0004"}, []int64{4}},
		{"term and customer", project.ListFilter{Query: "obra", CustomerID: &w.beto.ID}, []int64{4}},
		{"term does not search the customer name", project.ListFilter{Query: "Gómez"}, []int64{}},
		{"valid stage of another company is empty", project.ListFilter{StageID: &foreignStage}, []int64{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page, err := w.e.svc.List(context.Background(), w.e.co.Admin, tc.filter)
			if err != nil || !equalInts(numbersOf(page), tc.want) {
				t.Fatalf("List = %v, %v, want %v", numbersOf(page), err, tc.want)
			}
		})
	}
}

// T-004-B101 (FR-007): limit+1 tells whether there is another page; the offset skips; nothing repeats between pages.
func TestListPaging(t *testing.T) {
	w := newListWorld(t)
	ctx := context.Background()
	first, err := w.e.svc.List(ctx, w.e.co.Admin, project.ListFilter{Limit: 3})
	if err != nil || !equalInts(numbersOf(first), []int64{4, 3, 2}) || !first.HasMore {
		t.Fatalf("first page = %v more=%v, %v", numbersOf(first), first.HasMore, err)
	}
	second, err := w.e.svc.List(ctx, w.e.co.Admin, project.ListFilter{Limit: 3, Offset: 3})
	if err != nil || !equalInts(numbersOf(second), []int64{1}) || second.HasMore {
		t.Fatalf("second page = %v more=%v, %v", numbersOf(second), second.HasMore, err)
	}
	exact, err := w.e.svc.List(ctx, w.e.co.Admin, project.ListFilter{Limit: 4})
	if err != nil || len(exact.Items) != 4 || exact.HasMore {
		t.Fatalf("a page that is exactly full: %d items more=%v, %v", len(exact.Items), exact.HasMore, err)
	}
}

// T-004-B101 (INV-4): another company's projects never show up, with or without filters.
func TestListNeverCrossesCompanies(t *testing.T) {
	w := newListWorld(t)
	other := w.e.sibling()
	other.create(other.input(other.customer("Otro").ID, "Casa Pérez"))
	page, err := other.svc.List(context.Background(), other.co.Admin, project.ListFilter{Query: "perez"})
	if err != nil || len(page.Items) != 1 || page.Items[0].Number != 1 {
		t.Fatalf("other company's list = %v, %v, want only its own P-1", numbersOf(page), err)
	}
	if page, err := other.svc.List(context.Background(), other.co.Admin, project.ListFilter{CustomerID: &w.ana.ID}); err != nil || len(page.Items) != 0 {
		t.Fatalf("a customer of another company lists %v, %v, want nothing", numbersOf(page), err)
	}
}

type countingCustomers struct {
	project.Customers
	calls *int
}

func (c countingCustomers) CustomerSummariesInTx(ctx context.Context, tx db.Tx, id uuid.UUID, ids []uuid.UUID) ([]party.CustomerReference, error) {
	*c.calls++
	return c.Customers.CustomerSummariesInTx(ctx, tx, id, ids)
}

type countingPipeline struct {
	project.Pipeline
	calls *int
}

func (c countingPipeline) StageCatalogInTx(ctx context.Context, tx db.Tx, id uuid.UUID) ([]settings.StageReference, error) {
	*c.calls++
	return c.Pipeline.StageCatalogInTx(ctx, tx, id)
}

// T-004-B101 (FR-007, DD-7): the references of a page are resolved by batch: one read of the customers and one of the stages, however many projects.
func TestListResolvesReferencesInBatches(t *testing.T) {
	var customerCalls, stageCalls int
	w := newListWorld(t, func(d *project.Deps) {
		d.Customers = countingCustomers{d.Customers, &customerCalls}
		d.Pipeline = countingPipeline{d.Pipeline, &stageCalls}
	})
	customerCalls, stageCalls = 0, 0
	page, err := w.e.svc.List(context.Background(), w.e.co.Admin, project.ListFilter{Archived: "include"})
	if err != nil || len(page.Items) != 5 {
		t.Fatalf("List = %d items, %v", len(page.Items), err)
	}
	if customerCalls != 1 || stageCalls != 1 {
		t.Fatalf("%d customer reads and %d stage reads for 5 projects, want 1 and 1", customerCalls, stageCalls)
	}
	byNumber := map[int64]project.Project{}
	for _, it := range page.Items {
		byNumber[it.Number] = it
	}
	if got := byNumber[4]; !got.Closed || got.Stage.Name != "Finalizado" || got.Customer.Name != "Beto Ruiz" {
		t.Fatalf("closed project = %+v", got)
	}
	if got := byNumber[5]; !got.Archived || got.DeliveryOverdue {
		t.Fatalf("archived project = %+v, want archived and never overdue", got)
	}
}

// T-004-B101 (FR-007, DD-3): the customer and the stage keep showing after they stop being active.
func TestReferencesSurviveRetiredCustomerAndStage(t *testing.T) {
	e := newEnv(t)
	cust := e.customer("Cliente", party.RoleCustomer, party.RoleSupplier)
	made := e.create(e.input(cust.ID, "Obra"))
	// The role is retired with SQL: RemoveRole refuses it while the customer has a project that is not archived (T-004-B204).
	e.exec(`UPDATE app.party_roles SET removed_at = now() WHERE party_id = $1 AND role = 'customer'`, cust.ID)
	if _, err := e.parties.Archive(context.Background(), e.co.Admin, cust.ID, e.partyMet); err != nil {
		t.Fatal(err)
	}
	e.exec(`UPDATE app.stages SET deleted_at = now() WHERE id = $1`, made.Stage.ID)
	got, err := e.svc.Get(context.Background(), e.co.Admin, made.ID)
	if err != nil || !got.Customer.Archived || got.Customer.RoleActive || got.Stage.Active || got.Stage.Name != "Presupuesto" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
}

// T-004-B101 (FR-007, DD-3): a delivery date is late when it is before the day of the company, not the day in UTC, and
// it is read each time, never stored.
func TestDeliveryOverdueUsesTheLocalDayOfTheCompany(t *testing.T) {
	buenosAires, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		loc     *time.Location
		date    string
		overdue bool
	}{
		{"UTC is already the next day", time.UTC, "2026-05-04", true},
		{"Buenos Aires is still the day before", buenosAires, "2026-05-04", false},
		{"yesterday in Buenos Aires", buenosAires, "2026-05-03", true},
		{"today is never late", time.UTC, "2026-05-05", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t, func(d *project.Deps) { d.Locations = fixedLocation{tc.loc} })
			e.clk.Set(time.Date(2026, 5, 5, 1, 30, 0, 0, time.UTC)) // 22:30 of the 4th in Buenos Aires
			in := e.input(e.customer("Cliente").ID, "Obra")
			in.EstimatedDeliveryDate = ptr(tc.date)
			created := e.create(in)
			got, err := e.svc.Get(context.Background(), e.co.Admin, created.ID)
			if err != nil || got.DeliveryOverdue != tc.overdue {
				t.Fatalf("overdue = %v (%v), want %v", got.DeliveryOverdue, err, tc.overdue)
			}
			if page, err := e.svc.List(context.Background(), e.co.Admin, project.ListFilter{Overdue: true}); err != nil || (len(page.Items) == 1) != tc.overdue {
				t.Fatalf("overdue filter = %d items, %v, want overdue=%v", len(page.Items), err, tc.overdue)
			}
		})
	}
}

// T-004-B105 (FR-012, INV-8): with the providers unavailable no capability is true, for any role.
func TestCapabilitiesAreFalseWithoutProviders(t *testing.T) {
	e := newEnv(t)
	made := e.create(e.input(e.customer("Cliente").ID, "Obra"))
	for _, who := range []string{"admin", "operator"} {
		principal := e.co.Admin
		if who == "operator" {
			principal = e.co.Operator
		}
		got, err := e.svc.Get(context.Background(), principal, made.ID)
		if err != nil || got.Capabilities != (project.Capabilities{}) {
			t.Fatalf("%s: capabilities = %+v, %v", who, got.Capabilities, err)
		}
	}
	for _, kind := range []project.Kind{project.KindFinance, project.KindCosts} {
		if err := e.svc.CapabilityGuard(context.Background(), kind); !errors.Is(err, project.ErrCapabilityUnavailable) {
			t.Fatalf("guard(%v) = %v, want ErrCapabilityUnavailable", kind, err)
		}
	}
}

// T-004-B101 (FR-007, DD-3): the day of the company is read once per list, for the filter and for the sheets: a clock that
// moves past midnight between two readings cannot make the answer contradict the filter.
func TestListReadsTheLocalDayOnce(t *testing.T) {
	e := newEnv(t)
	in := e.input(e.customer("Cliente").ID, "Obra")
	in.EstimatedDeliveryDate = ptr("2026-05-04")
	made := e.create(in)
	e.clk.Set(time.Date(2026, 5, 4, 23, 0, 0, 0, time.UTC))
	e.clk.step = 2 * time.Hour // the second reading is already the 5th
	page, err := e.svc.List(context.Background(), e.co.Admin, project.ListFilter{Overdue: true})
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("overdue list = %d items, %v, want none: on the 4th the delivery of the 4th is not late", len(page.Items), err)
	}
	e.clk.Set(time.Date(2026, 5, 4, 23, 0, 0, 0, time.UTC))
	page, err = e.svc.List(context.Background(), e.co.Admin, project.ListFilter{})
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != made.ID || page.Items[0].DeliveryOverdue {
		t.Fatalf("list = %+v, %v, want the project not overdue with the same day as the filter", page.Items, err)
	}
}

// flippingPipeline answers the first read of the catalog untouched and arms a concurrent edit: the stages change type to "won"
// just before the next read of the pipeline, whichever it is, which is where an operation that reads the stages twice (once
// for the filter, once for the sheets) would see a different view. An operation that reads the pipeline once never meets it.
type flippingPipeline struct {
	project.Pipeline
	armed *bool
	flip  func() // every call must be harmless to repeat
}

func (f flippingPipeline) fire() {
	if *f.armed {
		*f.armed = false
		f.flip()
	}
}

func (f flippingPipeline) StagesInTx(ctx context.Context, tx db.Tx, id uuid.UUID, ids []uuid.UUID) ([]settings.StageReference, error) {
	f.fire()
	return f.Pipeline.StagesInTx(ctx, tx, id, ids)
}

func (f flippingPipeline) StageCatalogInTx(ctx context.Context, tx db.Tx, id uuid.UUID) ([]settings.StageReference, error) {
	f.fire()
	got, err := f.Pipeline.StageCatalogInTx(ctx, tx, id)
	*f.armed = true
	return got, err
}

// T-004-B101 (FR-007, BR-03): the filter by status and the closed flag of the answer come from one reading of the stages, so
// a change of stage type that commits after the filter ran never returns a project that contradicts it. The project must be
// listed exactly once, as open: a second read of the pipeline for the sheets would see "won" and show it closed.
func TestListStatusFilterAndSheetShareOneViewOfTheStages(t *testing.T) {
	var e *env
	armed := false
	e = newEnv(t, func(d *project.Deps) {
		d.Pipeline = flippingPipeline{d.Pipeline, &armed, func() { e.exec(`UPDATE app.stages SET type = 'won' WHERE name = 'Presupuesto'`) }}
	})
	made := e.create(e.input(e.customer("Cliente").ID, "Obra"))
	page, err := e.svc.List(context.Background(), e.co.Admin, project.ListFilter{Status: "open"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != made.ID || page.Items[0].Closed || page.Items[0].Stage.Type != "open" {
		t.Fatalf("list under status=open = %+v, want the project once, open and not closed", page.Items)
	}
}
