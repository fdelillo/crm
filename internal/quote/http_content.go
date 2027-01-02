package quote

import (
	"bytes"
	"encoding/json"
	"strconv"

	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/google/uuid"
)

// nullable is a JSON member that may be absent, null or a value: present and null tell the three apart.
type nullable[T any] struct {
	value   T
	present bool
	null    bool
}

func (n *nullable[T]) UnmarshalJSON(data []byte) error {
	n.present = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		n.null = true
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(&n.value)
}

func (n nullable[T]) ptr() *T {
	if !n.present || n.null {
		return nil
	}
	v := n.value
	return &v
}

type moneyRequest struct {
	AmountCents field[int64]  `json:"amount_cents"`
	Currency    field[string] `json:"currency"`
}

type discountRequest struct {
	Kind        field[string]       `json:"kind"`
	BasisPoints field[int]          `json:"basis_points"`
	Amount      field[moneyRequest] `json:"amount"`
}

type vatRequest struct {
	Kind        field[string] `json:"kind"`
	BasisPoints field[int]    `json:"basis_points"`
}

type itemRequest struct {
	ID            field[string]       `json:"id"`
	CatalogItemID nullable[string]    `json:"catalog_item_id"`
	Description   field[string]       `json:"description"`
	Unit          field[string]       `json:"unit"`
	UnitLabel     nullable[string]    `json:"unit_label"`
	Quantity      field[string]       `json:"quantity"`
	WidthM        nullable[string]    `json:"width_m"`
	HeightM       nullable[string]    `json:"height_m"`
	LengthM       nullable[string]    `json:"length_m"`
	UnitPrice     field[moneyRequest] `json:"unit_price"`
}

type paymentTermRequest struct {
	Description nullable[string] `json:"description"`
	BasisPoints field[int]       `json:"basis_points"`
	DueKind     field[string]    `json:"due_kind"`
	DueDate     field[string]    `json:"due_date"`
	OffsetDays  field[int]       `json:"offset_days"`
}

// replaceRequest is QuoteReplace. Every member is required; terms, observations and discount may be null, the others may not (a null
// is a 400). Quantities and measures are strings: a JSON number there is a 400 (005/DD-4).
type replaceRequest struct {
	RequestID        field[string]                      `json:"request_id"`
	ExpectedRevision field[int64]                       `json:"expected_revision"`
	Title            field[string]                      `json:"title"`
	ValidityDays     field[int]                         `json:"validity_days"`
	Terms            nullable[string]                   `json:"terms"`
	Observations     nullable[string]                   `json:"observations"`
	Discount         nullable[discountRequest]          `json:"discount"`
	VAT              field[vatRequest]                  `json:"vat"`
	Items            field[[]field[itemRequest]]        `json:"items"`
	PaymentTerms     field[[]field[paymentTermRequest]] `json:"payment_terms"`
}

// plainReplaceRequest has the members of replaceRequest and none of its methods.
type plainReplaceRequest replaceRequest

// UnmarshalJSON rejects a repeated member at any depth (a 400) instead of keeping the last one.
func (b *replaceRequest) UnmarshalJSON(data []byte) error {
	return httpx.DecodeStrict(data, (*plainReplaceRequest)(b))
}

// uuidMember reads a UUID member: absent is required when it has to be there, and a text that is not a UUID is invalid_format.
func uuidMember(f field[string], name string, required bool, fields FieldErrors) *uuid.UUID {
	if !f.present {
		if required {
			fields[name] = "required"
		}
		return nil
	}
	id, err := uuid.Parse(f.value)
	if err != nil || id == uuid.Nil {
		fields[name] = "invalid_format"
		return nil
	}
	return &id
}

func moneyOf(f field[moneyRequest], name string, fields FieldErrors) Money {
	if !f.present || !f.value.AmountCents.present || !f.value.Currency.present {
		fields[name] = "required"
		return Money{}
	}
	return Money{AmountCents: f.value.AmountCents.value, Currency: f.value.Currency.value}
}

