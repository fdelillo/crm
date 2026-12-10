package project

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/textsearch"
	"github.com/fdelillo/crm/internal/project/store"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// maxProjectNumber is the largest integer a JSON number carries; the counter never goes past it (data-model §2.1).
const maxProjectNumber int64 = 1<<53 - 1

const (
	defaultListLimit = 20
	originNormal     = "normal"
	stageTypeOpen    = "open" // the type of a stage that is still being worked
)

func storedInstant(t time.Time) time.Time { return t.UTC().Truncate(time.Microsecond) }

func textColumn(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func textFrom(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func dateFrom(d pgtype.Date) *string {
	if !d.Valid {
		return nil
	}
	s := d.Time.Format(time.DateOnly)
	return &s
}

func isNotFound(err error) bool { return errors.Is(db.MapError(err), db.ErrNotFound) }

// Create adds a normal project in the first active stage of the pipeline, with its initial stage event and its audit, in one
// transaction. The locks go in the order of the design (004/DD-4): pipeline, customer (party then role), counter. A command
// already created is answered again with the same project and no new number, even if the customer was archived since; the same
// request id with another actor or another content is ErrRequestConflict.
// T-004-B102 (004/US-1.1, FR-001, FR-008, FR-013, DD-4, INV-1, INV-2, INV-3)
func (s *Service) Create(ctx context.Context, p authz.Principal, in NewProject, meta RequestMeta) (Project, error) {
	if !authz.Can(p.Role, authz.ProjectsManage) {
		return Project{}, authz.ErrForbidden
	}
	norm, fields := normalizeNewProject(in)
	if fields != nil {
		return Project{}, fields
	}
	hash := commandHash(p.TenantID, p.UserID, norm)
	id, err := uuid.NewV7()
	if err != nil {
		return Project{}, fmt.Errorf("project: new project id: %w", err)
	}
	var out Project
	err = s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		if row, found, err := s.findRequest(ctx, q, p, norm.RequestID, hash); err != nil || found {
			if err != nil {
				return err
			}
			out, err = s.one(ctx, tx, p, row)
			return err
		}
		if err := s.d.Pipeline.LockPipelineInTx(ctx, tx, p.TenantID); err != nil {
			return fmt.Errorf("project: lock pipeline: %w", err)
		}
		if err := s.d.Customers.RequireActiveCustomerInTx(ctx, tx, p.TenantID, norm.CustomerID); err != nil {
			switch {
			case errors.Is(err, party.ErrNotFound):
				return ErrNotFound
			case errors.Is(err, party.ErrCustomerUnavailable):
				return ErrInvalidState
			}
			return fmt.Errorf("project: require customer: %w", err)
		}
		if err := q.EnsureProjectCounter(ctx, p.TenantID); err != nil {
			return fmt.Errorf("project: ensure counter: %w", db.MapError(err))
		}
		counter, err := q.LockProjectCounter(ctx, p.TenantID)
		if err != nil {
			return fmt.Errorf("project: lock counter: %w", db.MapError(err))
		}
		// The same command may have committed while this one waited for the locks.
		if row, found, err := s.findRequest(ctx, q, p, norm.RequestID, hash); err != nil || found {
			if err != nil {
				return err
			}
			out, err = s.one(ctx, tx, p, row)
			return err
		}
		if counter.LastNumber >= maxProjectNumber {
			return ErrInvalidState
		}
		stage, err := s.d.Pipeline.InitialStageInTx(ctx, tx, p.TenantID)
		if err != nil {
			return fmt.Errorf("project: initial stage: %w", err)
		}
		now := storedInstant(s.d.Clock.Now())
		number := counter.LastNumber + 1
		if err := q.AdvanceProjectCounter(ctx, store.AdvanceProjectCounterParams{TenantID: p.TenantID, LastNumber: number, Now: now}); err != nil {
			return fmt.Errorf("project: advance counter: %w", db.MapError(err))
		}
		params := store.InsertProjectParams{ID: id, TenantID: p.TenantID, Number: number, Name: norm.Name, SearchName: textsearch.Fold(norm.Name),
			CustomerID: norm.CustomerID, StageID: stage.ID, Currency: norm.Currency, Address: textColumn(norm.Address),
			Description: textColumn(norm.Description), Origin: originNormal, RequestID: norm.RequestID, RequestActorID: p.UserID,
			RequestHash: hash, Now: now}
		if norm.Address != nil {
			params.SearchAddress = pgtype.Text{String: textsearch.Fold(*norm.Address), Valid: true}
		}
		if norm.EstimatedDeliveryDate != nil {
			day, _ := time.Parse(time.DateOnly, *norm.EstimatedDeliveryDate) // validated by normalizeNewProject
			params.EstimatedDeliveryDate = pgtype.Date{Time: day, Valid: true}
		}
		row, err := q.InsertProject(ctx, params)
		if err != nil {
			return fmt.Errorf("project: insert project: %w", db.MapError(err))
		}
		if err := q.InsertProjectStageChange(ctx, store.InsertProjectStageChangeParams{TenantID: p.TenantID, ProjectID: row.ID, ToStageID: stage.ID,
			ToName: stage.Name, ToType: string(stage.Type), ActorUserID: p.UserID, Now: now}); err != nil {
			return fmt.Errorf("project: insert stage change: %w", db.MapError(err))
		}
		if err := s.d.Audit.Record(ctx, tx, audit.Entry{TenantID: p.TenantID, ActorUserID: &p.UserID, Action: "project.created",
			TargetType: "project", TargetID: &row.ID, Data: map[string]any{"origin": originNormal, "currency": norm.Currency},
			IP: meta.IP, UserAgent: meta.UserAgent}); err != nil {
			return fmt.Errorf("project: audit created: %w", err)
		}
		out, err = s.one(ctx, tx, p, row)
		return err
	})
	if err != nil {
		return Project{}, err
	}
	return out, nil
}

