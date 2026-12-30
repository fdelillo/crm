package app

import (
	"context"
	"errors"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/google/uuid"
)

type projectLinkStub struct {
	sources []project.LinkSource
	state   project.IdentityChangeState
	change  project.CurrencyChangeResult
	err     error
}

func (s projectLinkStub) CoveredLinkSources() []project.LinkSource { return s.sources }
func (s projectLinkStub) CheckIdentityChangeInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (project.IdentityChangeState, error) {
	return s.state, s.err
}
func (s projectLinkStub) ChangeProjectCurrencyInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, project.CurrencyChangeInput) (project.CurrencyChangeResult, error) {
	return s.change, s.err
}

// T-005-B108 (ADR-048): the project guard unions source coverage and ORs link and currency-change results.
func TestProjectLinksCombinesProviderCoverageAndResults(t *testing.T) {
	links := NewProjectLinks(
		projectLinkStub{sources: []project.LinkSource{project.LinkSourceQuotes}, state: project.IdentityChangeState{HasEverSentQuote: true}, change: project.CurrencyChangeResult{DraftsChanged: true}},
		projectLinkStub{sources: []project.LinkSource{project.LinkSourceCash}, state: project.IdentityChangeState{HasCommittedLinks: true}, change: project.CurrencyChangeResult{SentQuotesInvalidated: true}},
	)
	if got := links.CoveredLinkSources(); len(got) != 2 || got[0] != project.LinkSourceQuotes || got[1] != project.LinkSourceCash {
		t.Fatalf("coverage = %v", got)
	}
	state, err := links.CheckIdentityChangeInTx(context.Background(), nil, uuid.New(), uuid.New())
	if err != nil || !state.HasEverSentQuote || !state.HasCommittedLinks {
		t.Fatalf("identity state = %+v, %v", state, err)
	}
	result, err := links.ChangeProjectCurrencyInTx(context.Background(), nil, authz.Principal{}, uuid.New(), project.CurrencyChangeInput{})
	if err != nil || !result.DraftsChanged || !result.SentQuotesInvalidated {
		t.Fatalf("currency result = %+v, %v", result, err)
	}
}

func TestProjectLinksReturnsFirstProviderError(t *testing.T) {
	want := errors.New("quote links unavailable")
	links := NewProjectLinks(projectLinkStub{err: want}, projectLinkStub{state: project.IdentityChangeState{HasCommittedLinks: true}})
	if _, err := links.CheckIdentityChangeInTx(context.Background(), nil, uuid.New(), uuid.New()); !errors.Is(err, want) {
		t.Fatalf("check error = %v, want %v", err, want)
	}
	if _, err := links.ChangeProjectCurrencyInTx(context.Background(), nil, authz.Principal{}, uuid.New(), project.CurrencyChangeInput{}); !errors.Is(err, want) {
		t.Fatalf("currency error = %v, want %v", err, want)
	}
}
