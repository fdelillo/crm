package party

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party/store"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/textsearch"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Patch tells an absent field (Set == false) from a present one, null included.
type Patch[T any] struct {
	Set   bool
	Value T
}

// Changes is the PATCH of a party. Name, Kind and Phones do not admit null (a 400 when decoding); Phones replaces the
// whole list and an empty one clears it.
type Changes struct {
	Name    Patch[string]
	Kind    Patch[Kind]
	TaxID   Patch[*string] // null or "" -> no document
	Phones  Patch[[]PhoneInput]
	Email   Patch[*string]
	Address Patch[*string]
	Notes   Patch[*string]
}

func (c Changes) empty() bool {
	return !c.Name.Set && !c.Kind.Set && !c.TaxID.Set && !c.Phones.Set && !c.Email.Set && !c.Address.Set && !c.Notes.Set
}

// roleOrder is the order roles are listed, stored and audited in (data-model.md §6).
var roleOrder = []Role{RoleCustomer, RoleSupplier, RoleEmployee, RolePartner}

func validRole(r Role) bool { return slices.Contains(roleOrder, r) }

// forUser is the party as a user may see it: only the active roles the user can see, and the reference pay of the
// employee only for who can give that role (003/INV-6). A party with no role the user can see does not exist for them.
func (p Party) forUser(user authz.Role) (Party, bool) {
	var visible []RoleAssignment
	for _, r := range p.Roles {
		if !canSee(user, r.Role) {
			continue
		}
		if r.ReferencePay != nil && !canManage(user, RoleEmployee) {
			r.ReferencePay = nil
		}
		visible = append(visible, r)
	}
	if len(visible) == 0 {
		return Party{}, false
	}
	p.Roles = visible
	return p, true
}

// Get returns a party of the company, archived or not, as the caller may see it. One that does not exist, is another
// company's or has no role the caller can see is ErrNotFound: the three look the same (003/INV-6, DD-5).
// T-003-B402 (003/FR-001, DD-5, INV-6)
func (s *Service) Get(ctx context.Context, p authz.Principal, id uuid.UUID) (Party, error) {
	var out Party
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		full, err := readParty(ctx, store.New(tx), p.TenantID, id, false)
		if err != nil {
			return err
		}
		visible, ok := full.forUser(p.Role)
		if !ok {
			return ErrNotFound
		}
		out = visible
		return nil
	})
	if err != nil {
		return Party{}, err
	}
	return out, nil
}

// Create adds a party with its roles, phones and contact data in one transaction. Each role asked for must be one the
// caller can give (authz.ErrForbidden, decided before the fields: 003/DD-10); then the fields are validated and every
// problem comes back at once as FieldErrors with the contract paths. A possible duplicate never prevents the creation.
// T-003-B402 (003/FR-001, DD-5, DD-6, DD-10, INV-2, INV-5, INV-9, INV-12)
func (s *Service) Create(ctx context.Context, p authz.Principal, in NewParty, meta RequestMeta) (Party, error) {
	for _, r := range in.Roles {
		if validRole(r) && !canManage(p.Role, r) { // an unknown role is a field error, not a permission one
			return Party{}, authz.ErrForbidden
		}
	}
	in, fields := normalizeNewParty(in)
	if fields != nil {
		return Party{}, fields
	}
	roles := slices.DeleteFunc(slices.Clone(roleOrder), func(r Role) bool { return !slices.Contains(in.Roles, r) })
	phones := phonesWithExactForm(in.Phones)
	id, err := uuid.NewV7()
	if err != nil {
		return Party{}, fmt.Errorf("party: new party id: %w", err)
	}
	var created Party
	err = s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		now := storedInstant(s.clock.Now())
		email, emailSearch := emailColumns(in.Email)
		if err := q.InsertParty(ctx, store.InsertPartyParams{ID: id, TenantID: p.TenantID, Name: in.Name, SearchName: textsearch.Fold(in.Name),
			Kind: string(in.Kind), TaxID: textColumn(in.TaxID), Email: email, EmailSearch: emailSearch,
			Address: textColumn(in.Address), Notes: textColumn(in.Notes), Now: now}); err != nil {
			return fmt.Errorf("party: insert party: %w", db.MapError(err))
		}
		roleParams := store.InsertPartyRolesParams{TenantID: p.TenantID, PartyID: id, Roles: roleNames(roles), Now: now}
		if pay := in.EmployeeReferencePay; pay != nil {
			roleParams.EmployeePayCents = pgtype.Int8{Int64: pay.Amount.AmountCents, Valid: true}
			roleParams.EmployeePayCurrency = pgtype.Text{String: pay.Amount.Currency, Valid: true}
			roleParams.EmployeePayPeriod = pgtype.Text{String: string(pay.Period), Valid: true}
		}
		if err := q.InsertPartyRoles(ctx, roleParams); err != nil {
			return fmt.Errorf("party: insert party roles: %w", db.MapError(err))
		}
		if err := insertPhones(ctx, q, p.TenantID, id, phones, now); err != nil {
			return err
		}
		w := partyWriter{s: s, p: p, meta: meta, id: id}
		if err := w.record(ctx, tx, "party.created", map[string]any{"kind": string(in.Kind), "roles": roleNames(roles)}); err != nil {
			return err
		}
		full, err := readParty(ctx, q, p.TenantID, id, false)
		if err != nil {
			return err
		}
		created, _ = full.forUser(p.Role) // the caller can give every role it created, so it can see them
		return nil
	})
	if err != nil {
		return Party{}, err
	}
	return created, nil
}

