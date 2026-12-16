package project

import (
	"context"
	"expvar"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
)

type noCompanies struct{}

func (noCompanies) CompanyIDs(context.Context) ([]uuid.UUID, error) { return nil, nil }

// T-004-B609 (case 15; ADR-037 §1, §7): the task is registered under its name, runs every hour, and is never built without the list
// of companies.
func TestAttachmentCleanupSweepIdentity(t *testing.T) {
	sweep := (&Service{}).AttachmentCleanupSweep(noCompanies{})
	if sweep.Name() != "attachment_cleanup_sweep" || sweep.Every() != time.Hour {
		t.Fatalf("Name=%q Every=%s", sweep.Name(), sweep.Every())
	}
	defer func() {
		if recover() == nil {
			t.Fatal("a sweep without a directory of companies was built")
		}
	}()
	(&Service{}).AttachmentCleanupSweep(nil)
}

// T-004-B609 (case 10; ADR-037 §7): the order in which the companies are visited is a pure function of the list and of where the
// last cut left the cursor.
func TestAttachmentCleanupVisitOrder(t *testing.T) {
	a, b, c := uuid.MustParse("00000000-0000-0000-0000-00000000000a"), uuid.MustParse("00000000-0000-0000-0000-00000000000c"), uuid.MustParse("00000000-0000-0000-0000-00000000000e")
	between := uuid.MustParse("00000000-0000-0000-0000-00000000000d") // does not exist; the first id above it is c
	above := uuid.MustParse("ffffffff-ffff-ffff-ffff-ffffffffffff")
	for _, tc := range []struct {
		name   string
		ids    []uuid.UUID
		cursor *uuid.UUID
		want   []uuid.UUID
	}{
		{"no cursor starts at the first", []uuid.UUID{a, b, c}, nil, []uuid.UUID{a, b, c}},
		{"a cursor starts there and wraps", []uuid.UUID{a, b, c}, &b, []uuid.UUID{b, c, a}},
		{"a cursor that no longer exists starts at the first id above it", []uuid.UUID{a, b, c}, &between, []uuid.UUID{c, a, b}},
		{"a cursor above every id wraps to the first", []uuid.UUID{a, b, c}, &above, []uuid.UUID{a, b, c}},
		{"no companies", nil, &b, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := visitOrder(tc.ids, tc.cursor); !slices.Equal(got, tc.want) {
				t.Fatalf("visitOrder = %v, want %v", got, tc.want)
			}
		})
	}
}

// T-004-B609 (case 10; ADR-037 §7): after the deleting was cut in a company, the next pass starts with the company that follows it,
// and the company of the cut goes last.
func TestAttachmentCleanupNextStart(t *testing.T) {
	a, b, c := uuid.MustParse("00000000-0000-0000-0000-00000000000a"), uuid.MustParse("00000000-0000-0000-0000-00000000000b"), uuid.MustParse("00000000-0000-0000-0000-00000000000c")
	for _, tc := range []struct {
		name string
		cut  uuid.UUID
		want uuid.UUID
	}{{"the middle", b, c}, {"the last wraps to the first", c, a}, {"the first", a, b}} {
		t.Run(tc.name, func(t *testing.T) {
			if got := nextStart([]uuid.UUID{a, b, c}, tc.cut); got != tc.want {
				t.Fatalf("nextStart = %s, want %s", got, tc.want)
			}
		})
	}
}

// T-004-B610 (case 8; ADR-037 §8): a process that has just started publishes the four keys of the counter in 0 and the gauges in -1.
// The counters are of the process and other tests add to them, so the check runs in a process of its own.
// The variable names the process that started it: one inherited from the environment does not skip the new process.
func TestAttachmentCleanupMetricsOfAFreshProcess(t *testing.T) {
	const child = "CRM_TEST_FRESH_CLEANUP_METRICS"
	if os.Getenv(child) != strconv.Itoa(os.Getppid()) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestAttachmentCleanupMetricsOfAFreshProcess$", "-test.count=1")
		cmd.Env = append(os.Environ(), child+"="+strconv.Itoa(os.Getpid()))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("a fresh process: %v\n%s", err, out)
		}
		return
	}
	for name, want := range map[string]string{
		"attachment_cleanup_sweep_total":            `{"cleaned": 0, "company_failed": 0, "delete_failed": 0, "record_failed": 0}`,
		"attachment_cleanup_pending":                "-1",
		"attachment_cleanup_oldest_pending_seconds": "-1",
	} {
		if v := expvar.Get(name); v == nil || v.String() != want {
			t.Errorf("%s = %v, want %s", name, v, want)
		}
	}
}
