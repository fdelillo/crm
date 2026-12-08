package party

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party/store"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// maxDuplicateMatches is how many visible matches an answer lists (003/DD-9).
const maxDuplicateMatches = 10

// MatchField is what of a probe coincided with a stored party.
type MatchField string

const (
	MatchPhone MatchField = "phone"
	MatchEmail MatchField = "email"
	MatchTaxID MatchField = "tax_id"
)

// DuplicateProbe is the body of POST /parties/possible-duplicates, as the form has it (not normalized).
type DuplicateProbe struct {
	Phones  []string // up to 5
	Email   *string
	TaxID   *string
	Exclude *uuid.UUID
}

// DuplicateMatch is a visible party that coincides, and on which of the criteria.
type DuplicateMatch struct {
	Party     Summary
	MatchedOn []MatchField // in the order phone, email, tax_id
}

// Duplicates is the answer: up to ten visible matches and the count of the ones the caller cannot see.
type Duplicates struct {
	Matches          []DuplicateMatch
	HiddenMatchCount int
}

// candidate is a party that coincides with the probe: the three queries return the same columns in different types.
type candidate struct {
	id         uuid.UUID
	searchName string
	name       string
	kind       string
	email      pgtype.Text
	archived   bool
	visible    bool
	matchedOn  []MatchField
}

// FindPossibleDuplicates answers which parties of the company already have a phone, email or document of the probe,
// so the form can warn while it is filled; it never blocks the creation (003/P-5). Each criterion is normalized with
// the same functions that write the stored columns (003/INV-12): a phone by its notice key (the last eight digits, or
// the whole number when it has six or seven), an email in lower case, a document by its key. A value that cannot be
// normalized matches nothing and is not an error. Archived parties are included. At most ten matches the caller can
// see come back, in alphabetical order, with what coincided; the others are only counted in HiddenMatchCount. Exclude
// leaves out the party being edited. It is a query: it writes and audits nothing (003/DD-21).
// T-003-B502 (003/FR-005, DD-9, DD-21, INV-6, INV-12)
func (s *Service) FindPossibleDuplicates(ctx context.Context, p authz.Principal, probe DuplicateProbe) (Duplicates, error) {
	out := Duplicates{Matches: []DuplicateMatch{}}
	var keys []string
	for _, raw := range probe.Phones {
		if _, normalized, code := normalizePhone(raw); code == "" {
			if key := phoneMatchKey(normalized); !slices.Contains(keys, key) {
				keys = append(keys, key)
			}
		}
	}
	var email, documentKeyValue string
	if probe.Email != nil {
		if normalized, code := normalizeEmail(*probe.Email); code == "" {
			email = normalized
		}
	}
	if probe.TaxID != nil {
		if digits, code := normalizeTaxID(*probe.TaxID); code == "" && digits != "" {
			documentKeyValue = documentKey(digits)
		}
	}
	if len(keys) == 0 && email == "" && documentKeyValue == "" {
		return out, nil
	}

	visibleRoles := make([]string, 0, len(roleOrder))
	for _, r := range roleOrder {
		if canSee(p.Role, r) {
			visibleRoles = append(visibleRoles, string(r))
		}
	}
	exclude := uuid.NullUUID{}
	if probe.Exclude != nil {
		exclude = uuid.NullUUID{UUID: *probe.Exclude, Valid: true}
	}
	var found []*candidate
	byID := map[uuid.UUID]*candidate{}
	add := func(field MatchField, c candidate) {
		if known, ok := byID[c.id]; ok {
			known.matchedOn = append(known.matchedOn, field)
			return
		}
		c.matchedOn = []MatchField{field}
		byID[c.id] = &c
		found = append(found, &c)
	}
	var visible []*candidate
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		// Phone, email and document, in that order: matchedOn comes out in the order the contract states.
		if len(keys) > 0 {
			rows, err := q.FindPartiesByPhoneKeys(ctx, store.FindPartiesByPhoneKeysParams{TenantID: p.TenantID, Roles: visibleRoles, ExcludeID: exclude, Keys: keys})
			if err != nil {
				return fmt.Errorf("party: find parties by phone keys: %w", db.MapError(err))
			}
			for _, r := range rows {
				add(MatchPhone, candidate{r.ID, r.SearchName, r.Name, r.Kind, r.Email, r.ArchivedAt != nil, r.Visible, nil})
			}
		}
		if email != "" {
			rows, err := q.FindPartiesByEmail(ctx, store.FindPartiesByEmailParams{TenantID: p.TenantID, Roles: visibleRoles, ExcludeID: exclude, Email: email})
			if err != nil {
				return fmt.Errorf("party: find parties by email: %w", db.MapError(err))
			}
			for _, r := range rows {
				add(MatchEmail, candidate{r.ID, r.SearchName, r.Name, r.Kind, r.Email, r.ArchivedAt != nil, r.Visible, nil})
			}
		}
		if documentKeyValue != "" {
			rows, err := q.FindPartiesByDocumentKey(ctx, store.FindPartiesByDocumentKeyParams{TenantID: p.TenantID, Roles: visibleRoles, ExcludeID: exclude, DocumentKey: documentKeyValue})
			if err != nil {
				return fmt.Errorf("party: find parties by document key: %w", db.MapError(err))
			}
			for _, r := range rows {
				add(MatchTaxID, candidate{r.ID, r.SearchName, r.Name, r.Kind, r.Email, r.ArchivedAt != nil, r.Visible, nil})
			}
		}
		for _, c := range found {
			if c.visible {
				visible = append(visible, c)
			} else {
				out.HiddenMatchCount++
			}
		}
		slices.SortFunc(visible, func(a, b *candidate) int {
			return cmp.Or(cmp.Compare(a.searchName, b.searchName), bytes.Compare(a.id[:], b.id[:]))
		})
		if len(visible) > maxDuplicateMatches {
			visible = visible[:maxDuplicateMatches]
		}
		if len(visible) == 0 {
			return nil
		}
		ids := make([]uuid.UUID, len(visible))
		for i, c := range visible {
			ids[i] = c.id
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
		for _, c := range visible {
			summary := Summary{ID: c.id, Name: c.name, Kind: Kind(c.kind), Roles: roles[c.id], Email: textFrom(c.email), Archived: c.archived}
			if ph, ok := phones[c.id]; ok {
				summary.PrimaryPhone = &ph
			}
			out.Matches = append(out.Matches, DuplicateMatch{Party: summary, MatchedOn: c.matchedOn})
		}
		return nil
	})
	if err != nil {
		return Duplicates{}, err
	}
	return out, nil
}
