//go:build integration

package project_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// addNote adds a note as the administrator.
func (e *env) addNote(projectID uuid.UUID, body string) (project.NoteResult, error) {
	e.t.Helper()
	return e.svc.AddNote(context.Background(), e.co.Admin, projectID, project.NewNote{RequestID: uuid.New(), Body: body}, e.meta)
}

func (e *env) mustAddNote(projectID uuid.UUID, body string) project.NoteResult {
	e.t.Helper()
	got, err := e.addNote(projectID, body)
	if err != nil {
		e.t.Fatalf("AddNote: %v", err)
	}
	return got
}

func (e *env) revisionOf(id uuid.UUID) int64 {
	e.t.Helper()
	got, err := e.svc.Get(context.Background(), e.co.Admin, id)
	if err != nil {
		e.t.Fatal(err)
	}
	return got.Revision
}

// auditRows counts the audit rows of the company whose text, all of it, contains the needle: a canary of a body cannot hide in
// any column.
func (e *env) auditRowsWith(needle string) int {
	e.t.Helper()
	var n int
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log a WHERE a::text LIKE '%' || $1 || '%'`, needle).Scan(&n)
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return n
}

// T-004-B301 (004/US-6.1, FR-006, INV-5, INV-6, INV-15): a note is saved with its author and its UTC instant, moves the revision
// and the update instant of the project by one, is audited once with ids only and never with its text, and a long one is kept whole.
func TestAddNoteRecordsAuthorRevisionAndAuditWithoutTheText(t *testing.T) {
	e := newEnv(t)
	e.exec(`UPDATE app.users SET name = 'Beto Operador' WHERE id = $1`, e.co.Operator.UserID)
	p, _ := e.base("Casa")
	e.advance()
	const canary = "nota-canario-b301-medir-el-vano"
	got, err := e.svc.AddNote(context.Background(), e.co.Operator, p.ID, project.NewNote{RequestID: uuid.New(), Body: "  " + canary + "  "}, e.meta)
	if err != nil {
		t.Fatalf("AddNote: %v", err)
	}
	if got.ProjectRevision != 2 || got.Note.Body != canary || got.Note.ID == uuid.Nil || got.Note.Author.ID != e.co.Operator.UserID ||
		got.Note.Author.Name != "Beto Operador" || !got.Note.CreatedAt.Equal(e.clk.Now()) || got.Note.CreatedAt.Location().String() != "UTC" {
		t.Fatalf("result = %+v", got)
	}
	after, err := e.svc.Get(context.Background(), e.co.Admin, p.ID)
	if err != nil || after.Revision != 2 || !after.UpdatedAt.Equal(got.Note.CreatedAt) || !after.UpdatedAt.After(p.UpdatedAt) {
		t.Fatalf("project after the note = revision %d updated %s (created %s), %v", after.Revision, after.UpdatedAt, got.Note.CreatedAt, err)
	}
	long := strings.Repeat("ñ", 2000)
	e.advance()
	if res := e.mustAddNote(p.ID, long); res.ProjectRevision != 3 || res.Note.Body != long {
		t.Fatalf("a note of 2000 characters: revision %d, %d characters", res.ProjectRevision, len([]rune(res.Note.Body)))
	}
	actions := e.auditActions()
	if countOf(actions, "project.note_added") != 2 || countOf(actions, "project.created") != 1 {
		t.Fatalf("audit actions = %v", actions)
	}
	var data, targetType string
	var target uuid.UUID
	err = testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT data::text, target_type, target_id FROM app.audit_log WHERE action = 'project.note_added' ORDER BY occurred_at, id LIMIT 1`).
			Scan(&data, &targetType, &target)
	})
	if err != nil || targetType != "note" || target != got.Note.ID || data != `{"project_id": "`+p.ID.String()+`"}` {
		t.Fatalf("audit of the note: target %s %s data %s, %v", targetType, target, data, err)
	}
	if n := e.auditRowsWith(canary) + e.auditRowsWith("ñññññ"); n != 0 {
		t.Fatalf("the text of a note reached the audit log (%d rows)", n)
	}
}