// Update applies a partial change under the party's lock: it merges what the row holds now with the present fields,
// and writes and audits only the fields that end up different. Nothing different writes and audits nothing and
// updated_at stays. The fields are validated first (422), then the party is looked up (ErrNotFound if it is not the
// company's or not visible), then the caller must be able to edit the contact through some active role
// (authz.ErrForbidden), and the result must keep a phone or an email (FieldErrors{phones: required}).
// Changes with no field is ErrMalformedChanges. An archived party can be edited and stays archived.
// T-003-B402 (003/FR-001, FR-009, DD-5, DD-10, DD-15, DD-18, INV-2, INV-5, INV-9, INV-10)
func (s *Service) Update(ctx context.Context, p authz.Principal, id uuid.UUID, ch Changes, meta RequestMeta) (Party, error) {
	if ch.empty() {
		return Party{}, ErrMalformedChanges
	}
	n, fields := normalizeChanges(ch)
	if fields != nil {
		return Party{}, fields
	}
	canEdit := func(user authz.Role, current Party) bool {
		return slices.ContainsFunc(current.Roles, func(r RoleAssignment) bool { return canManage(user, r.Role) })
	}
	return s.writeParty(ctx, p, id, meta, canEdit, func(ctx context.Context, w partyWriter, current Party) (bool, error) {
		var changed []string // in the order of the audit catalog: name, kind, tax_id, phones, email, address, notes
		write := store.UpdatePartyFieldsParams{TenantID: p.TenantID, ID: id, Now: w.now}
		if n.name != nil && *n.name != current.Name {
			write.SetName, write.Name, write.SearchName = true, *n.name, textsearch.Fold(*n.name)
			changed = append(changed, "name")
		}
		if n.kind != nil && *n.kind != current.Kind {
			write.SetKind, write.Kind = true, string(*n.kind)
			changed = append(changed, "kind")
		}
		if n.taxID != nil && !equalText(n.taxID.value, current.TaxID) {
			write.SetTaxID, write.TaxID = true, textColumn(n.taxID.value)
			changed = append(changed, "tax_id")
		}
		phones, phonesChanged := current.Phones, false
		if n.phones != nil && !equalPhones(*n.phones, current.Phones) {
			phones, phonesChanged = *n.phones, true
			changed = append(changed, "phones")
		}
		email := current.Email
		if n.email != nil && !equalText(n.email.value, current.Email) {
			email = n.email.value
			write.SetEmail = true
			write.Email, write.EmailSearch = emailColumns(email)
			changed = append(changed, "email")
		}
		if n.address != nil && !equalText(n.address.value, current.Address) {
			write.SetAddress, write.Address = true, textColumn(n.address.value)
			changed = append(changed, "address")
		}
		if n.notes != nil && !equalText(n.notes.value, current.Notes) {
			write.SetNotes, write.Notes = true, textColumn(n.notes.value)
			changed = append(changed, "notes")
		}
		// 003/INV-2: the rule is on the result, read under the lock, so a concurrent edit cannot undo it.
		if len(phones) == 0 && email == nil {
			return false, FieldErrors{"phones": "required"}
		}
		if len(changed) == 0 {
			return false, nil
		}
		if err := w.q.UpdatePartyFields(ctx, write); err != nil {
			return false, fmt.Errorf("party: update party: %w", db.MapError(err))
		}
		if phonesChanged {
			if err := w.q.DeletePartyPhones(ctx, store.DeletePartyPhonesParams{TenantID: p.TenantID, PartyID: id}); err != nil {
				return false, fmt.Errorf("party: delete party phones: %w", db.MapError(err))
			}
			if err := insertPhones(ctx, w.q, p.TenantID, id, phones, w.now); err != nil {
				return false, err
			}
		}
		return true, w.record(ctx, w.tx, "party.updated", map[string]any{"fields": changed})
	})
}

