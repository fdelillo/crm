//go:build integration

package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/google/uuid"
)

// sendQuoteAs gives a new quote of a company its content and sends it. It leaves it at revision 3.
func sendQuoteAs(t *testing.T, f *e2e.Scenario, c e2e.Company, q quote.Quote) {
	t.Helper()
	writeContent(t, f, c, q)
	got, err := f.Quotes.Send(context.Background(), c.Users["admin"].Principal, q.ID, quote.NewEmission{RequestID: uuid.New(), ExpectedRevision: 2, ExpectedProjectRevision: 1}, quote.RequestMeta{})
	if err != nil || got.Quote.Revision != 3 {
		t.Fatalf("send %q: revision %d, %v", q.Title, got.Quote.Revision, err)
	}
}

// publicPathAs is the path of the public link of a sent quote: /api/v1/public/quotes/{tenantId}/{linkId}/{signature}/pdf.
func publicPathAs(t *testing.T, f *e2e.Scenario, c e2e.Company, id uuid.UUID) string {
	t.Helper()
	share, err := f.Quotes.Share(context.Background(), c.Users["admin"].Principal, id)
	if err != nil {
		t.Fatal(err)
	}
	path, ok := strings.CutPrefix(share.PublicPDFURL, e2e.PublicOrigin)
	if !ok || strings.Count(path, "/") != 8 {
		t.Fatalf("public address = %s", share.PublicPDFURL)
	}
	return path
}

// emittedPDF is the document of a sent quote, as its company downloads it.
func emittedPDF(t *testing.T, f *e2e.Scenario, c e2e.Company, id uuid.UUID) []byte {
	t.Helper()
	pdf, err := f.Quotes.DownloadPDF(context.Background(), c.Users["admin"].Principal, id)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(pdf.Body)
	if closeErr := pdf.Body.Close(); err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	return data
}

func sendBody(requestID string, revision, projectRevision int) string {
	return `{"request_id":"` + requestID + `","expected_revision":` + itoa(revision) + `,"expected_project_revision":` + itoa(projectRevision) + `}`
}

// emissionBody is what an emission adds to the sheet and to the receipt.
type emissionBody struct {
	Quote struct {
		Document struct {
			ID         string `json:"id"`
			IssuedOn   string `json:"issued_on"`
			ValidUntil string `json:"valid_until"`
			ByteSize   int64  `json:"byte_size"`
		} `json:"document"`
		Link struct {
			ID        string  `json:"id"`
			RevokedAt *string `json:"revoked_at"`
		} `json:"link"`
	} `json:"quote"`
	Receipt struct {
		DocumentID string `json:"document_id"`
	} `json:"receipt"`
}

type shareBody struct {
	PublicPDFURL           string  `json:"public_pdf_url"`
	WhatsAppURL            *string `json:"whatsapp_url"`
	EmailURL               *string `json:"email_url"`
	AttachmentDownloadPath string  `json:"attachment_download_path"`
}

// assertPDFDownload checks a download against the document: the same bytes, whole, as a file that nobody caches, indexes nor opens in place.
func assertPDFDownload(t *testing.T, rec *httptest.ResponseRecorder, want []byte) {
	t.Helper()
	if rec.Code != 200 || !bytes.HasPrefix(want, []byte("%PDF-")) || !bytes.Equal(rec.Body.Bytes(), want) {
		t.Fatalf("status %d with %d bytes, want the %d of the document", rec.Code, rec.Body.Len(), len(want))
	}
	for header, value := range map[string]string{
		"Content-Type": "application/pdf", "Content-Length": strconv.Itoa(len(want)), "Content-Disposition": `attachment; filename="PR-0001.pdf"`,
		"Cache-Control": "no-store", "X-Content-Type-Options": "nosniff", "X-Robots-Tag": "noindex, nofollow, noarchive", "Referrer-Policy": "no-referrer",
		"ETag": "", "Last-Modified": "", "Accept-Ranges": "", "Set-Cookie": "", "Access-Control-Allow-Origin": "",
	} {
		if got := rec.Header().Get(header); got != value {
			t.Errorf("%s = %q, want %q", header, got, value)
		}
	}
}

