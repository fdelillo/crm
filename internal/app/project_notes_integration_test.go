//go:build integration

package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/outbox"
	"github.com/fdelillo/crm/internal/platform/password"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/tenant"
	"github.com/fdelillo/crm/internal/testsupport/apitest"
	"github.com/fdelillo/crm/internal/testsupport/contract"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
)

type noteBody struct {
	ID     string `json:"id"`
	Body   string `json:"body"`
	Author struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"author"`
	CreatedAt time.Time `json:"created_at"`
}

type noteResultBody struct {
	Note            noteBody `json:"note"`
	ProjectRevision int64    `json:"project_revision"`
}

type noteListBody struct {
	Items   []noteBody `json:"items"`
	HasMore bool       `json:"has_more"`
}

func noteRequest(body string) string {
	encoded, _ := json.Marshal(body)
	return `{"request_id":"` + uuid.NewString() + `","body":` + string(encoded) + `}`
}

// archiveProjectBySQL stands for the archive of a later phase: the notes must refuse an archived project.
func archiveProjectBySQL(t *testing.T, a *projectsAPI, id string) {
	t.Helper()
	err := a.f.Runner.InTenantTx(context.Background(), a.f.A.ID, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE app.projects SET archived_at = now() WHERE id = $1`, id)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// T-004-B302 (004/US-6.1, FR-006, FR-013, SC-003): adding a note is a 201 with the note, its author and the new revision of the
// project; the log reads it back newest first and by pages, the same request again is the same 201 with nothing written, and the
// answers carry the author's name and nothing else of the user. Every exchange is checked against the contract.
func TestProjectsHTTPNotesAddReadAndReplay(t *testing.T) {
	a := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, a, "Casa Pérez")
	base := "/api/v1/projects/" + made.Project.ID + "/notes"

	var empty noteListBody
	if err := json.Unmarshal(a.do("operator", "GET", base, "", "", 200).Body.Bytes(), &empty); err != nil || empty.Items == nil || len(empty.Items) != 0 || empty.HasMore {
		t.Fatalf("an empty log = %+v, %v", empty, err)
	}
	first := noteRequest("Medir el vano <b>otra vez</b>")
	rec := a.json("operator", "POST", base, first, 201)
	var added noteResultBody
	if err := json.Unmarshal(rec.Body.Bytes(), &added); err != nil {
		t.Fatal(err)
	}
	if added.ProjectRevision != 2 || added.Note.Body != "Medir el vano <b>otra vez</b>" || added.Note.ID == "" || added.Note.Author.ID != a.f.A.Users["operator"].ID.String() ||
		added.Note.CreatedAt.IsZero() || added.Note.CreatedAt.Location() != time.UTC {
		t.Fatalf("added = %+v", added)
	}
	// The user shows by id and name; no email, phone, role or status of the user is in the answer.
	var raw struct {
		Note   map[string]json.RawMessage `json:"note"`
		Author map[string]json.RawMessage
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	var author map[string]json.RawMessage
	if err := json.Unmarshal(raw.Note["author"], &author); err != nil {
		t.Fatal(err)
	}
	if len(raw.Note) != 4 || len(author) != 2 || author["id"] == nil || author["name"] == nil {
		t.Fatalf("members of the note: %v, of the author: %v", raw.Note, author)
	}
	read := decodeProject(t, a.do("admin", "GET", "/api/v1/projects/"+made.Project.ID, "", "", 200))
	if read.Project.Revision != 2 {
		t.Fatalf("the project is at revision %d after a note, want 2", read.Project.Revision)
	}

	before := a.f.Snapshot(t, a.f.A.ID)
	var replay noteResultBody
	if err := json.Unmarshal(a.json("operator", "POST", base, first, 201).Body.Bytes(), &replay); err != nil || replay.Note != added.Note || replay.ProjectRevision != 2 {
		t.Fatalf("replay = %+v, %v; want %+v", replay, err, added)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)

	second := decodeInto[noteResultBody](t, a.json("admin", "POST", base, noteRequest("Segunda"), 201).Body.Bytes())
	third := decodeInto[noteResultBody](t, a.json("admin", "POST", base, noteRequest("Tercera"), 201).Body.Bytes())
	if second.ProjectRevision != 3 || third.ProjectRevision != 4 {
		t.Fatalf("revisions = %d, %d, want 3, 4", second.ProjectRevision, third.ProjectRevision)
	}
	var page noteListBody
	if err := json.Unmarshal(a.do("operator", "GET", base, "", "", 200).Body.Bytes(), &page); err != nil || len(page.Items) != 3 || page.HasMore ||
		page.Items[0].ID != third.Note.ID || page.Items[1].ID != second.Note.ID || page.Items[2].ID != added.Note.ID {
		t.Fatalf("log = %+v, %v", page, err)
	}
	if err := json.Unmarshal(a.do("admin", "GET", base+"?limit=1&offset=1", "", "", 200).Body.Bytes(), &page); err != nil || len(page.Items) != 1 || !page.HasMore || page.Items[0].ID != second.Note.ID {
		t.Fatalf("second page = %+v, %v", page, err)
	}
	if err := json.Unmarshal(a.do("admin", "GET", base+"?limit=2&offset=2", "", "", 200).Body.Bytes(), &page); err != nil || len(page.Items) != 1 || page.HasMore {
		t.Fatalf("last page = %+v, %v", page, err)
	}
	// A note can be neither edited nor deleted: there is no such route, and the collection takes no other method.
	for _, route := range []struct{ method, path string }{
		{"PATCH", base + "/" + added.Note.ID}, {"PUT", base + "/" + added.Note.ID}, {"DELETE", base + "/" + added.Note.ID},
		{"PATCH", base}, {"PUT", base}, {"DELETE", base},
	} {
		if code := statusOf(t, a, route.method, route.path); code != 404 && code != 405 {
			t.Errorf("%s %s answers %d", route.method, route.path, code)
		}
	}
	if err := json.Unmarshal(a.do("admin", "GET", base, "", "", 200).Body.Bytes(), &page); err != nil || len(page.Items) != 3 || page.Items[2].Body != added.Note.Body {
		t.Fatalf("the log changed: %+v, %v", page, err)
	}
}

