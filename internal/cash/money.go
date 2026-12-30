package cash

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
)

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

func (m *Money) UnmarshalJSON(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	if token != json.Delim('{') {
		return errors.New("cash: money must be an object")
	}
	seen := make(map[string]bool, 2)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		key, ok := token.(string)
		if !ok {
			return errors.New("cash: invalid money key")
		}
		if seen[key] {
			return fmt.Errorf("cash: duplicate money field %q", key)
		}
		seen[key] = true
		var ignored json.RawMessage
		if err := decoder.Decode(&ignored); err != nil {
			return err
		}
	}
	if _, err := decoder.Token(); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return errors.New("cash: trailing JSON")
		}
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	rawAmount, ok := fields["amount_cents"]
	if !ok || bytes.Equal(bytes.TrimSpace(rawAmount), []byte("null")) {
		return errors.New("cash: amount_cents is required")
	}
	rawCurrency, ok := fields["currency"]
	if !ok || bytes.Equal(bytes.TrimSpace(rawCurrency), []byte("null")) {
		return errors.New("cash: currency is required")
	}
	var decoded struct {
		AmountCents json.RawMessage `json:"amount_cents"`
		Currency    string          `json:"currency"`
	}
	strictDecoder := json.NewDecoder(bytes.NewReader(data))
	strictDecoder.DisallowUnknownFields()
	if err := strictDecoder.Decode(&decoded); err != nil {
		return err
	}
	if len(fields) != 2 {
		return errors.New("cash: money requires amount_cents and currency")
	}
	var amount int64
	if err := json.Unmarshal(decoded.AmountCents, &amount); err != nil {
		return fmt.Errorf("cash: invalid amount_cents: %w", err)
	}
	*m = Money{AmountCents: amount, Currency: decoded.Currency}
	return nil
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

// SumSignedAmounts validates the final total after using an unbounded intermediate sum.
func SumSignedAmounts(amounts []int64) (int64, error) {
	total := new(big.Int)
	for _, amount := range amounts {
		if amount < -MaxSafeAmount || amount > MaxSafeAmount {
			return 0, ErrAmountOutOfRange
		}
		total.Add(total, big.NewInt(amount))
	}
	if !total.IsInt64() || total.Cmp(big.NewInt(-MaxSafeAmount)) < 0 || total.Cmp(big.NewInt(MaxSafeAmount)) > 0 {
		return 0, ErrAmountOutOfRange
	}
	return total.Int64(), nil
}
