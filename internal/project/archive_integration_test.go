//go:build integration

package project_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/google/uuid"
)

func (e *env) archiveProject(id uuid.UUID, revision int64) (project.Result, error) {
	e.t.Helper()
	return e.svc.Archive(context.Background(), e.co.Admin, id, revision, e.meta)
}

func (e *env) mustArchive(id uuid.UUID, revision int64) project.Result {
	e.t.Helper()
	got, err := e.archiveProject(id, revision)
	if err != nil {
		e.t.Fatalf("Archive: %v", err)
	}
	return got
}

func (e *env) restoreProject(id uuid.UUID, revision int64) (project.Result, error) {
	e.t.Helper()
	return e.svc.Restore(context.Background(), e.co.Admin, id, revision, e.meta)
}

func (e *env) mustRestore(id uuid.UUID, revision int64) project.Result {
	e.t.Helper()
	got, err := e.restoreProject(id, revision)
	if err != nil {
		e.t.Fatalf("Restore: %v", err)
	}
	return got
}

// auditDataOf are the data of the audit rows of one action, as JSON text.
func (e *env) auditDataOf(action string) []string {
	e.t.Helper()
	var out []string
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		rows, err := tx.Query(ctx, `SELECT data::text FROM app.audit_log WHERE action = $1 ORDER BY occurred_at, id`, action)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var data string
			if err := rows.Scan(&data); err != nil {
				return err
			}
			out = append(out, data)
		}
		return rows.Err()
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return out
}

// T-004-B501 (004/US-7.1, FR-011, DD-5, INV-3, INV-6, INV-16): archiving keeps the stage, the number, the customer, the currency,
// the notes and the files, moves the revision once, stamps the one instant of the write, audits an empty object and leaves the
// project out of the default list but in the ones that ask for it. It does not look at money: not at the ledger, not at the
// links of quotes, so a debt, a cost or an open job does not block it.
func TestArchiveKeepsTheWorkAndLeavesTheLists(t *testing.T) {
	finance := &fakeFinance{balance: 50_000}
	links := &fakeLinks{state: project.IdentityChangeState{HasEverSentQuote: true, HasCommittedLinks: true}}
	e, _, _ := newAttachmentEnv(t, func(d *project.Deps) { d.Finance, d.Links = finance, links })
	p, cust := e.base("Casa")
	e.mustAddNote(p.ID, "Medir el vano")
	file := e.mustUpload(p.ID, filefixture.PDF())
	moved := e.mustMove(p.ID, e.revisionOf(p.ID), e.stageID("Finalizado")) // closed: the stage type does not matter
	finance.calls.Store(0)
	notes, files := e.count("project_notes"), e.count("project_attachments")
	revision := moved.Project.Revision

	e.advance()
	got := e.mustArchive(p.ID, revision)
	pr := got.Project
	if !pr.Archived || pr.Revision != revision+1 || pr.Number != p.Number || pr.Customer.ID != cust.ID || pr.Currency != "ARS" ||
		pr.Stage.ID != moved.Project.Stage.ID || !pr.Closed || pr.DeliveryOverdue || len(got.Warnings) != 0 {
		t.Fatalf("archived = %+v warnings %v", pr, got.Warnings)
	}
	if !pr.UpdatedAt.Equal(e.clk.Now().Truncate(time.Microsecond)) || !pr.CreatedAt.Equal(p.CreatedAt) {
		t.Fatalf("updated_at = %v (clock %v), created_at = %v", pr.UpdatedAt, e.clk.Now(), pr.CreatedAt)
	}
	if finance.calls.Load() != 0 || links.checks != 0 || len(links.changes) != 0 {
		t.Fatalf("archiving asked the ledger %d times and the links %d: it is not decided by money", finance.calls.Load(), links.checks)
	}
	if data := e.auditDataOf("project.archived"); len(data) != 1 || data[0] != "{}" || e.auditRowsOf("project.restored") != 0 {
		t.Fatalf("audit of the archive = %v", data)
	}
	if e.count("project_notes") != notes || e.count("project_attachments") != files {
		t.Fatal("archiving changed the notes or the files")
	}
	if page, err := e.svc.Notes(context.Background(), e.co.Operator, p.ID, project.Paging{Limit: 20}); err != nil || len(page.Items) != 1 {
		t.Fatalf("notes of the archived project: %+v, %v", page, err)
	}
	if _, body, err := e.download(e.co.Operator, p.ID, file.Attachment.ID, ""); err != nil || len(body) == 0 {
		t.Fatalf("the file of an archived project: %d bytes, %v", len(body), err)
	}
	for _, tc := range []struct {
		archived string
		want     bool
	}{{"exclude", false}, {"include", true}, {"only", true}} {
		page, err := e.svc.List(context.Background(), e.co.Admin, project.ListFilter{Archived: tc.archived})
		if err != nil {
			t.Fatal(err)
		}
		if found := len(page.Items) == 1; found != tc.want {
			t.Errorf("archived=%s: %d items, found=%v, want %v", tc.archived, len(page.Items), found, tc.want)
		}
	}
	if read, err := e.svc.Get(context.Background(), e.co.Operator, p.ID); err != nil || !read.Archived || read.Revision != revision+1 {
		t.Fatalf("Get = %+v, %v", read, err)
	}
}

