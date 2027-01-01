package ledger

import (
	"context"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/ledger/store"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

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
	OpeningPayables []OpeningPayable `json:"opening_payables,omitempty"`
	PartnerTotals   *PartnerTotals   `json:"partner_totals,omitempty"`
	AsOf            *string          `json:"as_of"`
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
		if _, err := q.GetPartyRole(ctx, store.GetPartyRoleParams{TenantID: tenantID, PartyID: partyID, Role: string(role)}); err != nil {
			return db.MapError(err)
		}
		ledgers, err := q.ListLedgersForParty(ctx, store.ListLedgersForPartyParams{TenantID: tenantID, PartyID: partyID, Role: string(role)})
		if err != nil {
			return db.MapError(err)
		}
		amounts := map[string]int64{"ARS": 0, "USD": 0}
		for _, ledgerRow := range ledgers {
			rows, err := q.ListLedgerEntries(ctx, store.ListLedgerEntriesParams{TenantID: tenantID, LedgerID: ledgerRow.ID})
			if err != nil {
				return db.MapError(err)
			}
			for _, row := range rows {
				if asOf != nil && row.EffectiveOn.Time.After(*asOf) {
					continue
				}
				if !row.Voided {
					amounts[row.Currency] += row.SignedAmountCents
				}
			}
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
			for _, row := range ledgers {
				payables, err := q.ListOpeningPayables(ctx, store.ListOpeningPayablesParams{TenantID: tenantID, LedgerID: row.ID, AsOf: cut})
				if err != nil {
					return db.MapError(err)
				}
				for _, payable := range payables {
					result.OpeningPayables = append(result.OpeningPayables, OpeningPayable{OpeningID: payable.ID, OperationID: payable.OperationID,
						EffectiveOn: payable.EffectiveOn.Time.Format("2006-01-02"), Amount: SignedMoney{AmountCents: payable.AmountCents, Currency: payable.Currency},
						Pending: SignedMoney{AmountCents: payable.AmountCents, Currency: payable.Currency}})
				}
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
	for _, ledgerRow := range ledgers {
		rows, err := q.ListLedgerEntries(ctx, store.ListLedgerEntriesParams{TenantID: tenantID, LedgerID: ledgerRow.ID})
		if err != nil {
			return nil, fmt.Errorf("ledger: list role entries: %w", db.MapError(err))
		}
		for _, row := range rows {
			entries = append(entries, Entry{Currency: row.Currency, SignedCents: row.SignedAmountCents, Voided: row.Voided})
		}
	}
	return BalancesByCurrency(entries)
}
