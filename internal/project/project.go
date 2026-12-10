package project

import (
	"context"
	"errors"
	"log/slog"
	"net/netip"
	"time"

	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
)

var (
	// ErrNotFound maps to 404: the project (or the customer named by the command) does not exist, is another company's
	// or has no role that makes it visible.
	ErrNotFound = errors.New("project: not found")
	// ErrInvalidState maps to 409 invalid_state: the customer is archived or lost its role, or the counter is exhausted.
	ErrInvalidState = errors.New("project: invalid state")
	// ErrRequestConflict maps to 409 invalid_state: the request_id was used by another actor or with another body.
	ErrRequestConflict = errors.New("project: request id reused with another command")
	// ErrCapabilityUnavailable maps to 409 invalid_state: the financial or cost provider is not installed (004/FR-012).
	ErrCapabilityUnavailable = errors.New("project: capability unavailable")
)

// FieldErrors maps field paths to contract error codes without retaining the submitted values.
type FieldErrors map[string]string

func (FieldErrors) Error() string { return "project: invalid fields" }

// RequestMeta contains the request attributes used for audit records.
type RequestMeta struct {
	IP        netip.Addr
	UserAgent string
}

// Pipeline is what the service needs from the pipeline of 002. Every method runs in the caller's transaction, so the
// stage a project is given cannot change under it (004/DD-4).
type Pipeline interface {
	LockPipelineInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID) error
	InitialStageInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID) (settings.StageReference, error)
	StagesInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) ([]settings.StageReference, error)
	StageCatalogInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID) ([]settings.StageReference, error)
}

// Customers is what the service needs from the customers of 003.
type Customers interface {
	RequireActiveCustomerInTx(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID) error
	CustomerSummariesInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) ([]party.CustomerReference, error)
}

// Locations gives the time zone of a company, to know which day it is there.
type Locations interface {
	LocationInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID) (*time.Location, error)
}

// Deps are the collaborators of the service; every one is required.
type Deps struct {
	Runner    db.TxRunner
	Audit     audit.Recorder
	Clock     clock.Clock
	Logger    *slog.Logger
	Pipeline  Pipeline
	Customers Customers
	Locations Locations
	Finance   Provider
	Costs     Provider
}

// Service is the use cases of projects.
type Service struct {
	d Deps
}

// NewService panics on a missing dependency: a service wired without one is a bug of the startup, not a runtime condition.
func NewService(d Deps) *Service {
	if d.Runner == nil || d.Audit == nil || d.Clock == nil || d.Logger == nil || d.Pipeline == nil || d.Customers == nil ||
		d.Locations == nil || d.Finance == nil || d.Costs == nil {
		panic("project: invalid service dependencies")
	}
	return &Service{d: d}
}

// Provider says whether a financial capability is installed and working. The unavailable providers below are the only ones
// until 007 and 009 exist: they never answer with a zero amount, they say they are not there (004/INV-8, FR-012).
type Provider interface{ Available() bool }

// UnavailableFinance is the provider of the financial reads before 007: nothing is installed.
type UnavailableFinance struct{}

func (UnavailableFinance) Available() bool { return false }

// UnavailableCosts is the provider of the costs before the project costs exist.
type UnavailableCosts struct{}

func (UnavailableCosts) Available() bool { return false }

// Capabilities is what the caller can do over a project, by function that is installed and by permission.
type Capabilities struct {
	FinancialSummary  bool
	AdjustmentHistory bool
	Adjustments       bool
	PaymentSchedule   bool
	Costs             bool
}

// CapabilityGuard is the check of every financial route once the project is known to be the company's: it is the single
// place that turns an unavailable provider into ErrCapabilityUnavailable.
func (s *Service) CapabilityGuard(kind Kind) error {
	p := s.d.Finance
	if kind == KindCosts {
		p = s.d.Costs
	}
	if p.Available() {
		return nil
	}
	return ErrCapabilityUnavailable
}

// Kind tells which provider a financial route depends on.
type Kind int

const (
	KindFinance Kind = iota
	KindCosts
)

// Project is the operational sheet of a project, with its customer and stage resolved. It carries no amounts.
type Project struct {
	ID                    uuid.UUID
	Number                int64
	Name                  string
	Customer              party.CustomerReference
	Stage                 settings.StageReference
	Currency              string
	Address               *string
	EstimatedDeliveryDate *string // YYYY-MM-DD
	Description           *string
	Origin                string
	Revision              int64
	Archived              bool
	Closed                bool
	DeliveryOverdue       bool
	Capabilities          Capabilities
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

// NewProject is the command of the normal creation.
type NewProject struct {
	RequestID             uuid.UUID
	Name                  string
	CustomerID            uuid.UUID
	Currency              string
	Address               *string
	EstimatedDeliveryDate *string
	Description           *string
}

// ListFilter is the validated query of the list. Zero Status and Archived mean "all" and "exclude".
type ListFilter struct {
	Limit      int
	Offset     int
	Query      string
	CustomerID *uuid.UUID
	StageID    *uuid.UUID
	Status     string // all | open | closed
	Archived   string // exclude | include | only
	Overdue    bool
}

// Page is one page of the list.
type Page struct {
	Items   []Project
	HasMore bool
}
