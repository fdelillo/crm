//go:build integration

package quote_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/google/uuid"
)

// markSent leaves a quote as its emission does (sent, with its document and its link), whatever its content: also one with no lines, that
// no command can send. The emission itself is tested with send.
func (e *env) markSent(id uuid.UUID) {
	e.t.Helper()
	e.exec(`WITH document AS (
			INSERT INTO app.quote_documents (tenant_id, quote_id, quote_revision, customer_id, currency, snapshot_version, snapshot, total_cents, total_currency,
				object_key, content_type, byte_size, page_count, content_digest, issued_on, valid_until, document_timezone, sent_at, sent_by)
			SELECT q.tenant_id, q.id, q.revision, p.customer_id, q.currency, 1,
				'{"company":{},"customer":{},"project":{},"quote":{},"items":[],"totals":{},"payment_terms":[]}'::jsonb, 1000, q.currency,
				'tenants/test/' || q.id::text, 'application/pdf', 10, 1, decode(repeat('00', 32), 'hex'), $2::date, $2::date + q.validity_days, 'UTC', $3, $4
			FROM app.quotes q JOIN app.projects p ON p.id = q.project_id WHERE q.id = $1 RETURNING id, tenant_id, sent_by)
		INSERT INTO app.quote_links (tenant_id, document_id, key_version, created_by) SELECT tenant_id, id, 'test', sent_by FROM document`,
		id, e.clk.Now(), e.clk.Now(), e.co.Operator.UserID)
	e.exec(`UPDATE app.quotes SET stored_status = 'sent', revision = revision + 1 WHERE id = $1`, id)
}

func (e *env) retirement(id uuid.UUID, reason *string) quote.NewRetirement {
	e.t.Helper()
	return quote.NewRetirement{RequestID: uuid.New(), ExpectedRevision: e.get(id).Revision, Reason: reason}
}

func (e *env) discard(id uuid.UUID, reason *string) quote.Result {
	e.t.Helper()
	got, err := e.svc.Discard(context.Background(), e.co.Operator, id, e.retirement(id, reason), e.meta)
	if err != nil {
		e.t.Fatalf("Discard: %v", err)
	}
	return got
}

func (e *env) cancel(id uuid.UUID, reason string) quote.Result {
	e.t.Helper()
	got, err := e.svc.Cancel(context.Background(), e.co.Admin, id, e.retirement(id, &reason), e.meta)
	if err != nil {
		e.t.Fatalf("Cancel: %v", err)
	}
	return got
}

