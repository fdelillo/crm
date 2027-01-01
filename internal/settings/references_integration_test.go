//go:build integration

package settings_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
)

// inTx runs fn in a transaction of the company, as another module does when it asks the pipeline for references.
func (e *stagesEnv) inTx(fn func(ctx context.Context, tx db.Tx) error) error {
	e.t.Helper()
	return testRunner(e.t).InTenantTx(context.Background(), e.co.ID, fn)
}

// T-004-B102 (004/BR-03, US-1.1): the initial stage is the first active one, and follows the pipeline.
func TestInitialStageIsTheFirstActiveStage(t *testing.T) {
	e := newStagesEnv(t)
	var got settings.StageReference
	read := func() settings.StageReference {
		t.Helper()
		if err := e.inTx(func(ctx context.Context, tx db.Tx) (err error) {
			got, err = e.svc.InitialStageInTx(ctx, tx, e.co.ID)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return got
	}
	first := read()
	want := settings.StageReference{ID: e.id("Presupuesto"), Name: "Presupuesto", Type: "open", Color: "blue", Position: 1, Active: true}
	if !reflect.DeepEqual(first, want) {
		t.Fatalf("initial stage = %+v, want %+v", first, want)
	}
	if err := e.svc.DeleteStage(context.Background(), e.co.Admin, first.ID, e.meta); err != nil {
		t.Fatal(err)
	}
	if next := read(); next.Name != "Aprobado" || next.Position != 1 || !next.Active {
		t.Fatalf("after deleting the first stage the initial one is %+v, want Aprobado at position 1", next)
	}
}

// T-004-B102 (004/DD-3, DD-7): references answer for retired stages too, which a project can still point at, and never
// for a stage of another company.
func TestStageReferencesIncludeRetiredStagesAndStayInTheCompany(t *testing.T) {
	e := newStagesEnv(t)
	other := newStagesEnv(t)
	retired := e.id("Perdido")
	if err := e.svc.DeleteStage(context.Background(), e.co.Admin, retired, e.meta); err != nil {
		t.Fatal(err)
	}
	active := e.id("Aprobado")
	foreign := other.id("Aprobado")
	var got, catalog []settings.StageReference
	if err := e.inTx(func(ctx context.Context, tx db.Tx) (err error) {
		if got, err = e.svc.StagesInTx(ctx, tx, e.co.ID, []uuid.UUID{retired, active, foreign, uuid.New()}); err != nil {
			return err
		}
		catalog, err = e.svc.StageCatalogInTx(ctx, tx, e.co.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != active || !got[0].Active || got[1].ID != retired || got[1].Active || got[1].Type != "lost" || got[1].Name != "Perdido" {
		t.Fatalf("StagesInTx = %+v, want the active Aprobado then the retired Perdido and nothing else", got)
	}
	if len(catalog) != 5 {
		t.Fatalf("StageCatalogInTx has %d stages, want the 4 active and the retired one: %+v", len(catalog), catalog)
	}
	for _, s := range catalog {
		if s.ID == foreign {
			t.Fatal("the catalog lists a stage of another company")
		}
	}
	var none []settings.StageReference
	if err := e.inTx(func(ctx context.Context, tx db.Tx) (err error) {
		none, err = e.svc.StagesInTx(ctx, tx, e.co.ID, nil)
		return err
	}); err != nil || len(none) != 0 {
		t.Fatalf("StagesInTx with no ids = %v, %v, want nothing", none, err)
	}
}

// T-004-B102 (004/DD-4, EXIST-3): LockPipelineInTx takes the same lock as the writes of the pipeline, so the rest of
// the transaction runs with a pipeline that cannot change.
func TestLockPipelineInTxTakesTheSettingsLock(t *testing.T) {
	e := newStagesEnv(t)
	err := e.inTx(func(ctx context.Context, tx db.Tx) error {
		if err := e.svc.LockPipelineInTx(ctx, tx, e.co.ID); err != nil {
			return err
		}
		probe := testRunner(t).InTenantTx(ctx, e.co.ID, func(ctx context.Context, other db.Tx) error {
			_, err := other.Exec(ctx, `SELECT 1 FROM app.tenant_settings WHERE tenant_id = $1 FOR NO KEY UPDATE NOWAIT`, e.co.ID)
			return db.MapError(err)
		})
		if !errors.Is(probe, db.ErrUnavailable) { // 55P03 lock_not_available is classified as unavailable
			t.Errorf("a second lock attempt returned %v, want it refused because the pipeline is locked", probe)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// T-005-B204 (005/DD-3, INV-4, EXIST-5): the catalog items a quote names as origins are read in the caller's transaction, archived
// or not, with their reference price as it is now; an id of another company or of nothing is not in the result, and no id is nothing.
func TestCatalogItemsInTxForQuotes(t *testing.T) {
	e := newStagesEnv(t)
	other := newStagesEnv(t)
	ctx := context.Background()
	active, err := e.svc.CreateCatalogItem(ctx, e.co.Admin, settings.NewCatalogItem{Name: "Perfil", Unit: "unit",
		ReferencePrice: &settings.Money{AmountCents: 300, Currency: "USD"}}, e.meta)
	if err != nil {
		t.Fatal(err)
	}
	archived, err := e.svc.CreateCatalogItem(ctx, e.co.Admin, settings.NewCatalogItem{Name: "Discontinuado", Unit: "unit"}, e.meta)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.ArchiveCatalogItem(ctx, e.co.Admin, archived.ID, e.meta); err != nil {
		t.Fatal(err)
	}
	foreign, err := other.svc.CreateCatalogItem(ctx, other.co.Admin, settings.NewCatalogItem{Name: "Ajeno", Unit: "unit"}, other.meta)
	if err != nil {
		t.Fatal(err)
	}
	var got, none []settings.CatalogItem
	if err := e.inTx(func(ctx context.Context, tx db.Tx) (err error) {
		if got, err = e.svc.CatalogItemsInTx(ctx, tx, e.co.ID, []uuid.UUID{archived.ID, foreign.ID, active.ID, uuid.New()}); err != nil {
			return err
		}
		none, err = e.svc.CatalogItemsInTx(ctx, tx, e.co.ID, nil)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || len(none) != 0 {
		t.Fatalf("CatalogItemsInTx = %+v and %+v, want the two items of the company and nothing", got, none)
	}
	byID := map[uuid.UUID]settings.CatalogItem{got[0].ID: got[0], got[1].ID: got[1]}
	if a, ok := byID[active.ID]; !ok || a.Archived || *a.ReferencePrice != (settings.Money{AmountCents: 300, Currency: "USD"}) {
		t.Fatalf("active item = %+v", a)
	}
	if b, ok := byID[archived.ID]; !ok || !b.Archived {
		t.Fatalf("archived item = %+v", b)
	}
}

// T-005-B402 (002/DD-10, 005/FR-005): the custom names another module titles its documents with are the ones of the company, with the
// default ones until it changes them.
func TestLabelsInTxAreTheOnesOfTheCompany(t *testing.T) {
	e, other := newStagesEnv(t), newStagesEnv(t)
	read := func(e *stagesEnv) (got settings.Labels) {
		t.Helper()
		if err := e.inTx(func(ctx context.Context, tx db.Tx) (err error) {
			got, err = e.svc.LabelsInTx(ctx, tx, e.co.ID)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return got
	}
	defaults := read(e)
	if defaults.Quote.Singular != "Presupuesto" || defaults.Project.Singular == "" || defaults.Customer.Singular == "" {
		t.Fatalf("default names = %+v", defaults)
	}
	want := settings.Labels{Project: settings.EntityLabel{Singular: "Obra", Plural: "Obras", Gender: "feminine"},
		Customer: settings.EntityLabel{Singular: "Comitente", Plural: "Comitentes", Gender: "masculine"},
		Quote:    settings.EntityLabel{Singular: "Cotización", Plural: "Cotizaciones", Gender: "feminine"}}
	if _, err := e.svc.ReplaceLabels(context.Background(), e.co.Admin, want, e.meta); err != nil {
		t.Fatal(err)
	}
	if got := read(e); got != want {
		t.Fatalf("names = %+v, want %+v", got, want)
	}
	if got := read(other); got != defaults {
		t.Fatalf("names of another company = %+v", got)
	}
}
