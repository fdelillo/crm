package references

import (
	"bytes"
	"errors"
	"slices"

	"github.com/google/uuid"
)

var ErrTooManyLabelIDs = errors.New("references: too many label ids")

type PartyLabel struct {
	ID       uuid.UUID
	Name     string
	Archived bool
}

type ProjectLabel struct {
	ID       uuid.UUID
	Number   string
	Name     string
	Archived bool
}

type CostProject struct {
	ID       uuid.UUID
	Number   string
	Currency string
	Archived bool
}

func UniqueIDs(ids []uuid.UUID) ([]uuid.UUID, error) {
	if len(ids) > 1000 {
		return nil, ErrTooManyLabelIDs
	}
	unique := slices.Clone(ids)
	slices.SortFunc(unique, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
	return slices.Compact(unique), nil
}
