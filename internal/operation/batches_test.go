package operation

import (
	"fmt"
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

// T-007-B103 (R12): ledger limits of 1,000 and 20,000 references preserve exact batch boundaries.
func TestBatchIDsAtLedgerHistoryLimits(t *testing.T) {
	for _, count := range []int{1000, 20000} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			ids := make([]uuid.UUID, count)
			for i := range ids {
				ids[i] = uuid.New()
			}
			batches := BatchIDs(ids)
			wantBatches := count / MaxReferenceBatch
			if len(batches) != wantBatches {
				t.Fatalf("batches=%d, want %d for %d ids", len(batches), wantBatches, count)
			}
			seen := 0
			for i, batch := range batches {
				if len(batch) != MaxReferenceBatch {
					t.Fatalf("batch %d size=%d, want %d", i+1, len(batch), MaxReferenceBatch)
				}
				seen += len(batch)
			}
			if seen != count {
				t.Fatalf("batched ids=%d, want %d", seen, count)
			}
		})
	}
}
