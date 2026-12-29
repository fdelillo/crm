package cash

import "errors"

const MaxSafeAmount int64 = 9_007_199_254_740_991

type Currency string
type Direction string

const (
	CurrencyARS  Currency  = "ARS"
	CurrencyUSD  Currency  = "USD"
	DirectionIn  Direction = "in"
	DirectionOut Direction = "out"
)

var (
	ErrInvalidMoney     = errors.New("cash: invalid money")
	ErrAmountOutOfRange = errors.New("cash: amount out of safe range")
)

type Money struct {
	AmountCents int64  `json:"amount_cents"`
	Currency    string `json:"currency"`
}

// ValidateOpening checks a signed opening amount, including zero, without converting currencies.
func ValidateOpening(m Money) error {
	if !validCurrency(m.Currency) {
		return ErrInvalidMoney
	}
	if m.AmountCents < -MaxSafeAmount || m.AmountCents > MaxSafeAmount {
		return ErrAmountOutOfRange
	}
	return nil
}

// AddMovement applies an unsigned movement to a signed balance and checks each result before returning it.
func AddMovement(balance int64, amount Money, direction Direction) (int64, error) {
	if !validCurrency(amount.Currency) || amount.AmountCents < 1 || (direction != DirectionIn && direction != DirectionOut) {
		return 0, ErrInvalidMoney
	}
	if balance < -MaxSafeAmount || balance > MaxSafeAmount {
		return 0, ErrAmountOutOfRange
	}
	if direction == DirectionIn {
		if balance > MaxSafeAmount-amount.AmountCents {
			return 0, ErrAmountOutOfRange
		}
		return balance + amount.AmountCents, nil
	}
	if balance < -MaxSafeAmount+amount.AmountCents {
		return 0, ErrAmountOutOfRange
	}
	return balance - amount.AmountCents, nil
}

func validCurrency(currency string) bool {
	return currency == string(CurrencyARS) || currency == string(CurrencyUSD)
}
