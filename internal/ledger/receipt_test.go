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

// T-007-B101 (R4, Q2): a receipt's ledger settlements must equal its total and
// each cash account may appear only once.
func TestValidateReceiptSettlementTotalsAndUniqueAccounts(t *testing.T) {
	date := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	account := uuid.New()
	base := CustomerReceiptCommand{
		TotalCents: 1000, Currency: "ARS", EffectiveOn: "2026-12-31", Description: "Payment",
		Settlements: []ReceiptPart{{Medium: "money_account", AccountID: account, CashAmountCents: 1000, CashCurrency: "ARS", SettlementAmountCents: 1000, SettlementCurrency: "ARS"}},
	}
	if fields := validateReceipt(base, date, "2027-01-01"); len(fields) != 0 {
		t.Fatalf("settlements equal to total rejected: %v", fields)
	}

	under := base
	under.TotalCents = 1001
	if fields := validateReceipt(under, date, "2027-01-01"); fields["settlements"] == "" {
		t.Fatalf("settlements below total accepted: %v", fields)
	}
	over := base
	over.TotalCents = 999
	if fields := validateReceipt(over, date, "2027-01-01"); fields["settlements"] == "" {
		t.Fatalf("settlements above total accepted: %v", fields)
	}

	duplicate := base
	duplicate.TotalCents = 2000
	duplicate.Settlements = append(duplicate.Settlements, base.Settlements[0])
	if fields := validateReceipt(duplicate, date, "2027-01-01"); fields["settlements.1.account_id"] == "" {
		t.Fatalf("duplicate cash account accepted: %v", fields)
	}
}

// T-007-B101 (R4, Q2): same-currency settlements must preserve exact cents;
// cross-currency settlements accept only the explicit ARS/USD pair.
func TestValidateReceiptSettlementCurrencyAmounts(t *testing.T) {
	date := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	input := CustomerReceiptCommand{
		TotalCents: 1000, Currency: "ARS", EffectiveOn: "2026-12-31", Description: "Payment",
		Settlements: []ReceiptPart{{Medium: "money_account", AccountID: uuid.New(), CashAmountCents: 999, CashCurrency: "ARS", SettlementAmountCents: 1000, SettlementCurrency: "ARS"}},
	}
	if fields := validateReceipt(input, date, "2027-01-01"); fields["settlements.0.settlement"] == "" {
		t.Fatalf("same-currency amount mismatch accepted: %v", fields)
	}

	input.Currency = "USD"
	input.Settlements[0].CashCurrency = "EUR"
	input.Settlements[0].SettlementCurrency = "USD"
	input.Settlements[0].CashAmountCents = 1000
	input.Settlements[0].SettlementAmountProvided = true
	if fields := validateReceipt(input, date, "2027-01-01"); fields["settlements.0.cash.currency"] == "" {
		t.Fatalf("unsupported cross-currency pair accepted: %v", fields)
	}
}
