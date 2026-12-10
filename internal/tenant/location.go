package tenant

import (
	"context"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/tenant/store"
	"github.com/google/uuid"
)

// LocationInTx is the time zone of the company, read in the caller's transaction. Modules that need the day of the
// company (the delivery date of a project is a day, not an instant) ask it through a port of their own, so none of them
// imports tenant or reads its table. A company that does not exist (or is not the transaction's) is db.ErrNotFound.
// T-004-B102 (004/FR-007, DD-3: the local day of the company)
func (s *Service) LocationInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID) (*time.Location, error) {
	row, err := store.New(tx).GetTenantSummary(ctx, tenantID)
	if err != nil {
		return nil, db.MapError(err)
	}
	loc, err := time.LoadLocation(row.Timezone)
	if err != nil {
		return nil, fmt.Errorf("tenant: load the time zone of the company: %w", err)
	}
	return loc, nil
}
