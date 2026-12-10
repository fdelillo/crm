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
	root := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(users, f.Companies, f.Settings, f.Parties, projects, f.Clock, logger),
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

// T-004-B607 (004/plan §9; rule of httpx.WriteDBError): a client that leaves while the database works is not a 503: nothing is
// answered, the request line says client_canceled, and the operation is not counted as unavailable.
func TestProjectRoutesDoNotAnswerUnavailableWhenTheClientLeaves(t *testing.T) {
	a := newUnavailableAPI(t)
	for _, route := range moduleRoutes() {
		t.Run(route.operation, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			a.module.arm(db.ErrCanceled, cancel)
			t.Cleanup(func() { a.module.arm(nil, nil) })
			key := route.operation + "/unavailable"
			before := expvarCount(t, "project_operations_total", key)
			_, rec := a.serve(ctx, route.method, route.path, route.body)
			if rec.Code == http.StatusServiceUnavailable || strings.Contains(rec.Body.String(), "service_unavailable") {
				t.Fatalf("the client left and still got an answer: %d %s", rec.Code, rec.Body.String())
			}
			if got := expvarCount(t, "project_operations_total", key) - before; got != 0 {
				t.Errorf("project_operations_total[%s] grew by %d for a client that left, want 0", key, got)
			}
			canceled := false
			for _, e := range a.events() {
				canceled = canceled || (e["msg"] == "request" && e["event"] == "client_canceled")
			}
			if !canceled {
				t.Error("no request line with event client_canceled")
			}
		})
	}
}
