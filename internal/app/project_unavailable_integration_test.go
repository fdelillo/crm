//go:build integration

package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/outbox"
	"github.com/fdelillo/crm/internal/platform/password"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/testsupport/contract"
	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
)

// faultyRunner is a db.TxRunner that fails on demand before running anything: the dependency that is down. It lets a test put the
// database "out" for one consumer (the session of the common middleware, or the projects module) while the rest keeps working.
// cancelRequest, when set, also cancels the context of the request that reaches it, which is a client that leaves.
type faultyRunner struct {
	db.TxRunner
	mu            sync.Mutex
	err           error
	cancelRequest context.CancelFunc
}

func (r *faultyRunner) arm(err error, cancel context.CancelFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.err, r.cancelRequest = err, cancel
}

func (r *faultyRunner) fault() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err == nil {
		return nil
	}
	if r.cancelRequest != nil {
		r.cancelRequest()
	}
	return fmt.Errorf("fault injected: %w", r.err)
}

func (r *faultyRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	if err := r.fault(); err != nil {
		return err
	}
	return r.TxRunner.InTenantTx(ctx, tenantID, fn)
}

func (r *faultyRunner) InSystemTx(ctx context.Context, role db.SystemRole, fn func(context.Context, db.Tx) error) error {
	if err := r.fault(); err != nil {
		return err
	}
	return r.TxRunner.InSystemTx(ctx, role, fn)
}

// unavailableAPI is the router of the application with two switches: the runner of the session (the authentication of the common
// middleware) and the one of the projects module, over the real database, with the logger of `crm serve` writing to logs.
type unavailableAPI struct {
	t        *testing.T
	f        *e2e.Scenario
	h        http.Handler
	logs     *bytes.Buffer
	sessions *faultyRunner
	module   *faultyRunner
	contract *contract.Validator
}

func newUnavailableAPI(t *testing.T) *unavailableAPI {
	t.Helper()
	f := e2e.New(t, pgtest.AppPool(t))
	logs := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(logs, nil))
	sessions, module := &faultyRunner{TxRunner: f.Runner}, &faultyRunner{TxRunner: f.Runner}
	users := identity.NewService(sessions, outbox.NewEnqueuer(f.Clock), f.Clock, 24*time.Hour, 7*24*time.Hour,
		identity.WithAuthentication(password.NewHasher(2), audit.NewRecorder(), []byte("0123456789abcdef0123456789abcdef"), logger))
	projects := project.NewService(project.Deps{Runner: module, Audit: audit.NewRecorder(), Clock: f.Clock, Logger: logger, Pipeline: f.Settings,
		Customers: f.Parties, Locations: f.Companies, Finance: project.UnavailableFinance{}, Costs: project.UnavailableCosts{},
		Links: project.NoCommercialLinks{}, Storage: f.Storage})
	root := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(users, f.Companies, f.Settings, f.Parties, projects, nil, f.Clock, logger, nil, nil),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()},
		app.NewCommonMiddleware(logger, true, nil))
	return &unavailableAPI{t: t, f: f, h: root, logs: logs, sessions: sessions, module: module, contract: contract.Default(t)}
}

// serve sends one request as the administrator of company A and returns the request, the answer and the technical request id.
func (a *unavailableAPI) serve(ctx context.Context, method, path, body string) (*http.Request, *httptest.ResponseRecorder) {
	a.t.Helper()
	req := httptest.NewRequestWithContext(ctx, method, "/api/v1"+path, strings.NewReader(body))
	req.AddCookie(a.f.A.Users["admin"].Cookie)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	return req, rec
}

// events are the log lines written so far, decoded.
func (a *unavailableAPI) events() []map[string]any {
	a.t.Helper()
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(a.logs.String()), "\n") {
		if line == "" {
			continue
		}
		var e map[string]any
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			a.t.Fatalf("log line is not JSON: %q", line)
		}
		out = append(out, e)
	}
	return out
}