// toReplacement builds the command from the body. fields is non-nil when a required member is absent or an id is not a UUID; every
// other rule is the service's, with the same codes and paths.
func (b replaceRequest) toReplacement() (Replacement, FieldErrors) {
	fields := FieldErrors{}
	in := Replacement{ExpectedRevision: b.ExpectedRevision.value, Title: b.Title.value, ValidityDays: b.ValidityDays.value,
		Terms: b.Terms.ptr(), Observations: b.Observations.ptr()}
	if id := uuidMember(b.RequestID, "request_id", true, fields); id != nil {
		in.RequestID = *id
	}
	for name, present := range map[string]bool{"expected_revision": b.ExpectedRevision.present, "title": b.Title.present,
		"validity_days": b.ValidityDays.present, "terms": b.Terms.present, "observations": b.Observations.present,
		"discount": b.Discount.present, "vat": b.VAT.present, "items": b.Items.present, "payment_terms": b.PaymentTerms.present} {
		if !present {
			fields[name] = "required"
		}
	}
	if d := b.Discount.ptr(); d != nil {
		in.Discount = &Discount{Kind: d.Kind.value}
		if !d.Kind.present {
			fields["discount.kind"] = "required"
		}
		if d.BasisPoints.present {
			bp := d.BasisPoints.value
			in.Discount.BasisPoints = &bp
		}
		if d.Amount.present {
			amount := moneyOf(d.Amount, "discount.amount", fields)
			in.Discount.Amount = &amount
		}
	}
	if b.VAT.present {
		in.VAT = VAT{Kind: b.VAT.value.Kind.value}
		if !b.VAT.value.Kind.present {
			fields["vat.kind"] = "required"
		}
		if b.VAT.value.BasisPoints.present {
			bp := b.VAT.value.BasisPoints.value
			in.VAT.BasisPoints = &bp
		}
	}
	for i, it := range b.Items.value {
		item, path := it.value, "items."+strconv.Itoa(i)+"."
		out := ItemInput{ID: uuidMember(item.ID, path+"id", false, fields), Description: item.Description.value, Unit: Unit(item.Unit.value),
			UnitLabel: item.UnitLabel.ptr(), Quantity: item.Quantity.value, Width: item.WidthM.ptr(), Height: item.HeightM.ptr(), Length: item.LengthM.ptr(),
			UnitPrice: moneyOf(item.UnitPrice, path+"unit_price", fields)}
		if c := item.CatalogItemID.ptr(); c != nil {
			out.CatalogItemID = uuidMember(field[string]{value: *c, present: true}, path+"catalog_item_id", false, fields)
		}
		for name, present := range map[string]bool{"description": item.Description.present, "unit": item.Unit.present, "quantity": item.Quantity.present} {
			if !present {
				fields[path+name] = "required"
			}
		}
		in.Items = append(in.Items, out)
	}
	for i, t := range b.PaymentTerms.value {
		term, path := t.value, "payment_terms."+strconv.Itoa(i)+"."
		out := PaymentTerm{Description: term.Description.ptr(), BasisPoints: term.BasisPoints.value, DueKind: DueKind(term.DueKind.value)}
		if term.DueDate.present {
			date := term.DueDate.value
			out.DueDate = &date
		}
		if term.OffsetDays.present {
			days := term.OffsetDays.value
			out.OffsetDays = &days
		}
		for name, present := range map[string]bool{"basis_points": term.BasisPoints.present, "due_kind": term.DueKind.present} {
			if !present {
				fields[path+name] = "required"
			}
		}
		in.PaymentTerms = append(in.PaymentTerms, out)
	}
	if len(fields) == 0 {
		return in, nil
	}
	return in, fields
}

// copyRequest is QuoteDuplicate: the title is the only optional member, and never null.
type copyRequest struct {
	RequestID               field[string] `json:"request_id"`
	ExpectedRevision        field[int64]  `json:"expected_revision"`
	ExpectedProjectRevision field[int64]  `json:"expected_project_revision"`
	Title                   field[string] `json:"title"`
}

type plainCopyRequest copyRequest

// UnmarshalJSON rejects a repeated member, like the other commands.
func (b *copyRequest) UnmarshalJSON(data []byte) error {
	return httpx.DecodeStrict(data, (*plainCopyRequest)(b))
}

// toNewCopy builds the command; fields is non-nil when a required member is absent or the request id is not a UUID.
func (b copyRequest) toNewCopy() (NewCopy, FieldErrors) {
	fields := FieldErrors{}
	in := NewCopy{ExpectedRevision: b.ExpectedRevision.value, ExpectedProjectRevision: b.ExpectedProjectRevision.value}
	if id := uuidMember(b.RequestID, "request_id", true, fields); id != nil {
		in.RequestID = *id
	}
	if !b.ExpectedRevision.present {
		fields["expected_revision"] = "required"
	}
	if !b.ExpectedProjectRevision.present {
		fields["expected_project_revision"] = "required"
	}
	if b.Title.present {
		in.Title = &b.Title.value
	}
	if len(fields) == 0 {
		return in, nil
	}
	return in, fields
}

// revisionRequest is QuoteRevisionRequest, the body of a preview: no request id, because nothing is saved.
type revisionRequest struct {
	ExpectedRevision field[int64] `json:"expected_revision"`
}

type plainRevisionRequest revisionRequest

func (b *revisionRequest) UnmarshalJSON(data []byte) error {
	return httpx.DecodeStrict(data, (*plainRevisionRequest)(b))
}

// sendRequest is QuoteSendRequest.
type sendRequest struct {
	RequestID               field[string] `json:"request_id"`
	ExpectedRevision        field[int64]  `json:"expected_revision"`
	ExpectedProjectRevision field[int64]  `json:"expected_project_revision"`
}

type plainSendRequest sendRequest

