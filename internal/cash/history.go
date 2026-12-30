package cash

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/cash/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

type HistoryFilter struct {
	Limit      int
	Offset     int
	From       *time.Time
	To         *time.Time
	CategoryID *uuid.UUID
	PartyID    *uuid.UUID
	ProjectID  *uuid.UUID
	Status     string
}

type MovementPage struct {
	Items          []CashMovement `json:"items"`
	HasMore        bool           `json:"has_more"`
	CurrentBalance Money          `json:"current_balance"`
}

type Author struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type CategoryReference struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	Archived bool      `json:"archived"`
}

type AccountReference struct {
	ID       uuid.UUID   `json:"id"`
	Name     string      `json:"name"`
	Type     AccountType `json:"type"`
	Currency Currency    `json:"currency"`
	Archived bool        `json:"archived"`
}

type PartyReference struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Archived bool      `json:"archived"`
}

type Allocation struct {
	ID          uuid.UUID        `json:"id"`
	ProjectID   uuid.UUID        `json:"project_id"`
	Project     ProjectReference `json:"project"`
	Amount      Money            `json:"amount"`
	Mode        string           `json:"mode"`
	BasisPoints *int32           `json:"basis_points"`
}

type ProjectReference struct {
	ID       uuid.UUID `json:"id"`
	Number   string    `json:"number"`
	Name     string    `json:"name"`
	Archived bool      `json:"archived"`
}

type VoidInfo struct {
	ID        uuid.UUID `json:"id"`
	Reason    string    `json:"reason"`
	Author    Author    `json:"author"`
	CreatedAt time.Time `json:"created_at"`
}

type CashMovement struct {
	ID             uuid.UUID          `json:"id"`
	OperationID    uuid.UUID          `json:"operation_id"`
	Account        AccountReference   `json:"account"`
	Direction      Direction          `json:"direction"`
	Amount         Money              `json:"amount"`
	EffectiveOn    string             `json:"effective_on"`
	CreatedAt      time.Time          `json:"created_at"`
	Classification string             `json:"classification"`
	Category       *CategoryReference `json:"category"`
	PartyID        *uuid.UUID         `json:"party_id"`
	Party          *PartyReference    `json:"party"`
	ProjectID      *uuid.UUID         `json:"project_id"`
	Description    *string            `json:"description"`
	Allocations    []Allocation       `json:"allocations"`
	Author         Author             `json:"author"`
	Void           *VoidInfo          `json:"void"`
	RunningBalance Money              `json:"running_balance"`
}

var ErrInvalidHistory = errors.New("cash: invalid movement history filter")