// T-005-B501, T-005-B505 (005/US-3, FR-005, FR-006, FR-014, FR-018, P-2, contract): through the router of production, an Operator sends,
// downloads and shares, and only an administrator closes the link. The client opens the link with no session. Every exchange matches the
// contract, and the request log has neither the signature nor who the quote is for.
func TestQuotesHTTPEmission(t *testing.T) {
	a := newProjectsAPI(t)
	q := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	writeContent(t, a.f, a.f.A, q)
	path, rid := "/api/v1/quotes/"+q.ID.String(), uuid.NewString()
	raw := a.json("operator", "POST", path+"/send", sendBody(rid, 2, 1), 200).Body.Bytes()
	sent, extra := decodeQuoteResult(t, raw), decodeInto[emissionBody](t, raw)
	if sent.Quote.Status != "sent" || sent.Quote.Revision != 3 || sent.Receipt.Kind != "send" || extra.Receipt.DocumentID != extra.Quote.Document.ID || extra.Quote.Link.RevokedAt != nil {
		t.Fatalf("sent = %s", raw)
	}
	for name, on := range sent.Quote.Capabilities {
		if on != (name == "duplicate" || name == "discard" || name == "download_pdf" || name == "share") {
			t.Errorf("capability %s of an Operator over a sent quote = %v", name, on)
		}
	}
	replay := a.json("operator", "POST", path+"/send", sendBody(rid, 2, 1), 200).Body.Bytes()
	if !bytes.Equal(replay, raw) {
		t.Errorf("replay = %s, want %s", replay, raw)
	}
	pdf := emittedPDF(t, a.f, a.f.A, q.ID)
	if int64(len(pdf)) != extra.Quote.Document.ByteSize {
		t.Errorf("%d bytes, want %d", len(pdf), extra.Quote.Document.ByteSize)
	}
	for _, who := range []string{"admin", "operator"} {
		assertPDFDownload(t, a.raw(who, "GET", path+"/pdf", "", nil, "", 200), pdf)
	}

	shared := decodeInto[shareBody](t, a.do("operator", "GET", path+"/share", "", "", 200).Body.Bytes())
	public := strings.TrimPrefix(shared.PublicPDFURL, e2e.PublicOrigin)
	if shared.WhatsAppURL == nil || !strings.HasPrefix(*shared.WhatsAppURL, "https://wa.me/5491145678901?text=") || shared.EmailURL != nil || shared.AttachmentDownloadPath != path+"/pdf" ||
		!strings.Contains(public, extra.Quote.Link.ID) {
		t.Fatalf("share = %+v", shared)
	}
	before := a.f.Snapshot(t, a.f.A.ID)
	for name, cookie := range map[string]*http.Cookie{"no session": nil, "the session of another company": a.f.B.Users["admin"].Cookie, "a user who was disabled": a.f.A.Users["disabled_password"].Cookie,
		"a cookie nobody gave": {Name: a.f.A.Users["admin"].Cookie.Name, Value: "invented"}} {
		t.Run(name, func(t *testing.T) {
			assertPDFDownload(t, isolationRequest(t, a.h, context.Background(), cookie, "GET", public, "", nil, `"anything"`, 200), pdf)
		})
	}
	// No range and no condition gives a part of the document or a 304.
	req := httptest.NewRequest("GET", public, nil)
	for header, value := range map[string]string{"Range": "bytes=0-10", "If-None-Match": "*", "If-Modified-Since": "Fri, 01 Jan 2100 00:00:00 GMT"} {
		req.Header.Set(header, value)
	}
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	assertPDFDownload(t, rec, pdf)
	for _, method := range []string{"POST", "PUT", "DELETE"} {
		rec := httptest.NewRecorder()
		a.h.ServeHTTP(rec, httptest.NewRequest(method, public, nil))
		if rec.Code != 405 || bytes.Contains(rec.Body.Bytes(), []byte("%PDF")) {
			t.Errorf("%s = %d", method, rec.Code)
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)

	a.json("operator", "POST", path+"/revoke-link", retireBody(uuid.NewString(), 3, "Error"), 403)
	revoked := decodeInto[emissionBody](t, a.json("admin", "POST", path+"/revoke-link", retireBody(uuid.NewString(), 3, "Se mandó a otra persona"), 200).Body.Bytes())
	if revoked.Quote.Link.RevokedAt == nil {
		t.Error("the link is still open")
	}
	if got := problemCode(t, a.do("", "GET", public, "", "", 404)); got != "not_found" {
		t.Errorf("revoked link: %s", got)
	}
	if got := problemCode(t, a.do("operator", "GET", path+"/share", "", "", 409)); got != "invalid_state" {
		t.Errorf("share of a revoked link: %s", got)
	}
	assertPDFDownload(t, a.raw("operator", "GET", path+"/pdf", "", nil, "", 200), pdf)
}

// T-005-B501 (005/US-3.2, INV-1, INV-8, contract, plan §8.1): the answers of an emission, a download, a share and a revocation that cannot
// be: every one matches the contract and none writes anything.
func TestQuotesHTTPEmissionRefusals(t *testing.T) {
	a := newProjectsAPI(t)
	empty := createQuoteAs(t, a.f, a.f.A, "Vacía")
	ready := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	writeContent(t, a.f, a.f.A, ready)
	sent := createQuoteAs(t, a.f, a.f.A, "Enviada")
	sendQuoteAs(t, a.f, a.f.A, sent)
	foreign := createQuoteAs(t, a.f, a.f.B, "Ajena")
	sendQuoteAs(t, a.f, a.f.B, foreign)
	before, objects := a.f.Snapshot(t, a.f.A.ID), strings.Join(a.f.Storage.Keys(), " ")
	rid := uuid.NewString()
	for name, c := range map[string]struct {
		id, action, body string
		status           int
		code             string
	}{
		"send with no body":              {ready.ID.String(), "/send", `{}`, 422, "validation_failed:expected_project_revision/required"},
		"send without project revision":  {ready.ID.String(), "/send", `{"request_id":"` + rid + `","expected_revision":2}`, 422, "validation_failed:expected_project_revision/required"},
		"send with a null revision":      {ready.ID.String(), "/send", `{"request_id":"` + rid + `","expected_revision":null,"expected_project_revision":1}`, 400, "malformed_request"},
		"send with an unknown field":     {ready.ID.String(), "/send", `{"request_id":"` + rid + `","expected_revision":2,"expected_project_revision":1,"sent_at":"2026-01-01"}`, 400, "malformed_request"},
		"send without items":             {empty.ID.String(), "/send", sendBody(rid, 1, 1), 422, "validation_failed:items/required"},
		"send an old revision":           {ready.ID.String(), "/send", sendBody(rid, 1, 1), 409, "invalid_state"},
		"send for an old project":        {ready.ID.String(), "/send", sendBody(rid, 2, 2), 409, "invalid_state"},
		"send twice":                     {sent.ID.String(), "/send", sendBody(rid, 3, 1), 409, "invalid_state"},
		"send of another company":        {foreign.ID.String(), "/send", sendBody(rid, 3, 1), 404, "not_found"},
		"send of an absent quote":        {uuid.NewString(), "/send", sendBody(rid, 1, 1), 404, "not_found"},
		"revoke without a reason":        {sent.ID.String(), "/revoke-link", `{"request_id":"` + rid + `","expected_revision":3}`, 422, "validation_failed:reason/required"},
		"revoke the link of a draft":     {ready.ID.String(), "/revoke-link", retireBody(rid, 2, "Error"), 409, "invalid_state"},
		"revoke the link of another one": {foreign.ID.String(), "/revoke-link", retireBody(rid, 3, "Error"), 404, "not_found"},
	} {
		t.Run(name, func(t *testing.T) {
			rec := a.json("admin", "POST", "/api/v1/quotes/"+c.id+c.action, c.body, c.status)
			if got := problemCode(t, rec); got != c.code {
				t.Errorf("%s: %s", got, rec.Body.String())
			}
		})
	}
	for name, c := range map[string]struct {
		who, path string
		status    int
		code      string
	}{
		"PDF of a draft":                  {"admin", ready.ID.String() + "/pdf", 404, "not_found"},
		"PDF of another company":          {"admin", foreign.ID.String() + "/pdf", 404, "not_found"},
		"PDF of no id":                    {"admin", "no-uuid/pdf", 404, "not_found"},
		"PDF without a session":           {"", sent.ID.String() + "/pdf", 401, "unauthenticated"},
		"share of a draft":                {"operator", ready.ID.String() + "/share", 409, "invalid_state"},
		"share of another company":        {"operator", foreign.ID.String() + "/share", 404, "not_found"},
		"share of a quote with no sesion": {"", sent.ID.String() + "/share", 401, "unauthenticated"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := problemCode(t, a.do(c.who, "GET", "/api/v1/quotes/"+c.path, "", "", c.status)); got != c.code {
				t.Errorf("code = %s, want %s", got, c.code)
			}
		})
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	if got := strings.Join(a.f.Storage.Keys(), " "); got != objects {
		t.Errorf("objects = %s, want %s", got, objects)
	}
}

// T-005-B501 (005/US-3.7, DD-7, FR-014, INV-15): a link has its own quota and so does an address of the network. A made-up signature
// spends the one of the network and never opens a quota of a link; past it nothing is looked up, not even a right link.
func TestQuotesHTTPPublicQuotas(t *testing.T) {
	a := newProjectsAPI(t)
	first, second := createQuoteAs(t, a.f, a.f.A, "Una"), createQuoteAs(t, a.f, a.f.A, "Otra")
	sendQuoteAs(t, a.f, a.f.A, first)
	sendQuoteAs(t, a.f, a.f.A, second)
	one, other := publicPathAs(t, a.f, a.f.A, first.ID), publicPathAs(t, a.f, a.f.A, second.ID)
	for range 10 {
		a.raw("", "GET", one, "", nil, "", 200)
	}
	limited := a.do("", "GET", one, "", "", 429)
	if problemCode(t, limited) != "rate_limited" || limited.Header().Get("Retry-After") == "" || limited.Header().Get("X-Robots-Tag") == "" {
		t.Errorf("past the quota of the link: %v %s", limited.Header(), limited.Body.String())
	}
	a.raw("", "GET", other, "", nil, "", 200) // 12 of 20 of the network
	for range 8 {
		a.do("", "GET", other[:len(other)-len("/pdf")-1]+"!/pdf", "", "", 404)
	}
	for _, path := range []string{other, "/api/v1/public/quotes/a/b/c/pdf"} {
		if got := problemCode(t, a.do("", "GET", path, "", "", 429)); got != "rate_limited" {
			t.Errorf("past the quota of the network: %s", got)
		}
	}
}

// T-005-B501 (005/plan §8.2, §12.1): a document whose object is not there is the recoverable 503, by both doors, and never a part of it.
func TestQuotesHTTPMissingDocument(t *testing.T) {
	a := newProjectsAPI(t)
	q := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	sendQuoteAs(t, a.f, a.f.A, q)
	public := publicPathAs(t, a.f, a.f.A, q.ID)
	for _, key := range a.f.Storage.Keys() {
		if strings.Contains(key, "/quotes/") {
			if err := a.f.Storage.Delete(context.Background(), key); err != nil {
				t.Fatal(err)
			}
		}
	}
	for who, path := range map[string]string{"operator": "/api/v1/quotes/" + q.ID.String() + "/pdf", "": public} {
		rec := a.do(who, "GET", path, "", "", 503)
		var problem map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &problem); err != nil || problem["code"] != "service_unavailable" || rec.Header().Get("Content-Disposition") != "" {
			t.Errorf("%s: %s", path, rec.Body.String())
		}
	}
}

