package quote

import (
	"context"
	"errors"
	"fmt"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/fdelillo/crm/internal/quote/store"
	"github.com/google/uuid"
)

// Approve is the guard of the approval of a quote while its providers are not real (005/DD-1, §4.6). The permissions come first
// (quotes.manage, projects.manage and quotes.approve: an Operator is refused even with an id that does not exist), then the
// quote has to be the company's, and only then the providers are asked: with the operations of 006, the ledger of 007 or the
// frontier of 004 missing, the answer is ErrCapabilityUnavailable before anything is written. Nothing is ever approved here:
// there is no debt, no payment schedule and no receipt.
// T-005-B106 (005/FR-008, FR-017, BR-06, DD-1, DD-8, ADR-035, ADR-041, INV-9, INV-10)
func (s *Service) Approve(ctx context.Context, p authz.Principal, quoteID uuid.UUID) error {
	if !canManage(p) || !authz.Can(p.Role, authz.QuotesApprove) {
		return authz.ErrForbidden
	}
	return s.approvalGuard(ctx, p, quoteID, "approve", s.d.ProjectApprovals.QuoteApprovalAvailable())
}

// VoidApproval is the guard of the void of an approval, the only door of an operation with owner quote (005/plan §4.7). Besides
// the permissions of Approve it needs movements.void, and besides its providers the retirement of the payment schedule of phase
// 8 of 004. Nothing is voided here.
// T-005-B106 (005/FR-008, FR-017, BR-06, BR-07, DD-1, DD-8, DD-11, ADR-041, INV-9, INV-10)
func (s *Service) VoidApproval(ctx context.Context, p authz.Principal, quoteID uuid.UUID) error {
	if !canManage(p) || !authz.Can(p.Role, authz.QuotesApprove) || !authz.Can(p.Role, authz.MovementsVoid) {
		return authz.ErrForbidden
	}
	frontier := s.d.ProjectApprovals.QuoteApprovalAvailable() && s.d.ProjectApprovals.QuoteApprovalRetireAvailable()
	return s.approvalGuard(ctx, p, quoteID, "void_approval", frontier)
}

// approvalGuard checks, in one transaction that writes nothing, that the quote is the company's and that every provider of the
// action is installed. A provider that is not installed is the 409 of the capability, counted in the log. An installed one is
// asked under the lock of the project, as the approval will: if it fails the answer is the recoverable ErrProviderFailed, never
// a capability that is off. If every provider is installed and answers, this build still has no approval flow: that is a wiring
// error (500), never a success.
func (s *Service) approvalGuard(ctx context.Context, p authz.Principal, quoteID uuid.UUID, action string, frontier bool) error {
	return s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		row, err := store.New(tx).GetQuote(ctx, store.GetQuoteParams{TenantID: p.TenantID, ID: quoteID})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("quote: get quote: %w", db.MapError(err))
		}
		if !s.d.Ledger.Available() || !frontier {
			capabilityRejections.Add(action, 1)
			s.d.Logger.InfoContext(ctx, "quote capability not installed", "event", "quote_capability_unavailable", "action", action,
				"request_id", httpx.RequestIDFrom(ctx))
			return ErrCapabilityUnavailable
		}
		if _, err := s.d.Projects.LockCommercialProjectInTx(ctx, tx, p, row.ProjectID); err != nil {
			return projectError(err)
		}
		if _, err := s.d.Ledger.ApprovalGuardInTx(ctx, tx, p, row.ProjectID); err != nil {
			if errors.Is(err, context.Canceled) {
				return err
			}
			return fmt.Errorf("%w: %w", ErrProviderFailed, err)
		}
		s.d.Logger.ErrorContext(ctx, "approval providers installed without the approval flow", "event", "quote_approval_not_delivered", "action", action,
			"request_id", httpx.RequestIDFrom(ctx))
		return errApprovalNotDelivered
	})
}