// T-004-B501 (004/US-7.3, FR-011, FR-013): archiving needs the current revision; the state already reached is answered as it is
// with no write, whatever revision comes with it, the same for restoring. Nothing moves, nothing is audited.
func TestArchiveAndRestoreAreIdempotentAndCheckTheRevision(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	audits := len(e.auditActions())
	if _, err := e.archiveProject(p.ID, 7); !errors.Is(err, project.ErrInvalidState) {
		t.Fatalf("archive with a stale revision: %v, want ErrInvalidState", err)
	}
	if got := e.mustRestore(p.ID, 99); got.Project.Archived || got.Project.Revision != 1 {
		t.Fatalf("restoring one that is not archived = %+v, want the same project with no write", got.Project)
	}
	if len(e.auditActions()) != audits {
		t.Fatalf("audit = %v: a refusal and a no-op write nothing", e.auditActions())
	}

	e.advance()
	first := e.mustArchive(p.ID, 1)
	e.advance()
	for _, rev := range []int64{1, 2, 40} { // the revision that archived it, the one it has now and an old one: all the same no-op
		again, err := e.archiveProject(p.ID, rev)
		if err != nil || !again.Project.Archived || again.Project.Revision != 2 || !again.Project.UpdatedAt.Equal(first.Project.UpdatedAt) {
			t.Fatalf("archive again with revision %d = %+v, %v", rev, again.Project, err)
		}
	}
	if e.auditRowsOf("project.archived") != 1 {
		t.Fatalf("audit = %v, want a single project.archived", e.auditActions())
	}
	if _, err := e.restoreProject(p.ID, 1); !errors.Is(err, project.ErrInvalidState) {
		t.Fatalf("restore with the revision from before the archive: %v, want ErrInvalidState", err)
	}
	e.advance()
	restored := e.mustRestore(p.ID, 2)
	if restored.Project.Archived || restored.Project.Revision != 3 || !restored.Project.UpdatedAt.Equal(e.clk.Now().Truncate(time.Microsecond)) {
		t.Fatalf("restored = %+v", restored.Project)
	}
	again := e.mustRestore(p.ID, 2)
	if again.Project.Revision != 3 || !again.Project.UpdatedAt.Equal(restored.Project.UpdatedAt) || e.auditRowsOf("project.restored") != 1 {
		t.Fatalf("restore again = %+v, audit %v", again.Project, e.auditActions())
	}
	if data := e.auditDataOf("project.restored"); len(data) != 1 || data[0] != "{}" {
		t.Fatalf("audit of the restore = %v", data)
	}
	// The number and the history survive the round trip.
	if read := e.revisionOf(p.ID); read != 3 {
		t.Fatalf("revision = %d", read)
	}
	got, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID)
	if got.Number != p.Number || !got.CreatedAt.Equal(p.CreatedAt) {
		t.Fatalf("project after the round trip = %+v", got)
	}
}

