//go:build integration

package app_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"expvar"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/google/uuid"
)

// breakable is a store and a renderer that fail when they are told to, with an error that says what no log may say.
type breakable struct {
	objectstore.ObjectStorage
	quote.DocumentRenderer
	putDown, getDown, renderDown atomic.Bool
	leak                         string
}

func (b *breakable) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	if b.putDown.Load() {
		return fmt.Errorf("%w: %s %s", objectstore.ErrUnavailable, key, b.leak)
	}
	return b.ObjectStorage.Put(ctx, key, r, size, contentType)
}

func (b *breakable) Get(ctx context.Context, key string) (io.ReadCloser, objectstore.ObjectInfo, error) {
	if b.getDown.Load() {
		return nil, objectstore.ObjectInfo{}, fmt.Errorf("%w: %s %s", objectstore.ErrUnavailable, key, b.leak)
	}
	return b.ObjectStorage.Get(ctx, key)
}

func (b *breakable) Render(ctx context.Context, s quote.DocumentSnapshot) (quote.RenderedPDF, error) {
	if b.renderDown.Load() {
		return quote.RenderedPDF{}, errors.New(b.leak + " " + s.Title + " " + s.Customer.Name)
	}
	return b.DocumentRenderer.Render(ctx, s)
}

// T-005-B601, T-005-B602 (005/FR-018, SC-002, INV-16, D-1 of plan §12.3): the server of the application is the first component of the canary
// check of 005; the proxy, the CDN and the APM are checked in the deployment (docs/operacion-despliegue.md). Invented values go in every
// text, amount, reason, query and made-up part of a path of the 15 operations, in requests that are accepted, repeated and refused with
// 400, 401, 403, 404, 405, 409, 413, 415, 422, 429, 500 and 503, and in the errors of the store and of the renderer. None of them, nor the
// signature, the link, the key of the signature, the key of an object nor its digest, may be in what the server logs, in its counters
// nor in the audit of the company. It is not vacuous: every operation has its lines, and the values are in the database.
func TestQuoteRoutesLeaveNoCanaryInTheServerLogNorTheAudit(t *testing.T) {
	const (
		title      = "titulo-canario-q6-5501"
		retitled   = "retitulo-canario-q6-5502"
		terms      = "condiciones-canario-q6-5503"
		notes      = "observaciones-canario-q6-5504"
		item       = "item-canario-q6-5505"
		payment    = "cuota-canario-q6-5506"
		reason     = "motivo-canario-q6-5507"
		refused    = "rechazado-canario-q6-5508"
		query      = "consulta-canario-q6-5509"
		madeUp     = "firma-canario-q6-5510"
		provider   = "proveedor-canario-q6-5511"
		phone      = "1155120066"
		customer   = "Cliente Canario Q6"
		price      = "774455130"
		quoteTotal = "1548910260"
	)
	var logs bytes.Buffer
	module := &faultyRunner{}
	parts := &breakable{leak: provider}
	a := newQuotesAPI(t, slog.New(slog.NewJSONHandler(&logs, nil)), func(d *quote.Deps) {
		module.TxRunner, d.Runner = d.Runner, module
		parts.ObjectStorage, parts.DocumentRenderer = d.Storage, d.Renderer
		d.Storage, d.Renderer = parts, parts
	})
	party := createPartyAs(t, a.f, a.f.A, customer, phone)
	project := createProjectAs(t, a.f, a.f.A, party.ID, "Obra de prueba")
	logs.Reset() // from here on, only the requests below
	sent := map[string]int{}
	call := func(who, method, pattern, path, ct, body string, want int) []byte {
		t.Helper()
		sent[method+" "+pattern]++
		return a.do(who, method, path, ct, body, want).Body.Bytes()
	}
	post := func(who, pattern, path, body string, want int) []byte {
		t.Helper()
		return call(who, "POST", pattern, path, "application/json", body, want)
	}
	const (
		collection = "/api/v1/projects/{projectId}/quotes"
		one        = "/api/v1/quotes/{quoteId}"
		shared     = "/api/v1/public/quotes/{tenantId}/{linkId}/{signature}/pdf"
	)
	quotes := "/api/v1/projects/" + project.ID.String() + "/quotes"
	content := func(requestID string, revision int, title string) string {
		return `{"request_id":"` + requestID + `","expected_revision":` + itoa(revision) + `,"title":"` + title + `","validity_days":30,"terms":"` + terms +
			`","observations":"` + notes + `","discount":null,"vat":{"kind":"none"},"items":[{"description":"` + item + `","unit":"unit","quantity":"2","unit_price":{"amount_cents":` +
			price + `,"currency":"ARS"}}],"payment_terms":[{"description":"` + payment + `","basis_points":10000,"due_kind":"approval_offset","offset_days":0}]}`
	}

	// Creation, with a replay and every refusal of its body; the list and the sheet with a query.
	rid := uuid.NewString()
	made := decodeQuoteResult(t, post("operator", collection, quotes, quoteBody(rid, title), 201)).Quote
	post("operator", collection, quotes, quoteBody(rid, title), 201)
	post("operator", collection, quotes, quoteBody(rid, refused), 409)
	post("operator", collection, quotes, `{"request_id":"`+uuid.NewString()+`","title":"x","`+refused+`":"`+refused+`"}`, 400)
	post("operator", collection, quotes, quoteBody(uuid.NewString(), refused+strings.Repeat("x", 300)), 422)
	post("operator", collection, quotes, quoteBody(uuid.NewString(), refused+strings.Repeat("x", 64<<10)), 413)
	call("operator", "POST", collection, quotes, "text/plain", quoteBody(uuid.NewString(), refused), 415)
	post("", collection, quotes, quoteBody(uuid.NewString(), refused), 401)
	call("operator", "GET", collection, quotes+"?limit=5", "", "", 200)
	call("operator", "GET", collection, quotes+"?q="+query, "", "", 200)
	path := "/api/v1/quotes/" + made.ID
	call("operator", "GET", one, path, "", "", 200)
	call("operator", "GET", one, "/api/v1/quotes/"+query, "", "", 404)

	// The content of the draft, the preview, a copy that is discarded.
	replace := uuid.NewString()
	call("operator", "PUT", one, path, "application/json", content(replace, 1, retitled), 200)
	call("operator", "PUT", one, path, "application/json", content(replace, 1, retitled), 200)
	call("operator", "PUT", one, path, "application/json", content(uuid.NewString(), 1, refused), 409)
	call("operator", "PUT", one, path, "application/json", strings.Replace(content(uuid.NewString(), 2, refused), `"2"`, `"`+refused+`"`, 1), 422)
	post("operator", one+"/preview", path+"/preview", `{"expected_revision":2}`, 200)
	parts.renderDown.Store(true)
	post("operator", one+"/preview", path+"/preview", `{"expected_revision":2}`, 500)
	parts.renderDown.Store(false)
	copied := decodeQuoteResult(t, post("operator", one+"/duplicate", path+"/duplicate",
		`{"request_id":"`+uuid.NewString()+`","expected_revision":2,"expected_project_revision":1,"title":"`+title+`"}`, 201)).Quote
	post("operator", one+"/discard", "/api/v1/quotes/"+copied.ID+"/discard", retireBody(uuid.NewString(), 1, reason), 200)
	post("operator", one+"/discard", "/api/v1/quotes/"+copied.ID+"/discard", retireBody(uuid.NewString(), 1, refused), 409)

	// The emission, with the store and the database down first, and its downloads.
	send := uuid.NewString()
	parts.putDown.Store(true)
	post("operator", one+"/send", path+"/send", sendBody(send, 2, 1), 503)
	parts.putDown.Store(false)
	module.arm(fmt.Errorf("%w: %s", db.ErrUnavailable, provider), nil)
	post("operator", one+"/send", path+"/send", sendBody(send, 2, 1), 503)
	module.arm(nil, nil)
	post("operator", one+"/send", path+"/send", sendBody(send, 2, 1), 200)
	call("operator", "GET", one+"/pdf", path+"/pdf", "", "", 200)
	share := decodeInto[shareBody](t, call("operator", "GET", one+"/share", path+"/share", "", "", 200))
	public := share.PublicPDFURL[strings.Index(share.PublicPDFURL, "/api/"):]
	pieces := strings.Split(public, "/") // "", api, v1, public, quotes, tenant, link, signature, pdf
	link, signature := pieces[6], pieces[7]
	get := func(path string, want int) { t.Helper(); call("", "GET", shared, path, "", "", want) }
	get(public, 200)
	get(public+"?q="+query, 200)
	get(strings.Replace(public, signature, madeUp, 1), 404)
	get("/api/v1/public/quotes/"+madeUp+"/"+madeUp+"/"+signature+"/pdf", 404)
	parts.getDown.Store(true)
	get(public, 503)
	call("operator", "GET", one+"/pdf", path+"/pdf", "", "", 503)
	parts.getDown.Store(false)
	module.arm(fmt.Errorf("%w: %s", db.ErrUnavailable, provider), nil)
	get(public, 503)
	module.arm(nil, nil)
	// What no route answers carries the secret too: another method, more or less path.
	for target, want := range map[string]int{"POST " + public: 405, "DELETE " + public: 405, "GET " + public + "/" + madeUp: 404, "GET " + strings.TrimSuffix(public, "/pdf"): 404,
		"PATCH " + path + "?q=" + query: 405, "GET /" + madeUp + "?u=" + public: 503} {
		method, address, _ := strings.Cut(target, " ")
		rec := httptest.NewRecorder()
		a.h.ServeHTTP(rec, httptest.NewRequest(method, address, strings.NewReader(refused)))
		if rec.Code != want || strings.Contains(rec.Body.String(), signature) || strings.Contains(rec.Body.String(), madeUp) {
			t.Errorf("%s: %d, want %d: %s", method, rec.Code, want, rec.Body.String())
		}
	}
	for range 6 { // the quota of the link: ten, four of them spent above
		get(public, 200)
	}
	get(public, 429)

	// The actions that are not installed, the revocation and the cancellation.
	approval := `{"request_id":"` + uuid.NewString() + `","expected_revision":3,"reference":"` + refused + `","reason":"` + refused + `"}`
	post("admin", one+"/approve", path+"/approve", approval, 409)
	post("operator", one+"/approve", path+"/approve", approval, 403)
	post("admin", one+"/void-approval", path+"/void-approval", approval, 409)
	post("operator", one+"/revoke-link", path+"/revoke-link", retireBody(uuid.NewString(), 3, refused), 403)
	post("admin", one+"/revoke-link", path+"/revoke-link", retireBody(uuid.NewString(), 3, reason), 200)
	post("admin", one+"/cancel", path+"/cancel", retireBody(uuid.NewString(), 4, reason), 200)

	// One request line and one trace per request, under the pattern of its route.
	routes, traces, requests := map[string]int{}, map[string]int{}, map[string]string{}
	events := map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var entry struct {
			Method, Route, Event string
			RequestID            string `json:"request_id"`
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("log line is not JSON: %q", line)
		}
		events[entry.Event]++
		switch {
		case entry.Event == "quote_trace":
			traces[entry.RequestID]++
		case entry.Event != "" && strings.HasPrefix(entry.Event, "quote_") && entry.RequestID == "":
			t.Errorf("an event with no request id: %s", line)
		case entry.Route != "":
			if _, known := quote.OperationName(entry.Method, entry.Route); known {
				routes[entry.Method+" "+entry.Route]++
				requests[entry.RequestID] = entry.Method + " " + entry.Route
			}
		}
	}
	if len(sent) != 15 {
		t.Errorf("the check sent requests to %d operations, want the 15 of the contract: %v", len(sent), sent)
	}
	for route, want := range sent {
		if routes[route] != want {
			t.Errorf("request lines of %s: %d, want %d", route, routes[route], want)
		}
	}
	// A request with no session ends before the module, so it has a line and no trace.
	if without := len(requests) - len(traces); without != 1 {
		t.Errorf("%d requests without a trace, want the one with no session", without)
	}
	for id, n := range traces {
		if n != 1 || requests[id] == "" {
			t.Errorf("%d traces for the request %s %s", n, id, requests[id])
		}
	}
	// What the plan asks an operator to see, each at its command or its failure (005/plan §12.1).
	for event, want := range map[string]int{"quote_command_committed": 7, "quote_command_conflict": 3, "quote_document_failed": 2, "quote_capability_unavailable": 2} {
		if events[event] != want {
			t.Errorf("%d events %s, want %d", events[event], event, want)
		}
	}

	var key, digest, stored string
	var audited, entries int
	linkKey := "quote-link-test-only-not-a-secre"
	canaries := []string{title, retitled, terms, notes, item, payment, reason, refused, query, madeUp, provider, phone, customer, price, quoteTotal, "canario",
		signature, strings.TrimPrefix(signature, "test."), link, public, linkKey, hex.EncodeToString([]byte(linkKey)), base64.StdEncoding.EncodeToString([]byte(linkKey)),
		base64.RawURLEncoding.EncodeToString([]byte(linkKey)), share.PublicPDFURL}
	if err := a.f.Runner.InTenantTx(context.Background(), a.f.A.ID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT object_key, encode(content_digest, 'hex'), snapshot::text FROM app.quote_documents WHERE quote_id = $1`, made.ID).
			Scan(&key, &digest, &stored); err != nil {
			return err
		}
		canaries = append(canaries, key, digest)
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log a WHERE action LIKE 'quote.%' AND EXISTS (SELECT 1 FROM unnest($1::text[]) c WHERE a::text ILIKE '%'||c||'%')`,
			canaries).Scan(&audited); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(DISTINCT action) FROM app.audit_log WHERE action LIKE 'quote.%'`).Scan(&entries)
	}); err != nil {
		t.Fatal(err)
	}
	if audited != 0 || entries != 7 {
		t.Errorf("%d rows of the audit with a canary, want none; %d kinds of entries, want 7", audited, entries)
	}
	for _, text := range []string{retitled, terms, item, customer, price, quoteTotal} {
		if !strings.Contains(stored, text) {
			t.Errorf("the check is vacuous: the document does not say %q", text)
		}
	}
	metrics := ""
	expvar.Do(func(v expvar.KeyValue) {
		if strings.HasPrefix(v.Key, "quote_") {
			metrics += v.Key + " " + v.Value.String() + "\n"
		}
	})
	for where, text := range map[string]string{"log": strings.ToLower(logs.String()), "metrics": strings.ToLower(metrics)} {
		for _, canary := range canaries {
			if at := strings.Index(text, strings.ToLower(canary)); at >= 0 {
				t.Errorf("the %s of the server has the canary %q: …%s…", where, canary, text[max(0, at-120):min(len(text), at+60)])
			}
		}
	}
	for _, id := range []string{a.f.A.ID.String(), made.ID, project.ID.String()} {
		if strings.Contains(metrics, id) {
			t.Errorf("a counter says an id: %s", metrics)
		}
	}
}