func (b *sendRequest) UnmarshalJSON(data []byte) error {
	return httpx.DecodeStrict(data, (*plainSendRequest)(b))
}

// toNewEmission builds the command; fields is non-nil when a required member is absent or the request id is not a UUID.
func (b sendRequest) toNewEmission() (NewEmission, FieldErrors) {
	fields := FieldErrors{}
	in := NewEmission{ExpectedRevision: b.ExpectedRevision.value, ExpectedProjectRevision: b.ExpectedProjectRevision.value}
	if id := uuidMember(b.RequestID, "request_id", true, fields); id != nil {
		in.RequestID = *id
	}
	if !b.ExpectedRevision.present {
		fields["expected_revision"] = "required"
	}
	if !b.ExpectedProjectRevision.present {
		fields["expected_project_revision"] = "required"
	}
	if len(fields) == 0 {
		return in, nil
	}
	return in, fields
}

// discardRequest is QuoteDiscard: a null reason is the same as none; whether the quote needs one depends on its status.
type discardRequest struct {
	RequestID        field[string]    `json:"request_id"`
	ExpectedRevision field[int64]     `json:"expected_revision"`
	Reason           nullable[string] `json:"reason"`
}

type plainDiscardRequest discardRequest

func (b *discardRequest) UnmarshalJSON(data []byte) error {
	return httpx.DecodeStrict(data, (*plainDiscardRequest)(b))
}

func (b *discardRequest) toNewRetirement() (NewRetirement, FieldErrors) {
	return newRetirementOf(b.RequestID, b.ExpectedRevision, b.Reason.ptr())
}

// cancelRequest is QuoteReasonCommand: its reason is never null (a 400), and an absent one is required.
type cancelRequest struct {
	RequestID        field[string] `json:"request_id"`
	ExpectedRevision field[int64]  `json:"expected_revision"`
	Reason           field[string] `json:"reason"`
}

type plainCancelRequest cancelRequest

func (b *cancelRequest) UnmarshalJSON(data []byte) error {
	return httpx.DecodeStrict(data, (*plainCancelRequest)(b))
}

func (b *cancelRequest) toNewRetirement() (NewRetirement, FieldErrors) {
	var reason *string
	if b.Reason.present {
		reason = &b.Reason.value
	}
	return newRetirementOf(b.RequestID, b.ExpectedRevision, reason)
}

// newRetirementOf builds the command; fields is non-nil when a required member is absent or the request id is not a UUID.
func newRetirementOf(requestID field[string], revision field[int64], reason *string) (NewRetirement, FieldErrors) {
	fields := FieldErrors{}
	in := NewRetirement{ExpectedRevision: revision.value, Reason: reason}
	if id := uuidMember(requestID, "request_id", true, fields); id != nil {
		in.RequestID = *id
	}
	if !revision.present {
		fields["expected_revision"] = "required"
	}
	if len(fields) == 0 {
		return in, nil
	}
	return in, fields
}

type itemJSON struct {
	ID            uuid.UUID  `json:"id"`
	CatalogItemID *uuid.UUID `json:"catalog_item_id"`
	Description   string     `json:"description"`
	Unit          Unit       `json:"unit"`
	UnitLabel     *string    `json:"unit_label"`
	Quantity      string     `json:"quantity"`
	WidthM        *string    `json:"width_m"`
	HeightM       *string    `json:"height_m"`
	LengthM       *string    `json:"length_m"`
	UnitPrice     moneyJSON  `json:"unit_price"`
	Position      int        `json:"position"`
	Subtotal      moneyJSON  `json:"subtotal"`
}

// paymentTermJSON is one variant of QuotePaymentTerm: a fixed date carries due_date and no offset_days, an offset the other way round.
type paymentTermJSON struct {
	Description *string `json:"description"`
	BasisPoints int     `json:"basis_points"`
	DueKind     DueKind `json:"due_kind"`
	DueDate     *string `json:"due_date,omitempty"`
	OffsetDays  *int    `json:"offset_days,omitempty"`
}

func decimalText(d *Decimal) *string {
	if d == nil {
		return nil
	}
	s := d.String()
	return &s
}

func itemsJSONOf(items []Item) []itemJSON {
	out := make([]itemJSON, len(items))
	for i, it := range items {
		out[i] = itemJSON{ID: it.ID, CatalogItemID: it.CatalogItemID, Description: it.Description, Unit: it.Unit, UnitLabel: it.UnitLabel,
			Quantity: it.Quantity.String(), WidthM: decimalText(it.Width), HeightM: decimalText(it.Height), LengthM: decimalText(it.Length),
			UnitPrice: moneyJSONOf(it.UnitPrice), Position: it.Position, Subtotal: moneyJSONOf(it.Subtotal)}
	}
	return out
}

func paymentTermsJSONOf(terms []PaymentTerm) []paymentTermJSON {
	out := make([]paymentTermJSON, len(terms))
	for i, t := range terms {
		out[i] = paymentTermJSON(t)
	}
	return out
}
