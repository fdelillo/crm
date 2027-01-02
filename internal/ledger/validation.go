// Package ledger contains the financial rules shared by ledger command handlers.
package ledger

import (
	"errors"

	"github.com/fdelillo/crm/internal/party"
)

const MaxSafeAmountCents int64 = 1<<53 - 1

var (
	ErrInvalidLedger  = errors.New("ledger: invalid or out-of-range ledger entries")
	ErrLedgerTooLarge = errors.New("ledger: history exceeds the supported read limit")
)

// Entry is the immutable signed fact needed to derive a role balance. Voided reflects the
// operation tombstone supplied by the repository snapshot.
type Entry struct {
	Currency    string
	SignedCents int64
	Voided      bool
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
