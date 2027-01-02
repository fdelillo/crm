package quote

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/quote/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// The codes of the retirement of a link (005/data-model §3.6). A retirement of the quote closes its link with the code of its status.
const (
	linkRevokedByAdmin    = "admin"
	linkRevokedByCurrency = "currency_change"
)

// revokeRule validates the command of a revocation like the one of a cancellation: always with its reason.
var revokeRule = retirementRule{command: CommandRevokeLink, kind: RetirementLinkRevoked, action: "quote.link_revoked", alwaysReason: true}

// RevokeLink closes the public link of a sent quote for good: only an administrator, always with a reason, also in an archived project.
// The quote keeps its status and its PDF, which both roles still download; nothing opens the link again. A download that already started can
// finish and a PDF that was downloaded cannot be recovered. A quote with no active link (a draft, one that is over, or one already revoked)
// is ErrInvalidState, and the first retirement keeps its reason.
//
// The reason lives in the link and in the history of the quote: never in the audit nor in a log.
// T-005-B502 (005/US-3.7, FR-014, FR-015, FR-017, P-2, plan §4.4, ADR-039, INV-9, INV-15)
func (s *Service) RevokeLink(ctx context.Context, p authz.Principal, quoteID uuid.UUID, in NewRetirement, meta RequestMeta) (Result, error) {
	if !canRevokeLinks(p) {
		return Result{}, authz.ErrForbidden
	}
	norm, fields := normalizeRetirement(in, revokeRule)
	if fields != nil {
		return Result{}, s.RejectInvalidCommand(ctx, p, quoteID, in.RequestID, fields)
	}
	fp := retirementFingerprint(p, quoteID, norm, revokeRule)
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
		projectID = current.ProjectID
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
		if row.Revision != norm.ExpectedRevision {
			return ErrInvalidState
		}
		now := storedInstant(s.d.Clock.Now())
		links, err := q.RevokeQuoteLink(ctx, store.RevokeQuoteLinkParams{Now: now, ActorUserID: p.UserID, Code: linkRevokedByAdmin, Reason: textColumn(norm.Reason),
			TenantID: p.TenantID, QuoteID: row.ID})
		if err != nil {
			return fmt.Errorf("quote: revoke link: %w", db.MapError(err))
		}
		if len(links) != 1 {
			return ErrInvalidState
		}
		touched, err := q.TouchQuote(ctx, store.TouchQuoteParams{ActorUserID: p.UserID, Now: now, TenantID: p.TenantID, ID: row.ID})
		if err != nil {
			return fmt.Errorf("quote: touch quote: %w", db.MapError(err))
		}
		if _, err := q.InsertQuoteEvent(ctx, store.InsertQuoteEventParams{TenantID: p.TenantID, QuoteID: row.ID, Kind: string(RetirementLinkRevoked),
			FromStatus: row.StoredStatus, ToStatus: row.StoredStatus, Reason: textColumn(norm.Reason), RelatedID: nullUUID(&links[0]), ActorUserID: p.UserID, Now: now}); err != nil {
			return fmt.Errorf("quote: insert event: %w", db.MapError(err))
		}
		result, err := s.readQuote(ctx, tx, p, touched)
		if err != nil {
			return err
		}
		cmd, err := insertReceipt(ctx, q, store.InsertQuoteCommandParams{TenantID: p.TenantID, RequestID: norm.RequestID, ActorUserID: p.UserID,
			CommandKind: string(CommandRevokeLink), QuoteID: row.ID, ProjectID: row.ProjectID, FingerprintVersion: fingerprintVersion, Fingerprint: fp,
			ResultQuoteRevision: touched.Revision, ResultProjectRevision: ref.Revision, ResultStatus: string(result.Status), ResultWarningCode: pgtype.Text{}, Now: now})
		if err != nil {
			return err
		}
		if err := s.d.Audit.Record(ctx, tx, audit.Entry{TenantID: p.TenantID, ActorUserID: &p.UserID, Action: revokeRule.action, TargetType: "quote",
			TargetID: &row.ID, Data: map[string]any{"command_id": norm.RequestID.String(), "project_id": row.ProjectID.String(), "revision": touched.Revision,
				"code": linkRevokedByAdmin}, IP: meta.IP, UserAgent: meta.UserAgent}); err != nil {
			return fmt.Errorf("quote: audit %s: %w", revokeRule.action, err)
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