// statusOf is what the router answers to the administrator for a request with a small JSON body.
func statusOf(t *testing.T, a *projectsAPI, method, path string) int {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(`{"body":"x"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(a.f.A.Users["admin"].Cookie)
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	return rec.Code
}

// T-004-B302 (004/US-6.1, P-5, FR-006, FR-012, FR-014, DD-13): a closed project takes notes and an archived one answers 409 and
// writes nothing but is still read; a project of another company, one that does not exist and a malformed id are the same 404 even
// with a body that would be refused; every way a note is refused has its status and code and writes nothing.
func TestProjectsHTTPNoteErrors(t *testing.T) {
	a := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, a, "Casa")
	id := made.Project.ID
	base := "/api/v1/projects/" + id + "/notes"
	taken := uuid.NewString()
	a.json("admin", "POST", base, `{"request_id":"`+taken+`","body":"Ya existe"}`, 201)
	for _, tc := range []struct {
		name, body string
		status     int
		code       string
	}{
		{"unknown member", `{"request_id":"` + uuid.NewString() + `","body":"x","extra":1}`, 400, "malformed_request"},
		{"null body", `{"request_id":"` + uuid.NewString() + `","body":null}`, 400, "malformed_request"},
		{"null request id", `{"request_id":null,"body":"x"}`, 400, "malformed_request"},
		{"body of another type", `{"request_id":"` + uuid.NewString() + `","body":5}`, 400, "malformed_request"},
		{"repeated body member", `{"request_id":"` + uuid.NewString() + `","body":"a","body":"b"}`, 400, "malformed_request"},
		{"repeated request id member", `{"request_id":"` + uuid.NewString() + `","request_id":"` + uuid.NewString() + `","body":"a"}`, 400, "malformed_request"},
		{"member repeated with another case", `{"request_id":"` + uuid.NewString() + `","body":"a","Body":"b"}`, 400, "malformed_request"},
		{"not an object", `["x"]`, 400, "malformed_request"},
		{"empty object", `{}`, 422, "validation_failed:body/required"},
		{"body absent", `{"request_id":"` + uuid.NewString() + `"}`, 422, "validation_failed:body/required"},
		{"request id absent", `{"body":"x"}`, 422, "validation_failed:request_id/required"},
		{"request id is not a uuid", `{"request_id":"nope","body":"x"}`, 422, "validation_failed:request_id/invalid_format"},
		{"empty body", `{"request_id":"` + uuid.NewString() + `","body":""}`, 422, "validation_failed:body/required"},
		{"only blanks", `{"request_id":"` + uuid.NewString() + `","body":" \n\t "}`, 422, "validation_failed:body/required"},
		{"2001 characters", `{"request_id":"` + uuid.NewString() + `","body":"` + strings.Repeat("ñ", 2001) + `"}`, 422, "validation_failed:body/too_long"},
		{"request id taken by another body", `{"request_id":"` + taken + `","body":"Otro texto"}`, 409, "invalid_state"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := a.f.Snapshot(t, a.f.A.ID)
			if got := problemCode(t, a.json("admin", "POST", base, tc.body, tc.status)); got != tc.code {
				t.Fatalf("code = %s, want %s", got, tc.code)
			}
			assertUnchanged(t, a.f, a.f.A.ID, before)
		})
	}
	// Bytes that are not UTF-8 would be swapped for U+FFFD by the JSON decoder: the body is refused and nothing is saved.
	invalidBefore := a.f.Snapshot(t, a.f.A.ID)
	for _, raw := range []string{"a\xffb", "\xc3\x28", "\xed\xa0\x80"} {
		if got := problemCode(t, a.json("admin", "POST", base, `{"request_id":"`+uuid.NewString()+`","body":"`+raw+`"}`, 400)); got != "malformed_request" {
			t.Fatalf("invalid UTF-8: code = %s", got)
		}
	}
	// The same goes for a surrogate escaped in the JSON that is not half of a pair.
	for _, escaped := range []string{`\ud800`, `\udc00`, `\ud800x`, `\ud800\u0041`, `a\uDFFFb`} {
		if got := problemCode(t, a.json("admin", "POST", base, `{"request_id":"`+uuid.NewString()+`","body":"`+escaped+`"}`, 400)); got != "malformed_request" {
			t.Fatalf("lone surrogate %s: code = %s", escaped, got)
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, invalidBefore)
	// A valid pair, the literal text of an escaped backslash and U+FFFD are text like any other.
	for escaped, want := range map[string]string{`\ud83d\ude00`: "\U0001F600", `\\ud800`: `\ud800`, `\ufffd`: "\uFFFD", "\uFFFD": "\uFFFD"} {
		res := decodeInto[noteResultBody](t, a.json("admin", "POST", base, `{"request_id":"`+uuid.NewString()+`","body":"`+escaped+`"}`, 201).Body.Bytes())
		if res.Note.Body != want {
			t.Fatalf("body %s was saved as %q, want %q", escaped, res.Note.Body, want)
		}
	}
	// The same request id from another user is a conflict that does not say whose note it is.
	if got := problemCode(t, a.json("operator", "POST", base, `{"request_id":"`+taken+`","body":"Ya existe"}`, 409)); got != "invalid_state" {
		t.Fatalf("code = %s", got)
	}
	a.json("admin", "POST", base, `{"request_id":"`+uuid.NewString()+`","body":"`+strings.Repeat("ñ", 2000)+`"}`, 201)

	// Another company's project, one that does not exist and a malformed id are all the same 404, whatever the body says.
	foreign := createProjectAs(t, a.f, a.f.B, createPartyAs(t, a.f, a.f.B, "Ajeno", "11 4567-8905").ID, "Ajena")
	before := a.f.Snapshot(t, a.f.A.ID)
	beforeB := a.f.Snapshot(t, a.f.B.ID)
	for _, other := range []string{foreign.ID.String(), uuid.NewString(), "no-uuid"} {
		for _, body := range []string{noteRequest("x"), `{"body":null}`, `{}`, `no es json`} {
			if got := problemCode(t, a.json("admin", "POST", "/api/v1/projects/"+other+"/notes", body, 404)); got != "not_found" {
				t.Fatalf("POST on %s: code = %s", other, got)
			}
		}
		if got := problemCode(t, a.do("admin", "GET", "/api/v1/projects/"+other+"/notes", "", "", 404)); got != "not_found" {
			t.Fatalf("GET on %s: code = %s", other, got)
		}
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	assertUnchanged(t, a.f, a.f.B.ID, beforeB)

	// Closed: allowed. Archived: 409 and still readable.
	current := decodeProject(t, a.do("admin", "GET", "/api/v1/projects/"+id, "", "", 200)).Project.Revision
	a.json("admin", "PUT", "/api/v1/projects/"+id+"/stage", `{"expected_revision":`+strconv.FormatInt(current, 10)+`,"stage_id":"`+a.id("Finalizado")+`"}`, 200)
	closedNote := decodeInto[noteResultBody](t, a.json("admin", "POST", base, noteRequest("Entregada"), 201).Body.Bytes())
	archiveProjectBySQL(t, a, id)
	before = a.f.Snapshot(t, a.f.A.ID)
	if got := problemCode(t, a.json("admin", "POST", base, noteRequest("Tarde"), 409)); got != "invalid_state" {
		t.Fatalf("archived: code = %s", got)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	var page noteListBody
	if err := json.Unmarshal(a.do("operator", "GET", base, "", "", 200).Body.Bytes(), &page); err != nil || len(page.Items) != 7 || page.Items[0].ID != closedNote.Note.ID {
		t.Fatalf("the log of an archived project = %+v, %v", page, err)
	}
	// A replay of a note confirmed before the project was archived is the same 201.
	a.json("admin", "POST", base, `{"request_id":"`+taken+`","body":"Ya existe"}`, 201)
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-004-B302 (004/FR-007, DD-7): the paging of the log is validated like the one of the histories, a repeated parameter is
// refused and an offset past the end is an empty page.
func TestProjectsHTTPNoteParameters(t *testing.T) {
	a := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, a, "Casa")
	path := "/api/v1/projects/" + made.Project.ID + "/notes"
	for _, query := range []string{"limit=0", "limit=101", "limit=x", "offset=-1", "offset=1000001", "limit=1&limit=2"} {
		if got := problemCode(t, a.do("admin", "GET", path+"?"+query, "", "", 400)); got != "malformed_request" {
			t.Errorf("?%s: code = %s", query, got)
		}
	}
	for _, query := range []string{"", "limit=100&offset=1000000", "limit=1"} {
		a.do("operator", "GET", path+"?"+query, "", "", 200)
	}
	a.do("", "GET", path, "", "", 401)
}

// T-004-B302 (004/FR-012, DD-13, DD-17 de 001): the body limit, the media type, the cross-origin rule and the session of the
// mutation, and the permission before the project is looked up.
func TestProjectsHTTPNoteTransportRules(t *testing.T) {
	a := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, a, "Casa")
	path := "/api/v1/projects/" + made.Project.ID + "/notes"
	body := noteRequest("Una nota")
	before := a.f.Snapshot(t, a.f.A.ID)
	oversize := `{"request_id":"` + uuid.NewString() + `","body":"` + strings.Repeat("x", 64*1024) + `"}`
	if got := problemCode(t, a.json("admin", "POST", path, oversize, 413)); got != "payload_too_large" {
		t.Fatalf("code = %s", got)
	}
	for _, ct := range []string{"", "text/plain"} {
		if got := problemCode(t, a.do("admin", "POST", path, ct, body, 415)); got != "unsupported_media_type" {
			t.Fatalf("code = %s", got)
		}
	}
	req := httptest.NewRequest("POST", path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	req.AddCookie(a.f.A.Users["admin"].Cookie)
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	if rec.Code != 403 || problemCode(t, rec) != "forbidden" {
		t.Fatalf("cross-origin: %d %s", rec.Code, rec.Body.String())
	}
	a.do("", "POST", path, "application/json", body, 401)
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// newNotesLogAPI is the router with the real services of 001 to 004 logging to logger in the way of `crm serve`, with a client
// that has a cookie jar and checks every exchange against the contracts.
func newNotesLogAPI(t *testing.T, logger *slog.Logger) func() configurationClient {
	t.Helper()
	c := clock.Real{}
	runner := db.NewTxRunner(pgtest.AppPool(t), db.WithLogger(logger))
	hasher := password.NewHasher(2)
	recorder := audit.NewRecorder()
	users := identity.NewService(runner, outbox.NewEnqueuer(c), c, 24*time.Hour, 7*24*time.Hour,
		identity.WithAuthentication(hasher, recorder, []byte("0123456789abcdef0123456789abcdef"), logger))
	companies := tenant.NewService(runner, users, settings.NewTemplateSeeder(c), hasher, recorder, logger)
	configuration := settings.NewService(runner, recorder, project.Usage{}, c, logger)
	parties := party.NewService(runner, recorder, party.NoLedgers{}, project.Usage{}, c, logger)
	projects := project.NewService(project.Deps{Runner: runner, Audit: recorder, Clock: c, Logger: logger, Pipeline: configuration, Customers: parties,
		Locations: companies, Finance: project.UnavailableFinance{}, Costs: project.UnavailableCosts{}, Links: project.NoCommercialLinks{}, Storage: e2e.NewStorage()})
	root := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(users, companies, configuration, parties, projects, c, logger),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()},
		app.NewCommonMiddleware(logger, false, nil))
	return func() configurationClient {
		s := apitest.NewServer(t, root)
		contract.Default(t).Wrap(t, s.Client)
		return configurationClient{t: t, s: s}
	}
}

// T-004-B302 (004/INV-15, FR-012, D-2): the text of a note is in no line the server logs, in the requests that work, in the replay,
// in the ones it refuses and in the ones that conflict, and it is in no row of the audit log. The check is not vacuous: the log has
// a line for each request, and the text is in the log of notes read back.
func TestProjectNotesLeaveNoCanaryInTheServerLogNorTheAudit(t *testing.T) {
	var logs bytes.Buffer
	newClient := newNotesLogAPI(t, slog.New(slog.NewJSONHandler(&logs, nil)))
	admin := newClient()
	signup := decodeInto[map[string]any](t, admin.do("POST", "/api/v1/auth/signup",
		`{"name":"Ana","email":"`+uuid.NewString()+`@example.com","password":"valid-password","company_name":"Empresa de Prueba SA","base_currency":"ARS","industry_template_code":"generic"}`, 201))
	tenantID := uuid.MustParse(signup["tenant"].(map[string]any)["id"].(string))
	customer := decodeInto[partyBody](t, admin.do("POST", "/api/v1/parties", `{"name":"Cliente Canario","phones":[{"number":"11 4567-8901"}],"roles":["customer"]}`, 201))
	made := decodeInto[projectResultBody](t, admin.do("POST", "/api/v1/projects",
		`{"request_id":"`+uuid.NewString()+`","name":"Casa","customer_id":"`+customer.ID+`","currency":"ARS"}`, 201))
	path := "/api/v1/projects/" + made.Project.ID + "/notes"

	const (
		accepted = "nota-canario-b302-7741"
		replayed = "nota-canario-b302-7742"
		refused  = "rechazada-canario-b302-7743"
		clashing = "choque-canario-b302-7744"
		invalid  = "invalida-canario-b302-7745"
	)
	replayID := uuid.NewString()
	admin.do("POST", path, `{"request_id":"`+uuid.NewString()+`","body":"`+accepted+`"}`, 201)
	admin.do("POST", path, `{"request_id":"`+replayID+`","body":"`+replayed+`"}`, 201)
	admin.do("POST", path, `{"request_id":"`+replayID+`","body":"`+replayed+`"}`, 201)
	admin.do("POST", path, `{"request_id":"`+replayID+`","body":"`+clashing+`"}`, 409)
	admin.do("POST", path, `{"request_id":"`+uuid.NewString()+`","body":"`+refused+`","unknown":"`+refused+`"}`, 400)
	admin.do("POST", path, `{"request_id":"nope","body":"`+invalid+strings.Repeat("x", 2000)+`"}`, 422)
	admin.do("GET", path, "", 200)

	routes := map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var entry struct{ Method, Route string }
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("log line is not JSON: %q", line)
		}
		if strings.HasSuffix(entry.Route, "/notes") {
			routes[entry.Method+" "+entry.Route]++
		}
	}
	if routes["POST /api/v1/projects/{projectId}/notes"] != 6 || routes["GET /api/v1/projects/{projectId}/notes"] != 1 {
		t.Errorf("log lines of the notes routes = %v, want 6 POST and 1 GET", routes)
	}
	for _, canary := range []string{accepted, replayed, refused, clashing, invalid, "canario-b302"} {
		if strings.Contains(strings.ToLower(logs.String()), canary) {
			t.Errorf("the server log carries the canary %q", canary)
		}
	}
	var audited, notes int
	err := db.NewTxRunner(pgtest.AppPool(t)).InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log a WHERE a::text ILIKE '%canario-b302%'`).Scan(&audited); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.project_notes WHERE body LIKE '%canario-b302%'`).Scan(&notes)
	})
	if err != nil || audited != 0 || notes != 2 {
		t.Fatalf("rows of the audit with a canary: %d (want 0), notes stored with one: %d (want 2), %v", audited, notes, err)
	}
}
