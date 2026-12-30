package project

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

// CompositeLinks joins the guards of installed modules in the caller's project transaction.
type CompositeLinks struct {
	providers []CommercialLinks
	covers    []LinkSource
}

// NewCompositeLinks returns the deduplicated union of the providers' declared link coverage.
func NewCompositeLinks(providers ...CommercialLinks) *CompositeLinks {
	if len(providers) == 0 {
		panic("project: composite links require providers")
	}
	covers := make([]LinkSource, 0, len(providers))
	seen := make(map[LinkSource]bool)
	for _, provider := range providers {
		if provider == nil {
			panic("project: invalid composite links provider")
		}
		if coverage, ok := provider.(LinkCoverage); ok {
			for _, source := range coverage.CoveredLinkSources() {
				if !seen[source] {
					seen[source] = true
					covers = append(covers, source)
				}
			}
		}
	}
	return &CompositeLinks{providers: providers, covers: covers}
}

// CoveredLinkSources returns the union of sources read by the composed providers.
func (l *CompositeLinks) CoveredLinkSources() []LinkSource {
	return append([]LinkSource(nil), l.covers...)
}

// CheckIdentityChangeInTx ORs identity guards and stops at the first provider error.
func (l *CompositeLinks) CheckIdentityChangeInTx(ctx context.Context, tx db.Tx, tenantID, projectID uuid.UUID) (IdentityChangeState, error) {
	if l == nil || len(l.providers) == 0 {
		return IdentityChangeState{}, fmt.Errorf("project: identity guard is not fully wired")
	}
	var state IdentityChangeState
	for _, provider := range l.providers {
		current, err := provider.CheckIdentityChangeInTx(ctx, tx, tenantID, projectID)
		if err != nil {
			return IdentityChangeState{}, err
		}
		state.HasEverSentQuote = state.HasEverSentQuote || current.HasEverSentQuote
		state.HasCommittedLinks = state.HasCommittedLinks || current.HasCommittedLinks
	}
	return state, nil
}

// ChangeProjectCurrencyInTx delegates to every provider, ORs results, and returns the first error.
func (l *CompositeLinks) ChangeProjectCurrencyInTx(ctx context.Context, tx db.Tx, p authz.Principal, projectID uuid.UUID, input CurrencyChangeInput) (CurrencyChangeResult, error) {
	if l == nil || len(l.providers) == 0 {
		return CurrencyChangeResult{}, fmt.Errorf("project: currency providers are not wired")
	}
	var result CurrencyChangeResult
	for _, provider := range l.providers {
		current, err := provider.ChangeProjectCurrencyInTx(ctx, tx, p, projectID, input)
		if err != nil {
			return CurrencyChangeResult{}, err
		}
		result.DraftsChanged = result.DraftsChanged || current.DraftsChanged
		result.SentQuotesInvalidated = result.SentQuotesInvalidated || current.SentQuotesInvalidated
	}
	return result, nil
}