// T-004-B501 (004/FR-012, FR-013, DD-13): the revision is a number of the contract's range, the project is the company's and
// both roles of the company may archive and restore.
func TestArchiveAndRestoreValidateTheCallAndTheCompany(t *testing.T) {
	e := newEnv(t)
	other := e.sibling()
	p, _ := e.base("Casa")
	foreign, _ := other.base("Ajena")
	for _, rev := range []int64{0, -1, 1 << 53} {
		for name, call := range map[string]func() error{
			"archive": func() error { _, err := e.archiveProject(p.ID, rev); return err },
			"restore": func() error { _, err := e.restoreProject(p.ID, rev); return err },
		} {
			var fields project.FieldErrors
			if err := call(); !errors.As(err, &fields) || fields["expected_revision"] != "invalid_value" {
				t.Errorf("%s with revision %d: %v, want expected_revision invalid_value", name, rev, err)
			}
		}
	}
	for _, id := range []uuid.UUID{foreign.ID, uuid.New()} {
		if _, err := e.archiveProject(id, 1); !errors.Is(err, project.ErrNotFound) {
			t.Errorf("archive of %s: %v, want ErrNotFound", id, err)
		}
		if _, err := e.restoreProject(id, 1); !errors.Is(err, project.ErrNotFound) {
			t.Errorf("restore of %s: %v, want ErrNotFound", id, err)
		}
	}
	nobody := authz.Principal{TenantID: e.co.ID, UserID: uuid.New(), SessionID: uuid.New(), Role: authz.Role("none")}
	if _, err := e.svc.Archive(context.Background(), nobody, p.ID, 1, e.meta); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("archive without permission: %v, want ErrForbidden", err)
	}
	if _, err := e.svc.Restore(context.Background(), nobody, p.ID, 1, e.meta); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("restore without permission: %v, want ErrForbidden", err)
	}
	if e.revisionOf(p.ID) != 1 || other.revisionOf(foreign.ID) != 1 {
		t.Fatal("a refused call changed a project")
	}
	if _, err := e.svc.Archive(context.Background(), e.co.Operator, p.ID, 1, e.meta); err != nil {
		t.Fatalf("operator archive: %v", err)
	}
	if _, err := e.svc.Restore(context.Background(), e.co.Operator, p.ID, 2, e.meta); err != nil {
		t.Fatalf("operator restore: %v", err)
	}
}

// T-004-B501 (004/US-7.3, FR-011, BR-04, DD-5): a project comes back only with a customer that is active and has the role; the
// refusal is a conflict that writes nothing and never changes the customer by itself, and the customer is not hidden by the
// archive of the project.
func TestRestoreNeedsAnActiveCustomer(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ledger := &spyBalances{}
	parties := rolesEnv(e, ledger)
	archivedCustomer := e.customer("Archivado")
	noRole := e.customer("Sin rol", party.RoleCustomer, party.RoleSupplier)
	active := e.customer("Activo")
	mk := func(c party.Party, name string) project.Project {
		p := e.create(e.input(c.ID, name))
		e.mustArchive(p.ID, 1)
		return p
	}
	a, r, ok := mk(archivedCustomer, "Cliente archivado"), mk(noRole, "Cliente sin rol"), mk(active, "Cliente activo")
	if _, err := e.parties.Archive(ctx, e.co.Admin, archivedCustomer.ID, e.partyMet); err != nil {
		t.Fatal(err)
	}
	// Every project is archived, so the guard of projects lets the role go: the restore is what protects the customer afterwards.
	if err := parties.RemoveRole(ctx, e.co.Admin, noRole.ID, party.RoleCustomer, e.partyMet); err != nil {
		t.Fatal(err)
	}
	audits := len(e.auditActions())
	for name, p := range map[string]project.Project{"archived customer": a, "customer without the role": r} {
		if _, err := e.restoreProject(p.ID, 2); !errors.Is(err, project.ErrInvalidState) {
			t.Errorf("%s: %v, want ErrInvalidState", name, err)
		}
		if read, _ := e.svc.Get(ctx, e.co.Admin, p.ID); !read.Archived || read.Revision != 2 || read.Customer.ID != p.Customer.ID {
			t.Errorf("%s: a refused restore changed the project: %+v", name, read)
		}
	}
	if len(e.auditActions()) != audits {
		t.Fatalf("a refused restore wrote audit: %v", e.auditActions())
	}
	if got := e.mustRestore(ok.ID, 2); got.Project.Archived || got.Project.Customer.ID != active.ID {
		t.Fatalf("restore with an active customer = %+v", got.Project)
	}
	// Restoring the customer's role and the party lets the project back.
	if _, err := e.parties.Restore(ctx, e.co.Admin, archivedCustomer.ID, e.partyMet); err != nil {
		t.Fatal(err)
	}
	if got := e.mustRestore(a.ID, 2); got.Project.Archived || got.Project.Customer.ID != archivedCustomer.ID {
		t.Fatalf("restore after the customer came back = %+v", got.Project)
	}
}

// consumerCustomers is a customers port that answers what the test says for the one customer it names, to prove how the project
// consumes each answer without making a customer of another company reachable.
type consumerCustomers struct {
	project.Customers
	target uuid.UUID
	err    error
}

