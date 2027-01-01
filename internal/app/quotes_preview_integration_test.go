//go:build integration

package app_test

import (
	"bytes"
	"context"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/google/uuid"
)

// writeContent gives a new draft an item and a price, so it can be a document. It leaves it at revision 2.
func writeContent(t *testing.T, f *e2e.Scenario, c e2e.Company, q quote.Quote) {
	t.Helper()
	price := quote.Money{AmountCents: 150000, Currency: "ARS"}
	got, err := f.Quotes.Replace(context.Background(), c.Users["admin"].Principal, q.ID, quote.Replacement{RequestID: uuid.New(), ExpectedRevision: q.Revision,
		Title: q.Title, ValidityDays: 15, VAT: quote.VAT{Kind: "none"},
		Items: []quote.ItemInput{{Description: "Portón", Unit: quote.UnitUnit, Quantity: "1", UnitPrice: price}}}, quote.RequestMeta{})
	if err != nil || got.Quote.Revision != 2 {
		t.Fatalf("write the content of %q: revision %d, %v", q.Title, got.Quote.Revision, err)
	}
}

// T-005-B401, T-005-B403, T-005-B404 (005/US-3.1, FR-005, INV-8, contract, plan §10): through the router of production, with the
// renderer and the logo of the company, both roles get the PDF of the draft as a download that is never cached, indexed nor opened in
// place, and nothing is saved: no row and no object.
func TestQuotesHTTPPreview(t *testing.T) {
	a := newProjectsAPI(t)
	q := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	path := "/api/v1/quotes/" + q.ID.String()
	a.json("admin", "PUT", path, replaceBody(uuid.NewString(), 1), 200)
	before, objects := a.f.Snapshot(t, a.f.A.ID), strings.Join(a.f.Storage.Keys(), " ")
	for _, who := range []string{"admin", "operator"} {
		rec := a.json(who, "POST", path+"/preview", `{"expected_revision":2}`, 200)
		body := rec.Body.Bytes()
		if !bytes.HasPrefix(body, []byte("%PDF-")) || !bytes.Contains(body[len(body)-32:], []byte("%%EOF")) || !bytes.Contains(body, []byte("/Subtype /Image")) {
			t.Fatalf("%s: %d bytes that are not a PDF with the logo", who, len(body))
		}
		for header, want := range map[string]string{
			"Content-Type":           "application/pdf",
			"Content-Length":         strconv.Itoa(len(body)),
			"Content-Disposition":    `attachment; filename="PR-0001-borrador.pdf"`,
			"Cache-Control":          "no-store",
			"X-Content-Type-Options": "nosniff",
			"X-Robots-Tag":           "noindex, nofollow, noarchive",
			"Referrer-Policy":        "no-referrer",
		} {
			if got := rec.Header().Get(header); got != want {
				t.Errorf("%s: %s = %q, want %q", who, header, got, want)
			}
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	if got := strings.Join(a.f.Storage.Keys(), " "); got != objects {
		t.Errorf("objects = %s, want %s", got, objects)
	}
}

// T-005-B403 (005/US-3.1, INV-1, INV-8, contract, plan §8.1): the answers of a preview that cannot be: every one matches the contract
// and none saves anything.
func TestQuotesHTTPPreviewRefusals(t *testing.T) {
	a := newProjectsAPI(t)
	empty := createQuoteAs(t, a.f, a.f.A, "Vacía")
	ready := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	writeContent(t, a.f, a.f.A, ready)
	discarded := createQuoteAs(t, a.f, a.f.A, "Descartada")
	writeContent(t, a.f, a.f.A, discarded)
	a.json("admin", "POST", "/api/v1/quotes/"+discarded.ID.String()+"/discard", retireBody(uuid.NewString(), 2, "No va"), 200)
	foreign := createQuoteAs(t, a.f, a.f.B, "Ajena")
	writeContent(t, a.f, a.f.B, foreign)
	before := a.f.Snapshot(t, a.f.A.ID)

	path := func(id string) string { return "/api/v1/quotes/" + id + "/preview" }
	for name, c := range map[string]struct {
		id, body string
		status   int
		code     string
	}{
		"no revision":              {ready.ID.String(), `{}`, 422, "validation_failed:expected_revision/required"},
		"null revision":            {ready.ID.String(), `{"expected_revision":null}`, 400, "malformed_request"},
		"revision zero":            {ready.ID.String(), `{"expected_revision":0}`, 422, "validation_failed:expected_revision/invalid_value"},
		"no items":                 {empty.ID.String(), `{"expected_revision":1}`, 422, "validation_failed:items/required"},
		"an unknown field":         {ready.ID.String(), `{"expected_revision":2,"request_id":"` + uuid.NewString() + `"}`, 400, "malformed_request"},
		"revision that is text":    {ready.ID.String(), `{"expected_revision":"2"}`, 400, "malformed_request"},
		"not JSON":                 {ready.ID.String(), `{`, 400, "malformed_request"},
		"old revision":             {ready.ID.String(), `{"expected_revision":1}`, 409, "invalid_state"},
		"discarded":                {discarded.ID.String(), `{"expected_revision":3}`, 409, "invalid_state"},
		"another company":          {foreign.ID.String(), `{"expected_revision":2}`, 404, "not_found"},
		"another company, no body": {foreign.ID.String(), `{}`, 404, "not_found"},
		"absent":                   {uuid.NewString(), `{"expected_revision":1}`, 404, "not_found"},
		"not an id":                {"no-uuid", `{"expected_revision":1}`, 404, "not_found"},
		"a body past the limit":    {ready.ID.String(), `{"expected_revision":2` + strings.Repeat(" ", 1<<20) + `}`, 413, "payload_too_large"},
	} {
		t.Run(name, func(t *testing.T) {
			rec := a.json("operator", "POST", path(c.id), c.body, c.status)
			if got := problemCode(t, rec); got != c.code {
				t.Errorf("%s: %s", got, rec.Body.String())
			}
		})
	}
	if got := problemCode(t, a.do("admin", "POST", path(ready.ID.String()), "text/plain", `{"expected_revision":2}`, 415)); got != "unsupported_media_type" {
		t.Errorf("text/plain: %s", got)
	}
	if got := problemCode(t, a.do("", "POST", path(ready.ID.String()), "application/json", `{"expected_revision":2}`, 401)); got != "unauthenticated" {
		t.Errorf("no session: %s", got)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-005-B403 (005/INV-8, plan §4.3, §10): a logo the company has and the storage does not give is the recoverable 503, never a document
// without it, and the draft stays as it was.
func TestQuotesHTTPPreviewWithoutItsLogo(t *testing.T) {
	a := newProjectsAPI(t)
	q := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	writeContent(t, a.f, a.f.A, q)
	for _, key := range a.f.Storage.Keys() {
		if strings.Contains(key, a.f.A.ID.String()) {
			if err := a.f.Storage.Delete(context.Background(), key); err != nil {
				t.Fatal(err)
			}
		}
	}
	before := a.f.Snapshot(t, a.f.A.ID)
	rec := a.json("admin", "POST", "/api/v1/quotes/"+q.ID.String()+"/preview", `{"expected_revision":2}`, 503)
	if got := problemCode(t, rec); got != "service_unavailable" || strings.Contains(rec.Body.String(), "logo") {
		t.Fatalf("storage without the logo: %s", rec.Body.String())
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-005-B402, T-005-B403 (005/plan §4.3, 001/INV-24): a damaged logo is the 422 of the file when it is uploaded and the company keeps the
// logo it had, so the preview of its drafts goes on working.
func TestQuotesHTTPPreviewAfterADamagedLogo(t *testing.T) {
	a := newProjectsAPI(t)
	q := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	writeContent(t, a.f, a.f.A, q)
	before, objects := a.f.Snapshot(t, a.f.A.ID), strings.Join(a.f.Storage.Keys(), " ")
	data, ct := logoMultipart(t, a.f.A.Logo[:len(a.f.A.Logo)-12], "file")
	if got := problemCode(t, a.raw("admin", "PUT", "/api/v1/tenant/logo", ct, data, "", 422)); got != "validation_failed:file/invalid_value" {
		t.Errorf("damaged logo: %s", got)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	if got := strings.Join(a.f.Storage.Keys(), " "); got != objects {
		t.Errorf("objects = %s, want %s", got, objects)
	}
	a.json("admin", "POST", "/api/v1/quotes/"+q.ID.String()+"/preview", `{"expected_revision":2}`, 200)
}

// T-005-B403 (ADR-011 note of 2027-01-01, 005/plan §4.3, §9, contract 0.2.1): a logo that was saved before its upload checked it and cannot
// be used gives the 422 of the logo, which says what an administrator has to do, for both roles and saving nothing. The preview works
// again once the logo is replaced or removed. The upload refuses each of those files.
func TestQuotesHTTPPreviewWithASavedLogoThatCannotBeUsed(t *testing.T) {
	a := newProjectsAPI(t)
	q := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	writeContent(t, a.f, a.f.A, q)
	preview := "/api/v1/quotes/" + q.ID.String() + "/preview"
	upload := func(data []byte, want int) *httptest.ResponseRecorder {
		body, ct := logoMultipart(t, data, "file")
		return a.raw("admin", "PUT", "/api/v1/tenant/logo", ct, body, "", want)
	}
	for name, c := range map[string]struct {
		contentType string
		data        []byte
		status      int
		upload      string
	}{
		"cut PNG":                   {"image/png", a.f.A.Logo[:len(a.f.A.Logo)-12], 422, "validation_failed:file/invalid_value"},
		"JPEG with too many scans":  {"image/jpeg", filefixture.JPEGWithScans(64, 64, 101), 422, "validation_failed:file/invalid_value"},
		"file that is not an image": {"image/png", []byte("not an image"), 415, "unsupported_media_type"},
	} {
		if err := a.f.Storage.Put(context.Background(), a.f.A.LogoKey, bytes.NewReader(c.data), int64(len(c.data)), c.contentType); err != nil {
			t.Fatal(err)
		}
		before := a.f.Snapshot(t, a.f.A.ID)
		for _, who := range []string{"admin", "operator"} {
			rec := a.json(who, "POST", preview, `{"expected_revision":2}`, 422)
			if got := problemCode(t, rec); got != "validation_failed:logo/invalid_value" {
				t.Errorf("%s, %s: %s", name, who, got)
			}
			if got := decodeInto[struct{ Detail string }](t, rec.Body.Bytes()).Detail; !strings.Contains(got, "Administrador") || !strings.Contains(got, "logo") {
				t.Errorf("%s, %s: detail = %q", name, who, got)
			}
			if rec.Header().Get("Retry-After") != "" {
				t.Errorf("%s, %s: it asks to try again", name, who)
			}
		}
		assertUnchanged(t, a.f, a.f.A.ID, before)
		if got := problemCode(t, upload(c.data, c.status)); got != c.upload {
			t.Errorf("%s: upload: %s", name, got)
		}
	}
	upload(filefixture.ProgressiveJPEG(), 200)
	a.json("operator", "POST", preview, `{"expected_revision":2}`, 200)
}

// T-005-B403 (005/plan §4.3): removing the logo that cannot be used is the other way out, and the document goes without one.
func TestQuotesHTTPPreviewAfterRemovingALogoThatCannotBeUsed(t *testing.T) {
	a := newProjectsAPI(t)
	q := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	writeContent(t, a.f, a.f.A, q)
	preview, cut := "/api/v1/quotes/"+q.ID.String()+"/preview", a.f.A.Logo[:len(a.f.A.Logo)-12]
	if err := a.f.Storage.Put(context.Background(), a.f.A.LogoKey, bytes.NewReader(cut), int64(len(cut)), "image/png"); err != nil {
		t.Fatal(err)
	}
	a.json("operator", "POST", preview, `{"expected_revision":2}`, 422)
	a.json("admin", "DELETE", "/api/v1/tenant/logo", "", 204)
	a.json("operator", "POST", preview, `{"expected_revision":2}`, 200)
}
