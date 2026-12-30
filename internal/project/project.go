package project

import (
	"context"
	"errors"
	"log/slog"
	"net/netip"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/objectstore"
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
	// ErrMalformedChanges maps to 400 malformed_request: an update with no editable field at all.
	ErrMalformedChanges = errors.New("project: malformed changes")
	// ErrCapabilityUnavailable maps to 409 invalid_state: the financial or cost provider is not installed (004/FR-012).
	ErrCapabilityUnavailable = errors.New("project: capability unavailable")
	// ErrAttachmentTooLarge maps to 413 payload_too_large: the file or the whole body is over the limit (004/P-5).
	ErrAttachmentTooLarge = errors.New("project: attachment too large")
	// ErrAttachmentUnsupportedType maps to 415 unsupported_media_type: the content is not a JPEG, a PNG or a PDF (004/P-5).
	ErrAttachmentUnsupportedType = errors.New("project: unsupported attachment type")
	// ErrAttachmentInvalidImage maps to 422 validation_failed: an image with no readable header or past the dimensions of P-5.
	ErrAttachmentInvalidImage = errors.New("project: invalid attachment image")
	// ErrMalformedUpload maps to 400 malformed_request: a multipart body with a missing, repeated or extra part.
	ErrMalformedUpload = errors.New("project: malformed upload")
	// ErrOutcomeUnknown maps to 503 service_unavailable: a COMMIT failed and neither a rollback nor a commit could be proved, so
	// the object is kept and the same request id can be sent again (004/DD-11).
	ErrOutcomeUnknown = errors.New("project: the outcome of the commit is unknown")
	// ErrObjectMissing maps to 503 service_unavailable with an integrity alert: the row of an active attachment points at an
	// object the store does not have (004/DD-11).
	ErrObjectMissing = errors.New("project: the object of an active attachment is missing")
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
	Finance   Finance
	Costs     Provider
	// Links is the guard of the monetary and commercial links that block a change of customer or currency (004/DD-5). It has
	// to cover every installed module that can create links (ADR-048): the provider of quotes since 005 is installed, the
	// ledger when the financial provider is. NoCommercialLinks covers nothing, so it is only valid while none of them is.
	Links CommercialLinks
	// Storage is the private object store of the attachments (ADR-011, ADR-036): the same port and adapter as the logo.
	Storage objectstore.ObjectStorage
}

// Service is the use cases of projects.
type Service struct {
	d      Deps
	covers map[LinkSource]bool
}

// NewService panics on a missing dependency: a service wired without one is a bug of the startup, not a runtime condition.
func NewService(d Deps) *Service {
	if d.Runner == nil || d.Audit == nil || d.Clock == nil || d.Logger == nil || d.Pipeline == nil || d.Customers == nil ||
		d.Locations == nil || d.Finance == nil || d.Costs == nil || d.Links == nil || d.Storage == nil {
		panic("project: invalid service dependencies")
	}
	// A ledger that is installed means monetary links may exist: "no links" can no longer be assumed, so a deployment whose
	// guard does not read the ledger does not start (004/DD-5, ADR-048, fail closed). NoCommercialLinks covers nothing.
	// T-005-B108 (005/DD-16, ADR-048, INV-23)
	covers := map[LinkSource]bool{}
	if declared, ok := d.Links.(LinkCoverage); ok {
		for _, src := range declared.CoveredLinkSources() {
			covers[src] = true
		}
	}
	if d.Finance.Available() && !covers[LinkSourceLedger] {
		panic("project: the financial provider is installed but the commercial links guard does not cover the ledger")
	}
	if _, traced := d.Runner.(tracedRunner); !traced {
		d.Runner = tracedRunner{d.Runner} // every transaction is a step of the trace of its request (plan §12.1)
	}
	if _, metered := d.Storage.(meteredStorage); !metered {
		d.Storage = meteredStorage{d.Storage} // every transfer with the store is counted (plan §12.1)
	}
	return &Service{d: d, covers: covers}
}

// CoversLinksOf says whether the guard this service was built with reads the links of a module (ADR-048): the constructor of
// each module that creates links asks it, and refuses to start without it.
// T-005-B108 (005/DD-16, ADR-048, INV-23)
func (s *Service) CoversLinksOf(src LinkSource) bool { return s.covers[src] }

// Provider says whether a financial capability is installed and working. The unavailable providers below are the only ones
// until 007 and 009 exist: they never answer with a zero amount, they say they are not there (004/INV-8, FR-012).
type Provider interface{ Available() bool }

