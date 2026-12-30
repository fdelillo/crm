package cash

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

var ErrInvalidPanel = errors.New("cash: invalid account panel filter")
var ErrAsOfSubtotalOutOfRange = errors.New("cash: as_of subtotal out of range")

type PanelFilter struct {
	Limit           int
	Offset          int
	IncludeArchived bool
	Archived        string
	Currency        Currency
	AsOf            *time.Time
}

type AccountPanel struct {
	Items   []MoneyAccount `json:"items"`
	Totals  []Money        `json:"totals"`
	HasMore bool           `json:"has_more"`
	AsOf    *string        `json:"as_of"`
}

func (s *Service) AccountPanel(ctx context.Context, p authz.Principal, filter PanelFilter) (AccountPanel, error) {
	if !authz.Can(p.Role, authz.MoneyAccountsManage) {
		return AccountPanel{}, authz.ErrForbidden
	}
	if filter.Limit == 0 {
		filter.Limit = defaultOptionLimit
	}
	if filter.Archived == "" {
		if filter.IncludeArchived {
			filter.Archived = "include"
		} else {
			filter.Archived = "exclude"
		}
	}
	if filter.Limit < 1 || filter.Limit > maxOptionLimit || filter.Offset < 0 || filter.Offset > maxOptionOffset ||
		(filter.Currency != "" && !validCurrency(string(filter.Currency))) ||
		(filter.Archived != "exclude" && filter.Archived != "include" && filter.Archived != "only") {
		return AccountPanel{}, ErrInvalidPanel
	}
	var panel AccountPanel
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		accounts, err := s.reader.AccountsInTx(ctx, tx, p.TenantID, true)
		if err != nil {
			return fmt.Errorf("cash: panel accounts: %w", err)
		}
		filtered := make([]AccountSnapshot, 0, len(accounts))
		ids := make([]uuid.UUID, 0, len(accounts))
		for _, account := range accounts {
			if (filter.Archived == "exclude" && account.ArchivedAt != nil) || (filter.Archived == "only" && account.ArchivedAt == nil) ||
				(filter.Currency != "" && account.Currency != filter.Currency) {
				continue
			}
			filtered = append(filtered, account)
			ids = append(ids, account.ID)
		}
		balances, err := s.balanceReader.BalancesInTx(ctx, tx, p.TenantID, BalanceQuery{AccountIDs: ids, AsOf: filter.AsOf})
		if err != nil {
			return fmt.Errorf("cash: panel balances: %w", err)
		}
		var pageIDs []uuid.UUID
		if filter.Offset < len(ids) {
			end := min(filter.Offset+filter.Limit, len(ids))
			pageIDs = ids[filter.Offset:end]
		}
		openings, err := s.currentOpeningsInTx(ctx, tx, p.TenantID, pageIDs)
		if err != nil {
			return fmt.Errorf("cash: panel current openings: %w", err)
		}
		byID := make(map[uuid.UUID]Money, len(filtered))
		for _, account := range filtered {
			byID[account.ID] = balances.Accounts[account.ID].Current
		}
		panel, err = buildPanel(filtered, byID, filter)
		if err == nil {
			for i := range panel.Items {
				panel.Items[i].CurrentOpening = openings[panel.Items[i].ID]
			}
		}
		return err
	})
	if err != nil {
		return AccountPanel{}, err
	}
	return panel, nil
}

func buildPanel(accounts []AccountSnapshot, balances map[uuid.UUID]Money, filter PanelFilter) (AccountPanel, error) {
	if filter.Archived == "" {
		if filter.IncludeArchived {
			filter.Archived = "include"
		} else {
			filter.Archived = "exclude"
		}
	}
	selected := make([]AccountSnapshot, 0, len(accounts))
	totals := make(map[string][]int64)
	for _, account := range accounts {
		if (filter.Archived == "exclude" && account.ArchivedAt != nil) || (filter.Archived == "only" && account.ArchivedAt == nil) {
			continue
		}
		if filter.Currency != "" && account.Currency != filter.Currency {
			continue
		}
		balance, ok := balances[account.ID]
		if !ok || balance.Currency != string(account.Currency) {
			return AccountPanel{}, ErrInvalidMoney
		}
		totals[string(account.Currency)] = append(totals[string(account.Currency)], balance.AmountCents)
		selected = append(selected, account)
	}
	currencies := make([]string, 0, len(totals))
	for currency := range totals {
		currencies = append(currencies, currency)
	}
	sort.Strings(currencies)
	result := AccountPanel{Items: []MoneyAccount{}, Totals: make([]Money, 0, len(currencies))}
	for _, currency := range currencies {
		total, err := SumSignedAmounts(totals[currency])
		if err != nil {
			if filter.AsOf != nil && errors.Is(err, ErrAmountOutOfRange) {
				return AccountPanel{}, fmt.Errorf("cash: panel as_of subtotal: %w", ErrAsOfSubtotalOutOfRange)
			}
			return AccountPanel{}, err
		}
		result.Totals = append(result.Totals, Money{AmountCents: total, Currency: currency})
	}
	if filter.AsOf != nil {
		date := filter.AsOf.Format("2006-01-02")
		result.AsOf = &date
	}
	if filter.Offset >= len(selected) {
		return result, nil
	}
	end := min(filter.Offset+filter.Limit, len(selected))
	result.HasMore = end < len(selected)
	for _, account := range selected[filter.Offset:end] {
		result.Items = append(result.Items, accountDTO(account, balances[account.ID]))
	}
	return result, nil
}

func AddSigned(balance, amount int64) (int64, error) {
	if balance < -MaxSafeAmount || balance > MaxSafeAmount || amount < -MaxSafeAmount || amount > MaxSafeAmount {
		return 0, ErrAmountOutOfRange
	}
	if amount > 0 && balance > MaxSafeAmount-amount || amount < 0 && balance < -MaxSafeAmount-amount {
		return 0, ErrAmountOutOfRange
	}
	return balance + amount, nil
}
