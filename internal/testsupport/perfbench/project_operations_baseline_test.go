//go:build bench

package perfbench_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/google/uuid"
)

// The acceptance of NFR-001 for the operations of 004, as written in tasks.md (T-004-B603) and plan §13 before measuring.
const (
	operationalP95LimitMS = 300.0 // p95 of each operation: list/search, sheet and stage change
	baselineWarmUp        = 20    // requests per operation that are not measured
	baselineSamples       = 200   // measured requests per operation; p95 is the 190th of them in order (nearest rank)
	baselineProjects      = 100
	baselineNotes         = 700 // with baselineMoves, the 1,000 synthetic notes and changes of the sample
	baselineMoves         = 300
	baselineArchived      = 10
	// The usual list of the board: a street that many works share, open works only, a page of 20 (the default).
	baselineListQuery = "/api/v1/projects?q=martin&status=open&limit=20"
)

// projectBaselineVerdict is the rule: every operation was measured 200 times and its p95 is at most 300 ms.
func projectBaselineVerdict(p95 map[string]float64, samples map[string]int) bool {
	if len(p95) != 3 {
		return false
	}
	for op, v := range p95 {
		if samples[op] != baselineSamples || v > operationalP95LimitMS {
			return false
		}
	}
	return true
}

// discardStorage is the store of the files for the observation of memory: it reads what it is given and keeps nothing, so the
// bytes allocated are those of the request and not of a store held in memory.
type discardStorage struct{ put int64 }

func (s *discardStorage) Put(_ context.Context, _ string, r io.Reader, _ int64, _ string) error {
	n, err := io.Copy(io.Discard, r)
	s.put += n
	return err
}

func (*discardStorage) Get(context.Context, string) (io.ReadCloser, objectstore.ObjectInfo, error) {
	return nil, objectstore.ObjectInfo{}, objectstore.ErrNotFound
}

func (*discardStorage) Delete(context.Context, string) error { return nil }

type operationResult struct {
	Operation   string       `json:"operation"`
	Request     string       `json:"request"`
	Summary     distribution `json:"summary"`
	LatenciesMS []float64    `json:"latencies_ms"` // the 200 measured requests, in the order they were sent
}

type memoryObservation struct {
	Case           string  `json:"case"`
	BodyBytes      int     `json:"body_bytes"`
	Status         int     `json:"status"`
	AllocatedBytes uint64  `json:"allocated_bytes"`
	AllocatedRatio float64 `json:"allocated_per_body_byte"`
}

// hostDescription is what the operating system says of the machine; it is evidence, so a failure is recorded as such.
func hostDescription(ctx context.Context) map[string]string {
	out := map[string]string{"goos": runtime.GOOS, "goarch": runtime.GOARCH, "go": runtime.Version(), "cpus": strconv.Itoa(runtime.NumCPU())}
	if runtime.GOOS == "darwin" {
		for key, name := range map[string]string{"cpu_model": "machdep.cpu.brand_string", "host_memory_bytes": "hw.memsize", "os_version": "kern.osproductversion"} {
			if v, err := exec.CommandContext(ctx, "sysctl", "-n", name).Output(); err == nil {
				out[key] = strings.TrimSpace(string(v))
			} else {
				out[key] = "unknown: " + err.Error()
			}
		}
	}
	if runtime.GOOS == "linux" {
		for key, field := range map[string][2]string{"cpu_model": {"/proc/cpuinfo", "model name"}, "host_memory": {"/proc/meminfo", "MemTotal"}, "os_version": {"/etc/os-release", "PRETTY_NAME"}} {
			out[key] = "unknown"
			data, _ := os.ReadFile(field[0])
			for line := range strings.Lines(string(data)) {
				if strings.HasPrefix(line, field[1]) {
					out[key] = strings.Trim(line[len(field[1]):], " \t\n:=\"")
					break
				}
			}
		}
	}
	if v, err := exec.CommandContext(ctx, "docker", "info", "--format", "{{.ServerVersion}} {{.NCPU}} {{.MemTotal}}").Output(); err == nil {
		f := strings.Fields(string(v))
		if len(f) == 3 {
			out["docker_server"], out["docker_cpus"], out["docker_memory_bytes"] = f[0], f[1], f[2]
		}
	}
	return out
}

