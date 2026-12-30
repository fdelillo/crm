//go:build integration

package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
)

// companyThroughTheAPI is a company registered with the API: its administrator and an operator invited through the flow of 001,
// each with its own session.
type companyThroughTheAPI struct {
	id              uuid.UUID
	admin, operator configurationClient
}

func registerCompanyThroughTheAPI(t *testing.T, newClient func() configurationClient, runner db.TxRunner, name string) companyThroughTheAPI {
	t.Helper()
	c := companyThroughTheAPI{admin: newClient(), operator: newClient()}
	email := uuid.NewString() + "@example.com"
	signup := decodeInto[map[string]any](t, c.admin.do("POST", "/api/v1/auth/signup",
		`{"name":"Ana","email":"`+email+`","password":"valid-password","company_name":"`+name+`","base_currency":"ARS","industry_template_code":"generic"}`, 201))
	c.id = uuid.MustParse(signup["tenant"].(map[string]any)["id"].(string))
	c.admin.do("POST", "/api/v1/auth/email-verification/confirm", `{"token":"`+outboxToken(t, runner, c.id, email, "email_verification")+`"}`, 204)
	operatorEmail := uuid.NewString() + "@example.com"
	c.admin.do("POST", "/api/v1/users/invitations", `{"email":"`+operatorEmail+`","role":"operator"}`, 201)
	c.operator.do("POST", "/api/v1/auth/invitations/accept",
		`{"token":"`+invitationHTTPToken(t, runner, c.id, operatorEmail)+`","name":"Beto","password":"valid-password"}`, 201)
	return c
}

// projectListIDs is the ids of a page of GET /projects, in its order.
func projectListIDs(t *testing.T, raw []byte) []string {
	t.Helper()
	var page struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &page); err != nil {
		t.Fatal(err)
	}
	ids := make([]string, len(page.Items))
	for i, it := range page.Items {
		ids[i] = it.ID
	}
	return ids
}

// moneyKeys are the members a Project must not have while 004 runs without its financial providers: no amount is made up.
var moneyKeys = []string{"amount", "amount_cents", "balance", "collected", "agreed_amount", "cost", "costs_total", "margin", "price", "debt"}

// assertNoInventedMoney walks an answer and fails on any member that would carry money, and on a capability that is on.
func assertNoInventedMoney(t *testing.T, raw []byte) {
	t.Helper()
	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch v := v.(type) {
		case map[string]any:
			for k, child := range v {
				for _, m := range moneyKeys {
					if k == m {
						t.Errorf("%s.%s carries money with no financial provider installed", path, k)
					}
				}
				if k == "capabilities" {
					for name, on := range child.(map[string]any) {
						if on != false {
							t.Errorf("%s.capabilities.%s = %v with no provider installed", path, name, on)
						}
					}
				}
				walk(path+"."+k, child)
			}
		case []any:
			for i, child := range v {
				walk(path+"["+strconv.Itoa(i)+"]", child)
			}
		}
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	walk("$", v)
}

