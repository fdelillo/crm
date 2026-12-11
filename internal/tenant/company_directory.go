package tenant

import (
	"context"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/tenant/store"
	"github.com/google/uuid"
)

// CompanyIDs returns the id of every company, ordered by id, with one transaction as crm_worker. It sees nothing else of them: the
// caller then works on each company with the role of that company. It satisfies project.CompanyDirectory, which the hourly cleanup of
// retired attachments uses, and the reprovision uses it too.
// T-004-B610 (ADR-037 §2, ADR-005)
func (s *Service) CompanyIDs(ctx context.Context) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := s.runner.InSystemTx(ctx, db.RoleWorker, func(ctx context.Context, tx db.Tx) error {
		var err error
		ids, err = store.New(tx).ListTenantIDs(ctx)
		return db.MapError(err)
	})
	if err != nil {
		return nil, err
	}
	return ids, nil
}