// SignedMoney is an amount in minor units that may be negative (a balance in favor of the customer).
type SignedMoney struct {
	AmountCents int64
	Currency    string
}

// FinanceSnapshot is what the financial provider answers about a project in one consistent reading. It only carries what
// the operational phases need (the balance, to warn when a project is closed with debt); the summary of 007 extends it.
type FinanceSnapshot struct {
	Balance SignedMoney
}

// Finance is the financial provider of the project: whether it is installed and, when it is, what it knows. SnapshotInTx
// runs in the caller's transaction with the project already locked and takes no other lock (004/DD-4).
type Finance interface {
	Provider
	SnapshotInTx(ctx context.Context, tx db.Tx, p authz.Principal, projectID uuid.UUID) (FinanceSnapshot, error)
}

// UnavailableFinance is the provider of the financial reads before 007: nothing is installed.
type UnavailableFinance struct{}

func (UnavailableFinance) Available() bool { return false }

func (UnavailableFinance) SnapshotInTx(context.Context, db.Tx, authz.Principal, uuid.UUID) (FinanceSnapshot, error) {
	return FinanceSnapshot{}, ErrCapabilityUnavailable
}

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
// place that turns an unavailable provider into ErrCapabilityUnavailable, and the one that counts and logs it (plan §12.1).
// T-004-B106, T-004-B602 (004/FR-012, INV-8, plan §12.1)
func (s *Service) CapabilityGuard(ctx context.Context, kind Kind) error {
	available := s.d.Finance.Available()
	if kind == KindCosts {
		available = s.d.Costs.Available()
	}
	if available {
		return nil
	}
	capabilityRejections.Add(kind.capabilityName(), 1)
	traceStep(ctx, "provider_"+kind.capabilityName(), "unavailable", 0)
	s.d.Logger.InfoContext(ctx, "capability not installed", "event", "capability_unavailable", "capability", kind.capabilityName(),
		"request_id", requestIDOf(ctx))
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

// Patch is an optional member of an update that tells absent from present, and present with no value (null clears).
type Patch[T any] struct {
	Set   bool
	Value T
}

// ProjectChanges is the command of the correction of a project. Absent members keep the stored value; a null (Set with a nil
// value) clears the optional ones. At least one member besides ExpectedRevision must be present.
type ProjectChanges struct {
	ExpectedRevision      int64
	Name                  *string
	CustomerID            *uuid.UUID
	Currency              *string
	CurrencyChangeReason  *string
	Address               Patch[*string]
	EstimatedDeliveryDate Patch[*string]
	Description           Patch[*string]
}

// WarningCode is a non-blocking notice that comes with a successful change.
type WarningCode string

const (
	WarningFinancialUnavailable       WarningCode = "financial_unavailable"
	WarningPendingBalance             WarningCode = "pending_balance"
	WarningDraftQuotesCurrencyChanged WarningCode = "draft_quotes_currency_changed"
	WarningSentQuotesInvalidated      WarningCode = "sent_quotes_invalidated"
)

// Result is a project after a change, with the notices of that change.
type Result struct {
	Project  Project
	Warnings []WarningCode
}

// Paging is the validated limit and offset of a history.
type Paging struct {
	Limit  int
	Offset int
}

// Author is whoever made a change, resolved from the company's users even when they were deactivated since. It carries
// nothing else of the user.
type Author struct {
	ID   uuid.UUID
	Name string
}

// StageSnapshot is a stage as it was when a project moved through it.
type StageSnapshot struct {
	ID   uuid.UUID
	Name string
	Type string
}

// StageChange is one event of the stage history of a project; From is nil in the creation event.
type StageChange struct {
	ID        uuid.UUID
	From      *StageSnapshot
	To        StageSnapshot
	Author    Author
	CreatedAt time.Time
}

// StageChangePage is one page of the stage history.
type StageChangePage struct {
	Items   []StageChange
	HasMore bool
}

// CurrencyChange is one effective change of the currency of a project, with its internal reason.
type CurrencyChange struct {
	ID              uuid.UUID
	ProjectID       uuid.UUID
	ProjectRevision int64
	From            string
	To              string
	Reason          string
	Author          Author
	CreatedAt       time.Time
}

// CurrencyChangePage is one page of the currency history.
type CurrencyChangePage struct {
	Items   []CurrencyChange
	HasMore bool
}
