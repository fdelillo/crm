package quote

import (
	"context"
	"errors"
	"log/slog"
	"net/netip"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
)

var (
	// ErrNotFound maps to 404: the quote or the project does not exist, is another company's or its id is not a UUID.
	ErrNotFound = errors.New("quote: not found")
	// ErrInvalidState maps to 409 invalid_state: the project is archived, the counter of numbers is exhausted, the quote is not a
	// draft any more, its revision is not the expected one or a line selects a catalog item that was archived.
	ErrInvalidState = errors.New("quote: invalid state")
	// ErrRequestConflict maps to 409 invalid_state: the request_id was used by another actor, for another command or with
	// another content (005/DD-2).
	ErrRequestConflict = errors.New("quote: request id reused with another command")
	// ErrCapabilityUnavailable maps to 409 invalid_state: approving and voiding an approval need the operations of 006, the
	// ledger of 007 and phases 7 and 8 of 004, and none of them is installed (005/DD-1, INV-10).
	ErrCapabilityUnavailable = errors.New("quote: capability unavailable")
	// ErrProviderFailed maps to 503 service_unavailable: a provider that is installed failed. It is never reported as an
	// unavailable capability nor as a false one (005/INV-10).
	ErrProviderFailed = errors.New("quote: an installed provider failed")
	// ErrOutcomeUnknown maps to 503 service_unavailable: a COMMIT failed and the reconciliation, which waits for the project,
	// could not prove a commit nor a rollback, so the same request id can be sent again (005/INV-18).
	ErrOutcomeUnknown = errors.New("quote: the outcome of the commit is unknown")
	// ErrHistoryIntegrity maps to 500: a fact of the history of a quote names a user the company does not have. The database does not
	// allow it, so it is broken data and never the 404 of a quote that does exist (T-005-B305 AU-04).
	ErrHistoryIntegrity = errors.New("quote: the history names a user that cannot be read")
	// errApprovalNotDelivered maps to 500: every provider of an approval is installed but this build has no approval flow. A
	// deployment like that is a wiring bug, never a success nor an approval with no debt (005/BR-06).
	errApprovalNotDelivered = errors.New("quote: the approval providers are installed but the approval flow is not")
)

// FieldErrors maps field paths to contract error codes without retaining the submitted values.
type FieldErrors map[string]string

func (FieldErrors) Error() string { return "quote: invalid fields" }

// RequestMeta contains the request attributes used for audit records.
type RequestMeta struct {
	IP        netip.Addr
	UserAgent string
}

// Status is the observable status of a quote. expired is not stored: it is derived from a sent quote and its document
// (005/BR-03, INV-17).
type Status string

const (
	StatusDraft     Status = "draft"
	StatusSent      Status = "sent"
	StatusApproved  Status = "approved"
	StatusDiscarded Status = "discarded"
	StatusExpired   Status = "expired"
	StatusCancelled Status = "cancelled"
)

// CommandKind is the closed vocabulary of the commands that leave a receipt (005/data-model §3.7).
type CommandKind string

const (
	CommandCreate       CommandKind = "create"
	CommandDuplicate    CommandKind = "duplicate"
	CommandReplace      CommandKind = "replace"
	CommandSend         CommandKind = "send"
	CommandDiscard      CommandKind = "discard"
	CommandCancel       CommandKind = "cancel"
	CommandRevokeLink   CommandKind = "revoke_link"
	CommandApprove      CommandKind = "approve"
	CommandVoidApproval CommandKind = "void_approval"
)

// WarningDraftQuotesCurrencyChanged is the warning of a copy whose origin had another currency: its prices keep their cents and have
// to be reviewed. It is the same warning a change of currency of 004 gives, and it stays with the receipt (005/DD-6).
const WarningDraftQuotesCurrencyChanged = string(project.WarningDraftQuotesCurrencyChanged)

// RetirementKind is the closed vocabulary of the facts that retire a quote, its document or its link (005/data-model §3.8). The
// void of an approval arrives with its phase.
type RetirementKind string

const (
	RetirementDiscarded           RetirementKind = "discarded"
	RetirementCancelled           RetirementKind = "cancelled"
	RetirementCurrencyInvalidated RetirementKind = "currency_invalidated"
	RetirementLinkRevoked         RetirementKind = "link_revoked"
	RetirementApprovalVoided      RetirementKind = "approval_voided"
)

// Money is an amount in cents of a currency, never a float (ADR-029). It is compatible with settings.Money and the Money of the
// contract of 001.
type Money struct {
	AmountCents int64
	Currency    string
}

// Discount is the discount of a quote, before the VAT. A quote with no discount has none (a nil *Discount).
type Discount struct {
	Kind        string // percent | amount
	BasisPoints *int   // percent only
	Amount      *Money // amount only
}

// VAT is the VAT of a quote: with none a document never shows a net nor a VAT, with a rate (0 % included) it shows both. The discount, if
// there is one, is shown in both cases (005/US-2, DD-4).
type VAT struct {
	Kind        string // none | rate
	BasisPoints *int   // rate only: 0, 1050 or 2100
}

