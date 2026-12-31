//go:build integration

package pgtest

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// ExpandFinancialChecks enables future owner fixtures only inside pgtest's disposable database.
// The production migration remains the authority for the installed modules.
func ExpandFinancialChecks(t testing.TB) {
	t.Helper()
	ctx := context.Background()
	pool := OwnerPool(t)
	checks := []struct {
		table, name, expanded, original string
	}{
		{"operations", "operations_owner_kind_chk", `CHECK ((owner = 'cash' AND kind IN ('opening','direct_income','direct_expense','transfer','cash_count')) OR
			(owner = 'ledger' AND kind IN ('party_opening','customer_receipt','supplier_purchase','supplier_payment','cash_purchase',
			'supplier_credit_application','employee_charge','employee_payment','direct_employee_payment','partner_contribution','partner_withdrawal')) OR
			(owner = 'project' AND kind IN ('ongoing','project_adjustment')) OR (owner = 'quote' AND kind = 'quote_approval'))`, ""},
		{"cash_movements", "cash_movements_classification_chk", `CHECK (classification IN ('opening','direct_income','direct_expense','internal_transfer','cash_count',
			'customer_receipt','supplier_payment','cash_purchase','employee_payment','direct_employee_payment','partner_contribution','partner_withdrawal'))`, ""},
	}
	for i := range checks {
		check := &checks[i]
		if err := pool.QueryRow(ctx, `SELECT pg_get_constraintdef(c.oid) FROM pg_constraint c
			JOIN pg_class r ON r.oid=c.conrelid JOIN pg_namespace n ON n.oid=r.relnamespace
			WHERE n.nspname='app' AND r.relname=$1 AND c.conname=$2`, check.table, check.name).Scan(&check.original); err != nil {
			t.Fatalf("read original %s: %v", check.name, err)
		}
	}
	apply := func(useExpanded bool) error {
		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback(ctx) }()
		for _, check := range checks {
			definition := check.original
			if useExpanded {
				definition = check.expanded
			} else if !strings.HasSuffix(strings.TrimSpace(definition), "NOT VALID") {
				// Fixture rows may still exist; PostgreSQL enforces this check for later writes.
				definition += " NOT VALID"
			}
			if _, err := tx.Exec(ctx, fmt.Sprintf(`ALTER TABLE app.%s DROP CONSTRAINT %s`, check.table, check.name)); err != nil {
				return fmt.Errorf("drop %s: %w", check.name, err)
			}
			if _, err := tx.Exec(ctx, fmt.Sprintf(`ALTER TABLE app.%s ADD CONSTRAINT %s %s`, check.table, check.name, definition)); err != nil {
				return fmt.Errorf("replace %s: %w", check.name, err)
			}
		}
		return tx.Commit(ctx)
	}
	if err := apply(true); err != nil {
		t.Fatalf("expand financial fixture checks: %v", err)
	}
	t.Cleanup(func() {
		if err := apply(false); err != nil {
			t.Errorf("restore financial fixture checks: %v", err)
		}
	})
}
