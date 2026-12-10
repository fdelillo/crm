package project

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// T-004-B602 (004/plan §12.1): the outcome of an operation is a small closed set read from the status of its answer, so the
// counters say how each operation ends without a label per status code, tenant or id.
func TestOperationOutcomeOfStatus(t *testing.T) {
	for status, want := range map[int]string{
		200: "ok", 201: "ok", 204: "ok", 304: "ok",
		400: "rejected", 401: "rejected", 403: "rejected", 404: "rejected", 405: "rejected", 413: "rejected", 415: "rejected", 422: "rejected",
		409: "conflict",
		503: "unavailable",
		500: "error", 502: "error", 499: "error",
	} {
		if got := operationOutcome(status); got != want {
			t.Errorf("operationOutcome(%d) = %q, want %q", status, got, want)
		}
	}
}

// T-004-B602 (004/plan §12.1, §13, NFR-001): the duration of an operation falls in a bucket whose limits are the targets of the
// design (300 ms operational, 500 ms financial), each limit inside its own bucket.
func TestOperationDurationBucket(t *testing.T) {
	for d, want := range map[time.Duration]string{
		0: "le_100ms", 100 * time.Millisecond: "le_100ms", 100*time.Millisecond + 1: "le_300ms", 300 * time.Millisecond: "le_300ms",
		300*time.Millisecond + 1: "le_500ms", 500 * time.Millisecond: "le_500ms", 500*time.Millisecond + 1: "gt_500ms", time.Minute: "gt_500ms",
	} {
		if got := durationBucket(d); got != want {
			t.Errorf("durationBucket(%s) = %q, want %q", d, got, want)
		}
	}
}

// T-004-B602 (004/plan §12.1, DD-13): every route of the module has the name of its contract operation, one name per route; the
// names are the label of the counters, so none carries a path parameter. TestProjectRoutesAreNamedAfterTheirOperation (internal/app)
// compares them with the contract.
func TestOperationNamesAreOnePerRoute(t *testing.T) {
	if len(operationNames) != 28 {
		t.Fatalf("%d operation names, want the 28 operations of the contract", len(operationNames))
	}
	seen := map[string]string{}
	for route, name := range operationNames {
		if other, taken := seen[name]; taken {
			t.Errorf("%s and %s share the operation name %q", route, other, name)
		}
		seen[name] = route
		if name == "" || strings.ContainsAny(name, "{}/ ") {
			t.Errorf("%s has the operation name %q", route, name)
		}
	}
	if got, ok := OperationName(http.MethodPut, "/api/v1/projects/{projectId}/stage"); !ok || got != "moveProjectStage" {
		t.Fatalf("OperationName(PUT stage) = %q, %v", got, ok)
	}
	if _, ok := OperationName(http.MethodGet, "/api/v1/parties"); ok {
		t.Fatal("a route of another module has an operation name of projects")
	}
}

// fakeRunner runs fn with no database and returns what fn returns, plus failCommit when set.
type fakeRunner struct{ failCommit error }

func (r fakeRunner) InTenantTx(ctx context.Context, _ uuid.UUID, fn func(context.Context, db.Tx) error) error {
	if err := fn(ctx, nil); err != nil {
		return err
	}
	return r.failCommit
}

func (r fakeRunner) InSystemTx(ctx context.Context, _ db.SystemRole, fn func(context.Context, db.Tx) error) error {
	return r.InTenantTx(ctx, uuid.Nil, fn)
}

// T-004-B602 (004/plan §12.1, INV-15): each request of the module leaves one trace line joined to its request line by the
// technical request id: the operation, its outcome and duration, and the steps it went through (each transaction and each call
// to the store, with its result and duration). It never carries a path, a query, a body, SQL, a key or a command request id.
func TestOperationTraceInTheLog(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	traced := tracedRunner{fakeRunner{}}
	failing := tracedRunner{fakeRunner{failCommit: errors.New("connection reset")}}
	r := chi.NewRouter()
	r.Use(observeOperations(logger))
	r.Post("/api/v1/projects/{projectId}/attachments", func(w http.ResponseWriter, req *http.Request) {
		ctx := req.Context()
		_ = traced.InTenantTx(ctx, uuid.New(), func(context.Context, db.Tx) error { return nil })
		_ = (meteredStorage{failingStore{}}).Put(ctx, "tenants/secret-key", strings.NewReader("x"), 1, "image/png")
		_ = traced.InTenantTx(ctx, uuid.New(), func(context.Context, db.Tx) error { return ErrNotFound })
		_ = failing.InTenantTx(ctx, uuid.New(), func(context.Context, db.Tx) error { return nil })
		w.WriteHeader(http.StatusConflict)
	})
	r.Get("/api/v1/parties", func(w http.ResponseWriter, _ *http.Request) {})
	h := httpx.RequestID(r)
	for _, path := range []string{"/api/v1/projects/" + uuid.NewString() + "/attachments?q=canario-traza", "/api/v1/parties"} {
		method := http.MethodPost
		if path == "/api/v1/parties" {
			method = http.MethodGet
		}
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, path, strings.NewReader("cuerpo-canario")))
	}
	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("%d trace lines, want one (only the routes of the module): %s", len(lines), logs.String())
	}
	var line struct {
		Event, Operation, Outcome, RequestID string
		Steps                                []string
		DurationMS                           *float64 `json:"duration_ms"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &line); err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	_ = json.Unmarshal([]byte(lines[0]), &raw)
	line.RequestID, _ = raw["request_id"].(string)
	if line.Event != "project_trace" || line.Operation != "uploadProjectAttachment" || line.Outcome != "conflict" || line.RequestID == "" || line.DurationMS == nil {
		t.Fatalf("trace = %s", lines[0])
	}
	want := []string{"db:committed", "store_upload:failed", "db:rolled_back", "db:failed"}
	if len(line.Steps) != len(want) {
		t.Fatalf("steps = %v, want %v with their durations", line.Steps, want)
	}
	for i, step := range line.Steps {
		if !strings.HasPrefix(step, want[i]+":") || !strings.HasSuffix(step, "ms") {
			t.Errorf("step %d = %q, want %s:<duration>ms", i, step, want[i])
		}
	}
	for _, leak := range []string{"canario", "secret-key", "attachments?", "/api/v1"} {
		if strings.Contains(logs.String(), leak) {
			t.Errorf("the trace carries %q: %s", leak, logs.String())
		}
	}
}

type failingStore struct{ objectstore.ObjectStorage }

func (failingStore) Put(context.Context, string, io.Reader, int64, string) error {
	return errors.New("store down")
}
