//go:build integration

package party_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type partyLabelQuerySpyTx struct {
	db.Tx
	queries int
}

type partyLabelCountingTx struct {
	db.Tx
	queries int
}

func (tx *partyLabelCountingTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	tx.queries++
	return tx.Tx.Query(ctx, sql, args...)
}

func (tx *partyLabelQuerySpyTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	tx.queries++
	return nil, errors.New("unexpected query")
}

// T-006-B107 (A20, A22): party labels include any role and archive state, while RLS hides another tenant.
func TestPartyLabelsInTx(t *testing.T) {
	e := newEnv(t)
	other := newEnv(t)
	active := e.create("Proveedor activo", []string{"11 4567-8901"}, "", party.RoleSupplier)
	archived := e.create("Tercero archivado", []string{"11 4567-8902"}, "", party.RoleCustomer)
	roleless := e.create("Sin rol", []string{"11 4567-8906"}, "", party.RoleCustomer)
	// The service never leaves a party without active roles, so that state is seeded directly.
	if _, err := pgtest.SuperuserPool(t).Exec(context.Background(),
		`UPDATE app.party_roles SET removed_at = now() WHERE tenant_id=$1 AND party_id=$2`, e.co.ID, roleless.ID); err != nil {
		t.Fatal(err)
	}
	roleRemoved := e.create("Rol quitado", []string{"11 4567-8907"}, "", party.RoleCustomer, party.RoleSupplier)
	foreign := other.create("Tercero ajeno", []string{"11 4567-8903"}, "", party.RoleSupplier)
	if _, err := e.svc.Archive(context.Background(), e.co.Admin, archived.ID, e.meta); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.RemoveRole(context.Background(), e.co.Admin, roleRemoved.ID, party.RoleCustomer, e.meta); err != nil {
		t.Fatal(err)
	}
	ids := []uuid.UUID{active.ID, archived.ID, roleless.ID, roleRemoved.ID, foreign.ID, uuid.New(), active.ID}
	for len(ids) < 1000 {
		ids = append(ids, uuid.New())
	}
	var labels []references.PartyLabel
	var queryCount int
	if err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		var err error
		spy := &partyLabelCountingTx{Tx: tx}
		labels, err = e.svc.PartyLabelsInTx(ctx, spy, e.co.ID, ids)
		queryCount = spy.queries
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(labels) != 4 {
		t.Fatalf("labels = %+v; want the four local parties, including a party with no roles", labels)
	}
	if queryCount != 1 {
		t.Fatalf("1000 party labels ran %d queries; want one batch query", queryCount)
	}
	zeroSpy := &partyLabelQuerySpyTx{}
	if empty, err := e.svc.PartyLabelsInTx(context.Background(), zeroSpy, e.co.ID, nil); err != nil || len(empty) != 0 || zeroSpy.queries != 0 {
		t.Fatalf("zero party labels = %v, %v after %d queries; want empty without query", empty, err, zeroSpy.queries)
	}
	if err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		spy := &partyLabelCountingTx{Tx: tx}
		single, err := e.svc.PartyLabelsInTx(ctx, spy, e.co.ID, []uuid.UUID{active.ID})
		if err == nil && (len(single) != 1 || single[0].ID != active.ID || spy.queries != 1) {
			err = errors.New("single party label did not use exactly one batch query")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	byID := map[uuid.UUID]references.PartyLabel{}
	for _, label := range labels {
		byID[label.ID] = label
	}
	if byID[active.ID].Name != "Proveedor activo" || byID[active.ID].Archived || !byID[archived.ID].Archived ||
		byID[roleless.ID].Name != "Sin rol" || byID[roleRemoved.ID].Name != "Rol quitado" {
		t.Fatalf("party labels = %+v", labels)
	}
}

// T-006-B107 (A22): oversized label batches are rejected before touching the supplied transaction.
func TestPartyLabelsOverLimitDoesNotQuery(t *testing.T) {
	e := newEnv(t)
	ids := make([]uuid.UUID, 1001)
	for i := range ids {
		ids[i] = uuid.New()
	}
	spy := &partyLabelQuerySpyTx{}
	if _, err := e.svc.PartyLabelsInTx(context.Background(), spy, e.co.ID, ids); !errors.Is(err, references.ErrTooManyLabelIDs) {
		t.Fatalf("PartyLabelsInTx(1001) = %v; want ErrTooManyLabelIDs", err)
	}
	if spy.queries != 0 {
		t.Fatalf("oversized party labels executed %d queries; want 0", spy.queries)
	}
}

func (e *env) requireActiveCustomer(id uuid.UUID) error {
	e.t.Helper()
	return testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return e.svc.RequireActiveCustomerInTx(ctx, tx, e.co.ID, id)
	})
}

