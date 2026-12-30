package cash

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// T-006-B201 (C4, C6, C7, C8): allocation materialization is exact, uniform-mode and bounded by its source expense.
func TestMaterializeAllocations(t *testing.T) {
	projectA, projectB := uuid.New(), uuid.New()
	many := make([]AllocationInput, 100)
	for i := range many {
		many[i] = AllocationInput{ProjectID: uuid.New(), Amount: Money{AmountCents: 1, Currency: "ARS"}}
	}
	tooMany := append(append([]AllocationInput{}, many...), AllocationInput{ProjectID: uuid.New(), Amount: Money{AmountCents: 1, Currency: "ARS"}})
	for _, tc := range []struct {
		name    string
		amount  int64
		input   []AllocationInput
		want    []int64
		wantErr error
	}{
		{name: "empty", amount: 101, input: []AllocationInput{}, want: []int64{}},
		{name: "percentage rounds half up", amount: 101, input: []AllocationInput{{ProjectID: projectA, BasisPoints: 5000}, {ProjectID: projectB, BasisPoints: 4900}}, want: []int64{51, 49}},
		{name: "amounts sum exactly", amount: 101, input: []AllocationInput{{ProjectID: projectA, Amount: Money{AmountCents: 51, Currency: "ARS"}}, {ProjectID: projectB, Amount: Money{AmountCents: 50, Currency: "ARS"}}}, want: []int64{51, 50}},
		{name: "rounding exceeds source", amount: 101, input: []AllocationInput{{ProjectID: projectA, BasisPoints: 5000}, {ProjectID: projectB, BasisPoints: 5000}}, wantErr: ErrInvalidAllocations},
		{name: "zero rounded share", amount: 1, input: []AllocationInput{{ProjectID: projectA, BasisPoints: 1}}, wantErr: ErrInvalidAllocations},
		{name: "mixed mode", amount: 101, input: []AllocationInput{{ProjectID: projectA, BasisPoints: 1000}, {ProjectID: projectB, Amount: Money{AmountCents: 10, Currency: "ARS"}}}, wantErr: ErrInvalidAllocations},
		{name: "duplicate project", amount: 101, input: []AllocationInput{{ProjectID: projectA, Amount: Money{AmountCents: 10, Currency: "ARS"}}, {ProjectID: projectA, Amount: Money{AmountCents: 10, Currency: "ARS"}}}, wantErr: ErrInvalidAllocations},
		{name: "100 allocations allowed", amount: 100, input: many, want: func() []int64 {
			values := make([]int64, 100)
			for i := range values {
				values[i] = 1
			}
			return values
		}()},
		{name: "101 allocations rejected", amount: 101, input: tooMany, wantErr: ErrInvalidAllocations},
		{name: "zero amount rejected", amount: 101, input: []AllocationInput{{ProjectID: projectA, Amount: Money{Currency: "ARS"}}}, wantErr: ErrInvalidAllocations},
		{name: "amount over source rejected", amount: 101, input: []AllocationInput{{ProjectID: projectA, Amount: Money{AmountCents: 102, Currency: "ARS"}}}, wantErr: ErrInvalidAllocations},
		{name: "amount currency mismatch rejected", amount: 101, input: []AllocationInput{{ProjectID: projectA, Amount: Money{AmountCents: 1, Currency: "USD"}}}, wantErr: ErrInvalidAllocations},
		{name: "percentage sum over 100 percent rejected", amount: 101, input: []AllocationInput{{ProjectID: projectA, BasisPoints: 6000}, {ProjectID: projectB, BasisPoints: 5000}}, wantErr: ErrInvalidAllocations},
		{name: "unsafe percent", amount: MaxSafeAmount, input: []AllocationInput{{ProjectID: projectA, BasisPoints: 10000}}, want: []int64{MaxSafeAmount}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := MaterializeAllocations(tc.amount, Currency("ARS"), tc.input)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("error = %v; want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil || len(got) != len(tc.want) {
				t.Fatalf("got=%+v err=%v", got, err)
			}
			for i := range got {
				if got[i].Amount.AmountCents != tc.want[i] {
					t.Fatalf("allocation %d = %d; want %d", i, got[i].Amount.AmountCents, tc.want[i])
				}
			}
		})
	}
}
