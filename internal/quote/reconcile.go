package quote

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/google/uuid"
)

// reconcileTimeout bounds the wait for the project of a COMMIT whose answer was lost. It does not depend on the request, which may
// be gone: the same 5 seconds as the reconciliations of 004 (005/plan §4.2, INV-18).
const reconcileTimeout = 5 * time.Second

// commitOutcome is what a reconciliation proves about a COMMIT whose answer was lost.
type commitOutcome string

const (
	outcomeCommitted  commitOutcome = "committed"   // the receipt of the request is there
	outcomeRolledBack commitOutcome = "rolled_back" // the project was taken and there is no receipt of the request
	outcomeUnknown    commitOutcome = "unknown"     // the project could not be taken in time or the database could not be read
)

// reconcile decides what a lost COMMIT answer means for a command of 005. In a new transaction, with a context of its own of up to
// five seconds, it first takes the lock of the project the command locked before its first write, and only then looks for the
// receipt of the request. A transaction still in flight holds that lock until it ends, so the lookup can only see its final
// outcome (INV-18). It never waits for the quote the command created (invisible until the COMMIT and absent after a rollback) nor
// for the counter (of the whole company, and not created by the command):
//   - the receipt of this request: the command committed and its result is answered;
//   - no receipt (or one of another command): the rollback is proved and the caller can send the same request again;
//   - the project cannot be taken in time or the database cannot be read: nothing is proved, ErrOutcomeUnknown keeps the request.
//
// It never repeats the command.
// T-005-B102 (005/plan §4.2, DD-2, INV-18; 007/INV-20)
func (s *Service) reconcile(ctx context.Context, p authz.Principal, projectID, requestID uuid.UUID, fp []byte, commitErr error) (Result, error) {
	rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), reconcileTimeout)
	defer cancel()
	started := s.d.Clock.Now()
	var out Result
	found := false
	readErr := s.d.Runner.InTenantTx(rctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if _, err := s.d.Projects.LockCommercialProjectInTx(ctx, tx, p, projectID); err != nil {
			return projectError(err)
		}
		res, ok, err := s.replay(ctx, tx, p, requestID, fp)
		if errors.Is(err, ErrRequestConflict) {
			return nil // the request is another command's: this attempt did not commit
		}
		out, found = res, ok
		return err
	})
	outcome := outcomeUnknown
	if readErr == nil {
		outcome = outcomeRolledBack
		if found {
			outcome = outcomeCommitted
		}
	}
	waited := s.d.Clock.Now().Sub(started)
	uncertainCommits.Add(string(outcome), 1)
	reconcileWaits.Add(waitBucket(waited), 1)
	// Ids and the outcome only: never the error of the database as it came, a text or an amount (005/plan §12.1, INV-16).
	s.d.Logger.WarnContext(rctx, "quote commit result uncertain", "event", "quote_commit_uncertain", "outcome", string(outcome),
		"tenant_id", p.TenantID.String(), "project_id", projectID.String(), "wait_ms", waited.Milliseconds(),
		"request_id", httpx.RequestIDFrom(ctx))
	switch outcome {
	case outcomeCommitted:
		s.d.Logger.InfoContext(rctx, "quote commit reconciled", "event", "quote_commit_reconciled", "tenant_id", p.TenantID.String(),
			"project_id", projectID.String(), "quote_id", out.Quote.ID.String(), "request_id", httpx.RequestIDFrom(ctx))
		return out, nil
	case outcomeRolledBack:
		return Result{}, commitErr
	default:
		return Result{}, fmt.Errorf("%w: %w", ErrOutcomeUnknown, commitErr)
	}
}
