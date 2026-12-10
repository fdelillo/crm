//go:build integration

package project_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/google/uuid"
)

// base is a project of its own company with a customer, an address, a date and a description.
func (e *env) base(name string) (project.Project, party.Party) {
	e.t.Helper()
	cust := e.customer("Cliente de " + name)
	in := e.input(cust.ID, name)
	in.Address, in.EstimatedDeliveryDate, in.Description = ptr("Calle Falsa 123"), ptr("2026-06-01"), ptr("Detalle")
	return e.create(in), cust
}

func (e *env) searchNumbers(q string) []int64 {
	e.t.Helper()
	page, err := e.svc.List(context.Background(), e.co.Admin, project.ListFilter{Query: q, Archived: "include"})
	if err != nil {
		e.t.Fatal(err)
	}
	return numbersOf(page)
}

// T-004-B201 (US-1.2, FR-002, FR-013, INV-6): a correction saves the fields, moves the revision once, stamps the instant of
// the write and audits the names of the fields that changed, never their values.
func TestUpdateSavesTheCorrection(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa Pérez")
	e.advance()
	got := e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Name: ptr("  Casa Gómez "), Address: project.Patch[*string]{Set: true, Value: ptr("Otra calle 9")},
		EstimatedDeliveryDate: project.Patch[*string]{Set: true, Value: ptr("2026-07-15")}, Description: project.Patch[*string]{Set: true, Value: ptr("Nuevo detalle")}})
	pr := got.Project
	if pr.Name != "Casa Gómez" || *pr.Address != "Otra calle 9" || *pr.EstimatedDeliveryDate != "2026-07-15" || *pr.Description != "Nuevo detalle" || pr.Revision != 2 ||
		pr.Number != p.Number || pr.Currency != "ARS" || pr.Stage.ID != p.Stage.ID || pr.Customer.ID != p.Customer.ID {
		t.Fatalf("project = %+v", pr)
	}
	if !pr.UpdatedAt.Equal(e.clk.Now().Truncate(time.Microsecond)) || !pr.CreatedAt.Equal(p.CreatedAt) || len(got.Warnings) != 0 {
		t.Fatalf("updated_at = %v (clock %v), created_at = %v, warnings = %v", pr.UpdatedAt, e.clk.Now(), pr.CreatedAt, got.Warnings)
	}
	read, err := e.svc.Get(context.Background(), e.co.Operator, p.ID)
	if err != nil || read.Name != "Casa Gómez" || read.Revision != 2 {
		t.Fatalf("Get = %+v, %v", read, err)
	}
	if actions := e.auditActions(); countOf(actions, "project.updated") != 1 || countOf(actions, "project.currency_changed") != 0 {
		t.Fatalf("audit = %v, want one project.updated", actions)
	}
	var fields []string
	var data string
	if err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT data::text, ARRAY(SELECT jsonb_array_elements_text(data->'fields')) FROM app.audit_log WHERE action = 'project.updated'`).Scan(&data, &fields)
	}); err != nil {
		t.Fatal(err)
	}
	if strings.Join(fields, ",") != "name,address,estimated_delivery_date,description" || strings.Contains(data, "Gómez") || strings.Contains(data, "Otra calle") {
		t.Fatalf("audit data = %s (fields %v), want only the names of the fields", data, fields)
	}
}

// T-004-B201 (US-1.2, FR-007, DD-7): after a correction the list finds the project by what it is now and no longer by what
// it was: the search columns are rewritten with the fields they come from.
func TestUpdateRefreshesTheSearch(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa Pérez")
	other, _ := e.base("Taller Núñez")
	if got := e.searchNumbers("perez"); !equalInts(got, []int64{p.Number}) {
		t.Fatalf("before: %v", got)
	}
	e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Name: ptr("Quincho Gómez"), Address: project.Patch[*string]{Set: true, Value: ptr("Av. Ñandú 77")}})
	for q, want := range map[string][]int64{"perez": {}, "calle falsa": {other.Number}, "gomez": {p.Number}, "nandu": {p.Number}, "P-0001": {p.Number}, "0001": {p.Number}} {
		if got := e.searchNumbers(q); !equalInts(got, want) {
			t.Errorf("search %q = %v, want %v", q, got, want)
		}
	}
	// Clearing the address removes it from the search too.
	e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 2, Address: project.Patch[*string]{Set: true}})
	if got := e.searchNumbers("nandu"); len(got) != 0 {
		t.Errorf("search of a cleared address = %v", got)
	}
}

// T-004-B201 (US-1.2, DD-7, INV-3): the customer filter and the sheet follow a change of customer.
func TestUpdateChangesTheCustomer(t *testing.T) {
	e := newEnv(t)
	p, first := e.base("Casa")
	second := e.customer("Segundo")
	got := e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 1, CustomerID: &second.ID})
	if got.Project.Customer.ID != second.ID || got.Project.Customer.Name != "Segundo" || got.Project.Revision != 2 {
		t.Fatalf("project = %+v", got.Project)
	}
	for id, want := range map[uuid.UUID][]int64{first.ID: {}, second.ID: {p.Number}} {
		page, err := e.svc.List(context.Background(), e.co.Admin, project.ListFilter{CustomerID: &id})
		if err != nil || !equalInts(numbersOf(page), want) {
			t.Errorf("customer %s lists %v, %v, want %v", id, numbersOf(page), err, want)
		}
	}
	// The same customer again is nothing to change.
	again := e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 2, CustomerID: &second.ID})
	if again.Project.Revision != 2 {
		t.Fatalf("same customer moved the revision to %d", again.Project.Revision)
	}
}

// T-004-B201 (US-1.6, BR-04, INV-3): who can be given as the new customer, each refusal told apart, and nothing written.
func TestUpdateRequiresAnActiveCustomerOfTheCompany(t *testing.T) {
	e := newEnv(t)
	other := e.sibling()
	p, _ := e.base("Casa")
	archived := e.customer("Archivado")
	supplier := e.customer("Proveedor", party.RoleSupplier)
	foreign := other.customer("Ajeno")
	if _, err := e.parties.Archive(context.Background(), e.co.Admin, archived.ID, e.partyMet); err != nil {
		t.Fatal(err)
	}
	before := e.count("audit_log")
	for _, tc := range []struct {
		name string
		id   uuid.UUID
		want error
	}{
		{"archived customer", archived.ID, project.ErrInvalidState},
		{"party without the customer role", supplier.ID, project.ErrNotFound},
		{"customer of another company", foreign.ID, project.ErrNotFound},
		{"unknown id", uuid.New(), project.ErrNotFound},
	} {
		if _, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: 1, CustomerID: &tc.id}); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, err, tc.want)
		}
	}
	if read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID); read.Revision != 1 || e.count("audit_log") != before {
		t.Fatalf("revision %d and %d audits (before %d): a refused change must write nothing", read.Revision, e.count("audit_log"), before)
	}
}

// T-004-B201 (US-1.2, DD-5): a project whose customer was archived since can still be corrected, and its customer replaced.
func TestUpdateOfAProjectWhoseCustomerWasArchived(t *testing.T) {
	e := newEnv(t)
	p, cust := e.base("Casa")
	if _, err := e.parties.Archive(context.Background(), e.co.Admin, cust.ID, e.partyMet); err != nil {
		t.Fatal(err)
	}
	got := e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Name: ptr("Casa corregida")})
	if got.Project.Name != "Casa corregida" || !got.Project.Customer.Archived {
		t.Fatalf("project = %+v", got.Project)
	}
	next := e.customer("Nuevo cliente")
	got = e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 2, CustomerID: &next.ID})
	if got.Project.Customer.ID != next.ID || got.Project.Customer.Archived {
		t.Fatalf("customer = %+v", got.Project.Customer)
	}
}

// T-004-B201 (US-1.2, FR-001): absent keeps, null clears the optional ones, an empty text clears like null.
func TestUpdatePatchSemantics(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	got := e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Name: ptr("Solo el nombre")}).Project
	if got.Name != "Solo el nombre" || *got.Address != "Calle Falsa 123" || *got.EstimatedDeliveryDate != "2026-06-01" || *got.Description != "Detalle" {
		t.Fatalf("absent members must keep their value: %+v", got)
	}
	got = e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 2, Address: project.Patch[*string]{Set: true}, EstimatedDeliveryDate: project.Patch[*string]{Set: true},
		Description: project.Patch[*string]{Set: true, Value: ptr("   ")}}).Project
	if got.Address != nil || got.EstimatedDeliveryDate != nil || got.Description != nil || got.Name != "Solo el nombre" || got.Revision != 3 {
		t.Fatalf("null and blank must clear: %+v", got)
	}
	// Clearing what is already clear is nothing to change.
	if again := e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 3, Address: project.Patch[*string]{Set: true}}).Project; again.Revision != 3 {
		t.Fatalf("revision = %d", again.Revision)
	}
	// A correction with nothing but the revision is not a correction.
	if _, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: 3}); !errors.Is(err, project.ErrMalformedChanges) {
		t.Fatalf("empty correction: %v, want ErrMalformedChanges", err)
	}
}

// T-004-B201 (INV-6, BR-09): the same values again move nothing: same revision, same updated_at, no audit.
func TestUpdateWithTheSameValuesIsANoOp(t *testing.T) {
	e := newEnv(t)
	p, cust := e.base("Casa")
	e.advance()
	before := e.auditActions()
	got := e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Name: ptr("  Casa  "), CustomerID: &cust.ID, Currency: ptr("ARS"),
		Address: project.Patch[*string]{Set: true, Value: ptr("Calle Falsa 123")}, EstimatedDeliveryDate: project.Patch[*string]{Set: true, Value: ptr("2026-06-01")},
		Description: project.Patch[*string]{Set: true, Value: ptr("Detalle")}})
	if got.Project.Revision != 1 || !got.Project.UpdatedAt.Equal(p.UpdatedAt) || len(got.Warnings) != 0 || len(e.auditActions()) != len(before) {
		t.Fatalf("revision %d, updated_at %v (was %v), audits %d (was %d)", got.Project.Revision, got.Project.UpdatedAt, p.UpdatedAt, len(e.auditActions()), len(before))
	}
}

// T-004-B201 (US-1.2, FR-013, INV-7): an old revision is refused before anything is overwritten, and two corrections from
// the same revision leave one winner and one conflict, with one audit.
func TestUpdateWithAnOldRevisionConflicts(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Name: ptr("Primera")})
	if _, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Name: ptr("Vieja")}); !errors.Is(err, project.ErrInvalidState) {
		t.Fatalf("stale revision: %v, want ErrInvalidState", err)
	}
	// Even the same values are refused with an old revision: the caller has not seen the current state.
	if _, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Name: ptr("Primera")}); !errors.Is(err, project.ErrInvalidState) {
		t.Fatalf("stale revision with the same values: %v, want ErrInvalidState", err)
	}
	if _, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: 99, Name: ptr("Futura")}); !errors.Is(err, project.ErrInvalidState) {
		t.Fatalf("future revision: %v, want ErrInvalidState", err)
	}
	read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID)
	if read.Name != "Primera" || read.Revision != 2 {
		t.Fatalf("project = %+v", read)
	}

	const n = 8
	results := make(chan error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: 2, Description: project.Patch[*string]{Set: true, Value: ptr(fmt.Sprintf("Escritura %d", i))}})
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	won, conflicts := 0, 0
	for err := range results {
		switch {
		case err == nil:
			won++
		case errors.Is(err, project.ErrInvalidState):
			conflicts++
		default:
			t.Errorf("unexpected error: %v", err)
		}
	}
	if won != 1 || conflicts != n-1 {
		t.Fatalf("%d won and %d conflicted, want 1 and %d", won, conflicts, n-1)
	}
	if read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID); read.Revision != 3 || countOf(e.auditActions(), "project.updated") != 2 {
		t.Fatalf("revision %d, %d audits, want 3 and 2", read.Revision, countOf(e.auditActions(), "project.updated"))
	}
}

// T-004-B201 (FR-001, FR-014, DD-8): every problem of the fields comes back at once, with the contract's path and code,
// before the project is read, and nothing is written.
func TestUpdateReportsEveryInvalidField(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	bad := project.ProjectChanges{ExpectedRevision: 1, Name: ptr("   "), Currency: ptr("EUR"),
		Address: project.Patch[*string]{Set: true, Value: ptr(strings.Repeat("a", 301))}, Description: project.Patch[*string]{Set: true, Value: ptr(strings.Repeat("d", 2001))},
		EstimatedDeliveryDate: project.Patch[*string]{Set: true, Value: ptr("31/12/2026")}, CurrencyChangeReason: ptr(strings.Repeat("r", 2001))}
	_, err := e.patch(p.ID, bad)
	var fields project.FieldErrors
	if !errors.As(err, &fields) {
		t.Fatalf("err = %v, want FieldErrors", err)
	}
	want := project.FieldErrors{"name": "required", "currency": "invalid_value", "address": "too_long", "description": "too_long",
		"estimated_delivery_date": "invalid_format", "currency_change_reason": "too_long"}
	if len(fields) != len(want) {
		t.Fatalf("fields = %v, want %v", fields, want)
	}
	for k, v := range want {
		if fields[k] != v {
			t.Errorf("%s = %q, want %q", k, fields[k], v)
		}
	}
	// The limits themselves are accepted.
	edge := project.ProjectChanges{ExpectedRevision: 1, Name: ptr(strings.Repeat("n", 120)), Address: project.Patch[*string]{Set: true, Value: ptr(strings.Repeat("a", 300))},
		Description: project.Patch[*string]{Set: true, Value: ptr(strings.Repeat("d", 2000))}}
	if _, err := e.patch(p.ID, edge); err != nil {
		t.Fatalf("limits: %v", err)
	}
	if _, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: 2, Name: ptr(strings.Repeat("n", 121))}); err == nil {
		t.Fatal("a name of 121 characters was accepted")
	}
}

// T-004-B201 (spec "archivado solo lectura"): an archived project is not edited.
func TestUpdateOfAnArchivedProjectIsRefused(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	e.exec(`UPDATE app.projects SET archived_at = now() WHERE id = $1`, p.ID)
	if _, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Name: ptr("Nuevo")}); !errors.Is(err, project.ErrInvalidState) {
		t.Fatalf("err = %v, want ErrInvalidState", err)
	}
}

// T-004-B201 (BR-01, INV-1, SC-003): a project of another company, an unknown one and a missing permission look as they should.
func TestUpdateIsScopedToTheCompany(t *testing.T) {
	e := newEnv(t)
	other := e.sibling()
	mine, _ := e.base("Mía")
	theirs, _ := other.base("Ajena")
	if _, err := e.patch(theirs.ID, project.ProjectChanges{ExpectedRevision: 1, Name: ptr("Robada")}); !errors.Is(err, project.ErrNotFound) {
		t.Fatalf("foreign project: %v, want ErrNotFound", err)
	}
	if _, err := e.patch(uuid.New(), project.ProjectChanges{ExpectedRevision: 1, Name: ptr("x")}); !errors.Is(err, project.ErrNotFound) {
		t.Fatalf("unknown project: %v, want ErrNotFound", err)
	}
	if read, _ := other.svc.Get(context.Background(), other.co.Admin, theirs.ID); read.Name != "Ajena" || read.Revision != 1 {
		t.Fatalf("the foreign project changed: %+v", read)
	}
	// The operator may correct projects too (projects.manage), and a principal with no such permission may not.
	if _, err := e.svc.Update(context.Background(), e.co.Operator, mine.ID, project.ProjectChanges{ExpectedRevision: 1, Name: ptr("Del operador")}, e.meta); err != nil {
		t.Fatalf("operator: %v", err)
	}
	nobody := authz.Principal{TenantID: e.co.ID, UserID: e.co.Admin.UserID, SessionID: uuid.New(), Role: authz.Role("none")}
	if _, err := e.svc.Update(context.Background(), nobody, mine.ID, project.ProjectChanges{ExpectedRevision: 2, Name: ptr("x")}, e.meta); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("no permission: %v, want ErrForbidden", err)
	}
}

// T-004-B201/B202 (P-3, DD-5, FR-016): the customer is fixed by a quote that was ever sent or by committed links; the currency
// only by committed links. A refusal is a conflict that writes nothing.
func TestUpdateCustomerAndCurrencyGuards(t *testing.T) {
	for _, tc := range []struct {
		name            string
		state           project.IdentityChangeState
		customerBlocked bool
		currencyBlocked bool
	}{
		{"nothing sent, no links", project.IdentityChangeState{}, false, false},
		{"a quote was sent", project.IdentityChangeState{HasEverSentQuote: true}, true, false},
		{"committed links", project.IdentityChangeState{HasCommittedLinks: true}, true, true},
		{"sent and committed", project.IdentityChangeState{HasEverSentQuote: true, HasCommittedLinks: true}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			links := &fakeLinks{state: tc.state}
			e := newEnv(t)
			e = e.withDeps(func(d *project.Deps) { d.Links = links })
			p, _ := e.base("Casa")
			next := e.customer("Otro")
			_, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: 1, CustomerID: &next.ID})
			if blocked := errors.Is(err, project.ErrInvalidState); blocked != tc.customerBlocked || (!blocked && err != nil) {
				t.Errorf("customer change: %v, blocked want %v", err, tc.customerBlocked)
			}
			revision := int64(1)
			if !tc.customerBlocked {
				revision = 2
			}
			_, err = e.patch(p.ID, project.ProjectChanges{ExpectedRevision: revision, Currency: ptr("USD"), CurrencyChangeReason: ptr("Se pacta en dólares")})
			if blocked := errors.Is(err, project.ErrInvalidState); blocked != tc.currencyBlocked || (!blocked && err != nil) {
				t.Errorf("currency change: %v, blocked want %v", err, tc.currencyBlocked)
			}
			if tc.currencyBlocked && (e.count("project_currency_changes") != 0 || len(links.changes) != 0) {
				t.Errorf("a refused currency change left %d history rows and %d calls to 005", e.count("project_currency_changes"), len(links.changes))
			}
			if tc.customerBlocked {
				if read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID); read.Customer.ID == next.ID {
					t.Error("the customer changed even though it was refused")
				}
			}
		})
	}
	// Only a change of customer or currency asks the guard: a rename never does.
	links := &fakeLinks{state: project.IdentityChangeState{HasEverSentQuote: true, HasCommittedLinks: true}}
	e := newEnv(t).withDeps(func(d *project.Deps) { d.Links = links })
	p, _ := e.base("Casa")
	e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Name: ptr("Solo nombre")})
	if links.checks != 0 {
		t.Fatalf("a rename asked the guard %d times", links.checks)
	}
	// A guard that fails is not "no links": the change is refused and nothing is written.
	boom := errors.New("005 is down")
	failing := &fakeLinks{checkErr: boom}
	e = newEnv(t).withDeps(func(d *project.Deps) { d.Links = failing })
	p, _ = e.base("Casa")
	next := e.customer("Otro")
	if _, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: 1, CustomerID: &next.ID}); !errors.Is(err, boom) {
		t.Fatalf("failing guard: %v, want the guard's error", err)
	}
	if read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID); read.Revision != 1 {
		t.Fatalf("revision = %d after a failing guard", read.Revision)
	}
}

// T-004-B201/B202 (FR-016, DD-5, S-3): an effective change of currency needs a reason, keeps the previous and the new currency,
// the author and the instant in an append-only history, and the reason never reaches the audit.
func TestUpdateChangesTheCurrencyWithItsReason(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	e.advance()
	const reason = "El cliente paga en dólares MOTIVO-SECRETO"
	got := e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Currency: ptr("USD"), CurrencyChangeReason: ptr("  " + reason + "  ")})
	if got.Project.Currency != "USD" || got.Project.Revision != 2 || len(got.Warnings) != 0 {
		t.Fatalf("project = %+v warnings %v", got.Project, got.Warnings)
	}
	page, err := e.svc.CurrencyHistory(context.Background(), e.co.Operator, p.ID, project.Paging{Limit: 20})
	if err != nil || len(page.Items) != 1 || page.HasMore {
		t.Fatalf("history = %+v, %v", page, err)
	}
	h := page.Items[0]
	if h.From != "ARS" || h.To != "USD" || h.Reason != reason || h.ProjectRevision != 2 || h.ProjectID != p.ID || h.Author.ID != e.co.Admin.UserID ||
		h.Author.Name != "Usuario" || !h.CreatedAt.Equal(e.clk.Now().Truncate(time.Microsecond)) {
		t.Fatalf("event = %+v", h)
	}
	actions := e.auditActions()
	if countOf(actions, "project.currency_changed") != 1 || countOf(actions, "project.updated") != 0 {
		t.Fatalf("audit = %v, want only project.currency_changed for a change of currency alone", actions)
	}
	var data string
	if err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT string_agg(data::text, ' ') FROM app.audit_log WHERE action LIKE 'project.%' AND action <> 'project.created'`).Scan(&data)
	}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"from_currency"`, `"to_currency"`, `"currency_change_id"`} {
		if !strings.Contains(data, want) {
			t.Errorf("audit data %s misses %s", data, want)
		}
	}
	if strings.Contains(data, "MOTIVO") {
		t.Fatalf("the reason reached the audit: %s", data)
	}
	// Back to the previous currency is another effective change, with its own event.
	e.advance()
	e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 2, Currency: ptr("ARS"), CurrencyChangeReason: ptr("Error de carga")})
	page, _ = e.svc.CurrencyHistory(context.Background(), e.co.Admin, p.ID, project.Paging{Limit: 20})
	if len(page.Items) != 2 || page.Items[0].To != "ARS" || page.Items[0].ProjectRevision != 3 || page.Items[1].To != "USD" {
		t.Fatalf("history = %+v, want newest first", page.Items)
	}
}

// T-004-B201/B202 (FR-016, DD-5): the reason is required and bounded, and only an effective change of currency takes one.
func TestUpdateCurrencyReasonRules(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	for _, tc := range []struct {
		name string
		ch   project.ProjectChanges
		want project.FieldErrors
	}{
		{"missing reason", project.ProjectChanges{Currency: ptr("USD")}, project.FieldErrors{"currency_change_reason": "required"}},
		{"blank reason", project.ProjectChanges{Currency: ptr("USD"), CurrencyChangeReason: ptr("   ")}, project.FieldErrors{"currency_change_reason": "required"}},
		{"reason over the limit", project.ProjectChanges{Currency: ptr("USD"), CurrencyChangeReason: ptr(strings.Repeat("r", 2001))}, project.FieldErrors{"currency_change_reason": "too_long"}},
		{"reason with the same currency", project.ProjectChanges{Currency: ptr("ARS"), CurrencyChangeReason: ptr("motivo")}, project.FieldErrors{"currency_change_reason": "invalid_value"}},
		{"reason alone", project.ProjectChanges{CurrencyChangeReason: ptr("motivo")}, project.FieldErrors{"currency_change_reason": "invalid_value"}},
		{"reason with another field changing", project.ProjectChanges{Name: ptr("Otro nombre"), CurrencyChangeReason: ptr("motivo")}, project.FieldErrors{"currency_change_reason": "invalid_value"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.ch.ExpectedRevision = 1
			_, err := e.patch(p.ID, tc.ch)
			var got project.FieldErrors
			if !errors.As(err, &got) || len(got) != len(tc.want) || got["currency_change_reason"] != tc.want["currency_change_reason"] {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID); read.Revision != 1 || read.Name != "Casa" || read.Currency != "ARS" || e.count("project_currency_changes") != 0 {
				t.Fatalf("a rejected correction changed something: %+v", read)
			}
		})
	}
	edge := e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Currency: ptr("USD"), CurrencyChangeReason: ptr(strings.Repeat("r", 2000))})
	if edge.Project.Currency != "USD" {
		t.Fatalf("reason of exactly 2000 characters: %+v", edge.Project)
	}
}

// T-004-B201/B202 (DD-5, FR-016): 005 recodes the quotes in the same transaction and its answer becomes the warnings; with a
// failure of 005, of the history or of the audit nothing at all is saved.
func TestUpdateCurrencyChangeIsOneTransaction(t *testing.T) {
	links := &fakeLinks{result: project.CurrencyChangeResult{DraftsChanged: true, SentQuotesInvalidated: true}}
	e := newEnv(t).withDeps(func(d *project.Deps) { d.Links = links })
	p, _ := e.base("Casa")
	got := e.mustPatch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Currency: ptr("USD"), CurrencyChangeReason: ptr("motivo")})
	if len(got.Warnings) != 2 || got.Warnings[0] != project.WarningDraftQuotesCurrencyChanged || got.Warnings[1] != project.WarningSentQuotesInvalidated {
		t.Fatalf("warnings = %v", got.Warnings)
	}
	if len(links.changes) != 1 || links.changes[0] != (project.CurrencyChangeInput{FromCurrency: "ARS", ToCurrency: "USD", Reason: "motivo"}) || !links.changeTxSet {
		t.Fatalf("005 was asked %+v", links.changes)
	}
	boom := errors.New("005 failed")
	for name, rig := range map[string]func(t *testing.T) (*env, func() *env){
		"005 fails": func(t *testing.T) (*env, func() *env) {
			l := &fakeLinks{changeErr: boom}
			e := newEnv(t).withDeps(func(d *project.Deps) { d.Links = l })
			return e, func() *env { return e }
		},
		"the audit fails": func(t *testing.T) (*env, func() *env) {
			e := newEnv(t)
			return e, func() *env { return newEnvOn(e, failingAudit{}) }
		},
	} {
		t.Run(name, func(t *testing.T) {
			base, svc := rig(t)
			p, _ := base.base("Casa")
			before := base.auditActions()
			if _, err := svc().patch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Currency: ptr("USD"), CurrencyChangeReason: ptr("motivo")}); err == nil {
				t.Fatal("the change succeeded")
			}
			read, _ := base.svc.Get(context.Background(), base.co.Admin, p.ID)
			if read.Currency != "ARS" || read.Revision != 1 || base.count("project_currency_changes") != 0 || len(base.auditActions()) != len(before) {
				t.Fatalf("project %+v, %d events, %d audits (before %d): everything must roll back", read, base.count("project_currency_changes"), len(base.auditActions()), len(before))
			}
		})
	}
}

// T-004-B201/B202 (FR-016, INV-6, INV-7): two currency changes from the same revision leave one event, one new currency, one
// revision step, and the loser a conflict; a stale revision after a change is a conflict that writes no history.
func TestConcurrentCurrencyChangesLeaveOneEvent(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	const n = 6
	results := make(chan error, n)
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Currency: ptr("USD"), CurrencyChangeReason: ptr("motivo")})
			results <- err
		}()
	}
	wg.Wait()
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
	read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID)
	if won != 1 || e.count("project_currency_changes") != 1 || read.Revision != 2 || read.Currency != "USD" {
		t.Fatalf("%d won, %d events, revision %d, currency %s, want 1, 1, 2, USD", won, e.count("project_currency_changes"), read.Revision, read.Currency)
	}
	if _, err := e.patch(p.ID, project.ProjectChanges{ExpectedRevision: 1, Currency: ptr("ARS"), CurrencyChangeReason: ptr("tarde")}); !errors.Is(err, project.ErrInvalidState) || e.count("project_currency_changes") != 1 {
		t.Fatalf("stale change: %v, %d events", err, e.count("project_currency_changes"))
	}
}

// T-004-B201 (FR-013, DD-4): a change of customer takes the customer first and the project after, in the order of the design:
// with the customer's lock held elsewhere the correction waits, and it completes when released, with no deadlock.
func TestUpdateOfTheCustomerWaitsForTheCustomerLock(t *testing.T) {
	e := newEnv(t)
	p, _ := e.base("Casa")
	next := e.customer("Otro")
	errs := holdRowLock(t, e.co.ID, `SELECT 1 FROM app.parties WHERE id = $1 FOR NO KEY UPDATE`, []any{next.ID}, func(ctx context.Context) error {
		_, err := e.svc.Update(ctx, e.co.Admin, p.ID, project.ProjectChanges{ExpectedRevision: 1, CustomerID: &next.ID}, e.meta)
		return err
	})
	if errs[0] != nil {
		t.Fatalf("Update: %v", errs[0])
	}
	if read, _ := e.svc.Get(context.Background(), e.co.Admin, p.ID); read.Customer.ID != next.ID || read.Revision != 2 {
		t.Fatalf("project = %+v, want the new customer", read)
	}
}
