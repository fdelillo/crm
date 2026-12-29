package app_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/industrytemplate"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

type recordingSeeder struct {
	name  string
	order *[]string
	input *industrytemplate.SeedInput
	err   error
}

func (s recordingSeeder) Seed(_ context.Context, _ db.Tx, input industrytemplate.SeedInput) error {
	*s.order = append(*s.order, s.name)
	*s.input = input
	return s.err
}

// T-006-B102 (A9): module seeders receive one validated SeedInput in order and stop on the first failure.
func TestTemplateSeederComposesRegistrationSeedersInOrder(t *testing.T) {
	var order []string
	var first, second industrytemplate.SeedInput
	tenantID := uuid.New()
	input := industrytemplate.SeedInput{TenantID: tenantID, Template: industrytemplate.Template{Code: "generic"}, BaseCurrency: "USD"}
	seeder := app.NewTemplateSeeder(recordingSeeder{name: "settings", order: &order, input: &first},
		recordingSeeder{name: "cash", order: &order, input: &second})
	if err := seeder.Seed(context.Background(), nil, input); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(order, []string{"settings", "cash"}) || first.TenantID != tenantID || second.BaseCurrency != "USD" || second.Template.Code != "generic" {
		t.Fatalf("order/input = %v / %+v / %+v", order, first, second)
	}
}

// T-006-B102 (A9): if a later module seed fails, registration receives that error and no later seeder runs.
func TestTemplateSeederStopsAfterFailure(t *testing.T) {
	wantErr := errors.New("seed failed")
	var order []string
	var input industrytemplate.SeedInput
	seeder := app.NewTemplateSeeder(recordingSeeder{name: "settings", order: &order, input: &input, err: wantErr},
		recordingSeeder{name: "cash", order: &order, input: &input})
	if err := seeder.Seed(context.Background(), nil, industrytemplate.SeedInput{}); !errors.Is(err, wantErr) {
		t.Fatalf("Seed error = %v, want wrapped failure", err)
	}
	if !reflect.DeepEqual(order, []string{"settings"}) {
		t.Fatalf("seed order = %v, want settings only", order)
	}
}
