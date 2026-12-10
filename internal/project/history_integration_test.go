//go:build integration

package project_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// statementCounter wraps the transactions of a runner and counts the statements that mention a table, so a test can prove a
// history reads its authors in one query and not one per row.
type statementCounter struct {
	db.TxRunner
	mu     sync.Mutex
	counts map[string]int
	tables []string
}

func newStatementCounter(inner db.TxRunner, tables ...string) *statementCounter {
	return &statementCounter{TxRunner: inner, counts: map[string]int{}, tables: tables}
}

func (c *statementCounter) note(sql string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, table := range c.tables {
		if strings.Contains(sql, "app."+table) {
			c.counts[table]++
		}
	}
}

func (c *statementCounter) count(table string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.counts[table]
}

func (c *statementCounter) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return c.TxRunner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error { return fn(ctx, countingTx{tx, c}) })
}

type countingTx struct {
	db.Tx
	c *statementCounter
}

func (t countingTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	t.c.note(sql)
	return t.Tx.Query(ctx, sql, args...)
}

func (t countingTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	t.c.note(sql)
	return t.Tx.QueryRow(ctx, sql, args...)
}

// T-004-B201 (US-1.3, FR-002, INV-5): the stage history is newest first, has the creation event, paginates with has_more and
// resolves the authors of the page, deactivated ones included, with their name and nothing else.
func TestStageHistoryOrderAuthorsAndPages(t *testing.T) {
	e := newEnv(t)
	e.exec(`UPDATE app.users SET name = 'Ana Admin' WHERE id = $1`, e.co.Admin.UserID)
	e.exec(`UPDATE app.users SET name = 'Beto Operador' WHERE id = $1`, e.co.Operator.UserID)
	p, _ := e.base("Casa")
	names := []string{"Aprobado", "En curso", "Finalizado"}
	for i, name := range names {
		e.advance()
		who := e.co.Admin
		if i%2 == 1 {
			who = e.co.Operator
		}
		if _, err := e.svc.MoveStage(context.Background(), who, p.ID, int64(i+1), e.stageID(name), e.meta); err != nil {
			t.Fatal(err)
		}
	}
	e.exec(`UPDATE app.users SET status = 'disabled' WHERE id = $1`, e.co.Operator.UserID)
	counter := newStatementCounter(testRunner(t), "users", "project_stage_changes")
	counted := e.withDeps(func(d *project.Deps) { d.Runner = counter })
	page, err := counted.svc.StageHistory(context.Background(), e.co.Operator, p.ID, project.Paging{Limit: 20})
	if err != nil || page.HasMore || len(page.Items) != 4 {
		t.Fatalf("page = %+v, %v", page, err)
	}
	wantTo := []string{"Finalizado", "En curso", "Aprobado", "Presupuesto"}
	wantAuthor := []string{"Ana Admin", "Beto Operador", "Ana Admin", "Ana Admin"}
	for i, it := range page.Items {
		if it.To.Name != wantTo[i] || it.Author.Name != wantAuthor[i] || it.ID == uuid.Nil || it.CreatedAt.IsZero() {
			t.Errorf("item %d = %+v, want to=%s author=%s", i, it, wantTo[i], wantAuthor[i])
		}
	}
	if page.Items[3].From != nil || page.Items[0].From == nil || page.Items[0].From.Name != "En curso" || page.Items[0].From.Type != "open" || page.Items[0].To.Type != "won" {
		t.Fatalf("snapshots = %+v ... %+v", page.Items[0], page.Items[3])
	}
	if counter.count("users") != 1 || counter.count("project_stage_changes") != 1 {
		t.Fatalf("%d reads of users and %d of the history for a page of %d: want one each", counter.count("users"), counter.count("project_stage_changes"), len(page.Items))
	}
	first, err := e.svc.StageHistory(context.Background(), e.co.Admin, p.ID, project.Paging{Limit: 3})
	if err != nil || !first.HasMore || len(first.Items) != 3 || first.Items[0].To.Name != "Finalizado" {
		t.Fatalf("first page = %+v, %v", first, err)
	}
	last, err := e.svc.StageHistory(context.Background(), e.co.Admin, p.ID, project.Paging{Limit: 3, Offset: 3})
	if err != nil || last.HasMore || len(last.Items) != 1 || last.Items[0].From != nil {
		t.Fatalf("last page = %+v, %v", last, err)
	}
	empty, err := e.svc.StageHistory(context.Background(), e.co.Admin, p.ID, project.Paging{Limit: 20, Offset: 50})
	if err != nil || empty.HasMore || empty.Items == nil || len(empty.Items) != 0 {
		t.Fatalf("beyond the end = %+v, %v", empty, err)
	}
}