// requireUnavailable checks a 503 service_unavailable that the contract validates.
func (a *unavailableAPI) requireUnavailable(req *http.Request, rec *httptest.ResponseRecorder) string {
	a.t.Helper()
	if rec.Code != http.StatusServiceUnavailable {
		a.t.Fatalf("%s %s: %d, want 503: %s", req.Method, req.URL.Path, rec.Code, rec.Body.String())
	}
	if got := decodeInto[struct {
		Code string `json:"code"`
	}](a.t, rec.Body.Bytes()).Code; got != "service_unavailable" {
		a.t.Errorf("%s %s: code %q, want service_unavailable", req.Method, req.URL.Path, got)
	}
	a.contract.RequireRecorded(a.t, req, rec)
	return rec.Header().Get("X-Request-Id")
}

// concretePath gives each path parameter of a contract path a value.
func concretePath(path string) string {
	for _, name := range []string{"projectId", "attachmentId", "adjustmentId"} {
		path = strings.ReplaceAll(path, "{"+name+"}", uuid.NewString())
	}
	return path
}

// T-004-B607 (004/plan §9, §12.1, §19; ADR-014): when the session cannot be resolved because the database is down, every one of the
// 28 routes answers a 503 service_unavailable that the contract validates. The request line carries the answer; the module never
// ran, so there is no project_trace and no count in project_operations_total.
func TestProjectRoutesAnswerUnavailableWhenTheSessionCannotBeResolved(t *testing.T) {
	a := newUnavailableAPI(t)
	a.sessions.arm(db.ErrUnavailable, nil)
	routes := 0
	for _, op := range a.contract.Operations() {
		if op.Document != contract.Documents[3] {
			continue
		}
		routes++
		t.Run(op.ID, func(t *testing.T) {
			counted := expvarSum(t, "project_operations_total", "")
			req, rec := a.serve(context.Background(), op.Method, concretePath(op.Path), "")
			id := a.requireUnavailable(req, rec)
			if got := expvarSum(t, "project_operations_total", ""); got != counted {
				t.Errorf("project_operations_total grew by %d: a 503 of the session is not an operation of the module", got-counted)
			}
			requestLine := false
			for _, e := range a.events() {
				if e["request_id"] != id {
					continue
				}
				switch {
				case e["event"] == "project_trace":
					t.Errorf("the request has a project_trace: %v", e)
				case e["msg"] == "request" && e["status"] == float64(http.StatusServiceUnavailable):
					requestLine = true
				}
			}
			if !requestLine {
				t.Errorf("no request line with status 503 for request %s", id)
			}
		})
	}
	if routes != 28 {
		t.Fatalf("walked %d routes of 004, want 28", routes)
	}
}

// moduleRoutes are the routes the 503 of the database was missing in the contract v0.2.0, one per kind of operation of the core.
func moduleRoutes() []struct{ operation, method, path, body string } {
	note := `{"request_id":"` + uuid.NewString() + `","body":"nota"}`
	create := `{"request_id":"` + uuid.NewString() + `","name":"Casa","customer_id":"` + uuid.NewString() + `","currency":"ARS"}`
	return []struct{ operation, method, path, body string }{
		{"listProjects", "GET", "/projects", ""},
		{"createProject", "POST", "/projects", create},
		{"getProject", "GET", "/projects/" + uuid.NewString(), ""},
		{"listProjectStageHistory", "GET", "/projects/" + uuid.NewString() + "/stage-history", ""},
		{"listProjectNotes", "GET", "/projects/" + uuid.NewString() + "/notes", ""},
		{"createProjectNote", "POST", "/projects/" + uuid.NewString() + "/notes", note},
		{"listProjectAttachments", "GET", "/projects/" + uuid.NewString() + "/attachments", ""},
	}
}

