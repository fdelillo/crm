package project

import (
	"context"
	"fmt"
	"strconv"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/project/store"
	"github.com/google/uuid"
)

// LockCostProjectsInTx locks distinct project identities in UUID order before cash takes CashBook.
func (s *Service) LockCostProjectsInTx(ctx context.Context, tx db.Tx, p authz.Principal, ids []uuid.UUID) ([]references.CostProject, error) {
	unique, err := references.UniqueIDs(ids)
	if err != nil {
		return nil, err
	}
	if len(unique) == 0 {
		return []references.CostProject{}, nil
	}
	rows, err := store.New(tx).LockCostProjects(ctx, store.LockCostProjectsParams{TenantID: p.TenantID, Ids: unique})
	if err != nil {
		return nil, fmt.Errorf("project: lock cost projects: %w", db.MapError(err))
	}
	result := make([]references.CostProject, len(rows))
	for i, row := range rows {
		result[i] = references.CostProject{ID: row.ID, Number: strconv.FormatInt(row.Number, 10), Currency: row.Currency, Archived: row.ArchivedAt != nil}
	}
	return result, nil
}

// ProjectLabelsInTx returns current project labels, including archived and closed projects.
func (s *Service) ProjectLabelsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) ([]references.ProjectLabel, error) {
	unique, err := references.UniqueIDs(ids)
	if err != nil {
		return nil, err
	}
	if len(unique) == 0 {
		return []references.ProjectLabel{}, nil
	}
	rows, err := store.New(tx).ListProjectLabels(ctx, store.ListProjectLabelsParams{TenantID: tenantID, Ids: unique})
	if err != nil {
		return nil, fmt.Errorf("project: list labels: %w", db.MapError(err))
	}
	labels := make([]references.ProjectLabel, len(rows))
	for i, row := range rows {
		labels[i] = references.ProjectLabel{ID: row.ID, Number: strconv.FormatInt(row.Number, 10), Name: row.Name, Archived: row.ArchivedAt != nil}
	}
	return labels, nil
}

// IdentityChangeState says why the customer or the currency of a project may not change any more (004/DD-5).
type IdentityChangeState struct {
	// HasEverSentQuote is historical: a quote that was sent, even if it expired, was discarded or was cancelled, fixes the customer.
	HasEverSentQuote bool
	// HasCommittedLinks is any approved source, opening, adjustment, receipt or original cost, even voided, and any version of
	// a payment schedule, even removed: it fixes both the customer and the currency.
	HasCommittedLinks bool
}

// CurrencyChangeInput is the change of currency that 005 has to apply to the quotes of the project.
type CurrencyChangeInput struct {
	FromCurrency string
	ToCurrency   string
	Reason       string
}

// CurrencyChangeResult tells what 005 did, to warn the caller.
type CurrencyChangeResult struct {
	DraftsChanged         bool
	SentQuotesInvalidated bool
}

// CommercialLinks is the port to 005 and the ledger of 007 for the identity of a project. Both methods run in the caller's
// transaction, with the project already locked, and take no lock of their own on settings, parties or users.
type CommercialLinks interface {
	CheckIdentityChangeInTx(ctx context.Context, tx db.Tx, tenantID, projectID uuid.UUID) (IdentityChangeState, error)
	ChangeProjectCurrencyInTx(ctx context.Context, tx db.Tx, p authz.Principal, projectID uuid.UUID, in CurrencyChangeInput) (CurrencyChangeResult, error)
}

// LinkSource is a module whose facts can fix the customer or the currency of a project (ADR-048).
type LinkSource string

const (
	LinkSourceQuotes LinkSource = "quotes" // 005
	LinkSourceLedger LinkSource = "ledger" // 007
	LinkSourceCash   LinkSource = "cash"   // 006
)

// LinkCoverage is implemented by a CommercialLinks provider that really reads links: it names the modules it reads. A provider
// that does not implement it, NoCommercialLinks included, covers nothing (ADR-048).
// T-005-B108 (005/DD-16, ADR-048, INV-7, INV-23, INV-24)
type LinkCoverage interface {
	CoveredLinkSources() []LinkSource
}

// NoCommercialLinks is the guard of a deployment where no module that creates links is installed, so a project cannot have
// links to any of them. It is not a default for a failure: it covers nothing, so NewService refuses it when the financial
// provider is installed and quote refuses it as soon as quotes are (ADR-048).
type NoCommercialLinks struct{}

func (NoCommercialLinks) CheckIdentityChangeInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (IdentityChangeState, error) {
	return IdentityChangeState{}, nil
}

func (NoCommercialLinks) ChangeProjectCurrencyInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, CurrencyChangeInput) (CurrencyChangeResult, error) {
	return CurrencyChangeResult{}, nil
}
