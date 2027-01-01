package ledger

import (
	"context"
	"fmt"
	"time"

	identitystore "github.com/fdelillo/crm/internal/identity/store"
	"github.com/fdelillo/crm/internal/ledger/store"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

type EntryView struct {
	ID          uuid.UUID   `json:"id"`
	OperationID uuid.UUID   `json:"operation_id"`
	Kind        string      `json:"kind"`
	SourceID    uuid.UUID   `json:"source_id"`
	EffectiveOn string      `json:"effective_on"`
	CreatedAt   time.Time   `json:"created_at"`
	Description string      `json:"description"`
	Amount      SignedMoney `json:"amount"`
	ProjectID   *uuid.UUID  `json:"project_id"`
	Author      struct {
		ID   uuid.UUID `json:"id"`
		Name string    `json:"name"`
	} `json:"author"`
	Void           any         `json:"void"`
	RunningBalance SignedMoney `json:"running_balance"`
}

type EntryPage struct {
	Items          []EntryView `json:"items"`
	HasMore        bool        `json:"has_more"`
	CurrentBalance SignedMoney `json:"current_balance"`
}

type EntryFilter struct {
	Currency  string
	From      *time.Time
	To        *time.Time
	Status    string
	Limit     int
	Offset    int
	ProjectID *uuid.UUID
}

// Entries projects the whole ledger first, then applies presentation filters and pagination.
func (s *Service) Entries(ctx context.Context, tenantID, partyID uuid.UUID, role party.Role, filter EntryFilter) (EntryPage, error) {
	result := EntryPage{Items: []EntryView{}}
	err := s.runner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		if _, err := q.GetPartyRole(ctx, store.GetPartyRoleParams{TenantID: tenantID, PartyID: partyID, Role: string(role)}); err != nil {
			return db.MapError(err)
		}
		ledgers, err := q.ListLedgersForParty(ctx, store.ListLedgersForPartyParams{TenantID: tenantID, PartyID: partyID, Role: string(role)})
		if err != nil {
			return db.MapError(err)
		}
		var rows []store.ListLedgerEntriesRow
		for _, ledgerRow := range ledgers {
			if ledgerRow.Currency != filter.Currency {
				continue
			}
			entries, err := q.ListLedgerEntries(ctx, store.ListLedgerEntriesParams{TenantID: tenantID, LedgerID: ledgerRow.ID})
			if err != nil {
				return db.MapError(err)
			}
			rows = append(rows, entries...)
		}
		if len(rows) > 20000 {
			return fmt.Errorf("ledger history exceeds supported projection")
		}
		balance := int64(0)
		visible := make([]EntryView, 0, len(rows))
		ids := make([]uuid.UUID, 0, len(rows))
		for _, row := range rows {
			if !row.Voided {
				balance += row.SignedAmountCents
			}
			if row.ActorUserID != uuid.Nil {
				ids = append(ids, row.ActorUserID)
			}
			if filter.Status == "active" && row.Voided || filter.Status == "voided" && !row.Voided {
				continue
			}
			if filter.From != nil && row.EffectiveOn.Time.Before(*filter.From) || filter.To != nil && row.EffectiveOn.Time.After(*filter.To) {
				continue
			}
			item := EntryView{ID: row.ID, OperationID: row.OperationID, Kind: row.Kind, SourceID: row.SourceID, EffectiveOn: row.EffectiveOn.Time.Format("2006-01-02"), CreatedAt: row.CreatedAt,
				Description: row.Description, Amount: SignedMoney{AmountCents: row.SignedAmountCents, Currency: row.Currency}, RunningBalance: SignedMoney{AmountCents: balance, Currency: row.Currency}}
			item.Author.ID = row.ActorUserID
			visible = append(visible, item)
		}
		if filter.ProjectID != nil {
			visible = []EntryView{}
		}
		names, err := identitystore.New(tx).GetAuthors(ctx, identitystore.GetAuthorsParams{TenantID: tenantID, Ids: ids})
		if err != nil {
			return db.MapError(err)
		}
		byID := map[uuid.UUID]string{}
		for _, author := range names {
			if author.Name.Valid {
				byID[author.ID] = author.Name.String
			}
		}
		for i := range visible {
			visible[i].Author.Name = byID[visible[i].Author.ID]
		}
		result.CurrentBalance = SignedMoney{AmountCents: balance, Currency: filter.Currency}
		start := filter.Offset
		if start > len(visible) {
			start = len(visible)
		}
		end := start + filter.Limit
		if end > len(visible) {
			end = len(visible)
		}
		result.Items = visible[start:end]
		result.HasMore = end < len(visible)
		return nil
	})
	return result, err
}
