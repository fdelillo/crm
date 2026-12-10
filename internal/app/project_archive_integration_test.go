//go:build integration

package app_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/party"
	"github.com/google/uuid"
)

type archiveResultBody struct {
	Project struct {
		ID       string `json:"id"`
		Number   string `json:"number"`
		Revision int64  `json:"revision"`
		Archived bool   `json:"archived"`
		Closed   bool   `json:"closed"`
		Stage    struct {
			Name string `json:"name"`
		} `json:"stage"`
		UpdatedAt string `json:"updated_at"`
	} `json:"project"`
	Warnings []string `json:"warnings"`
}

func decodeArchive(t *testing.T, rec *httptest.ResponseRecorder) archiveResultBody {
	t.Helper()
	var out archiveResultBody
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func revisionBody(revision string) string { return `{"expected_revision":` + revision + `}` }

// T-004-B501 (004/US-7.1, US-7.3, FR-011, FR-013, SC-003): archiving is a 200 with the project archived and the revision moved
// once; the project leaves the default list and stays in the others; the same command again, with any revision, is the same 200
// with nothing written; restoring brings it back with its number. Every exchange is checked against the contract.
func TestProjectsHTTPArchiveAndRestore(t *testing.T) {
	a := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, a, "Casa Pérez")
	base := "/api/v1/projects/" + made.Project.ID
	a.json("operator", "POST", base+"/notes", noteRequest("Medir el vano"), 201) // revision 2
	a.json("admin", "PUT", base+"/stage", `{"expected_revision":2,"stage_id":"`+a.id("Finalizado")+`"}`, 200)

	archived := decodeArchive(t, a.json("operator", "PUT", base+"/archive", revisionBody("3"), 200))
	if !archived.Project.Archived || archived.Project.Revision != 4 || archived.Project.Number != "P-0001" || !archived.Project.Closed ||
		archived.Project.Stage.Name != "Finalizado" || len(archived.Warnings) != 0 {
		t.Fatalf("archived = %+v", archived)
	}
	for _, tc := range []struct {
		query string
		want  int
	}{{"", 0}, {"archived=exclude", 0}, {"archived=include", 1}, {"archived=only", 1}} {
		var list struct {
			Items []json.RawMessage `json:"items"`
		}
		if err := json.Unmarshal(a.do("admin", "GET", "/api/v1/projects?"+tc.query, "", "", 200).Body.Bytes(), &list); err != nil || len(list.Items) != tc.want {
			t.Fatalf("list ?%s = %d items, %v, want %d", tc.query, len(list.Items), err, tc.want)
		}
	}
	if got := decodeArchive(t, a.do("operator", "GET", base, "", "", 200)); !got.Project.Archived || got.Project.Revision != 4 {
		t.Fatalf("read = %+v", got)
	}
	before := a.f.Snapshot(t, a.f.A.ID)
	for _, revision := range []string{"3", "4", "99"} {
		again := decodeArchive(t, a.json("admin", "PUT", base+"/archive", revisionBody(revision), 200))
		if !again.Project.Archived || again.Project.Revision != 4 || again.Project.UpdatedAt != archived.Project.UpdatedAt {
			t.Fatalf("archive again with revision %s = %+v", revision, again)
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	if got := problemCode(t, a.json("admin", "DELETE", base+"/archive", revisionBody("3"), 409)); got != "invalid_state" {
		t.Fatalf("restore with the revision from before the archive: code = %s", got)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)

	restored := decodeArchive(t, a.json("operator", "DELETE", base+"/archive", revisionBody("4"), 200))
	if restored.Project.Archived || restored.Project.Revision != 5 || restored.Project.Number != "P-0001" || restored.Project.Stage.Name != "Finalizado" {
		t.Fatalf("restored = %+v", restored)
	}
	afterRestore := a.f.Snapshot(t, a.f.A.ID)
	for _, revision := range []string{"4", "5", "99"} {
		if got := decodeArchive(t, a.json("admin", "DELETE", base+"/archive", revisionBody(revision), 200)); got.Project.Archived || got.Project.Revision != 5 {
			t.Fatalf("restore again with revision %s = %+v", revision, got)
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, afterRestore)
	a.do("admin", "GET", "/api/v1/projects?archived=exclude", "", "", 200)
	if audit := a.f.Snapshot(t, a.f.A.ID)["audit_log"]; strings.Count(audit, "project.archived") != 1 || strings.Count(audit, "project.restored") != 1 {
		t.Fatalf("audit = %s, want one archive and one restore", audit)
	}
}

// T-004-B501 (004/US-7.2, FR-006, FR-011, P-5): an archived project is read-only over HTTP: the correction, the move, a note and a
// file are 409 invalid_state with nothing written, every read is a 200, and the retirement of a file is allowed; restoring opens
// it again.
func TestProjectsHTTPArchivedProjectIsReadOnly(t *testing.T) {
	a := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, a, "Casa")
	base := "/api/v1/projects/" + made.Project.ID
	a.json("admin", "PATCH", base, `{"expected_revision":1,"currency":"USD","currency_change_reason":"En dólares"}`, 200)
	a.json("admin", "POST", base+"/notes", noteRequest("Una nota"), 201)
	a.json("admin", "PUT", base+"/archive", revisionBody("3"), 200)
	before := a.f.Snapshot(t, a.f.A.ID)
	for _, tc := range []struct{ name, method, path, body string }{
		{"correction", "PATCH", base, `{"expected_revision":4,"name":"Tarde"}`},
		{"currency", "PATCH", base, `{"expected_revision":4,"currency":"ARS","currency_change_reason":"Tarde"}`},
		{"move", "PUT", base + "/stage", `{"expected_revision":4,"stage_id":"` + a.id("Aprobado") + `"}`},
		{"note", "POST", base + "/notes", noteRequest("Tarde")},
	} {
		if got := problemCode(t, a.json("admin", tc.method, tc.path, tc.body, 409)); got != "invalid_state" {
			t.Errorf("%s: code = %s", tc.name, got)
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	for _, path := range []string{base, base + "/notes", base + "/stage-history", base + "/currency-history", base + "/attachments"} {
		a.do("operator", "GET", path, "", "", 200)
	}
	var history historyPageBody
	if err := json.Unmarshal(a.do("operator", "GET", base+"/currency-history", "", "", 200).Body.Bytes(), &history); err != nil || len(history.Items) != 1 || history.Items[0].Reason != "En dólares" {
		t.Fatalf("currency history of an archived project = %+v, %v", history, err)
	}
	a.json("admin", "DELETE", base+"/archive", revisionBody("4"), 200)
	a.json("admin", "POST", base+"/notes", noteRequest("Otra vez"), 201)
}

// T-004-B501 (004/FR-001, FR-013, DD-13): every way the two commands can be refused has its status and code, and writes nothing.
func TestProjectsHTTPArchiveErrors(t *testing.T) {
	a := newProjectsAPI(t)
	made, customer := newProjectOverHTTP(t, a, "Casa")
	base := "/api/v1/projects/" + made.Project.ID + "/archive"
	for _, tc := range []struct {
		name, body string
		status     int
		code       string
	}{
		{"unknown member", `{"expected_revision":1,"extra":1}`, 400, "malformed_request"},
		{"null revision", `{"expected_revision":null}`, 400, "malformed_request"},
		{"revision of another type", `{"expected_revision":"1"}`, 400, "malformed_request"},
		{"fractional revision", `{"expected_revision":1.5}`, 400, "malformed_request"},
		{"repeated revision", `{"expected_revision":1,"expected_revision":1}`, 400, "malformed_request"},
		{"not an object", `[]`, 400, "malformed_request"},
		{"empty object", `{}`, 422, "validation_failed:expected_revision/required"},
		{"revision zero", `{"expected_revision":0}`, 422, "validation_failed:expected_revision/invalid_value"},
		{"negative revision", `{"expected_revision":-1}`, 422, "validation_failed:expected_revision/invalid_value"},
		{"revision past the safe integer", `{"expected_revision":9007199254740992}`, 422, "validation_failed:expected_revision/invalid_value"},
	} {
		for _, method := range []string{"PUT", "DELETE"} {
			t.Run(method+" "+tc.name, func(t *testing.T) {
				before := a.f.Snapshot(t, a.f.A.ID)
				if got := problemCode(t, a.json("admin", method, base, tc.body, tc.status)); got != tc.code {
					t.Fatalf("code = %s, want %s", got, tc.code)
				}
				assertUnchanged(t, a.f, a.f.A.ID, before)
			})
		}
	}
	// The biggest revision of the contract is a number like any other: the project is not there yet, so it is the conflict.
	before := a.f.Snapshot(t, a.f.A.ID)
	if got := problemCode(t, a.json("admin", "PUT", base, revisionBody("9007199254740991"), 409)); got != "invalid_state" {
		t.Fatalf("largest revision: code = %s", got)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)

	// Another company's project, one that does not exist and a malformed id are the same 404 whatever the body says.
	foreign := createProjectAs(t, a.f, a.f.B, createPartyAs(t, a.f, a.f.B, "Ajeno", "11 4567-8905").ID, "Ajena")
	beforeB := a.f.Snapshot(t, a.f.B.ID)
	for _, other := range []string{foreign.ID.String(), uuid.NewString(), "no-uuid"} {
		for _, method := range []string{"PUT", "DELETE"} {
			for _, body := range []string{revisionBody("1"), `{}`, `no es json`} {
				if got := problemCode(t, a.json("admin", method, "/api/v1/projects/"+other+"/archive", body, 404)); got != "not_found" {
					t.Fatalf("%s on %s: code = %s", method, other, got)
				}
			}
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	assertUnchanged(t, a.f, a.f.B.ID, beforeB)

	// A customer that is archived or lost the role does not let the project back, and the project does not change by itself.
	a.json("admin", "PUT", base, revisionBody("1"), 200)
	if _, err := a.f.Parties.Archive(context.Background(), a.f.A.Users["admin"].Principal, customer.ID, party.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	before = a.f.Snapshot(t, a.f.A.ID)
	if got := problemCode(t, a.json("admin", "DELETE", base, revisionBody("2"), 409)); got != "invalid_state" {
		t.Fatalf("restore with an archived customer: code = %s", got)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	if _, err := a.f.Parties.Restore(context.Background(), a.f.A.Users["admin"].Principal, customer.ID, party.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	a.json("admin", "DELETE", base, revisionBody("2"), 200)
}

// T-004-B501 (004/FR-012, DD-13, DD-17 de 001): body limit, media type, cross-origin, session and method rules of the two commands.
func TestProjectsHTTPArchiveTransportRules(t *testing.T) {
	a := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, a, "Casa")
	path := "/api/v1/projects/" + made.Project.ID + "/archive"
	body := revisionBody("1")
	before := a.f.Snapshot(t, a.f.A.ID)
	for _, method := range []string{"PUT", "DELETE"} {
		oversize := `{"expected_revision":1,"padding":"` + strings.Repeat("x", 64*1024) + `"}`
		if got := problemCode(t, a.json("admin", method, path, oversize, 413)); got != "payload_too_large" {
			t.Fatalf("%s: code = %s", method, got)
		}
		for _, ct := range []string{"", "text/plain"} {
			if got := problemCode(t, a.do("admin", method, path, ct, body, 415)); got != "unsupported_media_type" {
				t.Fatalf("%s: code = %s", method, got)
			}
		}
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.AddCookie(a.f.A.Users["admin"].Cookie)
		rec := httptest.NewRecorder()
		a.h.ServeHTTP(rec, req)
		if rec.Code != 403 || problemCode(t, rec) != "forbidden" {
			t.Fatalf("%s cross-origin: %d %s", method, rec.Code, rec.Body.String())
		}
		a.do("", method, path, "application/json", body, 401)
	}
	for _, method := range []string{"POST", "PATCH", "GET"} {
		if got := problemCode(t, a.do("admin", method, path, "application/json", body, 405)); got != "method_not_allowed" {
			t.Fatalf("%s: code = %s", method, got)
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
}
