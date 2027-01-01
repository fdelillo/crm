// Package ledger contains the financial rules shared by ledger command handlers.
package ledger

import (
	"errors"
	"math"

	"github.com/fdelillo/crm/internal/party"
	"github.com/google/uuid"
)

const MaxSafeAmountCents int64 = 1<<53 - 1

var (
	ErrInvalidOpening    = errors.New("ledger: invalid opening balance")
	ErrInvalidSettlement = errors.New("ledger: invalid settlement")
	ErrInvalidLedger     = errors.New("ledger: invalid or out-of-range ledger entries")
	ErrLedgerTooLarge    = errors.New("ledger: history exceeds the supported read limit")
)

// Settlement keeps the cash amount and the account-ledger amount as separately reported values.
type Settlement struct {
	AccountID      uuid.UUID
	CashCents      int64
	CashCurrency   string
	LedgerCents    int64
	LedgerCurrency string
}

// Entry is the immutable signed fact needed to derive a role balance. Voided reflects the
// operation tombstone supplied by the repository snapshot.
type Entry struct {
	Currency    string
	SignedCents int64
	Voided      bool
}

// ValidateOpening enforces the residual opening rule: only customer and supplier books may
// start from a nonzero signed amount, with an MVP currency and a safe integer magnitude.
func ValidateOpening(role party.Role, cents int64, currency string) error {
	if (role != party.RoleCustomer && role != party.RoleSupplier) || cents == 0 ||
		cents < -MaxSafeAmountCents || cents > MaxSafeAmountCents || !validCurrency(currency) {
		return ErrInvalidOpening
	}
	return nil
}

// ValidateSettlements checks distinct cash account IDs and exact cancellation in the
// ledger currency. It never derives an exchange rate or converts between currencies.
func ValidateSettlements(total int64, currency string, parts []Settlement) error {
	if total <= 0 || total > MaxSafeAmountCents || !validCurrency(currency) || len(parts) < 1 || len(parts) > 20 {
		return ErrInvalidSettlement
	}
	seen := make(map[uuid.UUID]struct{}, len(parts))
	var ledgerTotal int64
	for _, part := range parts {
		if part.AccountID == uuid.Nil || part.CashCents <= 0 || part.CashCents > MaxSafeAmountCents ||
			part.LedgerCents <= 0 || part.LedgerCents > MaxSafeAmountCents ||
			!validCurrency(part.CashCurrency) || part.LedgerCurrency != currency {
			return ErrInvalidSettlement
		}
		if _, ok := seen[part.AccountID]; ok {
			return ErrInvalidSettlement
		}
		seen[part.AccountID] = struct{}{}
		if part.CashCurrency == part.LedgerCurrency && part.CashCents != part.LedgerCents {
			return ErrInvalidSettlement
		}
		if ledgerTotal > math.MaxInt64-part.LedgerCents {
			return ErrInvalidSettlement
		}
		ledgerTotal += part.LedgerCents
	}
	if ledgerTotal != total {
		return ErrInvalidSettlement
	}
	return nil
}

// BalancesByCurrency derives nonzero balances from active entries and checks each chronological
// prefix, so a safe final sum cannot hide an out-of-range intermediate ledger state.
func BalancesByCurrency(entries []Entry) ([]party.Balance, error) {
	totals := map[string]int64{"ARS": 0, "USD": 0}
	for _, entry := range entries {
		if entry.Voided {
			continue
		}
		if !validCurrency(entry.Currency) || entry.SignedCents < -MaxSafeAmountCents || entry.SignedCents > MaxSafeAmountCents {
			return nil, ErrInvalidLedger
		}
		current := totals[entry.Currency]
		if entry.SignedCents > 0 && current > MaxSafeAmountCents-entry.SignedCents ||
			entry.SignedCents < 0 && current < -MaxSafeAmountCents-entry.SignedCents {
			return nil, ErrInvalidLedger
		}
		totals[entry.Currency] = current + entry.SignedCents
	}
	currencies := []string{"ARS", "USD"}
	balances := make([]party.Balance, 0, len(currencies))
	for _, currency := range currencies {
		if totals[currency] != 0 {
			balances = append(balances, party.Balance{Currency: currency, AmountCents: totals[currency]})
		}
	}
	return balances, nil
}

func validCurrency(currency string) bool { return currency == "ARS" || currency == "USD" }
