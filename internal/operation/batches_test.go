package operation

import (
	"testing"

	"github.com/google/uuid"
)

// T-006-B101 (A10, Q3): operation references are deduplicated and split into bounded batches.
func TestBatchIDsDeduplicatesAndLimitsQueries(t *testing.T) {
	ids := make([]uuid.UUID, 1001)
	for i := range ids {
		ids[i] = uuid.New()
	}
	ids = append(ids, ids[0])
	batches := BatchIDs(ids)
	if len(batches) != 2 || len(batches[0]) != 1000 || len(batches[1]) != 1 {
		t.Fatalf("batch sizes = %d/%d, want 1000/1", len(batches[0]), len(batches[1]))
	}
	if len(BatchIDs(nil)) != 0 {
		t.Fatal("empty ids should produce no query batch")
	}
}
