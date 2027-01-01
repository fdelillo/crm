package ledger

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/ledger/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func validateLedgerPrefixesInTx(ctx context.Context, tx db.Tx, tenantID, ledgerID uuid.UUID) error {
	rows, err := store.New(tx).ListLedgerEntries(ctx, store.ListLedgerEntriesParams{TenantID: tenantID, LedgerID: ledgerID})
	if err != nil {
		return db.MapError(err)
	}
	if len(rows) > 20000 {
		return ErrLedgerTooLarge
	}
	operationIDs := make([]uuid.UUID, len(rows))
	entries := make([]Entry, len(rows))
	for i, row := range rows {
		operationIDs[i] = row.OperationID
		entries[i] = Entry{Currency: row.Currency, SignedCents: row.SignedAmountCents}
	}
	validity, err := (operation.Operations{}).ValidityInTx(ctx, tx, tenantID, operationIDs)
	if err != nil {
		return db.MapError(err)
	}
	voided := make(map[uuid.UUID]bool, len(validity))
	for _, item := range validity {
		voided[item.OperationID] = item.Voided
	}
	for i := range entries {
		entries[i].Voided = voided[operationIDs[i]]
	}
	_, err = BalancesByCurrency(entries)
	return err
}

// SignedMoney is the contract representation of one currency amount.
type SignedMoney struct {
	AmountCents int64  `json:"amount_cents"`
	Currency    string `json:"currency"`
}

type LedgerBalance struct {
	Balance SignedMoney `json:"balance"`
	Label   string      `json:"label"`
}

type LedgerSummary struct {
	PartyID         uuid.UUID        `json:"party_id"`
	Role            party.Role       `json:"role"`
	Balances        []LedgerBalance  `json:"balances"`
	OpeningPayables []OpeningPayable `json:"-"`
	PartnerTotals   *PartnerTotals   `json:"partner_totals,omitempty"`
	AsOf            *string          `json:"as_of"`
}

// MarshalJSON keeps the customer DTO free of private supplier fields while always emitting
// opening_payables for the private supplier/employee summary, including an empty list.
func (s LedgerSummary) MarshalJSON() ([]byte, error) {
	type wire struct {
		PartyID         uuid.UUID         `json:"party_id"`
		Role            party.Role        `json:"role"`
		Balances        []LedgerBalance   `json:"balances"`
		OpeningPayables *[]OpeningPayable `json:"opening_payables,omitempty"`
		PartnerTotals   *PartnerTotals    `json:"partner_totals,omitempty"`
		AsOf            *string           `json:"as_of"`
	}
	value := wire{PartyID: s.PartyID, Role: s.Role, Balances: s.Balances, PartnerTotals: s.PartnerTotals, AsOf: s.AsOf}
	if s.Role == party.RoleSupplier || s.Role == party.RoleEmployee {
		openingPayables := s.OpeningPayables
		if openingPayables == nil {
			openingPayables = []OpeningPayable{}
		}
		value.OpeningPayables = &openingPayables
	}
	return json.Marshal(value)
}

type PartnerTotals struct {
	Currencies []PartnerCurrencyTotals `json:"currencies"`
}
type PartnerCurrencyTotals struct {
	Currency       string      `json:"currency"`
	Contributed    SignedMoney `json:"contributed"`
	Withdrawn      SignedMoney `json:"withdrawn"`
	NetContributed SignedMoney `json:"net_contributed"`
}

type OpeningPayable struct {
	OpeningID   uuid.UUID   `json:"opening_id"`
	OperationID uuid.UUID   `json:"operation_id"`
	EffectiveOn string      `json:"effective_on"`
	Amount      SignedMoney `json:"amount"`
	Pending     SignedMoney `json:"pending"`
}

