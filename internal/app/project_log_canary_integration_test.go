//go:build integration

package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/outbox"
	"github.com/fdelillo/crm/internal/platform/password"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/tenant"
	"github.com/fdelillo/crm/internal/testsupport/apitest"
	"github.com/fdelillo/crm/internal/testsupport/contract"
	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
)

// newProjectsLogAPI is the router with the real services of 001 to 004 logging to logger in the way of `crm serve` (production
// middleware, not the local one), with a factory of clients that have a cookie jar and check every exchange against the contracts.
// adjust may replace dependencies of the projects service (its runner, its providers) before it is built.
func newProjectsLogAPI(t *testing.T, logger *slog.Logger, adjust ...func(*project.Deps)) func() configurationClient {
	t.Helper()
	c := clock.Real{}
	runner := db.NewTxRunner(pgtest.AppPool(t), db.WithLogger(logger))
	hasher := password.NewHasher(2)
	recorder := audit.NewRecorder()
	users := identity.NewService(runner, outbox.NewEnqueuer(c), c, 24*time.Hour, 7*24*time.Hour,
		identity.WithAuthentication(hasher, recorder, []byte("0123456789abcdef0123456789abcdef"), logger))
	companies := tenant.NewService(runner, users, settings.NewTemplateSeeder(c), hasher, recorder, logger)
	configuration := settings.NewService(runner, recorder, project.Usage{}, c, logger)
	parties := party.NewService(runner, recorder, party.NoLedgers{}, project.Usage{}, c, logger)
	deps := project.Deps{Runner: runner, Audit: recorder, Clock: c, Logger: logger, Pipeline: configuration, Customers: parties,
		Locations: companies, Finance: project.UnavailableFinance{}, Costs: project.UnavailableCosts{}, Links: project.NoCommercialLinks{}, Storage: e2e.NewStorage()}
	for _, a := range adjust {
		a(&deps)
	}
	projects := project.NewService(deps)
	root := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(users, companies, configuration, parties, projects, nil, c, logger, nil, nil),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()},
		app.NewCommonMiddleware(logger, false, nil))
	return func() configurationClient {
		s := apitest.NewServer(t, root)
		contract.Default(t).Wrap(t, s.Client)
		return configurationClient{t: t, s: s}
	}
}

// send is do with any media type and a body of bytes: the uploads of files are multipart.
func (c configurationClient) send(method, path, ct string, body []byte, want int) []byte {
	c.t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), method, c.s.URL+path, bytes.NewReader(body))
	if err != nil {
		c.t.Fatal(err)
	}
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	resp, err := c.s.Client.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	if resp.StatusCode != want {
		c.t.Fatalf("%s %s: %d, want %d: %s", method, path, resp.StatusCode, want, raw)
	}
	return raw
}