// T-004-B301 (004/US-6.1, FR-006, FR-014): an empty note, one of blanks and one past 2.000 characters are 422 with their code and
// write nothing; markup is kept as text, not interpreted.
func TestAddNoteValidatesAndKeepsMarkupAsText(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	for body, code := range map[string]string{"": "required", " \n\t ": "required", strings.Repeat("a", 2001): "too_long", "a\x00b": "invalid_value"} {
		_, err := e.addNote(p.ID, body)
		var fields project.FieldErrors
		if !errors.As(err, &fields) || fields["body"] != code {
			t.Errorf("AddNote(%d characters) = %v, want body/%s", len(body), err, code)
		}
	}
	_, err := e.svc.AddNote(context.Background(), e.co.Admin, p.ID, project.NewNote{Body: "x"}, e.meta)
	var fields project.FieldErrors
	if !errors.As(err, &fields) || fields["request_id"] != "required" {
		t.Errorf("AddNote without a request id = %v, want request_id/required", err)
	}
	if e.count("project_notes") != 0 || e.revisionOf(p.ID) != 1 || countOf(e.auditActions(), "project.note_added") != 0 {
		t.Fatalf("a refused note wrote something: %d notes, revision %d", e.count("project_notes"), e.revisionOf(p.ID))
	}
	const markup = `<script>alert("x")</script> <img src=x onerror=alert(1)> &amp; "comillas" 'simples'`
	e.mustAddNote(p.ID, markup)
	page, err := e.svc.Notes(context.Background(), e.co.Operator, p.ID, project.Paging{Limit: 20})
	if err != nil || len(page.Items) != 1 || page.Items[0].Body != markup {
		t.Fatalf("the markup was not kept verbatim: %+v, %v", page, err)
	}
}

// T-004-B301 (004/DD-6, FR-013, INV-6): the same request again is the same note and the same answer, with no new audit and no
// new revision, even after the project was archived or other notes moved its revision; the request id of another body, another
// author or another project is a conflict that writes nothing.
func TestAddNoteReplayAndRequestConflicts(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	p, _ := e.base("Casa")
	other, _ := e.base("Otra")
	in := project.NewNote{RequestID: uuid.New(), Body: "Medir el vano"}
	first, err := e.svc.AddNote(ctx, e.co.Admin, p.ID, in, e.meta)
	if err != nil {
		t.Fatal(err)
	}
	e.advance()
	e.mustAddNote(p.ID, "Otra nota")
	e.exec(`UPDATE app.projects SET archived_at = now() WHERE id = $1`, p.ID)
	notes, revision, audits := e.count("project_notes"), e.revisionOf(p.ID), countOf(e.auditActions(), "project.note_added")
	again, err := e.svc.AddNote(ctx, e.co.Admin, p.ID, project.NewNote{RequestID: in.RequestID, Body: "  Medir el vano "}, e.meta)
	if err != nil || again.Note != first.Note {
		t.Fatalf("replay = %+v, %v; want the note %+v", again, err, first.Note)
	}
	if again.ProjectRevision != revision {
		t.Fatalf("the replay answers revision %d, the project is at %d", again.ProjectRevision, revision)
	}
	if e.count("project_notes") != notes || e.revisionOf(p.ID) != revision || countOf(e.auditActions(), "project.note_added") != audits {
		t.Fatal("a replay wrote something")
	}
	for name, attempt := range map[string]func() error{
		"another body": func() error {
			_, err := e.svc.AddNote(ctx, e.co.Admin, p.ID, project.NewNote{RequestID: in.RequestID, Body: "Otro texto"}, e.meta)
			return err
		},
		"another author": func() error {
			_, err := e.svc.AddNote(ctx, e.co.Operator, p.ID, in, e.meta)
			return err
		},
		"another project": func() error {
			_, err := e.svc.AddNote(ctx, e.co.Admin, other.ID, in, e.meta)
			return err
		},
	} {
		if err := attempt(); !errors.Is(err, project.ErrRequestConflict) {
			t.Errorf("%s: %v, want ErrRequestConflict", name, err)
		}
	}
	if e.count("project_notes") != notes || e.revisionOf(other.ID) != 1 {
		t.Fatal("a conflict wrote something")
	}
	if _, err := e.svc.AddNote(ctx, e.co.Admin, uuid.New(), in, e.meta); !errors.Is(err, project.ErrNotFound) {
		t.Fatalf("a project that does not exist with a taken request id: %v, want ErrNotFound", err)
	}
	// The request id of another company is not taken here.
	foreign := e.sibling()
	fp, _ := foreign.base("Ajena")
	if _, err := foreign.svc.AddNote(ctx, foreign.co.Admin, fp.ID, in, foreign.meta); err != nil {
		t.Fatalf("the same request id in another company: %v", err)
	}
}