// T-004-B201 (INV-1, SC-003): the histories of a project of another company, or of one that does not exist, are not found, for
// both roles; archived projects are read.
func TestHistoriesAreScopedToTheCompany(t *testing.T) {
	e := newEnv(t)
	other := e.sibling()
	mine, _ := e.base("Mía")
	theirs, _ := other.base("Ajena")
	archived, _ := e.base("Archivada")
	e.exec(`UPDATE app.projects SET archived_at = now() WHERE id = $1`, archived.ID)
	ctx := context.Background()
	for _, who := range []string{"admin", "operator"} {
		principal := e.co.Admin
		if who == "operator" {
			principal = e.co.Operator
		}
		for _, id := range []uuid.UUID{theirs.ID, uuid.New()} {
			if _, err := e.svc.StageHistory(ctx, principal, id, project.Paging{Limit: 20}); !errors.Is(err, project.ErrNotFound) {
				t.Errorf("%s StageHistory of %s: %v, want ErrNotFound", who, id, err)
			}
			if _, err := e.svc.CurrencyHistory(ctx, principal, id, project.Paging{Limit: 20}); !errors.Is(err, project.ErrNotFound) {
				t.Errorf("%s CurrencyHistory of %s: %v, want ErrNotFound", who, id, err)
			}
		}
		if page, err := e.svc.StageHistory(ctx, principal, mine.ID, project.Paging{Limit: 20}); err != nil || len(page.Items) != 1 {
			t.Errorf("%s StageHistory of own project: %+v, %v", who, page, err)
		}
		if page, err := e.svc.StageHistory(ctx, principal, archived.ID, project.Paging{Limit: 20}); err != nil || len(page.Items) != 1 {
			t.Errorf("%s StageHistory of an archived project: %+v, %v", who, page, err)
		}
		if page, err := e.svc.CurrencyHistory(ctx, principal, archived.ID, project.Paging{Limit: 20}); err != nil || len(page.Items) != 0 || page.Items == nil {
			t.Errorf("%s CurrencyHistory of an archived project: %+v, %v, want an empty page", who, page, err)
		}
	}
}

// T-004-B201/B202 (FR-016): the currency history is newest first, paginated, has the author by name and keeps the reason.
func TestCurrencyHistoryPagesAndKeepsTheAuthor(t *testing.T) {
	e := newEnv(t)
	e.exec(`UPDATE app.users SET name = 'Ana Admin' WHERE id = $1`, e.co.Admin.UserID)
	p, _ := e.base("Casa")
	currency, revision := "ARS", int64(1)
	for _, reason := range []string{"Primero", "Segundo", "Tercero"} {
		e.advance()
		next := map[string]string{"ARS": "USD", "USD": "ARS"}[currency]
		e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: revision, Currency: &next, CurrencyChangeReason: ptr(reason)})
		currency, revision = next, revision+1
	}
	counter := newStatementCounter(testRunner(t), "users", "project_currency_changes")
	counted := e.withDeps(func(d *project.Deps) { d.Runner = counter })
	page, err := counted.svc.CurrencyHistory(context.Background(), e.co.Operator, p.ID, project.Paging{Limit: 2})
	if err != nil || !page.HasMore || len(page.Items) != 2 || page.Items[0].Reason != "Tercero" || page.Items[1].Reason != "Segundo" {
		t.Fatalf("page = %+v, %v", page, err)
	}
	if page.Items[0].Author.Name != "Ana Admin" || page.Items[0].ProjectRevision != 4 || page.Items[0].From != "ARS" || page.Items[0].To != "USD" {
		t.Fatalf("item = %+v", page.Items[0])
	}
	if counter.count("users") != 1 || counter.count("project_currency_changes") != 1 {
		t.Fatalf("%d reads of users and %d of the history: want one each", counter.count("users"), counter.count("project_currency_changes"))
	}
	rest, err := e.svc.CurrencyHistory(context.Background(), e.co.Admin, p.ID, project.Paging{Limit: 2, Offset: 2})
	if err != nil || rest.HasMore || len(rest.Items) != 1 || rest.Items[0].Reason != "Primero" {
		t.Fatalf("rest = %+v, %v", rest, err)
	}
}