func (c consumerCustomers) RequireActiveCustomerInTx(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID) error {
	if partyID == c.target {
		return c.err
	}
	return c.Customers.RequireActiveCustomerInTx(ctx, tx, tenantID, partyID)
}

// T-004-B501 (004/US-7.3, DD-13): a customer that is not the company's is a 404, not a conflict that would confirm it exists.
func TestRestoreOfACustomerThatIsNotTheCompanysIsNotFound(t *testing.T) {
	e := newEnv(t)
	cust := e.customer("Ana")
	p := e.create(e.input(cust.ID, "Casa"))
	e.mustArchive(p.ID, 1)
	e = e.withDeps(func(d *project.Deps) {
		d.Customers = consumerCustomers{Customers: d.Customers, target: cust.ID, err: party.ErrNotFound}
	})
	if _, err := e.restoreProject(p.ID, 2); !errors.Is(err, project.ErrNotFound) {
		t.Fatalf("restore = %v, want ErrNotFound", err)
	}
	if read := e.revisionOf(p.ID); read != 2 {
		t.Fatalf("revision = %d", read)
	}
}

// T-004-B501 (004/US-7.2, FR-006, FR-011, P-5, DD-5): an archived project refuses every new change with a conflict that writes
// nothing (the correction, the move, a note, a file) and answers every read and the retirement of a file; restoring opens it
// again. It also refuses before it asks any guard of the commercial links, which a refused change must not move.
func TestArchivedProjectIsReadOnlyExceptForReadsAndRetiringFiles(t *testing.T) {
	links := &fakeLinks{}
	e, _, _ := newAttachmentEnv(t, func(d *project.Deps) { d.Links = links })
	ctx := context.Background()
	p, _ := e.base("Casa")
	next := e.customer("Otro")
	e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Currency: ptr("USD"), CurrencyChangeReason: ptr("Cambio de moneda")})
	e.mustAddNote(p.ID, "Antes de archivar")
	file := e.mustUpload(p.ID, filefixture.PDF())
	e.mustArchive(p.ID, e.revisionOf(p.ID))
	links.mu.Lock()
	links.checks, links.changes = 0, nil
	links.mu.Unlock()

	revision, notes, files, audits := e.revisionOf(p.ID), e.count("project_notes"), e.count("project_attachments"), len(e.auditActions())
	refused := map[string]func() error{
		"edit the name": func() error {
			_, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: revision, Name: ptr("Nuevo")})
			return err
		},
		"change the customer": func() error {
			_, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: revision, CustomerID: &next.ID})
			return err
		},
		"change the currency": func() error {
			_, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: revision, Currency: ptr("ARS"), CurrencyChangeReason: ptr("Tarde")})
			return err
		},
		"move the stage": func() error { _, err := e.move(p.ID, revision, e.stageID("Aprobado")); return err },
		"add a note":     func() error { _, err := e.addNote(p.ID, "Tarde"); return err },
		"upload a file":  func() error { _, err := e.upload(p.ID, filefixture.PDF()); return err },
	}
	for name, call := range refused {
		if err := call(); !errors.Is(err, project.ErrInvalidState) {
			t.Errorf("%s: %v, want ErrInvalidState", name, err)
		}
	}
	if e.revisionOf(p.ID) != revision || e.count("project_notes") != notes || e.count("project_attachments") != files || len(e.auditActions()) != audits ||
		e.count("project_currency_changes") != 1 {
		t.Fatal("a refused change wrote something")
	}
	if links.checks != 0 || len(links.changes) != 0 {
		t.Fatalf("the guards of the links ran %d times and 005 was asked %d times for a project that cannot change", links.checks, len(links.changes))
	}

	// What stays possible: every read, and the retirement of a file by its author or the administrator.
	if page, err := e.svc.Notes(ctx, e.co.Operator, p.ID, project.Paging{Limit: 20}); err != nil || len(page.Items) != 1 {
		t.Fatalf("notes: %+v, %v", page, err)
	}
	if page, err := e.svc.StageHistory(ctx, e.co.Operator, p.ID, project.Paging{Limit: 20}); err != nil || len(page.Items) != 1 {
		t.Fatalf("stage history: %+v, %v", page, err)
	}
	if page, err := e.svc.CurrencyHistory(ctx, e.co.Operator, p.ID, project.Paging{Limit: 20}); err != nil || len(page.Items) != 1 || page.Items[0].Reason != "Cambio de moneda" {
		t.Fatalf("currency history of an archived project: %+v, %v", page, err)
	}
	if got := e.list(e.co.Operator, p.ID, project.Paging{Limit: 20}, false); len(got.Items) != 1 {
		t.Fatalf("files: %+v", got)
	}
	if err := e.remove(e.co.Admin, p.ID, file.Attachment.ID); err != nil {
		t.Fatalf("retiring a file of an archived project: %v", err)
	}
	if e.revisionOf(p.ID) != revision {
		t.Fatal("retiring a file moved the revision of the project")
	}

	restored := e.mustRestore(p.ID, revision)
	if _, err := e.addNote(p.ID, "Otra vez"); err != nil {
		t.Fatalf("note after restoring: %v", err)
	}
	if _, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: restored.Project.Revision + 1, Name: ptr("Nuevo")}); err != nil {
		t.Fatalf("edit after restoring: %v", err)
	}
}

