package ledger

import (
	"context"
	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/ledger/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/google/uuid"
)

func (s *Service) GetPurchase(ctx context.Context, p authz.Principal, id uuid.UUID) (Purchase, error) {
	if !authz.Can(p.Role, authz.PartyFinancesManage) {
		return Purchase{}, authz.ErrForbidden
	}
	var result Purchase
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		row, err := store.New(tx).GetPurchase(ctx, store.GetPurchaseParams{TenantID: p.TenantID, ID: id})
		if err != nil {
			return db.MapError(err)
		}
		refs, err := (operation.Operations{}).ReferencesInTx(ctx, tx, p.TenantID, []uuid.UUID{row.OperationID})
		if err != nil {
			return err
		}
		ref := refs[row.OperationID]
		ids := []uuid.UUID{ref.ActorID}
		if ref.Void != nil {
			ids = append(ids, ref.Void.ActorID)
		}
		authors, err := s.authors.AuthorsInTx(ctx, tx, p.TenantID, ids)
		if err != nil {
			return err
		}
		author, ok := authors[ref.ActorID]
		if !ok {
			return operation.ErrIntegrity
		}
		supplierID, err := store.New(tx).GetPurchaseLedgerParty(ctx, store.GetPurchaseLedgerPartyParams{TenantID: p.TenantID, LedgerID: row.LedgerID})
		if err != nil {
			return db.MapError(err)
		}
		if s.purchaseCategories == nil {
			return db.ErrUnavailable
		}
		category, err := s.purchaseCategories.CategoryForPurchaseInTx(ctx, tx, p.TenantID, row.CategoryID)
		if err != nil {
			return err
		}
		result = Purchase{ID: row.ID, OperationID: row.OperationID, SupplierID: supplierID, EffectiveOn: row.EffectiveOn.Time.Format("2006-01-02"), Amount: PurchaseCost{row.TotalCents, row.Currency}, Pending: PurchaseCost{row.TotalCents, row.Currency}, Category: PurchaseCategory{ID: category.ID, Name: category.Name, Type: string(category.Type), Archived: category.Archived}, Description: row.Description, ReceiptNumber: textPtr(row.ReceiptNumber), DueOn: datePtr(row.DueOn), Allocations: []PurchaseAllocationView{}, Author: PurchaseAuthor{ID: author.ID, Name: author.Name}, CreatedAt: row.CreatedAt}
		if ref.Void != nil {
			result.Pending.AmountCents = 0
			va, ok := authors[ref.Void.ActorID]
			if !ok {
				return operation.ErrIntegrity
			}
			result.Void = &PurchaseVoid{ID: ref.Void.ID, Reason: ref.Void.Reason, CreatedAt: ref.Void.CreatedAt, Author: PurchaseAuthor{ID: va.ID, Name: va.Name}}
		}
		allocations, err := store.New(tx).ListPurchaseAllocations(ctx, store.ListPurchaseAllocationsParams{TenantID: p.TenantID, PurchaseID: uuid.NullUUID{UUID: id, Valid: true}})
		if err != nil {
			return db.MapError(err)
		}
		if len(allocations) > 0 {
			if s.costProjects == nil {
				return db.ErrUnavailable
			}
			projectIDs := make([]uuid.UUID, len(allocations))
			for i := range allocations {
				projectIDs[i] = allocations[i].ProjectID
			}
			labels, err := s.costProjects.ProjectLabelsInTx(ctx, tx, p.TenantID, projectIDs)
			if err != nil {
				return err
			}
			byID := map[uuid.UUID]references.ProjectLabel{}
			for _, label := range labels {
				byID[label.ID] = label
			}
			for _, item := range allocations {
				label, ok := byID[item.ProjectID]
				if !ok {
					return operation.ErrIntegrity
				}
				v := PurchaseAllocationView{ID: item.ID, ProjectID: label.ID, Project: PurchaseProject{ID: label.ID, Number: label.Number, Name: label.Name, Archived: label.Archived}, Amount: PurchaseCost{item.AmountCents, item.Currency}, Mode: item.Mode}
				if item.BasisPoints.Valid {
					bp := item.BasisPoints.Int32
					v.BasisPoints = &bp
				}
				result.Allocations = append(result.Allocations, v)
			}
		}
		return nil
	})
	return result, db.MapError(err)
}

