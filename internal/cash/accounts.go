package cash

import (
	"strings"
	"time"
	"unicode/utf8"
)

type AccountType string

const (
	AccountCash   AccountType = "cash"
	AccountBank   AccountType = "bank"
	AccountWallet AccountType = "wallet"
	AccountOther  AccountType = "other"
)

type NewAccountInput struct {
	Name           string
	Type           AccountType
	Currency       Currency
	OpeningBalance Money
	OpeningDate    time.Time
}

type AccountFields map[string]string

func (f AccountFields) Error() string { return "cash: invalid account fields" }

// NormalizeNewAccount applies the input rules using the company's local current date.
func NormalizeNewAccount(input NewAccountInput, now time.Time) (NewAccountInput, AccountFields) {
	fields := AccountFields{}
	if utf8.RuneCountInString(input.Name) > 120 {
		fields["name"] = "invalid_value"
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 120 || strings.ContainsRune(input.Name, '\x00') {
		fields["name"] = "invalid_value"
	}
	switch input.Type {
	case AccountCash, AccountBank, AccountWallet, AccountOther:
	default:
		fields["type"] = "invalid_value"
	}
	if !validCurrency(string(input.Currency)) {
		fields["currency"] = "invalid_value"
	}
	if err := ValidateOpening(input.OpeningBalance); err != nil {
		fields["opening_balance"] = "invalid_value"
	}
	if input.OpeningBalance.Currency != string(input.Currency) {
		fields["opening_balance"] = "currency_mismatch"
	}
	if input.OpeningDate.IsZero() {
		fields["opening_date"] = "required"
	} else {
		local := now.In(now.Location())
		latest := time.Date(local.Year(), local.Month(), local.Day()+1, 0, 0, 0, 0, local.Location())
		opening := input.OpeningDate.In(local.Location())
		date := time.Date(opening.Year(), opening.Month(), opening.Day(), 0, 0, 0, 0, local.Location())
		if date.After(latest) {
			fields["opening_date"] = "after_tomorrow"
		} else {
			input.OpeningDate = date
		}
	}
	if len(fields) != 0 {
		return NewAccountInput{}, fields
	}
	return input, nil
}
