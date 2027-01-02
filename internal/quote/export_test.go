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

// ReconcileDuplicate, ReconcileDiscard and ReconcileCancel run the reconciliation of their command as the service does after a COMMIT
// whose answer was lost.
func (s *Service) ReconcileDuplicate(ctx context.Context, p authz.Principal, quoteID, projectID uuid.UUID, in NewCopy) (Result, error) {
	norm, fields := normalizeCopy(in)
	if fields != nil {
		return Result{}, fields
	}
	return s.reconcile(ctx, p, projectID, norm.RequestID, copyFingerprint(p, quoteID, norm), ErrCommitAnswerLost)
}

func (s *Service) ReconcileDiscard(ctx context.Context, p authz.Principal, quoteID, projectID uuid.UUID, in NewRetirement) (Result, error) {
	return s.reconcileRetirement(ctx, p, quoteID, projectID, in, discardRule)
}

func (s *Service) ReconcileCancel(ctx context.Context, p authz.Principal, quoteID, projectID uuid.UUID, in NewRetirement) (Result, error) {
	return s.reconcileRetirement(ctx, p, quoteID, projectID, in, cancelRule)
}

func (s *Service) reconcileRetirement(ctx context.Context, p authz.Principal, quoteID, projectID uuid.UUID, in NewRetirement, rule retirementRule) (Result, error) {
	norm, fields := normalizeRetirement(in, rule)
	if fields != nil {
		return Result{}, fields
	}
	return s.reconcile(ctx, p, projectID, norm.RequestID, retirementFingerprint(p, quoteID, norm, rule), ErrCommitAnswerLost)
}

// ReconcileSend and ReconcileRevokeLink run the reconciliation of their command as the service does after a COMMIT whose answer was lost.
func (s *Service) ReconcileSend(ctx context.Context, p authz.Principal, quoteID, projectID uuid.UUID, in NewEmission) (Result, error) {
	return s.reconcile(ctx, p, projectID, in.RequestID, emissionFingerprint(p, quoteID, in), ErrCommitAnswerLost)
}

func (s *Service) ReconcileRevokeLink(ctx context.Context, p authz.Principal, quoteID, projectID uuid.UUID, in NewRetirement) (Result, error) {
	return s.reconcileRetirement(ctx, p, quoteID, projectID, in, revokeRule)
}

// SignedLink is a link whose signature is right, whatever its company and its id, as the router gives it to the service.
func SignedLink(tenantID, linkID uuid.UUID) PublicLink {
	return PublicLink{tenantID: tenantID, linkID: linkID}
}
