//go:build integration

package party_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func discardLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// roleRow is one row of party_roles as the test reads it from the table, removed ones included.
type roleRow struct {
	ID        uuid.UUID
	Role      string
	RemovedAt *time.Time
	PayCents  *int64
	Currency  *string
	Period    *string
	UpdatedAt time.Time
}

func readRoleRows(t *testing.T, tenantID, partyID uuid.UUID) map[string]roleRow {
	t.Helper()
	out := map[string]roleRow{}
	err := testRunner(t).InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, role, removed_at, reference_pay_cents, reference_pay_currency, reference_pay_period, updated_at
			FROM app.party_roles WHERE tenant_id = $1 AND party_id = $2`, tenantID, partyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var r roleRow
			if err := rows.Scan(&r.ID, &r.Role, &r.RemovedAt, &r.PayCents, &r.Currency, &r.Period, &r.UpdatedAt); err != nil {
				return err
			}
			out[r.Role] = r
		}
		return rows.Err()
	})
	if err != nil {
		t.Fatalf("read roles: %v", err)
	}
	return out
}

// activeRoles are the roles of the party that are not removed, in the order of the table of roles.
func activeRoles(t *testing.T, tenantID, partyID uuid.UUID) []party.Role {
	t.Helper()
	rows := readRoleRows(t, tenantID, partyID)
	var out []party.Role
	for _, r := range []party.Role{party.RoleCustomer, party.RoleSupplier, party.RoleEmployee, party.RolePartner} {
		if row, ok := rows[string(r)]; ok && row.RemovedAt == nil {
			out = append(out, r)
		}
	}
	return out
}

func (e *env) assign(who authz.Principal, id uuid.UUID, role party.Role, data party.RoleData) (party.Party, error) {
	return e.svc.AssignRole(context.Background(), who, id, role, data, e.meta)
}

func (e *env) remove(who authz.Principal, id uuid.UUID, role party.Role) error {
	return e.svc.RemoveRole(context.Background(), who, id, role, e.meta)
}

// dailyPay is 2.500.000 ARS per day, in cents.
func dailyPay() *party.ReferencePay {
	return &party.ReferencePay{Amount: party.Money{AmountCents: 250000000, Currency: "ARS"}, Period: party.PeriodDay}
}

func setPay(p *party.ReferencePay) party.RoleData {
	return party.RoleData{ReferencePay: party.Patch[*party.ReferencePay]{Set: true, Value: p}}
}

func referencePayOf(p party.Party, role party.Role) *party.ReferencePay {
	for _, r := range p.Roles {
		if r.Role == role {
			return r.ReferencePay
		}
	}
	return nil
}

// statementSpy counts what reaches the database: the transactions opened and the statements run in them.
type statementSpy struct {
	db.TxRunner
	transactions, statements atomic.Int32
}

func (s *statementSpy) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	s.transactions.Add(1)
	return s.TxRunner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		return fn(ctx, countingTx{Tx: tx, spy: s})
	})
}

func (s *statementSpy) InSystemTx(ctx context.Context, role db.SystemRole, fn func(context.Context, db.Tx) error) error {
	s.transactions.Add(1)
	return s.TxRunner.InSystemTx(ctx, role, fn)
}

// countingTx counts every kind of statement of a transaction.
type countingTx struct {
	db.Tx
	spy *statementSpy
}

func (c countingTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	c.spy.statements.Add(1)
	return c.Tx.Exec(ctx, sql, args...)
}

func (c countingTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	c.spy.statements.Add(1)
	return c.Tx.Query(ctx, sql, args...)
}

func (c countingTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	c.spy.statements.Add(1)
	return c.Tx.QueryRow(ctx, sql, args...)
}

// scriptedBalances is the RoleBalances substitute of spec 007: it answers what the test says and records the calls.
type scriptedBalances struct {
	balances []party.Balance
	err      error
	onCall   func(ctx context.Context, tx db.Tx)
	calls    atomic.Int32
	gotRole  atomic.Value // party.Role
}

func (s *scriptedBalances) NonZeroBalances(ctx context.Context, tx db.Tx, _, _ uuid.UUID, role party.Role) ([]party.Balance, error) {
	s.calls.Add(1)
	s.gotRole.Store(role)
	if s.onCall != nil {
		s.onCall(ctx, tx)
	}
	return s.balances, s.err
}

// failingRecorder is an audit.Recorder that always fails, to see that the operation is undone.
// partyUpdatedAt reads parties.updated_at straight from the table.
func partyUpdatedAt(t *testing.T, tenantID, id uuid.UUID) time.Time {
	t.Helper()
	var at time.Time
	err := testRunner(t).InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT updated_at FROM app.parties WHERE tenant_id = $1 AND id = $2`, tenantID, id).Scan(&at)
	})
	if err != nil {
		t.Fatalf("read parties.updated_at: %v", err)
	}
	return at
}