// T-004-B601, T-004-B605 (004/SC-003, SC-004, FR-001, FR-002, FR-006, FR-007, FR-011, FR-012, P-1, INV-1, INV-8, INV-12; the
// independent test of the phase): the operational core is used only through the API, in two companies with the same customer
// name, with both roles and with none of 005 to 010: create, search, move, note, file and archive, plus the reads that stay
// possible on an archived project and its restoration. The financial routes answer their 409 with no state and no amount, the
// list by customer is the sheet of 003, nothing of one company reaches the other, and every exchange matches the contracts.
func TestProjectWorkThroughTheAPI(t *testing.T) {
	newClient := newProjectsLogAPI(t, slog.New(slog.NewTextHandler(io.Discard, nil)))
	runner := db.NewTxRunner(pgtest.AppPool(t))
	a := registerCompanyThroughTheAPI(t, newClient, runner, "Herrería Sur")
	b := registerCompanyThroughTheAPI(t, newClient, runner, "Aberturas Norte")

	type work struct {
		juan, ana, cerramiento, porton string
		file                           []byte
		fileID                         string
	}
	done := map[uuid.UUID]*work{}
	for _, c := range []companyThroughTheAPI{a, b} {
		w := &work{}
		done[c.id] = w
		// The customers are parties of 003, loaded by the operator; both companies have a "Juan Pérez".
		w.juan = decodeInto[partyBody](t, c.operator.do("POST", "/api/v1/parties", `{"name":"Juan Pérez","phones":[{"number":"11 4567-8901"}],"roles":["customer"]}`, 201)).ID
		w.ana = decodeInto[partyBody](t, c.admin.do("POST", "/api/v1/parties", `{"name":"Ana Gómez","phones":[{"number":"11 4567-8902"}],"roles":["customer"]}`, 201)).ID

		// Create: the operator's project is P-0001 in each company, the administrator's P-0002; the same request again is the
		// same project and number. The sheet carries no amount and every capability off (P-1).
		create := `{"request_id":"` + uuid.NewString() + `","name":"Cerramiento Pérez","customer_id":"` + w.juan + `","currency":"ARS","address":"Av. Córdoba 1234"}`
		raw := c.operator.do("POST", "/api/v1/projects", create, 201)
		assertNoInventedMoney(t, raw)
		first := decodeInto[projectResultBody](t, raw).Project
		if again := decodeInto[projectResultBody](t, c.operator.do("POST", "/api/v1/projects", create, 201)).Project; again.ID != first.ID || again.Number != "P-0001" {
			t.Fatalf("the same creation again = %+v, want %s P-0001", again, first.ID)
		}
		second := decodeInto[projectResultBody](t, c.admin.do("POST", "/api/v1/projects",
			`{"request_id":"`+uuid.NewString()+`","name":"Portón Gómez","customer_id":"`+w.ana+`","currency":"USD"}`, 201)).Project
		if first.Number != "P-0001" || second.Number != "P-0002" || first.Customer.ID != w.juan || first.Customer.Name != "Juan Pérez" || first.Stage.Type != "open" {
			t.Fatalf("numbers %s and %s, first %+v", first.Number, second.Number, first)
		}
		w.cerramiento, w.porton = first.ID, second.ID

		// Search: by the address without accents, by the number and by the name; the customer's name is not searched (DD-7).
		for query, want := range map[string][]string{"cordoba": {first.ID}, "P-0002": {second.ID}, "PEREZ": {first.ID}, "juan": {}} {
			if got := projectListIDs(t, c.operator.do("GET", "/api/v1/projects?q="+url.QueryEscape(query), "", 200)); !equalIDs(got, want) {
				t.Errorf("search %q = %v, want %v", query, got, want)
			}
		}
		// The list by customer is the section of the sheet of 003: it holds the customer's projects only.
		if got := projectListIDs(t, c.operator.do("GET", "/api/v1/projects?customer_id="+w.ana, "", 200)); !equalIDs(got, []string{second.ID}) {
			t.Errorf("projects of Ana = %v", got)
		}
		if sheet := decodeInto[partyBody](t, c.operator.do("GET", "/api/v1/parties/"+w.ana, "", 200)); sheet.Name != "Ana Gómez" {
			t.Errorf("the customer of the list is not the party of 003: %+v", sheet)
		}

		// Move: the operator moves the first project to the second open stage of the pipeline; the history has both events.
		stages := decodeInto[struct{ Items []stageBody }](t, c.operator.do("GET", "/api/v1/stages", "", 200)).Items
		moved := decodeInto[projectResultBody](t, c.operator.do("PUT", "/api/v1/projects/"+first.ID+"/stage",
			`{"expected_revision":1,"stage_id":"`+stages[1].ID+`"}`, 200)).Project
		if moved.Stage.Name != stages[1].Name || moved.Revision != 2 {
			t.Fatalf("moved = %+v", moved)
		}
		if history := decodeInto[struct{ Items []json.RawMessage }](t, c.admin.do("GET", "/api/v1/projects/"+first.ID+"/stage-history", "", 200)); len(history.Items) != 2 {
			t.Fatalf("stage history has %d events, want 2", len(history.Items))
		}
		if got := projectListIDs(t, c.operator.do("GET", "/api/v1/projects?stage_id="+stages[1].ID, "", 200)); !equalIDs(got, []string{first.ID}) {
			t.Errorf("projects in %s = %v", stages[1].Name, got)
		}

		// A note and a file of the operator; the note sent again is the same note.
		note := `{"request_id":"` + uuid.NewString() + `","body":"Medir el vano del frente"}`
		added := decodeInto[noteResultBody](t, c.operator.do("POST", "/api/v1/projects/"+first.ID+"/notes", note, 201))
		if again := decodeInto[noteResultBody](t, c.operator.do("POST", "/api/v1/projects/"+first.ID+"/notes", note, 201)); again.Note.ID != added.Note.ID ||
			again.ProjectRevision != added.ProjectRevision {
			t.Fatalf("the same note again = %+v, want %+v", again, added)
		}
		w.file = append(filefixture.PDF(), []byte("\n%"+c.id.String())...)
		body, ct := attachmentMultipart(t, uuid.NewString(), w.file)
		w.fileID = decodeInto[attachmentResultBody](t, c.operator.send("POST", "/api/v1/projects/"+first.ID+"/attachments", ct, body, 201)).Attachment.ID
		if got := c.operator.send("GET", "/api/v1/projects/"+first.ID+"/attachments/"+w.fileID+"/content", "", nil, 200); !bytes.Equal(got, w.file) {
			t.Fatal("the file read back is not the one uploaded")
		}

		// The financial routes are not installed: 409 for the administrator, 403 for the operator on what it may not see,
		// and the project is the same afterwards (no revision, no amount, no capability).
		before := c.admin.do("GET", "/api/v1/projects/"+first.ID, "", 200)
		for _, path := range []string{"/finance", "/receipts", "/adjustments", "/payment-schedule", "/payment-schedule/history"} {
			if code := problemCodeOf(t, c.admin.do("GET", "/api/v1/projects/"+first.ID+path, "", 409)); code != "invalid_state" {
				t.Errorf("GET %s: %s", path, code)
			}
		}
		c.admin.do("POST", "/api/v1/projects/"+first.ID+"/margin-query",
			`{"ars_reference":{"amount_cents":100000,"currency":"ARS"},"usd_reference":{"amount_cents":100,"currency":"USD"}}`, 409)
		c.operator.do("GET", "/api/v1/projects/"+first.ID+"/costs", "", 403)
		c.operator.do("POST", "/api/v1/projects/"+first.ID+"/margin-query", `{}`, 403)
		c.operator.do("POST", "/api/v1/projects/ongoing", `{}`, 403)
		if after := c.admin.do("GET", "/api/v1/projects/"+first.ID, "", 200); !bytes.Equal(before, after) {
			t.Fatalf("a financial route changed the project:\n%s\n%s", before, after)
		}
		assertNoInventedMoney(t, before)

		// Archive by the operator: out of the default list, read-only for new notes, its file and histories still readable;
		// the administrator restores it.
		revision := decodeInto[projectResultBody](t, before).Project.Revision
		archived := decodeInto[projectResultBody](t, c.operator.do("PUT", "/api/v1/projects/"+first.ID+"/archive", `{"expected_revision":`+strconv.FormatInt(revision, 10)+`}`, 200)).Project
		if archived.Number != "P-0001" || archived.Stage.Name != stages[1].Name || archived.Revision != revision+1 {
			t.Fatalf("archived = %+v", archived)
		}
		if got := projectListIDs(t, c.operator.do("GET", "/api/v1/projects", "", 200)); !equalIDs(got, []string{second.ID}) {
			t.Errorf("default list with an archived project = %v", got)
		}
		if got := projectListIDs(t, c.operator.do("GET", "/api/v1/projects?archived=only", "", 200)); !equalIDs(got, []string{first.ID}) {
			t.Errorf("archived list = %v", got)
		}
		c.operator.do("POST", "/api/v1/projects/"+first.ID+"/notes", `{"request_id":"`+uuid.NewString()+`","body":"Otra"}`, 409)
		c.operator.do("GET", "/api/v1/projects/"+first.ID+"/notes", "", 200)
		c.operator.send("GET", "/api/v1/projects/"+first.ID+"/attachments/"+w.fileID+"/content", "", nil, 200)
		c.admin.do("DELETE", "/api/v1/projects/"+first.ID+"/archive", `{"expected_revision":`+strconv.FormatInt(revision+1, 10)+`}`, 200)
		if got := projectListIDs(t, c.operator.do("GET", "/api/v1/projects", "", 200)); !equalIDs(got, []string{second.ID, first.ID}) { // by number, last first
			t.Errorf("default list after restoring = %v", got)
		}
	}

	// Zero crossings: each company reads, searches and touches only its own projects, customers and files.
	for _, pair := range [][2]companyThroughTheAPI{{a, b}, {b, a}} {
		own, other := pair[0], done[pair[1].id]
		for _, who := range []configurationClient{own.admin, own.operator} {
			who.do("GET", "/api/v1/projects/"+other.cerramiento, "", 404)
			who.do("PATCH", "/api/v1/projects/"+other.cerramiento, `{"expected_revision":1,"name":"Otra"}`, 404)
			who.do("GET", "/api/v1/projects/"+other.cerramiento+"/notes", "", 404)
			who.send("GET", "/api/v1/projects/"+other.cerramiento+"/attachments/"+other.fileID+"/content", "", nil, 404)
			who.send("GET", "/api/v1/projects/"+done[own.id].cerramiento+"/attachments/"+other.fileID+"/content", "", nil, 404)
			who.do("GET", "/api/v1/projects/"+other.cerramiento+"/finance", "", 404)
			if got := projectListIDs(t, who.do("GET", "/api/v1/projects?customer_id="+other.juan, "", 200)); len(got) != 0 {
				t.Errorf("a customer of the other company lists %v", got)
			}
			for _, query := range []string{"", "?q=perez", "?q=P-0001", "?archived=include"} {
				for _, id := range projectListIDs(t, who.do("GET", "/api/v1/projects"+query, "", 200)) {
					if id == other.cerramiento || id == other.porton {
						t.Errorf("%q lists a project of the other company", query)
					}
				}
			}
		}
	}
}