// T-005-B301 (005/FR-001, FR-015, P-2, plan §4.5, ADR-038, data-model §3.8, §7): discarding and cancelling end a draft or a sent quote with
// the next revision and one immutable fact with who, when, why and from which status; the content, the number and an invalidation
// stay. The sheet and the list name who did it. The reason, trimmed, lives only in the history: never in the audit nor in the log.
func TestRetireQuote_EndsTheQuoteAndKeepsItsHistory(t *testing.T) {
	const reason = "El cliente eligió otra propuesta"
	for _, tc := range []struct {
		name   string
		cancel bool
		sent   bool
		reason *string
		status quote.Status
	}{
		{"discard of a draft with no reason", false, false, nil, quote.StatusDiscarded},
		{"discard of a draft with a reason", false, false, ptr("  " + reason + " "), quote.StatusDiscarded},
		{"discard of a sent quote", false, true, ptr(reason), quote.StatusDiscarded},
		{"cancellation of a draft", true, false, ptr(reason), quote.StatusCancelled},
		{"cancellation of a sent quote", true, true, ptr(reason), quote.StatusCancelled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			projectID, q := e.fullDraft()
			from := "draft"
			if tc.sent {
				e.markSent(q.ID)
				from = "sent"
			}
			before := e.get(q.ID)
			e.clk.advance(time.Hour)
			in := e.retirement(q.ID, tc.reason)
			call, actor, kind, action := e.svc.Discard, e.co.Operator, quote.CommandDiscard, "quote.discarded"
			if tc.cancel {
				call, actor, kind, action = e.svc.Cancel, e.co.Admin, quote.CommandCancel, "quote.cancelled"
			}
			got, err := call(context.Background(), actor, q.ID, in, e.meta)
			if err != nil {
				t.Fatal(err)
			}
			if got.Quote.Status != tc.status || got.Quote.Revision != before.Revision+1 || !got.Quote.UpdatedAt.Equal(e.clk.Now()) ||
				got.Quote.Number != q.Number || got.Quote.Totals != q.Totals || len(got.Quote.Items) != len(q.Items) || got.Quote.Capabilities.Edit {
				t.Fatalf("retired quote = %+v", got.Quote)
			}
			if r := got.Receipt; r.RequestID != in.RequestID || r.Kind != kind || r.QuoteID != q.ID || r.Status != tc.status || r.QuoteRevision != before.Revision+1 ||
				len(got.Warnings) != 0 {
				t.Fatalf("receipt = %+v, warnings %v", r, got.Warnings)
			}
			page, err := e.svc.List(context.Background(), e.co.Operator, projectID, quote.ListFilter{Status: &tc.status})
			if err != nil || len(page.Items) != 1 {
				t.Fatalf("list by the status %s = %+v, %v", tc.status, page, err)
			}
			for name, read := range map[string]quote.Quote{"answer": got.Quote, "sheet": e.get(q.ID), "list": page.Items[0]} {
				last := read.LastRetirement
				if last == nil || string(last.Kind) != string(tc.status) || !last.CreatedAt.Equal(e.clk.Now()) || last.Actor != (quote.Author{ID: actor.UserID, Name: "Usuario"}) {
					t.Fatalf("%s: last retirement = %+v", name, last)
				}
				if (last.Reason == nil) != (tc.reason == nil) || (last.Reason != nil && *last.Reason != reason) {
					t.Fatalf("%s: reason = %v", name, last.Reason)
				}
			}
			if s := e.text(`SELECT string_agg(kind || '|' || from_status || '|' || to_status || '|' || coalesce(related_id::text, ''), ',') FROM app.quote_events`); s != string(tc.status)+"|"+from+"|"+string(tc.status)+"|" {
				t.Fatalf("history = %s", s)
			}
			data := e.text(`SELECT string_agg(data::text, ',') FROM app.audit_log WHERE action = $1`, action)
			if strings.Contains(data, "cliente eligió") || !strings.Contains(data, in.RequestID.String()) || strings.Contains(e.logs.String(), "cliente eligió") {
				t.Fatalf("audit data = %s, or the log carries the reason", data)
			}
		})
	}
}

// T-005-B301 (005/FR-015, INV-7): cancelling an invalidated quote does not clean its invalidation.
func TestCancelQuote_KeepsTheInvalidation(t *testing.T) {
	e := newEnv(t)
	_, q := e.draftWithLines()
	e.markSent(q.ID)
	e.exec(`UPDATE app.quotes SET invalidated_at = now(), invalidation_code = 'currency_change', invalidated_by = $2 WHERE id = $1`, q.ID, e.co.Admin.UserID)
	if got := e.cancel(q.ID, "Cliente equivocado").Quote; got.InvalidatedAt == nil || got.InvalidationCode == nil {
		t.Fatalf("cancelled quote = %+v, want its invalidation kept", got)
	}
}