// wantPartyUpdatedAt checks that a role operation left parties.updated_at as it was: giving or taking a role is a change
// of the role row, not of the party (decision of 2026-12-08). The test moves the clock before the operation, so a
// write of updated_at would show.
func (e *env) wantPartyUpdatedAt(id uuid.UUID, want time.Time) {
	e.t.Helper()
	if got := partyUpdatedAt(e.t, e.co.ID, id); !got.Equal(want) {
		e.t.Fatalf("parties.updated_at = %s after a role operation, want %s (the role operations do not move it)", got, want)
	}
}

type failingRecorder struct{ err error }

func (f failingRecorder) Record(context.Context, db.Tx, audit.Entry) error { return f.err }

// T-003-B601 (Historia 3.2, 003/DD-5, DD-4): adding the customer role to a supplier keeps the role order and audits it,
// the same for the administrator and the operator.
// T-003-B701 (003/DD-4, Codex review of PR #104): and it does not move parties.updated_at.
func TestAssignRoleAddsCustomerToASupplier(t *testing.T) {
	for _, who := range []string{"admin", "operator"} {
		t.Run(who, func(t *testing.T) {
			e := newEnv(t)
			actor := map[string]authz.Principal{"admin": e.co.Admin, "operator": e.co.Operator}[who]
			p := e.create("Ferretería Sur", []string{"11 4567-0001"}, "", party.RoleSupplier)
			before, updatedAt := e.audit(), partyUpdatedAt(t, e.co.ID, p.ID)
			e.clk.Advance(time.Hour)
			got, err := e.assign(actor, p.ID, party.RoleCustomer, party.RoleData{})
			if err != nil {
				t.Fatal(err)
			}
			e.wantPartyUpdatedAt(p.ID, updatedAt)
			equal(t, "roles", roleList(got), []party.Role{party.RoleCustomer, party.RoleSupplier})
			equal(t, "stored roles", activeRoles(t, e.co.ID, p.ID), []party.Role{party.RoleCustomer, party.RoleSupplier})
			e.wantAudit(before, actor, "party.role_assigned", p.ID, map[string]any{"role": "customer"})
		})
	}
}

// T-003-B601 (003/INV-10): assigning a role that is already active, with no data to change, writes nothing and audits nothing.
func TestAssignActiveRoleWithoutDataWritesNothing(t *testing.T) {
	e := newEnv(t)
	p := e.create("Juan Pérez", []string{"11 4567-8901"}, "", party.RoleCustomer, party.RoleEmployee)
	e.assertNothingChanged(func() {
		if _, err := e.assign(e.co.Admin, p.ID, party.RoleCustomer, party.RoleData{}); err != nil {
			t.Fatal(err)
		}
		if _, err := e.assign(e.co.Admin, p.ID, party.RoleEmployee, party.RoleData{}); err != nil { // reference pay absent: untouched
			t.Fatal(err)
		}
	})
}

// T-003-B601 (Historia 4.1, 003/DD-11, INV-8, INV-9): the employee role with its reference pay (2.500.000 ARS per day) stores
// the trio and audits only the role, never the amount.
func TestAssignEmployeeWithReferencePay(t *testing.T) {
	e := newEnv(t)
	p := e.create("Ana Gómez", []string{"11 4567-8901"}, "", party.RoleCustomer)
	before := e.audit()
	got, err := e.assign(e.co.Admin, p.ID, party.RoleEmployee, setPay(dailyPay()))
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "roles", roleList(got), []party.Role{party.RoleCustomer, party.RoleEmployee})
	equal(t, "reference pay answered", referencePayOf(got, party.RoleEmployee), dailyPay())
	row := readRoleRows(t, e.co.ID, p.ID)["employee"]
	if row.PayCents == nil || *row.PayCents != 250000000 || row.Currency == nil || *row.Currency != "ARS" || row.Period == nil || *row.Period != "day" {
		t.Fatalf("stored pay %+v", row)
	}
	e.wantAudit(before, e.co.Admin, "party.role_assigned", p.ID, map[string]any{"role": "employee"})
	raw, _ := json.Marshal(e.audit())
	for _, secret := range []string{"250000000", "2500000", "ARS", "amount", "reference_pay"} {
		if strings.Contains(string(raw), secret) {
			t.Fatalf("the audit carries %q: %s", secret, raw)
		}
	}
}

