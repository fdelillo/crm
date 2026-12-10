package project

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project/store"
	"github.com/google/uuid"
)

// requireNotArchived is the one guard of the archive: an archived project is read-only, so every command that adds or changes
// something of it (the correction, the move, a note, a file) asks it before it writes anything or consults a provider. What stays
// possible on an archived project is decided by not calling it: every read, the retirement of a file (004/P-5) and the
// operations of the financial owners, which are theirs (004/US-7.2).
// T-004-B501 (004/FR-011, US-7.2, DD-5)
func requireNotArchived(row store.AppProject) error {
	if row.ArchivedAt != nil {
		return ErrInvalidState
	}
	return nil
}

// Archive takes a project out of the default lists and makes it read-only, keeping its stage, its number, its customer and
// everything that hangs from it. It does not look at money: a balance, a cost or an open job do not block it, and it never
// cancels or voids anything (004/P-3). A project that is already archived is answered as it is, whatever revision comes with the
// call, and writes nothing; otherwise the revision must be the current one.
// T-004-B501 (004/US-7.1, FR-011, FR-013, DD-4, DD-5, INV-6, INV-16)
func (s *Service) Archive(ctx context.Context, p authz.Principal, id uuid.UUID, expectedRevision int64, meta RequestMeta) (Result, error) {
	return s.setArchived(ctx, p, id, expectedRevision, true, meta)
}

// Restore brings an archived project back to the lists, with the same number, stage, customer and history. The customer has to
// be active and have the role: a customer that is not (archived or without the role) is ErrInvalidState, one that is not the
// company's is ErrNotFound, and the customer is never changed on the way. The customer is locked before the project, in the
// order of the design (004/DD-4). A project that is not archived is answered as it is and writes nothing.
// T-004-B501 (004/US-7.3, FR-011, FR-013, BR-04, DD-4, DD-5, INV-3, INV-6)
func (s *Service) Restore(ctx context.Context, p authz.Principal, id uuid.UUID, expectedRevision int64, meta RequestMeta) (Result, error) {
	return s.setArchived(ctx, p, id, expectedRevision, false, meta)
}

// setArchived is the transition of both commands. The state already reached is checked before the revision, with a read that
// takes no lock and again under the lock, so a repeated command or a concurrent one that arrives second is the same no-op.
func (s *Service) setArchived(ctx context.Context, p authz.Principal, id uuid.UUID, expectedRevision int64, archive bool, meta RequestMeta) (Result, error) {
	if !authz.Can(p.Role, authz.ProjectsManage) {
		return Result{}, authz.ErrForbidden
	}
	if expectedRevision < 1 || expectedRevision > maxRevisionValue {
		return Result{}, FieldErrors{"expected_revision": "invalid_value"}
	}
	action := "project.restored"
	if archive {
		action = "project.archived"
	}
	reached := func(row store.AppProject) bool { return (row.ArchivedAt != nil) == archive }
	var out Result
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		seen, err := s.visibleProject(ctx, q, p.TenantID, id)
		if err != nil {
			return err
		}
		sheet := func(row store.AppProject) error {
			out.Project, err = s.one(ctx, tx, p, row)
			out.Warnings = []WarningCode{}
			return err
		}
		if reached(seen) {
			return sheet(seen)
		}
		if seen.Revision != expectedRevision {
			return ErrInvalidState
		}
		if !archive {
			if err := s.requireCustomer(ctx, tx, p.TenantID, seen.CustomerID); err != nil {
				return err
			}
		}
		row, err := q.LockProject(ctx, store.LockProjectParams{TenantID: p.TenantID, ID: id})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("project: lock project: %w", db.MapError(err))
		}
		if reached(row) {
			return sheet(row)
		}
		if row.Revision != expectedRevision || row.CustomerID != seen.CustomerID {
			return ErrInvalidState
		}
		now := storedInstant(s.d.Clock.Now()) // the one reading of the clock: the instant of the write
		var updated store.AppProject
		if archive {
			updated, err = q.ArchiveProject(ctx, store.ArchiveProjectParams{TenantID: p.TenantID, ID: id, Now: &now})
		} else {
			updated, err = q.RestoreProject(ctx, store.RestoreProjectParams{TenantID: p.TenantID, ID: id, Now: now})
		}
		if err != nil {
			return fmt.Errorf("project: set archived: %w", db.MapError(err))
		}
		// An empty object: the audit says who and when, and the project says the rest (data-model §7).
		if err := s.d.Audit.Record(ctx, tx, audit.Entry{TenantID: p.TenantID, ActorUserID: &p.UserID, Action: action, TargetType: "project",
			TargetID: &id, Data: map[string]any{}, IP: meta.IP, UserAgent: meta.UserAgent}); err != nil {
			return fmt.Errorf("project: audit %s: %w", action, err)
		}
		return sheet(updated)
	})
	if err != nil {
		return Result{}, err
	}
	return out, nil
}
