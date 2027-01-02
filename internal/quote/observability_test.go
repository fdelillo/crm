package quote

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
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// metric is the value of a counter of the process now: the tests compare it before and after.
func metric(t *testing.T, m *expvar.Map, key string) int64 {
	t.Helper()
	if v, ok := m.Get(key).(*expvar.Int); ok {
		return v.Value()
	}
	return 0
}

// T-005-B602 (005/plan §12.1): an answer has one outcome of a closed list: who left first, then a panic, then the status.
func TestOperationOutcomeAndBucket(t *testing.T) {
	for name, c := range map[string]struct {
		canceled, completed bool
		status              int
		want                string
	}{
		"the client left":        {true, true, 200, "client_canceled"},
		"the client left, panic": {true, false, 0, "client_canceled"},
		"panic":                  {false, false, 200, "error"},
		"ok":                     {false, true, 200, "ok"},
		"created":                {false, true, 201, "ok"},
		"conflict":               {false, true, 409, "conflict"},
		"rate limited":           {false, true, 429, "rate_limited"},
		"unavailable":            {false, true, 503, "unavailable"},
		"invalid":                {false, true, 422, "rejected"},
		"not found":              {false, true, 404, "rejected"},
		"internal":               {false, true, 500, "error"},
	} {
		if got := operationOutcome(c.canceled, c.completed, c.status); got != c.want {
			t.Errorf("%s = %s, want %s", name, got, c.want)
		}
	}
	for d, want := range map[time.Duration]string{200 * time.Millisecond: "le_200ms", 201 * time.Millisecond: "le_500ms", 501 * time.Millisecond: "le_3s", 3001 * time.Millisecond: "gt_3s"} {
		if got := operationBucket(d); got != want {
			t.Errorf("%s in %s, want %s", d, got, want)
		}
	}
	for d, want := range map[time.Duration]string{100 * time.Millisecond: "le_100ms", time.Second: "le_1s", 5 * time.Second: "gt_1s"} {
		if got := waitBucket(d); got != want {
			t.Errorf("wait of %s in %s, want %s", d, got, want)
		}
	}
}

type runnerFunc func(ctx context.Context, fn func(context.Context, db.Tx) error) error

func (f runnerFunc) InTenantTx(ctx context.Context, _ uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return f(ctx, fn)
}

func (f runnerFunc) InSystemTx(ctx context.Context, _ db.SystemRole, fn func(context.Context, db.Tx) error) error {
	return f(ctx, fn)
}

type storeStub struct{ err error }

func (s storeStub) Put(context.Context, string, io.Reader, int64, string) error { return s.err }

func (s storeStub) Get(context.Context, string) (io.ReadCloser, objectstore.ObjectInfo, error) {
	return io.NopCloser(strings.NewReader("")), objectstore.ObjectInfo{}, s.err
}

func (s storeStub) Delete(context.Context, string) error { return s.err }

