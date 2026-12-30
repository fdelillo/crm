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

var ErrOpeningIntegrity = errors.New("cash: invalid current opening")

func openingValidityError(err error) error {
	if errors.Is(err, operation.ErrIntegrity) {
		return fmt.Errorf("cash: opening validity: %w: %w", ErrOpeningIntegrity, err)
	}
	return fmt.Errorf("cash: opening validity: %w", err)
}

type MoneyAccount struct {
	ID               uuid.UUID       `json:"id"`
	Name             string          `json:"name"`
	Type             string          `json:"type"`
	Currency         string          `json:"currency"`
	SystemKey        *string         `json:"system_key"`
	OpeningDate      *string         `json:"opening_date"`
	CurrentOpening   *CurrentOpening `json:"current_opening"`
	Revision         int64           `json:"revision"`
	ActivityRevision int64           `json:"activity_revision"`
	Archived         bool            `json:"archived"`
	Balance          Money           `json:"balance"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type CurrentOpening struct {
	OperationID uuid.UUID `json:"operation_id"`
	EffectiveOn string    `json:"effective_on"`
	Balance     Money     `json:"balance"`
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

func (s *Service) currentOpeningsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, accountIDs []uuid.UUID) (map[uuid.UUID]*CurrentOpening, error) {
	result := make(map[uuid.UUID]*CurrentOpening, len(accountIDs))
	if len(accountIDs) == 0 {
		return result, nil
	}
	rows, err := store.New(tx).ListCashOpeningsForAccounts(ctx, store.ListCashOpeningsForAccountsParams{TenantID: tenantID, AccountIds: accountIDs})
	if err != nil {
		return nil, fmt.Errorf("cash: list current openings: %w", db.MapError(err))
	}
	operationIDs := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		operationIDs = append(operationIDs, row.OperationID)
	}
	validity, err := s.balanceReader.operations.ValidityInTx(ctx, tx, tenantID, operationIDs)
	if err != nil {
		return nil, openingValidityError(err)
	}
	voided := make(map[uuid.UUID]bool, len(validity))
	for _, item := range validity {
		voided[item.OperationID] = item.Voided
	}
	for _, row := range rows {
		isVoided, found := voided[row.OperationID]
		if !found {
			return nil, ErrOpeningIntegrity
		}
		if isVoided {
			continue
		}
		if result[row.AccountID] != nil || row.Currency == "" {
			return nil, ErrOpeningIntegrity
		}
		result[row.AccountID] = &CurrentOpening{OperationID: row.OperationID, EffectiveOn: row.EffectiveOn.Time.Format("2006-01-02"),
			Balance: Money{AmountCents: row.SignedBalanceCents, Currency: row.Currency}}
	}
	return result, nil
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
		openings, err := s.currentOpeningsInTx(ctx, tx, p.TenantID, []uuid.UUID{accountID})
		if err != nil {
			return err
		}
		result = accountDTO(account, balances.Accounts[accountID].Current)
		result.CurrentOpening = openings[accountID]
		return nil
	})
	if err != nil {
		return MoneyAccount{}, err
	}
	return result, nil
}

func newBalanceReader() BalanceReader { return NewBalanceReader(operation.Operations{}) }