// T-005-B501 (005/US-3.6, INV-8, plan §4.3, contract 0.2.2): with a saved logo that cannot be used nobody sends: it is the 422 of the logo,
// which says what an administrator has to do, for both roles. There is no document, link, receipt, object nor change of status, and the
// same request sends the quote once the logo is replaced.
func TestQuotesHTTPSendWithASavedLogoThatCannotBeUsed(t *testing.T) {
	a := newProjectsAPI(t)
	q := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	writeContent(t, a.f, a.f.A, q)
	path, rid := "/api/v1/quotes/"+q.ID.String(), uuid.NewString()
	for name, data := range map[string][]byte{"cut PNG": a.f.A.Logo[:len(a.f.A.Logo)-12], "JPEG with too many scans": filefixture.JPEGWithScans(64, 64, 101)} {
		if err := a.f.Storage.Put(context.Background(), a.f.A.LogoKey, bytes.NewReader(data), int64(len(data)), "image/png"); err != nil {
			t.Fatal(err)
		}
		before, objects := a.f.Snapshot(t, a.f.A.ID), strings.Join(a.f.Storage.Keys(), " ")
		for _, who := range []string{"admin", "operator"} {
			rec := a.json(who, "POST", path+"/send", sendBody(rid, 2, 1), 422)
			if got := problemCode(t, rec); got != "validation_failed:logo/invalid_value" {
				t.Errorf("%s, %s: %s", name, who, got)
			}
			if got := decodeInto[struct{ Detail string }](t, rec.Body.Bytes()).Detail; !strings.Contains(got, "Administrador") || !strings.Contains(got, "logo") || rec.Header().Get("Retry-After") != "" {
				t.Errorf("%s, %s: detail = %q, Retry-After = %q", name, who, got, rec.Header().Get("Retry-After"))
			}
		}
		assertUnchanged(t, a.f, a.f.A.ID, before)
		if got := strings.Join(a.f.Storage.Keys(), " "); got != objects {
			t.Errorf("%s: objects = %s, want %s", name, got, objects)
		}
		if sheet := decodeInto[struct {
			Status   string           `json:"status"`
			Revision int64            `json:"revision"`
			Document *json.RawMessage `json:"document"`
			Link     *json.RawMessage `json:"link"`
		}](t, a.do("operator", "GET", path, "", "", 200).Body.Bytes()); sheet.Status != "draft" || sheet.Revision != 2 || sheet.Document != nil || sheet.Link != nil {
			t.Errorf("%s: sheet = %+v", name, sheet)
		}
	}
	body, ct := logoMultipart(t, filefixture.ProgressiveJPEG(), "file")
	a.raw("admin", "PUT", "/api/v1/tenant/logo", ct, body, "", 200)
	if got := decodeQuoteResult(t, a.json("operator", "POST", path+"/send", sendBody(rid, 2, 1), 200).Body.Bytes()); got.Quote.Status != "sent" {
		t.Errorf("after replacing the logo: %+v", got.Quote)
	}
}