// T-003-B601 (003/DD-11, INV-10): changing the reference pay of an active employee audits party.role_updated; the same pay is
// no change; null clears the three columns.
// T-003-B701 (003/DD-4, Codex review of PR #104): changing it does not move parties.updated_at.
func TestAssignActiveEmployeeChangesAndClearsTheReferencePay(t *testing.T) {
	e := newEnv(t)
	p := e.create("Ana Gómez", []string{"11 4567-8901"}, "", party.RoleEmployee)
	if _, err := e.assign(e.co.Admin, p.ID, party.RoleEmployee, setPay(dailyPay())); err != nil {
		t.Fatal(err)
	}
	e.assertNothingChanged(func() {
		if _, err := e.assign(e.co.Admin, p.ID, party.RoleEmployee, setPay(dailyPay())); err != nil {
			t.Fatal(err)
		}
	})
	monthly := &party.ReferencePay{Amount: party.Money{AmountCents: 9000, Currency: "USD"}, Period: party.PeriodMonth}
	before, updatedAt := e.audit(), partyUpdatedAt(t, e.co.ID, p.ID)
	e.clk.Advance(time.Hour)
	got, err := e.assign(e.co.Admin, p.ID, party.RoleEmployee, setPay(monthly))
	if err != nil {
		t.Fatal(err)
	}
	e.wantPartyUpdatedAt(p.ID, updatedAt)
	equal(t, "reference pay answered", referencePayOf(got, party.RoleEmployee), monthly)
	e.wantAudit(before, e.co.Admin, "party.role_updated", p.ID, map[string]any{"role": "employee", "fields": []any{"reference_pay"}})

	before = e.audit()
	got, err = e.assign(e.co.Admin, p.ID, party.RoleEmployee, setPay(nil))
	if err != nil {
		t.Fatal(err)
	}
	if referencePayOf(got, party.RoleEmployee) != nil {
		t.Fatalf("the pay was not cleared: %+v", got.Roles)
	}
	row := readRoleRows(t, e.co.ID, p.ID)["employee"]
	if row.PayCents != nil || row.Currency != nil || row.Period != nil {
		t.Fatalf("the three columns must be NULL: %+v", row)
	}
	e.wantAudit(before, e.co.Admin, "party.role_updated", p.ID, map[string]any{"role": "employee", "fields": []any{"reference_pay"}})
	e.assertNothingChanged(func() { // clearing what is already clear is no change
		if _, err := e.assign(e.co.Admin, p.ID, party.RoleEmployee, setPay(nil)); err != nil {
			t.Fatal(err)
		}
	})
}

// T-003-B601 (003/DD-10, DD-11, INV-8): a reference pay on a role that is not employee, and an invalid one, are field errors
// with the contract paths, and nothing is written.
func TestAssignRoleValidatesReferencePay(t *testing.T) {
	e := newEnv(t)
	p := e.create("Ana Gómez", []string{"11 4567-8901"}, "", party.RoleCustomer)
	for _, tc := range []struct {
		name string
		role party.Role
		data party.RoleData
		want party.FieldErrors
	}{
		{"customer with pay", party.RoleCustomer, setPay(dailyPay()), party.FieldErrors{"reference_pay": "invalid_value"}},
		{"partner with null pay", party.RolePartner, setPay(nil), party.FieldErrors{"reference_pay": "invalid_value"}},
		{"negative amount", party.RoleEmployee, setPay(&party.ReferencePay{Amount: party.Money{AmountCents: -1, Currency: "ARS"}, Period: party.PeriodDay}),
			party.FieldErrors{"reference_pay.amount.amount_cents": "invalid_value"}},
		{"no period", party.RoleEmployee, setPay(&party.ReferencePay{Amount: party.Money{AmountCents: 1, Currency: "ARS"}}),
			party.FieldErrors{"reference_pay.period": "required"}},
		{"bad currency and period", party.RoleEmployee, setPay(&party.ReferencePay{Amount: party.Money{AmountCents: 1, Currency: "EUR"}, Period: "year"}),
			party.FieldErrors{"reference_pay.amount.currency": "invalid_value", "reference_pay.period": "invalid_value"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e.assertNothingChanged(func() {
				_, err := e.assign(e.co.Admin, p.ID, tc.role, tc.data)
				wantFieldErrors(t, err, tc.want)
			})
		})
	}
}

