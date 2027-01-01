package party

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/party/store"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/google/uuid"
)

// DocumentContactInTx is the identity and contact of a customer for a commercial document, in the caller's transaction and with no
// lock: name, tax id, address, email and primary phone (the one in the first position). It says nothing of the other roles of the
// party, its notes or its pay. An archived customer, or one whose role was removed, is answered too: the document decides what that
// means. A party that is not and never was a customer of the company is ErrNotFound.
// T-005-B402 (005/FR-005, FR-017, plan §8.2)
func (s *Service) DocumentContactInTx(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID) (references.DocumentContact, error) {
	q := store.New(tx)
	customers, err := q.ListCustomerReferences(ctx, store.ListCustomerReferencesParams{TenantID: tenantID, Ids: []uuid.UUID{partyID}})
	if err != nil {
		return references.DocumentContact{}, fmt.Errorf("party: customer of the document: %w", db.MapError(err))
	}
	if len(customers) == 0 {
		return references.DocumentContact{}, ErrNotFound
	}
	row, err := q.GetParty(ctx, store.GetPartyParams{TenantID: tenantID, ID: partyID})
	if err != nil {
		return references.DocumentContact{}, partyReadError("read", err)
	}
	phones, err := q.PrimaryPhonesForParties(ctx, store.PrimaryPhonesForPartiesParams{TenantID: tenantID, PartyIds: []uuid.UUID{partyID}})
	if err != nil {
		return references.DocumentContact{}, fmt.Errorf("party: phone of the document: %w", db.MapError(err))
	}
	out := references.DocumentContact{Name: row.Name, TaxID: textFrom(row.TaxID), Address: textFrom(row.Address), Email: textFrom(row.Email)}
	if len(phones) > 0 {
		out.Phone = &phones[0].Number
	}
	return out, nil
}