// Totals are the amounts the server computed, all in the currency of the quote (005/INV-3).
type Totals struct {
	Subtotal Money
	Discount Money
	Net      Money
	VAT      Money
	Total    Money
}

// Capabilities is what the caller can do with a quote, by permission, by status and by what is delivered and installed. false
// is never an amount of zero (005/DD-1, DD-8).
type Capabilities struct {
	Edit         bool
	Duplicate    bool
	Discard      bool
	Cancel       bool
	Preview      bool
	Send         bool
	DownloadPDF  bool
	Share        bool
	RevokeLink   bool
	Approve      bool
	VoidApproval bool
}

// Author is a user of the company as the history of a quote names it: the current name, even if the user was deactivated since.
type Author struct {
	ID   uuid.UUID
	Name string
}

// Retirement is the last fact that retired a quote: what it was, why, when and who did it. The reason is nil when it was not given
// (only the discard of a draft may omit it) and never goes to a log nor to the audit (005/FR-015, data-model §3.8).
type Retirement struct {
	EventID   uuid.UUID
	Kind      RetirementKind
	Reason    *string
	CreatedAt time.Time
	Actor     Author
}

// Document is what both roles see of the emission of a quote: never the key of its object, its digest nor its snapshot. The dates are days
// of the company in Timezone, which the emission froze, and ValidUntil is inclusive (005/data-model §3.5).
type Document struct {
	ID         uuid.UUID
	CustomerID uuid.UUID
	Currency   string
	SentAt     time.Time
	IssuedOn   string
	ValidUntil string
	Timezone   string
	ByteSize   int64
	PageCount  int
}

// Link says whether the public link of a document is open. Its address is a secret and only Share gives it.
type Link struct {
	ID        uuid.UUID
	RevokedAt *time.Time
}

// Quote is the commercial aggregate as both roles see it: its own prices and nothing of costs, margins, cash or balances. Only a quote that
// was sent has a document and a link. The approval arrives with its phase; until then a quote has none.
type Quote struct {
	ID               uuid.UUID
	ProjectID        uuid.UUID
	Number           int64
	Title            string
	Currency         string
	Status           Status
	Revision         int64
	DuplicatedFromID *uuid.UUID
	ValidityDays     int
	Terms            *string
	Observations     *string
	Discount         *Discount
	VAT              VAT
	Items            []Item
	PaymentTerms     []PaymentTerm
	Totals           Totals
	InvalidatedAt    *time.Time
	InvalidationCode *string
	Document         *Document
	Link             *Link
	LastRetirement   *Retirement
	Capabilities     Capabilities
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// Receipt is the stable result of a confirmed command, with the revisions it left; it is not the current quote (005/DD-2).
type Receipt struct {
	RequestID       uuid.UUID
	Kind            CommandKind
	QuoteID         uuid.UUID
	Status          Status
	QuoteRevision   int64
	ProjectRevision int64
	DocumentID      *uuid.UUID
	ApprovalID      *uuid.UUID
	OperationID     *uuid.UUID
	ScheduleID      *uuid.UUID
}

// Result is the answer of a command: the quote as it is now, the receipt of the command and the warnings it confirmed.
type Result struct {
	Quote    Quote
	Receipt  Receipt
	Warnings []string
}

// NewQuote is the command that creates an empty draft in a project.
type NewQuote struct {
	RequestID uuid.UUID
	ProjectID uuid.UUID
	Title     string
}

// NewCopy is the command that duplicates a quote into a new draft of the same project. A nil Title keeps the one of the origin. The
// copy depends on the project (its currency), so its revision is expected too (005/DD-6).
type NewCopy struct {
	RequestID               uuid.UUID
	ExpectedRevision        int64
	ExpectedProjectRevision int64
	Title                   *string
}

// NewRetirement is the command that discards or cancels a quote. Reason is nil when it was not given: only the discard of a draft
// may omit it (005/P-2, DD-8).
type NewRetirement struct {
	RequestID        uuid.UUID
	ExpectedRevision int64
	Reason           *string
}

// ListFilter is the validated query of the list of a project. A nil Status means every status.
type ListFilter struct {
	Status *Status
	Limit  int
	Offset int
}

// Page is one page of the list.
type Page struct {
	Items   []Quote
	HasMore bool
}

// Projects is what quotes need from the projects of 004, in the caller's transaction. The lock is the one every command of 005
// takes before its first write and the one a reconciliation waits for (005/INV-18); neither method rejects an archived project.
type Projects interface {
	LockCommercialProjectInTx(ctx context.Context, tx db.Tx, p authz.Principal, id uuid.UUID) (project.CommercialReference, error)
	CommercialProjectInTx(ctx context.Context, tx db.Tx, p authz.Principal, id uuid.UUID) (project.CommercialReference, error)
	// CoversLinksOf says whether the guard of links of the projects reads the links of a module: quotes do not start unless it
	// reads theirs, so a change of currency can never leave a draft behind (ADR-048, INV-23).
	CoversLinksOf(src project.LinkSource) bool
}

// CatalogReferences is what quotes read from the configuration of 002, in the caller's transaction, with no lock and, in a command,
// before the project is locked: the defaults a new quote copies, and the catalog items a replacement names as the origin of its lines, archived
// or not (an id that is not the company's is not in the result). Neither is read again later: the copies never change when the
// configuration does (005/DD-3, INV-4, EXIST-5).
type CatalogReferences interface {
	QuoteDefaultsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID) (settings.QuoteDefaults, error)
	CatalogItemsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) ([]settings.CatalogItem, error)
	// LabelsInTx are the names the company gives to its projects, customers and quotes: a document is titled with them (002/P-3).
	LabelsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID) (settings.Labels, error)
}

