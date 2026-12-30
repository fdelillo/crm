package cash

import (
	"errors"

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
	if expenseCents < 1 || expenseCents > MaxSafeAmount || !validCurrency(string(currency)) || len(inputs) > 100 {
		return nil, ErrInvalidAllocations
	}
	if len(inputs) == 0 {
		return []MaterializedAllocation{}, nil
	}
	mode := ""
	seen := make(map[uuid.UUID]struct{}, len(inputs))
	var bpsSum int64
	var amountSum int64
	out := make([]MaterializedAllocation, 0, len(inputs))
	for _, input := range inputs {
		if input.ProjectID == uuid.Nil {
			return nil, ErrInvalidAllocations
		}
		if _, exists := seen[input.ProjectID]; exists {
			return nil, ErrInvalidAllocations
		}
		seen[input.ProjectID] = struct{}{}
		currentMode := "amount"
		if input.BasisPoints != 0 {
			currentMode = "percentage"
		}
		if mode == "" {
			mode = currentMode
		} else if mode != currentMode {
			return nil, ErrInvalidAllocations
		}
		var allocationCents int64
		var points *int32
		if currentMode == "percentage" {
			if input.Amount.AmountCents != 0 || input.Amount.Currency != "" || input.BasisPoints < 1 || input.BasisPoints > 10000 {
				return nil, ErrInvalidAllocations
			}
			bpsSum += int64(input.BasisPoints)
			if bpsSum > 10000 {
				return nil, ErrInvalidAllocations
			}
			q, r := expenseCents/10000, expenseCents%10000
			allocationCents = q*int64(input.BasisPoints) + (r*int64(input.BasisPoints)+5000)/10000
			bp := input.BasisPoints
			points = &bp
		} else {
			if input.BasisPoints != 0 || input.Amount.Currency != string(currency) || input.Amount.AmountCents < 1 || input.Amount.AmountCents > MaxSafeAmount {
				return nil, ErrInvalidAllocations
			}
			allocationCents = input.Amount.AmountCents
		}
		if allocationCents < 1 || allocationCents > MaxSafeAmount || amountSum > expenseCents-allocationCents {
			return nil, ErrInvalidAllocations
		}
		amountSum += allocationCents
		out = append(out, MaterializedAllocation{ProjectID: input.ProjectID, Amount: Money{AmountCents: allocationCents, Currency: string(currency)}, Mode: currentMode, BasisPoints: points})
	}
	return out, nil
}
