package project_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
)

type noRunner struct{}

func (noRunner) InTenantTx(context.Context, uuid.UUID, func(context.Context, db.Tx) error) error {
	return nil
}

func (noRunner) InSystemTx(context.Context, db.SystemRole, func(context.Context, db.Tx) error) error {
	return nil
}

type noPipeline struct{}

func (noPipeline) LockPipelineInTx(context.Context, db.Tx, uuid.UUID) error { return nil }
func (noPipeline) InitialStageInTx(context.Context, db.Tx, uuid.UUID) (settings.StageReference, error) {
	return settings.StageReference{}, nil
}
func (noPipeline) StageCatalogInTx(context.Context, db.Tx, uuid.UUID) ([]settings.StageReference, error) {
	return nil, nil
}
func (noPipeline) StagesInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]settings.StageReference, error) {
	return nil, nil
}

type noCustomers struct{}

func (noCustomers) RequireActiveCustomerInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) error {
	return nil
}
func (noCustomers) CustomerSummariesInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]party.CustomerReference, error) {
	return nil, nil
}

type noLocations struct{}

func (noLocations) LocationInTx(context.Context, db.Tx, uuid.UUID) (*time.Location, error) {
	return time.UTC, nil
}

type noStorage struct{}

func (noStorage) Put(context.Context, string, io.Reader, int64, string) error { return nil }
func (noStorage) Get(context.Context, string) (io.ReadCloser, objectstore.ObjectInfo, error) {
	return nil, objectstore.ObjectInfo{}, objectstore.ErrNotFound
}
func (noStorage) Delete(context.Context, string) error { return nil }

type installedFinance struct{ project.UnavailableFinance }

func (installedFinance) Available() bool { return true }

func validDeps() project.Deps {
	return project.Deps{Runner: noRunner{}, Audit: audit.NewRecorder(), Clock: clock.Real{}, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Pipeline: noPipeline{}, Customers: noCustomers{}, Locations: noLocations{}, Finance: project.UnavailableFinance{}, Costs: project.UnavailableCosts{},
		Links: project.NoCommercialLinks{}, Storage: noStorage{}}
}

// T-004-B202 (004/DD-2, DD-5): a missing collaborator fails when the service is built, not on the first request; and a
// deployment that has a ledger but kept the "no links" guard does not start: with money installed, "no links" is not a fact.
func TestNewServiceRefusesAnIncompleteComposition(t *testing.T) {
	if project.NewService(validDeps()) == nil {
		t.Fatal("NewService returned nil with valid dependencies")
	}
	for name, mutate := range map[string]func(*project.Deps){
		"runner":    func(d *project.Deps) { d.Runner = nil },
		"audit":     func(d *project.Deps) { d.Audit = nil },
		"clock":     func(d *project.Deps) { d.Clock = nil },
		"logger":    func(d *project.Deps) { d.Logger = nil },
		"pipeline":  func(d *project.Deps) { d.Pipeline = nil },
		"customers": func(d *project.Deps) { d.Customers = nil },
		"locations": func(d *project.Deps) { d.Locations = nil },
		"finance":   func(d *project.Deps) { d.Finance = nil },
		"costs":     func(d *project.Deps) { d.Costs = nil },
		"links":     func(d *project.Deps) { d.Links = nil },
		"storage":   func(d *project.Deps) { d.Storage = nil },
		"an installed ledger with no commercial links guard": func(d *project.Deps) { d.Finance = installedFinance{} },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("NewService did not panic")
				}
			}()
			d := validDeps()
			mutate(&d)
			project.NewService(d)
		})
	}
	d := validDeps()
	d.Finance = installedFinance{}
	d.Links = noopLinks{}
	if project.NewService(d) == nil {
		t.Fatal("an installed ledger with its own guard must be accepted")
	}
}

type noopLinks struct{ project.NoCommercialLinks }
