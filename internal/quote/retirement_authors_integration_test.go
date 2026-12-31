//go:build integration

package quote_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// rename changes the name of a user of the company, as its own module will.
func (e *env) rename(userID uuid.UUID, name string) {
	e.t.Helper()
	e.exec(`UPDATE app.users SET name = $2 WHERE id = $1`, userID, name)
}

// recordingAuthors keeps the ids of every batch the service asks for.
type recordingAuthors struct {
	quote.Authors
	batches [][]uuid.UUID
}

func (r *recordingAuthors) AuthorNamesInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	r.batches = append(r.batches, slices.Clone(ids))
	return r.Authors.AuthorNamesInTx(ctx, tx, tenantID, ids)
}

// failingAuthors answers what it holds instead of reading: an error of the provider or an answer that is not whole.
type failingAuthors struct {
	names map[uuid.UUID]string
	err   error
}

func (f failingAuthors) AuthorNamesInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) (map[uuid.UUID]string, error) {
	return f.names, f.err
}

func withAuthors(a quote.Authors) func(*quote.Deps) { return func(d *quote.Deps) { d.Authors = a } }

// countingRunner counts the reads the function of the service sends.
type countingRunner struct {
	db.TxRunner
	queries atomic.Int32
}

func (r *countingRunner) InTenantTx(ctx context.Context, id uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InTenantTx(ctx, id, func(ctx context.Context, tx db.Tx) error { return fn(ctx, countingTx{Tx: tx, queries: &r.queries}) })
}

type countingTx struct {
	db.Tx
	queries *atomic.Int32
}

func (c countingTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	c.queries.Add(1)
	return c.Tx.QueryRow(ctx, sql, args...)
}

func (c countingTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	c.queries.Add(1)
	return c.Tx.Query(ctx, sql, args...)
}

// T-005-B305 AU-02 (005/FR-012, FR-017, contract 0.2.0 QuoteRetirement.actor): the sheet and the list name the author of a retirement as
// they are called now, also once deactivated, and never with a blank name.
func TestLastRetirement_NamesTheAuthorAsTheyAreNow(t *testing.T) {
	e := newEnv(t)
	projectID, q := e.draftWithLines()
	e.discard(q.ID, nil)
	author := e.co.Operator.UserID
	for _, step := range []struct {
		what, want string
		change     func()
	}{
		{"renamed", "Nombre nuevo", func() { e.rename(author, "Nombre nuevo") }},
		{"deactivated", "Nombre nuevo", func() { e.exec(`UPDATE app.users SET status = 'disabled' WHERE id = $1`, author) }},
		{"renamed once deactivated", "Otro nombre", func() { e.rename(author, "Otro nombre") }},
	} {
		step.change()
		page, err := e.svc.List(context.Background(), e.co.Admin, projectID, quote.ListFilter{})
		if err != nil || len(page.Items) != 1 {
			t.Fatalf("%s: list = %+v, %v", step.what, page, err)
		}
		for name, read := range map[string]quote.Quote{"sheet": e.get(q.ID), "list": page.Items[0]} {
			if last := read.LastRetirement; last == nil || last.Actor != (quote.Author{ID: author, Name: step.want}) {
				t.Errorf("%s: %s: last retirement = %+v, want the author %q", step.what, name, last, step.want)
			}
		}
	}
}

// T-005-B305 AU-03 (005/FR-001, FR-012, DD-5): a page of 100 retired quotes asks for its authors once, with each id once, and sends as
// many reads as a page of one. A page with no retirement asks for nobody.
func TestListQuotes_ReadsTheAuthorsInOneBatch(t *testing.T) {
	const n = 100
	e := newEnv(t)
	projectID := e.project("Casa", "ARS").ID
	ids := make([]uuid.UUID, n)
	for i := range ids {
		ids[i] = e.create(e.input(projectID, fmt.Sprintf("Propuesta %d", i))).Quote.ID
	}
	page := func(limit int) (quote.Page, [][]uuid.UUID, int32) {
		t.Helper()
		authors, runner := &recordingAuthors{Authors: userNames{}}, &countingRunner{}
		seen := e.with(withAuthors(authors), func(d *quote.Deps) { runner.TxRunner, d.Runner = d.Runner, runner })
		got, err := seen.svc.List(context.Background(), e.co.Operator, projectID, quote.ListFilter{Limit: limit})
		if err != nil || len(got.Items) != limit {
			t.Fatalf("page of %d = %d quotes, %v", limit, len(got.Items), err)
		}
		return got, authors.batches, runner.queries.Load()
	}
	if _, batches, _ := page(n); len(batches) != 0 {
		t.Fatalf("a page with no retirement asked for authors %d times", len(batches))
	}
	for i, id := range ids {
		if i%2 == 0 {
			e.discard(id, nil)
		} else {
			e.cancel(id, "Cliente equivocado")
		}
	}
	e.rename(e.co.Operator.UserID, "Olga")
	e.rename(e.co.Admin.UserID, "Ana")
	got, batches, queries := page(n)
	if len(batches) != 1 || len(batches[0]) != 2 || !slices.Contains(batches[0], e.co.Operator.UserID) || !slices.Contains(batches[0], e.co.Admin.UserID) {
		t.Fatalf("batches of authors = %v, want one with the two authors", batches)
	}
	for _, q := range got.Items {
		want := quote.Author{ID: e.co.Operator.UserID, Name: "Olga"}
		if q.Status == quote.StatusCancelled {
			want = quote.Author{ID: e.co.Admin.UserID, Name: "Ana"}
		}
		if q.LastRetirement == nil || q.LastRetirement.Actor != want {
			t.Fatalf("quote %d: last retirement = %+v, want %+v", q.Number, q.LastRetirement, want)
		}
	}
	if _, _, one := page(1); queries != one {
		t.Fatalf("a page of %d sends %d reads and a page of one %d: something is read once per quote", n, queries, one)
	}
}

