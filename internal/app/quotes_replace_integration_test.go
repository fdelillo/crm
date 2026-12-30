//go:build integration

package app_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/project"
	"github.com/google/uuid"
)

type quoteSheetBody struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
	Items    []struct {
		ID       string `json:"id"`
		Quantity string `json:"quantity"`
		WidthM   string `json:"width_m"`
		Position int    `json:"position"`
		Subtotal struct {
			AmountCents int64 `json:"amount_cents"`
		} `json:"subtotal"`
	} `json:"items"`
	PaymentTerms []map[string]any `json:"payment_terms"`
	Totals       map[string]struct {
		AmountCents int64  `json:"amount_cents"`
		Currency    string `json:"currency"`
	} `json:"totals"`
}

type replaceResultBody struct {
	Quote   quoteSheetBody `json:"quote"`
	Receipt struct {
		RequestID     string `json:"request_id"`
		Kind          string `json:"kind"`
		QuoteRevision int64  `json:"quote_revision"`
	} `json:"receipt"`
}

// replaceBody is a QuoteReplace with the three lines of the phase, a 10 % discount, a VAT of 21 % and two payment terms.
func replaceBody(requestID string, revision int) string {
	return `{"request_id":"` + requestID + `","expected_revision":` + itoa(revision) + `,"title":"Propuesta cocina","validity_days":30,` +
		`"terms":"Seña del 50 %","observations":null,"discount":{"kind":"percent","basis_points":1000},"vat":{"kind":"rate","basis_points":2100},` +
		`"items":[{"description":"Portón","unit":"unit","quantity":"1","unit_price":{"amount_cents":150000,"currency":"ARS"}},` +
		`{"description":"Ventana","unit":"square_meter","quantity":"2","width_m":"1.50","height_m":"2.2","unit_price":{"amount_cents":10000,"currency":"ARS"}},` +
		`{"description":"Zócalo","unit":"linear_meter","quantity":"3","length_m":"1.25","width_m":null,"unit_label":null,"catalog_item_id":null,` +
		`"unit_price":{"amount_cents":2000,"currency":"ARS"}}],` +
		`"payment_terms":[{"description":"Seña","basis_points":5000,"due_kind":"approval_offset","offset_days":0},` +
		`{"description":null,"basis_points":5000,"due_kind":"fixed_date","due_date":"2027-03-31"}]}`
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// T-005-B203, T-005-B204 (005/US-1.2–1.10, FR-002, FR-003, FR-004, FR-012, FR-016, DD-2, DD-4, DD-9): the independent test of phase 2
// through the router of production: three lines of a unit, square metres and linear metres are totalled by the server, with the
// discount before the VAT, and the answer, the replay and the sheet match the contract (quantities as canonical strings, each payment
// term in its own variant). Both roles edit.
func TestQuotesHTTPReplaceDraft(t *testing.T) {
	a := newProjectsAPI(t)
	q := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	path := "/api/v1/quotes/" + q.ID.String()
	rid := uuid.NewString()
	var got replaceResultBody
	if err := json.Unmarshal(a.json("operator", "PUT", path, replaceBody(rid, 1), 200).Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	// 1500 + 660 + 75 = 2235; 10 % off = 223.50; net 2011.50; VAT 21 % = 422.415 → 422.42; total 2433.92.
	want := map[string]int64{"subtotal": 223500, "discount": 22350, "net": 201150, "vat": 42242, "total": 243392}
	for name, cents := range want {
		if got.Quote.Totals[name].AmountCents != cents || got.Quote.Totals[name].Currency != "ARS" {
			t.Errorf("%s = %+v, want %d ARS", name, got.Quote.Totals[name], cents)
		}
	}
	if len(got.Quote.Items) != 3 || got.Quote.Items[1].WidthM != "1.5" || got.Quote.Items[1].Subtotal.AmountCents != 66000 || got.Quote.Items[2].Position != 3 ||
		got.Quote.Revision != 2 || got.Receipt.Kind != "replace" || got.Receipt.QuoteRevision != 2 || got.Receipt.RequestID != rid {
		t.Fatalf("replaced draft = %+v, receipt %+v", got.Quote, got.Receipt)
	}
	if fixed := got.Quote.PaymentTerms[1]; fixed["due_date"] != "2027-03-31" || fixed["offset_days"] != nil || got.Quote.PaymentTerms[0]["due_date"] != nil {
		t.Fatalf("payment terms = %v", got.Quote.PaymentTerms)
	}
	var replay replaceResultBody
	if err := json.Unmarshal(a.json("operator", "PUT", path, replaceBody(rid, 1), 200).Body.Bytes(), &replay); err != nil {
		t.Fatal(err)
	}
	if replay.Receipt != got.Receipt || replay.Quote.Revision != 2 {
		t.Fatalf("replay = %+v", replay)
	}
	if code := problemCode(t, a.json("admin", "PUT", path, replaceBody(rid, 1), 409)); code != "invalid_state" {
		t.Fatalf("same request by another actor: code = %s", code)
	}
	if code := problemCode(t, a.json("admin", "PUT", path, replaceBody(uuid.NewString(), 1), 409)); code != "invalid_state" {
		t.Fatalf("stale revision: code = %s", code)
	}
	var edited replaceResultBody
	if err := json.Unmarshal(a.json("admin", "PUT", path, strings.Replace(replaceBody(uuid.NewString(), 2), "Propuesta cocina", "Propuesta baño", 1), 200).Body.Bytes(), &edited); err != nil {
		t.Fatal(err)
	}
	var sheet quoteSheetBody
	if err := json.Unmarshal(a.do("operator", "GET", path, "", "", 200).Body.Bytes(), &sheet); err != nil {
		t.Fatal(err)
	}
	if sheet.Revision != 3 || len(sheet.Items) != 3 || sheet.Items[0].Quantity != "1" || sheet.Totals["total"].AmountCents != 243392 {
		t.Fatalf("sheet = %+v", sheet)
	}
}

// T-005-B203 (005/plan §8.1, tasks "Casos comunes"): the body of the replacement is validated like the contract says, with nothing
// written: a null where the contract has none, a JSON number in a decimal, a fraction of a cent, an unknown or repeated member (also
// inside a line) are a 400; a missing member is a 422 required, also the request id; a format or a range is a 422 with the path of the
// line; another company's quote is the 404 even with a body that is not valid, and an archived project or a quote that is not a draft
// is the 409.
func TestQuotesHTTPReplaceValidation(t *testing.T) {
	a := newProjectsAPI(t)
	q := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	path := "/api/v1/quotes/" + q.ID.String()
	foreign := createQuoteAs(t, a.f, a.f.B, "Ajena")
	valid := replaceBody(uuid.NewString(), 1)
	with := func(old, new string) string {
		if !strings.Contains(valid, old) {
			t.Fatalf("the body has no %q", old)
		}
		return strings.Replace(valid, old, new, 1)
	}
	// edit changes the decoded body, so a member can be removed or set to null without touching the rest.
	edit := func(change func(body map[string]any)) string {
		var body map[string]any
		if err := json.Unmarshal([]byte(valid), &body); err != nil {
			t.Fatal(err)
		}
		change(body)
		out, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	line := func(body map[string]any, i int) map[string]any { return body["items"].([]any)[i].(map[string]any) }
	for _, tc := range []struct {
		name, path, body string
		status           int
		code             string
	}{
		{"broken json", path, `{"request_id":`, 400, "malformed_request"},
		{"null title", path, edit(func(b map[string]any) { b["title"] = nil }), 400, "malformed_request"},
		{"null vat", path, edit(func(b map[string]any) { b["vat"] = nil }), 400, "malformed_request"},
		{"null items", path, edit(func(b map[string]any) { b["items"] = nil }), 400, "malformed_request"},
		{"null payment terms", path, edit(func(b map[string]any) { b["payment_terms"] = nil }), 400, "malformed_request"},
		{"null line", path, edit(func(b map[string]any) { b["items"] = append(b["items"].([]any), nil) }), 400, "malformed_request"},
		{"null quantity", path, edit(func(b map[string]any) { line(b, 0)["quantity"] = nil }), 400, "malformed_request"},
		{"null id of a line", path, edit(func(b map[string]any) { line(b, 0)["id"] = nil }), 400, "malformed_request"},
		{"quantity as a number", path, edit(func(b map[string]any) { line(b, 0)["quantity"] = 1 }), 400, "malformed_request"},
		{"fraction of a cent", path, with(`"amount_cents":150000`, `"amount_cents":1500.5`), 400, "malformed_request"},
		{"basis points with a fraction", path, with(`"basis_points":1000`, `"basis_points":10.5`), 400, "malformed_request"},
		{"unknown member of a line", path, with(`"description":"Portón"`, `"description":"Portón","total":1`), 400, "malformed_request"},
		{"repeated member of a line", path, with(`"description":"Portón"`, `"description":"Portón","description":"Otro"`), 400, "malformed_request"},
		{"currency of the quote in the body", path, with(`"title":"Propuesta cocina"`, `"title":"Propuesta cocina","currency":"USD"`), 400, "malformed_request"},
		{"no request", path, edit(func(b map[string]any) { delete(b, "request_id") }), 422, "validation_failed:request_id/required"},
		{"request is not a uuid", path, edit(func(b map[string]any) { b["request_id"] = "nope" }), 422, "validation_failed:request_id/invalid_format"},
		{"no items", path, edit(func(b map[string]any) { delete(b, "items") }), 422, "validation_failed:items/required"},
		{"no terms member", path, edit(func(b map[string]any) { delete(b, "terms") }), 422, "validation_failed:terms/required"},
		{"line without its quantity", path, edit(func(b map[string]any) { delete(line(b, 0), "quantity") }), 422, "validation_failed:items.0.quantity/required"},
		{"id of a line is not a uuid", path, edit(func(b map[string]any) { line(b, 0)["id"] = "nope" }), 422, "validation_failed:items.0.id/invalid_format"},
		{"quantity with three decimals", path, with(`"quantity":"1"`, `"quantity":"1.001"`), 422, "validation_failed:items.0.quantity/invalid_format"},
		{"quantity zero", path, with(`"quantity":"1"`, `"quantity":"0"`), 422, "validation_failed:items.0.quantity/invalid_value"},
		{"square metre without a height", path, with(`"height_m":"2.2",`, ``), 422, "validation_failed:items.1.height_m/required"},
		{"line without its price", path, edit(func(b map[string]any) { delete(line(b, 0), "unit_price") }), 422, "validation_failed:items.0.unit_price/required"},
		{"price in another currency", path, with(`"amount_cents":150000,"currency":"ARS"`, `"amount_cents":150000,"currency":"USD"`), 422,
			"validation_failed:items.0.unit_price/invalid_value"},
		{"price past 2^53 - 1", path, with(`"amount_cents":150000`, `"amount_cents":9007199254740992`), 422, "validation_failed:items.0.unit_price/invalid_value"},
		{"discount of more than 100 %", path, with(`"basis_points":1000`, `"basis_points":10001`), 422, "validation_failed:discount.basis_points/invalid_value"},
		{"terms that do not add up", path, with(`"basis_points":5000,"due_kind":"approval_offset"`, `"basis_points":4000,"due_kind":"approval_offset"`), 422,
			"validation_failed:payment_terms/invalid_value"},
		{"offset of 3651 days", path, with(`"offset_days":0`, `"offset_days":3651`), 422, "validation_failed:payment_terms.0.offset_days/invalid_value"},
		{"quote id is not a uuid", "/api/v1/quotes/nope", valid, 404, "not_found"},
		{"another company's quote with an invalid body", "/api/v1/quotes/" + foreign.ID.String(), `{}`, 404, "not_found"},
		{"absent quote", "/api/v1/quotes/" + uuid.NewString(), valid, 404, "not_found"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, theirs := a.f.Snapshot(t, a.f.A.ID), a.f.Snapshot(t, a.f.B.ID)
			if got := problemCode(t, a.json("operator", "PUT", tc.path, tc.body, tc.status)); got != tc.code {
				t.Fatalf("code = %s, want %s", got, tc.code)
			}
			assertUnchanged(t, a.f, a.f.A.ID, before)
			assertUnchanged(t, a.f, a.f.B.ID, theirs)
		})
	}
	t.Run("a used request with an invalid body", func(t *testing.T) {
		rid := uuid.NewString()
		a.json("operator", "PUT", path, replaceBody(rid, 1), 200)
		before := a.f.Snapshot(t, a.f.A.ID)
		if got := problemCode(t, a.json("operator", "PUT", path, strings.Replace(replaceBody(rid, 1), `"quantity":"1"`, `"quantity":"0"`, 1), 409)); got != "invalid_state" {
			t.Fatalf("code = %s, want invalid_state", got)
		}
		assertUnchanged(t, a.f, a.f.A.ID, before)
	})
	t.Run("archived project", func(t *testing.T) {
		other := createQuoteAs(t, a.f, a.f.A, "Archivada")
		p, err := a.f.Projects.Get(context.Background(), a.f.A.Users["admin"].Principal, other.ProjectID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := a.f.Projects.Archive(context.Background(), a.f.A.Users["admin"].Principal, p.ID, p.Revision, project.RequestMeta{}); err != nil {
			t.Fatal(err)
		}
		before := a.f.Snapshot(t, a.f.A.ID)
		if got := problemCode(t, a.json("operator", "PUT", "/api/v1/quotes/"+other.ID.String(), replaceBody(uuid.NewString(), 1), 409)); got != "invalid_state" {
			t.Fatalf("code = %s, want invalid_state", got)
		}
		assertUnchanged(t, a.f, a.f.A.ID, before)
	})
}

// T-005-B203 (005/DD-12, tasks "Casos comunes"): the body limit counts real UTF-8 bytes, structure and escapes included, apart from the
// 50 lines: a valid body of exactly 65,536 bytes is accepted and one byte more is the 413 with nothing written; 51 lines are a 422
// even in a body that fits; JSON escapes count as their bytes, not as characters.
func TestQuotesHTTPReplaceBodyLimits(t *testing.T) {
	a := newProjectsAPI(t)
	q := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	path := "/api/v1/quotes/" + q.ID.String()
	padTo := func(body string, size int) string {
		if len(body) > size {
			t.Fatalf("the body has %d bytes, more than %d", len(body), size)
		}
		return body[:len(body)-1] + strings.Repeat(" ", size-len(body)) + "}"
	}
	escaped := strings.Replace(replaceBody(uuid.NewString(), 1), `"Portón"`, `"`+strings.Repeat(`\u00f1`, 500)+`"`, 1)
	var got replaceResultBody
	if err := json.Unmarshal(a.json("operator", "PUT", path, padTo(escaped, 65536), 200).Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Quote.Revision != 2 {
		t.Fatalf("the body of 65,536 bytes = %+v", got.Quote)
	}
	before := a.f.Snapshot(t, a.f.A.ID)
	if code := problemCode(t, a.json("operator", "PUT", path, padTo(replaceBody(uuid.NewString(), 2), 65537), 413)); code != "payload_too_large" {
		t.Fatalf("a body of 65,537 bytes: code = %s", code)
	}
	line := `{"description":"L","unit":"unit","quantity":"1","unit_price":{"amount_cents":1,"currency":"ARS"}}`
	fiftyOne := strings.Replace(replaceBody(uuid.NewString(), 2), `"items":[`, `"items":[`+strings.Repeat(line+",", 48), 1)
	if code := problemCode(t, a.json("operator", "PUT", path, fiftyOne, 422)); code != "validation_failed:items/invalid_value" {
		t.Fatalf("51 lines: code = %s", code)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	fifty := strings.Replace(replaceBody(uuid.NewString(), 2), `"items":[`, `"items":[`+strings.Repeat(line+",", 47), 1)
	if err := json.Unmarshal(a.json("operator", "PUT", path, fifty, 200).Body.Bytes(), &got); err != nil || len(got.Quote.Items) != 50 {
		t.Fatalf("50 lines = %d, %v", len(got.Quote.Items), err)
	}
	for _, ct := range []string{"", "text/plain"} {
		if code := problemCode(t, a.do("operator", "PUT", path, ct, replaceBody(uuid.NewString(), 3), 415)); code != "unsupported_media_type" {
			t.Fatalf("media type %q: code = %s", ct, code)
		}
	}
}