// T-004-B501 (004/DD-5, INV-17, FR-002): archiving and restoring leave the history of the identity alone: a customer fixed by a
// quote that was sent stays fixed after the round trip, the guard is asked again and not remembered, and a currency that goes back
// to the previous one is another effective change that 005 is asked to apply again, never a shortcut that revives a quote.
func TestIdentityGuardsSurviveTheArchiveRoundTrip(t *testing.T) {
	links := &fakeLinks{state: project.IdentityChangeState{HasEverSentQuote: true}, result: project.CurrencyChangeResult{SentQuotesInvalidated: true}}
	e := newEnv(t).withDeps(func(d *project.Deps) { d.Links = links })
	p, _ := e.base("Casa")
	next := e.customer("Otro")
	e.mustArchive(p.ID, 1)
	e.mustRestore(p.ID, 2)
	if _, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: 3, CustomerID: &next.ID}); !errors.Is(err, project.ErrInvalidState) {
		t.Fatalf("customer change after the round trip: %v, want ErrInvalidState", err)
	}
	usd := e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 3, Currency: ptr("USD"), CurrencyChangeReason: ptr("Se pacta en dólares")})
	if len(usd.Warnings) != 1 || usd.Warnings[0] != project.WarningSentQuotesInvalidated {
		t.Fatalf("warnings = %v", usd.Warnings)
	}
	back := e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 4, Currency: ptr("ARS"), CurrencyChangeReason: ptr("Era pesos")})
	if len(back.Warnings) != 1 || back.Warnings[0] != project.WarningSentQuotesInvalidated {
		t.Fatalf("warnings of the way back = %v", back.Warnings)
	}
	want := []project.CurrencyChangeInput{{FromCurrency: "ARS", ToCurrency: "USD", Reason: "Se pacta en dólares"}, {FromCurrency: "USD", ToCurrency: "ARS", Reason: "Era pesos"}}
	if len(links.changes) != 2 || links.changes[0] != want[0] || links.changes[1] != want[1] || e.count("project_currency_changes") != 2 {
		t.Fatalf("005 was asked %+v, %d events; want the two changes", links.changes, e.count("project_currency_changes"))
	}
}

// T-004-B502 (004/DD-5): a guard of the links that fails is its own error, never "no links", and when it fails nothing is written;
// the same for the call that recodes the quotes: the change of currency is refused whole.
func TestFailingLinksGuardsNeverBecomeNoLinks(t *testing.T) {
	boom := errors.New("005 is down")
	for name, links := range map[string]*fakeLinks{
		"the guard fails":    {checkErr: boom},
		"the recoding fails": {changeErr: boom},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t).withDeps(func(d *project.Deps) { d.Links = links })
			p, _ := e.base("Casa")
			audits := len(e.auditActions())
			if _, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Currency: ptr("USD"), CurrencyChangeReason: ptr("motivo")}); !errors.Is(err, boom) {
				t.Fatalf("err = %v, want the provider's error", err)
			}
			if read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID); read.Currency != "ARS" || read.Revision != 1 || e.count("project_currency_changes") != 0 || len(e.auditActions()) != audits {
				t.Fatalf("a failing provider left %+v", read)
			}
		})
	}
}

