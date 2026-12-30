package cash

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/google/uuid"
)

// ProjectLinks is the stateless provider of cash cost links that fix project identity.
type ProjectLinks struct{}

// NewProjectLinks returns the guard for cash allocations without runtime dependencies.
func NewProjectLinks() *ProjectLinks { return &ProjectLinks{} }

// CoveredLinkSources declares that this provider reads the historical cost links of cash.
func (*ProjectLinks) CoveredLinkSources() []project.LinkSource {
	return []project.LinkSource{project.LinkSourceCash}
}

// CheckIdentityChangeInTx treats any historical allocation, including a voided one, as a committed project link.
func (*ProjectLinks) CheckIdentityChangeInTx(ctx context.Context, tx db.Tx, tenantID, projectID uuid.UUID) (project.IdentityChangeState, error) {
	var found bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app.cash_cost_allocations WHERE tenant_id=$1 AND project_id=$2)`, tenantID, projectID).Scan(&found); err != nil {
		return project.IdentityChangeState{}, fmt.Errorf("cash: check historical project costs: %w", db.MapError(err))
	}
	return project.IdentityChangeState{HasCommittedLinks: found}, nil
}

// ChangeProjectCurrencyInTx has no cash-side work because project costs already prevent a currency change.
func (*ProjectLinks) ChangeProjectCurrencyInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, project.CurrencyChangeInput) (project.CurrencyChangeResult, error) {
	return project.CurrencyChangeResult{}, nil
}
