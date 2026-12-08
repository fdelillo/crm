//go:build integration

package party_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

func (e *env) archive(who authz.Principal, id uuid.UUID) (party.Party, error) {
	return e.svc.Archive(context.Background(), who, id, e.meta)
}

func (e *env) restore(who authz.Principal, id uuid.UUID) (party.Party, error) {
	return e.svc.Restore(context.Background(), who, id, e.meta)
}

// partyTimes reads archived_at and updated_at of a party straight from the table.
func partyTimes(t *testing.T, tenantID, id uuid.UUID) (archivedAt *time.Time, updatedAt time.Time) {
	t.Helper()
	err := testRunner(t).InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT archived_at, updated_at FROM app.parties WHERE tenant_id = $1 AND id = $2`, tenantID, id).Scan(&archivedAt, &updatedAt)
	})
	if err != nil {
		t.Fatal(err)
	}
	return archivedAt, updatedAt
}

// T-003-B701 (Historia 5, 003/FR-006, DD-3, INV-10): archiving takes the party out of the default list, stamps archived_at and
// updated_at with the clock, audits party.archived with an empty data, and restoring brings it back with party.restored.
func TestArchiveAndRestoreAParty(t *testing.T) {
	e := newEnv(t)
	p := e.create("Juan Pérez", []string{"11 4567-8901"}, "", party.RoleCustomer)
	e.create("Otra Persona", []string{"11 4567-0002"}, "", party.RoleCustomer)

	before := e.audit()
	e.clk.Advance(time.Hour)
	archivedAtInstant := e.clk.Now()
	got, err := e.archive(e.co.Admin, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Archived || !got.UpdatedAt.Equal(archivedAtInstant) {
		t.Fatalf("archived party = archived %v updated %s, want true at %s", got.Archived, got.UpdatedAt, archivedAtInstant)
	}
	at, updated := partyTimes(t, e.co.ID, p.ID)
	if at == nil || !at.Equal(archivedAtInstant) || !updated.Equal(archivedAtInstant) {
		t.Fatalf("stored archived_at %v updated_at %s, want %s", at, updated, archivedAtInstant)
	}
	equal(t, "default list", names(e.list(e.co.Admin, party.ListFilter{})), []string{"Otra Persona"})
	equal(t, "list with archived", names(e.list(e.co.Admin, party.ListFilter{IncludeArchived: true})), []string{"Juan Pérez", "Otra Persona"})
	e.wantAudit(before, e.co.Admin, "party.archived", p.ID, map[string]any{})

	before = e.audit()
	e.clk.Advance(time.Hour)
	restoredInstant := e.clk.Now()
	got, err = e.restore(e.co.Admin, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Archived || !got.UpdatedAt.Equal(restoredInstant) {
		t.Fatalf("restored party = archived %v updated %s, want false at %s", got.Archived, got.UpdatedAt, restoredInstant)
	}
	at, updated = partyTimes(t, e.co.ID, p.ID)
	if at != nil || !updated.Equal(restoredInstant) {
		t.Fatalf("stored archived_at %v updated_at %s, want nil and %s", at, updated, restoredInstant)
	}
	equal(t, "default list", names(e.list(e.co.Admin, party.ListFilter{})), []string{"Juan Pérez", "Otra Persona"})
	e.wantAudit(before, e.co.Admin, "party.restored", p.ID, map[string]any{})
}

// T-003-B701 (003/INV-10): archiving an archived party and restoring an active one write nothing, audit nothing and keep
// updated_at, for the administrator and for the operator; the party is answered as it is.
func TestArchiveAndRestoreWithNothingToChangeWriteNothing(t *testing.T) {
	e := newEnv(t)
	active := e.create("Activa", []string{"11 4567-0001"}, "", party.RoleCustomer)
	archived := e.create("Archivada", []string{"11 4567-0002"}, "", party.RoleCustomer)
	if _, err := e.archive(e.co.Admin, archived.ID); err != nil {
		t.Fatal(err)
	}
	e.assertNothingChanged(func() {
		for _, who := range []authz.Principal{e.co.Admin, e.co.Operator} {
			got, err := e.archive(who, archived.ID)
			if err != nil || !got.Archived {
				t.Fatalf("Archive of an archived party = %+v, %v", got, err)
			}
			got, err = e.restore(who, active.ID)
			if err != nil || got.Archived {
				t.Fatalf("Restore of an active party = %+v, %v", got, err)
			}
		}
	})
}

// T-003-B701 (Historia 5, 003/DD-3): an archived party shows in the possible duplicates with Archived true.
func TestArchivedPartyIsStillAPossibleDuplicate(t *testing.T) {
	e := newEnv(t)
	p := e.create("Archivada", []string{"11 4567-8901"}, "", party.RoleCustomer)
	if _, err := e.archive(e.co.Admin, p.ID); err != nil {
		t.Fatal(err)
	}
	got, err := e.svc.FindPossibleDuplicates(context.Background(), e.co.Admin, party.DuplicateProbe{Phones: []string{"11 4567-8901"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Matches) != 1 || got.Matches[0].Party.ID != p.ID || !got.Matches[0].Party.Archived {
		t.Fatalf("duplicates = %+v, want the archived party flagged Archived", got)
	}
}

// T-003-B701 (003/DD-3): an archived party can be edited and take or lose roles, and stays archived.
func TestArchivedPartyIsStillEditableAndKeepsItsArchive(t *testing.T) {
	e := newEnv(t)
	p := e.create("Archivada", []string{"11 4567-8901"}, "", party.RoleCustomer, party.RoleSupplier)
	if _, err := e.archive(e.co.Admin, p.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := e.update(e.co.Admin, p.ID, party.Changes{Notes: party.Patch[*string]{Set: true, Value: ptr("nota")}}); err != nil || !got.Archived {
		t.Fatalf("Update = %+v, %v", got, err)
	}
	if got, err := e.assign(e.co.Admin, p.ID, party.RoleEmployee, party.RoleData{}); err != nil || !got.Archived {
		t.Fatalf("AssignRole = %+v, %v", got, err)
	}
	if err := e.remove(e.co.Admin, p.ID, party.RoleSupplier); err != nil {
		t.Fatalf("RemoveRole: %v", err)
	}
	if at, _ := partyTimes(t, e.co.ID, p.ID); at == nil {
		t.Fatal("the party is no longer archived")
	}
}

// T-003-B701 (003/FR-009, DD-5, P-1, INV-6): the operator archives only a party whose active roles it can all retire, the
// roles it cannot see included; a party it cannot see at all is ErrNotFound. Nothing is written when it is refused.
// Mutation: deciding with the visible roles only (or any role) lets the operator archive customer + employee, and fails here.
func TestArchiveAndRestoreAsOperatorFollowTheRetireRuleOfEveryRole(t *testing.T) {
	cases := []struct {
		name  string
		roles []party.Role
		want  error
	}{
		{"pure customer", []party.Role{party.RoleCustomer}, nil},
		{"pure supplier", []party.Role{party.RoleSupplier}, authz.ErrForbidden},
		{"customer and supplier", []party.Role{party.RoleCustomer, party.RoleSupplier}, authz.ErrForbidden},
		{"customer and employee (the employee is hidden)", []party.Role{party.RoleCustomer, party.RoleEmployee}, authz.ErrForbidden},
		{"pure employee", []party.Role{party.RoleEmployee}, party.ErrNotFound},
		{"pure partner", []party.Role{party.RolePartner}, party.ErrNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			p := e.create("Tercero", []string{"11 4567-8901"}, "", tc.roles...)
			e.clk.Advance(time.Hour)
			_, err := e.archive(e.co.Operator, p.ID)
			if !errors.Is(err, tc.want) {
				t.Fatalf("Archive error = %v, want %v", err, tc.want)
			}
			if at, _ := partyTimes(t, e.co.ID, p.ID); (at != nil) != (tc.want == nil) {
				t.Fatalf("archived_at set = %v after Archive error %v", at != nil, err)
			}
			if tc.want != nil { // the operator could not archive it: the administrator does, so there is something to restore
				if _, err := e.archive(e.co.Admin, p.ID); err != nil {
					t.Fatal(err)
				}
			}
			stamp := storedParties(t, e.co.ID)
			_, err = e.restore(e.co.Operator, p.ID)
			if !errors.Is(err, tc.want) {
				t.Fatalf("Restore error = %v, want %v", err, tc.want)
			}
			if tc.want != nil && storedParties(t, e.co.ID) != stamp {
				t.Fatal("a refused Restore changed the party")
			}
			if at, _ := partyTimes(t, e.co.ID, p.ID); (at == nil) != (tc.want == nil) {
				t.Fatalf("archived_at nil = %v after Restore error %v", at == nil, err)
			}
		})
	}
}

// T-003-B701 (003/INV-3): archiving deletes nothing: the party, its roles and its phones are still in the tables.
func TestArchiveKeepsEveryRow(t *testing.T) {
	e := newEnv(t)
	p := e.create("Conservada", []string{"11 4567-8901", "11 4567-8902"}, "conservada@example.test", party.RoleCustomer, party.RoleSupplier)
	before := storedParties(t, e.co.ID)
	e.clk.Advance(time.Hour)
	if _, err := e.archive(e.co.Admin, p.ID); err != nil {
		t.Fatal(err)
	}
	var parties, roles, phones int
	err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.parties WHERE tenant_id = $1 AND id = $2`, e.co.ID, p.ID).Scan(&parties); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.party_roles WHERE tenant_id = $1 AND party_id = $2 AND removed_at IS NULL`, e.co.ID, p.ID).Scan(&roles); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.party_phones WHERE tenant_id = $1 AND party_id = $2`, e.co.ID, p.ID).Scan(&phones)
	})
	if err != nil {
		t.Fatal(err)
	}
	if parties != 1 || roles != 2 || phones != 2 {
		t.Fatalf("rows = %d parties, %d roles, %d phones, want 1, 2, 2", parties, roles, phones)
	}
	if storedParties(t, e.co.ID) == before {
		t.Fatal("the archive changed nothing")
	}
}

