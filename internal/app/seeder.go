package app

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/industrytemplate"
	"github.com/fdelillo/crm/internal/platform/db"
)

type compositeSeeder struct{ seeders []industrytemplate.Seeder }

// NewTemplateSeeder composes the modules' registration seeders in one transaction before tenant.Service is built.
func NewTemplateSeeder(seeders ...industrytemplate.Seeder) industrytemplate.Seeder {
	if len(seeders) == 0 {
		panic("app: template seeder requires at least one seeder")
	}
	for _, seeder := range seeders {
		if seeder == nil {
			panic("app: template seeder dependency is nil")
		}
	}
	return compositeSeeder{seeders: append([]industrytemplate.Seeder(nil), seeders...)}
}

func (s compositeSeeder) Seed(ctx context.Context, tx db.Tx, input industrytemplate.SeedInput) error {
	for _, seeder := range s.seeders {
		if err := seeder.Seed(ctx, tx, input); err != nil {
			return fmt.Errorf("app: seed registration data: %w", err)
		}
	}
	return nil
}