// T-003-B601 (Historia 4.2, 003/DD-4, DD-5): the administrator removes the supplier role of a customer and supplier; the role
// keeps its row, with removed_at set.
// T-003-B701 (003/DD-4, Codex review of PR #104): and parties.updated_at does not move.
func TestRemoveRoleKeepsTheRowAndAudits(t *testing.T) {
	e := newEnv(t)
	p := e.create("Ferretería Sur", []string{"11 4567-0001"}, "", party.RoleCustomer, party.RoleSupplier)
	before, updatedAt := e.audit(), partyUpdatedAt(t, e.co.ID, p.ID)
	e.clk.Advance(time.Hour)
	if err := e.remove(e.co.Admin, p.ID, party.RoleSupplier); err != nil {
		t.Fatal(err)
	}
	e.wantPartyUpdatedAt(p.ID, updatedAt)
	row := readRoleRows(t, e.co.ID, p.ID)["supplier"]
	if row.RemovedAt == nil || !row.RemovedAt.Equal(e.clk.Now()) {
		t.Fatalf("removed_at = %v, want %s", row.RemovedAt, e.clk.Now())
	}
	got, err := e.get(e.co.Admin, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "roles", roleList(got), []party.Role{party.RoleCustomer})
	e.wantAudit(before, e.co.Admin, "party.role_removed", p.ID, map[string]any{"role": "supplier"})
}

// T-003-B601 (Historia 4.3, 003/INV-1): the only active role cannot be removed, and nothing changes.
func TestRemoveTheOnlyRoleIsRejected(t *testing.T) {
	e := newEnv(t)
	p := e.create("Solo cliente", []string{"11 4567-0001"}, "", party.RoleCustomer)
	e.assertNothingChanged(func() {
		if err := e.remove(e.co.Admin, p.ID, party.RoleCustomer); !errors.Is(err, party.ErrLastRole) {
			t.Fatalf("err = %v, want ErrLastRole", err)
		}
	})
}

// T-003-B601 (003/INV-10): removing a role that is not active writes nothing.
func TestRemoveInactiveRoleWritesNothing(t *testing.T) {
	e := newEnv(t)
	p := e.create("Cliente y proveedor", []string{"11 4567-0001"}, "", party.RoleCustomer, party.RoleSupplier)
	if err := e.remove(e.co.Admin, p.ID, party.RoleSupplier); err != nil {
		t.Fatal(err)
	}
	e.assertNothingChanged(func() {
		if err := e.remove(e.co.Admin, p.ID, party.RoleSupplier); err != nil { // removed already
			t.Fatal(err)
		}
		if err := e.remove(e.co.Admin, p.ID, party.RolePartner); err != nil { // never had it
			t.Fatal(err)
		}
	})
}

// T-003-B601 (003/DD-4, DD-11, P-8): removing the employee role and giving it again reuses the same row, active again,
// with the reference pay it had.
// T-003-B701 (003/DD-4, Codex review of PR #104): and parties.updated_at does not move.
func TestReassignRoleReusesTheRowAndKeepsTheReferencePay(t *testing.T) {
	e := newEnv(t)
	p := e.create("Ana Gómez", []string{"11 4567-8901"}, "", party.RoleCustomer, party.RoleEmployee)
	if _, err := e.assign(e.co.Admin, p.ID, party.RoleEmployee, setPay(dailyPay())); err != nil {
		t.Fatal(err)
	}
	first := readRoleRows(t, e.co.ID, p.ID)["employee"]
	if err := e.remove(e.co.Admin, p.ID, party.RoleEmployee); err != nil {
		t.Fatal(err)
	}
	removed := readRoleRows(t, e.co.ID, p.ID)["employee"]
	if removed.RemovedAt == nil || removed.PayCents == nil {
		t.Fatalf("a removed role keeps its pay: %+v", removed)
	}
	before, updatedAt := e.audit(), partyUpdatedAt(t, e.co.ID, p.ID)
	e.clk.Advance(time.Hour)
	got, err := e.assign(e.co.Admin, p.ID, party.RoleEmployee, party.RoleData{}) // no pay in the body: keep it
	if err != nil {
		t.Fatal(err)
	}
	e.wantPartyUpdatedAt(p.ID, updatedAt)
	again := readRoleRows(t, e.co.ID, p.ID)["employee"]
	if again.ID != first.ID || again.RemovedAt != nil || again.PayCents == nil || *again.PayCents != 250000000 || *again.Currency != "ARS" || *again.Period != "day" {
		t.Fatalf("reassigned %+v, first %+v", again, first)
	}
	equal(t, "reference pay answered", referencePayOf(got, party.RoleEmployee), dailyPay())
	e.wantAudit(before, e.co.Admin, "party.role_assigned", p.ID, map[string]any{"role": "employee"})
}