func (s *Service) ListPurchases(ctx context.Context, p authz.Principal, supplierID uuid.UUID, currency string, pendingOnly bool, limit, offset int) (PurchasePage, error) {
	if !authz.Can(p.Role, authz.PartyFinancesManage) {
		return PurchasePage{}, authz.ErrForbidden
	}
	if supplierID == uuid.Nil || limit < 1 || limit > 100 || offset < 0 || offset > 1_000_000 {
		return PurchasePage{}, ErrInvalidPurchase
	}
	page := PurchasePage{Items: []Purchase{}}
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if _, err := s.roles.LockRoleReferenceInTx(ctx, tx, p.TenantID, supplierID, party.RoleSupplier); err != nil {
			return db.MapError(err)
		}
		ledgerIDs, err := store.New(tx).ListSupplierLedgerIDs(ctx, store.ListSupplierLedgerIDsParams{TenantID: p.TenantID, SupplierID: supplierID})
		if err != nil {
			return db.MapError(err)
		}
		if len(ledgerIDs) == 0 {
			return nil
		}
		q := store.New(tx)
		selected := make([]store.AppPurchase, 0, limit+1)
		if pendingOnly {
			const batchSize = 200
			candidateOffset := int32(0)
			activeOffset := 0
			for len(selected) < limit+1 {
				rows, err := q.ListPurchases(ctx, store.ListPurchasesParams{TenantID: p.TenantID, LedgerIds: ledgerIDs, Currency: currency, LimitRows: batchSize, OffsetRows: candidateOffset})
				if err != nil {
					return db.MapError(err)
				}
				if len(rows) == 0 {
					break
				}
				operationIDs := make([]uuid.UUID, len(rows))
				for i := range rows {
					operationIDs[i] = rows[i].OperationID
				}
				validity, err := (operation.Operations{}).ValidityInTx(ctx, tx, p.TenantID, operationIDs)
				if err != nil {
					return err
				}
				voided := make(map[uuid.UUID]bool, len(validity))
				for _, item := range validity {
					voided[item.OperationID] = item.Voided
				}
				for _, row := range rows {
					if voided[row.OperationID] {
						continue
					}
					if activeOffset < offset {
						activeOffset++
						continue
					}
					selected = append(selected, row)
					if len(selected) == limit+1 {
						break
					}
				}
				candidateOffset += int32(len(rows))
				if len(rows) < batchSize {
					break
				}
			}
		} else {
			rows, err := q.ListPurchases(ctx, store.ListPurchasesParams{TenantID: p.TenantID, LedgerIds: ledgerIDs, Currency: currency, LimitRows: int32(limit + 1), OffsetRows: int32(offset)})
			if err != nil {
				return db.MapError(err)
			}
			selected = rows
		}
		page.HasMore = len(selected) > limit
		if page.HasMore {
			selected = selected[:limit]
		}
		items, err := s.purchasePageItemsInTx(ctx, tx, p, supplierID, selected)
		if err != nil {
			return err
		}
		page.Items = items
		return nil
	})
	if err != nil {
		return PurchasePage{}, db.MapError(err)
	}
	return page, nil
}