// T-004-B301 (004/US-6.1, P-5, FR-012): a closed project takes notes, an archived one refuses them (the log stays readable), a
// project of another company or that does not exist is not found, and both roles may write.
func TestAddNoteByProjectStateAndCompany(t *testing.T) {
	e := newEnv(t)
	other := e.sibling()
	ctx := context.Background()
	closed, _ := e.base("Cerrada")
	e.mustMove(closed.ID, 1, e.stageID("Finalizado"))
	if res, err := e.addNote(closed.ID, "Entregada"); err != nil || res.ProjectRevision != 3 {
		t.Fatalf("note on a closed project: %+v, %v", res, err)
	}
	archived, _ := e.base("Archivada")
	e.mustAddNote(archived.ID, "Antes de archivar")
	e.exec(`UPDATE app.projects SET archived_at = now() WHERE id = $1`, archived.ID)
	notes, revision, audits := e.count("project_notes"), e.revisionOf(archived.ID), len(e.auditActions())
	if _, err := e.addNote(archived.ID, "Después"); !errors.Is(err, project.ErrInvalidState) {
		t.Fatalf("note on an archived project: %v, want ErrInvalidState", err)
	}
	if e.count("project_notes") != notes || e.revisionOf(archived.ID) != revision || len(e.auditActions()) != audits {
		t.Fatal("a refused note wrote something")
	}
	if page, err := e.svc.Notes(ctx, e.co.Operator, archived.ID, project.Paging{Limit: 20}); err != nil || len(page.Items) != 1 {
		t.Fatalf("the log of an archived project: %+v, %v", page, err)
	}
	foreign, _ := other.base("Ajena")
	for _, id := range []uuid.UUID{foreign.ID, uuid.New()} {
		if _, err := e.addNote(id, "x"); !errors.Is(err, project.ErrNotFound) {
			t.Errorf("AddNote on %s: %v, want ErrNotFound", id, err)
		}
		if _, err := e.svc.Notes(ctx, e.co.Admin, id, project.Paging{Limit: 20}); !errors.Is(err, project.ErrNotFound) {
			t.Errorf("Notes of %s: %v, want ErrNotFound", id, err)
		}
	}
	if other.count("project_notes") != 0 || other.revisionOf(foreign.ID) != 1 {
		t.Fatal("the other company was written")
	}
	if _, err := e.svc.AddNote(ctx, e.co.Operator, closed.ID, project.NewNote{RequestID: uuid.New(), Body: "El operador también"}, e.meta); err != nil {
		t.Fatalf("operator: %v", err)
	}
}

// T-004-B301 (004/INV-6, INV-7): two notes at once are both saved, the revision moves by one for each and never repeats, and the
// same request sent many times at once is one note; a request id used at once on two projects keeps one of them.
func TestAddNoteConcurrency(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	p, _ := e.base("Casa")
	const writers = 8
	revisions := make([]int64, writers)
	var wg sync.WaitGroup
	for i := range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := e.addNote(p.ID, "Nota "+string(rune('A'+i)))
			if err != nil {
				t.Errorf("writer %d: %v", i, err)
				return
			}
			revisions[i] = res.ProjectRevision
		}()
	}
	wg.Wait()
	slices.Sort(revisions)
	for i, r := range revisions {
		if r != int64(i+2) {
			t.Fatalf("revisions = %v, want 2..%d once each", revisions, writers+1)
		}
	}
	if e.count("project_notes") != writers || e.revisionOf(p.ID) != writers+1 || countOf(e.auditActions(), "project.note_added") != writers {
		t.Fatalf("%d notes, revision %d, %d audits", e.count("project_notes"), e.revisionOf(p.ID), countOf(e.auditActions(), "project.note_added"))
	}
	page, err := e.svc.Notes(ctx, e.co.Admin, p.ID, project.Paging{Limit: 100})
	if err != nil || len(page.Items) != writers {
		t.Fatalf("log = %+v, %v", page, err)
	}

	same := project.NewNote{RequestID: uuid.New(), Body: "Una sola vez"}
	ids := make([]uuid.UUID, writers)
	for i := range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := e.svc.AddNote(ctx, e.co.Admin, p.ID, same, e.meta)
			if err != nil {
				t.Errorf("replayer %d: %v", i, err)
				return
			}
			ids[i] = res.Note.ID
		}()
	}
	wg.Wait()
	for _, id := range ids {
		if id != ids[0] || id == uuid.Nil {
			t.Fatalf("ids = %v, want one note", ids)
		}
	}
	if e.count("project_notes") != writers+1 || e.revisionOf(p.ID) != writers+2 {
		t.Fatalf("the same request wrote %d notes (revision %d), want one more than %d", e.count("project_notes"), e.revisionOf(p.ID), writers)
	}

	q, _ := e.base("Otra")
	race := project.NewNote{RequestID: uuid.New(), Body: "En dos proyectos"}
	results := make([]error, 2)
	for i, id := range []uuid.UUID{p.ID, q.ID} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, results[i] = e.svc.AddNote(ctx, e.co.Admin, id, race, e.meta)
		}()
	}
	wg.Wait()
	wins, conflicts := 0, 0
	for _, err := range results {
		switch {
		case err == nil:
			wins++
		case errors.Is(err, project.ErrRequestConflict):
			conflicts++
		default:
			t.Errorf("unexpected error: %v", err)
		}
	}
	if wins != 1 || conflicts != 1 {
		t.Fatalf("a request id on two projects: %d won, %d conflicted; want 1 and 1", wins, conflicts)
	}
}

