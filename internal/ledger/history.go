package ledger

import (
	"context"
	"time"

	"github.com/fdelillo/crm/internal/ledger/store"
	"github.com/fdelillo/crm/internal/operation"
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

type EntryAuthor struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type EntryVoid struct {
	ID        uuid.UUID   `json:"id"`
	Reason    string      `json:"reason"`
	Author    EntryAuthor `json:"author"`
	CreatedAt time.Time   `json:"created_at"`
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
		if _, err := s.roles.LockRoleReferenceInTx(ctx, tx, tenantID, partyID, role); err != nil {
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
			if len(rows) > 20000 {
				return ErrLedgerTooLarge
			}
		}
		refs, err := (operation.Operations{}).ReferencesInTx(ctx, tx, tenantID, operationIDs(rows))
		if err != nil {
			return db.MapError(err)
		}
		balance := int64(0)
		visible := make([]EntryView, 0, len(rows))
		ids := make([]uuid.UUID, 0, len(rows))
		for _, row := range rows {
			ref, ok := refs[row.OperationID]
			if !ok {
				return operation.ErrIntegrity
			}
			voided := ref.Void != nil
			if !voided {
				if _, err := BalancesByCurrency([]Entry{{Currency: filter.Currency, SignedCents: balance}, {Currency: row.Currency, SignedCents: row.SignedAmountCents}}); err != nil {
					return ErrInvalidLedger
				}
				balance += row.SignedAmountCents
			}
			if ref.ActorID != uuid.Nil {
				ids = append(ids, ref.ActorID)
			}
			if ref.Void != nil && ref.Void.ActorID != uuid.Nil {
				ids = append(ids, ref.Void.ActorID)
			}
			if filter.Status == "active" && voided || filter.Status == "voided" && !voided {
				continue
			}
			if filter.From != nil && row.EffectiveOn.Time.Before(*filter.From) || filter.To != nil && row.EffectiveOn.Time.After(*filter.To) {
				continue
			}
			item := EntryView{ID: row.ID, OperationID: row.OperationID, Kind: row.Kind, SourceID: row.SourceID, EffectiveOn: row.EffectiveOn.Time.Format("2006-01-02"), CreatedAt: row.CreatedAt,
				Description: row.Description, Amount: SignedMoney{AmountCents: row.SignedAmountCents, Currency: row.Currency}, RunningBalance: SignedMoney{AmountCents: balance, Currency: row.Currency}}
			if voided {
				item.Void = EntryVoid{ID: ref.Void.ID, Reason: ref.Void.Reason, Author: EntryAuthor{ID: ref.Void.ActorID}, CreatedAt: ref.Void.CreatedAt}
			}
			item.Author.ID = ref.ActorID
			visible = append(visible, item)
		}
		if filter.ProjectID != nil {
			visible = []EntryView{}
		}
		authors, err := s.authors.AuthorsInTx(ctx, tx, tenantID, ids)
		if err != nil {
			return db.MapError(err)
		}
		for i := range visible {
			visible[i].Author.Name = authors[visible[i].Author.ID].Name
			if void, ok := visible[i].Void.(EntryVoid); ok {
				void.Author.Name = authors[void.Author.ID].Name
				visible[i].Void = void
			}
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

func operationIDs(rows []store.ListLedgerEntriesRow) []uuid.UUID {
	ids := make([]uuid.UUID, len(rows))
	for i := range rows {
		ids[i] = rows[i].OperationID
	}
	return ids
}
