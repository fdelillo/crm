//go:build integration

package app_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/google/uuid"
)

// retiredQuoteBody is what the sheet says of the copy and the retirement of a quote.
type retiredQuoteBody struct {
	ID               string          `json:"id"`
	Status           string          `json:"status"`
	Revision         int64           `json:"revision"`
	DuplicatedFromID *string         `json:"duplicated_from_id"`
	Capabilities     map[string]bool `json:"capabilities"`
	LastRetirement   *struct {
		EventID     string  `json:"event_id"`
		Kind        string  `json:"kind"`
		Reason      *string `json:"reason"`
		ActorUserID string  `json:"actor_user_id"`
		Actor       struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"actor"`
	} `json:"last_retirement"`
}

func readRetiredQuote(t *testing.T, a *projectsAPI, id string) retiredQuoteBody {
	t.Helper()
	var out retiredQuoteBody
	if err := json.Unmarshal(a.do("admin", "GET", "/api/v1/quotes/"+id, "", "", 200).Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func copyBody(requestID string, revision, projectRevision int) string {
	return `{"request_id":"` + requestID + `","expected_revision":` + itoa(revision) + `,"expected_project_revision":` + itoa(projectRevision) + `}`
}

func retireBody(requestID string, revision int, reason string) string {
	return `{"request_id":"` + requestID + `","expected_revision":` + itoa(revision) + `,"reason":"` + reason + `"}`
}

// storeQuoteStatus leaves a quote in a status no route gives yet.
func storeQuoteStatus(t *testing.T, a *projectsAPI, q quote.Quote, status string) {
	t.Helper()
	err := a.f.Runner.InTenantTx(context.Background(), a.f.A.ID, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE app.quotes SET stored_status = $2 WHERE id = $1`, q.ID, status)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// T-005-B301 (005/US-4.1, US-4.9, FR-009, FR-015, DD-2, DD-6, P-2, ADR-038): the independent test of phase 3 through the router of production.
// An Operator copies a draft into another one and discards the origin; the administrator cancels the copy. The sheet names who
// retired each one, also after that user was deactivated. The same request again is the same answer, and none of it is a second
// quote. Every exchange is checked against the contracts.
func TestQuotesHTTPCopyDiscardAndCancel(t *testing.T) {
	a := newProjectsAPI(t)
	q := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	path := "/api/v1/quotes/" + q.ID.String()
	a.json("operator", "PUT", path, replaceBody(uuid.NewString(), 1), 200)

	rid := uuid.NewString()
	copied := decodeQuoteResult(t, a.json("operator", "POST", path+"/duplicate", copyBody(rid, 2, 1), 201).Body.Bytes())
	if copied.Quote.ID == q.ID.String() || copied.Quote.Number != "PR-0002" || copied.Quote.Status != "draft" || copied.Quote.Revision != 1 ||
		copied.Quote.Title != "Propuesta cocina" || len(copied.Quote.Items) != 3 || copied.Receipt.Kind != "duplicate" ||
		copied.Receipt.QuoteID != copied.Quote.ID || copied.Warnings == nil || len(copied.Warnings) != 0 {
		t.Fatalf("copy = %+v", copied)
	}
	if again := decodeQuoteResult(t, a.json("operator", "POST", path+"/duplicate", copyBody(rid, 2, 1), 201).Body.Bytes()); again.Receipt != copied.Receipt {
		t.Fatalf("replay of the copy = %+v", again.Receipt)
	}
	if sheet := readRetiredQuote(t, a, copied.Quote.ID); sheet.DuplicatedFromID == nil || *sheet.DuplicatedFromID != q.ID.String() || sheet.LastRetirement != nil {
		t.Fatalf("sheet of the copy = %+v", sheet)
	}

	discardID := uuid.NewString()
	discard := `{"request_id":"` + discardID + `","expected_revision":2,"reason":null}` // a null reason is no reason
	first := decodeQuoteResult(t, a.json("operator", "POST", path+"/discard", discard, 200).Body.Bytes())
	if first.Quote.Status != "discarded" || first.Quote.Revision != 3 || first.Receipt.Kind != "discard" || first.Receipt.Status != "discarded" {
		t.Fatalf("discard = %+v", first)
	}
	if again := decodeQuoteResult(t, a.json("operator", "POST", path+"/discard", `{"request_id":"`+discardID+`","expected_revision":2}`, 200).Body.Bytes()); again.Receipt != first.Receipt {
		t.Fatalf("replay of the discard = %+v", again.Receipt)
	}

	other := "/api/v1/quotes/" + copied.Quote.ID
	if code := problemCode(t, a.json("operator", "POST", other+"/cancel", retireBody(uuid.NewString(), 1, "x"), 403)); code != "forbidden" {
		t.Fatalf("cancellation by an Operator: code = %s", code)
	}
	cancelled := decodeQuoteResult(t, a.json("admin", "POST", other+"/cancel", retireBody(uuid.NewString(), 1, "Cliente equivocado"), 200).Body.Bytes())
	if cancelled.Quote.Status != "cancelled" || cancelled.Receipt.Kind != "cancel" {
		t.Fatalf("cancellation = %+v", cancelled)
	}

	operator, admin := a.f.A.Users["operator"], a.f.A.Users["admin"]
	if _, err := a.f.Users.Deactivate(context.Background(), admin.Principal, operator.ID, identity.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	sheet := readRetiredQuote(t, a, q.ID.String())
	if last := sheet.LastRetirement; last == nil || last.Kind != "discarded" || last.Reason != nil || last.ActorUserID != operator.ID.String() ||
		last.Actor.ID != operator.ID.String() || last.Actor.Name != operator.Name {
		t.Fatalf("retirement by a deactivated user = %+v, want %s", sheet.LastRetirement, operator.Name)
	}
	for name, on := range sheet.Capabilities {
		if on != (name == "duplicate") {
			t.Errorf("capability %s of a discarded quote = %v", name, on)
		}
	}
	sheet = readRetiredQuote(t, a, copied.Quote.ID)
	if last := sheet.LastRetirement; last == nil || last.Kind != "cancelled" || last.Reason == nil || *last.Reason != "Cliente equivocado" || last.Actor.Name != admin.Name {
		t.Fatalf("cancellation in the sheet = %+v", sheet.LastRetirement)
	}
	// Reading changes nothing: no revision, no event, no audit (005/INV-17).
	before := a.f.Snapshot(t, a.f.A.ID)
	a.do("admin", "GET", path, "", "", 200)
	a.do("admin", "GET", "/api/v1/projects/"+q.ProjectID.String()+"/quotes?status=cancelled", "", "", 200)
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-005-B301 (005/plan §8.1, DD-2, INV-1, INV-14, tasks "Casos comunes"): the bodies of the three commands are validated like the contract
// says, with nothing written: what is not the shape of the contract is a 400, a missing or bad value a 422 with its field; another
// company's quote is the 404 even with a body that is not valid; the state, the revision and an archived project are the 409.
func TestQuotesHTTPCopyAndRetireValidation(t *testing.T) {
	a := newProjectsAPI(t)
	draft := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	sent := createQuoteAs(t, a.f, a.f.A, "Enviada")
	storeQuoteStatus(t, a, sent, "sent")
	approved := createQuoteAs(t, a.f, a.f.A, "Aprobada")
	storeQuoteStatus(t, a, approved, "approved")
	archived := createQuoteAs(t, a.f, a.f.A, "Archivada")
	p, err := a.f.Projects.Get(context.Background(), a.f.A.Users["admin"].Principal, archived.ProjectID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.f.Projects.Archive(context.Background(), a.f.A.Users["admin"].Principal, p.ID, p.Revision, project.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	foreign := createQuoteAs(t, a.f, a.f.B, "Ajena")
	rid := uuid.NewString()
	of := func(q quote.Quote, action string) string { return "/api/v1/quotes/" + q.ID.String() + "/" + action }
	for _, tc := range []struct {
		name, path, body string
		status           int
		code             string
	}{
		{"copy, broken json", of(draft, "duplicate"), `{"request_id":`, 400, "malformed_request"},
		{"copy, unknown member", of(draft, "duplicate"), strings.Replace(copyBody(rid, 1, 1), "}", `,"currency":"USD"}`, 1), 400, "malformed_request"},
		{"copy, repeated member", of(draft, "duplicate"), strings.Replace(copyBody(rid, 1, 1), "}", `,"expected_revision":2}`, 1), 400, "malformed_request"},
		{"copy, null title", of(draft, "duplicate"), strings.Replace(copyBody(rid, 1, 1), "}", `,"title":null}`, 1), 400, "malformed_request"},
		{"copy, null revision", of(draft, "duplicate"), `{"request_id":"` + rid + `","expected_revision":null,"expected_project_revision":1}`, 400, "malformed_request"},
		{"copy, no revision", of(draft, "duplicate"), `{"request_id":"` + rid + `","expected_project_revision":1}`, 422, "validation_failed:expected_revision/required"},
		{"copy, no project revision", of(draft, "duplicate"), `{"request_id":"` + rid + `","expected_revision":1}`, 422, "validation_failed:expected_project_revision/required"},
		{"copy, no request", of(draft, "duplicate"), `{"expected_revision":1,"expected_project_revision":1}`, 422, "validation_failed:request_id/required"},
		{"copy, request is not a uuid", of(draft, "duplicate"), copyBody("nope", 1, 1), 422, "validation_failed:request_id/invalid_format"},
		{"copy, revision zero", of(draft, "duplicate"), copyBody(rid, 0, 1), 422, "validation_failed:expected_revision/invalid_value"},
		{"copy, long title", of(draft, "duplicate"), strings.Replace(copyBody(rid, 1, 1), "}", `,"title":"`+strings.Repeat("á", 121)+`"}`, 1), 422, "validation_failed:title/too_long"},
		{"copy, stale revision", of(draft, "duplicate"), copyBody(rid, 2, 1), 409, "invalid_state"},
		{"copy, another project revision", of(draft, "duplicate"), copyBody(rid, 1, 2), 409, "invalid_state"},
		{"copy of an approved quote", of(approved, "duplicate"), copyBody(rid, 1, 1), 409, "invalid_state"},
		{"copy in an archived project", of(archived, "duplicate"), copyBody(rid, 1, 2), 409, "invalid_state"},
		{"copy of another company's quote", of(foreign, "duplicate"), `{}`, 404, "not_found"},
		{"copy, id is not a uuid", "/api/v1/quotes/nope/duplicate", copyBody(rid, 1, 1), 404, "not_found"},

		{"discard, reason is a number", of(draft, "discard"), `{"request_id":"` + rid + `","expected_revision":1,"reason":1}`, 400, "malformed_request"},
		{"discard, unknown member", of(draft, "discard"), `{"request_id":"` + rid + `","expected_revision":1,"status":"discarded"}`, 400, "malformed_request"},
		{"discard, repeated reason", of(draft, "discard"), `{"request_id":"` + rid + `","expected_revision":1,"reason":"a","reason":"b"}`, 400, "malformed_request"},
		{"discard, blank reason", of(draft, "discard"), retireBody(rid, 1, "  "), 422, "validation_failed:reason/required"},
		{"discard, long reason", of(draft, "discard"), retireBody(rid, 1, strings.Repeat("á", 2001)), 422, "validation_failed:reason/too_long"},
		{"discard, no revision", of(draft, "discard"), `{"request_id":"` + rid + `"}`, 422, "validation_failed:expected_revision/required"},
		{"discard of a sent quote with no reason", of(sent, "discard"), `{"request_id":"` + rid + `","expected_revision":1}`, 422, "validation_failed:reason/required"},
		{"discard, stale revision", of(draft, "discard"), retireBody(rid, 2, "x"), 409, "invalid_state"},
		{"discard of an approved quote", of(approved, "discard"), retireBody(rid, 1, "x"), 409, "invalid_state"},
		{"discard in an archived project", of(archived, "discard"), retireBody(rid, 1, "x"), 409, "invalid_state"},
		{"discard of another company's quote", of(foreign, "discard"), `{}`, 404, "not_found"},

		{"cancel, null reason", of(draft, "cancel"), `{"request_id":"` + rid + `","expected_revision":1,"reason":null}`, 400, "malformed_request"},
		{"cancel, no reason", of(draft, "cancel"), `{"request_id":"` + rid + `","expected_revision":1}`, 422, "validation_failed:reason/required"},
		{"cancel, blank reason", of(draft, "cancel"), retireBody(rid, 1, " "), 422, "validation_failed:reason/required"},
		{"cancel, no request", of(draft, "cancel"), `{"expected_revision":1,"reason":"x"}`, 422, "validation_failed:request_id/required"},
		{"cancel, stale revision", of(draft, "cancel"), retireBody(rid, 2, "x"), 409, "invalid_state"},
		{"cancel of an approved quote", of(approved, "cancel"), retireBody(rid, 1, "x"), 409, "invalid_state"},
		{"cancel of another company's quote", of(foreign, "cancel"), `{}`, 404, "not_found"},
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
	before := a.f.Snapshot(t, a.f.A.ID)
	for _, action := range []string{"duplicate", "discard", "cancel"} {
		if got := problemCode(t, a.json("admin", "POST", of(draft, action), retireBody(rid, 1, strings.Repeat("x", 64*1024)), 413)); got != "payload_too_large" {
			t.Errorf("%s: code = %s", action, got)
		}
		for _, ct := range []string{"", "text/plain"} {
			if got := problemCode(t, a.do("admin", "POST", of(draft, action), ct, `{}`, 415)); got != "unsupported_media_type" {
				t.Errorf("%s: code = %s", action, got)
			}
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	if got := decodeQuoteResult(t, a.json("admin", "POST", of(archived, "cancel"), retireBody(uuid.NewString(), 1, "Error de carga"), 200).Body.Bytes()); got.Quote.Status != "cancelled" {
		t.Fatalf("cancellation in an archived project = %+v", got.Quote)
	}
}

// T-005-B301 (005/DD-2, BR-04; Codex review of PR 155): a request id that already has its receipt is the 409 of the conflict for each
// command, whatever the new body says: other content, a body that is not valid, or the body of another command. The receipt is looked
// up before the content is judged. Another company's quote is still its 404, and nothing is written.
func TestQuotesHTTPUsedRequestIsAConflictBeforeItsContent(t *testing.T) {
	a := newProjectsAPI(t)
	foreign := createQuoteAs(t, a.f, a.f.B, "Ajena")
	long := strings.Repeat("x", 2001)
	for _, tc := range []struct {
		action string
		valid  func(rid string) string
		status int
		others map[string]func(rid string) string
	}{
		{"duplicate", func(rid string) string { return copyBody(rid, 1, 1) }, 201, map[string]func(string) string{
			"another title":        func(rid string) string { return strings.Replace(copyBody(rid, 1, 1), "}", `,"title":"Otra"}`, 1) },
			"the title written":    func(rid string) string { return strings.Replace(copyBody(rid, 1, 1), "}", `,"title":"Propuesta"}`, 1) },
			"a blank title":        func(rid string) string { return strings.Replace(copyBody(rid, 1, 1), "}", `,"title":" "}`, 1) },
			"another revision":     func(rid string) string { return copyBody(rid, 2, 1) },
			"revision zero":        func(rid string) string { return copyBody(rid, 0, 0) },
			"no project revision":  func(rid string) string { return `{"request_id":"` + rid + `","expected_revision":1}` },
			"nothing but its uuid": func(rid string) string { return `{"request_id":"` + rid + `"}` },
		}},
		{"discard", func(rid string) string { return retireBody(rid, 1, "Motivo") }, 200, map[string]func(string) string{
			"another reason":       func(rid string) string { return retireBody(rid, 1, "Otro") },
			"no reason":            func(rid string) string { return `{"request_id":"` + rid + `","expected_revision":1}` },
			"a blank reason":       func(rid string) string { return retireBody(rid, 1, " ") },
			"a long reason":        func(rid string) string { return retireBody(rid, 1, long) },
			"nothing but its uuid": func(rid string) string { return `{"request_id":"` + rid + `"}` },
		}},
		{"cancel", func(rid string) string { return retireBody(rid, 1, "Motivo") }, 200, map[string]func(string) string{
			"another reason":       func(rid string) string { return retireBody(rid, 1, "Otro") },
			"no reason":            func(rid string) string { return `{"request_id":"` + rid + `","expected_revision":1}` },
			"a blank reason":       func(rid string) string { return retireBody(rid, 1, " ") },
			"a long reason":        func(rid string) string { return retireBody(rid, 1, long) },
			"nothing but its uuid": func(rid string) string { return `{"request_id":"` + rid + `"}` },
		}},
	} {
		t.Run(tc.action, func(t *testing.T) {
			q := createQuoteAs(t, a.f, a.f.A, "Propuesta")
			path, rid := "/api/v1/quotes/"+q.ID.String()+"/", uuid.NewString()
			a.json("admin", "POST", path+tc.action, tc.valid(rid), tc.status)
			before := a.f.Snapshot(t, a.f.A.ID)
			for name, body := range tc.others {
				if got := problemCode(t, a.json("admin", "POST", path+tc.action, body(rid), 409)); got != "invalid_state" {
					t.Errorf("%s: code = %s, want invalid_state", name, got)
				}
			}
			for _, action := range []string{"duplicate", "discard", "cancel"} {
				if action != tc.action {
					if got := problemCode(t, a.json("admin", "POST", path+action, `{"request_id":"`+rid+`"}`, 409)); got != "invalid_state" {
						t.Errorf("the same request in %s: code = %s", action, got)
					}
				}
			}
			if got := problemCode(t, a.json("admin", "POST", "/api/v1/quotes/"+foreign.ID.String()+"/"+tc.action, `{"request_id":"`+rid+`"}`, 404)); got != "not_found" {
				t.Errorf("another company's quote: code = %s", got)
			}
			assertUnchanged(t, a.f, a.f.A.ID, before)
			a.json("admin", "POST", path+tc.action, tc.valid(rid), tc.status) // and the first request is still its receipt
		})
	}
}