// T-003-B601 (003/DD-4, audit catalog): reactivating a role with new data audits only party.role_assigned.
func TestReassignRoleWithNewDataAuditsOnlyTheAssignment(t *testing.T) {
	e := newEnv(t)
	p := e.create("Ana Gómez", []string{"11 4567-8901"}, "", party.RoleCustomer, party.RoleEmployee)
	if err := e.remove(e.co.Admin, p.ID, party.RoleEmployee); err != nil {
		t.Fatal(err)
	}
	before := e.audit()
	if _, err := e.assign(e.co.Admin, p.ID, party.RoleEmployee, setPay(dailyPay())); err != nil {
		t.Fatal(err)
	}
	e.wantAudit(before, e.co.Admin, "party.role_assigned", p.ID, map[string]any{"role": "employee"})
}

// T-003-B601 (P-1, 003/DD-5, DD-10): what an operator cannot give or retire is Forbidden before the party is read: not even a
// statement reaches the database.
// Mutation: deciding the permission after reading the party runs statements and fails this test.
func TestOperatorForbiddenRolesDoNotTouchTheDatabase(t *testing.T) {
	clk := newTestClock()
	spy := &statementSpy{TxRunner: testRunner(t)}
	svc := party.NewService(spy, audit.NewRecorder(), party.NoLedgers{}, noRoleUsagePort{}, clk, discardLogger())
	co := newCompany(t)
	meta := party.RequestMeta{}
	created, err := svc.Create(context.Background(), co.Admin, party.NewParty{Name: "Todo", Phones: phoneInputs("11 4567-8901"),
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier, party.RoleEmployee, party.RolePartner}}, meta)
	if err != nil {
		t.Fatal(err)
	}
	spy.transactions.Store(0)
	spy.statements.Store(0)
	for _, role := range []party.Role{party.RoleEmployee, party.RolePartner} {
		if _, err := svc.AssignRole(context.Background(), co.Operator, created.ID, role, party.RoleData{}, meta); !errors.Is(err, authz.ErrForbidden) {
			t.Fatalf("AssignRole %s: %v, want ErrForbidden", role, err)
		}
	}
	for _, role := range []party.Role{party.RoleSupplier, party.RoleEmployee, party.RolePartner} {
		if err := svc.RemoveRole(context.Background(), co.Operator, created.ID, role, meta); !errors.Is(err, authz.ErrForbidden) {
			t.Fatalf("RemoveRole %s: %v, want ErrForbidden", role, err)
		}
	}
	if spy.transactions.Load() != 0 || spy.statements.Load() != 0 {
		t.Fatalf("%d transactions and %d statements before answering Forbidden, want none", spy.transactions.Load(), spy.statements.Load())
	}
	if got := activeRoles(t, co.ID, created.ID); len(got) != 4 {
		t.Fatalf("roles = %v", got)
	}
}

// T-003-B601 (P-1, 003/DD-5): an operator gives the supplier role to a customer and the customer role to a supplier.
func TestOperatorAssignsCustomerAndSupplierRoles(t *testing.T) {
	e := newEnv(t)
	customer := e.create("Cliente", []string{"11 4567-0001"}, "", party.RoleCustomer)
	got, err := e.assign(e.co.Operator, customer.ID, party.RoleSupplier, party.RoleData{})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "roles", roleList(got), []party.Role{party.RoleCustomer, party.RoleSupplier})
	supplier := e.create("Proveedor", []string{"11 4567-0002"}, "", party.RoleSupplier)
	got, err = e.assign(e.co.Operator, supplier.ID, party.RoleCustomer, party.RoleData{})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "roles", roleList(got), []party.Role{party.RoleCustomer, party.RoleSupplier})
}

// T-003-B601 (003/DD-5, INV-6): a party the operator cannot see does not exist for it, whichever role it asks to give.
func TestOperatorAssignRoleOnHiddenPartyIsNotFound(t *testing.T) {
	e := newEnv(t)
	employee := e.create("Empleado", []string{"11 4567-0001"}, "", party.RoleEmployee)
	partner := e.create("Socio", []string{"11 4567-0002"}, "", party.RolePartner)
	e.assertNothingChanged(func() {
		for _, p := range []party.Party{employee, partner} {
			for _, role := range []party.Role{party.RoleCustomer, party.RoleSupplier} {
				if _, err := e.assign(e.co.Operator, p.ID, role, party.RoleData{}); !errors.Is(err, party.ErrNotFound) {
					t.Fatalf("AssignRole %s on %s: %v, want ErrNotFound", role, p.Name, err)
				}
			}
		}
	})
}

