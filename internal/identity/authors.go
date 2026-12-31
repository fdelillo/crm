package identity

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/identity/store"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

type AuthorReference struct {
	ID   uuid.UUID
	Name string
}

// AuthorNamesInTx is AuthorsInTx for the modules that declare their own port and do not import identity: only the names, by id.
func (s *Service) AuthorNamesInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	authors, err := s.AuthorsInTx(ctx, tx, tenantID, ids)
	if err != nil {
		return nil, err
	}
	names := make(map[uuid.UUID]string, len(authors))
	for id, author := range authors {
		names[id] = author.Name
	}
	return names, nil
}

// AuthorsInTx resolves historical authors, including inactive users, without returning email or credentials.
func (s *Service) AuthorsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]AuthorReference, error) {
	unique := make([]uuid.UUID, 0, len(ids))
	seen := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	result := make(map[uuid.UUID]AuthorReference, len(unique))
	q := store.New(tx)
	for start := 0; start < len(unique); start += 1000 {
		end := min(start+1000, len(unique))
		rows, err := q.GetAuthors(ctx, store.GetAuthorsParams{TenantID: tenantID, Ids: unique[start:end]})
		if err != nil {
			return nil, fmt.Errorf("identity: read author batch: %w", db.MapError(err))
		}
		for _, row := range rows {
			name := row.Name.String
			if !row.Name.Valid || name == "" {
				name = "Usuario"
			}
			result[row.ID] = AuthorReference{ID: row.ID, Name: name}
		}
	}
	if len(result) != len(unique) {
		return nil, fmt.Errorf("identity: historical author missing: %w", db.ErrNotFound)
	}
	return result, nil
}
