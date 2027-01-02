package ledger

import (
	"context"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/ledger/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/google/uuid"
)

type OperationResource struct {
	Kind string    `json:"kind"`
	ID   uuid.UUID `json:"id"`
}

type PrivateOperation struct {
	ID               uuid.UUID           `json:"id"`
	Kind             operation.Kind      `json:"kind"`
	PartyID          uuid.UUID           `json:"party_id"`
	Role             party.Role          `json:"role"`
	EffectiveOn      string              `json:"effective_on"`
	Description      string              `json:"description"`
	Entries          []EntryView         `json:"entries"`
	Settlements      []ReceiptSettlement `json:"settlements"`
	Resources        []OperationResource `json:"resources"`
	ApplicationCount int64               `json:"application_count"`
	Allocations      []cash.Allocation   `json:"allocations"`
	Author           EntryAuthor         `json:"author"`
	CreatedAt        time.Time           `json:"created_at"`
	Void             *EntryVoid          `json:"void"`
}

// GetLedgerOperation returns the private detail for a ledger-owned operation under the session tenant.
func (s *Service) GetLedgerOperation(ctx context.Context, p authz.Principal, operationID uuid.UUID) (PrivateOperation, error) {
	if !authz.Can(p.Role, authz.PartyFinancesManage) {
		return PrivateOperation{}, authz.ErrForbidden
	}
	var result PrivateOperation
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		// Party and role of an operation never change, so they are read first; everything
		// that a concurrent void can change is read after taking the role lock.
		source, err := store.New(tx).GetOperationSource(ctx, store.GetOperationSourceParams{TenantID: p.TenantID, OperationID: operationID})
		if err != nil {
			return db.MapError(err)
		}
		partyID, role, description, resourceID := source.PartyID, source.Role, source.Description, source.ID
		if _, err := s.roles.LockRoleReferenceInTx(ctx, tx, p.TenantID, partyID, party.Role(role)); err != nil {
			return db.MapError(err)
		}
		ref, err := (operation.Operations{}).GetInTx(ctx, tx, p.TenantID, operationID)
		if err != nil {
			return err
		}
		resourceKind := ""
		switch {
		case ref.Owner == operation.OwnerLedger && ref.Kind == operation.KindPartyOpening:
			resourceKind = "opening"
		case ref.Owner == operation.OwnerLedger && ref.Kind == operation.KindCustomerReceipt:
			resourceKind = "receipt"
		case ref.Owner == operation.OwnerLedger && ref.Kind == operation.KindSupplierPurchase:
			resourceKind = "purchase"
		default:
			return db.ErrNotFound
		}
		entries, err := s.operationEntriesInTx(ctx, tx, p.TenantID, operationID, partyID, role)
		if err != nil {
			return err
		}
		actorIDs := []uuid.UUID{ref.ActorID}
		if ref.Void != nil {
			actorIDs = append(actorIDs, ref.Void.ActorID)
		}
		authors, err := s.authors.AuthorsInTx(ctx, tx, p.TenantID, actorIDs)
		if err != nil {
			return db.MapError(err)
		}
		author, ok := authors[ref.ActorID]
		if !ok {
			return operation.ErrIntegrity
		}
		for i := range entries {
			entries[i].Author.ID = author.ID
			entries[i].Author.Name = author.Name
			if ref.Void != nil {
				voidAuthor, found := authors[ref.Void.ActorID]
				if !found {
					return operation.ErrIntegrity
				}
				entries[i].Void = EntryVoid{ID: ref.Void.ID, Reason: ref.Void.Reason, Author: EntryAuthor{ID: voidAuthor.ID, Name: voidAuthor.Name}, CreatedAt: ref.Void.CreatedAt}
			}
		}
		result = PrivateOperation{ID: ref.ID, Kind: ref.Kind, PartyID: partyID, Role: party.Role(role), EffectiveOn: ref.EffectiveOn.Format("2006-01-02"),
			Description: description, Entries: entries, Settlements: []ReceiptSettlement{}, Resources: []OperationResource{{Kind: resourceKind, ID: resourceID}},
			Allocations: []cash.Allocation{}, Author: EntryAuthor{ID: author.ID, Name: author.Name}, CreatedAt: ref.CreatedAt}
		if ref.Kind == operation.KindCustomerReceipt {
			result.Settlements, err = s.operationSettlementsInTx(ctx, tx, p.TenantID, operationID)
			if err != nil {
				return err
			}
		}
		if ref.Kind == operation.KindSupplierPurchase {
			allocations, err := store.New(tx).ListPurchaseAllocations(ctx, store.ListPurchaseAllocationsParams{TenantID: p.TenantID, PurchaseID: uuid.NullUUID{UUID: resourceID, Valid: true}})
			if err != nil {
				return db.MapError(err)
			}
			if len(allocations) > 0 {
				if s.costProjects == nil {
					return db.ErrUnavailable
				}
				ids := make([]uuid.UUID, len(allocations))
				for i := range allocations {
					ids[i] = allocations[i].ProjectID
				}
				labels, err := s.costProjects.ProjectLabelsInTx(ctx, tx, p.TenantID, ids)
				if err != nil {
					return err
				}
				byID := make(map[uuid.UUID]references.ProjectLabel, len(labels))
				for _, label := range labels {
					byID[label.ID] = label
				}
				result.Allocations = make([]cash.Allocation, 0, len(allocations))
				for _, allocation := range allocations {
					label, ok := byID[allocation.ProjectID]
					if !ok {
						return operation.ErrIntegrity
					}
					var bp *int32
					if allocation.BasisPoints.Valid {
						value := allocation.BasisPoints.Int32
						bp = &value
					}
					result.Allocations = append(result.Allocations, cash.Allocation{ID: allocation.ID, ProjectID: label.ID,
						Project: cash.ProjectReference{ID: label.ID, Number: label.Number, Name: label.Name, Archived: label.Archived},
						Amount:  cash.Money{AmountCents: allocation.AmountCents, Currency: allocation.Currency}, Mode: allocation.Mode, BasisPoints: bp})
				}
			}
		}
		if ref.Void != nil {
			voidAuthor, ok := authors[ref.Void.ActorID]
			if !ok {
				return operation.ErrIntegrity
			}
			result.Void = &EntryVoid{ID: ref.Void.ID, Reason: ref.Void.Reason, Author: EntryAuthor{ID: voidAuthor.ID, Name: voidAuthor.Name}, CreatedAt: ref.Void.CreatedAt}
		}
		return nil
	})
	if err != nil {
		return PrivateOperation{}, err
	}
	return result, nil
}