// T-005-B301 (005/US-4.9, FR-015, P-2, plan §4.5, §8.1, INV-1, INV-9, INV-14): what each retirement refuses. A sent quote is not discarded
// with no reason; a cancellation always has one, of up to 2,000 characters; an approved quote and one that is already over are a 409;
// so is a stale revision. A discard needs an active project and a cancellation, which corrects, does not. Only an administrator
// cancels. Another company's quote is a 404. Nothing is written.
func TestRetireQuote_Refusals(t *testing.T) {
	e := newEnv(t)
	long := strings.Repeat("ñ", 2000)
	projectID, draft := e.draftWithLines()
	quoteIn := func(status string) uuid.UUID {
		id := e.create(e.input(projectID, status)).Quote.ID
		e.exec(`UPDATE app.quotes SET stored_status = $2 WHERE id = $1`, id, status)
		return id
	}
	sent, approved := quoteIn("sent"), quoteIn("approved")
	discarded, cancelled := e.create(e.input(projectID, "a")).Quote.ID, e.create(e.input(projectID, "b")).Quote.ID
	e.discard(discarded, nil)
	e.cancel(cancelled, "Error")
	archivedProject, archived := e.draftWithLines()
	e.archive(archivedProject)
	foreign := e.sibling()
	_, theirs := foreign.draftWithLines()
	type call = func(context.Context, authz.Principal, uuid.UUID, quote.NewRetirement, quote.RequestMeta) (quote.Result, error)
	for _, tc := range []struct {
		name   string
		call   call
		who    authz.Principal
		id     uuid.UUID
		reason *string
		stale  bool
		want   error
		field  string
	}{
		{"discard of a sent quote with no reason", e.svc.Discard, e.co.Operator, sent, nil, false, nil, "required"},
		{"discard with a blank reason", e.svc.Discard, e.co.Operator, draft.ID, ptr("  "), false, nil, "required"},
		{"discard with a long reason", e.svc.Discard, e.co.Operator, draft.ID, ptr(long + "x"), false, nil, "too_long"},
		{"discard with a NUL in the reason", e.svc.Discard, e.co.Operator, draft.ID, ptr("a\x00b"), false, nil, "invalid_value"},
		{"discard of an approved quote", e.svc.Discard, e.co.Admin, approved, ptr("x"), false, quote.ErrInvalidState, ""},
		{"discard of a discarded quote", e.svc.Discard, e.co.Operator, discarded, ptr("x"), false, quote.ErrInvalidState, ""},
		{"discard of a cancelled quote", e.svc.Discard, e.co.Operator, cancelled, ptr("x"), false, quote.ErrInvalidState, ""},
		{"discard in an archived project", e.svc.Discard, e.co.Operator, archived.ID, ptr("x"), false, quote.ErrInvalidState, ""},
		{"stale discard", e.svc.Discard, e.co.Operator, draft.ID, nil, true, quote.ErrInvalidState, ""},
		{"stale discard of a sent quote with no reason", e.svc.Discard, e.co.Operator, sent, nil, true, quote.ErrInvalidState, ""},
		{"discard of another company's quote", e.svc.Discard, e.co.Operator, theirs.ID, nil, false, quote.ErrNotFound, ""},
		{"invalid discard of another company's quote", e.svc.Discard, e.co.Operator, theirs.ID, ptr(""), false, quote.ErrNotFound, ""},
		{"cancellation with no reason", e.svc.Cancel, e.co.Admin, draft.ID, nil, false, nil, "required"},
		{"cancellation with a blank reason", e.svc.Cancel, e.co.Admin, draft.ID, ptr(" \n "), false, nil, "required"},
		{"cancellation with a long reason", e.svc.Cancel, e.co.Admin, draft.ID, ptr(long + "x"), false, nil, "too_long"},
		{"cancellation by an operator", e.svc.Cancel, e.co.Operator, draft.ID, ptr("x"), false, authz.ErrForbidden, ""},
		{"cancellation of an approved quote", e.svc.Cancel, e.co.Admin, approved, ptr("x"), false, quote.ErrInvalidState, ""},
		{"cancellation of a discarded quote", e.svc.Cancel, e.co.Admin, discarded, ptr("x"), false, quote.ErrInvalidState, ""},
		{"cancellation of a cancelled quote", e.svc.Cancel, e.co.Admin, cancelled, ptr("x"), false, quote.ErrInvalidState, ""},
		{"stale cancellation", e.svc.Cancel, e.co.Admin, draft.ID, ptr("x"), true, quote.ErrInvalidState, ""},
		{"cancellation of an absent quote", e.svc.Cancel, e.co.Admin, uuid.New(), ptr("x"), false, quote.ErrNotFound, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := quote.NewRetirement{RequestID: uuid.New(), ExpectedRevision: 1, Reason: tc.reason}
			if !errors.Is(tc.want, quote.ErrNotFound) {
				in.ExpectedRevision = e.get(tc.id).Revision
			}
			if tc.stale {
				in.ExpectedRevision++
			}
			before := e.everything()
			_, err := tc.call(context.Background(), tc.who, tc.id, in, e.meta)
			var fields quote.FieldErrors
			switch {
			case tc.want != nil && !errors.Is(err, tc.want):
				t.Errorf("= %v, want %v", err, tc.want)
			case tc.want == nil && (!errors.As(err, &fields) || len(fields) != 1 || fields["reason"] != tc.field):
				t.Errorf("= %v, want reason/%s", err, tc.field)
			}
			if e.everything() != before {
				t.Error("a refused retirement wrote something")
			}
		})
	}
	if got := e.cancel(archived.ID, long).Quote; got.Status != quote.StatusCancelled || *got.LastRetirement.Reason != long {
		t.Fatalf("cancellation in an archived project = %+v", got)
	}
}

