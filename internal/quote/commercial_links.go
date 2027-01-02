package quote

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote/store"
	"github.com/google/uuid"
)

// ErrUnsupportedQuoteState is the answer of the provider of links for a project with a quote in a status it cannot handle yet: an
// approved quote before the phase that extends it. It is never "no links" (005/DD-16).
var ErrUnsupportedQuoteState = errors.New("quote: the project has quotes whose links are not handled yet")

// ProjectLinks is the provider of project.CommercialLinks for the quotes of 005 (005/DD-16, ADR-048). Both methods run in the
// transaction of the caller, which already holds the lock of the project: they take only rows of app.quotes of that project,
// in the order of their ids, and the links of their documents, never settings, the counter, parties or users, never call back into project and never open a
// transaction of their own (ADR-043). They leave no receipt: the command belongs to 004 (DD-2).
// T-005-B108, T-005-B304, T-005-B504 (005/DD-16, ADR-048, INV-7, INV-23, INV-24)
type ProjectLinks struct {
	audit audit.Recorder
	clock clock.Clock
}

// NewProjectLinks panics on a missing dependency, like the services: a guard wired without one is a bug of the startup.
func NewProjectLinks(rec audit.Recorder, clk clock.Clock) *ProjectLinks {
	if rec == nil || clk == nil {
		panic("quote: invalid project links dependencies")
	}
	return &ProjectLinks{audit: rec, clock: clk}
}

// CoveredLinkSources declares that this provider reads the links of quotes (ADR-048).
func (*ProjectLinks) CoveredLinkSources() []project.LinkSource {
	return []project.LinkSource{project.LinkSourceQuotes}
}

// CheckIdentityChangeInTx says what the quotes of a project fix. One that was ever sent fixes the customer for good, because the client had
// it in their hands: its document proves it even if it expired, its link was revoked, or it was discarded, cancelled or invalidated since
// (INV-6). A quote that was never sent fixes nothing, and no quote fixes the currency. An approved quote is an error until the phase that
// knows what it fixes (DD-16): the customer or the currency of the project never change past it unseen.
// HasCommittedLinks is never this provider's: the monetary links are the ledger's.
// T-005-B504 (005/US-4.9, FR-010, INV-6)
func (l *ProjectLinks) CheckIdentityChangeInTx(ctx context.Context, tx db.Tx, tenantID, projectID uuid.UUID) (project.IdentityChangeState, error) {
	q := store.New(tx)
	if err := requireSupportedQuotes(ctx, q, tenantID, projectID); err != nil {
		return project.IdentityChangeState{}, err
	}
	sent, err := q.ProjectHasDocuments(ctx, store.ProjectHasDocumentsParams{TenantID: tenantID, ProjectID: projectID})
	if err != nil {
		return project.IdentityChangeState{}, fmt.Errorf("quote: look for quotes that were sent: %w", db.MapError(err))
	}
	return project.IdentityChangeState{HasEverSentQuote: sent}, nil
}

// ChangeProjectCurrencyInTx applies the new currency of the project to its quotes, without converting any amount:
//   - a draft is recoded: currency, revision + 1, updated_by and updated_at, and the currency of every line (its unit price and its
//     subtotal; the discount by amount has the currency of the quote). The cents stay as they are. One audit quote.currency_recoded per
//     draft. One that already has the new currency is left as it is;
//   - a sent quote, expired included, keeps its currency, its content and its PDF, and is invalidated for good: it can never be approved,
//     not even if the currency comes back. Its link is closed, with one fact in its history and one audit quote.currency_invalidated;
//   - a discarded, cancelled or already invalidated quote is over, and stays as it was.
//
// The audits have ids, currencies and the closed code: no reason (it lives in the history of 004) and no amount. Any failure is returned,
// and the runner of 004 rolls back the change of the project too.
// T-005-B204, T-005-B304, T-005-B504 (005/US-4.8, FR-010, DD-16, INV-7, INV-24): the lines follow their draft from phase 2 on.
func (l *ProjectLinks) ChangeProjectCurrencyInTx(ctx context.Context, tx db.Tx, p authz.Principal, projectID uuid.UUID, in project.CurrencyChangeInput) (project.CurrencyChangeResult, error) {
	if !validCurrency(in.FromCurrency) || !validCurrency(in.ToCurrency) || in.FromCurrency == in.ToCurrency {
		return project.CurrencyChangeResult{}, fmt.Errorf("quote: invalid change of currency %q to %q", in.FromCurrency, in.ToCurrency)
	}
	q := store.New(tx)
	if err := requireSupportedQuotes(ctx, q, p.TenantID, projectID); err != nil {
		return project.CurrencyChangeResult{}, err
	}
	open, err := q.LockProjectOpenQuotes(ctx, store.LockProjectOpenQuotesParams{TenantID: p.TenantID, ProjectID: projectID})
	if err != nil {
		return project.CurrencyChangeResult{}, fmt.Errorf("quote: lock quotes: %w", db.MapError(err))
	}
	now := storedInstant(l.clock.Now())
	var out project.CurrencyChangeResult
	for _, row := range open {
		if row.Currency == in.ToCurrency {
			continue
		}
		change := quoteCurrencyChange{quoteID: row.ID, projectID: projectID, from: row.Currency, to: in.ToCurrency, now: now}
		if row.StoredStatus == string(StatusDraft) {
			err = l.recodeDraft(ctx, tx, p, change)
			out.DraftsChanged = true
		} else {
			err = l.invalidateSent(ctx, tx, p, change)
			out.SentQuotesInvalidated = true
		}
		if err != nil {
			return project.CurrencyChangeResult{}, err
		}
	}
	return out, nil
}