// operationEntriesInTx returns the entries of one operation, each with the balance of its
// book up to it. Voided operations do not add to that balance.
func (s *Service) operationEntriesInTx(ctx context.Context, tx db.Tx, tenantID, operationID, partyID uuid.UUID, role string) ([]EntryView, error) {
	q := store.New(tx)
	ledgers, err := q.ListLedgersForParty(ctx, store.ListLedgersForPartyParams{TenantID: tenantID, PartyID: partyID, Role: role})
	if err != nil {
		return nil, db.MapError(err)
	}
	var result []EntryView
	for _, ledgerRow := range ledgers {
		rows, err := q.ListLedgerEntries(ctx, store.ListLedgerEntriesParams{TenantID: tenantID, LedgerID: ledgerRow.ID})
		if err != nil {
			return nil, db.MapError(err)
		}
		if len(rows) > 20000 {
			return nil, ErrLedgerTooLarge
		}
		validity, err := (operation.Operations{}).ValidityInTx(ctx, tx, tenantID, operationIDs(rows))
		if err != nil {
			return nil, db.MapError(err)
		}
		voided := make(map[uuid.UUID]bool, len(validity))
		for _, item := range validity {
			voided[item.OperationID] = item.Voided
		}
		balance := int64(0)
		for _, row := range rows {
			if !voided[row.OperationID] {
				if _, err := BalancesByCurrency([]Entry{{Currency: row.Currency, SignedCents: balance}, {Currency: row.Currency, SignedCents: row.SignedAmountCents}}); err != nil {
					return nil, ErrInvalidLedger
				}
				balance += row.SignedAmountCents
			}
			if row.OperationID != operationID {
				continue
			}
			var projectID *uuid.UUID
			if row.ProjectID.Valid {
				projectID = &row.ProjectID.UUID
			}
			result = append(result, EntryView{ID: row.ID, OperationID: row.OperationID, Kind: row.Kind, SourceID: row.SourceID,
				EffectiveOn: row.EffectiveOn.Time.Format("2006-01-02"), CreatedAt: row.CreatedAt, Description: row.Description,
				Amount: SignedMoney{AmountCents: row.SignedAmountCents, Currency: row.Currency}, ProjectID: projectID,
				RunningBalance: SignedMoney{AmountCents: balance, Currency: row.Currency}})
		}
	}
	if len(result) == 0 {
		return nil, operation.ErrIntegrity
	}
	return result, nil
}

func (s *Service) operationSettlementsInTx(ctx context.Context, tx db.Tx, tenantID, operationID uuid.UUID) ([]ReceiptSettlement, error) {
	parts, err := store.New(tx).ListSettlementParts(ctx, store.ListSettlementPartsParams{TenantID: tenantID, OperationID: operationID})
	if err != nil {
		return nil, db.MapError(err)
	}
	accounts, err := (cash.Reader{}).AccountsInTx(ctx, tx, tenantID, true)
	if err != nil {
		return nil, db.MapError(err)
	}
	byID := make(map[uuid.UUID]cash.AccountSnapshot, len(accounts))
	for _, account := range accounts {
		byID[account.ID] = account
	}
	result := make([]ReceiptSettlement, 0, len(parts))
	for _, part := range parts {
		account, ok := byID[part.AccountID]
		if !ok {
			return nil, fmt.Errorf("ledger: operation settlement account missing: %w", operation.ErrIntegrity)
		}
		result = append(result, ReceiptSettlement{ID: part.ID, Medium: part.Medium, Account: ReceiptAccount{ID: account.ID, Name: account.Name, Type: string(account.Type), Currency: string(account.Currency)},
			Cash: SignedMoney{AmountCents: part.CashAmountCents, Currency: part.CashCurrency}, Settled: SignedMoney{AmountCents: part.SettlementAmountCents, Currency: part.SettlementCurrency}})
	}
	return result, nil
}