// T-004-B607 (004/plan §9, §12.1, §19): inside the module, a database that is down (ErrUnavailable) and an internal cancellation
// (ErrCanceled while the request is alive) are a 503 that the contract validates, counted as unavailable and traced as a failed
// transaction. The state is untouched: nothing ran.
func TestProjectRoutesAnswerUnavailableWhenTheDatabaseFailsInsideTheModule(t *testing.T) {
	a := newUnavailableAPI(t)
	for _, cause := range []struct {
		name  string
		err   error
		event string
	}{{"database unavailable", db.ErrUnavailable, ""}, {"internal cancellation", db.ErrCanceled, "internal_canceled"}} {
		for _, route := range moduleRoutes() {
			t.Run(cause.name+"/"+route.operation, func(t *testing.T) {
				a.module.arm(cause.err, nil)
				t.Cleanup(func() { a.module.arm(nil, nil) })
				key := route.operation + "/unavailable"
				before := expvarCount(t, "project_operations_total", key)
				req, rec := a.serve(context.Background(), route.method, route.path, route.body)
				id := a.requireUnavailable(req, rec)
				if got := expvarCount(t, "project_operations_total", key) - before; got != 1 {
					t.Errorf("project_operations_total[%s] grew by %d, want 1", key, got)
				}
				var traced, named bool
				for _, e := range a.events() {
					if e["request_id"] != id {
						continue
					}
					traced = traced || (e["event"] == "project_trace" && e["outcome"] == "unavailable")
					named = named || cause.event == "" || e["event"] == cause.event
				}
				if !traced {
					t.Errorf("no project_trace with outcome unavailable for request %s", id)
				}
				if !named {
					t.Errorf("no %s event for request %s", cause.event, id)
				}
			})
		}
	}
}

// requireClientCanceled checks that a request whose client left is classified as such everywhere it is counted: the operation
// counts as client_canceled and never as ok or unavailable, and its project_trace and its request line (499) say the same, joined by
// request_id, with nothing at ERROR. before are the counters read before the request.
func (a *unavailableAPI) requireClientCanceled(operation, id string, before map[string]int64) {
	a.t.Helper()
	for outcome, want := range map[string]int64{"client_canceled": 1, "ok": 0, "unavailable": 0} {
		key := operation + "/" + outcome
		if got := expvarCount(a.t, "project_operations_total", key) - before[outcome]; got != want {
			a.t.Errorf("project_operations_total[%s] grew by %d for a client that left, want %d", key, got, want)
		}
	}
	if id == "" {
		a.t.Fatal("the answer has no X-Request-Id")
	}
	var traced, requestLine bool
	for _, e := range a.events() {
		if e["level"] == "ERROR" {
			a.t.Errorf("a client that left logged an ERROR: %v", e)
		}
		if e["request_id"] != id {
			continue
		}
		traced = traced || (e["event"] == "project_trace" && e["outcome"] == "client_canceled")
		requestLine = requestLine || (e["msg"] == "request" && e["status"] == float64(499) && e["event"] == "client_canceled")
	}
	if !traced {
		a.t.Errorf("no project_trace with outcome client_canceled for request %s", id)
	}
	if !requestLine {
		a.t.Errorf("no request line with status 499 and event client_canceled for request %s", id)
	}
}

// counters reads the three outcomes of an operation that a client that left must not mix up.
func (a *unavailableAPI) counters(operation string) map[string]int64 {
	a.t.Helper()
	out := map[string]int64{}
	for _, outcome := range []string{"client_canceled", "ok", "unavailable"} {
		out[outcome] = expvarCount(a.t, "project_operations_total", operation+"/"+outcome)
	}
	return out
}

