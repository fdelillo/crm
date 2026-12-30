package cash

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/cash/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

func (s *Service) addAllocationsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, movements []CashMovement) error {
	if len(movements) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(movements))
	index := make(map[uuid.UUID]int, len(movements))
	for i := range movements {
		ids = append(ids, movements[i].ID)
		index[movements[i].ID] = i
		movements[i].Allocations = []Allocation{}
	}
	rows, err := store.New(tx).ListCashCostAllocationsForMovementIDs(ctx, store.ListCashCostAllocationsForMovementIDsParams{TenantID: tenantID, MovementIds: ids})
	if err != nil {
		return fmt.Errorf("cash: read cost allocations: %w", db.MapError(err))
	}
	projectIDs := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		projectIDs = append(projectIDs, row.ProjectID)
	}
	projects, err := s.projectLabelsInTx(ctx, tx, tenantID, projectIDs)
	if err != nil {
		return fmt.Errorf("cash: allocation project labels: %w", err)
	}
	for _, row := range rows {
		label, found := projects[row.ProjectID]
		if !found {
			return operation.ErrIntegrity
		}
		at, found := index[row.MovementID]
		if !found {
			return operation.ErrIntegrity
		}
		var points *int32
		if row.BasisPoints.Valid {
			value := row.BasisPoints.Int32
			points = &value
		}
		movements[at].Allocations = append(movements[at].Allocations, Allocation{
			ID: row.ID, ProjectID: row.ProjectID, Project: ProjectReference{ID: label.ID, Number: label.Number, Name: label.Name, Archived: label.Archived},
			Amount: Money{AmountCents: row.AmountCents, Currency: row.AmountCurrency}, Mode: row.Mode, BasisPoints: points,
		})
	}
	return nil
}
