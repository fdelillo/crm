package operation

import "github.com/google/uuid"

const MaxReferenceBatch = 1000

// BatchIDs removes duplicate identifiers while preserving request order, then caps each query at 1,000 ids.
func BatchIDs(ids []uuid.UUID) [][]uuid.UUID {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[uuid.UUID]struct{}, len(ids))
	unique := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	batches := make([][]uuid.UUID, 0, (len(unique)+MaxReferenceBatch-1)/MaxReferenceBatch)
	for start := 0; start < len(unique); start += MaxReferenceBatch {
		end := min(start+MaxReferenceBatch, len(unique))
		batches = append(batches, unique[start:end])
	}
	return batches
}