// partyWriter is what a write on one party needs once it holds the party's lock.
type partyWriter struct {
	s    *Service
	p    authz.Principal
	meta RequestMeta
	id   uuid.UUID
	q    *store.Queries
	tx   db.Tx
	now  time.Time
}

func (w partyWriter) record(ctx context.Context, tx db.Tx, action string, data map[string]any) error {
	return w.s.audit.Record(ctx, tx, audit.Entry{TenantID: w.p.TenantID, ActorUserID: &w.p.UserID, Action: action,
		TargetType: "party", TargetID: &w.id, Data: data, IP: w.meta.IP, UserAgent: w.meta.UserAgent})
}

// writeParty is the skeleton of the writes on an existing party: lock its row (the first statement, 003/INV-7), read
// it, apply the visibility and the permission rule, read the clock under the lock (a write that waited must not stamp
// an older updated_at over the change that held it), and let decide validate the result, write and audit. It reports
// whether it wrote; the party returned is the one the caller may see after the write. A party that is not there, is
// not the company's or is not visible is ErrNotFound; one that is visible but fails allowed is authz.ErrForbidden.
func (s *Service) writeParty(ctx context.Context, p authz.Principal, id uuid.UUID, meta RequestMeta,
	allowed func(user authz.Role, current Party) bool,
	decide func(ctx context.Context, w partyWriter, current Party) (wrote bool, err error)) (Party, error) {
	var out Party
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		current, err := readParty(ctx, q, p.TenantID, id, true)
		if err != nil {
			return err
		}
		visible, ok := current.forUser(p.Role)
		if !ok {
			return ErrNotFound
		}
		if !allowed(p.Role, current) {
			return authz.ErrForbidden
		}
		w := partyWriter{s: s, p: p, meta: meta, id: id, q: q, tx: tx, now: storedInstant(s.clock.Now())}
		wrote, err := decide(ctx, w, current)
		if err != nil {
			return err
		}
		out = visible
		if !wrote {
			return nil
		}
		after, err := readParty(ctx, q, p.TenantID, id, false)
		if err != nil {
			return err
		}
		out, _ = after.forUser(p.Role)
		return nil
	})
	if err != nil {
		return Party{}, err
	}
	return out, nil
}

// readParty reads a party with all its active roles and its phones; the caller filters them for who asks. With lock it
// is the first statement of a write (LockParty); the roles are read after it, so they are what the lock protects.
func readParty(ctx context.Context, q *store.Queries, tenantID, id uuid.UUID, lock bool) (Party, error) {
	var row store.AppParty
	var err error
	if lock {
		row, err = q.LockParty(ctx, store.LockPartyParams{TenantID: tenantID, ID: id})
	} else {
		row, err = q.GetParty(ctx, store.GetPartyParams{TenantID: tenantID, ID: id})
	}
	if err != nil {
		return Party{}, partyReadError("read", err)
	}
	roles, err := q.ListPartyRoles(ctx, store.ListPartyRolesParams{TenantID: tenantID, PartyID: id})
	if err != nil {
		return Party{}, fmt.Errorf("party: list party roles: %w", db.MapError(err))
	}
	phones, err := q.ListPartyPhones(ctx, store.ListPartyPhonesParams{TenantID: tenantID, PartyID: id})
	if err != nil {
		return Party{}, fmt.Errorf("party: list party phones: %w", db.MapError(err))
	}
	out := Party{ID: row.ID, Name: row.Name, Kind: Kind(row.Kind), TaxID: textFrom(row.TaxID), Email: textFrom(row.Email),
		Address: textFrom(row.Address), Notes: textFrom(row.Notes), Archived: row.ArchivedAt != nil,
		CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC()}
	for _, r := range roles {
		out.Roles = append(out.Roles, roleAssignmentFromRow(r))
	}
	for _, ph := range phones {
		out.Phones = append(out.Phones, phoneFromRow(ph))
	}
	return out, nil
}

// partyReadError turns "no row" into ErrNotFound, so no handler needs to know about platform/db.
func partyReadError(what string, err error) error {
	mapped := db.MapError(err)
	if errors.Is(mapped, db.ErrNotFound) {
		return ErrNotFound
	}
	return fmt.Errorf("party: %s party: %w", what, mapped)
}

func roleAssignmentFromRow(r store.AppPartyRole) RoleAssignment {
	out := RoleAssignment{Role: Role(r.Role)}
	// The table keeps the three values together or none (party_roles_reference_pay_complete_chk).
	if r.ReferencePayCents.Valid && r.ReferencePayCurrency.Valid && r.ReferencePayPeriod.Valid {
		out.ReferencePay = &ReferencePay{Amount: Money{AmountCents: r.ReferencePayCents.Int64, Currency: r.ReferencePayCurrency.String},
			Period: PayPeriod(r.ReferencePayPeriod.String)}
	}
	return out
}

