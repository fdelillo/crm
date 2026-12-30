package cash

import (
	"bytes"
	"context"
	"fmt"
	"sort"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

func (s *Service) partyLabelsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]PartyLabel, error) {
	unique := uniqueLabelIDs(ids)
	labels := make(map[uuid.UUID]PartyLabel, len(unique))
	for start := 0; start < len(unique); start += 1000 {
		end := min(start+1000, len(unique))
		batch, err := s.labels.Parties.PartyLabelsInTx(ctx, tx, tenantID, unique[start:end])
		if err != nil {
			return nil, fmt.Errorf("party labels: %w", err)
		}
		for _, label := range batch {
			labels[label.ID] = label
		}
	}
	return labels, nil
}

func (s *Service) projectLabelsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]ProjectLabel, error) {
	unique := uniqueLabelIDs(ids)
	labels := make(map[uuid.UUID]ProjectLabel, len(unique))
	for start := 0; start < len(unique); start += 1000 {
		end := min(start+1000, len(unique))
		batch, err := s.labels.Projects.ProjectLabelsInTx(ctx, tx, tenantID, unique[start:end])
		if err != nil {
			return nil, fmt.Errorf("project labels: %w", err)
		}
		for _, label := range batch {
			labels[label.ID] = label
		}
	}
	return labels, nil
}

func uniqueLabelIDs(ids []uuid.UUID) []uuid.UUID {
	unique := make([]uuid.UUID, 0, len(ids))
	seen := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	sort.Slice(unique, func(i, j int) bool { return bytes.Compare(unique[i][:], unique[j][:]) < 0 })
	return unique
}