func (s *Service) MovementHistory(ctx context.Context, p authz.Principal, accountID uuid.UUID, filter HistoryFilter) (MovementPage, error) {
	if !authz.Can(p.Role, authz.MoneyAccountsManage) {
		return MovementPage{}, authz.ErrForbidden
	}
	if filter.Limit == 0 {
		filter.Limit = defaultOptionLimit
	}
	if filter.Status == "" {
		filter.Status = "all"
	}
	if filter.Limit < 1 || filter.Limit > maxOptionLimit || filter.Offset < 0 || filter.Offset > maxOptionOffset ||
		(filter.Status != "all" && filter.Status != "active" && filter.Status != "voided") ||
		(filter.From != nil && filter.To != nil && filter.From.After(*filter.To)) {
		return MovementPage{}, ErrInvalidHistory
	}
	var page MovementPage
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		account, err := s.reader.AccountInTx(ctx, tx, p.TenantID, accountID)
		if err != nil {
			return fmt.Errorf("cash: history account: %w", err)
		}
		rows, err := store.New(tx).ListCashMovementsForAccounts(ctx, store.ListCashMovementsForAccountsParams{TenantID: p.TenantID, AccountIds: []uuid.UUID{accountID}})
		if err != nil {
			return fmt.Errorf("cash: history movements: %w", db.MapError(err))
		}
		opIDs := make([]uuid.UUID, 0, len(rows))
		for _, row := range rows {
			opIDs = append(opIDs, row.OperationID)
		}
		categoryIDs := make([]uuid.UUID, 0, len(rows))
		partyIDs := make([]uuid.UUID, 0, len(rows))
		projectIDs := make([]uuid.UUID, 0, len(rows))
		for _, row := range rows {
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
		partyLabels, err := s.partyLabelsInTx(ctx, tx, p.TenantID, partyIDs)
		if err != nil {
			return fmt.Errorf("cash: history party labels: %w", err)
		}
		projectLabels, err := s.projectLabelsInTx(ctx, tx, p.TenantID, projectIDs)
		if err != nil {
			return fmt.Errorf("cash: history project labels: %w", err)
		}
		categories, err := s.categories.CategoriesInTx(ctx, tx, p.TenantID, categoryIDs)
		if err != nil {
			return fmt.Errorf("cash: history category references: %w", err)
		}
		operations := operation.Operations{}
		refs, err := operations.ReferencesInTx(ctx, tx, p.TenantID, opIDs)
		if err != nil {
			return fmt.Errorf("cash: history operation references: %w", err)
		}
		actorIDs := make([]uuid.UUID, 0, len(refs)*2)
		for _, ref := range refs {
			actorIDs = append(actorIDs, ref.ActorID)
			if ref.Void != nil {
				actorIDs = append(actorIDs, ref.Void.ActorID)
			}
		}
		authors, err := s.authors.AuthorsInTx(ctx, tx, p.TenantID, actorIDs)
		if err != nil {
			return fmt.Errorf("cash: history authors: %w", err)
		}
		current := int64(0)
		all := make([]CashMovement, 0, len(rows))
		for _, row := range rows {
			ref, ok := refs[row.OperationID]
			if !ok {
				return operation.ErrIntegrity
			}
			if ref.Void == nil {
				if row.AmountCurrency != string(account.Currency) {
					return ErrInvalidMoney
				}
				current, err = AddMovement(current, Money{AmountCents: row.AmountCents, Currency: row.AmountCurrency}, Direction(row.Direction))
				if err != nil {
					return fmt.Errorf("cash: history running balance: %w", err)
				}
			}
			authorRef, ok := authors[ref.ActorID]
			if !ok {
				return db.ErrNotFound
			}
			movement := CashMovement{ID: row.ID, OperationID: row.OperationID, Direction: Direction(row.Direction),
				Amount: Money{AmountCents: row.AmountCents, Currency: row.AmountCurrency}, EffectiveOn: row.EffectiveOn.Time.Format("2006-01-02"),
				CreatedAt: row.CreatedAt, Classification: row.Classification, Allocations: []Allocation{},
				Account:        AccountReference{ID: account.ID, Name: account.Name, Type: account.Type, Currency: account.Currency, Archived: account.ArchivedAt != nil},
				Author:         Author{ID: authorRef.ID, Name: authorRef.Name},
				RunningBalance: Money{AmountCents: current, Currency: string(account.Currency)}}
			if row.CategoryID.Valid {
				category := categories[row.CategoryID.UUID]
				movement.Category = &CategoryReference{ID: category.ID, Name: category.Name, Type: string(category.Type), Archived: category.Archived}
			}
			if row.PartyID.Valid {
				id := row.PartyID.UUID
				movement.PartyID = &id
				label, found := partyLabels[id]
				if !found {
					return operation.ErrIntegrity
				}
				movement.Party = &PartyReference{ID: label.ID, Name: label.Name, Archived: label.Archived}
			}
			if row.ProjectID.Valid {
				id := row.ProjectID.UUID
				movement.ProjectID = &id
				if _, found := projectLabels[id]; !found {
					return operation.ErrIntegrity
				}
			}
			if row.Description.Valid {
				description := row.Description.String
				movement.Description = &description
			}
			if ref.Void != nil {
				voidAuthor, ok := authors[ref.Void.ActorID]
				if !ok {
					return db.ErrNotFound
				}
				movement.Void = &VoidInfo{ID: ref.Void.ID, Reason: ref.Void.Reason, Author: Author{ID: voidAuthor.ID, Name: voidAuthor.Name}, CreatedAt: ref.Void.CreatedAt}
			}
			all = append(all, movement)
		}
		page = MovementPage{Items: []CashMovement{}, CurrentBalance: Money{AmountCents: current, Currency: string(account.Currency)}}
		// Project filtering includes both the movement's direct project reference and
		// its expense allocations, so allocations must be present before filtering.
		if err := s.addAllocationsInTx(ctx, tx, p.TenantID, all); err != nil {
			return err
		}
		filtered := make([]CashMovement, 0, len(all))
		for _, movement := range all {
			if filter.Status == "active" && movement.Void != nil || filter.Status == "voided" && movement.Void == nil {
				continue
			}
			date, _ := time.Parse("2006-01-02", movement.EffectiveOn)
			if filter.From != nil && date.Before(*filter.From) || filter.To != nil && date.After(*filter.To) {
				continue
			}
			projectMatch := false
			if filter.ProjectID != nil {
				projectMatch = movement.ProjectID != nil && *movement.ProjectID == *filter.ProjectID
				for _, allocation := range movement.Allocations {
					if allocation.ProjectID == *filter.ProjectID {
						projectMatch = true
						break
					}
				}
			}
			if filter.CategoryID != nil && (movement.Category == nil || rowCategoryID(movement.Category) != *filter.CategoryID) ||
				filter.PartyID != nil && (movement.PartyID == nil || *movement.PartyID != *filter.PartyID) ||
				filter.ProjectID != nil && !projectMatch {
				continue
			}
			filtered = append(filtered, movement)
		}
		sort.Slice(filtered, func(i, j int) bool {
			if filtered[i].EffectiveOn != filtered[j].EffectiveOn {
				return filtered[i].EffectiveOn > filtered[j].EffectiveOn
			}
			if !filtered[i].CreatedAt.Equal(filtered[j].CreatedAt) {
				return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
			}
			return filtered[i].ID.String() > filtered[j].ID.String()
		})
		if filter.Offset < len(filtered) {
			end := min(filter.Offset+filter.Limit, len(filtered))
			page.Items = filtered[filter.Offset:end]
			page.HasMore = end < len(filtered)
		}
		return nil
	})
	if err != nil {
		return MovementPage{}, err
	}
	return page, nil
}

func rowCategoryID(category *CategoryReference) uuid.UUID {
	if category == nil {
		return uuid.Nil
	}
	return category.ID
}