// T-005-B301 (005/plan §4.5, FR-015): restoring the project revives nothing: a discarded and a cancelled quote stay over.
func TestRestoringTheProjectRevivesNoQuote(t *testing.T) {
	e := newEnv(t)
	projectID, first := e.draftWithLines()
	second := e.create(e.input(projectID, "Segunda")).Quote
	e.discard(first.ID, nil)
	e.archive(projectID)
	e.cancel(second.ID, "Cliente equivocado")
	before := e.rowsOf(first.ID) + e.rowsOf(second.ID)
	p, err := e.projects.Get(context.Background(), e.co.Admin, projectID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.projects.Restore(context.Background(), e.co.Admin, projectID, p.Revision, project.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	if e.rowsOf(first.ID)+e.rowsOf(second.ID) != before {
		t.Fatal("restoring the project changed a retired quote")
	}
}

// T-005-B301 (005/BR-04, FR-013, DD-2): the replay of a retirement is its receipt, also after the project was archived, and writes
// nothing; the same request with another reason (none is not an empty one), another revision, another quote, another actor, another
// command or a body that is not valid is a conflict and keeps the first reason.
func TestRetireQuote_ReplaysAndConflicts(t *testing.T) {
	e := newEnv(t)
	projectID, q := e.draftWithLines()
	other := e.create(e.input(projectID, "Otra")).Quote
	in := e.retirement(q.ID, nil)
	discard := func(p authz.Principal, id uuid.UUID, c quote.NewRetirement) (quote.Result, error) {
		return e.svc.Discard(context.Background(), p, id, c, e.meta)
	}
	first, err := discard(e.co.Operator, q.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	e.archive(projectID)
	before := e.everything()
	if again, err := discard(e.co.Operator, q.ID, in); err != nil || again.Receipt != first.Receipt || again.Quote.Status != quote.StatusDiscarded {
		t.Fatalf("replay after the archive = %+v, %v", again, err)
	}
	with := func(change func(*quote.NewRetirement)) quote.NewRetirement { c := in; change(&c); return c }
	for name, bad := range map[string]func() error{
		"another reason": func() error {
			_, err := discard(e.co.Operator, q.ID, with(func(c *quote.NewRetirement) { c.Reason = ptr("Otra") }))
			return err
		},
		"a blank reason": func() error {
			_, err := discard(e.co.Operator, q.ID, with(func(c *quote.NewRetirement) { c.Reason = ptr("") }))
			return err
		},
		"another revision": func() error {
			_, err := discard(e.co.Operator, q.ID, with(func(c *quote.NewRetirement) { c.ExpectedRevision++ }))
			return err
		},
		"another quote": func() error { _, err := discard(e.co.Operator, other.ID, in); return err },
		"another actor": func() error { _, err := discard(e.co.Admin, q.ID, in); return err },
		"a cancellation with no reason": func() error {
			_, err := e.svc.Cancel(context.Background(), e.co.Admin, q.ID, in, e.meta)
			return err
		},
		"a cancellation": func() error {
			_, err := e.svc.Cancel(context.Background(), e.co.Admin, other.ID, with(func(c *quote.NewRetirement) { c.Reason = ptr("x") }), e.meta)
			return err
		},
	} {
		if err := bad(); !errors.Is(err, quote.ErrRequestConflict) {
			t.Errorf("same request with %s = %v, want ErrRequestConflict", name, err)
		}
	}
	if e.everything() != before {
		t.Fatal("a replay or a conflict wrote something")
	}
}

// T-005-B301 (005/FR-015, INV-14): when any write of a retirement fails the quote stays as it was, with no fact and no receipt.
func TestRetireQuote_FailureOfEachWriteRollsBackEverything(t *testing.T) {
	for name, opt := range map[string]func(*quote.Deps){
		"quote":   faulty("UPDATE app.quotes"),
		"event":   faulty("INSERT INTO app.quote_events"),
		"receipt": faulty("INSERT INTO app.quote_commands"),
		"audit": func(d *quote.Deps) {
			d.Audit = failingRecorder{Recorder: failingRecorder{Recorder: audit.NewRecorder(), action: "quote.discarded"}, action: "quote.cancelled"}
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			_, q := e.draftWithLines()
			broken, before := e.with(opt), e.everything()
			if _, err := broken.svc.Discard(context.Background(), e.co.Operator, q.ID, e.retirement(q.ID, nil), e.meta); !errors.Is(err, errInjected) {
				t.Fatalf("discard = %v, want the injected failure", err)
			}
			if _, err := broken.svc.Cancel(context.Background(), e.co.Admin, q.ID, e.retirement(q.ID, ptr("x")), e.meta); !errors.Is(err, errInjected) {
				t.Fatalf("cancellation = %v, want the injected failure", err)
			}
			if e.everything() != before {
				t.Fatal("a failed retirement left something")
			}
		})
	}
}

// T-005-B301 (005/INV-14): an edition, a discard and a cancellation of the same revision have one winner.
func TestRetireQuote_ConcurrentCommandsHaveOneWinner(t *testing.T) {
	e := newEnv(t)
	_, q := e.draftWithLines()
	edit := replacement(q)
	edit.Title = "Editada"
	discard, cancel := e.retirement(q.ID, nil), e.retirement(q.ID, ptr("Error"))
	errs := make([]error, 3)
	var wg sync.WaitGroup
	wg.Go(func() { _, errs[0] = e.svc.Replace(context.Background(), e.co.Operator, q.ID, edit, e.meta) })
	wg.Go(func() { _, errs[1] = e.svc.Discard(context.Background(), e.co.Operator, q.ID, discard, e.meta) })
	wg.Go(func() { _, errs[2] = e.svc.Cancel(context.Background(), e.co.Admin, q.ID, cancel, e.meta) })
	wg.Wait()
	won := 0
	for i, err := range errs {
		if err == nil {
			won++
		} else if !errors.Is(err, quote.ErrInvalidState) {
			t.Errorf("command %d = %v", i, err)
		}
	}
	if won != 1 || e.get(q.ID).Revision != q.Revision+1 {
		t.Fatalf("%d winners, revision %d", won, e.get(q.ID).Revision)
	}
}

// quoteCommand is one of the commands over an existing quote, for the rules every one of them follows (005/DD-2, INV-18).
type quoteCommand struct {
	name string
	// prepare builds the command once over a quote and gives how to run it and how to reconcile it.
	prepare func(e *env, q quote.Quote) (request uuid.UUID, run, reconcile func() (quote.Result, error))
	// done counts what one execution leaves: a new quote or a fact.
	table string
}

func quoteCommands() []quoteCommand {
	ctx := context.Background()
	return []quoteCommand{
		{"duplicate", func(e *env, q quote.Quote) (uuid.UUID, func() (quote.Result, error), func() (quote.Result, error)) {
			in := e.copyOf(q.ID)
			return in.RequestID, func() (quote.Result, error) { return e.svc.Duplicate(ctx, e.co.Operator, q.ID, in, e.meta) },
				func() (quote.Result, error) {
					return e.svc.ReconcileDuplicate(ctx, e.co.Operator, q.ID, q.ProjectID, in)
				}
		}, "quotes"},
		{"discard", func(e *env, q quote.Quote) (uuid.UUID, func() (quote.Result, error), func() (quote.Result, error)) {
			in := e.retirement(q.ID, nil)
			return in.RequestID, func() (quote.Result, error) { return e.svc.Discard(ctx, e.co.Operator, q.ID, in, e.meta) },
				func() (quote.Result, error) {
					return e.svc.ReconcileDiscard(ctx, e.co.Operator, q.ID, q.ProjectID, in)
				}
		}, "quote_events"},
		{"cancel", func(e *env, q quote.Quote) (uuid.UUID, func() (quote.Result, error), func() (quote.Result, error)) {
			in := e.retirement(q.ID, ptr("Cliente equivocado"))
			return in.RequestID, func() (quote.Result, error) { return e.svc.Cancel(ctx, e.co.Admin, q.ID, in, e.meta) },
				func() (quote.Result, error) {
					return e.svc.ReconcileCancel(ctx, e.co.Admin, q.ID, q.ProjectID, in)
				}
		}, "quote_events"},
		// T-005-B501 (005/US-3.4, INV-18): the emission and the revocation of a link follow the same rules.
		{"send", func(e *env, q quote.Quote) (uuid.UUID, func() (quote.Result, error), func() (quote.Result, error)) {
			in := e.emission(q.ID)
			return in.RequestID, func() (quote.Result, error) { return e.svc.Send(ctx, e.co.Operator, q.ID, in, e.meta) },
				func() (quote.Result, error) {
					return e.svc.ReconcileSend(ctx, e.co.Operator, q.ID, q.ProjectID, in)
				}
		}, "quote_documents"},
		{"revoke link", func(e *env, q quote.Quote) (uuid.UUID, func() (quote.Result, error), func() (quote.Result, error)) {
			e.send(q.ID)
			in := e.retirement(q.ID, ptr("Se mandó a otra persona"))
			return in.RequestID, func() (quote.Result, error) { return e.svc.RevokeLink(ctx, e.co.Admin, q.ID, in, e.meta) },
				func() (quote.Result, error) {
					return e.svc.ReconcileRevokeLink(ctx, e.co.Admin, q.ID, q.ProjectID, in)
				}
		}, "quote_events"},
	}
}

// sameReceipt compares two receipts by what they say.
func sameReceipt(a, b quote.Receipt) bool { return reflect.DeepEqual(a, b) }

// T-005-B301 (005/US-1.9, DD-2, INV-18; 007/INV-20): the reconciliation of a copy, a discard or a cancellation that starts while its
// transaction is stopped after all its writes and before its COMMIT waits for the project of the origin: after a COMMIT it is the
// receipt, after a ROLLBACK the proved absence (and the same request applies once), and held past five seconds ErrOutcomeUnknown with
// the request kept. The cases run one at a time: each one holds several connections of the pool the package shares. The control: the quote a copy creates is not visible to another transaction, so locking it waits for nothing.
func TestReconcileQuoteCommands_WaitForTheProjectOfTheOrigin(t *testing.T) {
	for _, cmd := range quoteCommands() {
		for _, variant := range []string{"commit", "rollback", "held past the timeout"} {
			if variant == "held past the timeout" && cmd.name != "duplicate" {
				continue // the wait of five seconds is the one of the shared reconciliation, the same for every command
			}
			t.Run(cmd.name+"/"+variant, func(t *testing.T) {
				var runner *barrierRunner
				e := newEnv(t, func(d *quote.Deps) {
					runner = &barrierRunner{TxRunner: d.Runner}
					d.Runner = runner
				})
				_, q := e.draftWithLines()
				request, run, reconcile := cmd.prepare(e, q)
				runner.request = request
				rows := e.count(cmd.table)
				watch := monitor(t)
				outcome, done := make(chan reconciled, 1), make(chan struct{})
				controlRows := 0
				runner.hold = func(ctx context.Context, tx db.Tx, pid int32) error {
					go func() {
						res, err := reconcile()
						outcome <- reconciled{res, err}
						close(done)
					}()
					if err := waitBlockedBy(t, watch, pid, done); err != nil {
						return err
					}
					if cmd.name == "duplicate" {
						var created uuid.UUID
						if err := tx.QueryRow(ctx, `SELECT id FROM app.quotes WHERE duplicated_from_id = $1`, q.ID).Scan(&created); err != nil {
							return err
						}
						err := testRunner(t).InTenantTx(ctx, e.co.ID, func(ctx context.Context, other db.Tx) error {
							tag, err := other.Exec(ctx, `SELECT id FROM app.quotes WHERE id = $1 FOR NO KEY UPDATE`, created)
							controlRows = int(tag.RowsAffected())
							return err
						})
						if err != nil {
							return err
						}
					}
					switch variant {
					case "rollback":
						return errForcedRollback
					case "held past the timeout":
						<-done
					}
					return nil
				}
				runner.armed.Store(true)
				ran, err := run()
				if runner.armed.Load() {
					t.Fatalf("the command ended before its receipt was written: %v", err)
				}
				got := <-outcome
				if controlRows != 0 {
					t.Fatalf("control: the quote of a copy in flight is visible to another transaction")
				}
				switch variant {
				case "commit":
					if err != nil || got.err != nil || !sameReceipt(got.res.Receipt, ran.Receipt) || got.res.Quote.ID != ran.Quote.ID {
						t.Fatalf("command %v, reconciliation %+v %v; want its receipt", err, got.res.Receipt, got.err)
					}
				case "rollback":
					if !errors.Is(err, errForcedRollback) || !errors.Is(got.err, quote.ErrCommitAnswerLost) || errors.Is(got.err, quote.ErrOutcomeUnknown) {
						t.Fatalf("command %v, reconciliation %v; want the proved absence", err, got.err)
					}
					if e.count(cmd.table) != rows {
						t.Fatal("a rolled back command left something")
					}
				case "held past the timeout":
					if err != nil || !errors.Is(got.err, quote.ErrOutcomeUnknown) {
						t.Fatalf("command %v, reconciliation %v; want ErrOutcomeUnknown", err, got.err)
					}
				}
				resent, err := run()
				again, againErr := run()
				if err != nil || againErr != nil || !sameReceipt(again.Receipt, resent.Receipt) || e.count(cmd.table) != rows+1 ||
					(variant != "rollback" && !sameReceipt(resent.Receipt, ran.Receipt)) {
					t.Fatalf("the resend = %+v %v, %+v %v; want the command applied once", resent.Receipt, err, again.Receipt, againErr)
				}
			})
		}
	}
}

// T-005-B301 (005/US-1.9, DD-2, INV-14): the same request sent twice at once applies once: the second one found no receipt, waited for the
// locks of the first and, under them, finds the receipt the first one committed. It never judges its revision, already moved.
func TestQuoteCommands_SameRequestAtTheSameTime(t *testing.T) {
	for _, cmd := range quoteCommands() {
		t.Run(cmd.name, func(t *testing.T) {
			var runner *barrierRunner
			e := newEnv(t, func(d *quote.Deps) {
				runner = &barrierRunner{TxRunner: d.Runner}
				d.Runner = runner
			})
			_, q := e.draftWithLines()
			request, run, _ := cmd.prepare(e, q)
			runner.request = request
			rows := e.count(cmd.table)
			watch := monitor(t)
			second, done := make(chan reconciled, 1), make(chan struct{})
			runner.hold = func(_ context.Context, _ db.Tx, pid int32) error {
				go func() {
					res, err := run()
					second <- reconciled{res, err}
					close(done)
				}()
				return waitBlockedBy(t, watch, pid, done)
			}
			runner.armed.Store(true)
			first, err := run()
			if runner.armed.Load() || err != nil {
				t.Fatalf("the first request = %v", err)
			}
			if got := <-second; got.err != nil || !sameReceipt(got.res.Receipt, first.Receipt) || e.count(cmd.table) != rows+1 {
				t.Fatalf("the second request = %+v, %v; want the receipt of the first", got.res.Receipt, got.err)
			}
		})
	}
}

// T-005-B301 (005/US-1.9, INV-18): a COMMIT whose answer was lost is resolved by the command itself: a confirmed one is its receipt, a
// proved rollback is the error of the commit, one that cannot be read is ErrOutcomeUnknown; then the same request applies once.
func TestQuoteCommands_UncertainCommit(t *testing.T) {
	for _, cmd := range quoteCommands() {
		for _, fault := range []commitFault{commitConfirmed, commitRolledBack, commitUnknown} {
			t.Run(cmd.name+"/"+string(fault), func(t *testing.T) {
				var runner *uncertainRunner
				e := newEnv(t, func(d *quote.Deps) {
					runner = &uncertainRunner{TxRunner: d.Runner, fault: fault}
					d.Runner = runner
				})
				_, q := e.draftWithLines()
				request, run, _ := cmd.prepare(e, q)
				runner.request = request
				rows := e.count(cmd.table)
				got, err := run()
				switch fault {
				case commitConfirmed:
					if err != nil || got.Receipt.RequestID != request {
						t.Fatalf("confirmed commit = %+v, %v", got.Receipt, err)
					}
				case commitRolledBack:
					if !errors.Is(err, db.ErrUnavailable) || errors.Is(err, quote.ErrOutcomeUnknown) {
						t.Fatalf("proved rollback = %v", err)
					}
				case commitUnknown:
					if !errors.Is(err, quote.ErrOutcomeUnknown) {
						t.Fatalf("unknown outcome = %v", err)
					}
				}
				runner.fault = "" // the database is back
				if resent, err := run(); err != nil || resent.Receipt.RequestID != request || e.count(cmd.table) != rows+1 {
					t.Fatalf("the resend = %+v, %v; want the command applied once", resent.Receipt, err)
				}
			})
		}
	}
}

// T-005-B301 (005/DD-2, ADR-043, INV-18): a copy, a discard and a cancellation write nothing before they hold the project: while they wait
// for it they hold no lock of a write on any table of the application.
func TestQuoteCommands_WriteNothingBeforeTheProjectLock(t *testing.T) {
	for _, cmd := range quoteCommands() {
		t.Run(cmd.name, func(t *testing.T) {
			e := newEnv(t)
			projectID, q := e.draftWithLines()
			_, run, _ := cmd.prepare(e, q)
			watch := monitor(t)
			done := make(chan struct{})
			var runErr error
			locks := ""
			err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
				var pid int32
				if err := tx.QueryRow(ctx, `SELECT pg_backend_pid() FROM app.projects WHERE id = $1 FOR NO KEY UPDATE`, projectID).Scan(&pid); err != nil {
					return err
				}
				go func() {
					_, runErr = run()
					close(done)
				}()
				if err := waitBlockedBy(t, watch, pid, done); err != nil {
					return err
				}
				return watch.QueryRow(ctx, `SELECT coalesce(string_agg(c.relname || ':' || l.mode, ','), '') FROM pg_locks l
					JOIN pg_class c ON c.oid = l.relation JOIN pg_namespace n ON n.oid = c.relnamespace
					WHERE n.nspname = 'app' AND l.locktype = 'relation' AND l.pid = ANY(SELECT pid FROM pg_stat_activity WHERE $1 = ANY(pg_blocking_pids(pid)))
					  AND l.mode IN ('RowExclusiveLock', 'ShareRowExclusiveLock', 'ExclusiveLock', 'AccessExclusiveLock')`, pid).Scan(&locks)
			})
			<-done
			if err != nil || runErr != nil {
				t.Fatalf("holder %v, command %v", err, runErr)
			}
			if locks != "" {
				t.Fatalf("locks of a write held while waiting for the project: %s", locks)
			}
		})
	}
}
