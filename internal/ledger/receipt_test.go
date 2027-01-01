package ledger

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// T-007-B101: a foreign-currency cash amount cannot stand in for an omitted ledger equivalent.
func TestValidateReceiptRequiresForeignCurrencyEquivalent(t *testing.T) {
	date := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	input := CustomerReceiptCommand{
		RequestID: uuid.New(), PartyID: uuid.New(), TotalCents: 1000, Currency: "USD",
		EffectiveOn: "2026-12-31", Description: "Payment",
		Settlements: []ReceiptPart{{AccountID: uuid.New(), CashAmountCents: 1000, CashCurrency: "ARS", SettlementAmountCents: 1000, SettlementCurrency: "USD"}},
	}
	if fields := validateReceipt(input, date, "2027-01-01"); fields["settlements.0.settlement"] == "" {
		t.Fatalf("validateReceipt accepted an omitted foreign-currency equivalent: %v", fields)
	}
}

// T-007-B101: a settlement must name the supported medium explicitly.
func TestValidateReceiptRequiresMoneyAccountMedium(t *testing.T) {
	date := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	input := CustomerReceiptCommand{
		RequestID: uuid.New(), PartyID: uuid.New(), TotalCents: 100, Currency: "ARS",
		EffectiveOn: "2026-12-31", Description: "Payment",
		Settlements: []ReceiptPart{{AccountID: uuid.New(), CashAmountCents: 100, CashCurrency: "ARS", SettlementAmountCents: 100, SettlementCurrency: "ARS", Medium: ""}},
	}
	if fields := validateReceipt(input, date, "2027-01-01"); fields["settlements.0.medium"] == "" {
		t.Fatalf("validateReceipt accepted an omitted medium: %v", fields)
	}
}
