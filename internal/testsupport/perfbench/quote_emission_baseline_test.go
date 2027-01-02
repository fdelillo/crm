//go:build bench

package perfbench_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log/slog"
	"math/rand/v2"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/quote/pdf"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/tenant"
	"github.com/google/uuid"
)

// The acceptance of SC-002 and the targets of plan §13 of 005, as written in tasks.md (T-005-B603) before measuring.
const (
	documentP95LimitMS  = 3000.0 // p95 of a preview and of a whole emission, each on its own
	readingP95LimitMS   = 500.0  // p95 of the list and of the sheet
	publicP95LimitMS    = 200.0  // p95 of a public download up to its authorization, without the store
	documentSamples     = 200    // measured requests per operation and size
	documentWarmUp      = 10
	documentConcurrency = 5
	documentProjects    = 10
	maxLogoBytes        = 2 << 20
	maxContentBytes     = 64 << 10
	quotesInTheList     = 10000
	sentInTheList       = 100
)

// measured is one operation of the run: its latencies, what failed and what each request spent in every step of its trace.
type measured struct {
	Operation   string                  `json:"operation"`
	Items       int                     `json:"items"`
	LimitMS     float64                 `json:"limit_p95_ms"`
	Failures    int                     `json:"failures"`
	Summary     distribution            `json:"summary"`
	Steps       map[string]distribution `json:"steps,omitempty"`
	LatenciesMS []float64               `json:"latencies_ms"` // in the order they finished
}

// quoteVerdict is the rule: every operation has its samples, no failure and a p95 under its limit. within says so of the numbers; closes, which is what
// SC-002 needs, asks for the store of production too (005/SC-002).
func quoteVerdict(results []measured, samples int, store string) (within, closes bool) {
	within = len(results) > 0
	for _, m := range results {
		if m.Summary.Samples != samples || m.Failures != 0 || m.Summary.P95MS >= m.LimitMS {
			within = false
		}
	}
	return within, within && store == realStore
}

// traceLog keeps the traces of the requests (event quote_trace) by their request id.
type traceLog struct {
	mu     sync.Mutex
	traces map[string]trace
}

type trace struct {
	answer time.Duration // until the answer started
	steps  []string
}

func (l *traceLog) Write(line []byte) (int, error) {
	var entry struct {
		Event     string
		RequestID string  `json:"request_id"`
		AnswerMS  float64 `json:"answer_ms"`
		Steps     []string
	}
	if err := json.Unmarshal(line, &entry); err == nil && entry.Event == "quote_trace" {
		l.mu.Lock()
		l.traces[entry.RequestID] = trace{time.Duration(entry.AnswerMS * float64(time.Millisecond)), entry.Steps}
		l.mu.Unlock()
	}
	return len(line), nil
}

// steps are the times of a request by step. The transactions of an emission are told apart: the one that reads the draft and the one that confirms.
func (l *traceLog) steps(t *testing.T, id string) map[string]time.Duration {
	t.Helper()
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[string]time.Duration{}
	for _, step := range l.traces[id].steps {
		parts := strings.Split(step, ":")
		name, took := parts[0], parts[len(parts)-1]
		if name == "db" {
			name = "tx_read"
			if _, read := out[name]; read {
				name = "tx_confirm"
			}
		}
		ms, err := strconv.ParseFloat(strings.TrimSuffix(took, "ms"), 64)
		if err != nil {
			t.Fatalf("step %q: %v", step, err)
		}
		out[name] += time.Duration(ms * float64(time.Millisecond))
	}
	if len(out) == 0 {
		t.Fatalf("the request %s has no trace", id)
	}
	out["until_the_answer"] = l.traces[id].answer
	return out
}