// T-004-B501 (004/US-1.8, P-3, DD-5): archiving the last project of a customer is what frees the role, and restoring one blocks it
// again; a balance of the ledger blocks the role whatever the archive says.
func TestArchiveFreesTheCustomerRoleAndRestoreBlocksItAgain(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ledger := &spyBalances{}
	parties := rolesEnv(e, ledger)
	cust := e.customer("Doble", party.RoleCustomer, party.RoleSupplier)
	p1, p2 := e.create(e.input(cust.ID, "Una")), e.create(e.input(cust.ID, "Otra"))
	remove := func() error { return parties.RemoveRole(ctx, e.co.Admin, cust.ID, party.RoleCustomer, e.partyMet) }
	if err := remove(); !errors.Is(err, party.ErrRoleInUse) {
		t.Fatalf("with two open projects: %v, want ErrRoleInUse", err)
	}
	e.mustArchive(p1.ID, 1)
	if err := remove(); !errors.Is(err, party.ErrRoleInUse) {
		t.Fatalf("with one project still not archived: %v, want ErrRoleInUse", err)
	}
	e.mustArchive(p2.ID, 1)
	ledger.balances = []party.Balance{{AmountCents: 1500, Currency: "ARS"}}
	var hasBalance *party.RoleHasBalanceError
	if err := remove(); !errors.As(err, &hasBalance) {
		t.Fatalf("archived but with a balance: %v, want RoleHasBalanceError", err)
	}
	e.mustRestore(p1.ID, 2)
	ledger.balances = nil
	if err := remove(); !errors.Is(err, party.ErrRoleInUse) {
		t.Fatalf("with a restored project: %v, want ErrRoleInUse", err)
	}
	e.mustArchive(p1.ID, 3)
	if err := remove(); err != nil {
		t.Fatalf("with everything archived and no balance: %v", err)
	}
}

// T-004-B501 (004/DD-4, INV-6, INV-7): two archives with the same revision both end archived with one write; an archive and a
// correction with the same revision leave exactly one winner and the other a conflict, with one revision step.
func TestConcurrentArchiveCommands(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	const n = 6
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := e.archiveProject(p.ID, 1)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("a concurrent archive of the same state failed: %v", err)
		}
	}
	if e.revisionOf(p.ID) != 2 || e.auditRowsOf("project.archived") != 1 {
		t.Fatalf("revision %d, audit %v: want one write", e.revisionOf(p.ID), e.auditActions())
	}

	q, _ := e.base("Otra")
	results := make(chan error, 2)
	var racers sync.WaitGroup
	for _, call := range []func() error{
		func() error { _, err := e.archiveProject(q.ID, 1); return err },
		func() error {
			_, err := e.patch(q.ID, project.ProjectChanges{ExpectedRevision: 1, Name: ptr("Corregida")})
			return err
		},
	} {
		racers.Add(1)
		go func() { defer racers.Done(); results <- call() }()
	}
	racers.Wait()
	close(results)
	won := 0
	for err := range results {
		switch {
		case err == nil:
			won++
		case !errors.Is(err, project.ErrInvalidState):
			t.Errorf("unexpected error: %v", err)
		}
	}
	if won != 1 || e.revisionOf(q.ID) != 2 {
		t.Fatalf("%d winners, revision %d, want 1 and 2", won, e.revisionOf(q.ID))
	}
}

// T-004-B501 (004/DD-4, FR-013): a restore takes the customer before the project, in the order of the design: with the customer's
// lock held elsewhere it waits and completes when it is released, with no deadlock.
func TestRestoreWaitsForTheCustomerLock(t *testing.T) {
	e := newEnv(t)
	p, cust := e.base("Casa")
	e.mustArchive(p.ID, 1)
	errs := holdRowLock(t, e.co.ID, `SELECT 1 FROM app.parties WHERE id = $1 FOR NO KEY UPDATE`, []any{cust.ID}, func(ctx context.Context) error {
		_, err := e.svc.Restore(ctx, e.co.Admin, p.ID, 2, e.meta)
		return err
	})
	if errs[0] != nil {
		t.Fatalf("Restore: %v", errs[0])
	}
	if read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID); read.Archived || read.Revision != 3 {
		t.Fatalf("project = %+v, want it restored", read)
	}
}

// T-004-B501 (004/DD-4, INV-3): archiving or restoring is atomic with its audit: when the audit fails nothing changes.
func TestArchiveAndRestoreRollBackWithTheirAudit(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	broken := newEnvOn(e, failingAudit{})
	if _, err := broken.archiveProject(p.ID, 1); err == nil {
		t.Fatal("archive succeeded with a failing audit")
	}
	if read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID); read.Archived || read.Revision != 1 {
		t.Fatalf("a failed archive left %+v", read)
	}
	e.mustArchive(p.ID, 1)
	if _, err := broken.restoreProject(p.ID, 2); err == nil {
		t.Fatal("restore succeeded with a failing audit")
	}
	if read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID); !read.Archived || read.Revision != 2 {
		t.Fatalf("a failed restore left %+v", read)
	}
}
