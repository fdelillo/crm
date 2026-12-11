//go:build bench

package perfbench_test

import (
	"testing"
	"time"
)

// T-004-B603 (004/NFR-001, plan §13): the rule fixed in tasks.md before measuring, with no tolerance: the three operations, 200
// measured requests each, p95 at most 300 ms.
func TestProjectBaselineDecisionRule(t *testing.T) {
	full := map[string]int{"list_search": 200, "sheet": 200, "stage_change": 200}
	for _, tc := range []struct {
		name    string
		p95     map[string]float64
		samples map[string]int
		want    bool
	}{
		{"all hold", map[string]float64{"list_search": 12, "sheet": 8, "stage_change": 30}, full, true},
		{"at the limit", map[string]float64{"list_search": 300, "sheet": 300, "stage_change": 300}, full, true},
		{"one over 300 ms", map[string]float64{"list_search": 300.001, "sheet": 8, "stage_change": 30}, full, false},
		{"an operation is missing", map[string]float64{"list_search": 12, "sheet": 8}, full, false},
		{"fewer than 200 samples", map[string]float64{"list_search": 12, "sheet": 8, "stage_change": 30},
			map[string]int{"list_search": 200, "sheet": 199, "stage_change": 200}, false},
		{"no measurement is not a pass", nil, nil, false},
	} {
		if got := projectBaselineVerdict(tc.p95, tc.samples); got != tc.want {
			t.Errorf("%s: pass=%t, want %t", tc.name, got, tc.want)
		}
	}
	// The p95 of 200 values is the 190th of them in order (nearest rank), as plan §13 says.
	values := make([]time.Duration, 200)
	for i := range values {
		values[i] = time.Duration(200-i) * time.Millisecond
	}
	if got := summarize(values); got.Samples != 200 || got.P95MS != 190 || got.P50MS != 100 || got.MaxMS != 200 {
		t.Fatalf("summarize = %+v, want p50 100, p95 190 and max 200", got)
	}
}
