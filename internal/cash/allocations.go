package cash

import (
	"errors"
	"strconv"

	"github.com/google/uuid"
)

var ErrInvalidAllocations = errors.New("cash: invalid expense allocations")

type AllocationInput struct {
	ProjectID   uuid.UUID `json:"project_id"`
	Amount      Money     `json:"amount,omitempty"`
	BasisPoints int32     `json:"basis_points,omitempty"`
}

type MaterializedAllocation struct {
	ProjectID   uuid.UUID
	Amount      Money
	Mode        string
	BasisPoints *int32
}

// MaterializeAllocations computes the original expense cost in its source currency.
func MaterializeAllocations(expenseCents int64, currency Currency, inputs []AllocationInput) ([]MaterializedAllocation, error) {
	out, _, err := MaterializeAllocationsWithField(expenseCents, currency, inputs)
	return out, err
}

// MaterializeAllocationsWithField identifies the row field responsible for a rejected allocation set.
func MaterializeAllocationsWithField(expenseCents int64, currency Currency, inputs []AllocationInput) ([]MaterializedAllocation, string, error) {
	if expenseCents < 1 || expenseCents > MaxSafeAmount || !validCurrency(string(currency)) || len(inputs) > 100 {
		return nil, "", ErrInvalidAllocations
	}
	if len(inputs) == 0 {
		return []MaterializedAllocation{}, "", nil
	}
	mode := ""
	seen := make(map[uuid.UUID]struct{}, len(inputs))
	var bpsSum int64
	var amountSum int64
	out := make([]MaterializedAllocation, 0, len(inputs))
	for i, input := range inputs {
		field := "allocations." + strconv.Itoa(i) + "."
		if input.ProjectID == uuid.Nil {
			return nil, field + "project_id", ErrInvalidAllocations
		}
		if _, exists := seen[input.ProjectID]; exists {
			return nil, field + "project_id", ErrInvalidAllocations
		}
		seen[input.ProjectID] = struct{}{}
		currentMode := "amount"
		if input.BasisPoints != 0 {
			currentMode = "percentage"
		}
		if mode == "" {
			mode = currentMode
		} else if mode != currentMode {
			if currentMode == "percentage" {
				return nil, field + "basis_points", ErrInvalidAllocations
			}
			return nil, field + "amount", ErrInvalidAllocations
		}
		var allocationCents int64
		var points *int32
		if currentMode == "percentage" {
			if input.Amount.AmountCents != 0 || input.Amount.Currency != "" || input.BasisPoints < 1 || input.BasisPoints > 10000 {
				return nil, field + "basis_points", ErrInvalidAllocations
			}
			bpsSum += int64(input.BasisPoints)
			if bpsSum > 10000 {
				return nil, field + "basis_points", ErrInvalidAllocations
			}
			q, r := expenseCents/10000, expenseCents%10000
			allocationCents = q*int64(input.BasisPoints) + (r*int64(input.BasisPoints)+5000)/10000
			bp := input.BasisPoints
			points = &bp
		} else {
			if input.BasisPoints != 0 || input.Amount.Currency != string(currency) || input.Amount.AmountCents < 1 || input.Amount.AmountCents > MaxSafeAmount {
				return nil, field + "amount", ErrInvalidAllocations
			}
			allocationCents = input.Amount.AmountCents
		}
		if allocationCents < 1 || allocationCents > MaxSafeAmount || amountSum > expenseCents-allocationCents {
			if currentMode == "percentage" {
				return nil, field + "basis_points", ErrInvalidAllocations
			}
			return nil, field + "amount", ErrInvalidAllocations
		}
		amountSum += allocationCents
		out = append(out, MaterializedAllocation{ProjectID: input.ProjectID, Amount: Money{AmountCents: allocationCents, Currency: string(currency)}, Mode: currentMode, BasisPoints: points})
	}
	return out, "", nil
}
