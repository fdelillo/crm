//go:build integration

package app_test

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/google/uuid"
)

// assertNotKept checks the headers that keep an answer of a public address out of every cache, search engine and referrer, whatever it says.
func assertNotKept(t *testing.T, what string, h http.Header) {
	t.Helper()
	for header, value := range map[string]string{"Cache-Control": "no-store", "X-Robots-Tag": "noindex, nofollow, noarchive", "Referrer-Policy": "no-referrer",
		"X-Content-Type-Options": "nosniff", "ETag": "", "Last-Modified": "", "Location": "", "Set-Cookie": "", "Link": ""} {
		if got := h.Get(header); got != value {
			t.Errorf("%s: %s = %q, want %q", what, header, got, value)
		}
	}
}

// T-005-B601 (005/US-3.1–3.8, FR-005, FR-014, FR-017, SC-001, INV-5, INV-9; independent test of phase 6): five items, a preview, the
// emission, the public download and the end of the link, through the router of production. The company changes its name, its contact and its
// logo, and the customer its name and its contact, and the document is the same bytes by both doors; a new quote has the new ones. Once the
// link is revoked and the quote cancelled the public address says nothing and keeps nothing, and both roles still download the same bytes.
// No answer about a quote has the costs, the margin or the balance of its project.
func TestQuotesHTTPFromFiveItemsToAClosedLink(t *testing.T) {
	a := newProjectsAPI(t)
	customer := createPartyAs(t, a.f, a.f.A, "Ana Gómez", "11 4567-8901")
	project := createProjectAs(t, a.f, a.f.A, customer.ID, "Casa Pérez")
	quotes := "/api/v1/projects/" + project.ID.String() + "/quotes"
	create := func(title string) string {
		t.Helper()
		id := decodeQuoteResult(t, a.json("operator", "POST", quotes, quoteBody(uuid.NewString(), title), 201).Body.Bytes()).Quote.ID
		items := make([]string, 5)
		for i := range items {
			items[i] = fmt.Sprintf(`{"description":"Ítem %d","unit":"unit","quantity":"%d","unit_price":{"amount_cents":150000,"currency":"ARS"}}`, i+1, i+1)
		}
		a.json("operator", "PUT", "/api/v1/quotes/"+id, `{"request_id":"`+uuid.NewString()+`","expected_revision":1,"title":"`+title+
			`","validity_days":15,"terms":null,"observations":null,"discount":null,"vat":{"kind":"none"},"payment_terms":[],"items":[`+strings.Join(items, ",")+`]}`, 200)
		return "/api/v1/quotes/" + id
	}
	path := create("Propuesta")
	preview := a.json("operator", "POST", path+"/preview", `{"expected_revision":2}`, 200).Body.Bytes()
	sent := a.json("operator", "POST", path+"/send", sendBody(uuid.NewString(), 2, 1), 200).Body.Bytes()
	pdf := a.raw("operator", "GET", path+"/pdf", "", nil, "", 200).Body.Bytes()
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) || bytes.Equal(pdf, preview) {
		t.Fatal("the document is not a PDF of its own")
	}
	public := strings.TrimPrefix(decodeInto[shareBody](t, a.do("operator", "GET", path+"/share", "", "", 200).Body.Bytes()).PublicPDFURL, e2e.PublicOrigin)
	open := a.raw("", "GET", public, "", nil, "", 200)
	assertPDFDownload(t, open, pdf)
	assertNotKept(t, "open link", open.Header())

	// Everything the document names changes.
	logo, ct := logoMultipart(t, filefixture.PNG(t, 40, 30), "file")
	a.raw("admin", "PUT", "/api/v1/tenant/logo", ct, logo, "", 200)
	a.json("admin", "PATCH", "/api/v1/tenant", `{"name":"Empresa con otro nombre","phone":"11 4000-9999"}`, 200)
	a.json("admin", "PATCH", "/api/v1/parties/"+customer.ID.String(), `{"name":"Ana con otro apellido","phones":[{"number":"11 4000-2222"}],"email":"ana@example.test"}`, 200)
	assertPDFDownload(t, a.raw("admin", "GET", path+"/pdf", "", nil, "", 200), pdf)
	assertPDFDownload(t, a.raw("", "GET", public, "", nil, "", 200), pdf)
	next := create("Propuesta")
	a.json("operator", "POST", next+"/send", sendBody(uuid.NewString(), 2, 1), 200)
	if other := a.raw("operator", "GET", next+"/pdf", "", nil, "", 200).Body.Bytes(); bytes.Equal(other, pdf) || len(other) == len(pdf) {
		t.Error("the check is vacuous: a document made after the changes is the same one")
	}

	a.json("admin", "POST", path+"/revoke-link", retireBody(uuid.NewString(), 3, "Se mandó a otra persona"), 200)
	assertNotKept(t, "revoked link", a.do("", "GET", public, "", "", 404).Header())
	a.json("admin", "POST", path+"/cancel", retireBody(uuid.NewString(), 4, "El cliente desistió"), 200)
	closed := a.do("", "GET", public, "", "", 404)
	assertNotKept(t, "link of a cancelled quote", closed.Header())
	for _, private := range []string{"PR-0001", "Ana", "cancel", "revoc", project.ID.String()} {
		if strings.Contains(closed.Body.String(), private) {
			t.Errorf("the public 404 says %q: %s", private, closed.Body.String())
		}
	}
	for _, who := range []string{"admin", "operator"} {
		assertPDFDownload(t, a.raw(who, "GET", path+"/pdf", "", nil, "", 200), pdf)
	}
	sheet, list := a.do("operator", "GET", path, "", "", 200).Body.Bytes(), a.do("operator", "GET", quotes, "", "", 200).Body.Bytes()
	for what, answer := range map[string][]byte{"emission": sent, "sheet": sheet, "list": list} {
		for _, private := range []string{"cost", "margin", "balance", "object_key", "digest", "signature", "key_version"} {
			if bytes.Contains(answer, []byte(private)) {
				t.Errorf("the %s has %q: %s", what, private, answer)
			}
		}
	}
}
