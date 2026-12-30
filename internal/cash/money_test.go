package cash

import (
	"encoding/json"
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

// T-006-B105 (A6, Q8): aggregate totals validate only the final safe result.
func TestSumSignedAmountsChecksFinalTotal(t *testing.T) {
	got, err := SumSignedAmounts([]int64{MaxSafeAmount, 1, -1})
	if err != nil || got != MaxSafeAmount {
		t.Fatalf("SumSignedAmounts() = %d, %v; want %d, nil", got, err, MaxSafeAmount)
	}
	if _, err := SumSignedAmounts([]int64{MaxSafeAmount, 1}); !errors.Is(err, ErrAmountOutOfRange) {
		t.Fatalf("unsafe final sum error = %v; want ErrAmountOutOfRange", err)
	}
	for _, values := range [][]int64{{MaxSafeAmount, 1, -1}, {1, -1, MaxSafeAmount}, {-1, MaxSafeAmount, 1}} {
		if got, err := SumSignedAmounts(values); err != nil || got != MaxSafeAmount {
			t.Errorf("SumSignedAmounts(%v) = %d, %v; want %d, nil", values, got, err, MaxSafeAmount)
		}
	}
}

func TestMoneyJSONRejectsDuplicateKeysAndNullCurrency(t *testing.T) {
	for _, raw := range []string{
		`{"amount_cents":1,"amount_cents":2,"currency":"ARS"}`,
		`{"amount_cents":1,"currency":null}`,
	} {
		var got Money
		if err := json.Unmarshal([]byte(raw), &got); err == nil {
			t.Errorf("Unmarshal(%s) = %+v, nil; want strict JSON error", raw, got)
		}
	}
}
