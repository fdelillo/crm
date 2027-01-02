//go:build integration

package quote_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type approvalAction struct {
	name string
	call func(*quote.Service, context.Context, authz.Principal, uuid.UUID) error
}

var approvalActions = []approvalAction{
	{"approve", (*quote.Service).Approve},
	{"void_approval", (*quote.Service).VoidApproval},
}

// installedLedger is a ledger of 007 that a test installs: it says whether the project was locked when it was asked, and answers
// err.
type installedLedger struct {
	t         *testing.T
	tenant    uuid.UUID
	err       error
	asked     int
	projectOK bool
}

func (l *installedLedger) Available() bool { return true }

func (l *installedLedger) ApprovalGuardInTx(ctx context.Context, tx db.Tx, p authz.Principal, projectID uuid.UUID) (quote.ApprovalGuard, error) {
	l.asked++
	// From another transaction, the project cannot be taken without waiting: the guard holds it.
	err := testRunner(l.t).InTenantTx(context.WithoutCancel(ctx), l.tenant, func(ctx context.Context, other db.Tx) error {
		_, err := other.Exec(ctx, `SELECT id FROM app.projects WHERE id = $1 FOR NO KEY UPDATE NOWAIT`, projectID)
		return err
	})
	var pgErr *pgconn.PgError
	l.projectOK = errors.As(err, &pgErr) && pgErr.Code == "55P03" || errors.Is(err, db.ErrUnavailable)
	return quote.ApprovalGuard{SourceKind: quote.SourceNone}, l.err
}

type frontier struct{ approve, retire bool }

func (f frontier) QuoteApprovalAvailable() bool       { return f.approve }
func (f frontier) QuoteApprovalRetireAvailable() bool { return f.retire }

// writes is everything an approval could write: quotes, receipts, the counter and the audit.
func (e *env) writes(q quote.Quote) string {
	e.t.Helper()
	got, err := e.svc.Get(context.Background(), e.co.Admin, q.ID)
	if err != nil {
		e.t.Fatal(err)
	}
	return fmt.Sprint(got.Status, got.Revision, got.UpdatedAt, e.count("quotes"), e.count("quote_commands"), e.lastNumber(), e.auditCount("quote.created"))
}

// T-005-B106 (005/FR-008, DD-1, DD-8, INV-9, INV-10): with the operations of 006 and the ledger of 007 not installed, approving and
// voiding an approval are the 409 of the capability, counted in the log, with nothing written; the quote stays a draft with the
// actions off. A quote of another company or one that does not exist is the same 404, before the capability.
func TestApprovalActions_UnavailableWritesNothing(t *testing.T) {
	e := newEnv(t)
	p := e.project("Casa", "ARS")
	q := e.create(e.input(p.ID, "Propuesta")).Quote
	foreign := e.sibling()
	theirs := foreign.create(foreign.input(foreign.project("Ajeno", "ARS").ID, "Ajena")).Quote
	for _, a := range approvalActions {
		t.Run(a.name, func(t *testing.T) {
			before := e.writes(q)
			if err := a.call(e.svc, context.Background(), e.co.Admin, q.ID); !errors.Is(err, quote.ErrCapabilityUnavailable) {
				t.Fatalf("%s = %v, want ErrCapabilityUnavailable", a.name, err)
			}
			if after := e.writes(q); after != before {
				t.Fatalf("%s wrote: %s -> %s", a.name, before, after)
			}
			if !strings.Contains(e.logs.String(), "event=quote_capability_unavailable action="+a.name) {
				t.Fatalf("no capability event for %s in the log: %s", a.name, e.logs.String())
			}
			for name, id := range map[string]uuid.UUID{"another company's": theirs.ID, "absent": uuid.New()} {
				if err := a.call(e.svc, context.Background(), e.co.Admin, id); !errors.Is(err, quote.ErrNotFound) {
					t.Errorf("%s of %s quote = %v, want ErrNotFound", a.name, name, err)
				}
			}
			got, err := e.svc.Get(context.Background(), e.co.Admin, q.ID)
			// What an administrator does with a draft is on (T-005-B204, T-005-B302); approving and voiding stay off.
			if err != nil || got.Status != quote.StatusDraft || got.Capabilities != (quote.Capabilities{Edit: true, Duplicate: true, Discard: true, Cancel: true, Preview: true, Send: true}) {
				t.Fatalf("the quote after %s = %+v, %v", a.name, got, err)
			}
		})
	}
}

// T-005-B106 (005/FR-017, BR-06): the permissions come before the quote: an Operator is refused even with an id that does not exist.
func TestApprovalActions_OperatorIsForbidden(t *testing.T) {
	e := newEnv(t)
	q := e.create(e.input(e.project("Casa", "ARS").ID, "Propuesta")).Quote
	for _, a := range approvalActions {
		for _, id := range []uuid.UUID{q.ID, uuid.New()} {
			if err := a.call(e.svc, context.Background(), e.co.Operator, id); !errors.Is(err, authz.ErrForbidden) {
				t.Errorf("%s by an Operator = %v, want ErrForbidden", a.name, err)
			}
		}
	}
}

// T-005-B106 (005/DD-1, DD-8, ADR-041): every provider is needed. With the ledger installed and a frontier of projects missing, the
// answer is still the capability; with all of them installed, the ledger is asked under the lock of the project: if it fails, the
// recoverable ErrProviderFailed; if it answers, this build has no approval flow, which is a wiring error and never a success.
func TestApprovalActions_InstalledProviders(t *testing.T) {
	cases := []struct {
		name     string
		frontier frontier
		ledger   error
		want     map[string]error
	}{
		{"no frontier", frontier{}, nil, map[string]error{"approve": quote.ErrCapabilityUnavailable, "void_approval": quote.ErrCapabilityUnavailable}},
		{"no retirement", frontier{approve: true}, nil, map[string]error{"approve": quote.ErrApprovalNotDelivered, "void_approval": quote.ErrCapabilityUnavailable}},
		{"ledger fails", frontier{true, true}, errors.New("test: the ledger failed"), map[string]error{"approve": quote.ErrProviderFailed, "void_approval": quote.ErrProviderFailed}},
		{"all installed", frontier{true, true}, nil, map[string]error{"approve": quote.ErrApprovalNotDelivered, "void_approval": quote.ErrApprovalNotDelivered}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ledger := &installedLedger{t: t, err: c.ledger}
			e := newEnv(t, func(d *quote.Deps) { d.Ledger = ledger; d.ProjectApprovals = c.frontier })
			ledger.tenant = e.co.ID
			q := e.create(e.input(e.project("Casa", "ARS").ID, "Propuesta")).Quote
			for _, a := range approvalActions {
				before := e.writes(q)
				ledger.asked, ledger.projectOK = 0, false
				err := a.call(e.svc, context.Background(), e.co.Admin, q.ID)
				if !errors.Is(err, c.want[a.name]) {
					t.Fatalf("%s = %v, want %v", a.name, err, c.want[a.name])
				}
				if errors.Is(err, quote.ErrCapabilityUnavailable) != (ledger.asked == 0) {
					t.Fatalf("%s asked the ledger %d times", a.name, ledger.asked)
				}
				if ledger.asked > 0 && !ledger.projectOK {
					t.Fatalf("%s asked the ledger without the lock of the project", a.name)
				}
				if after := e.writes(q); after != before {
					t.Fatalf("%s wrote: %s -> %s", a.name, before, after)
				}
			}
		})
	}
}
