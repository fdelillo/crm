package cash

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/cash/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

type CashOperation struct {
	ID              uuid.UUID       `json:"id"`
	Owner           operation.Owner `json:"owner"`
	Kind            operation.Kind  `json:"kind"`
	EffectiveOn     string          `json:"effective_on"`
	Author          Author          `json:"author"`
	CreatedAt       time.Time       `json:"created_at"`
	Void            *VoidInfo       `json:"void"`
	CashEffects     []CashMovement  `json:"cash_effects"`
	CompleteEffects bool            `json:"complete_effects"`
}

// GetOperation returns the authorized operation header and its cash effects from one tenant transaction.
func (s *Service) GetOperation(ctx context.Context, p authz.Principal, operationID uuid.UUID) (CashOperation, error) {
	if !authz.Can(p.Role, authz.MoneyAccountsManage) {
		return CashOperation{}, authz.ErrForbidden
	}
	var result CashOperation
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := lockCashBook(ctx, tx, p.TenantID, false); err != nil {
			return err
		}
		ref, err := (operation.Operations{}).GetInTx(ctx, tx, p.TenantID, operationID)
		if err != nil {
			return fmt.Errorf("cash: get operation: %w", db.MapError(err))
		}
		rows, err := store.New(tx).ListCashMovementsForOperation(ctx, store.ListCashMovementsForOperationParams{TenantID: p.TenantID, OperationID: operationID})
		if err != nil {
			return fmt.Errorf("cash: get operation effects: %w", db.MapError(err))
		}
		result, err = s.operationDTO(ctx, tx, p.TenantID, ref, rows)
		return err
	})
	if err != nil {
		return CashOperation{}, err
	}
	return result, nil
}

