//go:build integration

package tenant_test

import (
	"context"
	"errors"
	"testing"

	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

// T-004-B102 (004/FR-007): the location of a company is the time zone it registered with, and the other company's does
// not leak into it.
func TestLocationInTxIsTheTimeZoneOfTheCompany(t *testing.T) {
	svc, _, runner := newRegistrationServices(t)
	register := func(zone string) uuid.UUID {
		t.Helper()
		input := signupWithEmail(uuid.NewString() + "@example.com")
		input.Timezone = zone
		got, err := svc.Register(context.Background(), input, identity.RequestMeta{})
		if err != nil {
			t.Fatal(err)
		}
		return got.Tenant.ID
	}
	cordoba, montevideo := register("America/Argentina/Cordoba"), register("America/Montevideo")
	for id, want := range map[uuid.UUID]string{cordoba: "America/Argentina/Cordoba", montevideo: "America/Montevideo"} {
		var got string
		err := runner.InTenantTx(context.Background(), id, func(ctx context.Context, tx db.Tx) error {
			loc, err := svc.LocationInTx(ctx, tx, id)
			if err == nil {
				got = loc.String()
			}
			return err
		})
		if err != nil || got != want {
			t.Errorf("LocationInTx(%s) = %q, %v, want %q", id, got, err, want)
		}
	}
	err := runner.InTenantTx(context.Background(), cordoba, func(ctx context.Context, tx db.Tx) error {
		_, err := svc.LocationInTx(ctx, tx, montevideo)
		return err
	})
	if !errors.Is(err, db.ErrNotFound) {
		t.Errorf("LocationInTx of another company = %v, want db.ErrNotFound", err)
	}
}
