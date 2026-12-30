package cash

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// T-006-B107 (A20–A22): label requests deduplicate ids and reject oversized batches before a provider query.
func TestUniqueLabelIDs(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	got, err := UniqueLabelIDs([]uuid.UUID{b, a, b})
	seen := map[uuid.UUID]bool{}
	for _, id := range got {
		seen[id] = true
	}
	if err != nil || len(got) != 2 || !seen[a] || !seen[b] {
		t.Fatalf("UniqueLabelIDs() = %v, %v; want each id once", got, err)
	}
	if got, err := UniqueLabelIDs(nil); err != nil || len(got) != 0 {
		t.Fatalf("empty labels = %v, %v", got, err)
	}
	tooMany := make([]uuid.UUID, 1001)
	for i := range tooMany {
		tooMany[i] = uuid.New()
	}
	if _, err := UniqueLabelIDs(tooMany); !errors.Is(err, ErrTooManyLabelIDs) {
		t.Fatalf("oversized batch error = %v; want ErrTooManyLabelIDs", err)
	}
}

func TestUniqueLabelIDsAcceptsExactlyOneThousand(t *testing.T) {
	ids := make([]uuid.UUID, 1000)
	for i := range ids {
		ids[i] = uuid.New()
	}
	got, err := UniqueLabelIDs(ids)
	if err != nil || len(got) != 1000 {
		t.Fatalf("UniqueLabelIDs(1000) = %d ids, %v; want 1000 ids", len(got), err)
	}
}
