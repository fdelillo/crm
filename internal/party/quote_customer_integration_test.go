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

// T-005-B501 (005/plan §4.3, §6, ADR-043, INV-18): the customer of an emission stays locked, its party and its role, until the transaction
// of the caller ends, and its state is said instead of refused. Who never was a customer, is another company's or does not exist is not found.
func TestLockCustomerForQuoteInTx(t *testing.T) {
	e, other := newEnv(t), newEnv(t)
	inTx := func(fn func(context.Context, db.Tx) error) {
		t.Helper()
		if err := testRunner(t).InTenantTx(context.Background(), e.co.ID, fn); err != nil {
			t.Fatal(err)
		}
	}
	customer := e.create("Cliente", nil, "c@example.test", party.RoleCustomer, party.RoleSupplier)
	for _, step := range []struct {
		name, change string
		active       bool
	}{
		{"active", "", true},
		{"without its role", `UPDATE app.party_roles SET removed_at = now() WHERE party_id = $1 AND role = 'customer'`, false},
		{"with its role again", `UPDATE app.party_roles SET removed_at = NULL WHERE party_id = $1 AND role = 'customer'`, true},
		{"archived", `UPDATE app.parties SET archived_at = now() WHERE id = $1`, false},
	} {
		if step.change != "" {
			inTx(func(ctx context.Context, tx db.Tx) error {
				_, err := tx.Exec(ctx, step.change, customer.ID)
				return err
			})
		}
		inTx(func(ctx context.Context, tx db.Tx) error {
			got, err := e.svc.LockCustomerForQuoteInTx(ctx, tx, e.co.ID, customer.ID)
			if err != nil || got.Active != step.active {
				t.Errorf("%s: %+v, %v", step.name, got, err)
			}
			for _, row := range []string{`SELECT 1 FROM app.parties WHERE id = $1 FOR NO KEY UPDATE NOWAIT`,
				`SELECT 1 FROM app.party_roles WHERE party_id = $1 AND role = 'customer' FOR NO KEY UPDATE NOWAIT`} {
				if err := testRunner(t).InTenantTx(ctx, e.co.ID, func(ctx context.Context, tx db.Tx) error {
					_, err := tx.Exec(ctx, row, customer.ID)
					return err
				}); err == nil {
					t.Errorf("%s: another transaction took the lock of %q", step.name, row)
				}
			}
			return nil
		})
	}
	supplier := e.create("Proveedor", nil, "p@example.test", party.RoleSupplier)
	foreign := other.create("Ajeno", nil, "a@example.test", party.RoleCustomer)
	for name, id := range map[string]uuid.UUID{"never a customer": supplier.ID, "another company": foreign.ID, "absent": uuid.New()} {
		err := testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
			_, err := e.svc.LockCustomerForQuoteInTx(ctx, tx, e.co.ID, id)
			return err
		})
		if !errors.Is(err, party.ErrNotFound) {
			t.Errorf("%s = %v, want ErrNotFound", name, err)
		}
	}
}

// T-005-B505 (005/FR-006, FR-017, P-5): the channels of a customer are the WhatsApp number of its primary phone, when it can be derived,
// and its email, when it has one. Another phone never stands in for the primary one.
func TestCustomerChannelsInTx(t *testing.T) {
	e, other := newEnv(t), newEnv(t)
	read := func(id uuid.UUID) (got references.CustomerChannels, err error) {
		err = testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) (err error) {
			got, err = e.svc.CustomerChannelsInTx(ctx, tx, e.co.ID, id)
			return err
		})
		return got, err
	}
	text := func(s *string) string {
		if s == nil {
			return "-"
		}
		return *s
	}
	for name, c := range map[string]struct {
		phones          []string
		email           string
		whatsapp, mails string
	}{
		"both":                               {[]string{"0351 555-0101", "011 4567-8901"}, "maria@example.test", "5493515550101", "maria@example.test"},
		"a primary phone that is not enough": {[]string{"555-0101", "011 4567-8901"}, "maria@example.test", "-", "maria@example.test"},
		"only a phone":                       {[]string{"011 4567-8901"}, "", "5491145678901", "-"},
		"only an email":                      {nil, "maria@example.test", "-", "maria@example.test"},
	} {
		in := party.NewParty{Name: name, Roles: []party.Role{party.RoleCustomer}, Phones: phoneInputs(c.phones...)}
		if c.email != "" {
			in.Email = &c.email
		}
		p, err := e.svc.Create(context.Background(), e.co.Admin, in, e.meta)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := read(p.ID); err != nil || text(got.WhatsApp) != c.whatsapp || text(got.Email) != c.mails {
			t.Errorf("%s = %s and %s, %v", name, text(got.WhatsApp), text(got.Email), err)
		}
	}
	supplier := e.create("Proveedor", nil, "p@example.test", party.RoleSupplier)
	foreign := other.create("Ajeno", nil, "a@example.test", party.RoleCustomer)
	for name, id := range map[string]uuid.UUID{"never a customer": supplier.ID, "another company": foreign.ID, "absent": uuid.New()} {
		if got, err := read(id); !errors.Is(err, party.ErrNotFound) {
			t.Errorf("%s = %+v, %v", name, got, err)
		}
	}
}
