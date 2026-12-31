package cash

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

type TransferCommand struct {
	RequestID            uuid.UUID `json:"request_id"`
	EffectiveOn          string    `json:"effective_on"`
	SourceAccountID      uuid.UUID `json:"source_account_id"`
	DestinationAccountID uuid.UUID `json:"destination_account_id"`
	SourceAmount         Money     `json:"source_amount"`
	DestinationAmount    Money     `json:"destination_amount"`
	Description          *string   `json:"description"`
}

type AccountUpdateCommand struct {
	RequestID        uuid.UUID    `json:"request_id"`
	ExpectedRevision int64        `json:"expected_revision"`
	Name             *string      `json:"name,omitempty"`
	Type             *AccountType `json:"type,omitempty"`
	Currency         *Currency    `json:"currency,omitempty"`
}

// UnmarshalJSON rejects an explicit null: an optional member is absent or has a value.
func (c *AccountUpdateCommand) UnmarshalJSON(data []byte) error {
	var members map[string]json.RawMessage
	if err := json.Unmarshal(data, &members); err != nil {
		return err
	}
	for name, raw := range members {
		if string(raw) == "null" {
			return fmt.Errorf("cash: null is not allowed in %q", name)
		}
	}
	type plain AccountUpdateCommand
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode((*plain)(c))
}

// ValidateTransfer checks the cross-account invariants without deriving a conversion rate.
func ValidateTransfer(input TransferCommand, source, destination AccountSnapshot) AccountFields {
	fields := AccountFields{}
	if input.SourceAccountID == uuid.Nil || input.SourceAccountID != source.ID {
		fields["source_account_id"] = "invalid_value"
	}
	if input.DestinationAccountID == uuid.Nil || input.DestinationAccountID != destination.ID || input.DestinationAccountID == input.SourceAccountID {
		fields["destination_account_id"] = "invalid_value"
	}
	if source.ArchivedAt != nil {
		fields["source_account_id"] = "invalid_state"
	}
	if !isRegularAccountType(source.Type) {
		fields["source_account_id"] = "invalid_state"
	}
	if destination.ArchivedAt != nil {
		fields["destination_account_id"] = "invalid_state"
	}
	if !isRegularAccountType(destination.Type) {
		fields["destination_account_id"] = "invalid_state"
	}
	if input.SourceAmount.AmountCents < 1 || input.SourceAmount.AmountCents > MaxSafeAmount || input.SourceAmount.Currency != string(source.Currency) {
		fields["source_amount"] = "invalid_value"
	}
	if input.DestinationAmount.AmountCents < 1 || input.DestinationAmount.AmountCents > MaxSafeAmount || input.DestinationAmount.Currency != string(destination.Currency) {
		fields["destination_amount"] = "invalid_value"
	}
	if source.Currency == destination.Currency && input.SourceAmount.AmountCents != input.DestinationAmount.AmountCents {
		fields["destination_amount"] = "currency_mismatch"
	}
	if input.Description != nil && (utf8.RuneCountInString(*input.Description) > 2000 || strings.ContainsRune(*input.Description, 0)) {
		fields["description"] = "invalid_value"
	}
	return fields
}

// NormalizeAccountUpdate applies only the regular-account fields accepted by PATCH.
func NormalizeAccountUpdate(input AccountUpdateCommand) (AccountUpdateCommand, AccountFields) {
	fields := AccountFields{}
	if input.ExpectedRevision < 1 || input.ExpectedRevision > MaxSafeAmount {
		fields["expected_revision"] = "invalid_value"
	}
	if input.Name != nil {
		if utf8.RuneCountInString(*input.Name) > 120 || strings.ContainsRune(*input.Name, 0) {
			fields["name"] = "invalid_value"
		} else {
			name := strings.TrimSpace(*input.Name)
			if name == "" || utf8.RuneCountInString(name) > 120 {
				fields["name"] = "invalid_value"
			} else {
				input.Name = &name
			}
		}
	}
	if input.Type != nil && !isRegularAccountType(*input.Type) {
		fields["type"] = "invalid_value"
	}
	if input.Currency != nil && !validCurrency(string(*input.Currency)) {
		fields["currency"] = "invalid_value"
	}
	if input.Name == nil && input.Type == nil && input.Currency == nil {
		fields["name"] = "required"
	}
	if len(fields) > 0 {
		return AccountUpdateCommand{}, fields
	}
	return input, nil
}

func isRegularAccountType(accountType AccountType) bool {
	switch accountType {
	case AccountCash, AccountBank, AccountWallet, AccountOther:
		return true
	default:
		return false
	}
}
