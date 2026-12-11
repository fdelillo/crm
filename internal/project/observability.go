package project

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

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// The counters of the module, published with expvar on the private metrics server like the rest of the process (plan §12.1).
// Their keys are closed vocabularies: the operationId of the contract, an outcome class, the direction of a transfer, a capability
// or the kind of a broken invariant. No key carries a company, a user, a project, a file or anything a request sent (INV-15).
// T-004-B602 (004/plan §12.1, §12.2, INV-15)
var (
	operationsTotal      = expvar.NewMap("project_operations_total")            // "<operation>/<outcome>"
	operationDurations   = expvar.NewMap("project_operation_duration_ms")       // "<operation>/<bucket>": requests per bucket
	transfersTotal       = expvar.NewMap("attachment_transfer_total")           // "<direction>/<outcome>"
	transferBytesTotal   = expvar.NewMap("attachment_transfer_bytes_total")     // "<direction>"
	capabilityRejections = expvar.NewMap("project_capability_rejections_total") // "<capability>"
	integrityFailures    = expvar.NewMap("project_integrity_failures_total")    // "<kind>"
)

// operationNames gives each route of the module the operationId its method and path have in the contract of 004.
var operationNames = map[string]string{
	"GET /api/v1/projects":                                                "listProjects",
	"POST /api/v1/projects":                                               "createProject",
	"POST /api/v1/projects/ongoing":                                       "createOngoingProject",
	"GET /api/v1/projects/{projectId}":                                    "getProject",
	"PATCH /api/v1/projects/{projectId}":                                  "updateProject",
	"PUT /api/v1/projects/{projectId}/stage":                              "moveProjectStage",
	"GET /api/v1/projects/{projectId}/stage-history":                      "listProjectStageHistory",
	"GET /api/v1/projects/{projectId}/currency-history":                   "listProjectCurrencyHistory",
	"PUT /api/v1/projects/{projectId}/archive":                            "archiveProject",
	"DELETE /api/v1/projects/{projectId}/archive":                         "restoreProject",
	"GET /api/v1/projects/{projectId}/notes":                              "listProjectNotes",
	"POST /api/v1/projects/{projectId}/notes":                             "createProjectNote",
	"GET /api/v1/projects/{projectId}/attachments":                        "listProjectAttachments",
	"POST /api/v1/projects/{projectId}/attachments":                       "uploadProjectAttachment",
	"DELETE /api/v1/projects/{projectId}/attachments/{attachmentId}":      "removeProjectAttachment",
	"GET /api/v1/projects/{projectId}/attachments/{attachmentId}/content": "getProjectAttachmentContent",
	"GET /api/v1/projects/{projectId}/finance":                            "getProjectFinance",
	"GET /api/v1/projects/{projectId}/receipts":                           "listProjectReceipts",
	"GET /api/v1/projects/{projectId}/adjustments":                        "listProjectAdjustments",
	"POST /api/v1/projects/{projectId}/adjustments":                       "createProjectAdjustment",
	"POST /api/v1/projects/{projectId}/adjustments/{adjustmentId}/void":   "voidProjectAdjustment",
	"GET /api/v1/projects/{projectId}/payment-schedule/history":           "listProjectPaymentScheduleHistory",
	"GET /api/v1/projects/{projectId}/payment-schedule":                   "getProjectPaymentSchedule",
	"PUT /api/v1/projects/{projectId}/payment-schedule":                   "replaceProjectPaymentSchedule",
	"DELETE /api/v1/projects/{projectId}/payment-schedule":                "removeProjectPaymentSchedule",
	"POST /api/v1/projects/{projectId}/opening/void":                      "voidProjectOpening",
	"GET /api/v1/projects/{projectId}/costs":                              "getProjectCosts",
	"POST /api/v1/projects/{projectId}/margin-query":                      "queryProjectMargin",
}

// OperationName is the operationId of the contract for a route of the module (method and chi pattern), the label of its counters.
func OperationName(method, pattern string) (string, bool) {
	name, ok := operationNames[method+" "+pattern]
	return name, ok
}

// operationOutcome is the class of an answer: ok, a request refused before or by the rules (rejected), a refusal of state
// (conflict), a dependency that is down (unavailable) or a failure of the server (error). client_canceled, a client that left,
// is not a status: classifyOperation decides it before this.
func operationOutcome(status int) string {
	switch {
	case status >= 200 && status < 300, status == http.StatusNotModified:
		return "ok"
	case status == http.StatusConflict:
		return "conflict"
	case status == http.StatusServiceUnavailable:
		return "unavailable"
	case status >= 400 && status < 499:
		return "rejected"
	default:
		return "error"
	}
}

// classifyOperation is the outcome class of a request with the precedence of the request line (httpx.Logging): a client that left
// first, then a panic, then the status. canceled comes from httpx.ClientCanceled: the module does not repeat the rule of
// WriteDBError (T-004-B608, 004/plan §12.1).
func classifyOperation(canceled, completed bool, status int) string {
	switch {
	case canceled:
		return "client_canceled"
	case !completed:
		return "error"
	default:
		return operationOutcome(status)
	}
}

// durationBucket places a duration among the targets of the design: 300 ms for the operations and 500 ms for the financial reads.
func durationBucket(d time.Duration) string {
	switch {
	case d <= 100*time.Millisecond:
		return "le_100ms"
	case d <= 300*time.Millisecond:
		return "le_300ms"
	case d <= 500*time.Millisecond:
		return "le_500ms"
	default:
		return "gt_500ms"
	}
}

