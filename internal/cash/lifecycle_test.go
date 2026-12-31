package cash

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// T-006-B301 (M1–M3): transfer validation preserves the two supplied money values and rejects invalid account pairs.
func TestValidateTransferRequiresDistinctMatchingAccountsAndEqualSameCurrencyAmounts(t *testing.T) {
	a := AccountSnapshot{ID: uuid.New(), Type: AccountBank, Currency: CurrencyARS}
	b := AccountSnapshot{ID: uuid.New(), Type: AccountWallet, Currency: CurrencyARS}
	valid := TransferCommand{SourceAccountID: a.ID, DestinationAccountID: b.ID,
		SourceAmount: Money{AmountCents: 500, Currency: "ARS"}, DestinationAmount: Money{AmountCents: 500, Currency: "ARS"}}
	if fields := ValidateTransfer(valid, a, b); len(fields) != 0 {
		t.Fatalf("valid same-currency transfer fields = %v", fields)
	}
	valid.DestinationAccountID = a.ID
	if fields := ValidateTransfer(valid, a, b); fields["destination_account_id"] != "invalid_value" {
		t.Fatalf("same-account fields = %v", fields)
	}
	valid.DestinationAccountID = b.ID
	valid.DestinationAmount.AmountCents++
	if fields := ValidateTransfer(valid, a, b); fields["destination_amount"] != "currency_mismatch" {
		t.Fatalf("unequal same-currency fields = %v", fields)
	}
	b.Currency = CurrencyUSD
	valid.DestinationAmount = Money{AmountCents: 700, Currency: "USD"}
	if fields := ValidateTransfer(valid, a, b); len(fields) != 0 {
		t.Fatalf("valid cross-currency transfer should preserve both supplied amounts, got %v", fields)
	}
	b.ArchivedAt = ptrTime(time.Now())
	if fields := ValidateTransfer(valid, a, b); fields["destination_account_id"] != "invalid_state" {
		t.Fatalf("archived destination fields = %v; want invalid_state", fields)
	}
	b.ArchivedAt = nil
	b.Type = AccountType("third_party_checks")
	if fields := ValidateTransfer(valid, a, b); fields["destination_account_id"] != "invalid_state" {
		t.Fatalf("special destination fields = %v; want invalid_state", fields)
	}
	b.Type = AccountBank
	a.Type = AccountType("own_checks_pending")
	if fields := ValidateTransfer(valid, a, b); fields["source_account_id"] != "invalid_state" {
		t.Fatalf("special source fields = %v; want invalid_state", fields)
	}
}

// T-006-B301 (M5–M7): regular account updates cannot mutate history and revision commands require a safe revision.
func TestNormalizeAccountUpdateRequiresChangeAndRejectsSystemFields(t *testing.T) {
	if _, fields := NormalizeAccountUpdate(AccountUpdateCommand{ExpectedRevision: 1}); fields["name"] != "required" {
		t.Fatalf("empty patch fields = %v", fields)
	}
	if _, fields := NormalizeAccountUpdate(AccountUpdateCommand{Name: ptrString("Caja"), Type: ptrType(AccountType("third_party_checks")), ExpectedRevision: 1}); fields["type"] != "invalid_value" {
		t.Fatalf("reserved account type fields = %v", fields)
	}
	if _, fields := NormalizeAccountUpdate(AccountUpdateCommand{Name: ptrString(" Banco "), ExpectedRevision: 1}); len(fields) != 0 {
		t.Fatalf("valid rename fields = %v", fields)
	}
	if normalized, fields := NormalizeAccountUpdate(AccountUpdateCommand{ExpectedRevision: 1, Type: ptrType(AccountCash)}); len(fields) != 0 || normalized.Type == nil || *normalized.Type != AccountCash {
		t.Fatalf("regular account cash type update = %+v, %v; want accepted", normalized, fields)
	}
	if _, fields := NormalizeAccountUpdate(AccountUpdateCommand{ExpectedRevision: MaxSafeAmount + 1, Name: ptrString("Banco")}); fields["expected_revision"] != "invalid_value" {
		t.Fatalf("unsafe expected revision fields = %v; want validation failure", fields)
	}
}

func ptrString(value string) *string         { return &value }
func ptrType(value AccountType) *AccountType { return &value }
func ptrTime(value time.Time) *time.Time     { return &value }
