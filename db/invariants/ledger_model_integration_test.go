//go:build integration

package invariants_test

import (
	"context"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/testsupport/pgtest"
)

// T-007-F2-A: the migration keeps closed operation domains and the single-origin cost invariant.
func TestLedgerPurchaseModelConstraints(t *testing.T) {
	t.Parallel()
	pool := pgtest.OwnerPool(t)
	rows, err := pool.Query(context.Background(), `
		SELECT conname, pg_get_constraintdef(oid)
		FROM pg_constraint
		WHERE conrelid IN ('app.operations'::regclass, 'app.operation_commands'::regclass,
		                   'app.ledger_entries'::regclass, 'app.ledger_cost_allocations'::regclass)
		  AND contype = 'c'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	defs := map[string]string{}
	for rows.Next() {
		var name, def string
		if err := rows.Scan(&name, &def); err != nil {
			t.Fatal(err)
		}
		defs[name] = def
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"operations_owner_kind_chk", "operation_commands_kind_chk", "operation_commands_target_chk", "ledger_entries_kind_chk", "ledger_cost_allocations_origin_kind_chk", "ledger_cost_allocations_origin_chk", "ledger_cost_allocations_mode_chk"} {
		if _, ok := defs[name]; !ok {
			t.Errorf("missing named check constraint %s", name)
		}
	}
	if !strings.Contains(defs["operations_owner_kind_chk"], "supplier_purchase") || !strings.Contains(defs["operations_owner_kind_chk"], "direct_employee_payment") || !strings.Contains(defs["operation_commands_kind_chk"], "supplier.purchase.create") || !strings.Contains(defs["operation_commands_target_chk"], "purchase") {
		t.Errorf("purchase values missing from closed constraints: owner=%q command=%q target=%q", defs["operations_owner_kind_chk"], defs["operation_commands_kind_chk"], defs["operation_commands_target_chk"])
	}
	if !strings.Contains(defs["ledger_cost_allocations_origin_chk"], "purchase_id") || !strings.Contains(defs["ledger_cost_allocations_origin_chk"], "employee_charge_id") {
		t.Errorf("cost allocation origin must require exactly one source: %q", defs["ledger_cost_allocations_origin_chk"])
	}
}