func equalIDs(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

var errCommitAnswerLost = errors.New("test: the answer of the commit was lost")

// lostCommitRunner lets the transactions after arm(skip) run normally until skip of them have passed, then commits the next one and
// reports an error, like a connection that drops while the answer of the COMMIT travels back: the command is done and the client
// does not know it.
type lostCommitRunner struct {
	db.TxRunner
	armed atomic.Bool
	skip  atomic.Int32
}

func (r *lostCommitRunner) arm(skip int32) { r.skip.Store(skip); r.armed.Store(true) }

func (r *lostCommitRunner) InTenantTx(ctx context.Context, id uuid.UUID, fn func(context.Context, db.Tx) error) error {
	if !r.armed.Load() || r.skip.Add(-1) >= 0 {
		return r.TxRunner.InTenantTx(ctx, id, fn)
	}
	r.armed.Store(false)
	if err := r.TxRunner.InTenantTx(ctx, id, fn); err != nil {
		return err
	}
	return errCommitAnswerLost
}

// T-004-B605 (004/DD-6, DD-11, FR-013, INV-2, INV-13): a command whose commit answer is lost is sent again by the client with the
// same request id, and that resend is the command already done: one project with one number, one note, one file, with the router
// and the contracts of production. The creation that comes after takes the next number, not a second one for the same request.
func TestProjectCommandsResentAfterALostCommitAnswerAreNotRepeated(t *testing.T) {
	lost := &lostCommitRunner{}
	var logs bytes.Buffer
	newClient := newProjectsLogAPI(t, slog.New(slog.NewJSONHandler(&logs, nil)), func(d *project.Deps) {
		lost.TxRunner = d.Runner
		d.Runner = lost
	})
	c := registerCompanyThroughTheAPI(t, newClient, db.NewTxRunner(pgtest.AppPool(t)), "Herrería Sur")
	customer := decodeInto[partyBody](t, c.operator.do("POST", "/api/v1/parties", `{"name":"Juan Pérez","phones":[{"number":"11 4567-8901"}],"roles":["customer"]}`, 201)).ID

	create := `{"request_id":"` + uuid.NewString() + `","name":"Cerramiento","customer_id":"` + customer + `","currency":"ARS"}`
	lost.arm(0)
	c.operator.do("POST", "/api/v1/projects", create, 500)
	if got := projectListIDs(t, c.operator.do("GET", "/api/v1/projects", "", 200)); len(got) != 1 {
		t.Fatalf("after the lost answer the list has %d projects: the creation must be done and unknown to the client", len(got))
	}
	made := decodeInto[projectResultBody](t, c.operator.do("POST", "/api/v1/projects", create, 201)).Project
	if made.Number != "P-0001" || made.Revision != 1 {
		t.Fatalf("the resent creation = %+v, want P-0001 at revision 1", made)
	}
	if next := decodeInto[projectResultBody](t, c.operator.do("POST", "/api/v1/projects",
		`{"request_id":"`+uuid.NewString()+`","name":"Otra","customer_id":"`+customer+`","currency":"ARS"}`, 201)).Project; next.Number != "P-0002" {
		t.Fatalf("the next creation is %s, want P-0002", next.Number)
	}
	if got := projectListIDs(t, c.operator.do("GET", "/api/v1/projects?q=cerramiento", "", 200)); len(got) != 1 {
		t.Fatalf("%d projects for one request, want 1", len(got))
	}

	note := `{"request_id":"` + uuid.NewString() + `","body":"Medir"}`
	lost.arm(1) // the route checks first that the project is the company's; the second transaction is the note
	c.operator.do("POST", "/api/v1/projects/"+made.ID+"/notes", note, 500)
	if got := decodeInto[struct{ Items []noteBody }](t, c.operator.do("GET", "/api/v1/projects/"+made.ID+"/notes", "", 200)).Items; len(got) != 1 {
		t.Fatalf("after the lost answer there are %d notes: the note must be done and unknown to the client", len(got))
	}
	resent := decodeInto[noteResultBody](t, c.operator.do("POST", "/api/v1/projects/"+made.ID+"/notes", note, 201))
	notes := decodeInto[struct{ Items []noteBody }](t, c.operator.do("GET", "/api/v1/projects/"+made.ID+"/notes", "", 200)).Items
	if len(notes) != 1 || notes[0].ID != resent.Note.ID || resent.ProjectRevision != 2 {
		t.Fatalf("notes after the resend = %+v (result %+v), want the one note at revision 2", notes, resent)
	}

	// The upload checks its own commit (ADR-036): the lost answer is resolved inside the request, and a resend is the same file.
	body, ct := attachmentMultipart(t, uuid.NewString(), filefixture.PDF())
	lost.arm(2) // the route checks the project, the upload checks the request before the store; the third is the reference
	first := decodeInto[attachmentResultBody](t, c.operator.send("POST", "/api/v1/projects/"+made.ID+"/attachments", ct, body, 201))
	again := decodeInto[attachmentResultBody](t, c.operator.send("POST", "/api/v1/projects/"+made.ID+"/attachments", ct, body, 201))
	files := decodeInto[struct{ Items []attachmentBody }](t, c.operator.do("GET", "/api/v1/projects/"+made.ID+"/attachments", "", 200)).Items
	if again.Attachment.ID != first.Attachment.ID || len(files) != 1 || first.ProjectRevision != 3 {
		t.Fatalf("files after the lost answer = %+v, first %+v, again %+v", files, first, again)
	}
	if !strings.Contains(logs.String(), `"event":"project_commit_uncertain","outcome":"committed","operation":"attachment_upload"`) {
		t.Fatalf("the upload did not go through its lost commit answer: %s", logs.String())
	}
}

// recordingLedger stands for an installed financial owner (007 and the links of 005) that would hold the books of the project: it
// says there is a balance and links, and records every call, so a test can see that a command did not reach the books.
type recordingLedger struct{ snapshots, checks, changes atomic.Int32 }

func (*recordingLedger) Available() bool { return true }

// CoveredLinkSources declares quotes and the ledger, the installed modules it stands for (ADR-048).
func (*recordingLedger) CoveredLinkSources() []project.LinkSource {
	return []project.LinkSource{project.LinkSourceQuotes, project.LinkSourceLedger}
}

func (l *recordingLedger) SnapshotInTx(context.Context, db.Tx, authz.Principal, uuid.UUID) (project.FinanceSnapshot, error) {
	l.snapshots.Add(1)
	return project.FinanceSnapshot{Balance: project.SignedMoney{AmountCents: 50_000, Currency: "ARS"}}, nil
}

func (l *recordingLedger) CheckIdentityChangeInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (project.IdentityChangeState, error) {
	l.checks.Add(1)
	return project.IdentityChangeState{HasCommittedLinks: true}, nil
}

func (l *recordingLedger) ChangeProjectCurrencyInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, project.CurrencyChangeInput) (project.CurrencyChangeResult, error) {
	l.changes.Add(1)
	return project.CurrencyChangeResult{}, nil
}