// T-004-B301 (004/INV-6): the note, the revision and the audit are one transaction: if the audit fails nothing is kept.
func TestAddNoteIsAtomicWithItsAudit(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	broken := newEnvOn(e, failingAudit{})
	if _, err := broken.addNote(p.ID, "No debe quedar"); err == nil {
		t.Fatal("AddNote succeeded with the audit down")
	}
	if e.count("project_notes") != 0 || e.revisionOf(p.ID) != 1 {
		t.Fatalf("a failed note left %d notes and revision %d", e.count("project_notes"), e.revisionOf(p.ID))
	}
	if _, err := e.addNote(p.ID, "Ahora sí"); err != nil {
		t.Fatalf("the retry: %v", err)
	}
}

// T-004-B301 (004/US-6.1, FR-006, P-5): the log is newest first with a stable order for notes of the same instant, paginates with
// has_more, and shows the author of each note by name, deactivated ones and users with no name included, in one query for the
// page and one for the notes. The initial stage history stays readable with its author.
func TestNotesPageOrderAndHistoricAuthors(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.exec(`UPDATE app.users SET name = 'Ana Admin' WHERE id = $1`, e.co.Admin.UserID)
	e.exec(`UPDATE app.users SET name = 'Beto Operador' WHERE id = $1`, e.co.Operator.UserID)
	p, _ := e.base("Casa")
	var want []string
	for i, body := range []string{"Primera", "Segunda", "Tercera", "Cuarta"} {
		e.advance()
		who := e.co.Admin
		if i%2 == 1 {
			who = e.co.Operator
		}
		if _, err := e.svc.AddNote(ctx, who, p.ID, project.NewNote{RequestID: uuid.New(), Body: body}, e.meta); err != nil {
			t.Fatal(err)
		}
		want = append([]string{body}, want...)
	}
	e.exec(`UPDATE app.users SET status = 'disabled' WHERE id = $1`, e.co.Operator.UserID)
	counter := newStatementCounter(testRunner(t), "users", "project_notes")
	counted := e.withDeps(func(d *project.Deps) { d.Runner = counter })
	page, err := counted.svc.Notes(ctx, e.co.Admin, p.ID, project.Paging{Limit: 20})
	if err != nil || page.HasMore || len(page.Items) != 4 {
		t.Fatalf("page = %+v, %v", page, err)
	}
	wantAuthor := []string{"Beto Operador", "Ana Admin", "Beto Operador", "Ana Admin"}
	for i, it := range page.Items {
		if it.Body != want[i] || it.Author.Name != wantAuthor[i] || it.ID == uuid.Nil || it.CreatedAt.IsZero() || it.CreatedAt.Location().String() != "UTC" {
			t.Errorf("item %d = %+v, want %s by %s", i, it, want[i], wantAuthor[i])
		}
	}
	if counter.count("users") != 1 || counter.count("project_notes") != 1 {
		t.Fatalf("%d reads of users and %d of notes for a page of %d: want one each", counter.count("users"), counter.count("project_notes"), len(page.Items))
	}
	e.exec(`UPDATE app.users SET name = NULL WHERE id = $1`, e.co.Operator.UserID)
	if page, err := e.svc.Notes(ctx, e.co.Operator, p.ID, project.Paging{Limit: 1}); err != nil || page.Items[0].Author.Name != "-" {
		t.Fatalf("a user with no name: %+v, %v, want %q", page, err, "-")
	}
	first, err := e.svc.Notes(ctx, e.co.Admin, p.ID, project.Paging{Limit: 3})
	if err != nil || !first.HasMore || len(first.Items) != 3 || first.Items[0].Body != "Cuarta" {
		t.Fatalf("first page = %+v, %v", first, err)
	}
	last, err := e.svc.Notes(ctx, e.co.Admin, p.ID, project.Paging{Limit: 3, Offset: 3})
	if err != nil || last.HasMore || len(last.Items) != 1 || last.Items[0].Body != "Primera" {
		t.Fatalf("last page = %+v, %v", last, err)
	}
	if empty, err := e.svc.Notes(ctx, e.co.Admin, p.ID, project.Paging{Limit: 20, Offset: 50}); err != nil || empty.HasMore || empty.Items == nil || len(empty.Items) != 0 {
		t.Fatalf("beyond the end = %+v, %v", empty, err)
	}
	if stages, err := e.svc.StageHistory(ctx, e.co.Operator, p.ID, project.Paging{Limit: 20}); err != nil || len(stages.Items) != 1 || stages.Items[0].From != nil || stages.Items[0].Author.Name != "Ana Admin" {
		t.Fatalf("the initial history with its author: %+v, %v", stages, err)
	}
}

