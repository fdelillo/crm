//go:build integration

package party_test

import (
	"context"
	"errors"
	"testing"

	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/google/uuid"
)

// T-005-B402 (005/FR-005, FR-017, plan §8.2): what a document says of its customer is its contact with the phone in the first position,
// also when it is archived; who is not a customer, is another company's or does not exist is not found.
func TestDocumentContactInTx(t *testing.T) {
	e, other := newEnv(t), newEnv(t)
	read := func(id uuid.UUID) (got references.DocumentContact, err error) {
		err = testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) (err error) {
			got, err = e.svc.DocumentContactInTx(ctx, tx, e.co.ID, id)
			return err
		})
		return got, err
	}
	full, err := e.svc.Create(context.Background(), e.co.Admin, party.NewParty{Name: "María Agüero", TaxID: ptr("20-12345678-6"), Email: ptr("maria@example.test"),
		Address: ptr("Calle 1"), Notes: ptr("NOTA PRIVADA"), Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}, Phones: phoneInputs("0351 555-0101", "0351 555-0102")}, e.meta)
	if err != nil {
		t.Fatal(err)
	}
	check := func(when string) {
		t.Helper()
		got, err := read(full.ID)
		if err != nil || got.Name != "María Agüero" || got.TaxID == nil || *got.TaxID != *full.TaxID || got.Email == nil || *got.Email != "maria@example.test" ||
			got.Address == nil || *got.Address != "Calle 1" || got.Phone == nil || *got.Phone != full.Phones[0].Number {
			t.Fatalf("%s: %+v, %v", when, got, err)
		}
	}
	check("active")
	bare := e.create("Cliente sin datos", nil, "solo@example.test", party.RoleCustomer)
	if got, err := read(bare.ID); err != nil || got.Name != "Cliente sin datos" || got.Phone != nil || got.TaxID != nil || got.Address != nil {
		t.Fatalf("customer with only an email = %+v, %v", got, err)
	}
	if err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE app.parties SET archived_at = now() WHERE id = $1`, full.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	check("archived")
	supplier := e.create("Proveedor", nil, "p@example.test", party.RoleSupplier)
	foreign := other.create("Ajeno", nil, "a@example.test", party.RoleCustomer)
	for name, id := range map[string]uuid.UUID{"never a customer": supplier.ID, "another company": foreign.ID, "absent": uuid.New()} {
		if got, err := read(id); !errors.Is(err, party.ErrNotFound) {
			t.Errorf("%s = %+v, %v", name, got, err)
		}
	}
}
