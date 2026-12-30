package app

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/google/uuid"
)

// DirectProjectLinks composes cash's historical cost guard with the commercial providers installed by the host app.
type DirectProjectLinks struct {
	commercial project.CommercialLinks
	costs      *cash.Service
}

func NewDirectProjectLinks(commercial project.CommercialLinks) *DirectProjectLinks {
	return &DirectProjectLinks{commercial: commercial}
}

func (l *DirectProjectLinks) BindCashCosts(costs *cash.Service) { l.costs = costs }

func (l *DirectProjectLinks) CheckIdentityChangeInTx(ctx context.Context, tx db.Tx, tenantID, projectID uuid.UUID) (project.IdentityChangeState, error) {
	if l == nil || l.commercial == nil || l.costs == nil {
		return project.IdentityChangeState{}, fmt.Errorf("app: project identity guard is not fully wired")
	}
	state, err := l.commercial.CheckIdentityChangeInTx(ctx, tx, tenantID, projectID)
	if err != nil {
		return project.IdentityChangeState{}, err
	}
	hasCosts, err := l.costs.HasCommittedProjectLinksInTx(ctx, tx, tenantID, projectID)
	if err != nil {
		return project.IdentityChangeState{}, err
	}
	state.HasCommittedLinks = state.HasCommittedLinks || hasCosts
	return state, nil
}

func (l *DirectProjectLinks) ChangeProjectCurrencyInTx(ctx context.Context, tx db.Tx, p authz.Principal, projectID uuid.UUID, input project.CurrencyChangeInput) (project.CurrencyChangeResult, error) {
	if l == nil || l.commercial == nil {
		return project.CurrencyChangeResult{}, fmt.Errorf("app: project currency provider is not wired")
	}
	return l.commercial.ChangeProjectCurrencyInTx(ctx, tx, p, projectID, input)
}