// findRequest looks up the project a request id already created. A project of another actor or another hash is
// ErrRequestConflict: the id is taken.
func (s *Service) findRequest(ctx context.Context, q *store.Queries, p authz.Principal, requestID uuid.UUID, hash string) (store.AppProject, bool, error) {
	row, err := q.FindProjectByRequest(ctx, store.FindProjectByRequestParams{TenantID: p.TenantID, RequestID: requestID})
	if err != nil {
		if isNotFound(err) {
			return store.AppProject{}, false, nil
		}
		return store.AppProject{}, false, fmt.Errorf("project: find request: %w", db.MapError(err))
	}
	if row.RequestActorID != p.UserID || row.RequestHash != hash {
		return store.AppProject{}, false, ErrRequestConflict
	}
	return row, true, nil
}

// Get returns a project of the company, archived or not. One that does not exist or is another company's is ErrNotFound.
// T-004-B102 (004/US-1.4, FR-007)
func (s *Service) Get(ctx context.Context, p authz.Principal, id uuid.UUID) (Project, error) {
	if !authz.Can(p.Role, authz.ProjectsManage) {
		return Project{}, authz.ErrForbidden
	}
	var out Project
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		row, err := store.New(tx).GetProject(ctx, store.GetProjectParams{TenantID: p.TenantID, ID: id})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("project: get project: %w", db.MapError(err))
		}
		out, err = s.one(ctx, tx, p, row)
		return err
	})
	if err != nil {
		return Project{}, err
	}
	return out, nil
}

// Exists reports ErrNotFound unless the project belongs to the company of the caller: the membership check that goes before
// every route of a project that is not implemented yet answers (004/DD-13).
// T-004-B106 (004/FR-012, DD-13)
func (s *Service) Exists(ctx context.Context, p authz.Principal, id uuid.UUID) error {
	return s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if _, err := store.New(tx).GetProject(ctx, store.GetProjectParams{TenantID: p.TenantID, ID: id}); err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("project: check project: %w", db.MapError(err))
		}
		return nil
	})
}

// List returns a page of projects ordered by number, newest first. The customers and the stages of the page are read in
// one query each, not one per row.
// T-004-B102 (004/US-1.5, FR-007, DD-7)
func (s *Service) List(ctx context.Context, p authz.Principal, f ListFilter) (Page, error) {
	if !authz.Can(p.Role, authz.ProjectsManage) {
		return Page{}, authz.ErrForbidden
	}
	if f.Limit <= 0 {
		f.Limit = defaultListLimit
	}
	if f.Status == "" {
		f.Status = "all"
	}
	if f.Archived == "" {
		f.Archived = "exclude"
	}
	term := parseSearchTerm(f.Query)
	var page Page
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		loc, err := s.d.Locations.LocationInTx(ctx, tx, p.TenantID)
		if err != nil {
			return fmt.Errorf("project: company location: %w", err)
		}
		catalog, err := s.d.Pipeline.StageCatalogInTx(ctx, tx, p.TenantID)
		if err != nil {
			return fmt.Errorf("project: stage catalog: %w", err)
		}
		open, closed := []uuid.UUID{}, []uuid.UUID{}
		stageByID := make(map[uuid.UUID]settings.StageReference, len(catalog))
		for _, st := range catalog {
			stageByID[st.ID] = st
			if st.Type == stageTypeOpen {
				open = append(open, st.ID)
			} else {
				closed = append(closed, st.ID)
			}
		}
		now := s.d.Clock.Now() // the one reading of the clock: the filter and the sheets use the same local day
		args := store.ListProjectsParams{TenantID: p.TenantID, OpenStageIds: open, ClosedStageIds: closed, HasQuery: term.Has, Pattern: term.Pattern, HasNumber: term.HasNumber, Number: term.Number,
			Status: f.Status, Archived: f.Archived, Overdue: f.Overdue, Today: localDay(now, loc),
			RowLimit: int32(f.Limit + 1), RowOffset: int32(f.Offset)}
		if f.CustomerID != nil {
			args.HasCustomer, args.CustomerID = true, *f.CustomerID
		}
		if f.StageID != nil {
			args.HasStage, args.StageID = true, *f.StageID
		}
		rows, err := store.New(tx).ListProjects(ctx, args)
		if err != nil {
			return fmt.Errorf("project: list projects: %w", db.MapError(err))
		}
		if len(rows) > f.Limit {
			page.HasMore, rows = true, rows[:f.Limit]
		}
		page.Items, err = s.many(ctx, tx, p, rows, now.In(loc).Format(time.DateOnly), stageByID)
		return err
	})
	if err != nil {
		return Page{}, err
	}
	return page, nil
}

