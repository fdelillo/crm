package party

import (
	"context"
	"fmt"
	"strings"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party/store"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/textsearch"
	"github.com/google/uuid"
)

// ListFilter is the query of List. Limit and Offset are validated by the caller (1..100 and 0..10000, 003/DD-19).
type ListFilter struct {
	Query           string // as typed; the service folds it
	Role            *Role
	IncludeArchived bool
	Limit           int
	Offset          int
}

// Page is a page of the list; HasMore says another one follows.
type Page struct {
	Items   []Summary
	HasMore bool
}

// List returns the parties the caller can see, with the roles it can see in each, and searches them when the term is
// not blank: the term is found in any part of the folded name or email, and a term of three or more digits (and
// separators) also in the document and the exact form of the phones. Names that start with the term come first, then
// alphabetical order. A role filter the caller cannot see is an empty page, not an error. Archived parties only with
// IncludeArchived. Three queries per page, not one per row.
// T-003-B402 (003/FR-004, DD-5, DD-6, DD-19, INV-6, INV-15)
func (s *Service) List(ctx context.Context, p authz.Principal, f ListFilter) (Page, error) {
	var visible []string
	for _, r := range roleOrder {
		if canSee(p.Role, r) && (f.Role == nil || *f.Role == r) {
			visible = append(visible, string(r))
		}
	}
	page := Page{Items: []Summary{}}
	if len(visible) == 0 {
		return page, nil
	}
	term := textsearch.Fold(f.Query)
	params := store.ListPartiesParams{TenantID: p.TenantID, IncludeArchived: f.IncludeArchived, Roles: visible,
		HasQuery: term != "", RowLimit: int32(f.Limit + 1), RowOffset: int32(f.Offset)}
	if params.HasQuery {
		params.Pattern = "%" + textsearch.EscapeLike(term) + "%"
		params.PrefixPattern = textsearch.EscapeLike(term) + "%"
		if digits, ok := numericQuery(strings.TrimSpace(f.Query)); ok {
			params.NumericQuery, params.DigitsPattern = true, "%"+digits+"%"
		}
	}
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		rows, err := q.ListParties(ctx, params)
		if err != nil {
			return fmt.Errorf("party: list parties: %w", db.MapError(err))
		}
		if page.HasMore = len(rows) > f.Limit; page.HasMore {
			rows = rows[:f.Limit]
		}
		if len(rows) == 0 {
			return nil
		}
		ids := make([]uuid.UUID, len(rows))
		for i, r := range rows {
			ids[i] = r.ID
		}
		roleRows, err := q.ListRolesForParties(ctx, store.ListRolesForPartiesParams{TenantID: p.TenantID, PartyIds: ids})
		if err != nil {
			return fmt.Errorf("party: list roles for parties: %w", db.MapError(err))
		}
		phoneRows, err := q.PrimaryPhonesForParties(ctx, store.PrimaryPhonesForPartiesParams{TenantID: p.TenantID, PartyIds: ids})
		if err != nil {
			return fmt.Errorf("party: primary phones for parties: %w", db.MapError(err))
		}
		roles := map[uuid.UUID][]Role{}
		for _, r := range roleRows {
			if role := Role(r.Role); canSee(p.Role, role) {
				roles[r.PartyID] = append(roles[r.PartyID], role)
			}
		}
		phones := map[uuid.UUID]Phone{}
		for _, ph := range phoneRows {
			phones[ph.PartyID] = phoneFromRow(ph)
		}
		for _, r := range rows {
			item := Summary{ID: r.ID, Name: r.Name, Kind: Kind(r.Kind), Roles: roles[r.ID], Email: textFrom(r.Email), Archived: r.ArchivedAt != nil}
			if ph, ok := phones[r.ID]; ok {
				item.PrimaryPhone = &ph
			}
			page.Items = append(page.Items, item)
		}
		return nil
	})
	if err != nil {
		return Page{}, err
	}
	return page, nil
}
