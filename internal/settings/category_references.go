package settings

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/settings/store"
	"github.com/google/uuid"
)

// CategoriesInTx resolves current labels for historical category IDs, including archived categories, without taking locks.
func (s *Service) CategoriesInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]Category, error) {
	unique := make([]uuid.UUID, 0, len(ids))
	seen := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	result := make(map[uuid.UUID]Category, len(unique))
	q := store.New(tx)
	for start := 0; start < len(unique); start += 1000 {
		end := min(start+1000, len(unique))
		rows, err := q.GetCategoriesByIDs(ctx, store.GetCategoriesByIDsParams{TenantID: tenantID, Ids: unique[start:end]})
		if err != nil {
			return nil, fmt.Errorf("settings: read category references: %w", db.MapError(err))
		}
		for _, row := range rows {
			category := Category{ID: row.ID, Name: row.Name, Type: CategoryType(row.Type), Archived: row.ArchivedAt != nil}
			if row.SystemKey.Valid {
				key := SystemKey(row.SystemKey.String)
				category.SystemKey = &key
			}
			result[row.ID] = category
		}
	}
	if len(result) != len(unique) {
		return nil, fmt.Errorf("settings: historical category missing: %w", db.ErrNotFound)
	}
	return result, nil
}

// LockCategoriesInTx locks categories in UUID order before the caller takes CashBook.
func (s *Service) LockCategoriesInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]Category, error) {
	unique := make([]uuid.UUID, 0, len(ids))
	seen := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		if _, exists := seen[id]; !exists {
			seen[id] = struct{}{}
			unique = append(unique, id)
		}
	}
	if len(unique) > 1000 {
		return nil, fmt.Errorf("settings: category lock batch exceeds 1000")
	}
	rows, err := store.New(tx).LockCategoriesByIDs(ctx, store.LockCategoriesByIDsParams{TenantID: tenantID, Ids: unique})
	if err != nil {
		return nil, fmt.Errorf("settings: lock category references: %w", db.MapError(err))
	}
	result := make(map[uuid.UUID]Category, len(rows))
	for _, row := range rows {
		category := categoryFromRow(row)
		result[row.ID] = category
	}
	return result, nil
}
