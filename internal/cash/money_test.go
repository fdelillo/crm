package cash

import (
	"errors"
	"testing"
)

// T-006-B101 (A3, A4, Q2, Q8, ADR-029): cash arithmetic accepts only exact safe integer money and a known currency.
func TestSignedMoneyAndCheckedBalanceRespectSafeRange(t *testing.T) {
	tests := []struct {
		name      string
		start     int64
		amount    int64
		direction Direction
		currency  string
		want      int64
		wantErr   error
	}{
		{"zero start plus one", 0, 1, DirectionIn, "ARS", 1, nil},
		{"negative balance", 0, 1, DirectionOut, "USD", -1, nil},
		{"maximum", 0, MaxSafeAmount, DirectionIn, "ARS", MaxSafeAmount, nil},
		{"positive overflow", MaxSafeAmount, 1, DirectionIn, "ARS", 0, ErrAmountOutOfRange},
		{"negative overflow", -MaxSafeAmount, 1, DirectionOut, "ARS", 0, ErrAmountOutOfRange},
		{"zero movement amount", 0, 0, DirectionIn, "ARS", 0, ErrInvalidMoney},
		{"unknown currency", 0, 1, DirectionIn, "EUR", 0, ErrInvalidMoney},
		{"unknown direction", 0, 1, Direction("sideways"), "ARS", 0, ErrInvalidMoney},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := AddMovement(tc.start, Money{AmountCents: tc.amount, Currency: tc.currency}, tc.direction)
			if !errors.Is(err, tc.wantErr) || (err == nil && got != tc.want) {
				t.Fatalf("AddMovement = %d, %v; want %d, %v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}

// T-006-B101 (A3, Q2): an opening is signed but still bounded by the safe range and an explicit currency.
func TestOpeningBalanceAcceptsSignedRangeOnly(t *testing.T) {
	for _, tc := range []struct {
		amount   int64
		currency string
		wantErr  bool
	}{{0, "ARS", false}, {MaxSafeAmount, "USD", false}, {-MaxSafeAmount, "ARS", false}, {MaxSafeAmount + 1, "ARS", true}, {-MaxSafeAmount - 1, "ARS", true}, {1, "EUR", true}} {
		if err := ValidateOpening(Money{AmountCents: tc.amount, Currency: tc.currency}); (err != nil) != tc.wantErr {
			t.Errorf("ValidateOpening(%+v) = %v, wantErr=%v", tc, err, tc.wantErr)
		}
	}
}