// statusRecorder keeps the status of the answer for observeOperations. Unwrap keeps http.ResponseController working.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (w *statusRecorder) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusRecorder) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

func (w *statusRecorder) Flush() { _ = http.NewResponseController(w.ResponseWriter).Flush() }

func (w *statusRecorder) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// observeOperations counts each request of the module by operation and outcome, places its duration in a bucket and logs its
// trace. It runs inside authentication, so a request without a session is in the request log and http_requests_total, not here.
// A handler that panics is counted as an error, which is what Recover answers, and a client that left is client_canceled, the
// class of the 499 line of the same request; it is counted in its duration bucket too, since the slowness may be why it left.
func observeOperations(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			started := time.Now()
			rec := &statusRecorder{ResponseWriter: w}
			trace := &requestTrace{}
			completed := false
			defer func() {
				name, ok := OperationName(req.Method, chi.RouteContext(req.Context()).RoutePattern())
				if !ok {
					return
				}
				status := rec.status
				if status == 0 {
					status = http.StatusOK
				}
				elapsed := time.Since(started)
				outcome := classifyOperation(httpx.ClientCanceled(req), completed, status)
				operationsTotal.Add(name+"/"+outcome, 1)
				operationDurations.Add(name+"/"+durationBucket(elapsed), 1)
				if logger != nil {
					logger.Info("project trace", "event", "project_trace", "request_id", requestIDOf(req.Context()), "operation", name,
						"outcome", outcome, "duration_ms", milliseconds(elapsed), "steps", trace.list())
				}
			}()
			next.ServeHTTP(rec, req.WithContext(context.WithValue(req.Context(), traceKey{}, trace)))
			completed = true
		})
	}
}

// requestTrace is the logical trace of one request of the module (plan §12.1): each transaction and each call to the store of the
// files, in order, as "<step>:<result>:<duration>ms". The steps are closed names; no SQL, key, text or id goes in.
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

// traceStep adds a step to the trace of the request in ctx, if there is one (a call outside HTTP has none).
func traceStep(ctx context.Context, step, result string, d time.Duration) {
	if t, ok := ctx.Value(traceKey{}).(*requestTrace); ok {
		t.mu.Lock()
		t.steps = append(t.steps, fmt.Sprintf("%s:%s:%sms", step, result, strconv.FormatFloat(milliseconds(d), 'f', 1, 64)))
		t.mu.Unlock()
	}
}

func milliseconds(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// tracedRunner adds each transaction of the service to the trace of its request: committed, rolled back by the service (a rule or
// a missing row said no), or failed (the database, the commit or its answer).
type tracedRunner struct{ db.TxRunner }

func (r tracedRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	started, refused := time.Now(), false
	err := r.TxRunner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		err := fn(ctx, tx)
		refused = err != nil
		return err
	})
	traceStep(ctx, "db", transactionResult(err, refused), time.Since(started))
	return err
}

func (r tracedRunner) InSystemTx(ctx context.Context, role db.SystemRole, fn func(context.Context, db.Tx) error) error {
	started, refused := time.Now(), false
	err := r.TxRunner.InSystemTx(ctx, role, func(ctx context.Context, tx db.Tx) error {
		err := fn(ctx, tx)
		refused = err != nil
		return err
	})
	traceStep(ctx, "db", transactionResult(err, refused), time.Since(started))
	return err
}

func transactionResult(err error, refused bool) string {
	switch {
	case err == nil:
		return "committed"
	case refused:
		return "rolled_back"
	default:
		return "failed"
	}
}

// countIntegrityFailure counts a broken invariant (plan §12.2: an incident, never an empty answer).
func countIntegrityFailure(kind string) { integrityFailures.Add(kind, 1) }

// capabilityName is the label of a capability that may be missing.
func (k Kind) capabilityName() string {
	if k == KindCosts {
		return "costs"
	}
	return "finance"
}

// requestIDOf is the technical id of the HTTP request a log event belongs to, so the events of the service join the line of
// their request (plan §12.1); it is not the request_id of a command, which is never logged.
func requestIDOf(ctx context.Context) string { return httpx.RequestIDFrom(ctx) }

// meteredStorage counts every call to the store of the files by direction and outcome, and the bytes that went through it.
// It changes nothing of what the store answers.
type meteredStorage struct{ objectstore.ObjectStorage }

func transferOutcome(err error) string {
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

func (s meteredStorage) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	started := time.Now()
	err := s.ObjectStorage.Put(ctx, key, r, size, contentType)
	transfersTotal.Add("upload/"+transferOutcome(err), 1)
	traceStep(ctx, "store_upload", transferOutcome(err), time.Since(started))
	if err == nil {
		transferBytesTotal.Add("upload", size)
	}
	return err
}

func (s meteredStorage) Get(ctx context.Context, key string) (io.ReadCloser, objectstore.ObjectInfo, error) {
	started := time.Now()
	body, info, err := s.ObjectStorage.Get(ctx, key)
	transfersTotal.Add("download/"+transferOutcome(err), 1)
	traceStep(ctx, "store_download", transferOutcome(err), time.Since(started))
	if err == nil {
		transferBytesTotal.Add("download", info.Size)
	}
	return body, info, err
}

func (s meteredStorage) Delete(ctx context.Context, key string) error {
	started := time.Now()
	err := s.ObjectStorage.Delete(ctx, key)
	transfersTotal.Add("delete/"+transferOutcome(err), 1)
	traceStep(ctx, "store_delete", transferOutcome(err), time.Since(started))
	return err
}
