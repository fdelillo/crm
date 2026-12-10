package project

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project/store"
	"github.com/google/uuid"
)

// Usage tells settings and party whether a project still points at a stage or at a customer. It reads only the projects of
// the company, in the transaction of the caller, with no lock: the caller already holds the lock of the pipeline or of the
// customer role, which is what serializes it with the creation and the move of a project (004/DD-4, EXIST-3, EXIST-4).
// It holds no state, so it can be built before the services that need it.
type Usage struct{}

// HasCurrentProjects says whether any project, archived or not, is in the stage right now. History alone does not count.
// T-004-B204 (004/DD-3, INV-4; implements settings.StageUsage)
func (Usage) HasCurrentProjects(ctx context.Context, tx db.Tx, tenantID, stageID uuid.UUID) (bool, error) {
	used, err := store.New(tx).StageHasProjects(ctx, store.StageHasProjectsParams{TenantID: tenantID, StageID: stageID})
	if err != nil {
		return false, fmt.Errorf("project: stage usage: %w", db.MapError(err))
	}
	return used, nil
}

// HasUnarchivedProjects says whether any project that is not archived, closed ones included, has the party as customer.
// T-004-B204 (004/DD-5, INV-4; implements party.RoleUsage)
func (Usage) HasUnarchivedProjects(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID) (bool, error) {
	used, err := store.New(tx).CustomerHasUnarchivedProjects(ctx, store.CustomerHasUnarchivedProjectsParams{TenantID: tenantID, CustomerID: partyID})
	if err != nil {
		return false, fmt.Errorf("project: customer usage: %w", db.MapError(err))
	}
	return used, nil
}
