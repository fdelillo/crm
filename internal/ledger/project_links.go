package ledger

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/ledger/store"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/google/uuid"
)

// CoveredLinkSources declares the historical links read by this provider.
func (*Service) CoveredLinkSources() []project.LinkSource {
	return []project.LinkSource{project.LinkSourceLedger}
}

// CheckIdentityChangeInTx treats every recorded ledger cost, including a voided origin, as a historical project link.
func (*Service) CheckIdentityChangeInTx(ctx context.Context, tx db.Tx, tenantID, projectID uuid.UUID) (project.IdentityChangeState, error) {
	found, err := store.New(tx).ProjectHasHistoricalLedgerCosts(ctx, store.ProjectHasHistoricalLedgerCostsParams{TenantID: tenantID, ProjectID: projectID})
	if err != nil {
		return project.IdentityChangeState{}, fmt.Errorf("ledger: check historical project costs: %w", db.MapError(err))
	}
	return project.IdentityChangeState{HasCommittedLinks: found}, nil
}

// ChangeProjectCurrencyInTx has no ledger-side work because any historical cost fixes project identity.
func (*Service) ChangeProjectCurrencyInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, project.CurrencyChangeInput) (project.CurrencyChangeResult, error) {
	return project.CurrencyChangeResult{}, nil
}
