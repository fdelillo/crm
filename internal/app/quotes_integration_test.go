//go:build integration

package app_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/google/uuid"
)

// createQuoteAs creates a draft of the company through the service, in a project of its own, with the administrator as the actor.
func createQuoteAs(t *testing.T, f *e2e.Scenario, c e2e.Company, title string) quote.Quote {
	t.Helper()
	customer := createPartyAs(t, f, c, "Cliente de "+title, "11 4567-8901")
	p := createProjectAs(t, f, c, customer.ID, "Obra de "+title)
	got, err := f.Quotes.Create(context.Background(), c.Users["admin"].Principal,
		quote.NewQuote{RequestID: uuid.New(), ProjectID: p.ID, Title: title}, quote.RequestMeta{})
	if err != nil {
		t.Fatalf("create quote %q: %v", title, err)
	}
	return got.Quote
}

type quoteResultBody struct {
	Quote struct {
		ID           string            `json:"id"`
		ProjectID    string            `json:"project_id"`
		Number       string            `json:"number"`
		Title        string            `json:"title"`
		Currency     string            `json:"currency"`
		Status       string            `json:"status"`
		Revision     int64             `json:"revision"`
		ValidityDays int               `json:"validity_days"`
		Items        []json.RawMessage `json:"items"`
		Document     *json.RawMessage  `json:"document"`
		Capabilities map[string]bool   `json:"capabilities"`
	} `json:"quote"`
	Receipt struct {
		RequestID     string `json:"request_id"`
		Kind          string `json:"kind"`
		QuoteID       string `json:"quote_id"`
		Status        string `json:"status"`
		QuoteRevision int64  `json:"quote_revision"`
	} `json:"receipt"`
	Warnings []string `json:"warnings"`
}

func decodeQuoteResult(t *testing.T, raw []byte) quoteResultBody {
	t.Helper()
	var out quoteResultBody
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("%v: %s", err, raw)
	}
	return out
}

func quoteBody(requestID, title string) string {
	return `{"request_id":"` + requestID + `","title":"` + title + `"}`
}