// largeLogo is a PNG of 2000x2000, the largest image that is accepted, with transparency and a size as near as possible to the 2 MiB of the limit
// without passing it: noise for as many rows as fit and a gradient below.
func largeLogo(t *testing.T) []byte {
	t.Helper()
	const side = 2000
	encode := func(noisy int) []byte {
		r := rand.New(rand.NewPCG(20270102, 5))
		img := image.NewNRGBA(image.Rect(0, 0, side, side))
		for y := range side {
			for x := range side {
				c := color.NRGBA{uint8(y / 8), 90, 160, 200}
				if y < noisy {
					v := r.Uint32()
					c = color.NRGBA{uint8(v), uint8(v >> 8), uint8(v >> 16), 200}
				}
				img.SetNRGBA(x, y, c)
			}
		}
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	rows := 345
	data := encode(rows)
	for len(data) > maxLogoBytes {
		rows -= 5
		data = encode(rows)
	}
	if len(data) < maxLogoBytes*95/100 {
		t.Fatalf("logo of %d bytes, want nearly %d", len(data), maxLogoBytes)
	}
	return data
}

// spanish is invented text of exactly n characters, with accents, that wraps as the text of a user does.
func spanish(r *rand.Rand, n int) string {
	words := []string{"portón", "corredizo", "de", "aluminio", "línea", "módena", "con", "vidrio", "laminado", "y", "herrajes", "según", "medición", "en", "obra", "colocación", "incluida", "ñandubay"}
	var out []rune
	for len(out) < n {
		out = append(out, []rune(words[r.IntN(len(words))]+" ")...)
	}
	out = out[:n]
	out[0], out[n-1] = 'P', 'n'
	return string(out)
}

// quoteContent is the body of a PUT, which may have 64 KiB. With 50 items every text has the most characters its field takes: 500 in each item, 60 payment
// terms and 2,000 characters of conditions and of observations. With 5 it is an ordinary quote.
func quoteContent(t *testing.T, r *rand.Rand, items int) []byte {
	t.Helper()
	body := func(description int) []byte {
		terms, free, label := 2, 300, 40
		if items == 50 {
			terms, free, label = 60, 2000, 60
		}
		list := make([]map[string]any, items)
		for i := range list {
			list[i] = map[string]any{"description": spanish(r, description), "unit": "square_meter", "quantity": "2", "width_m": "1.5", "height_m": "2.2",
				"unit_price": map[string]any{"amount_cents": 1234567, "currency": "ARS"}}
		}
		payments := make([]map[string]any, terms)
		for i := range payments {
			points := 10000 / terms
			if i == 0 {
				points += 10000 % terms
			}
			payments[i] = map[string]any{"description": spanish(r, label), "basis_points": points, "due_kind": "approval_offset", "offset_days": i}
		}
		data, err := json.Marshal(map[string]any{"request_id": uuid.Nil, "expected_revision": 1, "title": "Aberturas de la obra", "validity_days": 30,
			"terms": spanish(r, free), "observations": spanish(r, free), "discount": map[string]any{"kind": "percent", "basis_points": 500},
			"vat": map[string]any{"kind": "rate", "basis_points": 2100}, "items": list, "payment_terms": payments})
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	data := body(80)
	if items == 50 {
		data = body(500)
	}
	if len(data) > maxContentBytes {
		t.Fatalf("a body of %d bytes, the limit is %d", len(data), maxContentBytes)
	}
	return data
}

// quoteBench is a company with its logo and its projects behind the router and the middleware of production, in process (no network, no TLS).
type quoteBench struct {
	t        *testing.T
	ctx      context.Context
	e        *environment
	root     http.Handler
	traces   *traceLog
	quotes   *quote.Service
	admin    authz.Principal
	cookie   *http.Cookie
	projects []uuid.UUID
	store    string
	logo     []byte
	rand     *rand.Rand
	requests int
	mu       sync.Mutex
}

func newQuoteBench(t *testing.T, ctx context.Context) *quoteBench {
	t.Helper()
	b := &quoteBench{t: t, ctx: ctx, e: newEnvironment(t, ctx), traces: &traceLog{traces: map[string]trace{}}, rand: rand.New(rand.NewPCG(20270102, 5))}
	storage, name := benchStore(t)
	b.store = name
	e, c, recorder := b.e, clock.Real{}, audit.NewRecorder()
	logger := slog.New(slog.NewJSONHandler(b.traces, nil))
	encoded, err := e.hasher.Hash(ctx, plain)
	if err != nil {
		t.Fatal(err)
	}
	companies := tenant.NewService(e.runner, e.users, settings.NewTemplateSeeder(c), prehashed{e.hasher, encoded}, recorder, logger, tenant.WithObjectStorage(storage))
	configuration := settings.NewService(e.runner, recorder, project.Usage{}, c, logger)
	parties := party.NewService(e.runner, recorder, party.NoLedgers{}, project.Usage{}, c, logger)
	projects := project.NewService(project.Deps{Runner: e.runner, Audit: recorder, Clock: c, Logger: logger, Pipeline: configuration, Customers: parties, Locations: companies,
		Finance: project.UnavailableFinance{}, Costs: project.UnavailableCosts{}, Links: quote.NewProjectLinks(recorder, c), Storage: storage})
	links, err := quote.NewPublicLinks("https://crm.example.test", []quote.LinkKey{{Version: "bench", Key: []byte("quote-link-test-only-not-a-secre")}})
	if err != nil {
		t.Fatal(err)
	}
	b.quotes = quote.NewService(quote.Deps{Runner: e.runner, Audit: recorder, Clock: c, Logger: logger, Projects: projects, Defaults: configuration, Authors: e.users, Customers: parties,
		Company: companies, Renderer: pdf.New(), Storage: storage, Links: links, Ledger: quote.UnavailableApprovalLedger{}, ProjectApprovals: quote.UnavailableProjectApprovals{}})
	b.root = app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(e.users, companies, configuration, parties, projects, b.quotes, c, logger, nil, nil),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: http.NotFoundHandler()}, app.NewCommonMiddleware(logger, false, nil))

	reg, err := companies.Register(ctx, signupInput(), identity.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	b.admin, b.cookie = reg.Session.Principal, &http.Cookie{Name: identity.SessionCookieName, Value: reg.Session.RawToken}
	b.logo = largeLogo(t)
	var form bytes.Buffer
	m := multipart.NewWriter(&form)
	part, err := m.CreateFormFile("file", "logo.png")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write(b.logo)
	_ = m.Close()
	if _, rec := b.send("PUT", "/api/v1/tenant/logo", form.Bytes(), m.FormDataContentType()); rec.Code != 200 {
		t.Fatalf("logo: %d %s", rec.Code, rec.Body.String())
	}
	customer, err := parties.Create(ctx, b.admin, party.NewParty{Name: "Cliente de Prueba", Phones: []party.PhoneInput{{Number: "11 4567-8901"}}, Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	for i := range documentProjects {
		p, err := projects.Create(ctx, b.admin, project.NewProject{RequestID: uuid.New(), Name: fmt.Sprintf("Obra %d", i+1), CustomerID: customer.ID, Currency: "ARS"}, project.RequestMeta{})
		if err != nil {
			t.Fatal(err)
		}
		b.projects = append(b.projects, p.ID)
	}
	return b
}

// send is one request of the administrator, with no session for a public address, each one from an address of the network of its own.
func (b *quoteBench) send(method, path string, body []byte, ct string) (time.Duration, *httptest.ResponseRecorder) {
	b.mu.Lock()
	b.requests++
	n := b.requests
	b.mu.Unlock()
	req := httptest.NewRequestWithContext(b.ctx, method, "https://crm.example.test"+path, bytes.NewReader(body))
	req.RemoteAddr = fmt.Sprintf("198.18.%d.%d:4567", n/250%250, n%250+1)
	if !strings.HasPrefix(path, "/api/v1/public/") {
		req.AddCookie(b.cookie)
	}
	if ct != "" {
		req.Header.Set("Content-Type", ct)
		req.Header.Set("Origin", "https://crm.example.test")
	}
	rec := httptest.NewRecorder()
	started := time.Now()
	b.root.ServeHTTP(rec, req)
	return time.Since(started), rec
}

func (b *quoteBench) must(method, path string, body []byte, want int) []byte {
	b.t.Helper()
	ct := ""
	if body != nil {
		ct = "application/json"
	}
	_, rec := b.send(method, path, body, ct)
	if rec.Code != want {
		b.t.Fatalf("%s %s: %d, want %d: %s", method, path, rec.Code, want, rec.Body.String())
	}
	return rec.Body.Bytes()
}

// draft is a quote with its content, in the project of its turn.
func (b *quoteBench) draft(i int, content []byte) string {
	b.t.Helper()
	var made struct{ Quote struct{ ID string } }
	if err := json.Unmarshal(b.must("POST", "/api/v1/projects/"+b.projects[i%len(b.projects)].String()+"/quotes", fmt.Appendf(nil, `{"request_id":"%s","title":"Aberturas"}`, uuid.New()), 201), &made); err != nil {
		b.t.Fatal(err)
	}
	path := "/api/v1/quotes/" + made.Quote.ID
	b.must("PUT", path, bytes.Replace(content, []byte(uuid.Nil.String()), []byte(uuid.NewString()), 1), 200)
	return path
}

// call is a request to measure; measure sends them in order with `workers` at a time. The first ones, up to warmUp, are not measured.
type call struct {
	method, path string
	body         []byte
}

func (b *quoteBench) measure(name string, items int, limit float64, workers, warmUp int, calls []call, latency func(total time.Duration, steps map[string]time.Duration) time.Duration) measured {
	b.t.Helper()
	out := measured{Operation: name, Items: items, LimitMS: limit, Steps: map[string]distribution{}}
	var mu sync.Mutex
	var latencies []time.Duration
	steps := map[string][]time.Duration{}
	run := func(batch []call, count bool) {
		next := make(chan call)
		var wg sync.WaitGroup
		for range workers {
			wg.Go(func() {
				for c := range next {
					ct := ""
					if c.body != nil {
						ct = "application/json"
					}
					took, rec := b.send(c.method, c.path, c.body, ct)
					mu.Lock()
					switch {
					case rec.Code != 200:
						out.Failures++
						b.t.Errorf("%s: %d %s", name, rec.Code, rec.Body.String())
					case count:
						spent := b.traces.steps(b.t, rec.Header().Get("X-Request-Id"))
						latencies = append(latencies, latency(took, spent))
						for step, d := range spent {
							steps[step] = append(steps[step], d)
						}
					}
					mu.Unlock()
				}
			})
		}
		for _, c := range batch {
			next <- c
		}
		close(next)
		wg.Wait()
	}
	run(calls[:warmUp], false)
	run(calls[warmUp:], true)
	for _, d := range latencies {
		out.LatenciesMS = append(out.LatenciesMS, float64(d.Microseconds())/1000)
	}
	out.Summary = summarize(latencies)
	for step, values := range steps {
		out.Steps[step] = summarize(values)
	}
	b.t.Logf("BENCH %s items=%d workers=%d %+v failures=%d", name, items, workers, out.Summary, out.Failures)
	for _, step := range slices.Sorted(mapKeys(out.Steps)) {
		b.t.Logf("BENCH   %s %+v", step, out.Steps[step])
	}
	return out
}

func mapKeys[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

func whole(total time.Duration, _ map[string]time.Duration) time.Duration { return total }

// finish writes the evidence and applies the rule.
func (b *quoteBench) finish(name, file string, results []measured, sample map[string]any) {
	b.t.Helper()
	within, closes := quoteVerdict(results, documentSamples, b.store)
	host := hostDescription(b.ctx)
	evidence := map[string]any{"task": "T-005-B603", "run": os.Getenv("PERFBENCH_RUN"), "at": time.Now().UTC().Format(time.RFC3339), "commit": os.Getenv("PERFBENCH_COMMIT"), "host": host,
		"postgres": postgresDigest, "store": b.store, "pool_max_conns": b.e.pool.Config().MaxConns, "sample": sample, "operations": results, "within_targets": within, "closes_the_criterion": closes}
	data, err := json.MarshalIndent(evidence, "", "  ")
	if err != nil {
		b.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(artifactDir(b.t), file), append(data, '\n'), 0600); err != nil {
		b.t.Fatal(err)
	}
	b.t.Logf("BENCH host %v", host)
	b.t.Logf("BENCH sample %v", sample)
	b.t.Logf("BENCH %s within_targets=%t store=%s closes_the_criterion=%t", name, within, b.store, closes)
	if !within {
		b.t.Errorf("BENCH %s failed: the design decides before any scope is cut (005/SC-002, T-005-B603)", name)
	}
}

// T-005-B603 (005/SC-002, plan §13): the previews, the whole emissions and the public downloads of quotes of 5 and 50 items. The company has a logo of
// 2 MiB and 2000x2000 with transparency; the 50 items have every text at its limit. For each size there are 10 requests that are not measured and 200 that are,
// five at a time from different projects. An emission is measured whole, with its logo, its render, its Put and its two transactions, and each step apart. A public
// download is measured up to its authorization: the time of the store is taken out. The rule is a p95 under 3 s for each document and under 200 ms for the authorization.
// It closes SC-002 only with the real store.
// Run alone with: PERFBENCH_ARTIFACT_DIR=<dir> go test -v -tags=bench -run '^TestQuoteEmissionBaseline$' -timeout 30m ./internal/testsupport/perfbench/
func TestQuoteEmissionBaseline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Minute)
	defer cancel()
	b := newQuoteBench(t, ctx)
	sample := map[string]any{"concurrency": documentConcurrency, "projects": documentProjects, "warm_up": documentWarmUp, "samples": documentSamples, "logo_bytes": len(b.logo), "logo_pixels": "2000x2000 RGBA"}
	var results []measured
	for _, items := range []int{5, 50} {
		content := quoteContent(t, b.rand, items)
		sample[fmt.Sprintf("content_bytes_%d_items", items)] = len(content)
		var previews, emissions, downloads []call
		for i := range documentWarmUp + documentSamples {
			path := b.draft(i, content)
			previews = append(previews, call{"POST", path + "/preview", []byte(`{"expected_revision":2}`)})
			emissions = append(emissions, call{"POST", path + "/send", fmt.Appendf(nil, `{"request_id":"%s","expected_revision":2,"expected_project_revision":1}`, uuid.New())})
			downloads = append(downloads, call{"GET", path, nil})
		}
		results = append(results, b.measure("preview", items, documentP95LimitMS, documentConcurrency, documentWarmUp, previews, whole),
			b.measure("send", items, documentP95LimitMS, documentConcurrency, documentWarmUp, emissions, whole))
		if t.Failed() {
			t.FailNow()
		}
		var size, pages int
		if err := b.e.super.QueryRow(ctx, `SELECT max(byte_size), max(page_count) FROM app.quote_documents d WHERE (SELECT count(*) FROM app.quote_items i WHERE i.quote_id = d.quote_id) = $1`, items).
			Scan(&size, &pages); err != nil {
			t.Fatal(err)
		}
		sample[fmt.Sprintf("pdf_bytes_%d_items", items)], sample[fmt.Sprintf("pdf_pages_%d_items", items)] = size, pages
		for i := range downloads {
			var share struct {
				URL string `json:"public_pdf_url"`
			}
			if err := json.Unmarshal(b.must("GET", downloads[i].path+"/share", nil, 200), &share); err != nil {
				t.Fatal(err)
			}
			downloads[i].path = strings.TrimPrefix(share.URL, "https://crm.example.test")
		}
		results = append(results, b.measure("public_authorization", items, publicP95LimitMS, documentConcurrency, documentWarmUp, downloads,
			func(_ time.Duration, steps map[string]time.Duration) time.Duration {
				return steps["until_the_answer"] - steps["store_get"]
			}))
	}
	b.finish("T-005-B603 documents", "results-documents.json", results, sample)
}

// T-005-B603 (005/plan §13): the list of a project and the sheet, in a company with 10,000 quotes. All of them are in the same project, the worst case of the list, with five
// items each, and the newest 100 are sent, so the first page has documents, links and capabilities to read. Each reading has 10 requests that are not measured and
// 200 that are, one after the other; the rule is a p95 under 500 ms.
// Run alone with: PERFBENCH_ARTIFACT_DIR=<dir> go test -v -tags=bench -run '^TestQuoteReadingBaseline$' -timeout 30m ./internal/testsupport/perfbench/
func TestQuoteReadingBaseline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Minute)
	defer cancel()
	b := newQuoteBench(t, ctx)
	b.projects = b.projects[:1]
	large := b.draft(0, quoteContent(t, b.rand, 50))
	first := b.draft(0, quoteContent(t, b.rand, 5))
	source := uuid.MustParse(first[strings.LastIndex(first, "/")+1:])
	started := time.Now()
	var newest []uuid.UUID
	for i := 2; i < quotesInTheList; i++ {
		copied, err := b.quotes.Duplicate(ctx, b.admin, source, quote.NewCopy{RequestID: uuid.New(), ExpectedRevision: 2, ExpectedProjectRevision: 1}, quote.RequestMeta{})
		if err != nil {
			t.Fatal(err)
		}
		if i >= quotesInTheList-sentInTheList {
			newest = append(newest, copied.Quote.ID)
		}
	}
	for _, id := range newest {
		if _, err := b.quotes.Send(ctx, b.admin, id, quote.NewEmission{RequestID: uuid.New(), ExpectedRevision: 1, ExpectedProjectRevision: 1}, quote.RequestMeta{}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := b.e.super.Exec(ctx, `VACUUM (ANALYZE) app.quotes, app.quote_items, app.quote_payment_terms, app.quote_documents, app.quote_links, app.quote_commands, app.quote_events`); err != nil {
		t.Fatal(err)
	}
	var quotes, items int
	if err := b.e.super.QueryRow(ctx, `SELECT (SELECT count(*) FROM app.quotes), (SELECT count(*) FROM app.quote_items)`).Scan(&quotes, &items); err != nil || quotes != quotesInTheList {
		t.Fatalf("%d quotes, %v", quotes, err)
	}
	t.Logf("BENCH seeded in %s", time.Since(started))
	list := "/api/v1/projects/" + b.projects[0].String() + "/quotes"
	var results []measured
	for _, reading := range []struct {
		name, path string
		items      int
	}{{"list_first_page", list + "?limit=100", 5}, {"list_last_page", list + "?limit=100&offset=9900", 5}, {"list_sent", list + "?limit=100&status=sent", 5}, {"list_default", list, 5},
		{"sheet", large, 50}, {"sheet_sent", "/api/v1/quotes/" + newest[0].String(), 5}} {
		calls := slices.Repeat([]call{{"GET", reading.path, nil}}, documentWarmUp+documentSamples)
		results = append(results, b.measure(reading.name, reading.items, readingP95LimitMS, 1, documentWarmUp, calls, whole))
	}
	b.finish("T-005-B603 readings", "results-readings.json", results, map[string]any{"quotes": quotes, "quotes_in_the_project": quotesInTheList, "items": items, "sent": len(newest),
		"warm_up": documentWarmUp, "samples": documentSamples, "concurrency": 1})
}

// T-005-B603: the rule of the run, before any measurement: a missing sample, a failure or a p95 at its limit is not a pass, and a store that is not the one of
// production closes nothing.
func TestQuoteVerdict(t *testing.T) {
	good := measured{LimitMS: 3000, Summary: distribution{Samples: 200, P95MS: 2999.9}}
	with := func(change func(*measured)) []measured {
		m := good
		change(&m)
		return []measured{good, m}
	}
	for name, c := range map[string]struct {
		results        []measured
		store          string
		within, closes bool
	}{
		"all hold":             {[]measured{good, good}, realStore, true, true},
		"with the stand-in":    {[]measured{good, good}, standInStore, true, false},
		"at the limit":         {with(func(m *measured) { m.Summary.P95MS = 3000 }), realStore, false, false},
		"a failure":            {with(func(m *measured) { m.Failures = 1 }), realStore, false, false},
		"fewer samples":        {with(func(m *measured) { m.Summary.Samples = 199 }), realStore, false, false},
		"nothing was measured": {nil, realStore, false, false},
	} {
		if within, closes := quoteVerdict(c.results, 200, c.store); within != c.within || closes != c.closes {
			t.Errorf("%s: %t, %t", name, within, closes)
		}
	}
}
