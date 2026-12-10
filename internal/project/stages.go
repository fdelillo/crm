package project

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project/store"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// MoveStage puts a project in another active stage of the pipeline, or reopens it, and leaves the event of the change with the
// names of both stages as they are now. The pipeline is locked first, the one retiring a stage waits for, then the customer when
// the move reopens a closed project, then the project; a revision that is not the current one, a project that changed while the
// locks were taken, an archived project and a retired destination are conflicts, and a destination that is not the company's is
// not found. The stage it is already in writes nothing. Closing is not blocked by money: it answers with a warning, from the
// ledger when there is one and saying it could not look when there is not.
// T-004-B202 (004/US-1.3, FR-002, FR-004, DD-3, DD-4, INV-3, INV-4, INV-6, INV-7)
func (s *Service) MoveStage(ctx context.Context, p authz.Principal, id uuid.UUID, expectedRevision int64, stageID uuid.UUID, meta RequestMeta) (Result, error) {
	if !authz.Can(p.Role, authz.ProjectsManage) {
		return Result{}, authz.ErrForbidden
	}
	if expectedRevision < 1 || expectedRevision > maxRevisionValue {
		return Result{}, FieldErrors{"expected_revision": "invalid_value"}
	}
	if stageID == uuid.Nil {
		return Result{}, FieldErrors{"stage_id": "invalid_value"}
	}
	var out Result
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		seen, err := q.GetProject(ctx, store.GetProjectParams{TenantID: p.TenantID, ID: id})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("project: get project: %w", db.MapError(err))
		}
		if err := requireNotArchived(seen); err != nil {
			return err
		}
		if seen.Revision != expectedRevision {
			return ErrInvalidState
		}
		if err := s.d.Pipeline.LockPipelineInTx(ctx, tx, p.TenantID); err != nil {
			return fmt.Errorf("project: lock pipeline: %w", err)
		}
		stages, err := s.d.Pipeline.StagesInTx(ctx, tx, p.TenantID, []uuid.UUID{seen.StageID, stageID})
		if err != nil {
			return fmt.Errorf("project: stages of the move: %w", err)
		}
		var from, to settings.StageReference
		var foundFrom, foundTo bool
		for _, st := range stages {
			if st.ID == seen.StageID {
				from, foundFrom = st, true
			}
			if st.ID == stageID {
				to, foundTo = st, true
			}
		}
		if !foundFrom {
			return fmt.Errorf("project: project %s points at a stage that is not in the company", id) // a broken invariant, never hidden
		}
		if !foundTo {
			return ErrNotFound
		}
		reopens := from.Type != settings.StageType(stageTypeOpen) && to.Type == settings.StageType(stageTypeOpen)
		if from.ID != to.ID && reopens {
			if err := s.requireCustomer(ctx, tx, p.TenantID, seen.CustomerID); err != nil {
				return err
			}
		}
		row, err := q.LockProject(ctx, store.LockProjectParams{TenantID: p.TenantID, ID: id})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("project: lock project: %w", db.MapError(err))
		}
		if err := requireNotArchived(row); err != nil {
			return err
		}
		if row.Revision != seen.Revision || row.StageID != seen.StageID || row.CustomerID != seen.CustomerID {
			return ErrInvalidState
		}
		if from.ID == to.ID {
			out.Project, err = s.one(ctx, tx, p, row)
			out.Warnings = []WarningCode{}
			return err
		}
		if !to.Active {
			return ErrInvalidState
		}
		now := storedInstant(s.d.Clock.Now())
		warnings, err := s.closingWarnings(ctx, tx, p, id, to)
		if err != nil {
			return err
		}
		updated, err := q.UpdateProjectStage(ctx, store.UpdateProjectStageParams{TenantID: p.TenantID, ID: id, StageID: to.ID, Now: now})
		if err != nil {
			return fmt.Errorf("project: update stage: %w", db.MapError(err))
		}
		if err := q.InsertProjectStageChange(ctx, store.InsertProjectStageChangeParams{TenantID: p.TenantID, ProjectID: id,
			FromStageID: uuid.NullUUID{UUID: from.ID, Valid: true}, ToStageID: to.ID, FromName: pgtype.Text{String: from.Name, Valid: true},
			FromType: pgtype.Text{String: string(from.Type), Valid: true}, ToName: to.Name, ToType: string(to.Type), ActorUserID: p.UserID, Now: now}); err != nil {
			return fmt.Errorf("project: insert stage change: %w", db.MapError(err))
		}
		if err := s.d.Audit.Record(ctx, tx, audit.Entry{TenantID: p.TenantID, ActorUserID: &p.UserID, Action: "project.stage_changed", TargetType: "project",
			TargetID: &id, Data: map[string]any{"from_stage_id": from.ID.String(), "to_stage_id": to.ID.String()}, IP: meta.IP, UserAgent: meta.UserAgent}); err != nil {
			return fmt.Errorf("project: audit stage changed: %w", err)
		}
		out.Project, err = s.one(ctx, tx, p, updated)
		out.Warnings = warnings
		return err
	})
	if err != nil {
		return Result{}, err
	}
	return out, nil
}

// closingWarnings is what a move to the stage says about money. Only a move into a closed stage warns: pending_balance when
// the ledger shows debt, nothing when it shows none, financial_unavailable when there is no ledger to ask. A ledger that is
// installed and fails is an error, not a missing warning (004/INV-8).
func (s *Service) closingWarnings(ctx context.Context, tx db.Tx, p authz.Principal, projectID uuid.UUID, to settings.StageReference) ([]WarningCode, error) {
	warnings := []WarningCode{}
	if string(to.Type) == stageTypeOpen {
		return warnings, nil
	}
	if !s.d.Finance.Available() {
		return append(warnings, WarningFinancialUnavailable), nil
	}
	snapshot, err := s.d.Finance.SnapshotInTx(ctx, tx, p, projectID)
	if err != nil {
		return nil, fmt.Errorf("project: balance of the project: %w", err)
	}
	if snapshot.Balance.AmountCents > 0 {
		warnings = append(warnings, WarningPendingBalance)
	}
	return warnings, nil
}
