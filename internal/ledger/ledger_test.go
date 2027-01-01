package ledger

import (
	"errors"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
	"time"
)

// T-007-B101 (R2–R5, INV-5/14/17): opening and settlement validation reject invalid signed/ranged facts.
func TestValidateOpening(t *testing.T) {
	tests := []struct {
		name     string
		role     party.Role
		cents    int64
		currency string
		wantErr  error
	}{
		{"customer positive", party.RoleCustomer, 1, "ARS", nil},
		{"supplier negative", party.RoleSupplier, -1, "USD", nil},
		{"zero", party.RoleCustomer, 0, "ARS", ErrInvalidOpening},
		{"employee", party.RoleEmployee, 1, "ARS", ErrInvalidOpening},
		{"out of range", party.RoleCustomer, MaxSafeAmountCents + 1, "ARS", ErrInvalidOpening},
		{"unknown currency", party.RoleCustomer, 1, "EUR", ErrInvalidOpening},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ValidateOpening(tc.role, tc.cents, tc.currency)
			if !errors.Is(got, tc.wantErr) {
				t.Fatalf("ValidateOpening() error = %v, want %v", got, tc.wantErr)
			}
		})
	}
}

func TestRequestIDCollisionIsRecognizedOnlyForCommandUniqueness(t *testing.T) {
	if !isRequestIDCollision(&db.ConstraintError{Constraint: "operation_commands_request_key", Err: db.ErrUniqueViolation}) {
		t.Fatal("operation command request collision was not recognized")
	}
	if isRequestIDCollision(&db.ConstraintError{Constraint: "party_ledgers_party_role_currency_key", Err: db.ErrUniqueViolation}) {
		t.Fatal("unrelated unique violation was treated as request collision")
	}
}

// T-007-B101 (R2/R13/R14, INV-17): opening command validation retains the role eligibility and local-date rules.
func TestValidateOpeningInput(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.FixedZone("UTC-3", -3*60*60))
	base := OpeningCommand{RequestID: uuid.New(), PartyID: uuid.New(), Role: party.RoleCustomer, BalanceCents: -500,
		Currency: "ARS", EffectiveOn: "2026-12-31", Description: "Residual previo", ConfirmResidual: true}
	active := party.RoleReference{PartyID: base.PartyID, Role: base.Role, RoleActive: true}
	tests := []struct {
		name  string
		input OpeningCommand
		ref   party.RoleReference
		field string
	}{
		{"valid customer", base, active, ""},
		{"employee rejected by role", func() OpeningCommand { v := base; v.Role = party.RoleEmployee; return v }(), party.RoleReference{PartyID: base.PartyID, Role: party.RoleEmployee, RoleActive: true}, "role"},
		{"inactive role", base, party.RoleReference{PartyID: base.PartyID}, "role"},
		{"future local date", func() OpeningCommand { v := base; v.EffectiveOn = "2027-01-01"; return v }(), active, "effective_on"},
		{"residual not confirmed", func() OpeningCommand { v := base; v.ConfirmResidual = false; return v }(), active, "confirm_residual"},
		{"zero balance", func() OpeningCommand { v := base; v.BalanceCents = 0; return v }(), active, "balance.amount_cents"},
		{"invalid description", func() OpeningCommand { v := base; v.Description = "\x00"; return v }(), active, "description"},
		{"description exactly at limit", func() OpeningCommand { v := base; v.Description = strings.Repeat("x", 2000); return v }(), active, ""},
		{"description beyond limit before trimming", func() OpeningCommand {
			v := base
			v.Description = strings.Repeat(" ", 10) + strings.Repeat("x", 2000)
			return v
		}(), active, "description"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := validateOpeningInput(tc.input, tc.ref, now)
			if tc.field == "" && got != nil {
				t.Fatalf("validation = %#v, want valid", got)
			}
			if tc.field != "" && got[tc.field] == "" {
				t.Fatalf("validation = %#v, want field %q", got, tc.field)
			}
		})
	}
}

