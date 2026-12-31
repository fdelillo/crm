package quote

import (
	"context"
	"errors"
	"fmt"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote/store"
	"github.com/google/uuid"
)

// ErrUnsupportedQuoteState is the answer of the provider of links for a project with a quote in a status it cannot handle yet: a
// sent (expired included) or approved quote before the phases that extend it. It is never "no links" (005/DD-16).
var ErrUnsupportedQuoteState = errors.New("quote: the project has quotes whose links are not handled yet")

// ProjectLinks is the provider of project.CommercialLinks for the quotes of 005 (005/DD-16, ADR-048). Both methods run in the
// transaction of the caller, which already holds the lock of the project: they take only rows of app.quotes of that project,
// in the order of their ids, never settings, the counter, parties or users, never call back into project and never open a
// transaction of their own (ADR-043). They leave no receipt: the command belongs to 004 (DD-2).
// T-005-B108, T-005-B304 (005/DD-16, ADR-048, INV-7, INV-23, INV-24)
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

// CheckIdentityChangeInTx says what the quotes of a project fix. A draft, and a discarded or cancelled quote that was never sent, fix
// neither the customer nor the currency; one that was sent before it was retired still fixes the customer, because the client had it
// in their hands (INV-6). Its documents will prove it when they exist; until then its history does. A sent or approved quote is an
// error until the phases that know what it fixes (DD-16): the customer or the currency of the project never change past it unseen.
// HasCommittedLinks is never this provider's: the monetary links are the ledger's.
func (l *ProjectLinks) CheckIdentityChangeInTx(ctx context.Context, tx db.Tx, tenantID, projectID uuid.UUID) (project.IdentityChangeState, error) {
	q := store.New(tx)
	if err := requireSupportedQuotes(ctx, q, tenantID, projectID); err != nil {
		return project.IdentityChangeState{}, err
	}
	sent, err := q.ProjectHasRetiredSentQuotes(ctx, store.ProjectHasRetiredSentQuotesParams{TenantID: tenantID, ProjectID: projectID})
	if err != nil {
		return project.IdentityChangeState{}, fmt.Errorf("quote: look for quotes that were sent: %w", db.MapError(err))
	}
	return project.IdentityChangeState{HasEverSentQuote: sent}, nil
}

// ChangeProjectCurrencyInTx recodes every draft of the project to the new currency without converting any amount: currency,
// revision + 1, updated_by and updated_at, the currency of every line (its unit price and its subtotal; the discount by amount has
// the currency of the quote), and one audit quote.currency_recoded per draft with ids and currencies only (no reason, no amount).
// The cents stay as they are, so the totals keep their cents in the new currency. A draft that already has the new currency is left
// as it is, and so is a discarded or cancelled quote: it is over, and keeps the currency it had. Any failure is returned, and the
// runner of 004 rolls back the change of the project too.
// T-005-B204, T-005-B304 (005/DD-16, INV-7, INV-24): the lines follow their draft from phase 2 on.
func (l *ProjectLinks) ChangeProjectCurrencyInTx(ctx context.Context, tx db.Tx, p authz.Principal, projectID uuid.UUID, in project.CurrencyChangeInput) (project.CurrencyChangeResult, error) {
	if !validCurrency(in.FromCurrency) || !validCurrency(in.ToCurrency) || in.FromCurrency == in.ToCurrency {
		return project.CurrencyChangeResult{}, fmt.Errorf("quote: invalid change of currency %q to %q", in.FromCurrency, in.ToCurrency)
	}
	q := store.New(tx)
	if err := requireSupportedQuotes(ctx, q, p.TenantID, projectID); err != nil {
		return project.CurrencyChangeResult{}, err
	}
	drafts, err := q.LockProjectDrafts(ctx, store.LockProjectDraftsParams{TenantID: p.TenantID, ProjectID: projectID})
	if err != nil {
		return project.CurrencyChangeResult{}, fmt.Errorf("quote: lock drafts: %w", db.MapError(err))
	}
	now := storedInstant(l.clock.Now())
	changed := false
	for _, d := range drafts {
		if d.Currency == in.ToCurrency {
			continue
		}
		revision, err := q.RecodeDraft(ctx, store.RecodeDraftParams{Currency: in.ToCurrency, ActorUserID: p.UserID, Now: now, TenantID: p.TenantID, ID: d.ID})
		if err != nil {
			return project.CurrencyChangeResult{}, fmt.Errorf("quote: recode draft: %w", db.MapError(err))
		}
		if err := q.RecodeDraftItems(ctx, store.RecodeDraftItemsParams{Currency: in.ToCurrency, TenantID: p.TenantID, QuoteID: d.ID}); err != nil {
			return project.CurrencyChangeResult{}, fmt.Errorf("quote: recode draft items: %w", db.MapError(err))
		}
		id := d.ID
		if err := l.audit.Record(ctx, tx, audit.Entry{TenantID: p.TenantID, ActorUserID: &p.UserID, Action: "quote.currency_recoded", TargetType: "quote",
			TargetID: &id, Data: map[string]any{"project_id": projectID.String(), "from_currency": d.Currency, "to_currency": in.ToCurrency,
				"revision": revision}}); err != nil {
			return project.CurrencyChangeResult{}, fmt.Errorf("quote: audit currency recoded: %w", err)
		}
		changed = true
	}
	return project.CurrencyChangeResult{DraftsChanged: changed}, nil
}

// requireSupportedQuotes is the one place that says which quotes the provider handles in this phase: drafts and the ones that are over,
// discarded or cancelled. The sent ones arrive with the emission and the approved ones with the approval (005/DD-16).
// T-005-B304 (005/DD-16, INV-6, INV-24)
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
