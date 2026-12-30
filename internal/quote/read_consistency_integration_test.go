//go:build integration

package quote_test

import (
	"context"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// betweenReadsRunner runs hook once, after the service read the rows of the quotes and before it reads their lines.
type betweenReadsRunner struct {
	db.TxRunner
	hook func()
}

func (r *betweenReadsRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		return fn(ctx, &betweenReadsTx{Tx: tx, runner: r})
	})
}

type betweenReadsTx struct {
	db.Tx
	runner *betweenReadsRunner
}

func (tx *betweenReadsTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if hook := tx.runner.hook; hook != nil && strings.Contains(sql, "FROM app.quote_items") {
		tx.runner.hook = nil
		hook()
	}
	return tx.Tx.Query(ctx, sql, args...)
}

// T-005-B203 (005/BR-02, FR-012): a replacement confirmed in the middle of a read never gives the header and totals of one
// revision with the lines of another.
func TestReadsNeverMixTwoRevisions(t *testing.T) {
	for _, name := range []string{"get", "list"} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			projectID, draft := e.draftWithLines()
			runner := &betweenReadsRunner{TxRunner: e.deps.Runner}
			reader := e.with(func(d *quote.Deps) { d.Runner = runner })
			var written quote.Quote
			runner.hook = func() {
				in := replacement(draft)
				in.Items = in.Items[:1]
				written = e.replace(draft.ID, in).Quote
			}
			var got quote.Quote
			if name == "get" {
				got = reader.get(draft.ID)
			} else {
				page, err := reader.svc.List(context.Background(), e.co.Operator, projectID, quote.ListFilter{})
				if err != nil || len(page.Items) != 1 {
					t.Fatalf("List = %+v, %v", page, err)
				}
				got = page.Items[0]
			}
			if written.Revision == 0 {
				t.Fatal("the replacement did not run in the middle of the read")
			}
			if got.Revision != written.Revision || got.Totals != written.Totals || len(got.Items) != len(written.Items) {
				t.Fatalf("read revision %d, totals %+v, %d lines; want revision %d, %+v, %d",
					got.Revision, got.Totals, len(got.Items), written.Revision, written.Totals, len(written.Items))
			}
		})
	}
}

// T-005-B204 (005/ui.md §9, FR-017): the draft of an archived project says it cannot be edited, in the sheet and in the list.
func TestDraftOfAnArchivedProjectCannotBeEdited(t *testing.T) {
	e := newEnv(t)
	projectID, draft := e.draftWithLines()
	if !draft.Capabilities.Edit {
		t.Fatal("a draft of an active project must be editable")
	}
	e.archive(projectID)
	if e.get(draft.ID).Capabilities.Edit {
		t.Error("sheet: edit is on for an archived project")
	}
	page, err := e.svc.List(context.Background(), e.co.Operator, projectID, quote.ListFilter{})
	if err != nil || len(page.Items) != 1 || page.Items[0].Capabilities.Edit {
		t.Errorf("list: %+v, %v; want the draft with edit off", page, err)
	}
}