// T-005-B503 (005/US-4.8, US-4.9, 004): through the PATCH of the project, what was sent fixes the customer and a change of currency
// invalidates it, with the warning of the contract of 004, and closes its link.
func TestProjectsHTTPChangeWithASentQuote(t *testing.T) {
	a := newProjectsAPI(t)
	q := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	sendQuoteAs(t, a.f, a.f.A, q)
	public := publicPathAs(t, a.f, a.f.A, q.ID)
	other := createPartyAs(t, a.f, a.f.A, "Otra persona", "11 4567-8901")
	path := "/api/v1/projects/" + q.ProjectID.String()
	if got := problemCode(t, a.json("admin", "PATCH", path, `{"expected_revision":1,"customer_id":"`+other.ID.String()+`"}`, 409)); got != "invalid_state" {
		t.Errorf("change of customer: %s", got)
	}
	changed := decodeInto[struct {
		Warnings []project.WarningCode `json:"warnings"`
	}](t, a.json("admin", "PATCH", path, `{"expected_revision":1,"currency":"USD","currency_change_reason":"En dólares"}`, 200).Body.Bytes())
	if len(changed.Warnings) != 1 || changed.Warnings[0] != project.WarningSentQuotesInvalidated {
		t.Errorf("warnings = %v", changed.Warnings)
	}
	a.do("", "GET", public, "", "", 404)
	sheet := decodeInto[struct {
		Currency       string  `json:"currency"`
		InvalidatedAt  *string `json:"invalidated_at"`
		LastRetirement struct {
			Kind string `json:"kind"`
		} `json:"last_retirement"`
	}](t, a.do("operator", "GET", "/api/v1/quotes/"+q.ID.String(), "", "", 200).Body.Bytes())
	if sheet.Currency != "ARS" || sheet.InvalidatedAt == nil || sheet.LastRetirement.Kind != "currency_invalidated" {
		t.Errorf("sheet = %+v", sheet)
	}
}
