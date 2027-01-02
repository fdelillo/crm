package ledger

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/ledger/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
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
		ref, err := (operation.Operations{}).GetInTx(ctx, tx, p.TenantID, operationID)
		if err != nil {
			return err
		}
		if ref.Owner != operation.OwnerLedger || (ref.Kind != operation.KindPartyOpening && ref.Kind != operation.KindCustomerReceipt) {
			return db.ErrNotFound
		}
		source, err := store.New(tx).GetOperationSource(ctx, store.GetOperationSourceParams{TenantID: p.TenantID, OperationID: operationID})
		if err != nil {
			return db.MapError(err)
		}
		partyID, role, description, resourceID := source.PartyID, source.Role, source.Description, source.ID
		effectiveOn := source.EffectiveOn.Time
		var resourceKind string
		if ref.Kind == operation.KindPartyOpening {
			resourceKind = "opening"
		} else {
			resourceKind = "receipt"
		}
		if _, err := s.roles.LockRoleReferenceInTx(ctx, tx, p.TenantID, partyID, party.Role(role)); err != nil {
			return db.MapError(err)
		}
		entries, err := s.operationEntriesInTx(ctx, tx, p.TenantID, operationID, partyID, role, ref)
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
		result = PrivateOperation{ID: ref.ID, Kind: ref.Kind, PartyID: partyID, Role: party.Role(role), EffectiveOn: effectiveOn.Format("2006-01-02"),
			Description: description, Entries: entries, Settlements: []ReceiptSettlement{}, Resources: []OperationResource{{Kind: resourceKind, ID: resourceID}},
			Allocations: []cash.Allocation{}, Author: EntryAuthor{ID: author.ID, Name: author.Name}, CreatedAt: ref.CreatedAt}
		if ref.Kind == operation.KindCustomerReceipt {
			result.Settlements, err = s.operationSettlementsInTx(ctx, tx, p.TenantID, operationID)
			if err != nil {
				return err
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

func (s *Service) operationEntriesInTx(ctx context.Context, tx db.Tx, tenantID, operationID, partyID uuid.UUID, role string, ref operation.OperationReference) ([]EntryView, error) {
	found, err := store.New(tx).ListOperationEntries(ctx, store.ListOperationEntriesParams{TenantID: tenantID, OperationID: operationID, PartyID: partyID, Role: role})
	if err != nil {
		return nil, db.MapError(err)
	}
	if len(found) == 0 {
		return nil, operation.ErrIntegrity
	}
	result := make([]EntryView, 0, len(found))
	for _, item := range found {
		runningBalance, err := strconv.ParseInt(item.RunningBalance, 10, 64)
		if err != nil || runningBalance < -MaxSafeAmountCents || runningBalance > MaxSafeAmountCents {
			return nil, ErrInvalidLedger
		}
		var projectID *uuid.UUID
		if item.ProjectID.Valid {
			projectID = &item.ProjectID.UUID
		}
		entry := EntryView{ID: item.ID, OperationID: item.OperationID, Kind: item.Kind, SourceID: item.SourceID,
			EffectiveOn: item.EffectiveOn.Time.Format("2006-01-02"), CreatedAt: item.CreatedAt, Description: item.Description,
			Amount: SignedMoney{AmountCents: item.SignedAmountCents, Currency: item.Currency}, ProjectID: projectID,
			RunningBalance: SignedMoney{AmountCents: runningBalance, Currency: item.Currency}}
		if ref.Void != nil {
			entry.Void = EntryVoid{ID: ref.Void.ID, Reason: ref.Void.Reason, Author: EntryAuthor{ID: ref.Void.ActorID}, CreatedAt: ref.Void.CreatedAt}
		}
		result = append(result, entry)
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
