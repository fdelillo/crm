package cash

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/cash/store"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

type AccountSnapshot struct {
	ID               uuid.UUID
	Name             string
	Type             AccountType
	Currency         Currency
	SystemKey        *string
	OpeningDate      *time.Time
	Revision         int64
	ActivityRevision int64
	ArchivedAt       *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
	CreatedBy        *uuid.UUID
}

// Reader exposes tenant-scoped account facts after taking the read mutex required by §7.1.
type Reader struct{}

// AccountsInTx returns account metadata in stable order. Balance calculation is separate and must use the same tx.
func (Reader) AccountsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, includeArchived bool) ([]AccountSnapshot, error) {
	if err := lockCashBook(ctx, tx, tenantID, false); err != nil {
		return nil, err
	}
	return listAccountsInTx(ctx, tx, tenantID, includeArchived)
}

// AccountInTx returns one account only after its tenant-scoped existence has been checked under CashBook.
func (Reader) AccountInTx(ctx context.Context, tx db.Tx, tenantID, accountID uuid.UUID) (AccountSnapshot, error) {
	if err := lockCashBook(ctx, tx, tenantID, false); err != nil {
		return AccountSnapshot{}, err
	}
	return getAccountInTx(ctx, tx, tenantID, accountID)
}

// AccountOptionsInTx returns the selector DTO directly from SQL, with no balance or internal account fields selected.
func (Reader) AccountOptionsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, filter OptionFilter) (OptionsPage, error) {
	if err := lockCashBook(ctx, tx, tenantID, false); err != nil {
		return OptionsPage{}, err
	}
	rows, err := store.New(tx).ListMoneyAccountOptions(ctx, store.ListMoneyAccountOptionsParams{
		TenantID: tenantID, HasCurrency: filter.Currency != "", Currency: string(filter.Currency),
		RowOffset: int32(filter.Offset), RowLimit: int32(filter.Limit + 1),
	})
	if err != nil {
		return OptionsPage{}, fmt.Errorf("cash: list account options: %w", db.MapError(err))
	}
	page := OptionsPage{Items: []AccountOption{}}
	if len(rows) > filter.Limit {
		page.HasMore = true
		rows = rows[:filter.Limit]
	}
	for _, row := range rows {
		page.Items = append(page.Items, AccountOption{ID: row.ID, Name: row.Name, Type: AccountType(row.Type), Currency: Currency(row.Currency)})
	}
	return page, nil
}

var errCashBookMissing = errors.New("cash: company without cash book")

func lockCashBook(ctx context.Context, tx db.Tx, tenantID uuid.UUID, write bool) error {
	q := store.New(tx)
	var err error
	if write {
		_, err = q.LockCashBookForNoKeyUpdate(ctx, tenantID)
	} else {
		_, err = q.LockCashBookForShare(ctx, tenantID)
	}
	if err != nil {
		mapped := db.MapError(err)
		if errors.Is(mapped, db.ErrNotFound) {
			// Deliberately not wrapped: every company has a CashBook row.
			return fmt.Errorf("cash: lock cash book: %w", errCashBookMissing)
		}
		return fmt.Errorf("cash: lock cash book: %w", mapped)
	}
	return nil
}

func getAccountInTx(ctx context.Context, tx db.Tx, tenantID, accountID uuid.UUID) (AccountSnapshot, error) {
	row, err := store.New(tx).GetMoneyAccount(ctx, store.GetMoneyAccountParams{TenantID: tenantID, ID: accountID})
	if err != nil {
		return AccountSnapshot{}, fmt.Errorf("cash: get account: %w", db.MapError(err))
	}
	return accountSnapshot(row), nil
}

func listAccountsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, includeArchived bool) ([]AccountSnapshot, error) {
	rows, err := store.New(tx).ListMoneyAccounts(ctx, store.ListMoneyAccountsParams{TenantID: tenantID, IncludeArchived: includeArchived})
	if err != nil {
		return nil, fmt.Errorf("cash: list accounts: %w", db.MapError(err))
	}
	accounts := make([]AccountSnapshot, len(rows))
	for i := range rows {
		accounts[i] = accountSnapshot(rows[i])
	}
	return accounts, nil
}

func accountSnapshot(row store.AppMoneyAccount) AccountSnapshot {
	out := AccountSnapshot{ID: row.ID, Name: row.Name, Type: AccountType(row.Type), Currency: Currency(row.Currency),
		Revision: row.Revision, ActivityRevision: row.ActivityRevision, ArchivedAt: row.ArchivedAt,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
	if row.SystemKey.Valid {
		key := row.SystemKey.String
		out.SystemKey = &key
	}
	if row.OpeningDate.Valid {
		date := row.OpeningDate.Time
		out.OpeningDate = &date
	}
	if row.CreatedBy.Valid {
		id := row.CreatedBy.UUID
		out.CreatedBy = &id
	}
	return out
}
