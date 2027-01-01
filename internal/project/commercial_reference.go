package project

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project/store"
	"github.com/google/uuid"
)

// CommercialReference is what the commercial modules (the quotes of 005, and the ledger of 007 when it exists) read of a project
// inside their own transaction: its identity (with the number and the name their documents show), customer, currency, revision, archive
// and origin. It carries nothing else of the project, and no amount (004/plan §7, 005/plan §7, 005/data-model §3.5).
type CommercialReference struct {
	ID         uuid.UUID
	Number     string // P-0001
	Name       string
	CustomerID uuid.UUID
	Currency   string
	Revision   int64
	Archived   bool
	Origin     string // normal | ongoing
}

// LockCommercialProjectInTx takes the lock of the project, FOR NO KEY UPDATE, in the caller's transaction, and returns its
// reference. It opens no transaction, takes no other lock and does not reject an archived project: the caller decides what the
// archive means once it recognized a replay, and a reconciliation must be able to wait for an archived project too (005/INV-18).
// A project that does not exist or is another company's is ErrNotFound.
// T-005-B102 (005/plan §4.2, §7, DD-2, INV-18; 004/plan §7)
func (s *Service) LockCommercialProjectInTx(ctx context.Context, tx db.Tx, p authz.Principal, id uuid.UUID) (CommercialReference, error) {
	if !authz.Can(p.Role, authz.ProjectsManage) {
		return CommercialReference{}, authz.ErrForbidden
	}
	row, err := store.New(tx).LockProject(ctx, store.LockProjectParams{TenantID: p.TenantID, ID: id})
	if err != nil {
		if isNotFound(err) {
			return CommercialReference{}, ErrNotFound
		}
		return CommercialReference{}, fmt.Errorf("project: lock commercial project: %w", db.MapError(err))
	}
	return commercialReferenceOf(row), nil
}

// CommercialProjectInTx reads the same reference with no lock, for the reads of the commercial modules (a list of quotes of a
// project answers 404 for a project that is not the company's, archived or not).
// T-005-B102 (005/plan §7, DD-5)
func (s *Service) CommercialProjectInTx(ctx context.Context, tx db.Tx, p authz.Principal, id uuid.UUID) (CommercialReference, error) {
	if !authz.Can(p.Role, authz.ProjectsManage) {
		return CommercialReference{}, authz.ErrForbidden
	}
	row, err := store.New(tx).GetProject(ctx, store.GetProjectParams{TenantID: p.TenantID, ID: id})
	if err != nil {
		if isNotFound(err) {
			return CommercialReference{}, ErrNotFound
		}
		return CommercialReference{}, fmt.Errorf("project: read commercial project: %w", db.MapError(err))
	}
	return commercialReferenceOf(row), nil
}

func commercialReferenceOf(row store.AppProject) CommercialReference {
	return CommercialReference{ID: row.ID, Number: formatNumber(row.Number), Name: row.Name, CustomerID: row.CustomerID, Currency: row.Currency, Revision: row.Revision,
		Archived: row.ArchivedAt != nil, Origin: row.Origin}
}
