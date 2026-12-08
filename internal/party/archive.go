package party

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party/store"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

// Archive takes the party out of the lists and searches without deleting anything, and returns it as the caller may see
// it. The party must be visible (ErrNotFound) and the caller must be able to retire every active role it has, the ones
// the caller cannot see included (authz.ErrForbidden; for an operator, only a party that is just a customer). An
// archived party is no change: nothing is written or audited and updated_at stays (003/INV-10). A real change moves
// archived_at and updated_at with the clock read under the party lock and audits party.archived with no data. A balance
// does not prevent it (003/DD-3).
// T-003-B702 (003/FR-006, DD-3, DD-5, INV-3, INV-7, INV-10)
func (s *Service) Archive(ctx context.Context, p authz.Principal, id uuid.UUID, meta RequestMeta) (Party, error) {
	return s.setArchived(ctx, p, id, meta, true)
}

// Restore is Archive in reverse, with the same permission rule: it clears archived_at, audits party.restored, and a party
// that is not archived is no change.
// T-003-B702 (003/FR-006, DD-3, DD-5, INV-10)
func (s *Service) Restore(ctx context.Context, p authz.Principal, id uuid.UUID, meta RequestMeta) (Party, error) {
	return s.setArchived(ctx, p, id, meta, false)
}

func (s *Service) setArchived(ctx context.Context, p authz.Principal, id uuid.UUID, meta RequestMeta, archive bool) (Party, error) {
	canRetireAll := func(user authz.Role, current Party) bool {
		return !slices.ContainsFunc(current.Roles, func(r RoleAssignment) bool { return !canRetire(user, r.Role) })
	}
	return s.writeParty(ctx, p, id, meta, canRetireAll, func(ctx context.Context, w partyWriter, current Party) (bool, error) {
		if current.Archived == archive {
			return false, nil
		}
		action, archivedAt := "party.restored", (*time.Time)(nil)
		if archive {
			action, archivedAt = "party.archived", &w.now
		}
		if err := w.q.SetPartyArchived(ctx, store.SetPartyArchivedParams{TenantID: p.TenantID, ID: id, ArchivedAt: archivedAt, Now: w.now}); err != nil {
			return false, fmt.Errorf("party: set party archived: %w", db.MapError(err))
		}
		return true, w.record(ctx, w.tx, action, map[string]any{})
	})
}