// T-003-B601 (P-1, 003/DD-5, INV-1, INV-6): an operator removes the customer role. It keeps seeing a party that is still a
// supplier, stops seeing one that is also an employee, and cannot remove the only role.
func TestOperatorRemovesTheCustomerRole(t *testing.T) {
	e := newEnv(t)
	withSupplier := e.create("Cliente y proveedor", []string{"11 4567-0001"}, "", party.RoleCustomer, party.RoleSupplier)
	if err := e.remove(e.co.Operator, withSupplier.ID, party.RoleCustomer); err != nil {
		t.Fatal(err)
	}
	got, err := e.get(e.co.Operator, withSupplier.ID)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "roles", roleList(got), []party.Role{party.RoleSupplier})

	withEmployee := e.create("Cliente y empleado", []string{"11 4567-0002"}, "", party.RoleCustomer, party.RoleEmployee)
	if err := e.remove(e.co.Operator, withEmployee.ID, party.RoleCustomer); err != nil {
		t.Fatal(err)
	}
	if _, err := e.get(e.co.Operator, withEmployee.ID); !errors.Is(err, party.ErrNotFound) {
		t.Fatalf("Get after removal: %v, want ErrNotFound", err)
	}
	equal(t, "the employee role stays", activeRoles(t, e.co.ID, withEmployee.ID), []party.Role{party.RoleEmployee})

	only := e.create("Solo cliente", []string{"11 4567-0003"}, "", party.RoleCustomer)
	if err := e.remove(e.co.Operator, only.ID, party.RoleCustomer); !errors.Is(err, party.ErrLastRole) {
		t.Fatalf("err = %v, want ErrLastRole", err)
	}
}

// T-003-B601 (003/FR-009, DD-5): an unknown role, a party of another company and an absent party are ErrNotFound; a
// party that is archived still takes roles.
func TestRoleOperationsOnUnknownForeignAndArchivedParties(t *testing.T) {
	e := newEnv(t)
	p := e.create("Cliente", []string{"11 4567-0001"}, "", party.RoleCustomer)
	if _, err := e.assign(e.co.Admin, p.ID, party.Role("owner"), party.RoleData{}); !errors.Is(err, party.ErrNotFound) {
		t.Fatalf("AssignRole owner: %v", err)
	}
	if err := e.remove(e.co.Admin, p.ID, party.Role("owner")); !errors.Is(err, party.ErrNotFound) {
		t.Fatalf("RemoveRole owner: %v", err)
	}
	other := newCompany(t)
	for _, id := range []uuid.UUID{p.ID, uuid.New()} {
		if _, err := e.svc.AssignRole(context.Background(), other.Admin, id, party.RoleSupplier, party.RoleData{}, e.meta); !errors.Is(err, party.ErrNotFound) {
			t.Fatalf("AssignRole of %s from another company: %v", id, err)
		}
		if err := e.svc.RemoveRole(context.Background(), other.Admin, id, party.RoleCustomer, e.meta); !errors.Is(err, party.ErrNotFound) {
			t.Fatalf("RemoveRole of %s from another company: %v", id, err)
		}
	}
	archiveBySQL(t, e.co.ID, p.ID, e.clk.Now())
	got, err := e.assign(e.co.Admin, p.ID, party.RoleSupplier, party.RoleData{})
	if err != nil || !got.Archived {
		t.Fatalf("archived party: %+v, %v", got, err)
	}
}