func (s *Service) operationDTO(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ref operation.OperationReference,
	effects []store.AppCashMovement) (CashOperation, error) {
	actorIDs := []uuid.UUID{ref.ActorID}
	if ref.Void != nil {
		actorIDs = append(actorIDs, ref.Void.ActorID)
	}
	authors, err := s.authors.AuthorsInTx(ctx, tx, tenantID, actorIDs)
	if err != nil {
		return CashOperation{}, fmt.Errorf("cash: operation authors: %w", err)
	}
	author, ok := authors[ref.ActorID]
	if !ok {
		return CashOperation{}, db.ErrNotFound
	}

	result := CashOperation{ID: ref.ID, Owner: ref.Owner, Kind: ref.Kind, EffectiveOn: ref.EffectiveOn.Format("2006-01-02"),
		Author: Author{ID: author.ID, Name: author.Name}, CreatedAt: ref.CreatedAt, CashEffects: []CashMovement{},
		CompleteEffects: ref.Owner == operation.OwnerCash}
	if ref.Void != nil {
		voidAuthor, found := authors[ref.Void.ActorID]
		if !found {
			return CashOperation{}, db.ErrNotFound
		}
		result.Void = &VoidInfo{ID: ref.Void.ID, Reason: ref.Void.Reason,
			Author: Author{ID: voidAuthor.ID, Name: voidAuthor.Name}, CreatedAt: ref.Void.CreatedAt}
	}
	if len(effects) == 0 {
		return result, nil
	}

	accountIDs := make([]uuid.UUID, 0, len(effects))
	categoryIDs := make([]uuid.UUID, 0, len(effects))
	partyIDs := make([]uuid.UUID, 0, len(effects))
	projectIDs := make([]uuid.UUID, 0, len(effects))
	for _, row := range effects {
		accountIDs = append(accountIDs, row.AccountID)
		if row.CategoryID.Valid {
			categoryIDs = append(categoryIDs, row.CategoryID.UUID)
		}
		if row.PartyID.Valid {
			partyIDs = append(partyIDs, row.PartyID.UUID)
		}
		if row.ProjectID.Valid {
			projectIDs = append(projectIDs, row.ProjectID.UUID)
		}
	}
	partyLabels, err := s.partyLabelsInTx(ctx, tx, tenantID, partyIDs)
	if err != nil {
		return CashOperation{}, fmt.Errorf("cash: operation party labels: %w", err)
	}
	projectLabels, err := s.projectLabelsInTx(ctx, tx, tenantID, projectIDs)
	if err != nil {
		return CashOperation{}, fmt.Errorf("cash: operation project labels: %w", err)
	}
	accounts, err := listAccountsInTx(ctx, tx, tenantID, true)
	if err != nil {
		return CashOperation{}, err
	}
	accountByID := make(map[uuid.UUID]AccountSnapshot, len(accounts))
	for _, account := range accounts {
		accountByID[account.ID] = account
	}
	categoryMap, err := s.categories.CategoriesInTx(ctx, tx, tenantID, categoryIDs)
	if err != nil {
		return CashOperation{}, fmt.Errorf("cash: operation categories: %w", err)
	}
	allRows, err := store.New(tx).ListCashMovementsForAccounts(ctx, store.ListCashMovementsForAccountsParams{TenantID: tenantID, AccountIds: accountIDs})
	if err != nil {
		return CashOperation{}, fmt.Errorf("cash: operation balances: %w", db.MapError(err))
	}
	operationIDs := make([]uuid.UUID, 0, len(allRows))
	for _, row := range allRows {
		operationIDs = append(operationIDs, row.OperationID)
	}
	validity, err := (operation.Operations{}).ValidityInTx(ctx, tx, tenantID, operationIDs)
	if err != nil {
		return CashOperation{}, err
	}
	voided := make(map[uuid.UUID]bool, len(validity))
	for _, item := range validity {
		voided[item.OperationID] = item.Voided
	}
	running := make(map[uuid.UUID]int64, len(accountIDs))
	runningByMovement := make(map[uuid.UUID]int64, len(allRows))
	for _, row := range allRows {
		if !voided[row.OperationID] {
			account, found := accountByID[row.AccountID]
			if !found || row.AmountCurrency != string(account.Currency) {
				return CashOperation{}, ErrInvalidMoney
			}
			running[row.AccountID], err = AddMovement(running[row.AccountID], Money{AmountCents: row.AmountCents, Currency: row.AmountCurrency}, Direction(row.Direction))
			if err != nil {
				return CashOperation{}, fmt.Errorf("cash: operation running balance: %w", err)
			}
		}
		runningByMovement[row.ID] = running[row.AccountID]
	}
	for _, row := range effects {
		account, found := accountByID[row.AccountID]
		if !found {
			return CashOperation{}, errors.New("cash: operation effect references missing account")
		}
		movement := CashMovement{ID: row.ID, OperationID: row.OperationID, Direction: Direction(row.Direction),
			Amount: Money{AmountCents: row.AmountCents, Currency: row.AmountCurrency}, EffectiveOn: row.EffectiveOn.Time.Format("2006-01-02"),
			CreatedAt: row.CreatedAt, Classification: row.Classification, Allocations: []Allocation{},
			Account: AccountReference{ID: account.ID, Name: account.Name, Type: account.Type, Currency: account.Currency, Archived: account.ArchivedAt != nil},
			Author:  result.Author, RunningBalance: Money{AmountCents: runningByMovement[row.ID], Currency: string(account.Currency)}}
		if row.CategoryID.Valid {
			category, found := categoryMap[row.CategoryID.UUID]
			if !found {
				return CashOperation{}, db.ErrNotFound
			}
			movement.Category = &CategoryReference{ID: category.ID, Name: category.Name, Type: string(category.Type), Archived: category.Archived}
		}
		if row.PartyID.Valid {
			id := row.PartyID.UUID
			movement.PartyID = &id
			label, found := partyLabels[id]
			if !found {
				return CashOperation{}, operation.ErrIntegrity
			}
			movement.Party = &PartyReference{ID: label.ID, Name: label.Name, Archived: label.Archived}
		}
		if row.ProjectID.Valid {
			id := row.ProjectID.UUID
			movement.ProjectID = &id
			if _, found := projectLabels[id]; !found {
				return CashOperation{}, operation.ErrIntegrity
			}
		}
		if row.Description.Valid {
			description := row.Description.String
			movement.Description = &description
		}
		movement.Void = result.Void
		result.CashEffects = append(result.CashEffects, movement)
	}
	if err := s.addAllocationsInTx(ctx, tx, tenantID, result.CashEffects); err != nil {
		return CashOperation{}, err
	}
	return result, nil
}
