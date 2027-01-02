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
	contact, _, err := s.customerContactInTx(ctx, tx, tenantID, partyID)
	return contact, err
}

// customerContactInTx reads the contact of a customer with its primary phone, nil when it has none.
func (s *Service) customerContactInTx(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID) (references.DocumentContact, *store.AppPartyPhone, error) {
	q := store.New(tx)
	customers, err := q.ListCustomerReferences(ctx, store.ListCustomerReferencesParams{TenantID: tenantID, Ids: []uuid.UUID{partyID}})
	if err != nil {
		return references.DocumentContact{}, nil, fmt.Errorf("party: customer of the document: %w", db.MapError(err))
	}
	if len(customers) == 0 {
		return references.DocumentContact{}, nil, ErrNotFound
	}
	row, err := q.GetParty(ctx, store.GetPartyParams{TenantID: tenantID, ID: partyID})
	if err != nil {
		return references.DocumentContact{}, nil, partyReadError("read", err)
	}
	phones, err := q.PrimaryPhonesForParties(ctx, store.PrimaryPhonesForPartiesParams{TenantID: tenantID, PartyIds: []uuid.UUID{partyID}})
	if err != nil {
		return references.DocumentContact{}, nil, fmt.Errorf("party: phone of the document: %w", db.MapError(err))
	}
	out := references.DocumentContact{Name: row.Name, TaxID: textFrom(row.TaxID), Address: textFrom(row.Address), Email: textFrom(row.Email)}
	if len(phones) == 0 {
		return out, nil, nil
	}
	out.Phone = &phones[0].Number
	return out, &phones[0], nil
}

// LockCustomerForQuoteInTx locks the party and then its customer role (the order of 004/DD-4) in the caller's transaction and says whether
// it can still be given work. It does not refuse an archived customer: an emission that already committed is recognized first
// (005/plan §4.3). A party that is not and never was a customer of the company is ErrNotFound.
// T-005-B502 (005/FR-005, plan §4.3, §6, ADR-043)
func (s *Service) LockCustomerForQuoteInTx(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID) (references.CustomerState, error) {
	role, err := s.LockRoleReferenceInTx(ctx, tx, tenantID, partyID, RoleCustomer)
	if err != nil {
		return references.CustomerState{}, err
	}
	return references.CustomerState{Active: !role.Archived && role.RoleActive}, nil
}

// CustomerChannelsInTx is how a customer is reached now, in the caller's transaction and with no lock: the WhatsApp number of its primary
// phone, derived like the rest of 003, and its email. It says nothing else of the party. A party that is not and never was a customer of
// the company is ErrNotFound.
// T-005-B506 (005/FR-006, FR-017, P-5, plan §8.2)
func (s *Service) CustomerChannelsInTx(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID) (references.CustomerChannels, error) {
	contact, phone, err := s.customerContactInTx(ctx, tx, tenantID, partyID)
	if err != nil {
		return references.CustomerChannels{}, err
	}
	out := references.CustomerChannels{Email: contact.Email}
	if phone != nil {
		if number, ok := (Phone{NormalizedNumber: phone.NormalizedNumber}).WhatsAppNumber(); ok {
			out.WhatsApp = &number
		}
	}
	return out, nil
}
