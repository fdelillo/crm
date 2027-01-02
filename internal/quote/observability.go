package quote

import (
	"context"
	"errors"
	"expvar"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/platform/ratelimit"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// The counters of the module, next to the ones of its documents and downloads. Their keys are closed vocabularies: the operationId of the
// contract, an outcome, a call to the store, a bucket of time or a kind of failure. No key carries a company, a user, a quote, a link, an
// address of the network or anything a request sent.
// T-005-B602 (005/plan §12.1, INV-16)
var (
	operationsTotal      = expvar.NewMap("quote_operations_total")            // "<operation>/<outcome>"
	operationDurations   = expvar.NewMap("quote_operation_duration_ms")       // "<operation>/<bucket>": time until the answer starts
	storageTotal         = expvar.NewMap("quote_storage_total")               // "<put|get|delete>/<outcome>"
	uncertainCommits     = expvar.NewMap("quote_commit_uncertain_total")      // "<committed|rolled_back|unknown>"
	reconcileWaits       = expvar.NewMap("quote_reconcile_wait_ms")           // "<bucket>": reconciliations per time waiting for the project
	capabilityRejections = expvar.NewMap("quote_capability_rejections_total") // "<approve|void_approval>"
	integrityFailures    = expvar.NewMap("quote_integrity_failures_total")    // "<document_missing|link_key_missing>"
	publicQuotaKeys      = expvar.NewMap("quote_public_rate_limit_keys")      // "<ip|link>": gauge of the quotas kept in memory
)

// operationNames gives each route of the module the operationId its method and path have in the contract of 005.
var operationNames = map[string]string{
	"GET /api/v1/projects/{projectId}/quotes":                       "listQuotes",
	"POST /api/v1/projects/{projectId}/quotes":                      "createQuote",
	"GET /api/v1/quotes/{quoteId}":                                  "getQuote",
	"PUT /api/v1/quotes/{quoteId}":                                  "replaceQuote",
	"POST /api/v1/quotes/{quoteId}/duplicate":                       "duplicateQuote",
	"POST /api/v1/quotes/{quoteId}/discard":                         "discardQuote",
	"POST /api/v1/quotes/{quoteId}/cancel":                          "cancelQuote",
	"POST /api/v1/quotes/{quoteId}/preview":                         "previewQuotePDF",
	"POST /api/v1/quotes/{quoteId}/send":                            "sendQuote",
	"GET /api/v1/quotes/{quoteId}/pdf":                              "downloadQuotePDF",
	"GET /api/v1/quotes/{quoteId}/share":                            "getQuoteShare",
	"POST /api/v1/quotes/{quoteId}/revoke-link":                     "revokeQuoteLink",
	"POST /api/v1/quotes/{quoteId}/approve":                         "approveQuote",
	"POST /api/v1/quotes/{quoteId}/void-approval":                   "voidQuoteApproval",
	"GET /api/v1/public/quotes/{tenantId}/{linkId}/{signature}/pdf": "downloadPublicQuotePDF",
}

// OperationName is the operationId of the contract for a route of the module (method and chi pattern), the label of its counters.
func OperationName(method, pattern string) (string, bool) {
	name, ok := operationNames[method+" "+pattern]
	return name, ok
}

// operationOutcome is the class of an answer, with the precedence of the request line (httpx.Logging): a client that left first, then a
// panic, then the status.
func operationOutcome(canceled, completed bool, status int) string {
	switch {
	case canceled:
		return "client_canceled"
	case !completed:
		return "error"
	case status >= 200 && status < 300:
		return "ok"
	case status == http.StatusConflict:
		return "conflict"
	case status == http.StatusTooManyRequests:
		return "rate_limited"
	case status == http.StatusServiceUnavailable:
		return "unavailable"
	case status >= 400 && status < 499:
		return "rejected"
	default:
		return "error"
	}
}

// operationBucket places the time of an answer among the targets of the design: 200 ms to authorize a public download, 500 ms for the list
// and the sheet, and 3 s for an emission (005/plan §13, SC-002).
func operationBucket(d time.Duration) string {
	switch {
	case d <= 200*time.Millisecond:
		return "le_200ms"
	case d <= 500*time.Millisecond:
		return "le_500ms"
	case d <= 3*time.Second:
		return "le_3s"
	default:
		return "gt_3s"
	}
}

// answerRecorder keeps the status of an answer and when it started. Unwrap keeps http.ResponseController working, which the downloads use
// for their deadline.
type answerRecorder struct {
	http.ResponseWriter
	status  int
	started time.Time
}

func (w *answerRecorder) begin(status int) {
	if w.status == 0 {
		w.status, w.started = status, time.Now()
	}
}

func (w *answerRecorder) WriteHeader(code int) { w.begin(code); w.ResponseWriter.WriteHeader(code) }

func (w *answerRecorder) Write(b []byte) (int, error) {
	w.begin(http.StatusOK)
	return w.ResponseWriter.Write(b)
}

func (w *answerRecorder) Flush() { _ = http.NewResponseController(w.ResponseWriter).Flush() }

func (w *answerRecorder) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// observeOperations counts each request of the module by operation and outcome, places the time until its answer started in a bucket (the
// bytes of a PDF go at the pace of the client) and logs its trace. The private routes are observed inside authentication, so a request
// with no session is only in the request log. The public one is observed outside its quotas, so what they refuse is counted too.
func observeOperations(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			received := time.Now()
			rec, trace, completed := &answerRecorder{ResponseWriter: w}, &requestTrace{}, false
			defer func() {
				name, ok := OperationName(req.Method, chi.RouteContext(req.Context()).RoutePattern())
				if !ok {
					return
				}
				rec.begin(http.StatusOK)
				answered := rec.started.Sub(received)
				outcome := operationOutcome(httpx.ClientCanceled(req), completed, rec.status)
				operationsTotal.Add(name+"/"+outcome, 1)
				operationDurations.Add(name+"/"+operationBucket(answered), 1)
				if logger != nil {
					logger.InfoContext(req.Context(), "quote trace", "event", "quote_trace", "request_id", httpx.RequestIDFrom(req.Context()), "operation", name,
						"outcome", outcome, "answer_ms", milliseconds(answered), "duration_ms", milliseconds(time.Since(received)), "steps", trace.list())
				}
			}()
			next.ServeHTTP(rec, req.WithContext(context.WithValue(req.Context(), traceKey{}, trace)))
			completed = true
		})
	}
}

