package quote

import (
	"context"
	"fmt"
	"strconv"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/quote/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// retirementRule is what tells a discard from a cancellation; everything else of the two commands is the same.
type retirementRule struct {
	command CommandKind
	kind    RetirementKind
	status  Status
	action  string
	// alwaysReason: a cancellation always says why. A discard says it unless the quote is a draft, which only the lock can tell (P-2).
	alwaysReason bool
	// activeProject: a discard needs an active project; a cancellation corrects, so it is allowed in an archived one (005/plan §4.5).
	activeProject bool
}

var (
	discardRule = retirementRule{command: CommandDiscard, kind: RetirementDiscarded, status: StatusDiscarded, action: "quote.discarded", activeProject: true}
	cancelRule  = retirementRule{command: CommandCancel, kind: RetirementCancelled, status: StatusCancelled, action: "quote.cancelled", alwaysReason: true}
)

// normalizeRetirement validates a retirement without reading anything. A reason that comes has 1 to 2000 characters once trimmed: no
// reason and an empty one are not the same. The value is never kept in the error.
func normalizeRetirement(in NewRetirement, rule retirementRule) (NewRetirement, FieldErrors) {
	fields := FieldErrors{}
	out := in
	if in.RequestID == uuid.Nil {
		fields["request_id"] = "required"
	}
	if !validRevision(in.ExpectedRevision) {
		fields["expected_revision"] = "invalid_value"
	}
	switch {
	case in.Reason != nil:
		reason, code := trimmedText(*in.Reason, maxTextRunes)
		if code != "" {
			fields["reason"] = code
		}
		out.Reason = &reason
	case rule.alwaysReason:
		fields["reason"] = "required"
	}
	if len(fields) > 0 {
		return NewRetirement{}, fields
	}
	return out, nil
}

// retirementFingerprint covers the command, the quote, its revision and the reason, with whether there was one (005/data-model §3.7).
func retirementFingerprint(p authz.Principal, quoteID uuid.UUID, in NewRetirement, rule retirementRule) []byte {
	return fingerprint(p.TenantID, p.UserID, rule.command, in.RequestID,
		append([]string{quoteID.String(), strconv.FormatInt(in.ExpectedRevision, 10)}, optionalText(in.Reason)...)...)
}

// Discard ends a draft or a sent quote (expired included) of an active project: the client did not take it. The discard of a sent one
// has a reason. It never comes back; a copy is the way to go on (005/ADR-038).
// T-005-B302 (005/US-4.1, FR-001, FR-015, P-2, ADR-038)
func (s *Service) Discard(ctx context.Context, p authz.Principal, quoteID uuid.UUID, in NewRetirement, meta RequestMeta) (Result, error) {
	if !canManage(p) {
		return Result{}, authz.ErrForbidden
	}
	return s.retire(ctx, p, quoteID, in, meta, discardRule)
}

// Cancel ends a draft or a sent quote that should not have existed: only an administrator, always with a reason, also in an archived
// project. It does not clean an invalidation (005/P-2, FR-015).
// T-005-B302 (005/US-4.9, FR-001, FR-015, FR-017, P-2, ADR-038, INV-9)
func (s *Service) Cancel(ctx context.Context, p authz.Principal, quoteID uuid.UUID, in NewRetirement, meta RequestMeta) (Result, error) {
	if !canCancel(p) {
		return Result{}, authz.ErrForbidden
	}
	return s.retire(ctx, p, quoteID, in, meta, cancelRule)
}

// retire is the transaction both retirements share, with the same order as the replacement (005/plan §4.2): the 404 of the quote, the
// receipt of a request that already committed, the project and the quote locked, the receipt again, and only then the state, the
// project and the revision (409) and the reason a sent quote needs (422). It writes the status with the next revision, one immutable
// fact with the reason, the receipt and the audit. The content, the number and an invalidation stay as they are.
//
// The link of a quote that was sent is closed in the same transaction, unless an administrator had closed it before: that one keeps its own
// reason. The document stays (005/FR-015, INV-16).
func (s *Service) retire(ctx context.Context, p authz.Principal, quoteID uuid.UUID, in NewRetirement, meta RequestMeta, rule retirementRule) (Result, error) {
	norm, fields := normalizeRetirement(in, rule)
	if fields != nil {
		return Result{}, s.RejectInvalidCommand(ctx, p, quoteID, in.RequestID, fields)
	}
	fp := retirementFingerprint(p, quoteID, norm, rule)
	var out Result
	var projectID uuid.UUID
	completed := false
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		current, err := q.GetQuote(ctx, store.GetQuoteParams{TenantID: p.TenantID, ID: quoteID})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("quote: get quote: %w", db.MapError(err))
		}
		projectID = current.ProjectID // it never changes: the lock and the reconciliation can take it from this read
		if res, found, err := s.replay(ctx, tx, p, norm.RequestID, fp); err != nil || found {
			out = res
			return err
		}
		ref, err := s.d.Projects.LockCommercialProjectInTx(ctx, tx, p, projectID)
		if err != nil {
			return projectError(err)
		}
		row, err := q.LockQuote(ctx, store.LockQuoteParams{TenantID: p.TenantID, ID: quoteID})
		if err != nil {
			return fmt.Errorf("quote: lock quote: %w", db.MapError(err))
		}
		// The same request may have committed while this one waited for the locks.
		if res, found, err := s.replay(ctx, tx, p, norm.RequestID, fp); err != nil || found {
			out = res
			return err
		}
		if !canBeRetired(row.StoredStatus) || (rule.activeProject && ref.Archived) || row.Revision != norm.ExpectedRevision {
			return ErrInvalidState
		}
		if norm.Reason == nil && row.StoredStatus != string(StatusDraft) {
			return FieldErrors{"reason": "required"}
		}
		now := storedInstant(s.d.Clock.Now())
		retired, err := q.RetireQuote(ctx, store.RetireQuoteParams{ToStatus: string(rule.status), ActorUserID: p.UserID, Now: now, TenantID: p.TenantID, ID: row.ID})
		if err != nil {
			return fmt.Errorf("quote: retire quote: %w", db.MapError(err))
		}
		if _, err := q.RevokeQuoteLink(ctx, store.RevokeQuoteLinkParams{Now: now, ActorUserID: p.UserID, Code: string(rule.status), TenantID: p.TenantID, QuoteID: row.ID}); err != nil {
			return fmt.Errorf("quote: revoke link: %w", db.MapError(err))
		}
		if _, err := q.InsertQuoteEvent(ctx, store.InsertQuoteEventParams{TenantID: p.TenantID, QuoteID: row.ID, Kind: string(rule.kind),
			FromStatus: row.StoredStatus, ToStatus: retired.StoredStatus, Reason: textColumn(norm.Reason), ActorUserID: p.UserID, Now: now}); err != nil {
			return fmt.Errorf("quote: insert event: %w", db.MapError(err))
		}
		cmd, err := insertReceipt(ctx, q, store.InsertQuoteCommandParams{TenantID: p.TenantID, RequestID: norm.RequestID, ActorUserID: p.UserID,
			CommandKind: string(rule.command), QuoteID: row.ID, ProjectID: row.ProjectID, FingerprintVersion: fingerprintVersion, Fingerprint: fp,
			ResultQuoteRevision: retired.Revision, ResultProjectRevision: ref.Revision, ResultStatus: retired.StoredStatus, ResultWarningCode: pgtype.Text{}, Now: now})
		if err != nil {
			return err
		}
		// The audit names the quote, its project, the request, the revision and the status it had: the reason lives only in the history
		// of the quote (data-model §3.8, §7).
		if err := s.d.Audit.Record(ctx, tx, audit.Entry{TenantID: p.TenantID, ActorUserID: &p.UserID, Action: rule.action, TargetType: "quote",
			TargetID: &row.ID, Data: map[string]any{"command_id": norm.RequestID.String(), "project_id": row.ProjectID.String(), "revision": retired.Revision,
				"from_status": row.StoredStatus}, IP: meta.IP, UserAgent: meta.UserAgent}); err != nil {
			return fmt.Errorf("quote: audit %s: %w", rule.action, err)
		}
		result, err := s.readQuote(ctx, tx, p, retired)
		if err != nil {
			return err
		}
		out = Result{Quote: result, Receipt: receiptOf(cmd), Warnings: warningsOf(cmd)}
		completed = true
		return nil
	})
	switch {
	case err == nil:
		if completed {
			s.commandCommitted(ctx, p, out.Receipt)
		}
		return out, nil
	case !completed:
		return Result{}, err // the function failed (or never ran): the rollback is certain
	default:
		return s.reconcile(ctx, p, projectID, norm.RequestID, fp, err)
	}
}

// canBeRetired says which stored statuses a discard or a cancellation ends: a draft or a sent quote, expired included. An approved one
// is voided, not retired, and one that is already over has nothing left to end (005/plan §4.5).
func canBeRetired(storedStatus string) bool {
	return storedStatus == string(StatusDraft) || storedStatus == string(StatusSent)
}
