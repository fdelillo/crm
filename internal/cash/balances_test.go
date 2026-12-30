package cash

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

// T-006-B101 (A5, A6, A12, Q8, ADR-043): balances ignore voided/future movements and reject an overflowing chronological prefix.
func TestCalculateBalanceUsesCurrentValidityAndChecksEveryPrefix(t *testing.T) {
	day := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	accountID, liveID, voidID, futureID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	movements := []Movement{
		{ID: uuid.New(), OperationID: liveID, AccountID: accountID, Direction: DirectionIn, Amount: Money{AmountCents: 900, Currency: "ARS"}, EffectiveOn: day},
		{ID: uuid.New(), OperationID: voidID, AccountID: accountID, Direction: DirectionOut, Amount: Money{AmountCents: 500, Currency: "ARS"}, EffectiveOn: day.AddDate(0, 0, 1)},
		{ID: uuid.New(), OperationID: futureID, AccountID: accountID, Direction: DirectionIn, Amount: Money{AmountCents: 700, Currency: "ARS"}, EffectiveOn: day.AddDate(0, 0, 2)},
	}
	asOf := day
	got, err := CalculateBalance(accountID, "ARS", movements, map[uuid.UUID]bool{liveID: false, voidID: true, futureID: false}, &asOf)
	if err != nil || got.Current.AmountCents != 900 {
		t.Fatalf("balance = %+v, %v; want 900 ARS", got, err)
	}
	asOf = day.AddDate(0, 0, 2)
	got, err = CalculateBalance(accountID, "ARS", movements, map[uuid.UUID]bool{liveID: false, voidID: true, futureID: false}, &asOf)
	if err != nil || got.Current.AmountCents != 1600 {
		t.Fatalf("voided balance = %+v, %v; want 1600 ARS", got, err)
	}
	tooLarge := []Movement{
		{ID: uuid.New(), OperationID: uuid.New(), AccountID: accountID, Direction: DirectionIn, Amount: Money{AmountCents: MaxSafeAmount, Currency: "ARS"}, EffectiveOn: day},
		{ID: uuid.New(), OperationID: uuid.New(), AccountID: accountID, Direction: DirectionIn, Amount: Money{AmountCents: 1, Currency: "ARS"}, EffectiveOn: day.AddDate(0, 0, 1)},
		{ID: uuid.New(), OperationID: uuid.New(), AccountID: accountID, Direction: DirectionOut, Amount: Money{AmountCents: 1, Currency: "ARS"}, EffectiveOn: day.AddDate(0, 0, 2)},
	}
	validity := map[uuid.UUID]bool{}
	for _, movement := range tooLarge {
		validity[movement.OperationID] = false
	}
	if _, err := CalculateBalance(accountID, "ARS", tooLarge, validity, nil); !errors.Is(err, ErrAmountOutOfRange) {
		t.Fatalf("overflowing prefix error = %v, want ErrAmountOutOfRange", err)
	}
}

// T-006-B201 (C1, C6): a retroactive posting must be evaluated at its effective date, even if a later outflow restores the current total.
func TestCalculateBalanceRejectsUnsafeRetroactivePrefix(t *testing.T) {
	accountID := uuid.New()
	day1 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	operation1, retroactive, later := uuid.New(), uuid.New(), uuid.New()
	movements := []Movement{
		{ID: uuid.New(), OperationID: operation1, AccountID: accountID, Direction: DirectionIn, Amount: Money{AmountCents: MaxSafeAmount, Currency: "ARS"}, EffectiveOn: day1},
		{ID: uuid.New(), OperationID: retroactive, AccountID: accountID, Direction: DirectionIn, Amount: Money{AmountCents: 1, Currency: "ARS"}, EffectiveOn: day1.AddDate(0, 0, 1)},
		{ID: uuid.New(), OperationID: later, AccountID: accountID, Direction: DirectionOut, Amount: Money{AmountCents: MaxSafeAmount, Currency: "ARS"}, EffectiveOn: day1.AddDate(0, 0, 2)},
	}
	validity := map[uuid.UUID]bool{operation1: false, retroactive: false, later: false}
	if _, err := CalculateBalance(accountID, "ARS", movements, validity, nil); !errors.Is(err, ErrAmountOutOfRange) {
		t.Fatalf("retroactive overflow error=%v, want ErrAmountOutOfRange", err)
	}
}
