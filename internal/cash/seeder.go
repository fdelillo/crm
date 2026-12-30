package cash

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/cash/store"
	"github.com/fdelillo/crm/internal/industrytemplate"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

// Seeder creates the company's empty cash book and its stable default account in Register's transaction.
type Seeder struct{}

var _ industrytemplate.Seeder = Seeder{}

func (Seeder) Seed(ctx context.Context, tx db.Tx, input industrytemplate.SeedInput) error {
	if input.TenantID == (uuid.UUID{}) || (input.BaseCurrency != "ARS" && input.BaseCurrency != "USD") {
		return fmt.Errorf("cash: invalid seed input")
	}
	q := store.New(tx)
	if err := q.SeedCashBook(ctx, input.TenantID); err != nil {
		return fmt.Errorf("cash: seed cash book: %w", db.MapError(err))
	}
	if err := q.SeedDefaultCashAccount(ctx, store.SeedDefaultCashAccountParams{TenantID: input.TenantID, Currency: input.BaseCurrency}); err != nil {
		return fmt.Errorf("cash: seed default account: %w", db.MapError(err))
	}
	return nil
}
