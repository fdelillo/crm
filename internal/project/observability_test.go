package project

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"expvar"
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

// T-004-B608 (004/plan §12.1, §19): the class of an operation has the precedence of the request line: a client that left wins over
// a panic and over any status, a panic is an error, and otherwise the status decides.
func TestClassifyOperation(t *testing.T) {
	for _, tc := range []struct {
		name                string
		canceled, completed bool
		status              int
		want                string
	}{
		{"canceled with 200", true, true, 200, "client_canceled"},
		{"canceled with 503", true, true, 503, "client_canceled"},
		{"canceled with 499", true, true, 499, "client_canceled"},
		{"canceled with 400", true, true, 400, "client_canceled"},
		{"canceled and panicked", true, false, 500, "client_canceled"},
		{"panicked", false, false, 200, "error"},
		{"200", false, true, 200, "ok"}, {"304", false, true, 304, "ok"},
		{"409", false, true, 409, "conflict"}, {"503", false, true, 503, "unavailable"},
		{"400", false, true, 400, "rejected"}, {"403", false, true, 403, "rejected"}, {"404", false, true, 404, "rejected"},
		{"413", false, true, 413, "rejected"}, {"415", false, true, 415, "rejected"}, {"422", false, true, 422, "rejected"},
		{"500", false, true, 500, "error"},
	} {
		if got := classifyOperation(tc.canceled, tc.completed, tc.status); got != tc.want {
			t.Errorf("%s: classifyOperation(%v, %v, %d) = %q, want %q", tc.name, tc.canceled, tc.completed, tc.status, got, tc.want)
		}
	}
}

// T-004-B608 (004/plan §12.1, §19): behind Logging, a request whose client left counts and traces as client_canceled and not as ok,
// and still counts in its duration bucket; a database cancellation with the client alive stays unavailable (503).
func TestObserveOperationsClassifiesAClientThatLeft(t *testing.T) {
	const op = "listProjects"
	for _, tc := range []struct {
		name         string
		clientLeaves bool
		wantOutcome  string
	}{{"client leaves", true, "client_canceled"}, {"internal cancellation", false, "unavailable"}} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, nil))
			r := chi.NewRouter()
			r.Use(observeOperations(logger))
			r.Get("/api/v1/projects", func(w http.ResponseWriter, req *http.Request) {
				httpx.WriteDBError(w, req, db.ErrCanceled, logger)
			})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.clientLeaves {
				cancel()
			}
			h := httpx.RequestID(httpx.Logging(logger)(r))
			total := func(key string) int64 { return counterValue(operationsTotal, key) }
			durations := func() int64 {
				var n int64
				for _, b := range []string{"le_100ms", "le_300ms", "le_500ms", "gt_500ms"} {
					n += counterValue(operationDurations, op+"/"+b)
				}
				return n
			}
			before, beforeOK, beforeDur := total(op+"/"+tc.wantOutcome), total(op+"/ok"), durations()
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/projects", nil))
			if got := total(op+"/"+tc.wantOutcome) - before; got != 1 {
				t.Errorf("%s/%s grew by %d, want 1", op, tc.wantOutcome, got)
			}
			if got := total(op+"/ok") - beforeOK; got != 0 {
				t.Errorf("%s/ok grew by %d, want 0", op, got)
			}
			if got := durations() - beforeDur; got != 1 {
				t.Errorf("the duration buckets grew by %d, want 1: the request still counts", got)
			}
			if !strings.Contains(logs.String(), `"event":"project_trace"`) || !strings.Contains(logs.String(), `"outcome":"`+tc.wantOutcome+`"`) {
				t.Errorf("no project_trace with outcome %s: %s", tc.wantOutcome, logs.String())
			}
		})
	}
}

// T-004-B608 (004/plan §12.1, §19; 001 plan §9.2): a client that left and then a panic stays client_canceled in the counter, the
// trace and the request line (499), joined by request_id: cancellation > panic > status. The chain is the production one.
func TestObserveOperationsClientCanceledWinsOverALaterPanic(t *testing.T) {
	const op = "listProjects"
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	r := chi.NewRouter()
	r.Use(observeOperations(logger))
	r.Get("/api/v1/projects", func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusOK)
		httpx.WriteDBError(w, req, db.ErrCanceled, logger)
		panic("boom after the client left")
	})
	h := httpx.RequestID(httpx.Recover(logger)(httpx.Logging(logger)(r)))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	before := map[string]int64{}
	for _, o := range []string{"client_canceled", "error", "ok"} {
		before[o] = counterValue(operationsTotal, op+"/"+o)
	}
	rec := httptest.NewRecorder()
	func() {
		defer func() { _ = recover() }() // Recover re-panics http.ErrAbortHandler once the response has started
		h.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/projects", nil))
	}()
	for o, want := range map[string]int64{"client_canceled": 1, "error": 0, "ok": 0} {
		if got := counterValue(operationsTotal, op+"/"+o) - before[o]; got != want {
			t.Errorf("%s/%s grew by %d, want %d", op, o, got, want)
		}
	}
	id := rec.Header().Get("X-Request-Id")
	var traced, requestLine bool
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var e map[string]any
		if err := json.Unmarshal([]byte(line), &e); err != nil || e["request_id"] != id {
			continue
		}
		traced = traced || (e["event"] == "project_trace" && e["outcome"] == "client_canceled")
		requestLine = requestLine || (e["msg"] == "request" && e["status"] == float64(499) && e["event"] == "client_canceled")
	}
	if id == "" || !traced || !requestLine {
		t.Errorf("request_id %q: trace client_canceled=%v, request line 499 client_canceled=%v; logs:\n%s", id, traced, requestLine, logs.String())
	}
}

// counterValue reads one key of an expvar map of counters; an absent key is zero.
func counterValue(m *expvar.Map, key string) int64 {
	v, ok := m.Get(key).(*expvar.Int)
	if !ok {
		return 0
	}
	return v.Value()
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
