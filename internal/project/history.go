package project

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project/store"
	"github.com/google/uuid"
)

// unnamedAuthor is shown for a user that never had a name: the history still says someone did it, never an email.
const unnamedAuthor = "-"

// authorsOf resolves the authors of a page in one query, deactivated users included.
func (s *Service) authorsOf(ctx context.Context, q *store.Queries, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]Author, error) {
	authors := map[uuid.UUID]Author{}
	if len(ids) == 0 {
		return authors, nil
	}
	rows, err := q.ListAuthors(ctx, store.ListAuthorsParams{TenantID: tenantID, Ids: dedupe(ids)})
	if err != nil {
		return nil, fmt.Errorf("project: list authors: %w", db.MapError(err))
	}
	for _, r := range rows {
		name := r.Name
		if name == "" {
			name = unnamedAuthor
		}
		authors[r.ID] = Author{ID: r.ID, Name: name}
	}
	return authors, nil
}

func authorOf(authors map[uuid.UUID]Author, id uuid.UUID) (Author, error) {
	a, ok := authors[id]
	if !ok {
		// The composite foreign key guarantees the user exists in the company: a miss is a broken invariant, never hidden.
		return Author{}, fmt.Errorf("project: author %s of a change is not a user of the company", id)
	}
	return a, nil
}

// visibleProject reads a project of the company with no lock: ErrNotFound for one that does not exist or is another company's.
func (s *Service) visibleProject(ctx context.Context, q *store.Queries, tenantID, id uuid.UUID) (store.AppProject, error) {
	row, err := q.GetProject(ctx, store.GetProjectParams{TenantID: tenantID, ID: id})
	if err != nil {
		if isNotFound(err) {
			return store.AppProject{}, ErrNotFound
		}
		return store.AppProject{}, fmt.Errorf("project: get project: %w", db.MapError(err))
	}
	return row, nil
}

func (s *Service) requireVisibleProject(ctx context.Context, q *store.Queries, tenantID, id uuid.UUID) error {
	_, err := s.visibleProject(ctx, q, tenantID, id)
	return err
}

// pageRows drops the extra row a page is read with, the one that tells there is another page.
func pageRows[T any](rows []T, limit int) ([]T, bool) {
	if len(rows) > limit {
		return rows[:limit], true
	}
	return rows, false
}

// StageHistory is a page of the stage events of a project, newest first, the creation event included (its From is nil), with
// the names the stages had when they happened and the author of each. Archived projects are read too.
// T-004-B202 (004/US-1.3, FR-002, DD-3, INV-5)
func (s *Service) StageHistory(ctx context.Context, p authz.Principal, id uuid.UUID, paging Paging) (StageChangePage, error) {
	if !authz.Can(p.Role, authz.ProjectsManage) {
		return StageChangePage{}, authz.ErrForbidden
	}
	paging = normalizePaging(paging)
	page := StageChangePage{Items: []StageChange{}}
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		if err := s.requireVisibleProject(ctx, q, p.TenantID, id); err != nil {
			return err
		}
		rows, err := q.ListProjectStageChanges(ctx, store.ListProjectStageChangesParams{TenantID: p.TenantID, ProjectID: id,
			RowLimit: int32(paging.Limit + 1), RowOffset: int32(paging.Offset)})
		if err != nil {
			return fmt.Errorf("project: list stage changes: %w", db.MapError(err))
		}
		rows, page.HasMore = pageRows(rows, paging.Limit)
		ids := make([]uuid.UUID, len(rows))
		for i, r := range rows {
			ids[i] = r.ActorUserID
		}
		authors, err := s.authorsOf(ctx, q, p.TenantID, ids)
		if err != nil {
			return err
		}
		for _, r := range rows {
			author, err := authorOf(authors, r.ActorUserID)
			if err != nil {
				return err
			}
			change := StageChange{ID: r.ID, To: StageSnapshot{ID: r.ToStageID, Name: r.ToName, Type: r.ToType}, Author: author, CreatedAt: r.CreatedAt.UTC()}
			if r.FromStageID.Valid {
				change.From = &StageSnapshot{ID: r.FromStageID.UUID, Name: r.FromName.String, Type: r.FromType.String}
			}
			page.Items = append(page.Items, change)
		}
		return nil
	})
	if err != nil {
		return StageChangePage{}, err
	}
	return page, nil
}

// CurrencyHistory is a page of the effective changes of the currency of a project, newest first, with the previous and the new
// currency, the internal reason and the author. A project that never changed currency has an empty page, not an error.
// T-004-B202 (004/FR-016, DD-5)
func (s *Service) CurrencyHistory(ctx context.Context, p authz.Principal, id uuid.UUID, paging Paging) (CurrencyChangePage, error) {
	if !authz.Can(p.Role, authz.ProjectsManage) {
		return CurrencyChangePage{}, authz.ErrForbidden
	}
	paging = normalizePaging(paging)
	page := CurrencyChangePage{Items: []CurrencyChange{}}
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		if err := s.requireVisibleProject(ctx, q, p.TenantID, id); err != nil {
			return err
		}
		rows, err := q.ListProjectCurrencyChanges(ctx, store.ListProjectCurrencyChangesParams{TenantID: p.TenantID, ProjectID: id,
			RowLimit: int32(paging.Limit + 1), RowOffset: int32(paging.Offset)})
		if err != nil {
			return fmt.Errorf("project: list currency changes: %w", db.MapError(err))
		}
		rows, page.HasMore = pageRows(rows, paging.Limit)
		ids := make([]uuid.UUID, len(rows))
		for i, r := range rows {
			ids[i] = r.ActorUserID
		}
		authors, err := s.authorsOf(ctx, q, p.TenantID, ids)
		if err != nil {
			return err
		}
		for _, r := range rows {
			author, err := authorOf(authors, r.ActorUserID)
			if err != nil {
				return err
			}
			page.Items = append(page.Items, CurrencyChange{ID: r.ID, ProjectID: r.ProjectID, ProjectRevision: r.ProjectRevision, From: r.FromCurrency,
				To: r.ToCurrency, Reason: r.Reason, Author: author, CreatedAt: r.CreatedAt.UTC()})
		}
		return nil
	})
	if err != nil {
		return CurrencyChangePage{}, err
	}
	return page, nil
}

// normalizePaging gives the default page to a zero limit; the HTTP layer has already validated the ranges of the contract.
func normalizePaging(p Paging) Paging {
	if p.Limit <= 0 {
		p.Limit = defaultListLimit
	}
	return p
}
