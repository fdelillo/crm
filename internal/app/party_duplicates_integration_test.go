//go:build integration

package app_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/party"
)

type duplicatesBody struct {
	Matches []struct {
		Party     summaryBody `json:"party"`
		MatchedOn []string    `json:"matched_on"`
	} `json:"matches"`
	HiddenMatchCount int `json:"hidden_match_count"`
}

func decodeDuplicates(t *testing.T, rec *httptest.ResponseRecorder) duplicatesBody {
	t.Helper()
	var out duplicatesBody
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// T-003-B503 (Historia 1.3, 003/DD-9, DD-21): the independent test of the phase and every response matches the contract:
// the customer loaded with "11 4567-8901" is found by the phone as it is dialed with the prefix, and the answer is no-store.
func TestPossibleDuplicatesHTTPScenario(t *testing.T) {
	a := newPartiesAPI(t)
	stored := createPartyAs(t, a.f, a.f.A, "Juan Pérez", "11 4567-8901")
	for _, who := range []string{"admin", "operator"} {
		got := decodeDuplicates(t, a.json(who, "POST", "/api/v1/parties/possible-duplicates", `{"phones":["011 15 4567-8901"]}`, 200))
		if len(got.Matches) != 1 || got.HiddenMatchCount != 0 || got.Matches[0].Party.ID != stored.ID.String() || got.Matches[0].Party.Name != "Juan Pérez" ||
			strings.Join(got.Matches[0].MatchedOn, ",") != "phone" || got.Matches[0].Party.PrimaryPhone == nil || got.Matches[0].Party.PrimaryPhone.Number != "11 4567-8901" {
			t.Fatalf("%s: %+v", who, got)
		}
	}
	// All the criteria together, the document of the party and the party being edited excluded.
	body := `{"phones":["4567-8901"],"email":null,"tax_id":" ","exclude_party_id":"` + stored.ID.String() + `"}`
	if got := decodeDuplicates(t, a.json("admin", "POST", "/api/v1/parties/possible-duplicates", body, 200)); len(got.Matches) != 0 {
		t.Fatalf("excluded party answered: %+v", got)
	}
}

// T-003-B503 (003/DD-9): an empty body is an empty answer, with the lists as [] and never null; a hidden match is counted.
func TestPossibleDuplicatesHTTPEmptyAndHidden(t *testing.T) {
	a := newPartiesAPI(t)
	if body := a.json("admin", "POST", "/api/v1/parties/possible-duplicates", `{}`, 200).Body.String(); !strings.Contains(body, `"matches":[]`) || !strings.Contains(body, `"hidden_match_count":0`) {
		t.Fatalf("empty body answered %s", body)
	}
	createPartyAs(t, a.f, a.f.A, "Empleado", "11 4567-8901", party.RoleEmployee)
	got := decodeDuplicates(t, a.json("operator", "POST", "/api/v1/parties/possible-duplicates", `{"phones":["11 4567-8901"]}`, 200))
	if len(got.Matches) != 0 || got.HiddenMatchCount != 1 {
		t.Fatalf("operator: %+v", got)
	}
	if body := a.json("operator", "POST", "/api/v1/parties/possible-duplicates", `{"phones":["11 4567-8901"]}`, 200).Body.String(); strings.Contains(body, "Empleado") {
		t.Fatalf("operator received the hidden party: %s", body)
	}
}

// T-003-B503 (plan 9.1, 003/DD-21): a body the contract does not admit is a 400 and nothing is written.
func TestPossibleDuplicatesHTTPMalformed(t *testing.T) {
	a := newPartiesAPI(t)
	before := a.f.Snapshot(t, a.f.A.ID)
	for name, body := range map[string]string{
		"six phones":            `{"phones":["111111","222222","333333","444444","555555","666666"]}`,
		"exclude not a uuid":    `{"exclude_party_id":"no-uuid"}`,
		"tax id of 21":          `{"tax_id":"` + strings.Repeat("1", 21) + `"}`,
		"phone of 31":           `{"phones":["` + strings.Repeat("1", 31) + `"]}`,
		"email of 255":          `{"email":"` + strings.Repeat("a", 255) + `"}`,
		"unknown field":         `{"phones":["11 4567-8901"],"name":"Juan"}`,
		"repeated field":        `{"email":"a@example.test","email":"b@example.test"}`,
		"phones as a string":    `{"phones":"123456"}`,
		"phones null":           `{"phones":null}`,
		"null in the phones":    `{"phones":[null]}`,
		"number in the phones":  `{"phones":[123456]}`,
		"email as a number":     `{"email":1}`,
		"body that is an array": `[]`,
		"body that is null":     `null`,
		"body that is a string": `"123456"`,
		"broken json":           `{"phones":`,
		"empty body":            ``,
	} {
		if got := problemCode(t, a.json("admin", "POST", "/api/v1/parties/possible-duplicates", body, 400)); got != "malformed_request" {
			t.Fatalf("%s: code=%s", name, got)
		}
	}
	// The limits themselves are valid.
	a.json("admin", "POST", "/api/v1/parties/possible-duplicates", `{"phones":["111111","222222","333333","444444","555555"],"tax_id":"`+strings.Repeat("1", 20)+`","email":"`+strings.Repeat("a", 254)+`"}`, 200)
	a.json("admin", "POST", "/api/v1/parties/possible-duplicates", `{"phones":["`+strings.Repeat("1", 30)+`"],"exclude_party_id":null}`, 200)
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-003-B503 (003/DD-21, DD-30 and DD-17 de 001): media type, body limit and cross-origin protection apply to this POST too,
// although it is a query.
func TestPossibleDuplicatesHTTPTransportRules(t *testing.T) {
	a := newPartiesAPI(t)
	const path = "/api/v1/parties/possible-duplicates"
	oversize := `{"email":"` + strings.Repeat("x", 64*1024) + `"}`
	if got := problemCode(t, a.json("admin", "POST", path, oversize, 413)); got != "payload_too_large" {
		t.Fatalf("code=%s", got)
	}
	for _, ct := range []string{"", "text/plain"} {
		if got := problemCode(t, a.do("admin", "POST", path, ct, `{}`, 415)); got != "unsupported_media_type" {
			t.Fatalf("%q: code=%s", ct, got)
		}
	}
	req := httptest.NewRequest("POST", path, strings.NewReader(`{"phones":["11 4567-8901"]}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	req.AddCookie(a.f.A.Users["admin"].Cookie)
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	if rec.Code != 403 || problemCode(t, rec) != "forbidden" {
		t.Fatalf("cross-origin: %d %s", rec.Code, rec.Body.String())
	}
	a.do("", "POST", path, "application/json", `{}`, 401)
}

// T-003-B503 (003/S-6): the static segment is not taken by /parties/{partyId}, and a GET to it is a 405 that says POST.
func TestPossibleDuplicatesRouteIsNotAPartyID(t *testing.T) {
	a := newPartiesAPI(t)
	createPartyAs(t, a.f, a.f.A, "Juan Pérez", "11 4567-8901")
	got := decodeDuplicates(t, a.json("admin", "POST", "/api/v1/parties/possible-duplicates", `{"phones":["11 4567-8901"]}`, 200))
	if len(got.Matches) != 1 {
		t.Fatalf("%+v", got)
	}
	rec := a.do("admin", "GET", "/api/v1/parties/possible-duplicates", "", "", http.StatusMethodNotAllowed)
	if allow := rec.Header().Get("Allow"); allow != "POST" {
		t.Fatalf("Allow=%q", allow)
	}
}

// T-003-B503 (003/INV-13, D-2 del plan): a probe with a canary phone, email and document leaves no line with them in the
// server's log: neither the answer, nor the rejections.
func TestPossibleDuplicatesHTTPLogsCarryNoPersonalData(t *testing.T) {
	var logs bytes.Buffer
	a := newPartiesAPIWithLogger(t, slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	canaries := []string{"011 15 4999-8123", "114999-8123", "4999-8123", "canario-dup@example.test", "20999888776", "99988877"}
	createPartyAs(t, a.f, a.f.A, "Canario Existente", "11 4999-8123")
	a.json("operator", "POST", "/api/v1/parties/possible-duplicates",
		`{"phones":["011 15 4999-8123"],"email":"canario-dup@example.test","tax_id":"20999888776"}`, 200)
	a.json("operator", "POST", "/api/v1/parties/possible-duplicates", `{"phones":["011 15 4999-8123"],"tax_id":"20999888776","extra":1}`, 400)
	a.json("operator", "POST", "/api/v1/parties/possible-duplicates", `{"phones":["011 15 4999-8123"],"exclude_party_id":"canario-dup@example.test"}`, 400)
	a.do("operator", "POST", "/api/v1/parties/possible-duplicates", "text/plain", `{"email":"canario-dup@example.test"}`, 415)
	if !strings.Contains(logs.String(), `"route"`) {
		t.Fatalf("no request log line was captured: %q", logs.String())
	}
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		for _, canary := range append(canaries, "canario") {
			if strings.Contains(strings.ToLower(line), strings.ToLower(canary)) {
				t.Fatalf("log line carries %q: %s", canary, line)
			}
		}
	}
}
