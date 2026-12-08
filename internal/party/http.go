package party

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
	maxListOffset    = 10000
	maxSearchTerm    = 100
)

// RegisterRoutes expects Authenticate outside the group it receives. Every route sits behind
// RequirePermission(CustomersManage), so the base permission is decided before the body is read or the party is looked
// up (001/INV-12); the rules by role of the party are decided by the service, and by the handler of the creation, which
// answers 403 for a role the caller cannot give before it validates a field (003/DD-10).
// T-003-B404 (003/DD-5, DD-10, DD-12, DD-18, INV-11, INV-13): list, create, read and edit.
// T-003-B504 (003/DD-9, DD-21, S-6, INV-13): possible duplicates, a query that travels in a POST body and is never logged.
// T-003-B704 (003/DD-5, INV-11): archive and restore a party.
// T-003-B604 (003/DD-5, DD-20, INV-11): the roles of a party. The permission comes from the role in the route (give it in PUT,
// retire it in DELETE) and is decided before the id is read, the body decoded or the party looked up.
func RegisterRoutes(r chi.Router, service *Service, logger *slog.Logger) {
	r.Group(func(r chi.Router) {
		r.Use(postOnlyPossibleDuplicates)
		r.Use(authz.RequirePermission(authz.CustomersManage))
		r.Get("/api/v1/parties", func(w http.ResponseWriter, req *http.Request) {
			filter, ok := listFilterFrom(w, req)
			if !ok {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			page, err := service.List(req.Context(), p, filter)
			if writePartyError(w, req, err, logger) {
				return
			}
			writePartyJSON(w, http.StatusOK, partyListResponseOf(page))
		})
		r.Post("/api/v1/parties", func(w http.ResponseWriter, req *http.Request) {
			var input partyCreateRequest
			if err := httpx.DecodeJSON(w, req, &input); err != nil {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			for _, role := range input.Roles.value {
				if validRole(role) && !canManage(p.Role, role) {
					httpx.WriteProblem(w, req, httpx.CodeForbidden)
					return
				}
			}
			in, missing := input.toNewParty()
			if missing != nil {
				// The service cannot see a part that is absent from an amount; the other field errors are reported
				// with it, so the form can mark every field at once.
				_, fields := normalizeNewParty(in)
				all := FieldErrors{}
				all.merge(fields)
				all.merge(missing)
				httpx.ValidationError(w, req, all)
				return
			}
			created, err := service.Create(req.Context(), p, in, partyRequestMeta(req))
			if writePartyError(w, req, err, logger) {
				return
			}
			writePartyJSON(w, http.StatusCreated, partyResponseOf(created))
		})
		r.Post(possibleDuplicatesPath, func(w http.ResponseWriter, req *http.Request) {
			var input duplicatesRequest
			if err := httpx.DecodeJSON(w, req, &input); err != nil {
				return
			}
			probe, ok := input.toProbe()
			if !ok {
				httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			found, err := service.FindPossibleDuplicates(req.Context(), p, probe)
			if writePartyError(w, req, err, logger) {
				return
			}
			writePartyJSON(w, http.StatusOK, duplicatesResponseOf(found))
		})
		r.Get("/api/v1/parties/{partyId}", func(w http.ResponseWriter, req *http.Request) {
			id, ok := partyIDParam(w, req)
			if !ok {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			found, err := service.Get(req.Context(), p, id)
			if writePartyError(w, req, err, logger) {
				return
			}
			writePartyJSON(w, http.StatusOK, partyResponseOf(found))
		})
		r.Patch("/api/v1/parties/{partyId}", func(w http.ResponseWriter, req *http.Request) {
			id, ok := partyIDParam(w, req)
			if !ok {
				return
			}
			var input partyUpdateRequest
			if err := httpx.DecodeJSON(w, req, &input); err != nil {
				return
			}
			changes := input.toChanges()
			if changes.empty() {
				httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			updated, err := service.Update(req.Context(), p, id, changes, partyRequestMeta(req))
			if writePartyError(w, req, err, logger) {
				return
			}
			writePartyJSON(w, http.StatusOK, partyResponseOf(updated))
		})
		r.Post("/api/v1/parties/{partyId}/archive", archiveHandler(logger, service.Archive))
		r.Post("/api/v1/parties/{partyId}/restore", archiveHandler(logger, service.Restore))
		r.Put(partyRolePath, func(w http.ResponseWriter, req *http.Request) {
			p, _ := authz.PrincipalFrom(req.Context())
			role, ok := roleParam(w, req, p.Role, canManage)
			if !ok {
				return
			}
			id, ok := partyIDParam(w, req)
			if !ok {
				return
			}
			var input roleAssignRequest
			if err := httpx.DecodeJSON(w, req, &input); err != nil {
				return
			}
			data, missing := input.toRoleData()
			if missing != nil && role == RoleEmployee {
				// As in the creation: the parts of an amount that are absent are reported with the other field errors.
				all := FieldErrors{}
				all.merge(validateRoleData(role, data))
				all.merge(missing)
				httpx.ValidationError(w, req, all)
				return
			}
			assigned, err := service.AssignRole(req.Context(), p, id, role, data, partyRequestMeta(req))
			if writePartyError(w, req, err, logger) {
				return
			}
			writePartyJSON(w, http.StatusOK, partyResponseOf(assigned))
		})
		r.Delete(partyRolePath, func(w http.ResponseWriter, req *http.Request) {
			p, _ := authz.PrincipalFrom(req.Context())
			role, ok := roleParam(w, req, p.Role, canRetire)
			if !ok {
				return
			}
			id, ok := partyIDParam(w, req)
			if !ok {
				return
			}
			if writePartyError(w, req, service.RemoveRole(req.Context(), p, id, role, partyRequestMeta(req)), logger) {
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
	})
}

// archiveHandler serves archive and restore: no body, the same answer (the party as the caller may see it) and the same
// permission rule, decided by the service once it has read the roles of the party.
func archiveHandler(logger *slog.Logger,
	op func(context.Context, authz.Principal, uuid.UUID, RequestMeta) (Party, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		id, ok := partyIDParam(w, req)
		if !ok {
			return
		}
		p, _ := authz.PrincipalFrom(req.Context())
		got, err := op(req.Context(), p, id, partyRequestMeta(req))
		if writePartyError(w, req, err, logger) {
			return
		}
		writePartyJSON(w, http.StatusOK, partyResponseOf(got))
	}
}

const partyRolePath = "/api/v1/parties/{partyId}/roles/{role}"

// roleParam reads {role} and decides the permission on it: a role that is not one is a 404 and one the user cannot give (PUT)
// or retire (DELETE) is a 403, both before the party is looked up (003/DD-5, DD-10).
func roleParam(w http.ResponseWriter, req *http.Request, user authz.Role, allowed func(authz.Role, Role) bool) (Role, bool) {
	role := Role(chi.URLParam(req, "role"))
	if !validRole(role) {
		httpx.WriteProblem(w, req, httpx.CodeNotFound)
		return "", false
	}
	if !allowed(user, role) {
		httpx.WriteProblem(w, req, httpx.CodeForbidden)
		return "", false
	}
	return role, true
}

const possibleDuplicatesPath = "/api/v1/parties/possible-duplicates"

// postOnlyPossibleDuplicates answers 405 with Allow: POST to any other method on the possible-duplicates path (003/S-6).
// chi does not stop at the static segment when the method does not match: a GET would fall to /parties/{partyId} and
// answer 404, so the path is guarded here, in the group that owns both routes.
func postOnlyPossibleDuplicates(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == possibleDuplicatesPath && req.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			httpx.MethodNotAllowed(w, req)
			return
		}
		next.ServeHTTP(w, req)
	})
}

// optional is a JSON field that tells absent from present. It rejects an explicit null, which the contract does not
// admit in those fields (plan 9.1: null where it is not admitted is malformed_request): the error makes
// httpx.DecodeJSON answer 400, like a wrong type. The value is decoded strictly (the outer decoder's
// DisallowUnknownFields does not reach an UnmarshalJSON), so an unknown field inside a nested object is a 400.
type optional[T any] struct {
	value   T
	present bool
}

var errNullNotAllowed = errors.New("party: null is not allowed")

func (o *optional[T]) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return errNullNotAllowed
	}
	o.present = true
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(&o.value)
}

// nullable is a JSON field that tells absent, null and a value apart: the fields the contract lets a client clear
// (tax_id, email, address, notes). value is nil for both absent and null; present says which.
type nullable[T any] struct {
	value   *T
	present bool
}

func (n *nullable[T]) UnmarshalJSON(data []byte) error {
	n.present = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		n.value = nil
		return nil
	}
	var v T
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		return err
	}
	n.value = &v
	return nil
}

// patchOf is the field as the service reads it: Set when it came in the body, null included.
func patchOf[T any](n nullable[T]) Patch[*T] { return Patch[*T]{Set: n.present, Value: n.value} }

// integer is a JSON integer field (amount_cents) that tells absent from present. Only a token written as an integer
// is one: a point or an exponent (1.5, 1e3), a string, null or anything else is an error, which makes
// httpx.DecodeJSON answer 400. A token that is an integer but does not fit int64 saturates to the limit of its sign,
// so the range check of the amount answers 422 invalid_value (ADR-029, plan 9.1).
type integer struct {
	value   int64
	present bool
}

var errNotAnInteger = errors.New("party: not a JSON integer")

func (i *integer) UnmarshalJSON(data []byte) error {
	token := string(bytes.TrimSpace(data))
	if token == "null" {
		return errNullNotAllowed
	}
	digits := strings.TrimPrefix(token, "-")
	if digits == "" || strings.Trim(digits, "0123456789") != "" {
		return errNotAnInteger
	}
	v, err := strconv.ParseInt(token, 10, 64)
	if errors.Is(err, strconv.ErrRange) {
		v = math.MaxInt64
		if token[0] == '-' {
			v = math.MinInt64
		}
	} else if err != nil {
		return err
	}
	i.value, i.present = v, true
	return nil
}

var errRepeatedMember = errors.New("party: repeated member in a JSON object")

// decodeBody decodes a write body strictly: no unknown field (the outer decoder's setting does not reach an
// UnmarshalJSON) and no repeated member, which encoding/json would resolve by keeping the last one.
func decodeBody(data []byte, dst any) error {
	if err := rejectRepeatedMembers(json.NewDecoder(bytes.NewReader(data))); err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// rejectRepeatedMembers walks one JSON value and fails when an object, at any depth, has the same key twice.
// Keys are compared once decoded and folded the way encoding/json matches a key to a field, so "name" and "Name" are
// the same key. The body was already validated as JSON by the outer decoder.
func rejectRepeatedMembers(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	switch tok {
	case json.Delim('{'):
		seen := map[string]struct{}{}
		for dec.More() {
			keyTok, err := dec.Token()
			if err != nil {
				return err
			}
			key, _ := keyTok.(string)
			key = foldMemberName(key)
			if _, dup := seen[key]; dup {
				return errRepeatedMember
			}
			seen[key] = struct{}{}
			if err := rejectRepeatedMembers(dec); err != nil {
				return err
			}
		}
		_, err = dec.Token()
		return err
	case json.Delim('['):
		for dec.More() {
			if err := rejectRepeatedMembers(dec); err != nil {
				return err
			}
		}
		_, err = dec.Token()
		return err
	}
	return nil
}

// foldMemberName folds a key the way encoding/json does when it matches a key to a struct field: ASCII letters to
// upper case, and any other rune to the smallest rune of its unicode.SimpleFold orbit.
func foldMemberName(key string) string {
	var b strings.Builder
	b.Grow(len(key))
	for _, r := range key {
		if r < utf8.RuneSelf {
			if 'a' <= r && r <= 'z' {
				r -= 'a' - 'A'
			}
			b.WriteRune(r)
			continue
		}
		for {
			next := unicode.SimpleFold(r)
			if next <= r {
				r = next
				break
			}
			r = next
		}
		b.WriteRune(r)
	}
	return b.String()
}

// phoneRequest is PhoneInput. A missing number reaches the service as "" and comes back as phones.N.number: required.
type phoneRequest struct {
	Number optional[string] `json:"number"`
	Label  nullable[string] `json:"label"`
}

func phoneInputsOf(phones []phoneRequest) []PhoneInput {
	out := make([]PhoneInput, len(phones))
	for i, ph := range phones {
		out[i] = PhoneInput{Number: ph.Number.value, Label: ph.Label.value}
	}
	return out
}

// moneyRequest is Money. amount_cents is an integer, never a float: 1.5 and 1e3 are malformed.
type moneyRequest struct {
	AmountCents integer          `json:"amount_cents"`
	Currency    optional[string] `json:"currency"`
}

// referencePayRequest is ReferencePay.
type referencePayRequest struct {
	Amount optional[moneyRequest] `json:"amount"`
	Period optional[PayPeriod]    `json:"period"`
}

// referencePayFrom is the reference pay of a body, nil when absent or null. The second result has the errors the
// service cannot see because a Money always has its parts: a missing amount or a missing amount_cents. The pay it
// returns then carries a harmless placeholder for the missing part, so the service's own checks report the rest.
func referencePayFrom(pay nullable[referencePayRequest], prefix string) (*ReferencePay, FieldErrors) {
	if pay.value == nil {
		return nil, nil
	}
	var missing FieldErrors
	out := ReferencePay{Amount: Money{Currency: "ARS"}, Period: pay.value.Period.value}
	switch {
	case !pay.value.Amount.present:
		missing = FieldErrors{prefix + ".amount": "required"}
	case !pay.value.Amount.value.AmountCents.present:
		out.Amount.Currency = pay.value.Amount.value.Currency.value
		missing = FieldErrors{prefix + ".amount.amount_cents": "required"}
	default:
		out.Amount = Money{AmountCents: pay.value.Amount.value.AmountCents.value, Currency: pay.value.Amount.value.Currency.value}
	}
	return &out, missing
}

// partyCreateRequest is PartyCreate. A missing name or role list reaches the service as its zero value and comes back
// as a field error (422).
type partyCreateRequest struct {
	Name                 optional[string]              `json:"name"`
	Kind                 optional[Kind]                `json:"kind"`
	TaxID                nullable[string]              `json:"tax_id"`
	Phones               optional[[]phoneRequest]      `json:"phones"`
	Email                nullable[string]              `json:"email"`
	Address              nullable[string]              `json:"address"`
	Notes                nullable[string]              `json:"notes"`
	Roles                optional[[]Role]              `json:"roles"`
	EmployeeReferencePay nullable[referencePayRequest] `json:"employee_reference_pay"`
}

// plainPartyCreateRequest has the fields of partyCreateRequest and none of its methods, so decoding into it does not
// call UnmarshalJSON again.
type plainPartyCreateRequest partyCreateRequest

func (r *partyCreateRequest) UnmarshalJSON(data []byte) error {
	return decodeBody(data, (*plainPartyCreateRequest)(r))
}

func (r partyCreateRequest) toNewParty() (NewParty, FieldErrors) {
	pay, missing := referencePayFrom(r.EmployeeReferencePay, "employee_reference_pay")
	return NewParty{Name: r.Name.value, Kind: r.Kind.value, TaxID: r.TaxID.value, Phones: phoneInputsOf(r.Phones.value),
		Email: r.Email.value, Address: r.Address.value, Notes: r.Notes.value, Roles: r.Roles.value, EmployeeReferencePay: pay}, missing
}

// partyUpdateRequest is PartyUpdate: only the present fields change; name, kind and phones do not admit null.
type partyUpdateRequest struct {
	Name    optional[string]         `json:"name"`
	Kind    optional[Kind]           `json:"kind"`
	TaxID   nullable[string]         `json:"tax_id"`
	Phones  optional[[]phoneRequest] `json:"phones"`
	Email   nullable[string]         `json:"email"`
	Address nullable[string]         `json:"address"`
	Notes   nullable[string]         `json:"notes"`
}

type plainPartyUpdateRequest partyUpdateRequest

func (r *partyUpdateRequest) UnmarshalJSON(data []byte) error {
	return decodeBody(data, (*plainPartyUpdateRequest)(r))
}

func (r partyUpdateRequest) toChanges() Changes {
	ch := Changes{TaxID: patchOf(r.TaxID), Email: patchOf(r.Email), Address: patchOf(r.Address), Notes: patchOf(r.Notes)}
	if r.Name.present {
		ch.Name = Patch[string]{Set: true, Value: r.Name.value}
	}
	if r.Kind.present {
		ch.Kind = Patch[Kind]{Set: true, Value: r.Kind.value}
	}
	if r.Phones.present {
		ch.Phones = Patch[[]PhoneInput]{Set: true, Value: phoneInputsOf(r.Phones.value)}
	}
	return ch
}

// roleAssignRequest is RoleAssign: only employee has data, reference_pay, which null clears and absent leaves.
type roleAssignRequest struct {
	ReferencePay nullable[referencePayRequest] `json:"reference_pay"`
}

type plainRoleAssignRequest roleAssignRequest

func (r *roleAssignRequest) UnmarshalJSON(data []byte) error {
	return decodeBody(data, (*plainRoleAssignRequest)(r))
}

func (r roleAssignRequest) toRoleData() (RoleData, FieldErrors) {
	pay, missing := referencePayFrom(r.ReferencePay, "reference_pay")
	return RoleData{ReferencePay: Patch[*ReferencePay]{Set: r.ReferencePay.present, Value: pay}}, missing
}

type phoneResponse struct {
	Number         string  `json:"number"`
	Label          *string `json:"label"`
	WhatsAppNumber *string `json:"whatsapp_number"`
}

func phoneResponseOf(p Phone) phoneResponse {
	out := phoneResponse{Number: p.Number, Label: p.Label}
	if wa, ok := p.WhatsAppNumber(); ok {
		out.WhatsAppNumber = &wa
	}
	return out
}

type moneyResponse struct {
	AmountCents int64  `json:"amount_cents"`
	Currency    string `json:"currency"`
}

type referencePayResponse struct {
	Amount moneyResponse `json:"amount"`
	Period PayPeriod     `json:"period"`
}

// roleResponse is RoleAssignment. reference_pay is there only for the employee role, null when it has none.
type roleResponse struct {
	Role         Role            `json:"role"`
	ReferencePay json.RawMessage `json:"reference_pay,omitempty"`
}

func roleResponseOf(r RoleAssignment) roleResponse {
	out := roleResponse{Role: r.Role}
	if r.Role != RoleEmployee {
		return out
	}
	out.ReferencePay = json.RawMessage("null")
	if r.ReferencePay != nil {
		body, err := json.Marshal(referencePayResponse{Amount: moneyResponse{AmountCents: r.ReferencePay.Amount.AmountCents,
			Currency: r.ReferencePay.Amount.Currency}, Period: r.ReferencePay.Period})
		if err != nil {
			panic(err)
		}
		out.ReferencePay = body
	}
	return out
}

// partyResponse is Party. Every nullable field is present and null when it has no value; phones and roles are never null.
type partyResponse struct {
	ID        uuid.UUID       `json:"id"`
	Name      string          `json:"name"`
	Kind      Kind            `json:"kind"`
	TaxID     *string         `json:"tax_id"`
	Phones    []phoneResponse `json:"phones"`
	Email     *string         `json:"email"`
	Address   *string         `json:"address"`
	Notes     *string         `json:"notes"`
	Roles     []roleResponse  `json:"roles"`
	Archived  bool            `json:"archived"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// partyResponseOf maps a party to the body. The service already returns instants as stored (UTC, microseconds), so
// the answer to a write and the next read of the same party print the same text.
func partyResponseOf(p Party) partyResponse {
	out := partyResponse{ID: p.ID, Name: p.Name, Kind: p.Kind, TaxID: p.TaxID, Email: p.Email, Address: p.Address, Notes: p.Notes,
		Archived: p.Archived, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
		Phones: make([]phoneResponse, len(p.Phones)), Roles: make([]roleResponse, len(p.Roles))}
	for i, ph := range p.Phones {
		out.Phones[i] = phoneResponseOf(ph)
	}
	for i, r := range p.Roles {
		out.Roles[i] = roleResponseOf(r)
	}
	return out
}

// summaryResponse is PartySummary.
type summaryResponse struct {
	ID           uuid.UUID      `json:"id"`
	Name         string         `json:"name"`
	Kind         Kind           `json:"kind"`
	Roles        []Role         `json:"roles"`
	PrimaryPhone *phoneResponse `json:"primary_phone"`
	Email        *string        `json:"email"`
	Archived     bool           `json:"archived"`
}

type partyListResponse struct {
	Items   []summaryResponse `json:"items"`
	HasMore bool              `json:"has_more"`
}

func summaryResponseOf(s Summary) summaryResponse {
	item := summaryResponse{ID: s.ID, Name: s.Name, Kind: s.Kind, Roles: s.Roles, Email: s.Email, Archived: s.Archived}
	if item.Roles == nil {
		item.Roles = []Role{}
	}
	if s.PrimaryPhone != nil {
		ph := phoneResponseOf(*s.PrimaryPhone)
		item.PrimaryPhone = &ph
	}
	return item
}

func partyListResponseOf(page Page) partyListResponse {
	out := partyListResponse{Items: make([]summaryResponse, len(page.Items)), HasMore: page.HasMore}
	for i, s := range page.Items {
		out.Items[i] = summaryResponseOf(s)
	}
	return out
}

// duplicatesRequest is PossibleDuplicatesQuery. The lists and texts have the maxima of the contract, which toProbe checks.
type duplicatesRequest struct {
	Phones         optional[[]optional[string]] `json:"phones"`
	Email          nullable[string]             `json:"email"`
	TaxID          nullable[string]             `json:"tax_id"`
	ExcludePartyID nullable[string]             `json:"exclude_party_id"`
}

type plainDuplicatesRequest duplicatesRequest

func (r *duplicatesRequest) UnmarshalJSON(data []byte) error {
	return decodeBody(data, (*plainDuplicatesRequest)(r))
}

// toProbe applies the limits of the contract (at most 5 phones of 30 characters, an email of 254, a document of 20, an
// exclude_party_id that is a UUID): anything above them is malformed_request, not a field error (plan 9.1). The values
// are not interpreted here: the service normalizes them and a value it cannot normalize matches nothing.
func (r duplicatesRequest) toProbe() (DuplicateProbe, bool) {
	var probe DuplicateProbe
	if len(r.Phones.value) > 5 {
		return DuplicateProbe{}, false
	}
	for _, ph := range r.Phones.value {
		if utf8.RuneCountInString(ph.value) > 30 {
			return DuplicateProbe{}, false
		}
		probe.Phones = append(probe.Phones, ph.value)
	}
	for _, f := range []struct {
		field *string
		max   int
		dst   **string
	}{{r.Email.value, 254, &probe.Email}, {r.TaxID.value, 20, &probe.TaxID}} {
		if f.field != nil && utf8.RuneCountInString(*f.field) > f.max {
			return DuplicateProbe{}, false
		}
		*f.dst = f.field
	}
	if r.ExcludePartyID.value != nil {
		id, err := uuid.Parse(*r.ExcludePartyID.value)
		if err != nil {
			return DuplicateProbe{}, false
		}
		probe.Exclude = &id
	}
	return probe, true
}

type duplicateMatchResponse struct {
	Party     summaryResponse `json:"party"`
	MatchedOn []MatchField    `json:"matched_on"`
}

type duplicatesResponse struct {
	Matches          []duplicateMatchResponse `json:"matches"`
	HiddenMatchCount int                      `json:"hidden_match_count"`
}

func duplicatesResponseOf(d Duplicates) duplicatesResponse {
	out := duplicatesResponse{Matches: make([]duplicateMatchResponse, len(d.Matches)), HiddenMatchCount: d.HiddenMatchCount}
	for i, m := range d.Matches {
		out.Matches[i] = duplicateMatchResponse{Party: summaryResponseOf(m.Party), MatchedOn: m.MatchedOn}
	}
	return out
}

var integerParam = regexp.MustCompile(`^-?[0-9]{1,9}$`)

// listFilterFrom reads the query of GET /parties. Anything the contract does not admit is a 400 (plan 9.1): a limit
// outside 1..100, an offset outside 0..10000, a role that is not one, a boolean other than true or false, a term of
// more than 100 characters. The term is not interpreted here: it is never logged and the service folds it.
func listFilterFrom(w http.ResponseWriter, req *http.Request) (ListFilter, bool) {
	query := req.URL.Query()
	filter := ListFilter{Query: query.Get("q"), Limit: defaultListLimit}
	bad := func() (ListFilter, bool) {
		httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
		return ListFilter{}, false
	}
	if utf8.RuneCountInString(filter.Query) > maxSearchTerm {
		return bad()
	}
	if query.Has("role") {
		role := Role(query.Get("role"))
		if !validRole(role) {
			return bad()
		}
		filter.Role = &role
	}
	if query.Has("include_archived") {
		switch query.Get("include_archived") {
		case "true":
			filter.IncludeArchived = true
		case "false":
		default:
			return bad()
		}
	}
	if query.Has("limit") {
		n, ok := boundedInt(query.Get("limit"), 1, maxListLimit)
		if !ok {
			return bad()
		}
		filter.Limit = n
	}
	if query.Has("offset") {
		n, ok := boundedInt(query.Get("offset"), 0, maxListOffset)
		if !ok {
			return bad()
		}
		filter.Offset = n
	}
	return filter, true
}

func boundedInt(raw string, lo, hi int) (int, bool) {
	if !integerParam.MatchString(raw) {
		return 0, false
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < lo || n > hi {
		return 0, false
	}
	return n, true
}

// partyIDParam reads {partyId}; a malformed id is the same 404 as one that does not exist.
func partyIDParam(w http.ResponseWriter, req *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(req, "partyId"))
	if err != nil {
		httpx.WriteProblem(w, req, httpx.CodeNotFound)
		return uuid.Nil, false
	}
	return id, true
}

func partyRequestMeta(req *http.Request) RequestMeta {
	return RequestMeta{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()}
}

func writePartyJSON(w http.ResponseWriter, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// writePartyError answers the error of a use case (plan 9.2) and reports whether there was one. What it does not
// recognize goes to httpx.WriteDBError, like in 001 and 002: *RoleHasBalanceError is not mapped in 003 (it cannot
// happen with NoLedgers; spec 007 adds its 409), and a violated CHECK or unique index is a bug, a 500.
func writePartyError(w http.ResponseWriter, req *http.Request, err error, logger *slog.Logger) bool {
	if err == nil {
		return false
	}
	var fields FieldErrors
	switch {
	case errors.As(err, &fields):
		httpx.ValidationError(w, req, fields)
	case errors.Is(err, ErrMalformedChanges):
		httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
	case errors.Is(err, authz.ErrForbidden):
		httpx.WriteProblem(w, req, httpx.CodeForbidden)
	case errors.Is(err, ErrNotFound):
		httpx.WriteProblem(w, req, httpx.CodeNotFound)
	case errors.Is(err, ErrLastRole):
		httpx.WriteProblem(w, req, httpx.CodeInvalidState)
	default:
		httpx.WriteDBError(w, req, err, logger)
	}
	return true
}
