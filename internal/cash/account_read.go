package cash

import (
	"context"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

type MoneyAccount struct {
	ID               uuid.UUID `json:"id"`
	Name             string    `json:"name"`
	Type             string    `json:"type"`
	Currency         string    `json:"currency"`
	SystemKey        *string   `json:"system_key"`
	OpeningDate      *string   `json:"opening_date"`
	Revision         int64     `json:"revision"`
	ActivityRevision int64     `json:"activity_revision"`
	Archived         bool      `json:"archived"`
	Balance          Money     `json:"balance"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func accountDTO(account AccountSnapshot, balance Money) MoneyAccount {
	var openingDate *string
	if account.OpeningDate != nil {
		date := account.OpeningDate.Format("2006-01-02")
		openingDate = &date
	}
	return MoneyAccount{ID: account.ID, Name: account.Name, Type: string(account.Type), Currency: string(account.Currency),
		SystemKey: account.SystemKey, OpeningDate: openingDate, Revision: account.Revision, ActivityRevision: account.ActivityRevision,
		Archived: account.ArchivedAt != nil, Balance: balance, CreatedAt: account.CreatedAt, UpdatedAt: account.UpdatedAt}
}

func (s *Service) GetAccount(ctx context.Context, p authz.Principal, accountID uuid.UUID, asOf *time.Time) (MoneyAccount, error) {
	if !authz.Can(p.Role, authz.MoneyAccountsManage) {
		return MoneyAccount{}, authz.ErrForbidden
	}
	var result MoneyAccount
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		account, err := s.reader.AccountInTx(ctx, tx, p.TenantID, accountID)
		if err != nil {
			return fmt.Errorf("cash: account lookup: %w", err)
		}
		balances, err := s.balanceReader.BalancesInTx(ctx, tx, p.TenantID, BalanceQuery{AccountIDs: []uuid.UUID{accountID}, AsOf: asOf})
		if err != nil {
			return fmt.Errorf("cash: account balance: %w", err)
		}
		result = accountDTO(account, balances.Accounts[accountID].Current)
		return nil
	})
	if err != nil {
		return MoneyAccount{}, err
	}
	return result, nil
}

func newBalanceReader() BalanceReader { return NewBalanceReader(operation.Operations{}) }