// T-004-B607, T-004-B608 (004/plan §9, §12.1, §19; rule of httpx.WriteDBError): a client that leaves while the database works is
// not a 503: nothing is answered, the operation counts as client_canceled (not ok, not unavailable), and its project_trace and its
// request line (499, client_canceled) say the same under one request_id.
func TestProjectRoutesDoNotAnswerUnavailableWhenTheClientLeaves(t *testing.T) {
	a := newUnavailableAPI(t)
	for _, route := range moduleRoutes() {
		t.Run(route.operation, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			a.module.arm(db.ErrCanceled, cancel)
			t.Cleanup(func() { a.module.arm(nil, nil) })
			before := a.counters(route.operation)
			_, rec := a.serve(ctx, route.method, route.path, route.body)
			if rec.Code == http.StatusServiceUnavailable || strings.Contains(rec.Body.String(), "service_unavailable") {
				t.Fatalf("the client left and still got an answer: %d %s", rec.Code, rec.Body.String())
			}
			a.requireClientCanceled(route.operation, rec.Header().Get("X-Request-Id"), before)
		})
	}
}

// cancelingWriter is a client that leaves while the body goes out: the first write cancels the request and fails.
type cancelingWriter struct {
	http.ResponseWriter
	cancel context.CancelFunc
}

func (w cancelingWriter) Write([]byte) (int, error) {
	w.cancel()
	return 0, context.Canceled
}

// T-004-B608 (004/plan §12.1, §19; 001 plan §9.2): a download cut after the 200 went out is still a client that left: with the
// middleware of production, the operation counts as client_canceled (not ok), and the trace and the 499 line agree by request_id.
func TestProjectAttachmentDownloadCutAfterTheHeadersIsClientCanceled(t *testing.T) {
	setup := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, setup, "Casa Pérez")
	added := decodeInto[attachmentResultBody](t, setup.upload("operator", made.Project.ID, filefixture.PDF(), 201).Body.Bytes())

	f := setup.f
	a := &unavailableAPI{t: t, f: f, logs: &bytes.Buffer{}}
	logger := slog.New(slog.NewJSONHandler(a.logs, nil))
	h := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, logger, nil, nil),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()},
		app.NewCommonMiddleware(logger, true, nil))

	const operation = "getProjectAttachmentContent"
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/projects/"+made.Project.ID+"/attachments/"+added.Attachment.ID+"/content", nil)
	req.AddCookie(f.A.Users["operator"].Cookie)
	rec := httptest.NewRecorder()
	before := a.counters(operation)
	h.ServeHTTP(cancelingWriter{ResponseWriter: rec, cancel: cancel}, req)
	a.requireClientCanceled(operation, rec.Header().Get("X-Request-Id"), before)
}

// T-004-B608 (004/plan §12.1, §19): a client that leaves still counts in the duration of its operation (the slowness may be why it
// left), and an internal cancellation with the client alive stays unavailable. TestObserveOperationsClassifiesAClientThatLeft
// (internal/project) holds both rules; here they are read on a real route.
func TestProjectClientCanceledCountsItsDurationAndInternalCancellationStaysUnavailable(t *testing.T) {
	a := newUnavailableAPI(t)
	route := moduleRoutes()[0]
	durations := func() int64 { return expvarSum(t, "project_operation_duration_ms", route.operation+"/") }

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.module.arm(db.ErrCanceled, cancel)
	before := durations()
	a.serve(ctx, route.method, route.path, route.body)
	if got := durations() - before; got != 1 {
		t.Errorf("the duration buckets of %s grew by %d for a client that left, want 1", route.operation, got)
	}

	a.module.arm(db.ErrCanceled, nil)
	t.Cleanup(func() { a.module.arm(nil, nil) })
	counted := a.counters(route.operation)
	req, rec := a.serve(context.Background(), route.method, route.path, route.body)
	a.requireUnavailable(req, rec)
	if got := expvarCount(t, "project_operations_total", route.operation+"/unavailable") - counted["unavailable"]; got != 1 {
		t.Errorf("an internal cancellation counted %d times as unavailable, want 1", got)
	}
	if got := expvarCount(t, "project_operations_total", route.operation+"/client_canceled") - counted["client_canceled"]; got != 0 {
		t.Errorf("an internal cancellation counted %d times as client_canceled, want 0", got)
	}
}