// T-003-B601 (003/INV-14, DD-16): a role with balances is not removed: *RoleHasBalanceError with those balances, the role
// stays active and nothing is audited.
func TestRemoveRoleWithBalancesIsRejected(t *testing.T) {
	balances := &scriptedBalances{balances: []party.Balance{{AmountCents: 150000, Currency: "ARS"}, {AmountCents: -2000, Currency: "USD"}}}
	clk := newTestClock()
	svc := newServiceWith(t, clk, audit.NewRecorder(), balances)
	co := newCompany(t)
	created, err := svc.Create(context.Background(), co.Admin, party.NewParty{Name: "Con saldo", Phones: phoneInputs("11 4567-0001"),
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	auditBefore := readAudit(t, co.ID, "party.")
	before := storedParties(t, co.ID)
	err = svc.RemoveRole(context.Background(), co.Admin, created.ID, party.RoleSupplier, party.RequestMeta{})
	var hasBalance *party.RoleHasBalanceError
	if !errors.As(err, &hasBalance) {
		t.Fatalf("err = %v, want *RoleHasBalanceError", err)
	}
	equal(t, "role", hasBalance.Role, party.RoleSupplier)
	equal(t, "balances", hasBalance.Balances, balances.balances)
	equal(t, "role asked", balances.gotRole.Load(), party.RoleSupplier)
	if row := readRoleRows(t, co.ID, created.ID)["supplier"]; row.RemovedAt != nil {
		t.Fatalf("the role was removed: %+v", row)
	}
	if after := storedParties(t, co.ID); after != before {
		t.Fatalf("rows changed:\n%s\n%s", before, after)
	}
	if len(readAudit(t, co.ID, "party.")) != len(auditBefore) {
		t.Fatal("a rejected removal was audited")
	}
}

// T-003-B601 (003/INV-14, INV-7): RoleBalances is called with the transaction of the operation after the role row is locked:
// from another connection the row refuses a NOWAIT lock (55P03).
// Mutation: calling it before LockPartyRole finds the row free and fails this test.
func TestRemoveRoleAsksForBalancesUnderTheRoleLock(t *testing.T) {
	var probeErr, sameTxErr error
	var sawTx atomic.Bool
	var tenantID, partyID uuid.UUID
	balances := &scriptedBalances{}
	balances.onCall = func(ctx context.Context, tx db.Tx) {
		if bound, ok := tx.TenantID(); ok && bound == tenantID {
			sawTx.Store(true)
		}
		// The transaction RoleBalances receives must be the one that holds the lock: only it can lock the row again without
		// waiting. Any other transaction of the same company gets 55P03 here.
		_, sameTxErr = tx.Exec(ctx, `SELECT 1 FROM app.party_roles WHERE tenant_id = $1 AND party_id = $2 AND role = 'supplier' FOR NO KEY UPDATE NOWAIT`, tenantID, partyID)
		probeErr = testRunner(t).InTenantTx(ctx, tenantID, func(ctx context.Context, other db.Tx) error {
			_, err := other.Exec(ctx, `SELECT 1 FROM app.party_roles WHERE tenant_id = $1 AND party_id = $2 AND role = 'supplier' FOR NO KEY UPDATE NOWAIT`, tenantID, partyID)
			return err
		})
	}
	svc := newServiceWith(t, newTestClock(), audit.NewRecorder(), balances)
	co := newCompany(t)
	tenantID = co.ID
	created, err := svc.Create(context.Background(), co.Admin, party.NewParty{Name: "Con bloqueo", Phones: phoneInputs("11 4567-0001"),
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	partyID = created.ID
	if err := svc.RemoveRole(context.Background(), co.Admin, created.ID, party.RoleSupplier, party.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	var pgErr *pgconn.PgError
	if !errors.As(probeErr, &pgErr) || pgErr.Code != "55P03" {
		t.Fatalf("the probe from another connection got %v, want 55P03: the role row was not locked when RoleBalances ran", probeErr)
	}
	if sameTxErr != nil {
		t.Fatalf("RoleBalances received a transaction that is not the one holding the role lock: %v", sameTxErr)
	}
	if !sawTx.Load() {
		t.Fatal("RoleBalances did not receive the transaction of the operation")
	}
}

// T-003-B601 (003/DD-16): a RoleBalances that fails makes the operation fail with that error, wrapped, and nothing changes.
func TestRemoveRoleWhenBalancesFailChangesNothing(t *testing.T) {
	boom := errors.New("ledger unavailable")
	svc := newServiceWith(t, newTestClock(), audit.NewRecorder(), &scriptedBalances{err: boom})
	co := newCompany(t)
	created, err := svc.Create(context.Background(), co.Admin, party.NewParty{Name: "Falla", Phones: phoneInputs("11 4567-0001"),
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	before, auditBefore := storedParties(t, co.ID), readAudit(t, co.ID, "party.")
	err = svc.RemoveRole(context.Background(), co.Admin, created.ID, party.RoleSupplier, party.RequestMeta{})
	if !errors.Is(err, boom) || err.Error() == boom.Error() {
		t.Fatalf("err = %v, want boom wrapped", err)
	}
	if storedParties(t, co.ID) != before || len(readAudit(t, co.ID, "party.")) != len(auditBefore) {
		t.Fatal("a failed removal changed something")
	}
}

// T-003-B601 (003/INV-9, DD-15): when the audit fails the whole operation is undone.
// Mutation: writing after the audit, or auditing in another transaction, leaves the role changed.
func TestRoleOperationsAreUndoneWhenTheAuditFails(t *testing.T) {
	boom := errors.New("audit down")
	co := newCompany(t)
	good := newServiceWith(t, newTestClock(), audit.NewRecorder(), party.NoLedgers{})
	created, err := good.Create(context.Background(), co.Admin, party.NewParty{Name: "Auditoría", Phones: phoneInputs("11 4567-0001"),
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	bad := newServiceWith(t, newTestClock(), failingRecorder{err: boom}, party.NoLedgers{})
	before := storedParties(t, co.ID)
	if err := bad.RemoveRole(context.Background(), co.Admin, created.ID, party.RoleSupplier, party.RequestMeta{}); !errors.Is(err, boom) {
		t.Fatalf("RemoveRole: %v", err)
	}
	if _, err := bad.AssignRole(context.Background(), co.Admin, created.ID, party.RoleEmployee, setPay(dailyPay()), party.RequestMeta{}); !errors.Is(err, boom) {
		t.Fatalf("AssignRole: %v", err)
	}
	if after := storedParties(t, co.ID); after != before {
		t.Fatalf("rows changed:\n%s\n%s", before, after)
	}
}

// T-003-B601 (003/INV-1, INV-7): two removals in parallel, one for each of the two roles of a party: exactly one succeeds and the
// other is ErrLastRole; one role is left. Mechanism E with LockParty.
// Mutation: without LockParty both read two roles, both remove one and the party ends with none.
func TestRemoveRoleConcurrentlyNeverLeavesAPartyWithoutRoles(t *testing.T) {
	e := newEnv(t)
	p := e.create("Dos roles", []string{"11 4567-0001"}, "", party.RoleCustomer, party.RoleSupplier)
	var errCustomer, errSupplier error
	holdPartyLock(t, e.co.ID, p.ID,
		func(ctx context.Context) error {
			errCustomer = e.svc.RemoveRole(ctx, e.co.Admin, p.ID, party.RoleCustomer, e.meta)
			return nil
		},
		func(ctx context.Context) error {
			errSupplier = e.svc.RemoveRole(ctx, e.co.Admin, p.ID, party.RoleSupplier, e.meta)
			return nil
		},
	)
	succeeded, rejected := 0, 0
	for _, err := range []error{errCustomer, errSupplier} {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, party.ErrLastRole):
			rejected++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if succeeded != 1 || rejected != 1 {
		t.Fatalf("errors = %v and %v, want one success and one ErrLastRole", errCustomer, errSupplier)
	}
	if got := activeRoles(t, e.co.ID, p.ID); len(got) != 1 {
		t.Fatalf("active roles = %v, want exactly one", got)
	}
}

// T-003-B601 (ADR-031 §4, 003/INV-7, INV-14): a transaction that stands for spec 007 holds the lock of the supplier role row;
// RemoveRole waits for it (one blocked backend), does not ask for the balances while it waits, and finishes after the ROLLBACK.
// Mutation: without LockPartyRole it asks for the balances before the wait (and only the UPDATE would block), so the count of
// calls seen while blocked is not zero.
func TestRemoveRoleWaitsForTheRoleLockHeldByTheLedger(t *testing.T) {
	balances := &scriptedBalances{}
	svc := newServiceWith(t, newTestClock(), audit.NewRecorder(), balances)
	co := newCompany(t)
	created, err := svc.Create(context.Background(), co.Admin, party.NewParty{Name: "Espera", Phones: phoneInputs("11 4567-0001"),
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	var removeErr error
	var callsWhileBlocked int32 = -1
	holdRowLockThen(t, co.ID, `SELECT 1 FROM app.party_roles WHERE tenant_id = $1 AND party_id = $2 AND role = 'supplier' FOR NO KEY UPDATE`,
		[]any{co.ID, created.ID},
		func() { callsWhileBlocked = balances.calls.Load() },
		func(ctx context.Context) error {
			removeErr = svc.RemoveRole(ctx, co.Admin, created.ID, party.RoleSupplier, party.RequestMeta{})
			return nil
		},
	)
	if removeErr != nil {
		t.Fatal(removeErr)
	}
	if callsWhileBlocked != 0 {
		t.Fatalf("RoleBalances was called %d times while the role lock was held by another transaction", callsWhileBlocked)
	}
	if balances.calls.Load() != 1 {
		t.Fatalf("RoleBalances calls = %d, want 1", balances.calls.Load())
	}
	if row := readRoleRows(t, co.ID, created.ID)["supplier"]; row.RemovedAt == nil {
		t.Fatal("the role was not removed after the lock was released")
	}
}
