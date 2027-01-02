package settings

import (
	"context"
	"errors"
	"fmt"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/settings/store"
	"github.com/google/uuid"
)

// LockCategoryForPurchaseInTx locks a category before a supplier role lock and reports its current state.
func (s *Service) LockCategoryForPurchaseInTx(ctx context.Context, tx db.Tx, tenantID, id uuid.UUID) (Category, error) {
	row, err := store.New(tx).LockCategory(ctx, store.LockCategoryParams{TenantID: tenantID, ID: id})
	if err != nil {
		return Category{}, db.MapError(err)
	}
	return categoryFromRow(row), nil
}

// CategoryForPurchaseInTx reads the current category label for a private purchase response.
func (s *Service) CategoryForPurchaseInTx(ctx context.Context, tx db.Tx, tenantID, id uuid.UUID) (Category, error) {
	rows, err := store.New(tx).ListCategories(ctx, store.ListCategoriesParams{TenantID: tenantID, IncludeArchived: true})
	if err != nil {
		return Category{}, db.MapError(err)
	}
	for _, row := range rows {
		if row.ID == id {
			return categoryFromRow(row), nil
		}
	}
	return Category{}, db.ErrNotFound
}

// CategoriesForPurchaseInTx reads labels for a purchase page in one settings-owned query.
func (s *Service) CategoriesForPurchaseInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]Category, error) {
	rows, err := store.New(tx).ListCategoriesByIDs(ctx, store.ListCategoriesByIDsParams{TenantID: tenantID, Ids: ids})
	if err != nil {
		return nil, db.MapError(err)
	}
	result := make(map[uuid.UUID]Category, len(rows))
	for _, row := range rows {
		result[row.ID] = categoryFromRow(row)
	}
	return result, nil
}

// SystemCategoryInTx reads one active system category by its immutable key. Callers may use
// the returned id in the same transaction without locking the category: system categories
// cannot be archived and their key/type are immutable.
func (s *Service) SystemCategoryInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, key SystemKey) (Category, error) {
	rows, err := store.New(tx).ListCategories(ctx, store.ListCategoriesParams{
		TenantID: tenantID, IncludeArchived: false,
	})
	if err != nil {
		return Category{}, fmt.Errorf("settings: list system category: %w", db.MapError(err))
	}
	for _, row := range rows {
		if row.SystemKey.Valid && row.SystemKey.String == string(key) {
			return categoryFromRow(row), nil
		}
	}
	return Category{}, ErrSystemCategoryMissing
}

// StageReference is a pipeline stage as another module reads it: a snapshot of its current values, whether it is
// still in the pipeline (Active) or was retired logically. It carries no store type.
type StageReference struct {
	ID       uuid.UUID
	Name     string
	Type     StageType
	Color    Color
	Position int // among the active stages; the last position a retired stage had
	Active   bool
}

// errNoActiveStage means the company has no active stage: the pipeline invariant of 002 (INV-2) is broken. It is
// not a client error, so it is nobody's 4xx.
var errNoActiveStage = errors.New("settings: the pipeline has no active stage")

func referenceOf(r store.AppStage) StageReference {
	return StageReference{ID: r.ID, Name: r.Name, Type: StageType(r.Type), Color: Color(r.Color), Position: int(r.Position), Active: r.DeletedAt == nil}
}

func referencesOf(rows []store.AppStage) []StageReference {
	out := make([]StageReference, len(rows))
	for i, r := range rows {
		out[i] = referenceOf(r)
	}
	return out
}

// LockPipelineInTx takes the lock that serializes the writes of the pipeline of the company (002/DD-5), in the
// caller's transaction. A module that is about to give a stage to something calls it first, so a stage cannot be
// retired or changed under it (004/DD-4: it comes before every other lock).
// T-004-B102 (004/DD-4, EXIST-3)
func (s *Service) LockPipelineInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID) error {
	return lockTenantSettings(ctx, store.New(tx), tenantID)
}

// StagesInTx reads the stages with the given ids, active or retired, ordered by position and id. An id that is not a
// stage of the company is not in the result: the caller decides what that means.
// T-004-B102 (004/FR-007, DD-7)
func (s *Service) StagesInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) ([]StageReference, error) {
	if len(ids) == 0 {
		return []StageReference{}, nil
	}
	rows, err := store.New(tx).ListStagesByIDs(ctx, store.ListStagesByIDsParams{TenantID: tenantID, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("settings: list stages by id: %w", db.MapError(err))
	}
	return referencesOf(rows), nil
}

// StageCatalogInTx reads every stage of the company, retired ones included, ordered by position and id. The list of
// projects uses it to know which stages are open and which are closed.
// T-004-B102 (004/DD-7)
func (s *Service) StageCatalogInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID) ([]StageReference, error) {
	rows, err := store.New(tx).ListAllStages(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("settings: list all stages: %w", db.MapError(err))
	}
	return referencesOf(rows), nil
}

// InitialStageInTx is the first active stage of the pipeline, where a new project starts (002/INV-2: it is open).
// T-004-B102 (004/BR-03, US-1.1)
func (s *Service) InitialStageInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID) (StageReference, error) {
	stages, err := listActiveStages(ctx, store.New(tx), tenantID)
	if err != nil {
		return StageReference{}, err
	}
	if len(stages) == 0 {
		return StageReference{}, errNoActiveStage
	}
	first := stages[0]
	return StageReference{ID: first.ID, Name: first.Name, Type: first.Type, Color: first.Color, Position: first.Position, Active: true}, nil
}

// QuoteDefaultsInTx reads the default validity and terms of a quote in the caller's transaction, with no lock: a new quote copies
// them before it takes the locks of the counter and of the project, and the copy never changes when the defaults do (005/INV-4).
// T-005-B102 (005/plan §4.2, §7, DD-9)
func (s *Service) QuoteDefaultsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID) (QuoteDefaults, error) {
	row, err := readTenantSettings(ctx, store.New(tx), tenantID)
	if err != nil {
		return QuoteDefaults{}, err
	}
	return quoteDefaultsFromRow(row), nil
}

// LabelsInTx reads the custom names of the company in the caller's transaction, with no lock: the documents of the quotes are titled
// with them (002/P-3: the PDF uses them from 005).
// T-005-B402 (002/DD-10, 005/FR-005)
func (s *Service) LabelsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID) (Labels, error) {
	row, err := readTenantSettings(ctx, store.New(tx), tenantID)
	if err != nil {
		return Labels{}, err
	}
	return labelsFromRow(row), nil
}

// CatalogItemsInTx reads the catalog items with the given ids, archived or not, in the caller's transaction and with no lock: a
// quote reads the origins of its lines before it locks its project, and never again after it (005/DD-3, EXIST-5). An id that is not
// a catalog item of the company is not in the result: the caller decides what that means. Nothing is copied from them: the lines
// carry their own description, unit and final price (005/INV-4).
// T-005-B204 (005/DD-3, INV-4, EXIST-5)
func (s *Service) CatalogItemsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) ([]CatalogItem, error) {
	if len(ids) == 0 {
		return []CatalogItem{}, nil
	}
	rows, err := store.New(tx).ListCatalogItemsByIDs(ctx, store.ListCatalogItemsByIDsParams{TenantID: tenantID, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("settings: list catalog items by id: %w", db.MapError(err))
	}
	out := make([]CatalogItem, len(rows))
	for i, r := range rows {
		out[i] = catalogItemFromRow(r)
	}
	return out, nil
}