// T-004-B605 (004/US-7.1, US-7.3, FR-011, P-3, INV-3): through the router of production, archiving and restoring a project whose
// books (a substitute of 007 and 005) hold a balance and links neither reads nor writes those books: the archive is not decided by
// money and changes none.
func TestProjectArchiveLeavesTheBooksAlone(t *testing.T) {
	ledger := &recordingLedger{}
	newClient := newProjectsLogAPI(t, slog.New(slog.NewTextHandler(io.Discard, nil)), func(d *project.Deps) { d.Finance, d.Links = ledger, ledger })
	c := registerCompanyThroughTheAPI(t, newClient, db.NewTxRunner(pgtest.AppPool(t)), "Herrería Sur")
	customer := decodeInto[partyBody](t, c.operator.do("POST", "/api/v1/parties", `{"name":"Juan Pérez","phones":[{"number":"11 4567-8901"}],"roles":["customer"]}`, 201)).ID
	made := decodeInto[projectResultBody](t, c.operator.do("POST", "/api/v1/projects",
		`{"request_id":"`+uuid.NewString()+`","name":"Cerramiento","customer_id":"`+customer+`","currency":"ARS"}`, 201)).Project
	stages := decodeInto[struct{ Items []stageBody }](t, c.operator.do("GET", "/api/v1/stages", "", 200)).Items
	won := ""
	for _, s := range stages {
		if s.Type == "won" {
			won = s.ID
		}
	}
	// Closing with a balance in the books warns and does not block (US-1.6); it is the one read of the books in this test.
	closed := decodeInto[projectResultBody](t, c.operator.do("PUT", "/api/v1/projects/"+made.ID+"/stage", `{"expected_revision":1,"stage_id":"`+won+`"}`, 200))
	if !closed.Project.Closed || len(closed.Warnings) != 1 || closed.Warnings[0] != "pending_balance" || ledger.snapshots.Load() == 0 {
		t.Fatalf("closing with a balance = %+v, %d reads of the books", closed, ledger.snapshots.Load())
	}
	ledger.snapshots.Store(0)
	c.operator.do("PUT", "/api/v1/projects/"+made.ID+"/archive", `{"expected_revision":2}`, 200)
	c.admin.do("DELETE", "/api/v1/projects/"+made.ID+"/archive", `{"expected_revision":3}`, 200)
	if n, k, m := ledger.snapshots.Load(), ledger.checks.Load(), ledger.changes.Load(); n != 0 || k != 0 || m != 0 {
		t.Fatalf("archive and restore reached the books: %d snapshots, %d checks, %d changes", n, k, m)
	}
}