// T-003-B701 (003/INV-7, INV-10): two archives of the same party that overlap leave exactly one party.archived row: the second
// one waits for the party lock, then reads the party archived and writes nothing.
// Mutation: without LockParty both read it active, both wait at the UPDATE (the blocked count is the same) and both audit, so the
// table has two rows and the test fails.
func TestConcurrentArchivesAuditOnce(t *testing.T) {
	e := newEnv(t)
	p := e.create("Espera", []string{"11 4567-8901"}, "", party.RoleCustomer)
	before := e.audit()
	archive := func(who authz.Principal) func(context.Context) error {
		return func(ctx context.Context) error {
			_, err := e.svc.Archive(ctx, who, p.ID, e.meta)
			return err
		}
	}
	holdPartyLock(t, e.co.ID, p.ID, archive(e.co.Admin), archive(e.co.Operator))
	if at, _ := partyTimes(t, e.co.ID, p.ID); at == nil {
		t.Fatal("archived_at not set after the lock was released")
	}
	after := e.audit()
	if len(after)-len(before) != 1 || after[len(after)-1].Action != "party.archived" {
		t.Fatalf("audit rows: %d before, %d after, want exactly one party.archived more", len(before), len(after))
	}
}

// T-003-B701 (003/INV-9): the audit of an archive and a restore carries an empty data: no name, phone, email or document.
func TestArchiveAuditCarriesNoPersonalData(t *testing.T) {
	e := newEnv(t)
	p := e.create("Datos Personales", []string{"11 4567-8901"}, "datos@example.test", party.RoleCustomer)
	if _, err := e.archive(e.co.Admin, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.restore(e.co.Admin, p.ID); err != nil {
		t.Fatal(err)
	}
	rows := e.audit()
	for _, r := range rows[len(rows)-2:] {
		if len(r.Data) != 0 {
			t.Fatalf("audit %s data = %v, want empty", r.Action, r.Data)
		}
	}
}

// T-003-B701 (003/INV-9, DD-14): when the audit fails the archive is undone.
func TestArchiveUndoneWhenAuditFails(t *testing.T) {
	e := newEnv(t)
	p := e.create("Deshecha", []string{"11 4567-8901"}, "", party.RoleCustomer)
	failing := newServiceWith(t, e.clk, failingRecorder{err: errors.New("audit down")}, party.NoLedgers{})
	if _, err := failing.Archive(context.Background(), e.co.Admin, p.ID, e.meta); err == nil {
		t.Fatal("Archive succeeded with a failing audit")
	}
	if at, _ := partyTimes(t, e.co.ID, p.ID); at != nil {
		t.Fatal("the archive was not undone")
	}
}