// requestTrace is the logical trace of a request: each transaction, the reading of the company, the render and each call to the store, in
// order, as "<step>:<result>:<duration>ms". The steps are closed names; no SQL, key, text or id goes in.
type requestTrace struct {
	mu    sync.Mutex
	steps []string
}

type traceKey struct{}

func (t *requestTrace) list() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]string{}, t.steps...)
}

// traceStep adds a step to the trace of the request in ctx, if there is one: a call outside HTTP has none.
func traceStep(ctx context.Context, step, result string, d time.Duration) {
	if t, ok := ctx.Value(traceKey{}).(*requestTrace); ok {
		t.mu.Lock()
		t.steps = append(t.steps, fmt.Sprintf("%s:%s:%sms", step, result, strconv.FormatFloat(milliseconds(d), 'f', 1, 64)))
		t.mu.Unlock()
	}
}

func milliseconds(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// tracedRunner adds each transaction of the service to the trace of its request: committed, rolled back because its function said so, or
// failed (the database, the COMMIT or its answer).
type tracedRunner struct{ db.TxRunner }

func (r tracedRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	started, refused := time.Now(), false
	err := r.TxRunner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		err := fn(ctx, tx)
		refused = err != nil
		return err
	})
	result := "committed"
	switch {
	case err != nil && refused:
		result = "rolled_back"
	case err != nil:
		result = "failed"
	}
	traceStep(ctx, "db", result, time.Since(started))
	return err
}

// meteredStorage counts every call to the store of the documents by its outcome. It changes nothing of what the store answers.
type meteredStorage struct{ objectstore.ObjectStorage }

func storageOutcome(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, objectstore.ErrNotFound):
		return "missing"
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return "canceled"
	default:
		return "failed"
	}
}

func observeStorage(ctx context.Context, call string, started time.Time, err error) {
	storageTotal.Add(call+"/"+storageOutcome(err), 1)
	traceStep(ctx, "store_"+call, storageOutcome(err), time.Since(started))
}

func (s meteredStorage) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	started := time.Now()
	err := s.ObjectStorage.Put(ctx, key, r, size, contentType)
	observeStorage(ctx, "put", started, err)
	return err
}

func (s meteredStorage) Get(ctx context.Context, key string) (io.ReadCloser, objectstore.ObjectInfo, error) {
	started := time.Now()
	body, info, err := s.ObjectStorage.Get(ctx, key)
	observeStorage(ctx, "get", started, err)
	return body, info, err
}

func (s meteredStorage) Delete(ctx context.Context, key string) error {
	started := time.Now()
	err := s.ObjectStorage.Delete(ctx, key)
	observeStorage(ctx, "delete", started, err)
	return err
}

// stepResult is the result of a step that is not a transaction nor a call to the store.
func stepResult(err error) string {
	if err != nil {
		return "failed"
	}
	return "ok"
}

// waitBucket places the time a reconciliation waited for the project, up to reconcileTimeout.
func waitBucket(d time.Duration) string {
	switch {
	case d <= 100*time.Millisecond:
		return "le_100ms"
	case d <= time.Second:
		return "le_1s"
	default:
		return "gt_1s"
	}
}

// commandCommitted logs a command this request confirmed, with ids and nothing of its content. A replay confirms nothing and a COMMIT whose
// answer was lost has its own events (quote_commit_uncertain, quote_commit_reconciled).
func (s *Service) commandCommitted(ctx context.Context, p authz.Principal, r Receipt) {
	s.d.Logger.InfoContext(ctx, "quote command committed", "event", "quote_command_committed", "command", string(r.Kind), "tenant_id", p.TenantID.String(),
		"quote_id", r.QuoteID.String(), "request_id", httpx.RequestIDFrom(ctx))
}

// logConflict tells apart the two causes of the same 409 of a command: a request id that was already used for something else, and a quote or
// a project that is not as the command expected it (005/plan §12.2: the 409 after a lost answer).
func logConflict(req *http.Request, err error, logger *slog.Logger) {
	if req.Method == http.MethodGet || errors.Is(err, ErrCapabilityUnavailable) {
		return
	}
	code := "state"
	if errors.Is(err, ErrRequestConflict) {
		code = "request_reused"
	}
	operation, _ := OperationName(req.Method, chi.RouteContext(req.Context()).RoutePattern())
	logger.InfoContext(req.Context(), "quote command refused", "event", "quote_command_conflict", "operation", operation, "code", code,
		"request_id", httpx.RequestIDFrom(req.Context()))
}

// publishQuotaKeys makes the quotas of the public download readable as a gauge: how many of them are in memory. The last router wins, and a
// process has one.
func publishQuotaKeys(perIP, perLink *ratelimit.Limiter) {
	publicQuotaKeys.Set("ip", expvar.Func(func() any { return perIP.Keys() }))
	publicQuotaKeys.Set("link", expvar.Func(func() any { return perLink.Keys() }))
}