// T-004-B301 (004/INV-5): notes written in the same instant come back in the order of their ids, newest id first, on every page.
func TestNotesWithTheSameInstantHaveAStableOrder(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	p, _ := e.base("Casa")
	for i := range 6 {
		e.mustAddNote(p.ID, "Nota "+string(rune('A'+i))) // the test clock does not move between them
	}
	var ids []uuid.UUID
	err := testRunner(t).InTenantTx(ctx, e.co.ID, func(ctx context.Context, tx db.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id FROM app.project_notes WHERE project_id = $1 ORDER BY created_at DESC, id DESC`, p.ID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id uuid.UUID
			if err := rows.Scan(&id); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		return rows.Err()
	})
	if err != nil || len(ids) != 6 {
		t.Fatalf("ids = %v, %v", ids, err)
	}
	var got []uuid.UUID
	for offset := 0; offset < 6; offset += 2 {
		page, err := e.svc.Notes(ctx, e.co.Admin, p.ID, project.Paging{Limit: 2, Offset: offset})
		if err != nil {
			t.Fatal(err)
		}
		for _, it := range page.Items {
			got = append(got, it.ID)
		}
	}
	if !slices.Equal(got, ids) {
		t.Fatalf("pages = %v, want %v", got, ids)
	}
}

// hookRunner runs a function once, just before the first statement that reads the notes of a transaction, from another
// connection: it forces the interleaving in which a command commits between two reads of another.
type hookRunner struct {
	db.TxRunner
	once sync.Once
	hook func()
}

func (r *hookRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error { return fn(ctx, hookTx{tx, r}) })
}

type hookTx struct {
	db.Tx
	r *hookRunner
}

func (t hookTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if strings.Contains(sql, "app.project_notes") {
		t.r.once.Do(t.r.hook)
	}
	return t.Tx.QueryRow(ctx, sql, args...)
}

// T-004-B301 (004/DD-6, INV-6): a replay that starts while the original is still in flight answers the revision the project has
// once the original committed, never the one it read before.
func TestAddNoteReplayAnswersTheCurrentRevisionWhenTheOriginalCommitsInBetween(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	in := project.NewNote{RequestID: uuid.New(), Body: "En vuelo"}
	racing := &hookRunner{TxRunner: testRunner(t)}
	racing.hook = func() {
		if _, err := e.svc.AddNote(context.Background(), e.co.Admin, p.ID, in, e.meta); err != nil {
			t.Errorf("original: %v", err)
		}
	}
	replayer := e.withDeps(func(d *project.Deps) { d.Runner = racing })
	got, err := replayer.svc.AddNote(context.Background(), e.co.Admin, p.ID, in, e.meta)
	if err != nil || got.ProjectRevision != 2 {
		t.Fatalf("replay = %+v, %v; want revision 2", got, err)
	}
	if e.count("project_notes") != 1 || e.revisionOf(p.ID) != 2 {
		t.Fatalf("%d notes, revision %d", e.count("project_notes"), e.revisionOf(p.ID))
	}
}