// T-005-B305 AU-04 (005/FR-012, INV-1): with a provider that cannot answer, the whole read fails with its error, which is the 503. An author
// that is not there is a broken history, never the "not found" of the quote, whether the provider says so or leaves them out; so
// is a blank name. No partial row is given, and a command that cannot name its author leaves nothing.
func TestLastRetirement_NeverAnswersWithoutItsAuthor(t *testing.T) {
	e := newEnv(t)
	projectID, retired := e.draftWithLines()
	e.discard(retired.ID, nil)
	draft := e.create(e.input(projectID, "Borrador")).Quote
	author := e.co.Operator.UserID
	for name, tc := range map[string]struct {
		authors     quote.Authors
		unavailable bool
	}{
		"provider down":       {failingAuthors{err: fmt.Errorf("authors: %w", db.ErrUnavailable)}, true},
		"author missing":      {missingAuthor{userNames{}}, false},
		"author left out":     {failingAuthors{names: map[uuid.UUID]string{}}, false},
		"author with no name": {failingAuthors{names: map[uuid.UUID]string{author: ""}}, false},
	} {
		t.Run(name, func(t *testing.T) {
			broken := e.with(withAuthors(tc.authors))
			before := e.everything()
			_, sheetErr := broken.svc.Get(context.Background(), e.co.Admin, retired.ID)
			page, listErr := broken.svc.List(context.Background(), e.co.Admin, projectID, quote.ListFilter{})
			_, discardErr := broken.svc.Discard(context.Background(), e.co.Operator, draft.ID, e.retirement(draft.ID, nil), e.meta)
			for read, err := range map[string]error{"sheet": sheetErr, "list": listErr, "discard": discardErr} {
				if tc.unavailable {
					if !errors.Is(err, db.ErrUnavailable) || errors.Is(err, quote.ErrHistoryIntegrity) {
						t.Errorf("%s = %v, want the error of the provider", read, err)
					}
				} else if !errors.Is(err, quote.ErrHistoryIntegrity) || errors.Is(err, db.ErrNotFound) || errors.Is(err, quote.ErrNotFound) {
					t.Errorf("%s = %v, want ErrHistoryIntegrity and no not found", read, err)
				}
			}
			if len(page.Items) != 0 {
				t.Errorf("the list gave %d quotes with the error", len(page.Items))
			}
			if e.everything() != before {
				t.Error("something was written")
			}
		})
	}
}

// missingAuthor asks the real provider also for a user that does not exist, so it answers as it does when one is missing.
type missingAuthor struct{ quote.Authors }

func (m missingAuthor) AuthorNamesInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	return m.Authors.AuthorNamesInTx(ctx, tx, tenantID, append(slices.Clone(ids), uuid.New()))
}

// T-005-B305 AU-05 (005/US-1.9, BR-04, DD-2): the replay of a retirement after its author was renamed is the same receipt with the quote as
// it reads now, with the new name; nothing is written.
func TestRetireQuote_ReplayAfterRenamingItsAuthor(t *testing.T) {
	type command = func(*quote.Service, context.Context, authz.Principal, uuid.UUID, quote.NewRetirement, quote.RequestMeta) (quote.Result, error)
	for name, call := range map[string]command{"discard": (*quote.Service).Discard, "cancel": (*quote.Service).Cancel} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			_, q := e.draftWithLines()
			in, who := e.retirement(q.ID, ptr("Cliente equivocado")), e.co.Admin
			first, err := call(e.svc, context.Background(), who, q.ID, in, e.meta)
			if err != nil {
				t.Fatal(err)
			}
			e.rename(who.UserID, "Nombre nuevo")
			before := e.everything()
			again, err := call(e.svc, context.Background(), who, q.ID, in, e.meta)
			if err != nil || again.Receipt != first.Receipt {
				t.Fatalf("replay = %+v, %v; want the receipt %+v", again.Receipt, err, first.Receipt)
			}
			was, now := first.Quote.LastRetirement, again.Quote.LastRetirement
			if now == nil || now.Actor != (quote.Author{ID: who.UserID, Name: "Nombre nuevo"}) || now.EventID != was.EventID || was.Actor.Name == now.Actor.Name {
				t.Fatalf("last retirement of the replay = %+v, first %+v; want the same fact with the new name", now, was)
			}
			if e.everything() != before {
				t.Fatal("the replay wrote something")
			}
		})
	}
}
