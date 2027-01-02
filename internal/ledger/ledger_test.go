package ledger

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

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
	tests := []struct {
		name  string
		input OpeningCommand
		field string
	}{
		{"valid customer", base, ""},
		{"employee rejected by role", func() OpeningCommand { v := base; v.Role = party.RoleEmployee; return v }(), "role"},
		{"future local date", func() OpeningCommand { v := base; v.EffectiveOn = "2027-01-01"; return v }(), "effective_on"},
		{"residual not confirmed", func() OpeningCommand { v := base; v.ConfirmResidual = false; return v }(), "confirm_residual"},
		{"zero balance", func() OpeningCommand { v := base; v.BalanceCents = 0; return v }(), "balance.amount_cents"},
		{"positive customer balance", func() OpeningCommand { v := base; v.BalanceCents = 500; return v }(), ""},
		{"negative supplier balance", func() OpeningCommand { v := base; v.Role = party.RoleSupplier; v.BalanceCents = -500; return v }(), ""},
		{"opening amount below safe range", func() OpeningCommand { v := base; v.BalanceCents = -MaxSafeAmountCents - 1; return v }(), "balance.amount_cents"},
		{"opening amount above safe range", func() OpeningCommand { v := base; v.BalanceCents = MaxSafeAmountCents + 1; return v }(), "balance.amount_cents"},
		{"unsupported currency", func() OpeningCommand { v := base; v.Currency = "EUR"; return v }(), "balance.currency"},
		{"empty currency", func() OpeningCommand { v := base; v.Currency = ""; return v }(), "balance.currency"},
		{"invalid description", func() OpeningCommand { v := base; v.Description = "\x00"; return v }(), "description"},
		{"description exactly at limit", func() OpeningCommand { v := base; v.Description = strings.Repeat("x", 2000); return v }(), ""},
		{"description beyond limit before trimming", func() OpeningCommand {
			v := base
			v.Description = strings.Repeat(" ", 10) + strings.Repeat("x", 2000)
			return v
		}(), "description"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := validateOpeningInput(tc.input, now)
			if tc.field == "" && got != nil {
				t.Fatalf("validation = %#v, want valid", got)
			}
			if tc.field != "" && got[tc.field] == "" {
				t.Fatalf("validation = %#v, want field %q", got, tc.field)
			}
		})
	}
}

// T-007-B101 (R11): opening validation uses the company's local calendar date at midnight.
func TestOpeningValidationUsesLocalDateAcrossMidnight(t *testing.T) {
	location := time.FixedZone("UTC-3", -3*60*60)
	now := time.Date(2027, 1, 1, 2, 0, 0, 0, time.UTC).In(location) // 2026-12-31 23:00 local
	base := OpeningCommand{RequestID: uuid.New(), PartyID: uuid.New(), Role: party.RoleCustomer, BalanceCents: 500,
		Currency: "ARS", EffectiveOn: "2026-12-31", Description: "Residual previo", ConfirmResidual: true}
	if fields := validateOpeningInput(base, now); len(fields) != 0 {
		t.Fatalf("opening dated today locally rejected at UTC midnight: %v", fields)
	}
	base.EffectiveOn = "2027-01-01"
	if fields := validateOpeningInput(base, now); fields["effective_on"] == "" {
		t.Fatalf("opening dated tomorrow locally accepted at UTC midnight: %v", fields)
	}
}

// T-007-B101 (R13/R14): opening requires both contract permissions; Operator has neither.
func TestOpeningPermissionRequirements(t *testing.T) {
	for _, role := range []authz.Role{authz.RoleAdmin, authz.RoleOperator} {
		got := authz.Can(role, authz.PartyFinancesManage) && authz.Can(role, authz.FinancialOperationsManage)
		want := role == authz.RoleAdmin
		if got != want {
			t.Errorf("opening permissions for %s = %t, want %t", role, got, want)
		}
	}
}

// T-007-B101 (R17): the public customer summary never serializes supplier-only opening debt.
func TestCustomerSummaryOmitsOpeningPayables(t *testing.T) {
	body, err := (LedgerSummary{PartyID: uuid.New(), Role: party.RoleCustomer, Balances: []LedgerBalance{}, OpeningPayables: []OpeningPayable{{OpeningID: uuid.New()}}}).MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "opening_payables") {
		t.Fatalf("customer summary exposed private opening payables: %s", body)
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