// T-005-B104 (005/US-1, FR-001, FR-002, FR-017, DD-2, DD-5): the creation is a 201 with the receipt; the same request is the same
// 201 and the same quote; the same request with another title is the 409 of the conflict; the sheet and the list read it back;
// an Operator quotes too. Every exchange is checked against the contracts.
func TestQuotesHTTPCreateReadListAndReplay(t *testing.T) {
	a := newProjectsAPI(t)
	customer := createPartyAs(t, a.f, a.f.A, "Ana Gómez", "11 4567-8901")
	p := createProjectAs(t, a.f, a.f.A, customer.ID, "Casa Pérez")
	base := "/api/v1/projects/" + p.ID.String() + "/quotes"
	rid := uuid.NewString()
	created := decodeQuoteResult(t, a.json("operator", "POST", base, quoteBody(rid, "  Propuesta cocina  "), 201).Body.Bytes())
	q := created.Quote
	if q.Number != "PR-0001" || q.Title != "Propuesta cocina" || q.Currency != "ARS" || q.Status != "draft" || q.Revision != 1 ||
		q.ProjectID != p.ID.String() || len(q.Items) != 0 || q.Items == nil || q.Document != nil {
		t.Fatalf("created quote = %+v", q)
	}
	for name, on := range q.Capabilities {
		if on != (name == "edit" || name == "duplicate" || name == "discard" || name == "preview") {
			t.Errorf("capability %s = %v; an Operator edits, copies, discards and previews a draft, and nothing else is delivered", name, on)
		}
	}
	if created.Receipt.RequestID != rid || created.Receipt.Kind != "create" || created.Receipt.QuoteID != q.ID || created.Receipt.QuoteRevision != 1 {
		t.Fatalf("receipt = %+v", created.Receipt)
	}
	replay := decodeQuoteResult(t, a.json("operator", "POST", base, quoteBody(rid, "  Propuesta cocina  "), 201).Body.Bytes())
	if replay.Quote.ID != q.ID || replay.Receipt != created.Receipt {
		t.Fatalf("replay = %+v", replay)
	}
	// A request id that already has its receipt is a conflict whatever the new body says, even one that is not valid: the 422 is
	// for a request that has not happened yet (Codex review of PR 155).
	beforeInvalid := a.f.Snapshot(t, a.f.A.ID)
	for name, body := range map[string]string{
		"no title":    `{"request_id":"` + rid + `"}`,
		"blank title": quoteBody(rid, "   "),
		"long title":  quoteBody(rid, strings.Repeat("x", 121)),
	} {
		if got := problemCode(t, a.json("operator", "POST", base, body, 409)); got != "invalid_state" {
			t.Errorf("replay with %s: code = %s, want invalid_state", name, got)
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, beforeInvalid)
	foreignProject := createProjectAs(t, a.f, a.f.B, createPartyAs(t, a.f, a.f.B, "Ajeno", "11 4567-8901").ID, "Ajena")
	if got := problemCode(t, a.json("operator", "POST", "/api/v1/projects/"+foreignProject.ID.String()+"/quotes", `{"request_id":"`+rid+`"}`, 404)); got != "not_found" {
		t.Errorf("replay under another company's project: code = %s, want not_found", got)
	}
	before := a.f.Snapshot(t, a.f.A.ID)
	if got := problemCode(t, a.json("operator", "POST", base, quoteBody(rid, "Otra"), 409)); got != "invalid_state" {
		t.Fatalf("conflict code = %s", got)
	}
	if got := problemCode(t, a.json("admin", "POST", base, quoteBody(rid, "Propuesta cocina"), 409)); got != "invalid_state" {
		t.Fatalf("another actor with the same request: code = %s", got)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	second := decodeQuoteResult(t, a.json("admin", "POST", base, quoteBody(uuid.NewString(), "Baño"), 201).Body.Bytes())
	if second.Quote.Number != "PR-0002" {
		t.Fatalf("second number = %s", second.Quote.Number)
	}
	sheet := decodeQuoteResult(t, []byte(`{"quote":`+a.do("operator", "GET", "/api/v1/quotes/"+q.ID, "", "", 200).Body.String()+`}`))
	if sheet.Quote.ID != q.ID || sheet.Quote.Title != "Propuesta cocina" {
		t.Fatalf("sheet = %+v", sheet.Quote)
	}
	var list struct {
		Items []struct {
			ID     string `json:"id"`
			Number string `json:"number"`
		} `json:"items"`
		HasMore bool `json:"has_more"`
	}
	if err := json.Unmarshal(a.do("operator", "GET", base+"?limit=1", "", "", 200).Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 1 || list.Items[0].Number != "PR-0002" || !list.HasMore {
		t.Fatalf("first page = %+v", list)
	}
	if err := json.Unmarshal(a.do("operator", "GET", base+"?status=draft&offset=1", "", "", 200).Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 1 || list.Items[0].ID != q.ID || list.HasMore {
		t.Fatalf("second page = %+v", list)
	}
	for _, status := range []string{"sent", "approved", "expired", "discarded", "cancelled"} {
		if err := json.Unmarshal(a.do("operator", "GET", base+"?status="+status, "", "", 200).Body.Bytes(), &list); err != nil || len(list.Items) != 0 {
			t.Errorf("status %s: %v %+v", status, err, list.Items)
		}
	}
}

// T-005-B104 (005/FR-002, FR-017, DD-5, plan §8.1): the body and the project are validated like the contract says. Another
// company's project is the 404 even with a body that is not valid; an archived project is the 409; nothing is written.
func TestQuotesHTTPCreateValidation(t *testing.T) {
	a := newProjectsAPI(t)
	customer := createPartyAs(t, a.f, a.f.A, "Ana Gómez", "11 4567-8901")
	p := createProjectAs(t, a.f, a.f.A, customer.ID, "Casa Pérez")
	archived := createProjectAs(t, a.f, a.f.A, customer.ID, "Casa archivada")
	if _, err := a.f.Projects.Archive(context.Background(), a.f.A.Users["admin"].Principal, archived.ID, archived.Revision, project.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	foreign := createProjectAs(t, a.f, a.f.B, createPartyAs(t, a.f, a.f.B, "Ajeno", "11 4567-8901").ID, "Ajena")
	base := "/api/v1/projects/" + p.ID.String() + "/quotes"
	rid := uuid.NewString()
	for _, tc := range []struct {
		name, path, body string
		status           int
		code             string
	}{
		{"broken json", base, `{"request_id":`, 400, "malformed_request"},
		{"unknown member", base, `{"request_id":"` + rid + `","title":"x","currency":"USD"}`, 400, "malformed_request"},
		{"repeated member", base, `{"request_id":"` + rid + `","title":"x","title":"y"}`, 400, "malformed_request"},
		{"null title", base, `{"request_id":"` + rid + `","title":null}`, 400, "malformed_request"},
		{"title is a number", base, `{"request_id":"` + rid + `","title":1}`, 400, "malformed_request"},
		{"no title", base, `{"request_id":"` + rid + `"}`, 422, "validation_failed:title/required"},
		{"blank title", base, quoteBody(rid, "   "), 422, "validation_failed:title/required"},
		{"long title", base, quoteBody(rid, strings.Repeat("á", 121)), 422, "validation_failed:title/too_long"},
		{"no request", base, `{"title":"x"}`, 422, "validation_failed:request_id/required"},
		{"request is not a uuid", base, quoteBody("nope", "x"), 422, "validation_failed:request_id/invalid_format"},
		{"another company's project", "/api/v1/projects/" + foreign.ID.String() + "/quotes", `{"title":""}`, 404, "not_found"},
		{"absent project", "/api/v1/projects/" + uuid.NewString() + "/quotes", quoteBody(rid, "x"), 404, "not_found"},
		{"project id is not a uuid", "/api/v1/projects/nope/quotes", quoteBody(rid, "x"), 404, "not_found"},
		{"archived project", "/api/v1/projects/" + archived.ID.String() + "/quotes", quoteBody(rid, "x"), 409, "invalid_state"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, theirs := a.f.Snapshot(t, a.f.A.ID), a.f.Snapshot(t, a.f.B.ID)
			if got := problemCode(t, a.json("admin", "POST", tc.path, tc.body, tc.status)); got != tc.code {
				t.Fatalf("code = %s, want %s", got, tc.code)
			}
			assertUnchanged(t, a.f, a.f.A.ID, before)
			assertUnchanged(t, a.f, a.f.B.ID, theirs)
		})
	}
	if decodeQuoteResult(t, a.json("admin", "POST", base, quoteBody(rid, strings.Repeat("á", 120)), 201).Body.Bytes()).Quote.Number != "PR-0001" {
		t.Fatal("a valid creation after the refused ones is not the first number")
	}
}

// T-005-B104 (005/DD-5, 001/DD-17): the parameters of the list, the body limit and the media type.
func TestQuotesHTTPTransportRules(t *testing.T) {
	a := newProjectsAPI(t)
	customer := createPartyAs(t, a.f, a.f.A, "Ana Gómez", "11 4567-8901")
	base := "/api/v1/projects/" + createProjectAs(t, a.f, a.f.A, customer.ID, "Casa").ID.String() + "/quotes"
	for _, query := range []string{"limit=0", "limit=101", "limit=x", "offset=-1", "offset=1000001", "status=other", "status=draft&status=sent", "limit=1&limit=2"} {
		if got := problemCode(t, a.do("admin", "GET", base+"?"+query, "", "", 400)); got != "malformed_request" {
			t.Errorf("%s: code = %s", query, got)
		}
	}
	if got := problemCode(t, a.do("admin", "GET", "/api/v1/projects/"+uuid.NewString()+"/quotes", "", "", 404)); got != "not_found" {
		t.Errorf("list of an absent project: code = %s", got)
	}
	before := a.f.Snapshot(t, a.f.A.ID)
	oversize := `{"request_id":"` + uuid.NewString() + `","title":"` + strings.Repeat("x", 64*1024) + `"}`
	if got := problemCode(t, a.json("admin", "POST", base, oversize, 413)); got != "payload_too_large" {
		t.Fatalf("code = %s", got)
	}
	for _, ct := range []string{"", "text/plain"} {
		if got := problemCode(t, a.do("admin", "POST", base, ct, quoteBody(uuid.NewString(), "x"), 415)); got != "unsupported_media_type" {
			t.Fatalf("code = %s", got)
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-005-B106 (005/FR-008, FR-017, DD-1, DD-8): without the operations of 006 and the ledger of 007, approving and voiding are the 409
// of the capability for the administrator and the 403 for an Operator, with nothing written.
func TestQuotesHTTPApprovalIsUnavailable(t *testing.T) {
	a := newProjectsAPI(t)
	q := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	before := a.f.Snapshot(t, a.f.A.ID)
	for _, action := range []string{"approve", "void-approval"} {
		path := "/api/v1/quotes/" + q.ID.String() + "/" + action
		if got := problemCode(t, a.json("admin", "POST", path, `{}`, 409)); got != "invalid_state" {
			t.Errorf("%s: code = %s", action, got)
		}
		if got := problemCode(t, a.json("operator", "POST", path, `{}`, 403)); got != "forbidden" {
			t.Errorf("%s by an Operator: code = %s", action, got)
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-005-B107 (005/CL-01, US-4.8, DD-16, ADR-048): through the router of production, the PATCH of 004 that moves the project to USD
// answers with draft_quotes_currency_changed and the draft follows: currency USD, revision 2, totals zero in USD.
func TestQuotesHTTPDraftFollowsTheCurrencyOfItsProject(t *testing.T) {
	a := newProjectsAPI(t)
	customer := createPartyAs(t, a.f, a.f.A, "Ana Gómez", "11 4567-8901")
	p := createProjectAs(t, a.f, a.f.A, customer.ID, "Casa Pérez")
	created := decodeQuoteResult(t, a.json("operator", "POST", "/api/v1/projects/"+p.ID.String()+"/quotes", quoteBody(uuid.NewString(), "Propuesta"), 201).Body.Bytes())
	var changed struct {
		Warnings []string `json:"warnings"`
	}
	if err := json.Unmarshal(a.json("admin", "PATCH", "/api/v1/projects/"+p.ID.String(),
		`{"expected_revision":1,"currency":"USD","currency_change_reason":"El cliente paga en dólares"}`, 200).Body.Bytes(), &changed); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(changed.Warnings, "draft_quotes_currency_changed") {
		t.Fatalf("warnings = %v, want draft_quotes_currency_changed", changed.Warnings)
	}
	var sheet struct {
		Currency string `json:"currency"`
		Revision int64  `json:"revision"`
		Totals   struct {
			Total struct {
				AmountCents int64  `json:"amount_cents"`
				Currency    string `json:"currency"`
			} `json:"total"`
		} `json:"totals"`
	}
	if err := json.Unmarshal(a.do("operator", "GET", "/api/v1/quotes/"+created.Quote.ID, "", "", 200).Body.Bytes(), &sheet); err != nil {
		t.Fatal(err)
	}
	if sheet.Currency != "USD" || sheet.Revision != 2 || sheet.Totals.Total.AmountCents != 0 || sheet.Totals.Total.Currency != "USD" {
		t.Fatalf("draft after the change = %+v", sheet)
	}
}
