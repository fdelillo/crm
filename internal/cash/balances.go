package cash

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/fdelillo/crm/internal/cash/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

var ErrMissingOperationValidity = errors.New("cash: missing operation validity")

type Movement struct {
	ID          uuid.UUID
	OperationID uuid.UUID
	AccountID   uuid.UUID
	Direction   Direction
	Amount      Money
	EffectiveOn time.Time
	CreatedAt   time.Time
}

type AccountBalance struct {
	Current  Money
	Prefixes []Money
}

type BalanceQuery struct {
	AccountIDs []uuid.UUID
	AsOf       *time.Time
}

type BalanceSnapshot struct {
	Accounts map[uuid.UUID]AccountBalance
}

// BalanceReader computes balances from facts and current operation validity. The caller owns the CashBook lock.
type BalanceReader struct{ operations operation.Operations }

func NewBalanceReader(operations operation.Operations) BalanceReader {
	return BalanceReader{operations: operations}
}

// BalancesInTx requires the caller to have acquired CashBook and does not take another lock.
func (r BalanceReader) BalancesInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, query BalanceQuery) (BalanceSnapshot, error) {
	accountIDs, asOf := query.AccountIDs, query.AsOf
	unique := make([]uuid.UUID, 0, len(accountIDs))
	seen := make(map[uuid.UUID]struct{}, len(accountIDs))
	for _, id := range accountIDs {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	result := BalanceSnapshot{Accounts: make(map[uuid.UUID]AccountBalance, len(unique))}
	if len(unique) == 0 {
		return result, nil
	}
	q := store.New(tx)
	accountRows, err := q.GetMoneyAccountsForBalances(ctx, store.GetMoneyAccountsForBalancesParams{TenantID: tenantID, Ids: unique})
	if err != nil {
		return BalanceSnapshot{}, fmt.Errorf("cash: read balance accounts: %w", db.MapError(err))
	}
	currencies := make(map[uuid.UUID]string, len(accountRows))
	for _, row := range accountRows {
		currencies[row.ID] = row.Currency
	}
	if len(currencies) != len(unique) {
		return BalanceSnapshot{}, db.ErrNotFound
	}
	movementRows, err := q.ListCashMovementsForAccounts(ctx, store.ListCashMovementsForAccountsParams{TenantID: tenantID, AccountIds: unique})
	if err != nil {
		return BalanceSnapshot{}, fmt.Errorf("cash: read balance movements: %w", db.MapError(err))
	}
	operationIDs := make([]uuid.UUID, 0, len(movementRows))
	movementsByAccount := make(map[uuid.UUID][]Movement, len(unique))
	for _, row := range movementRows {
		operationIDs = append(operationIDs, row.OperationID)
		movementsByAccount[row.AccountID] = append(movementsByAccount[row.AccountID], Movement{
			ID: row.ID, OperationID: row.OperationID, AccountID: row.AccountID, Direction: Direction(row.Direction),
			Amount: Money{AmountCents: row.AmountCents, Currency: row.AmountCurrency}, EffectiveOn: row.EffectiveOn.Time, CreatedAt: row.CreatedAt,
		})
	}
	validityRows, err := r.operations.ValidityInTx(ctx, tx, tenantID, operationIDs)
	if err != nil {
		return BalanceSnapshot{}, fmt.Errorf("cash: read balance operation validity: %w", err)
	}
	voided := make(map[uuid.UUID]bool, len(validityRows))
	for _, row := range validityRows {
		voided[row.OperationID] = row.Voided
	}
	for _, accountID := range unique {
		balance, err := CalculateBalance(accountID, currencies[accountID], movementsByAccount[accountID], voided, asOf)
		if err != nil {
			return BalanceSnapshot{}, fmt.Errorf("cash: calculate account balance: %w", err)
		}
		result.Accounts[accountID] = balance
	}
	return result, nil
}

// CalculateBalance derives the balance from live movements and rejects any unsafe
// chronological prefix, including prefixes later offset by another movement.
func CalculateBalance(accountID uuid.UUID, currency string, movements []Movement, voided map[uuid.UUID]bool, asOf *time.Time) (AccountBalance, error) {
	if !validCurrency(currency) {
		return AccountBalance{}, ErrInvalidMoney
	}
	ordered := make([]Movement, 0, len(movements))
	for _, movement := range movements {
		if movement.AccountID != accountID {
			continue
		}
		isVoided, found := voided[movement.OperationID]
		if !found {
			return AccountBalance{}, ErrMissingOperationValidity
		}
		if isVoided || (asOf != nil && movement.EffectiveOn.After(*asOf)) {
			continue
		}
		if movement.Amount.Currency != currency {
			return AccountBalance{}, ErrInvalidMoney
		}
		ordered = append(ordered, movement)
	}
	sort.Slice(ordered, func(i, j int) bool {
		if !ordered[i].EffectiveOn.Equal(ordered[j].EffectiveOn) {
			return ordered[i].EffectiveOn.Before(ordered[j].EffectiveOn)
		}
		if !ordered[i].CreatedAt.Equal(ordered[j].CreatedAt) {
			return ordered[i].CreatedAt.Before(ordered[j].CreatedAt)
		}
		return ordered[i].ID.String() < ordered[j].ID.String()
	})
	result := AccountBalance{Current: Money{Currency: currency}, Prefixes: make([]Money, 0, len(ordered))}
	for _, movement := range ordered {
		balance, err := AddMovement(result.Current.AmountCents, movement.Amount, movement.Direction)
		if err != nil {
			return AccountBalance{}, err
		}
		result.Current.AmountCents = balance
		result.Prefixes = append(result.Prefixes, result.Current)
	}
	return result, nil
}