func (s *Service) purchasePageItemsInTx(ctx context.Context, tx db.Tx, p authz.Principal, supplierID uuid.UUID, rows []store.AppPurchase) ([]Purchase, error) {
	if len(rows) == 0 {
		return []Purchase{}, nil
	}
	operationIDs := make([]uuid.UUID, len(rows))
	categoryIDs := make([]uuid.UUID, len(rows))
	purchaseIDs := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		operationIDs[i], categoryIDs[i], purchaseIDs[i] = row.OperationID, row.CategoryID, row.ID
	}
	refs, err := (operation.Operations{}).ReferencesInTx(ctx, tx, p.TenantID, operationIDs)
	if err != nil {
		return nil, err
	}
	if s.purchaseCategories == nil {
		return nil, db.ErrUnavailable
	}
	categories, err := s.purchaseCategories.CategoriesForPurchaseInTx(ctx, tx, p.TenantID, categoryIDs)
	if err != nil {
		return nil, err
	}
	allocations, err := store.New(tx).ListPurchaseAllocationsByPurchaseIDs(ctx, store.ListPurchaseAllocationsByPurchaseIDsParams{TenantID: p.TenantID, PurchaseIds: purchaseIDs})
	if err != nil {
		return nil, db.MapError(err)
	}
	projectIDs := make([]uuid.UUID, len(allocations))
	authorIDs := make([]uuid.UUID, 0, len(rows))
	for i, allocation := range allocations {
		projectIDs[i] = allocation.ProjectID
	}
	for _, row := range rows {
		ref, ok := refs[row.OperationID]
		if !ok {
			return nil, operation.ErrIntegrity
		}
		authorIDs = append(authorIDs, ref.ActorID)
		if ref.Void != nil {
			authorIDs = append(authorIDs, ref.Void.ActorID)
		}
	}
	authors, err := s.authors.AuthorsInTx(ctx, tx, p.TenantID, authorIDs)
	if err != nil {
		return nil, err
	}
	labels := map[uuid.UUID]references.ProjectLabel{}
	if len(projectIDs) > 0 {
		if s.costProjects == nil {
			return nil, db.ErrUnavailable
		}
		projectLabels, err := s.costProjects.ProjectLabelsInTx(ctx, tx, p.TenantID, projectIDs)
		if err != nil {
			return nil, err
		}
		for _, label := range projectLabels {
			labels[label.ID] = label
		}
	}
	byPurchase := make(map[uuid.UUID][]PurchaseAllocationView, len(rows))
	for _, allocation := range allocations {
		label, ok := labels[allocation.ProjectID]
		if !ok {
			return nil, operation.ErrIntegrity
		}
		view := PurchaseAllocationView{ID: allocation.ID, ProjectID: label.ID, Project: PurchaseProject{ID: label.ID, Number: label.Number, Name: label.Name, Archived: label.Archived}, Amount: PurchaseCost{allocation.AmountCents, allocation.Currency}, Mode: allocation.Mode}
		if allocation.BasisPoints.Valid {
			bp := allocation.BasisPoints.Int32
			view.BasisPoints = &bp
		}
		byPurchase[allocation.PurchaseID.UUID] = append(byPurchase[allocation.PurchaseID.UUID], view)
	}
	result := make([]Purchase, 0, len(rows))
	for _, row := range rows {
		ref := refs[row.OperationID]
		category, ok := categories[row.CategoryID]
		if !ok {
			return nil, operation.ErrIntegrity
		}
		author, ok := authors[ref.ActorID]
		if !ok {
			return nil, operation.ErrIntegrity
		}
		item := Purchase{ID: row.ID, OperationID: row.OperationID, SupplierID: supplierID, EffectiveOn: row.EffectiveOn.Time.Format("2006-01-02"), Amount: PurchaseCost{row.TotalCents, row.Currency}, Pending: PurchaseCost{row.TotalCents, row.Currency}, Category: PurchaseCategory{ID: category.ID, Name: category.Name, Type: string(category.Type), Archived: category.Archived}, Description: row.Description, ReceiptNumber: textPtr(row.ReceiptNumber), DueOn: datePtr(row.DueOn), Allocations: byPurchase[row.ID], Author: PurchaseAuthor{ID: author.ID, Name: author.Name}, CreatedAt: row.CreatedAt}
		if item.Allocations == nil {
			item.Allocations = []PurchaseAllocationView{}
		}
		if ref.Void != nil {
			voidAuthor, ok := authors[ref.Void.ActorID]
			if !ok {
				return nil, operation.ErrIntegrity
			}
			item.Pending.AmountCents = 0
			item.Void = &PurchaseVoid{ID: ref.Void.ID, Reason: ref.Void.Reason, CreatedAt: ref.Void.CreatedAt, Author: PurchaseAuthor{ID: voidAuthor.ID, Name: voidAuthor.Name}}
		}
		result = append(result, item)
	}
	return result, nil
}