func TestValidateSettlements(t *testing.T) {
	tests := []struct {
		name    string
		total   int64
		parts   []Settlement
		wantErr error
	}{
		{"same currency", 100, []Settlement{{AccountID: testUUID(1), CashCents: 100, CashCurrency: "ARS", LedgerCents: 100, LedgerCurrency: "ARS"}}, nil},
		{"different currency", 100, []Settlement{{AccountID: testUUID(1), CashCents: 110, CashCurrency: "USD", LedgerCents: 100, LedgerCurrency: "ARS"}}, nil},
		{"sum mismatch", 100, []Settlement{{AccountID: testUUID(1), CashCents: 100, CashCurrency: "ARS", LedgerCents: 99, LedgerCurrency: "ARS"}}, ErrInvalidSettlement},
		{"same currency mismatch", 100, []Settlement{{AccountID: testUUID(1), CashCents: 101, CashCurrency: "ARS", LedgerCents: 100, LedgerCurrency: "ARS"}}, ErrInvalidSettlement},
		{"duplicate account", 100, []Settlement{{AccountID: testUUID(1), CashCents: 50, CashCurrency: "ARS", LedgerCents: 50, LedgerCurrency: "ARS"}, {AccountID: testUUID(1), CashCents: 50, CashCurrency: "ARS", LedgerCents: 50, LedgerCurrency: "ARS"}}, ErrInvalidSettlement},
		{"too many", 21, repeatedSettlements(21), ErrInvalidSettlement},
		{"zero amount", 100, []Settlement{{AccountID: testUUID(1), CashCents: 0, CashCurrency: "ARS", LedgerCents: 100, LedgerCurrency: "ARS"}}, ErrInvalidSettlement},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ValidateSettlements(tc.total, "ARS", tc.parts)
			if !errors.Is(got, tc.wantErr) {
				t.Fatalf("ValidateSettlements() error = %v, want %v", got, tc.wantErr)
			}
		})
	}
}

func TestBalancesByCurrency(t *testing.T) {
	entries := []Entry{
		{Currency: "ARS", SignedCents: 500},
		{Currency: "ARS", SignedCents: -500},
		{Currency: "USD", SignedCents: -25},
		{Currency: "ARS", SignedCents: 10, Voided: true},
	}
	got, err := BalancesByCurrency(entries)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != (party.Balance{Currency: "USD", AmountCents: -25}) {
		t.Fatalf("BalancesByCurrency() = %#v, want only USD -25", got)
	}
}

func TestBalancesByCurrencyRejectsUnsafePrefixes(t *testing.T) {
	tests := []struct {
		name    string
		entries []Entry
	}{
		{"positive prefix", []Entry{{Currency: "ARS", SignedCents: MaxSafeAmountCents}, {Currency: "ARS", SignedCents: 1}, {Currency: "ARS", SignedCents: -1}}},
		{"negative prefix", []Entry{{Currency: "USD", SignedCents: -MaxSafeAmountCents}, {Currency: "USD", SignedCents: -1}, {Currency: "USD", SignedCents: 1}}},
		{"unknown currency", []Entry{{Currency: "EUR", SignedCents: 1}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := BalancesByCurrency(tc.entries); !errors.Is(err, ErrInvalidLedger) {
				t.Fatalf("BalancesByCurrency() error = %v, want %v", err, ErrInvalidLedger)
			}
		})
	}
}

func repeatedSettlements(n int) []Settlement {
	parts := make([]Settlement, n)
	for i := range parts {
		parts[i] = Settlement{AccountID: testUUID(byte(i + 1)), CashCents: 1, CashCurrency: "ARS", LedgerCents: 1, LedgerCurrency: "ARS"}
	}
	return parts
}

func testUUID(tail byte) uuid.UUID {
	var id uuid.UUID
	id[15] = tail
	return id
}