// localDay is the calendar day it is at that instant in the company's zone, as a date.
func localDay(now time.Time, loc *time.Location) pgtype.Date {
	y, m, d := now.In(loc).Date()
	return pgtype.Date{Time: time.Date(y, m, d, 0, 0, 0, 0, time.UTC), Valid: true}
}

func (s *Service) one(ctx context.Context, tx db.Tx, p authz.Principal, row store.AppProject) (Project, error) {
	loc, err := s.d.Locations.LocationInTx(ctx, tx, p.TenantID)
	if err != nil {
		return Project{}, fmt.Errorf("project: company location: %w", err)
	}
	stages, err := s.d.Pipeline.StagesInTx(ctx, tx, p.TenantID, []uuid.UUID{row.StageID})
	if err != nil {
		return Project{}, fmt.Errorf("project: stage of the project: %w", err)
	}
	stageByID := make(map[uuid.UUID]settings.StageReference, len(stages))
	for _, st := range stages {
		stageByID[st.ID] = st
	}
	items, err := s.many(ctx, tx, p, []store.AppProject{row}, s.d.Clock.Now().In(loc).Format(time.DateOnly), stageByID)
	if err != nil {
		return Project{}, err
	}
	return items[0], nil
}

// many resolves the customers of the rows in one query and builds the sheets with the stages and the local day the caller read
// once, so what the sheets say is what the filters of the same operation used.
func (s *Service) many(ctx context.Context, tx db.Tx, p authz.Principal, rows []store.AppProject, day string, stageByID map[uuid.UUID]settings.StageReference) ([]Project, error) {
	if len(rows) == 0 {
		return []Project{}, nil
	}
	var customerIDs []uuid.UUID
	for _, r := range rows {
		customerIDs = append(customerIDs, r.CustomerID)
	}
	customers, err := s.d.Customers.CustomerSummariesInTx(ctx, tx, p.TenantID, dedupe(customerIDs))
	if err != nil {
		return nil, fmt.Errorf("project: customers of the page: %w", err)
	}
	customerByID := make(map[uuid.UUID]party.CustomerReference, len(customers))
	for _, c := range customers {
		customerByID[c.ID] = c
	}
	caps := s.capabilities(p)
	out := make([]Project, len(rows))
	for i, r := range rows {
		customer, okC := customerByID[r.CustomerID]
		stage, okS := stageByID[r.StageID]
		if !okC || !okS {
			// The composite keys guarantee both exist: a miss is a broken invariant, never something to hide.
			return nil, fmt.Errorf("project: project %s points at a customer or stage that is not in the company", r.ID)
		}
		date := dateFrom(r.EstimatedDeliveryDate)
		out[i] = Project{ID: r.ID, Number: r.Number, Name: r.Name, Customer: customer, Stage: stage, Currency: r.Currency,
			Address: textFrom(r.Address), EstimatedDeliveryDate: date, Description: textFrom(r.Description), Origin: r.Origin,
			Revision: r.Revision, Archived: r.ArchivedAt != nil, Closed: stage.Type != stageTypeOpen,
			DeliveryOverdue: date != nil && *date < day && stage.Type == stageTypeOpen && r.ArchivedAt == nil,
			Capabilities:    caps, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
	}
	return out, nil
}

func dedupe(ids []uuid.UUID) []uuid.UUID {
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	return slices.Compact(ids)
}

// capabilities is what the caller can do over a project: a function that is installed and that the role allows. With the
// unavailable providers of this phase every one is false; false never means an amount of zero (004/INV-8).
func (s *Service) capabilities(p authz.Principal) Capabilities {
	finance, costs := s.d.Finance.Available(), s.d.Costs.Available()
	return Capabilities{
		FinancialSummary:  finance && authz.Can(p.Role, authz.BalancesView),
		AdjustmentHistory: finance && authz.Can(p.Role, authz.BalancesView),
		Adjustments:       finance && authz.Can(p.Role, authz.FinancialOperationsManage),
		PaymentSchedule:   finance && authz.Can(p.Role, authz.BalancesView),
		Costs:             costs && authz.Can(p.Role, authz.ProjectCostsView),
	}
}
