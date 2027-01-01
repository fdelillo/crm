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

// T-007-B101 (R3, R8): receipt balance range checks validate the resulting balance's lower bound.
func TestReceiptBalanceWithinRange(t *testing.T) {
	for _, tc := range []struct {
		name    string
		balance int64
		total   int64
		want    bool
	}{
		{"large positive balance can be reduced", MaxSafeAmountCents, MaxSafeAmountCents, true},
		{"negative minimum cannot be reduced further", -MaxSafeAmountCents, 1, false},
		{"ordinary credit remains in range", -500, 500, true},
		{"existing balance outside range", MaxSafeAmountCents + 1, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := receiptBalanceWithinRange(tc.balance, tc.total); got != tc.want {
				t.Fatalf("receiptBalanceWithinRange(%d, %d) = %v, want %v", tc.balance, tc.total, got, tc.want)
			}
		})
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

// T-007-B101 (R4, Q2): receipts accept one through twenty distinct settlements and preserve each currency pair.
func TestValidateReceiptSettlementBoundsAndCurrencies(t *testing.T) {
	date := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	for _, count := range []int{1, 20, 21} {
		input := CustomerReceiptCommand{TotalCents: int64(count), Currency: "ARS", EffectiveOn: "2026-12-31", Description: "Payment"}
		for i := 0; i < count; i++ {
			input.Settlements = append(input.Settlements, ReceiptPart{Medium: "money_account", AccountID: uuid.New(), CashAmountCents: 1, CashCurrency: "ARS", SettlementAmountCents: 1, SettlementCurrency: "ARS"})
		}
		fields := validateReceipt(input, date, "2027-01-01")
		if (count <= 20) != (len(fields) == 0) {
			t.Fatalf("settlement count %d fields = %v", count, fields)
		}
	}
	foreign := CustomerReceiptCommand{TotalCents: 2, Currency: "USD", EffectiveOn: "2026-12-31", Description: "Payment", Settlements: []ReceiptPart{{
		Medium: "money_account", AccountID: uuid.New(), CashAmountCents: 100, CashCurrency: "ARS", SettlementAmountCents: 2, SettlementCurrency: "USD", SettlementAmountProvided: true,
	}}}
	if fields := validateReceipt(foreign, date, "2027-01-01"); len(fields) != 0 {
		t.Fatalf("valid mixed-currency settlement fields = %v", fields)
	}
	foreign.Settlements[0].SettlementAmountProvided = false
	if fields := validateReceipt(foreign, date, "2027-01-01"); fields["settlements.0.settlement"] == "" {
		t.Fatalf("mixed-currency settlement without equivalent fields = %v", fields)
	}
}