// quoteCurrencyChange is the change of the currency of a project as one of its quotes sees it.
type quoteCurrencyChange struct {
	quoteID, projectID uuid.UUID
	from, to           string
	now                time.Time
}

func (l *ProjectLinks) recodeDraft(ctx context.Context, tx db.Tx, p authz.Principal, c quoteCurrencyChange) error {
	q := store.New(tx)
	revision, err := q.RecodeDraft(ctx, store.RecodeDraftParams{Currency: c.to, ActorUserID: p.UserID, Now: c.now, TenantID: p.TenantID, ID: c.quoteID})
	if err != nil {
		return fmt.Errorf("quote: recode draft: %w", db.MapError(err))
	}
	if err := q.RecodeDraftItems(ctx, store.RecodeDraftItemsParams{Currency: c.to, TenantID: p.TenantID, QuoteID: c.quoteID}); err != nil {
		return fmt.Errorf("quote: recode draft items: %w", db.MapError(err))
	}
	return l.record(ctx, tx, p, "quote.currency_recoded", c, map[string]any{"revision": revision})
}

func (l *ProjectLinks) invalidateSent(ctx context.Context, tx db.Tx, p authz.Principal, c quoteCurrencyChange) error {
	q := store.New(tx)
	revision, err := q.InvalidateSentQuote(ctx, store.InvalidateSentQuoteParams{Now: c.now, ActorUserID: p.UserID, TenantID: p.TenantID, ID: c.quoteID})
	if err != nil {
		return fmt.Errorf("quote: invalidate sent quote: %w", db.MapError(err))
	}
	if _, err := q.RevokeQuoteLink(ctx, store.RevokeQuoteLinkParams{Now: c.now, ActorUserID: p.UserID, Code: linkRevokedByCurrency, TenantID: p.TenantID, QuoteID: c.quoteID}); err != nil {
		return fmt.Errorf("quote: revoke link: %w", db.MapError(err))
	}
	if _, err := q.InsertQuoteEvent(ctx, store.InsertQuoteEventParams{TenantID: p.TenantID, QuoteID: c.quoteID, Kind: string(RetirementCurrencyInvalidated),
		FromStatus: string(StatusSent), ToStatus: string(StatusSent), ActorUserID: p.UserID, Now: c.now}); err != nil {
		return fmt.Errorf("quote: insert event: %w", db.MapError(err))
	}
	return l.record(ctx, tx, p, "quote.currency_invalidated", c, map[string]any{"revision": revision, "code": linkRevokedByCurrency})
}

func (l *ProjectLinks) record(ctx context.Context, tx db.Tx, p authz.Principal, action string, c quoteCurrencyChange, data map[string]any) error {
	data["project_id"], data["from_currency"], data["to_currency"] = c.projectID.String(), c.from, c.to
	if err := l.audit.Record(ctx, tx, audit.Entry{TenantID: p.TenantID, ActorUserID: &p.UserID, Action: action, TargetType: "quote",
		TargetID: &c.quoteID, Data: data}); err != nil {
		return fmt.Errorf("quote: audit %s: %w", action, err)
	}
	return nil
}

// requireSupportedQuotes is the one place that says which quotes the provider handles in this phase: every one but the approved, which
// arrive with the approval (005/DD-16).
// T-005-B304, T-005-B504 (005/DD-16, INV-6, INV-24)
func requireSupportedQuotes(ctx context.Context, q *store.Queries, tenantID, projectID uuid.UUID) error {
	unsupported, err := q.ProjectHasUnsupportedQuotes(ctx, store.ProjectHasUnsupportedQuotesParams{TenantID: tenantID, ProjectID: projectID})
	if err != nil {
		return fmt.Errorf("quote: look for unsupported quotes: %w", db.MapError(err))
	}
	if unsupported {
		return ErrUnsupportedQuoteState
	}
	return nil
}

func validCurrency(c string) bool { return c == "ARS" || c == "USD" }
