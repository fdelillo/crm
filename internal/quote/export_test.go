package quote

import (
	"context"
	"errors"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/google/uuid"
)

// ErrCommitAnswerLost stands for the error of a COMMIT whose answer never arrived, for the reconciliation tests.
var ErrCommitAnswerLost = errors.New("test: the answer of the commit was lost")

// ReconcileCreate runs the reconciliation of a creation as the service does after a COMMIT whose answer was lost, so a test can
// run it while the transaction of the command is still in flight.
func (s *Service) ReconcileCreate(ctx context.Context, p authz.Principal, in NewQuote) (Result, error) {
	norm, fields := normalizeNewQuote(in)
	if fields != nil {
		return Result{}, fields
	}
	return s.reconcile(ctx, p, norm.ProjectID, norm.RequestID, createFingerprint(p, norm), ErrCommitAnswerLost)
}

// ErrApprovalNotDelivered is the wiring error of a deployment with every approval provider installed and no approval flow.
var ErrApprovalNotDelivered = errApprovalNotDelivered

// ReconcileReplace runs the reconciliation of a replacement as the service does after a COMMIT whose answer was lost.
func (s *Service) ReconcileReplace(ctx context.Context, p authz.Principal, quoteID, projectID uuid.UUID, in Replacement) (Result, error) {
	norm, fields := normalizeReplacement(in)
	if fields != nil {
		return Result{}, fields
	}
	return s.reconcile(ctx, p, projectID, norm.RequestID, replaceFingerprint(p, quoteID, norm), ErrCommitAnswerLost)
}