// T-004-B603 (004/NFR-001, NFR-002, SC-003, SC-004, plan §13): the base session of NFR-001. One company with 100 projects (open,
// closed and archived) and 1,000 synthetic notes and stage changes; one session of its administrator; for each operation 20
// requests that are not measured and 200 that are, one after the other, through the router and the middleware of production
// in process (no network, no TLS): the list with its usual search, the sheet, and the stage change, which alternates two open
// stages with the current revision. The rule is p95 <= 300 ms for each (the 190th of 200). The 15 MiB file, the one over the
// limit and the observation of memory close NFR-002 next to the cases of phase 4. If the rule fails the run says so and stops: an
// optimization comes from the evidence (T-004-B604), and pg_trgm or a new order of locks goes back to the architect.
// Run alone with: PERFBENCH_ARTIFACT_DIR=<dir> go test -v -tags=bench -run '^TestProjectOperationsBaseline$' -timeout 30m ./internal/testsupport/perfbench/
func TestProjectOperationsBaseline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Minute)
	defer cancel()
	dir := artifactDir(t)
	e := newEnvironment(t, ctx)
	r := rand.New(rand.NewPCG(20261210, 4))
	host := hostDescription(ctx)
	t.Logf("BENCH host %v", host)

	// The company, with the pipeline of the generic template, and its services as `crm serve` builds them.
	reg, err := e.templated.Register(ctx, signupInput(), identity.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	admin := reg.Session.Principal
	c := clock.Real{}
	recorder := audit.NewRecorder()
	configuration := settings.NewService(e.runner, recorder, project.Usage{}, c, e.logger)
	parties := party.NewService(e.runner, recorder, party.NoLedgers{}, project.Usage{}, c, e.logger)
	files := &discardStorage{}
	projects := project.NewService(project.Deps{Runner: e.runner, Audit: recorder, Clock: c, Logger: e.logger, Pipeline: configuration, Customers: parties,
		Locations: e.templated, Finance: project.UnavailableFinance{}, Costs: project.UnavailableCosts{}, Links: project.NoCommercialLinks{}, Storage: files})
	root := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(e.users, e.templated, configuration, parties, projects, nil, c, e.logger, nil, nil),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: http.NotFoundHandler()}, app.NewCommonMiddleware(e.logger, false, nil))

	// --- the sample ------------------------------------------------------------------------------------------------
	stages, err := configuration.ListStages(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	var open, closed []uuid.UUID
	for _, s := range stages {
		if s.Type == "open" {
			open = append(open, s.ID)
		} else {
			closed = append(closed, s.ID)
		}
	}
	if len(open) != 3 || len(closed) != 2 {
		t.Fatalf("the generic pipeline has %d open and %d closed stages, want 3 and 2", len(open), len(closed))
	}
	var customers []uuid.UUID
	for i := 0; i < 30; i++ {
		p, err := parties.Create(ctx, admin, party.NewParty{Name: firstNames[r.IntN(len(firstNames))] + " " + surnames[r.IntN(len(surnames))],
			Phones: []party.PhoneInput{{Number: "11 " + digitsN(r, 4) + "-" + digitsN(r, 4)}}, Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
		if err != nil {
			t.Fatal(err)
		}
		customers = append(customers, p.ID)
	}
	works := []string{"Cerramiento", "Ventanas", "Portón", "Baranda", "Mampara", "Frente", "Cocina", "Placard"}
	streets := []string{"Av. San Martín", "Belgrano", "Rivadavia", "Mitre", "Sarmiento", "Calle 12", "Moreno"}
	type seeded struct {
		id       uuid.UUID
		revision int64
		stage    uuid.UUID
	}
	var all []seeded
	for i := 0; i < baselineProjects; i++ {
		street := streets[i%len(streets)]
		if i%3 == 0 {
			street = streets[0] // a third of the works are on the same avenue: the usual search finds more than a page
		}
		address := fmt.Sprintf("%s %d", street, 100+r.IntN(4900))
		var delivery *string
		if i%2 == 0 {
			d := time.Now().AddDate(0, 0, r.IntN(120)-30).Format(time.DateOnly)
			delivery = &d
		}
		p, err := projects.Create(ctx, admin, project.NewProject{RequestID: uuid.New(), Name: works[r.IntN(len(works))] + " " + surnames[r.IntN(len(surnames))],
			CustomerID: customers[r.IntN(len(customers))], Currency: "ARS", Address: &address, EstimatedDeliveryDate: delivery}, project.RequestMeta{})
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, seeded{p.ID, p.Revision, open[0]})
	}
	note := func(i int) string {
		return fmt.Sprintf("Visita %d: medir vanos, confirmar color y herrajes con %s antes del corte.", i, firstNames[i%len(firstNames)])
	}
	for i := 0; i < baselineNotes; i++ {
		k := r.IntN(len(all))
		res, err := projects.AddNote(ctx, admin, all[k].id, project.NewNote{RequestID: uuid.New(), Body: note(i)}, project.RequestMeta{})
		if err != nil {
			t.Fatal(err)
		}
		all[k].revision = res.ProjectRevision
	}
	// Stage changes: the first 80 projects stay open and move among the open stages; the last 20 end won or lost.
	for i := 0; i < baselineMoves; i++ {
		k := r.IntN(80)
		if i >= baselineMoves-20 {
			k = 80 + (i - (baselineMoves - 20))
		}
		// Every change is a real one: a move to the stage the project is in records nothing.
		to := open[1+i%2]
		if to == all[k].stage {
			to = open[2-i%2]
		}
		if k >= 80 {
			to = closed[k%2]
		}
		res, err := projects.MoveStage(ctx, admin, all[k].id, all[k].revision, to, project.RequestMeta{})
		if err != nil {
			t.Fatalf("move %d: %v", i, err)
		}
		all[k].revision, all[k].stage = res.Project.Revision, to
	}
	for k := 70; k < 70+baselineArchived; k++ {
		res, err := projects.Archive(ctx, admin, all[k].id, all[k].revision, project.RequestMeta{})
		if err != nil {
			t.Fatal(err)
		}
		all[k].revision = res.Project.Revision
	}
	if _, err := e.super.Exec(ctx, `VACUUM (ANALYZE) app.projects, app.project_notes, app.project_stage_changes, app.parties, app.party_roles`); err != nil {
		t.Fatal(err)
	}
	var count struct{ projects, notes, changes, archived, closedN int }
	if err := e.super.QueryRow(ctx, `SELECT (SELECT count(*) FROM app.projects WHERE tenant_id = $1), (SELECT count(*) FROM app.project_notes WHERE tenant_id = $1),
		(SELECT count(*) FROM app.project_stage_changes WHERE tenant_id = $1), (SELECT count(*) FROM app.projects WHERE tenant_id = $1 AND archived_at IS NOT NULL),
		(SELECT count(*) FROM app.projects WHERE tenant_id = $1 AND stage_id = ANY($2))`, reg.Tenant.ID, closed).
		Scan(&count.projects, &count.notes, &count.changes, &count.archived, &count.closedN); err != nil {
		t.Fatal(err)
	}
	if count.projects != baselineProjects || count.notes != baselineNotes || count.changes != baselineProjects+baselineMoves || count.archived != baselineArchived {
		t.Fatalf("seeded %+v", count)
	}
	seededSample := map[string]any{"projects": count.projects, "notes": count.notes, "stage_changes": count.changes, "initial_stage_events": baselineProjects,
		"synthetic_notes_and_changes": baselineNotes + baselineMoves, "archived": count.archived, "closed": count.closedN, "customers": len(customers)}
	t.Logf("BENCH sample %v", seededSample)

	// --- the measurement -------------------------------------------------------------------------------------------
	cookie := &http.Cookie{Name: identity.SessionCookieName, Value: reg.Session.RawToken}
	send := func(method, path string, body []byte, ct string) (time.Duration, *httptest.ResponseRecorder) {
		req := httptest.NewRequestWithContext(ctx, method, "https://crm.example.test"+path, bytes.NewReader(body))
		req.RemoteAddr = "198.18.0.1:4567"
		req.AddCookie(cookie)
		if ct != "" {
			req.Header.Set("Content-Type", ct)
			req.Header.Set("Origin", "https://crm.example.test")
		}
		rec := httptest.NewRecorder()
		started := time.Now()
		root.ServeHTTP(rec, req)
		return time.Since(started), rec
	}
	expect := func(rec *httptest.ResponseRecorder, want int, what string) {
		if rec.Code != want {
			t.Fatalf("%s: %d, want %d: %s", what, rec.Code, want, rec.Body.String())
		}
	}
	var listed struct {
		Items   []json.RawMessage `json:"items"`
		HasMore bool              `json:"has_more"`
	}
	_, rec := send("GET", baselineListQuery, nil, "")
	expect(rec, 200, "list")
	if err := json.Unmarshal(rec.Body.Bytes(), &listed); err != nil || len(listed.Items) != 20 || !listed.HasMore {
		t.Fatalf("the usual search must fill a page of 20 with more behind it: %d items, more=%v, %v", len(listed.Items), listed.HasMore, err)
	}

	// The 10 projects whose stage is changed are open and not archived; each one alternates between the two other open stages.
	movers := all[:10]
	moverStage := make([]int, len(movers))
	operations := []struct {
		name, request string
		call          func(i int) time.Duration
	}{
		{"list_search", "GET " + baselineListQuery, func(int) time.Duration {
			d, rec := send("GET", baselineListQuery, nil, "")
			expect(rec, 200, "list")
			return d
		}},
		{"sheet", "GET /api/v1/projects/{projectId} (the 100 projects in turn)", func(i int) time.Duration {
			d, rec := send("GET", "/api/v1/projects/"+all[(i+baselineProjects)%baselineProjects].id.String(), nil, "")
			expect(rec, 200, "sheet")
			return d
		}},
		{"stage_change", "PUT /api/v1/projects/{projectId}/stage (10 open projects in turn, alternating Aprobado and En curso, current revision)", func(i int) time.Duration {
			k := (i + 10*baselineSamples) % len(movers)
			moverStage[k] = 1 - moverStage[k]
			body := fmt.Sprintf(`{"expected_revision":%d,"stage_id":"%s"}`, movers[k].revision, open[1+moverStage[k]])
			d, rec := send("PUT", "/api/v1/projects/"+movers[k].id.String()+"/stage", []byte(body), "application/json")
			expect(rec, 200, "stage change")
			var moved struct {
				Project struct{ Revision int64 } `json:"project"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &moved); err != nil || moved.Project.Revision != movers[k].revision+1 {
				t.Fatalf("stage change did not move: %s", rec.Body.String())
			}
			movers[k].revision = moved.Project.Revision
			return d
		}},
	}
	// The movers start in a stage that is neither of the two the measurement alternates, or in one of them: align them first.
	for k := range movers {
		body := fmt.Sprintf(`{"expected_revision":%d,"stage_id":"%s"}`, movers[k].revision, open[2])
		_, rec := send("PUT", "/api/v1/projects/"+movers[k].id.String()+"/stage", []byte(body), "application/json")
		if rec.Code != 200 {
			t.Fatalf("aligning mover %d: %d %s", k, rec.Code, rec.Body.String())
		}
		var moved struct {
			Project struct{ Revision int64 } `json:"project"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &moved); err != nil {
			t.Fatal(err)
		}
		movers[k].revision = moved.Project.Revision
		moverStage[k] = 1 // so the first measured change goes to open[1]
	}

	results := map[string]any{"rule": map[string]any{"p95_limit_ms": operationalP95LimitMS, "warm_up": baselineWarmUp, "samples": baselineSamples,
		"p95": "nearest rank, the 190th of 200 in order"}, "sample": seededSample, "host": host,
		"note": "in-process requests through app.NewRootHandler with the production middleware (JSON logger to a discarding writer), real PostgreSQL in a container; no network, no TLS"}
	var measured []operationResult
	p95 := map[string]float64{}
	samples := map[string]int{}
	loadStart := currentLoad(t)
	for _, op := range operations {
		for i := 0; i < baselineWarmUp; i++ {
			op.call(-1 - i)
		}
		var values []time.Duration
		var latencies []float64
		for i := 0; i < baselineSamples; i++ {
			d := op.call(i)
			values = append(values, d)
			latencies = append(latencies, float64(d.Nanoseconds())/1e6)
		}
		res := operationResult{Operation: op.name, Request: op.request, Summary: summarize(values), LatenciesMS: latencies}
		measured = append(measured, res)
		p95[op.name], samples[op.name] = res.Summary.P95MS, res.Summary.Samples
		t.Logf("BENCH %s samples=%d p50=%.3f p95=%.3f max=%.3f", op.name, res.Summary.Samples, res.Summary.P50MS, res.Summary.P95MS, res.Summary.MaxMS)
	}
	results["operations"] = measured
	results["load_average"] = map[string]float64{"start": loadStart, "end": currentLoad(t)}

	// The plan of the list statement, as the service sends it, as the role of the company.
	probe := &sample{ID: "explain/list"}
	if _, err := projects.List(context.WithValue(ctx, sampleKey{}, probe), admin, project.ListFilter{Query: "martin", Status: "open", Archived: "exclude", Limit: 20}); err != nil {
		t.Fatal(err)
	}
	ev, ok := lastEvent(probe.Events, "ListProjects")
	if !ok {
		t.Fatal("no ListProjects statement traced")
	}
	plan := explain(t, ctx, e, reg.Tenant.ID, ev)
	if err := os.WriteFile(filepath.Join(dir, "explain-list-search.txt"), []byte(plan), 0600); err != nil {
		t.Fatal(err)
	}

	// --- NFR-002: the file of the limit, one byte over it, and what each request allocates ------------------------------
	const mib15 = 15 * 1024 * 1024
	var memory []memoryObservation
	for _, tc := range []struct {
		name string
		size int
		want int
	}{{"15 MiB PDF (the limit)", mib15, 201}, {"15 MiB + 1 byte PDF", mib15 + 1, 413}} {
		var b bytes.Buffer
		m := multipart.NewWriter(&b)
		if err := m.WriteField("request_id", uuid.NewString()); err != nil {
			t.Fatal(err)
		}
		h := textproto.MIMEHeader{}
		h.Set("Content-Disposition", `form-data; name="file"; filename="plano.pdf"`)
		h.Set("Content-Type", "application/pdf")
		part, err := m.CreatePart(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(filefixture.Pad(filefixture.PDF(), tc.size)); err != nil {
			t.Fatal(err)
		}
		if err := m.Close(); err != nil {
			t.Fatal(err)
		}
		body := b.Bytes()
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		_, rec := send("POST", "/api/v1/projects/"+all[0].id.String()+"/attachments", body, m.FormDataContentType())
		runtime.ReadMemStats(&after)
		expect(rec, tc.want, tc.name)
		allocated := after.TotalAlloc - before.TotalAlloc
		memory = append(memory, memoryObservation{Case: tc.name, BodyBytes: len(body), Status: rec.Code, AllocatedBytes: allocated,
			AllocatedRatio: float64(allocated) / float64(len(body))})
		t.Logf("BENCH memory case=%q body_bytes=%d status=%d allocated_bytes=%d per_body_byte=%.2f", tc.name, len(body), rec.Code, allocated, float64(allocated)/float64(len(body)))
	}
	if files.put != mib15 {
		t.Fatalf("the store received %d bytes, want the %d of the file of the limit", files.put, mib15)
	}
	results["nfr_002_memory"] = memory

	passed := projectBaselineVerdict(p95, samples)
	results["passed"] = passed
	logMeasurement(t, "T-004-B603", map[string]any{"p95_ms": p95, "samples": samples, "passed": passed})
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "results.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("BENCH baseline T-004-B603 passed=%t p95=%v", passed, p95)
	if !passed {
		t.Errorf("BENCH baseline T-004-B603 failed: diagnose with the EXPLAIN and the latencies; a query or index change comes from that evidence (T-004-B604), pg_trgm or a new lock order goes back to the architect")
	}
}