// T-004-B601, T-004-B602 (004/FR-012, INV-15, SC-004, D-1, D-2 of plan §12.3; it gathers the canaries of T-004-B302 and T-004-B402):
// the server of the application is the first component of the canary check of 004. The logger is the one of `crm serve` (JSON,
// default level) and the middleware the production one. Invented canary values travel in the query string of the list and in the
// body of every route that has one, the 28 operations of the contract included the financial ones that are not installed (the
// margin query among them, with its two reference amounts), and in requests the server refuses, replays and conflicts. None may
// appear in what the server logs nor in the audit of the company; the check is not vacuous because every route has its lines.
func TestProjectRoutesLeaveNoCanaryInTheServerLogNorTheAudit(t *testing.T) {
	var logs bytes.Buffer
	admin := newProjectsLogAPI(t, slog.New(slog.NewJSONHandler(&logs, nil)))()
	signup := decodeInto[map[string]any](t, admin.do("POST", "/api/v1/auth/signup",
		`{"name":"Ana","email":"`+uuid.NewString()+`@example.com","password":"valid-password","company_name":"Empresa de Prueba SA","base_currency":"ARS","industry_template_code":"generic"}`, 201))
	tenantID := uuid.MustParse(signup["tenant"].(map[string]any)["id"].(string))
	customer := decodeInto[partyBody](t, admin.do("POST", "/api/v1/parties", `{"name":"Cliente de Prueba","phones":[{"number":"11 4567-8901"}],"roles":["customer"]}`, 201))
	stages := decodeInto[struct {
		Items []stageBody `json:"items"`
	}](t, admin.do("GET", "/api/v1/stages", "", 200))

	const (
		d1          = "d1-canario-p4-20261210"
		name        = "Obra Canario P4 Alta"
		address     = "Calle Canario 4401"
		description = "detalle-canario-p4-4402"
		renamed     = "Obra Canario P4 Cambio"
		moved       = "Pasaje Canario 4403"
		reason      = "motivo-canario-p4-4404"
		accepted    = "nota-canario-p4-4405"
		replayed    = "nota-canario-p4-4406"
		clashing    = "choque-canario-p4-4407"
		refused     = "rechazada-canario-p4-4408"
		invalid     = "invalida-canario-p4-4409"
		fileBytes   = "archivo-canario-p4-4410"
		fileName    = "nombre-canario-p4-4411"
		financial   = "finanzas-canario-p4-4412"
		arsAmount   = "774411220"
		usdAmount   = "774411330"
		agreed      = "774411440"
	)
	sent := map[string]int{}
	call := func(method, pattern, path, body string, want int) []byte {
		t.Helper()
		sent[method+" "+pattern]++
		return admin.do(method, path, body, want)
	}
	upload := func(path string, body []byte, ct string, want int) []byte {
		t.Helper()
		sent["POST /api/v1/projects/{projectId}/attachments"]++
		return admin.send("POST", path, ct, body, want)
	}

	// Creation (and its refusals), D-1 search with every filter, the sheet and the correction with a change of currency.
	request := uuid.NewString()
	made := decodeInto[projectResultBody](t, call("POST", "/api/v1/projects", "/api/v1/projects",
		`{"request_id":"`+request+`","name":"`+name+`","customer_id":"`+customer.ID+`","currency":"ARS","address":"`+address+`","description":"`+description+`"}`, 201)).Project
	call("POST", "/api/v1/projects", "/api/v1/projects",
		`{"request_id":"`+request+`","name":"`+name+`","customer_id":"`+customer.ID+`","currency":"ARS","address":"`+address+`","description":"`+description+`"}`, 201)
	call("POST", "/api/v1/projects", "/api/v1/projects", `{"request_id":"`+request+`","name":"`+clashing+`","customer_id":"`+customer.ID+`","currency":"ARS"}`, 409)
	call("POST", "/api/v1/projects", "/api/v1/projects", `{"request_id":"`+uuid.NewString()+`","name":"`+refused+`","customer_id":"`+customer.ID+`","currency":"ARS","unknown":"`+refused+`"}`, 400)
	call("POST", "/api/v1/projects", "/api/v1/projects", `{"request_id":"`+uuid.NewString()+`","name":"`+invalid+strings.Repeat("x", 120)+`","customer_id":"`+customer.ID+`","currency":"ARS"}`, 422)
	call("GET", "/api/v1/projects", "/api/v1/projects?q="+d1+"&customer_id="+customer.ID+"&stage_id="+stages.Items[0].ID+"&status=open&archived=include&overdue=false", "", 200)
	call("GET", "/api/v1/projects", "/api/v1/projects?q="+strings.ReplaceAll(name, " ", "+"), "", 200)
	base := "/api/v1/projects/" + made.ID
	call("GET", "/api/v1/projects/{projectId}", base, "", 200)
	call("PATCH", "/api/v1/projects/{projectId}", base, `{"expected_revision":1,"name":"`+renamed+`","address":"`+moved+`","currency":"USD","currency_change_reason":"`+reason+`"}`, 200)
	call("PATCH", "/api/v1/projects/{projectId}", base, `{"expected_revision":1,"name":"`+refused+`"}`, 409)
	call("GET", "/api/v1/projects/{projectId}/currency-history", base+"/currency-history", "", 200)
	call("PUT", "/api/v1/projects/{projectId}/stage", base+"/stage", `{"expected_revision":2,"stage_id":"`+stages.Items[1].ID+`"}`, 200)
	call("GET", "/api/v1/projects/{projectId}/stage-history", base+"/stage-history", "", 200)

	// Notes: one accepted, one replayed, a conflict of its request id, an unknown member and an invalid request id with a long body.
	notes := base + "/notes"
	replay := uuid.NewString()
	call("POST", "/api/v1/projects/{projectId}/notes", notes, `{"request_id":"`+uuid.NewString()+`","body":"`+accepted+`"}`, 201)
	call("POST", "/api/v1/projects/{projectId}/notes", notes, `{"request_id":"`+replay+`","body":"`+replayed+`"}`, 201)
	call("POST", "/api/v1/projects/{projectId}/notes", notes, `{"request_id":"`+replay+`","body":"`+replayed+`"}`, 201)
	call("POST", "/api/v1/projects/{projectId}/notes", notes, `{"request_id":"`+replay+`","body":"`+clashing+`"}`, 409)
	call("POST", "/api/v1/projects/{projectId}/notes", notes, `{"request_id":"`+uuid.NewString()+`","body":"`+refused+`","unknown":"`+refused+`"}`, 400)
	call("POST", "/api/v1/projects/{projectId}/notes", notes, `{"request_id":"nope","body":"`+invalid+strings.Repeat("x", 2000)+`"}`, 422)
	call("GET", "/api/v1/projects/{projectId}/notes", notes, "", 200)

	// Files: the canary is in the bytes and in the name the client gives; a refused one carries it too.
	files := base + "/attachments"
	data := append(filefixture.PDF(), []byte("\n%"+fileBytes)...)
	body, ct := attachmentMultipart(t, uuid.NewString(), data, fileName+".pdf")
	added := decodeInto[attachmentResultBody](t, upload(files, body, ct, 201)).Attachment
	bad, badCT := attachmentMultipart(t, uuid.NewString(), []byte("no es un archivo "+fileBytes), fileName+".pdf")
	upload(files, bad, badCT, 415)
	call("GET", "/api/v1/projects/{projectId}/attachments", files+"?include_removed=true", "", 200)
	sent["GET /api/v1/projects/{projectId}/attachments/{attachmentId}/content"]++
	if got := admin.send("GET", files+"/"+added.ID+"/content", "", nil, 200); !bytes.Equal(got, data) {
		t.Fatal("the file read back is not the one uploaded")
	}
	sent["DELETE /api/v1/projects/{projectId}/attachments/{attachmentId}"]++
	admin.send("DELETE", files+"/"+added.ID, "", nil, 204)

	// The financial routes are not installed: each answers its 409 with canary bodies, the margin query with its two amounts.
	money := func(amount, currency string) string {
		return `{"amount_cents":` + amount + `,"currency":"` + currency + `"}`
	}
	void := `{"request_id":"` + uuid.NewString() + `","expected_revision":3,"reason":"` + financial + `"}`
	for _, route := range []struct{ method, pattern, path, body string }{
		{"POST", "/api/v1/projects/ongoing", "/api/v1/projects/ongoing", `{"request_id":"` + uuid.NewString() + `","name":"` + financial + `","customer_id":"` + customer.ID +
			`","currency":"ARS","effective_date":"2026-12-01","agreed_amount":` + money(agreed, "ARS") + `,"collected_before":` + money("1", "ARS") + `}`},
		{"GET", "/api/v1/projects/{projectId}/finance", base + "/finance", ""},
		{"GET", "/api/v1/projects/{projectId}/receipts", base + "/receipts", ""},
		{"GET", "/api/v1/projects/{projectId}/adjustments", base + "/adjustments", ""},
		{"POST", "/api/v1/projects/{projectId}/adjustments", base + "/adjustments", `{"request_id":"` + uuid.NewString() + `","expected_revision":3,"kind":"addition","description":"` +
			financial + `","amount":` + money(agreed, "USD") + `,"effective_date":"2026-12-01"}`},
		{"POST", "/api/v1/projects/{projectId}/adjustments/{adjustmentId}/void", base + "/adjustments/" + uuid.NewString() + "/void", void},
		{"GET", "/api/v1/projects/{projectId}/payment-schedule/history", base + "/payment-schedule/history", ""},
		{"GET", "/api/v1/projects/{projectId}/payment-schedule", base + "/payment-schedule", ""},
		{"PUT", "/api/v1/projects/{projectId}/payment-schedule", base + "/payment-schedule", `{"expected_revision":3,"items":[{"description":"` + financial +
			`","due_date":"2026-12-31","amount":` + money(agreed, "USD") + `}]}`},
		{"DELETE", "/api/v1/projects/{projectId}/payment-schedule", base + "/payment-schedule", `{"expected_revision":3}`},
		{"POST", "/api/v1/projects/{projectId}/opening/void", base + "/opening/void", void},
		{"GET", "/api/v1/projects/{projectId}/costs", base + "/costs", ""},
		{"POST", "/api/v1/projects/{projectId}/margin-query", base + "/margin-query", `{"ars_reference":` + money(arsAmount, "ARS") + `,"usd_reference":` + money(usdAmount, "USD") + `}`},
	} {
		call(route.method, route.pattern, route.path, route.body, 409)
	}
	// A margin query whose body the server would refuse carries the canary as well.
	call("POST", "/api/v1/projects/{projectId}/margin-query", base+"/margin-query", `{"`+financial+`":"`+financial+`"}`, 409)

	// Archive and restore (the bodies carry the revision only, but the routes are in the sweep).
	revision := decodeInto[projectResultBody](t, call("GET", "/api/v1/projects/{projectId}", base, "", 200)).Project.Revision
	call("PUT", "/api/v1/projects/{projectId}/archive", base+"/archive", `{"expected_revision":`+strconv.FormatInt(revision, 10)+`}`, 200)
	call("POST", "/api/v1/projects/{projectId}/notes", notes, `{"request_id":"`+uuid.NewString()+`","body":"`+refused+`"}`, 409)
	call("DELETE", "/api/v1/projects/{projectId}/archive", base+"/archive", `{"expected_revision":`+strconv.FormatInt(revision+1, 10)+`}`, 200)

	// Every route of the contract has its lines, with the pattern as route and never the path or the query.
	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	routes := map[string]int{}
	requestIDs := map[string]bool{}
	var capabilityEvents []string
	traces := map[string][]string{}
	for _, line := range lines {
		var entry struct {
			Method, Route, Event string
			RequestID            string `json:"request_id"`
			Steps                []string
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("log line is not JSON: %q", line)
		}
		switch {
		case entry.Event == "capability_unavailable":
			capabilityEvents = append(capabilityEvents, entry.RequestID)
		case entry.Event == "project_trace":
			if _, twice := traces[entry.RequestID]; twice {
				t.Errorf("two traces for the request %s", entry.RequestID)
			}
			traces[entry.RequestID] = entry.Steps
		case strings.HasPrefix(entry.Route, "/api/v1/projects"):
			routes[entry.Method+" "+entry.Route]++
			requestIDs[entry.RequestID] = true
		}
	}
	if len(sent) != 28 {
		t.Fatalf("the check sent requests to %d routes of projects, want the 28 of the contract: %v", len(sent), sent)
	}
	for route, want := range sent {
		if routes[route] != want {
			t.Errorf("log lines of %s: %d, want %d", route, routes[route], want)
		}
	}
	for route := range routes {
		if _, ok := sent[route]; !ok {
			t.Errorf("log lines of %s, a route the check did not call: the route label is not the pattern", route)
		}
	}
	// T-004-B602 (plan §12.1): a capability that is missing is an event joined to the line of its request, not a line of its own.
	if len(capabilityEvents) != 14 {
		t.Errorf("%d capability_unavailable events, want one per financial request (14)", len(capabilityEvents))
	}
	for _, id := range capabilityEvents {
		if id == "" || !requestIDs[id] {
			t.Errorf("a capability_unavailable event with request_id %q, which is not the id of a request line", id)
		}
		if steps := traces[id]; len(steps) == 0 || !strings.HasPrefix(steps[len(steps)-1], "provider_") {
			t.Errorf("the trace of a financial request does not end at its provider: %v", steps)
		}
	}
	// Each request of the module has one trace, joined to its request line by the technical id (plan §12.1).
	if len(traces) != len(requestIDs) {
		t.Errorf("%d traces for %d request lines of projects", len(traces), len(requestIDs))
	}
	for id := range requestIDs {
		if _, ok := traces[id]; !ok {
			t.Errorf("the request %s has no trace", id)
		}
	}

	var digest, key string
	runner := db.NewTxRunner(pgtest.AppPool(t))
	if err := runner.InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT sha256, object_key FROM app.project_attachments WHERE id = $1`, added.ID).Scan(&digest, &key)
	}); err != nil {
		t.Fatal(err)
	}
	canaries := []string{d1, name, address, description, renamed, moved, reason, accepted, replayed, clashing, refused, invalid, fileBytes, fileName,
		financial, arsAmount, usdAmount, agreed, digest, key, "canario-p4", "canario p4"}
	log := strings.ToLower(logs.String())
	for _, canary := range canaries {
		if strings.Contains(log, strings.ToLower(canary)) {
			t.Errorf("the server log carries the canary %q", canary)
		}
	}
	// The audit of the company says who did what, never with what was sent; the rows are there, so the check is not vacuous.
	var audited, entries, stored int
	if err := runner.InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log a WHERE EXISTS (SELECT 1 FROM unnest($1::text[]) c WHERE a::text ILIKE '%'||c||'%')`,
			canaries).Scan(&audited); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(DISTINCT action) FROM app.audit_log WHERE action LIKE 'project.%'`).Scan(&entries); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.project_notes WHERE body LIKE '%canario-p4%'`).Scan(&stored)
	}); err != nil {
		t.Fatal(err)
	}
	if audited != 0 || entries != 9 || stored != 2 {
		t.Fatalf("audit rows with a canary: %d (want 0); kinds of project audit: %d (want 9); notes stored with a canary: %d (want 2)", audited, entries, stored)
	}
	t.Logf("log lines checked: %d; routes of projects: %d", len(lines), len(routes))
}
