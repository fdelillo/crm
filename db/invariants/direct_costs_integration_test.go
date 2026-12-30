//go:build integration

package invariants_test

import (
	"context"
	"errors"
	"testing"

	"github.com/fdelillo/crm/internal/testsupport/fixture"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/jackc/pgx/v5/pgconn"
)

// T-006-B202 (B0/B2): allocation rows must satisfy the persisted money and materialization checks.
func TestCatalog_DirectCostAllocationChecksRejectInvalidRows(t *testing.T) {
	t.Parallel()
	c := fixture.NewCompany(t, pgtest.AppPool(t))
	ctx := context.Background()
	assertCheck := func(name, currency string, cents int64, mode string, basisPoints any) {
		t.Helper()
		tx, err := pgtest.AppPool(t).Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if err := fixture.SetRole(ctx, tx, c.Role); err != nil {
			t.Fatal(err)
		}
		var operationID any
		if err := tx.QueryRow(ctx, `SELECT operation_id FROM app.cash_movements WHERE tenant_id=$1 AND id=$2`, c.ID, c.Rows["cash_movements"]).Scan(&operationID); err != nil {
			t.Fatal(err)
		}
		_, err = tx.Exec(ctx, `INSERT INTO app.cash_cost_allocations
			(tenant_id,movement_id,operation_id,project_id,amount_cents,amount_currency,mode,basis_points,effective_on)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,current_date)`, c.ID, c.Rows["cash_movements"],
			operationID, c.Rows["projects"], cents, currency, mode, basisPoints)
		_ = tx.Rollback(ctx)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23514" || pgErr.ConstraintName != name {
			t.Errorf("constraint %s: got %v", name, err)
		}
	}
	assertCheck("cash_cost_allocations_currency_chk", "EUR", 1, "amount", nil)
	assertCheck("cash_cost_allocations_amount_chk", "ARS", 0, "amount", nil)
	assertCheck("cash_cost_allocations_mode_chk", "ARS", 1, "percentage", nil)
}
