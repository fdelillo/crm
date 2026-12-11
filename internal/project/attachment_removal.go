package project

import (
	"context"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project/store"
	"github.com/google/uuid"
)

// RemoveAttachment retires a file of a project: the author or whoever has the administrative faculty (settings.manage) may, and a
// closed or archived project allows it. The retirement is one transaction that marks the reference as removed and audits, with the
// project locked; only after it commits the object is deleted from the store. A Delete that fails does not bring the file back and
// does not fail the retirement: the row says the cleanup is pending, the failure is logged, and repeating the retirement (a 204
// that audits nothing and changes neither the author nor the instant) retries the Delete and records that it was confirmed.
//
// If the COMMIT of the retirement fails with no answer, nothing is deleted until a reread under the project lock proves the
// retirement (004/DD-11): an object of a file that may still be active is never deleted. The revision of the project does not move:
// the data of the project did not change, and an archived project can have a file retired.
// T-004-B402, T-004-B404 (004/US-6.4, FR-006, FR-013, P-5, DD-10, DD-11, ADR-036, INV-14, NFR-004)
func (s *Service) RemoveAttachment(ctx context.Context, p authz.Principal, projectID, attachmentID uuid.UUID, meta RequestMeta) error {
	if !authz.Can(p.Role, authz.ProjectsManage) {
		return authz.ErrForbidden
	}
	var row store.AppProjectAttachment
	var now time.Time
	completed := false
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		completed = false
		q := store.New(tx)
		if err := s.requireVisibleProject(ctx, q, p.TenantID, projectID); err != nil {
			return err
		}
		seen, err := s.projectAttachment(ctx, q, p.TenantID, projectID, attachmentID)
		if err != nil {
			return err
		}
		if seen.AuthorUserID != p.UserID && !authz.Can(p.Role, authz.SettingsManage) {
			return authz.ErrForbidden
		}
		if _, err := q.LockProject(ctx, store.LockProjectParams{TenantID: p.TenantID, ID: projectID}); err != nil {
			return fmt.Errorf("project: lock project: %w", db.MapError(err))
		}
		// Another retirement may have committed while this one waited for the lock: the row is read again under it.
		if row, err = s.projectAttachment(ctx, q, p.TenantID, projectID, attachmentID); err != nil {
			return err
		}
		now = storedInstant(s.d.Clock.Now()) // the one reading of the clock of the operation, also for the confirmation of the Delete
		if row.RemovedAt == nil {
			if row, err = q.RetireProjectAttachment(ctx, store.RetireProjectAttachmentParams{TenantID: p.TenantID, ProjectID: projectID, ID: attachmentID,
				RemovedByUserID: uuid.NullUUID{UUID: p.UserID, Valid: true}, Now: &now}); err != nil {
				return fmt.Errorf("project: retire attachment: %w", db.MapError(err))
			}
			if err := s.d.Audit.Record(ctx, tx, audit.Entry{TenantID: p.TenantID, ActorUserID: &p.UserID, Action: "project.attachment_removed", TargetType: "attachment",
				TargetID: &row.ID, Data: map[string]any{"project_id": projectID.String()}, IP: meta.IP, UserAgent: meta.UserAgent}); err != nil {
				return fmt.Errorf("project: audit attachment removed: %w", err)
			}
		}
		completed = true
		return nil
	})
	if err != nil {
		if !completed {
			return err
		}
		retired, reconciled, rerr := s.reconcileRemoval(ctx, p, projectID, attachmentID, err)
		if rerr != nil {
			return rerr
		}
		row, now = retired, reconciled
	}
	if row.ObjectDeletedAt == nil {
		s.finishCleanup(ctx, p.TenantID, row, now)
	}
	return nil
}

// reconcileRemoval decides what a lost COMMIT answer means for a retirement, like reconcileUpload does for an upload: a file that is
// retired after a locked reread is a retirement that happened (by this attempt or by another, which is the same to its object);
// a file still active proves the rollback; an unreadable database proves nothing.
func (s *Service) reconcileRemoval(ctx context.Context, p authz.Principal, projectID, attachmentID uuid.UUID, commitErr error) (store.AppProjectAttachment, time.Time, error) {
	reconcile, cancel := context.WithTimeout(context.WithoutCancel(ctx), reconcileTimeout)
	defer cancel()
	var row store.AppProjectAttachment
	var now time.Time
	readErr := s.d.Runner.InTenantTx(reconcile, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		if _, err := q.LockProject(ctx, store.LockProjectParams{TenantID: p.TenantID, ID: projectID}); err != nil {
			return fmt.Errorf("project: lock project: %w", db.MapError(err))
		}
		var err error
		row, err = s.projectAttachment(ctx, q, p.TenantID, projectID, attachmentID)
		now = storedInstant(s.d.Clock.Now())
		return err
	})
	outcome := outcomeUnknown
	if readErr == nil {
		outcome = outcomeRolledBack
		if row.RemovedAt != nil {
			outcome = outcomeCommitted
		}
	}
	s.d.Logger.WarnContext(reconcile, "project commit result uncertain", "event", "project_commit_uncertain", "outcome", string(outcome),
		"operation", "attachment_removal", "tenant_id", p.TenantID.String(), "project_id", projectID.String(), "request_id", requestIDOf(reconcile))
	switch outcome {
	case outcomeCommitted:
		return row, now, nil
	case outcomeRolledBack:
		return store.AppProjectAttachment{}, time.Time{}, commitErr
	default:
		return store.AppProjectAttachment{}, time.Time{}, fmt.Errorf("%w: %w", ErrOutcomeUnknown, commitErr)
	}
}