// T-004-B102 (004/US-1.6, BR-04, DD-4): only a customer that is active can be given to new work, and which way it is not
// is told apart: a party that is not a customer of the company does not exist for the caller (404), one that is but was
// retired is a state conflict (409).
func TestRequireActiveCustomerInTx(t *testing.T) {
	e := newEnv(t)
	other := newEnv(t)
	customer := e.create("Cliente activo", []string{"11 4567-8901"}, "", party.RoleCustomer)
	supplierOnly := e.create("Solo proveedor", []string{"11 4567-8902"}, "", party.RoleSupplier)
	archived := e.create("Cliente archivado", []string{"11 4567-8903"}, "", party.RoleCustomer)
	roleRemoved := e.create("Cliente retirado", []string{"11 4567-8904"}, "", party.RoleCustomer, party.RoleSupplier)
	foreign := other.create("Cliente ajeno", []string{"11 4567-8905"}, "", party.RoleCustomer)
	if _, err := e.svc.Archive(context.Background(), e.co.Admin, archived.ID, e.meta); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.RemoveRole(context.Background(), e.co.Admin, roleRemoved.ID, party.RoleCustomer, e.meta); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		id   uuid.UUID
		want error
	}{
		{"active customer", customer.ID, nil},
		{"party that is not a customer", supplierOnly.ID, party.ErrNotFound},
		{"party of another company", foreign.ID, party.ErrNotFound},
		{"id that does not exist", uuid.New(), party.ErrNotFound},
		{"archived customer", archived.ID, party.ErrCustomerUnavailable},
		{"customer role removed", roleRemoved.ID, party.ErrCustomerUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := e.requireActiveCustomer(tc.id); !errors.Is(got, tc.want) {
				t.Fatalf("RequireActiveCustomerInTx = %v, want %v", got, tc.want)
			}
		})
	}
}

// T-004-B102 (004/DD-4, INV-3): the party and its customer role stay locked until the transaction ends, NO KEY UPDATE, so
// the archive and the removal of the role wait for the project that names them.
func TestRequireActiveCustomerInTxLocksPartyAndRole(t *testing.T) {
	e := newEnv(t)
	customer := e.create("Cliente", []string{"11 4567-8901"}, "", party.RoleCustomer, party.RoleSupplier)
	err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		if err := e.svc.RequireActiveCustomerInTx(ctx, tx, e.co.ID, customer.ID); err != nil {
			return err
		}
		for _, probe := range []string{
			`SELECT 1 FROM app.parties WHERE tenant_id = $1 AND id = $2 FOR NO KEY UPDATE NOWAIT`,
			`SELECT 1 FROM app.party_roles WHERE tenant_id = $1 AND party_id = $2 AND role = 'customer' FOR NO KEY UPDATE NOWAIT`,
		} {
			refused := testRunner(t).InTenantTx(ctx, e.co.ID, func(ctx context.Context, other db.Tx) error {
				_, err := other.Exec(ctx, probe, e.co.ID, customer.ID)
				return db.MapError(err)
			})
			if !errors.Is(refused, db.ErrUnavailable) { // 55P03 lock_not_available
				t.Errorf("%s: a second lock attempt returned %v, want it refused", probe, refused)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// T-004-B102 (004/FR-007, DD-7): the customers of a page come in one call, archived or retired ones included, and
// carry nothing but the reference.
func TestCustomerSummariesInTx(t *testing.T) {
	e := newEnv(t)
	other := newEnv(t)
	active := e.create("Beta activo", []string{"11 4567-8901"}, "", party.RoleCustomer)
	archived := e.create("Alfa archivado", []string{"11 4567-8902"}, "", party.RoleCustomer)
	retired := e.create("Gamma retirado", []string{"11 4567-8903"}, "", party.RoleCustomer, party.RoleSupplier)
	supplierOnly := e.create("Delta proveedor", []string{"11 4567-8904"}, "", party.RoleSupplier)
	foreign := other.create("Epsilon ajeno", []string{"11 4567-8905"}, "", party.RoleCustomer)
	if _, err := e.svc.Archive(context.Background(), e.co.Admin, archived.ID, e.meta); err != nil {
		t.Fatal(err)
	}
	e.clk.Advance(time.Minute)
	if err := e.svc.RemoveRole(context.Background(), e.co.Admin, retired.ID, party.RoleCustomer, e.meta); err != nil {
		t.Fatal(err)
	}
	var got []party.CustomerReference
	err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) (err error) {
		got, err = e.svc.CustomerSummariesInTx(ctx, tx, e.co.ID, []uuid.UUID{active.ID, archived.ID, retired.ID, supplierOnly.ID, foreign.ID, uuid.New()})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []party.CustomerReference{
		{ID: archived.ID, Name: "Alfa archivado", Archived: true, RoleActive: true},
		{ID: active.ID, Name: "Beta activo", Archived: false, RoleActive: true},
		{ID: retired.ID, Name: "Gamma retirado", Archived: false, RoleActive: false},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CustomerSummariesInTx = %+v, want %+v", got, want)
	}
}