func phoneFromRow(r store.AppPartyPhone) Phone {
	return Phone{Number: r.Number, NormalizedNumber: r.NormalizedNumber, Label: textFrom(r.Label)}
}

// phonesWithExactForm derives the exact form of phones that normalizeNewParty or normalizeChanges already validated.
func phonesWithExactForm(inputs []PhoneInput) []Phone {
	out := make([]Phone, len(inputs))
	for i, in := range inputs {
		number, exact, _ := normalizePhone(in.Number)
		out[i] = Phone{Number: number, NormalizedNumber: exact, Label: in.Label}
	}
	return out
}

// insertPhones writes the whole list in one statement; position is the place in the list, 1 first.
func insertPhones(ctx context.Context, q *store.Queries, tenantID, partyID uuid.UUID, phones []Phone, now time.Time) error {
	if len(phones) == 0 {
		return nil
	}
	params := store.InsertPartyPhonesParams{TenantID: tenantID, PartyID: partyID, Now: now}
	for _, ph := range phones {
		params.Numbers = append(params.Numbers, ph.Number)
		params.Labels = append(params.Labels, deref(ph.Label)) // never "": the service stores a blank label as none
		params.NormalizedNumbers = append(params.NormalizedNumbers, ph.NormalizedNumber)
	}
	if err := q.InsertPartyPhones(ctx, params); err != nil {
		return fmt.Errorf("party: insert party phones: %w", db.MapError(err))
	}
	return nil
}

// normalizedChanges is Changes after validation: a nil field was absent; the *string fields carry the new value,
// nil inside meaning "none".
type normalizedChanges struct {
	name                         *string
	kind                         *Kind
	taxID, email, address, notes *optionalText
	phones                       *[]Phone
}

type optionalText struct{ value *string }

// normalizeChanges validates the present fields of a PATCH with the same rules as the creation, and returns every
// problem at once with the contract paths. T-003-B402 (003/DD-10, DD-18): blank optional text is none.
func normalizeChanges(ch Changes) (normalizedChanges, FieldErrors) {
	var n normalizedChanges
	errs := FieldErrors{}
	if ch.Name.Set {
		name, code := normalizeRequiredText(ch.Name.Value, 120)
		errs.add("name", code)
		n.name = &name
	}
	if ch.Kind.Set {
		kind := ch.Kind.Value
		if kind != KindPerson && kind != KindCompany {
			errs["kind"] = "invalid_value"
		}
		n.kind = &kind
	}
	if ch.TaxID.Set {
		var value string
		if ch.TaxID.Value != nil {
			var code string
			value, code = normalizeTaxID(*ch.TaxID.Value)
			errs.add("tax_id", code)
		}
		n.taxID = &optionalText{value: nonEmpty(value)}
	}
	if ch.Phones.Set {
		phones, phoneErrs := normalizePhones(ch.Phones.Value)
		errs.merge(phoneErrs)
		n.phones = &phones
	}
	if ch.Email.Set {
		var value string
		if ch.Email.Value != nil {
			var code string
			value, code = normalizeEmail(*ch.Email.Value)
			errs.add("email", code)
		}
		n.email = &optionalText{value: nonEmpty(value)}
	}
	if ch.Address.Set {
		text, code := normalizeOptionalText(deref(ch.Address.Value), 300)
		errs.add("address", code)
		n.address = &optionalText{value: text}
	}
	if ch.Notes.Set {
		text, code := normalizeOptionalText(deref(ch.Notes.Value), 2000)
		errs.add("notes", code)
		n.notes = &optionalText{value: text}
	}
	if len(errs) > 0 {
		return normalizedChanges{}, errs
	}
	return n, nil
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func roleNames(roles []Role) []string {
	out := make([]string, len(roles))
	for i, r := range roles {
		out[i] = string(r)
	}
	return out
}

func textColumn(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func textFrom(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

// emailColumns are the email and its search column, which are written together or not at all (003/INV-5).
func emailColumns(email *string) (pgtype.Text, pgtype.Text) {
	if email == nil {
		return pgtype.Text{}, pgtype.Text{}
	}
	folded := textsearch.Fold(*email)
	return pgtype.Text{String: *email, Valid: true}, pgtype.Text{String: folded, Valid: true}
}

func equalText(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func equalPhones(a, b []Phone) bool {
	return slices.EqualFunc(a, b, func(x, y Phone) bool {
		return x.Number == y.Number && x.NormalizedNumber == y.NormalizedNumber && equalText(x.Label, y.Label)
	})
}

// storedInstant is t as a timestamptz column keeps it (UTC, microseconds), so the party a write returns prints the
// same instants as the next read of it.
func storedInstant(t time.Time) time.Time { return t.UTC().Truncate(time.Microsecond) }