// Summary returns the two currency balances for an existing role without creating a ledger.
func (s *Service) Summary(ctx context.Context, tenantID, partyID uuid.UUID, role party.Role, asOf *time.Time) (LedgerSummary, error) {
	var result LedgerSummary
	err := s.runner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		if _, err := s.roles.LockRoleReferenceInTx(ctx, tx, tenantID, partyID, role); err != nil {
			return db.MapError(err)
		}
		ledgers, err := q.ListLedgersForParty(ctx, store.ListLedgersForPartyParams{TenantID: tenantID, PartyID: partyID, Role: string(role)})
		if err != nil {
			return db.MapError(err)
		}
		entries := make([]Entry, 0)
		operationRefs := make([]uuid.UUID, 0)
		for _, ledgerRow := range ledgers {
			rows, err := q.ListLedgerEntries(ctx, store.ListLedgerEntriesParams{TenantID: tenantID, LedgerID: ledgerRow.ID})
			if err != nil {
				return db.MapError(err)
			}
			if len(rows) > 20000 || len(entries)+len(rows) > 20000 {
				return ErrLedgerTooLarge
			}
			for _, row := range rows {
				if asOf != nil && row.EffectiveOn.Time.After(*asOf) {
					continue
				}
				entries = append(entries, Entry{Currency: row.Currency, SignedCents: row.SignedAmountCents})
				operationRefs = append(operationRefs, row.OperationID)
			}
		}
		validity, err := (operation.Operations{}).ValidityInTx(ctx, tx, tenantID, operationRefs)
		if err != nil {
			return db.MapError(err)
		}
		voided := make(map[uuid.UUID]bool, len(validity))
		for _, item := range validity {
			voided[item.OperationID] = item.Voided
		}
		activeEntries := entries[:0]
		for i, entry := range entries {
			entry.Voided = voided[operationRefs[i]]
			activeEntries = append(activeEntries, entry)
		}
		balances, err := BalancesByCurrency(activeEntries)
		if err != nil {
			return err
		}
		amounts := map[string]int64{"ARS": 0, "USD": 0}
		for _, balance := range balances {
			amounts[balance.Currency] = balance.AmountCents
		}
		result = LedgerSummary{PartyID: partyID, Role: role, Balances: make([]LedgerBalance, 0, 2)}
		for _, currency := range []string{"ARS", "USD"} {
			amount := amounts[currency]
			label := "Saldado"
			if amount > 0 {
				label = "Te debe"
			} else if amount < 0 {
				label = "Le debés"
			}
			result.Balances = append(result.Balances, LedgerBalance{Balance: SignedMoney{AmountCents: amount, Currency: currency}, Label: label})
		}
		if role == party.RoleSupplier || role == party.RoleEmployee {
			result.OpeningPayables = []OpeningPayable{}
		}
		if role == party.RoleSupplier {
			var cut pgtype.Date
			if asOf != nil {
				cut = pgtype.Date{Time: *asOf, Valid: true}
			}
			var payables []store.ListOpeningPayablesRow
			for _, row := range ledgers {
				rows, err := q.ListOpeningPayables(ctx, store.ListOpeningPayablesParams{TenantID: tenantID, LedgerID: row.ID, AsOf: cut})
				if err != nil {
					return db.MapError(err)
				}
				payables = append(payables, rows...)
			}
			openingIDs := make([]uuid.UUID, len(payables))
			for i := range payables {
				openingIDs[i] = payables[i].OperationID
			}
			validity, err := (operation.Operations{}).ValidityInTx(ctx, tx, tenantID, openingIDs)
			if err != nil {
				return db.MapError(err)
			}
			voided := make(map[uuid.UUID]bool, len(validity))
			for _, item := range validity {
				voided[item.OperationID] = item.Voided
			}
			for _, payable := range payables {
				if voided[payable.OperationID] {
					continue
				}
				result.OpeningPayables = append(result.OpeningPayables, OpeningPayable{OpeningID: payable.ID, OperationID: payable.OperationID,
					EffectiveOn: payable.EffectiveOn.Time.Format("2006-01-02"), Amount: SignedMoney{AmountCents: payable.AmountCents, Currency: payable.Currency},
					Pending: SignedMoney{AmountCents: payable.AmountCents, Currency: payable.Currency}})
			}
		}
		if role == party.RolePartner {
			result.PartnerTotals = &PartnerTotals{Currencies: []PartnerCurrencyTotals{}}
		}
		if asOf != nil {
			value := asOf.Format("2006-01-02")
			result.AsOf = &value
		}
		return nil
	})
	return result, err
}

// NonZeroBalances implements party.RoleBalances. The caller owns the party/role mutex and
// this method only reads facts through its existing transaction.
func (s *Service) NonZeroBalances(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID, role party.Role) ([]party.Balance, error) {
	if tx == nil {
		return nil, fmt.Errorf("ledger: role balance transaction is required")
	}
	q := store.New(tx)
	ledgers, err := q.ListLedgersForParty(ctx, store.ListLedgersForPartyParams{TenantID: tenantID, PartyID: partyID, Role: string(role)})
	if err != nil {
		return nil, fmt.Errorf("ledger: list role ledgers: %w", db.MapError(err))
	}
	entries := make([]Entry, 0)
	operationIDs := make([]uuid.UUID, 0)
	for _, ledgerRow := range ledgers {
		rows, err := q.ListLedgerEntries(ctx, store.ListLedgerEntriesParams{TenantID: tenantID, LedgerID: ledgerRow.ID})
		if err != nil {
			return nil, fmt.Errorf("ledger: list role entries: %w", db.MapError(err))
		}
		if len(rows) > 20000 || len(entries)+len(rows) > 20000 {
			return nil, ErrLedgerTooLarge
		}
		for _, row := range rows {
			entries = append(entries, Entry{Currency: row.Currency, SignedCents: row.SignedAmountCents})
			operationIDs = append(operationIDs, row.OperationID)
		}
	}
	validity, err := (operation.Operations{}).ValidityInTx(ctx, tx, tenantID, operationIDs)
	if err != nil {
		return nil, fmt.Errorf("ledger: read operation validity: %w", db.MapError(err))
	}
	voided := make(map[uuid.UUID]bool, len(validity))
	for _, item := range validity {
		voided[item.OperationID] = item.Voided
	}
	for i, id := range operationIDs {
		entries[i].Voided = voided[id]
	}
	return BalancesByCurrency(entries)
}