// T-005-B602 (005/plan §12.1, INV-16): a request of the module is counted once by operation, outcome and bucket, and leaves one trace with
// its steps in order: the names are closed, and neither an error of the database, the key of an object nor the path of the request goes in.
func TestObserveOperationsTracesTheStepsAndNothingElse(t *testing.T) {
	const secret = "canario-secreto"
	committed := tracedRunner{runnerFunc(func(ctx context.Context, fn func(context.Context, db.Tx) error) error { return fn(ctx, nil) })}
	failed := tracedRunner{runnerFunc(func(ctx context.Context, fn func(context.Context, db.Tx) error) error {
		_ = fn(ctx, nil)
		return errors.New(secret)
	})}
	nothing := func(context.Context, db.Tx) error { return nil }
	var logs bytes.Buffer
	r := chi.NewRouter()
	r.Use(observeOperations(slog.New(slog.NewJSONHandler(&logs, nil))))
	r.Post("/api/v1/quotes/{quoteId}/send", func(w http.ResponseWriter, req *http.Request) {
		ctx := req.Context()
		_ = committed.InTenantTx(ctx, uuid.New(), nothing)
		_ = committed.InTenantTx(ctx, uuid.New(), func(context.Context, db.Tx) error { return errors.New(secret) })
		_ = failed.InTenantTx(ctx, uuid.New(), nothing)
		_ = meteredStorage{storeStub{}}.Put(ctx, secret, strings.NewReader(secret), 1, "application/pdf")
		_, _, _ = meteredStorage{storeStub{objectstore.ErrNotFound}}.Get(ctx, secret)
		_ = meteredStorage{storeStub{errors.New(secret)}}.Delete(ctx, secret)
		_ = meteredStorage{storeStub{context.Canceled}}.Delete(ctx, secret)
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	before := metric(t, operationsTotal, "sendQuote/unavailable")
	buckets := metric(t, operationDurations, "sendQuote/le_200ms")
	puts, missing := metric(t, storageTotal, "put/ok"), metric(t, storageTotal, "get/missing")
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/v1/quotes/"+secret+"/send?q="+secret, strings.NewReader(secret)))
	if got := metric(t, operationsTotal, "sendQuote/unavailable") - before; got != 1 {
		t.Errorf("counted %d times, want once", got)
	}
	if got := metric(t, operationDurations, "sendQuote/le_200ms") - buckets; got != 1 {
		t.Errorf("%d durations, want one", got)
	}
	if metric(t, storageTotal, "put/ok")-puts != 1 || metric(t, storageTotal, "get/missing")-missing != 1 {
		t.Error("the calls to the store were not counted by their outcome")
	}
	var line struct {
		Event, Operation, Outcome string
		Steps                     []string
	}
	if err := json.Unmarshal(logs.Bytes(), &line); err != nil {
		t.Fatalf("%v: %s", err, logs.String())
	}
	var steps []string
	for _, s := range line.Steps {
		steps = append(steps, s[:strings.LastIndex(s, ":")])
	}
	want := []string{"db:committed", "db:rolled_back", "db:failed", "store_put:ok", "store_get:missing", "store_delete:failed", "store_delete:canceled"}
	if line.Event != "quote_trace" || line.Operation != "sendQuote" || line.Outcome != "unavailable" || !slices.Equal(steps, want) {
		t.Errorf("trace = %s", logs.String())
	}
	if strings.Contains(logs.String(), secret) {
		t.Errorf("the trace says what was sent: %s", logs.String())
	}
}

// T-005-B602 (005/plan §12.1): a panic is counted as an error and goes on, and a route that is not of the module has no counter.
func TestObserveOperationsWithAPanicAndAnotherRoute(t *testing.T) {
	r := chi.NewRouter()
	r.Use(observeOperations(nil))
	r.Get("/api/v1/quotes/{quoteId}", func(http.ResponseWriter, *http.Request) { panic("test") })
	r.Get("/api/v1/other/{id}", func(http.ResponseWriter, *http.Request) {})
	before := metric(t, operationsTotal, "getQuote/error")
	func() {
		defer func() {
			if recover() == nil {
				t.Error("the panic did not go on")
			}
		}()
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/v1/quotes/x", nil))
	}()
	if got := metric(t, operationsTotal, "getQuote/error") - before; got != 1 {
		t.Errorf("%d errors, want one", got)
	}
	counted := operationsTotal.String()
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/v1/other/x", nil))
	if got := operationsTotal.String(); got != counted {
		t.Errorf("a route of another module was counted: %s", got)
	}
}

// T-005-B602 (005/plan §12.2): a 409 says in the log which of its two causes it has; a reading and a capability that is missing do not.
func TestLogConflictTellsItsCauses(t *testing.T) {
	for name, c := range map[string]struct {
		method string
		err    error
		want   string
	}{
		"state":              {"POST", ErrInvalidState, `"code":"state"`},
		"request reused":     {"POST", ErrRequestConflict, `"code":"request_reused"`},
		"reading":            {"GET", ErrInvalidState, ""},
		"missing capability": {"POST", ErrCapabilityUnavailable, ""},
	} {
		var logs bytes.Buffer
		r := chi.NewRouter()
		r.MethodFunc(c.method, "/api/v1/quotes/{quoteId}/send", func(_ http.ResponseWriter, req *http.Request) {
			logConflict(req, c.err, slog.New(slog.NewJSONHandler(&logs, nil)))
		})
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(c.method, "/api/v1/quotes/x/send", nil))
		if got := logs.String(); (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: %s", name, got)
		}
	}
}
