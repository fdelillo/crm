package cash

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
)

const (
	defaultOptionLimit = 20
	maxOptionLimit     = 100
	maxOptionOffset    = 1_000_000
)

var ErrInvalidOptions = errors.New("cash: invalid account options filter")

type OptionFilter struct {
	Limit    int
	Offset   int
	Currency Currency
}

type AccountOption struct {
	ID       uuid.UUID   `json:"id"`
	Name     string      `json:"name"`
	Type     AccountType `json:"type"`
	Currency Currency    `json:"currency"`
}

type OptionsPage struct {
	Items   []AccountOption `json:"items"`
	HasMore bool            `json:"has_more"`
}

type Service struct {
	runner          db.TxRunner
	reader          Reader
	balanceReader   BalanceReader
	audit           audit.Recorder
	locations       LocationReader
	authors         AuthorReader
	categories      CategoryReader
	labels          LabelProviders
	voidOwners      *operation.VoidOwnerRegistry
	reconciliations operation.Reconciliations
	clock           clock.Clock
}

// SetVoidOwnerRegistry installs the closed dispatch table for shared voids.
func (s *Service) SetVoidOwnerRegistry(registry *operation.VoidOwnerRegistry) {
	if s == nil || registry == nil {
		panic("cash: invalid void owner registry")
	}
	s.voidOwners = registry
}

// SetReconciliations wires the transactional release participant when installed.
// A deployment with reconciliation data must supply an available participant.
func (s *Service) SetReconciliations(participant operation.Reconciliations, hasData bool) error {
	if err := operation.RequireReconciliations(hasData, participant); err != nil {
		return err
	}
	if participant == nil {
		participant = operation.NeverInstalled{}
	}
	s.reconciliations = participant
	return nil
}

// ValidateVoidOwnerData checks every company's persisted owner set before routes serve requests.
func (s *Service) ValidateVoidOwnerData(ctx context.Context, tenantIDs []uuid.UUID, registry *operation.VoidOwnerRegistry) error {
	if s == nil || registry == nil {
		return fmt.Errorf("cash: missing void owner registry")
	}
	for _, tenantID := range tenantIDs {
		err := s.runner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
			counts, err := (operation.Operations{}).OwnerCountsInTx(ctx, tx, tenantID)
			if err != nil {
				return fmt.Errorf("cash: list operation owners for startup: %w", err)
			}
			for _, count := range counts {
				if count.Count > 0 {
					if err := registry.ValidateDataOwner(count.Owner); err != nil {
						return err
					}
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

type LocationReader interface {
	LocationInTx(context.Context, db.Tx, uuid.UUID) (*time.Location, error)
}

type AuthorReader interface {
	AuthorsInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) (map[uuid.UUID]identity.AuthorReference, error)
}

type CategoryReader interface {
	CategoriesInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) (map[uuid.UUID]settings.Category, error)
	LockCategoriesInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) (map[uuid.UUID]settings.Category, error)
	SystemCategoryInTx(context.Context, db.Tx, uuid.UUID, settings.SystemKey) (settings.Category, error)
}

type PartyLabel = references.PartyLabel

type PartyReferences interface {
	PartyLabelsInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]PartyLabel, error)
	LockPartyReferenceInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (PartyLabel, error)
}

type ProjectLabel = references.ProjectLabel

type Projects interface {
	ProjectLabelsInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]ProjectLabel, error)
	LockCostProjectsInTx(context.Context, db.Tx, authz.Principal, []uuid.UUID) ([]references.CostProject, error)
	CoversLinksOf(project.LinkSource) bool
}

type LabelProviders struct {
	Parties  PartyReferences
	Projects Projects
}

var ErrTooManyLabelIDs = references.ErrTooManyLabelIDs

func UniqueLabelIDs(ids []uuid.UUID) ([]uuid.UUID, error) {
	return references.UniqueIDs(ids)
}

func NewService(runner db.TxRunner, recorder audit.Recorder, locations LocationReader, authors AuthorReader, categories CategoryReader, c clock.Clock, labels LabelProviders) *Service {
	if runner == nil || recorder == nil || locations == nil || authors == nil || categories == nil || c == nil {
		panic("cash: invalid service dependencies")
	}
	if labels.Parties == nil || labels.Projects == nil {
		panic("cash: invalid label providers")
	}
	if !labels.Projects.CoversLinksOf(project.LinkSourceCash) {
		panic("cash: the guard of links of the projects does not cover cash")
	}
	return &Service{runner: runner, balanceReader: newBalanceReader(), audit: recorder, locations: locations, authors: authors, categories: categories, clock: c, labels: labels,
		reconciliations: operation.NeverInstalled{}}
}

func (s *Service) AccountOptions(ctx context.Context, p authz.Principal, filter OptionFilter) (OptionsPage, error) {
	if !authz.Can(p.Role, authz.CustomerReceiptsCreate) {
		return OptionsPage{}, authz.ErrForbidden
	}
	if filter.Limit == 0 {
		filter.Limit = defaultOptionLimit
	}
	if filter.Limit < 1 || filter.Limit > maxOptionLimit || filter.Offset < 0 || filter.Offset > maxOptionOffset ||
		(filter.Currency != "" && !validCurrency(string(filter.Currency))) {
		return OptionsPage{}, ErrInvalidOptions
	}
	var page OptionsPage
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		var err error
		page, err = s.reader.AccountOptionsInTx(ctx, tx, p.TenantID, filter)
		if err != nil {
			return fmt.Errorf("cash: account options: %w", err)
		}
		return nil
	})
	if err != nil {
		return OptionsPage{}, err
	}
	return page, nil
}