// finishCleanup deletes the object of a retired file and, only when the store confirmed it, records that. It runs after the retirement
// is committed and independent of the request that asked for it: a canceled request still leaves the object cleaned up or the
// cleanup pending, never half-recorded. A failure of either step is logged and leaves the cleanup pending for the next try.
func (s *Service) finishCleanup(ctx context.Context, tenantID uuid.UUID, row store.AppProjectAttachment, now time.Time) {
	s.cleanUpObject(ctx, tenantID, row.ProjectID, row.ID, row.ObjectKey, now, "retirement", "record")
}

// cleanupResult is how far the cleanup of one retired file got.
type cleanupResult int

const (
	cleanupDeleteFailed    cleanupResult = iota // the store did not confirm the Delete: nothing was recorded
	cleanupRecordFailed                         // the store confirmed the Delete and the record could not be written
	cleanupRecorded                             // the Delete is confirmed and this call recorded it
	cleanupAlreadyRecorded                      // the Delete is confirmed and somebody else had recorded it
)

// cleanUpObject is the one step "Delete, and only if the store confirmed it, record" that the retirement of a file and the hourly
// sweep share (ADR-037); the phases only say which of them logs. Both parts are bounded and survive the cancellation of ctx. The Delete
// does not hold a connection, and the record is its own short transaction without the project lock: the condition of the UPDATE is
// what makes the record happen once.
// T-004-B404, T-004-B609 (ADR-036, ADR-037 §5, INV-14, INV-18)
func (s *Service) cleanUpObject(ctx context.Context, tenantID, projectID, attachmentID uuid.UUID, key string, now time.Time, deletePhase, recordPhase string) cleanupResult {
	if !s.deleteObject(ctx, key, tenantID, projectID, attachmentID, deletePhase) {
		return cleanupDeleteFailed
	}
	mark, cancel := context.WithTimeout(context.WithoutCancel(ctx), reconcileTimeout)
	defer cancel()
	var affected int64
	err := s.d.Runner.InTenantTx(mark, tenantID, func(ctx context.Context, tx db.Tx) error {
		var err error
		affected, err = store.New(tx).MarkProjectAttachmentObjectDeleted(ctx, store.MarkProjectAttachmentObjectDeletedParams{TenantID: tenantID, ProjectID: projectID, ID: attachmentID, Now: now})
		return err
	})
	if err != nil {
		s.d.Logger.WarnContext(mark, "attachment cleanup could not be recorded", withRequestID(mark, "event", "attachment_cleanup_failed", "phase", recordPhase,
			"tenant_id", tenantID.String(), "project_id", projectID.String(), "attachment_id", attachmentID.String())...)
		return cleanupRecordFailed
	}
	if affected == 0 {
		return cleanupAlreadyRecorded
	}
	return cleanupRecorded
}

// withRequestID adds the id of the request to a log event when there is one: the work that nobody asked for (the sweep) has none.
func withRequestID(ctx context.Context, args ...any) []any {
	if id := requestIDOf(ctx); id != "" {
		return append(args, "request_id", id)
	}
	return args
}

// projectAttachment reads a file of a project, with no lock: ErrNotFound for one that does not exist, is of another project or of
// another company.
func (s *Service) projectAttachment(ctx context.Context, q *store.Queries, tenantID, projectID, attachmentID uuid.UUID) (store.AppProjectAttachment, error) {
	row, err := q.GetProjectAttachment(ctx, store.GetProjectAttachmentParams{TenantID: tenantID, ProjectID: projectID, ID: attachmentID})
	if err != nil {
		if isNotFound(err) {
			return store.AppProjectAttachment{}, ErrNotFound
		}
		return store.AppProjectAttachment{}, fmt.Errorf("project: get attachment: %w", db.MapError(err))
	}
	return row, nil
}