// Authors names the users of the company that did something to a quote, in the caller's transaction and in one read for all of them,
// deactivated ones included. It gives names only, never an email (005/contracts 0.2.0, the Author of 004). An id it does not find makes
// the whole read fail with db.ErrNotFound.
type Authors interface {
	AuthorNamesInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]string, error)
}

// SourceKind is the financial source of a project as the ledger of 007 knows it.
type SourceKind string

const (
	SourceNone          SourceKind = "none"
	SourceOngoing       SourceKind = "ongoing"
	SourceApprovedQuote SourceKind = "approved_quote"
)

// ApprovalGuard is what the ledger of 007 says about a project before an approval or its void (005/plan §7, 007 §6).
type ApprovalGuard struct {
	SourceOperationID    *uuid.UUID
	SourceKind           SourceKind
	HasActiveReceipts    bool
	HasActiveAdjustments bool
}

// ApprovalLedger is the part of the ledger of 007 that an approval reads before anything else. The rest of its methods arrive
// with phase 7, when the ledger exists; until then the composition gives UnavailableApprovalLedger.
type ApprovalLedger interface {
	Available() bool
	ApprovalGuardInTx(ctx context.Context, tx db.Tx, p authz.Principal, projectID uuid.UUID) (ApprovalGuard, error)
}

// ProjectApprovals says whether the frontiers of an approval in projects exist: ApplyQuoteApprovalInTx of phase 7 of 004 and
// RetireQuoteApprovalInTx of its phase 8. They are not implemented, so the composition gives UnavailableProjectApprovals.
type ProjectApprovals interface {
	QuoteApprovalAvailable() bool
	QuoteApprovalRetireAvailable() bool
}

// UnavailableApprovalLedger is the ledger of a deployment where 006 and 007 do not exist: nothing is installed. It never answers
// a source or an absence of receipts it did not read.
type UnavailableApprovalLedger struct{}

func (UnavailableApprovalLedger) Available() bool { return false }

func (UnavailableApprovalLedger) ApprovalGuardInTx(context.Context, db.Tx, authz.Principal, uuid.UUID) (ApprovalGuard, error) {
	return ApprovalGuard{}, ErrCapabilityUnavailable
}

// UnavailableProjectApprovals is the frontier of projects before phases 7 and 8 of 004.
type UnavailableProjectApprovals struct{}

func (UnavailableProjectApprovals) QuoteApprovalAvailable() bool       { return false }
func (UnavailableProjectApprovals) QuoteApprovalRetireAvailable() bool { return false }

// Deps are the collaborators of the service; every one is required.
type Deps struct {
	Runner           db.TxRunner
	Audit            audit.Recorder
	Clock            clock.Clock
	Logger           *slog.Logger
	Projects         Projects
	Defaults         CatalogReferences
	Authors          Authors
	Customers        CustomerDocuments
	Company          CompanyDocuments
	Renderer         DocumentRenderer
	Storage          objectstore.ObjectStorage
	Links            *PublicLinks
	Ledger           ApprovalLedger
	ProjectApprovals ProjectApprovals
}

// Service is the use cases of quotes.
type Service struct {
	d Deps
}

// NewService panics on a missing dependency: a service wired without one is a bug of the startup, not a runtime condition.
func NewService(d Deps) *Service {
	if d.Runner == nil || d.Audit == nil || d.Clock == nil || d.Logger == nil || d.Projects == nil || d.Defaults == nil ||
		d.Authors == nil || d.Customers == nil || d.Company == nil || d.Renderer == nil || d.Storage == nil || d.Links == nil || d.Ledger == nil || d.ProjectApprovals == nil {
		panic("quote: invalid service dependencies")
	}
	// T-005-B108 (005/DD-16, ADR-048, INV-23): drafts exist from the first quote, so the projects have to recode them in every
	// change of currency; a deployment whose guard of links does not read quotes does not start (fail closed).
	if !d.Projects.CoversLinksOf(project.LinkSourceQuotes) {
		panic("quote: the guard of links of the projects does not cover quotes")
	}
	d.Runner = tracedRunner{d.Runner}     // every transaction is a step of the trace of its request (plan §12.1)
	d.Storage = meteredStorage{d.Storage} // every call to the store is counted
	return &Service{d: d}
}
