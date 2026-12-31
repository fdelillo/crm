package quote

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/google/uuid"
)

// Unit is the unit of a line, the same values as the catalog of 002 (005/DD-3).
type Unit string

const (
	UnitUnit        Unit = "unit"
	UnitSquareMeter Unit = "square_meter"
	UnitLinearMeter Unit = "linear_meter"
	UnitHour        Unit = "hour"
	UnitOther       Unit = "other"
)

// DueKind is how the date of a payment term is set (005/DD-9).
type DueKind string

const (
	DueFixedDate      DueKind = "fixed_date"
	DueApprovalOffset DueKind = "approval_offset"
	DueDeliveryOffset DueKind = "delivery_offset"
)

const (
	maxItems                = 50
	maxPaymentTerms         = 60
	maxItemDescriptionRunes = 500
	maxUnitLabelRunes       = 20
	maxTextRunes            = 2000
	maxTermDescriptionRunes = 120
	maxValidityDays         = 365
	maxOffsetDays           = 3650
	dateLayout              = "2006-01-02"
)

// Item is a line of a quote: a copy of the catalog of 002 or a free line, whose catalog item is only its origin (005/DD-3, INV-4).
type Item struct {
	ID            uuid.UUID
	Position      int
	CatalogItemID *uuid.UUID
	Description   string
	Unit          Unit
	UnitLabel     *string
	Quantity      Decimal
	Width         *Decimal
	Height        *Decimal
	Length        *Decimal
	UnitPrice     Money
	Subtotal      Money
}

// PaymentTerm is a structured payment term of a quote: a share of the total and how its date is set. It is never an instalment: 004
// materializes them only at the approval (005/DD-9, P-4). DueDate is YYYY-MM-DD.
type PaymentTerm struct {
	Description *string
	BasisPoints int
	DueKind     DueKind
	DueDate     *string
	OffsetDays  *int
}

// ItemInput is a line of a replacement. ID keeps a line the quote already has; without it the line is new. CatalogItemID is the
// optional origin. Quantity and measures are QuoteDecimal texts; the price is final, in the currency of the quote (005/DD-3).
type ItemInput struct {
	ID            *uuid.UUID
	CatalogItemID *uuid.UUID
	Description   string
	Unit          Unit
	UnitLabel     *string
	Quantity      string
	Width         *string
	Height        *string
	Length        *string
	UnitPrice     Money
}

// Replacement is the PUT of a draft: its whole content, with the request id of its receipt and the revision it replaces
// (005/plan §4.2, DD-2). Totals are never an input: the server computes them.
type Replacement struct {
	RequestID        uuid.UUID
	ExpectedRevision int64
	Title            string
	ValidityDays     int
	Terms            *string
	Observations     *string
	Discount         *Discount
	VAT              VAT
	Items            []ItemInput
	PaymentTerms     []PaymentTerm
}

// discountContent is the normalized discount: percent with its basis points or amount with its cents and currency.
type discountContent struct {
	Kind        string  `json:"kind"`
	BasisPoints *int    `json:"basis_points,omitempty"`
	AmountCents *int64  `json:"amount_cents,omitempty"`
	Currency    *string `json:"currency,omitempty"`
}

type vatContent struct {
	Kind        string `json:"kind"`
	BasisPoints *int   `json:"basis_points,omitempty"`
}

// itemContent is a normalized line. InputID is the id the request gave (nil for a new line), never the id the server assigns.
type itemContent struct {
	InputID       *uuid.UUID `json:"id"`
	CatalogItemID *uuid.UUID `json:"catalog_item_id"`
	Description   string     `json:"description"`
	Unit          Unit       `json:"unit"`
	UnitLabel     *string    `json:"unit_label"`
	Quantity      int64      `json:"quantity"`
	Width         *int64     `json:"width"`
	Height        *int64     `json:"height"`
	Length        *int64     `json:"length"`
	PriceCents    int64      `json:"price_cents"`
	Currency      string     `json:"currency"`
}

type termContent struct {
	Description *string `json:"description"`
	BasisPoints int     `json:"basis_points"`
	DueKind     DueKind `json:"due_kind"`
	DueDate     *string `json:"due_date"`
	OffsetDays  *int    `json:"offset_days"`
}

// draftContent is the whole normalized content of a draft, in a fixed order. Its JSON is part of the fingerprint of a replacement
// and is what a replacement is compared with to tell a no-op (005/DD-2, data-model §3.7).
type draftContent struct {
	Title        string           `json:"title"`
	ValidityDays int              `json:"validity_days"`
	Terms        *string          `json:"terms"`
	Observations *string          `json:"observations"`
	Discount     *discountContent `json:"discount"`
	VAT          vatContent       `json:"vat"`
	Items        []itemContent    `json:"items"`
	PaymentTerms []termContent    `json:"payment_terms"`
}

func (c draftContent) canonical() string {
	b, err := json.Marshal(c)
	if err != nil {
		panic(err) // only strings, integers and uuids: it cannot fail
	}
	return string(b)
}

func (c draftContent) vat() VAT { return VAT{Kind: c.VAT.Kind, BasisPoints: c.VAT.BasisPoints} }

// replacement is a validated Replacement with the lines and totals the server computed.
type replacement struct {
	RequestID        uuid.UUID
	ExpectedRevision int64
	Content          draftContent
	Lines            []int64
	Amounts          amounts
}

// replaceFingerprint covers the quote, the revision it replaces and its whole normalized content (005/DD-2, data-model §3.7).
func replaceFingerprint(p authz.Principal, quoteID uuid.UUID, r replacement) []byte {
	return fingerprint(p.TenantID, p.UserID, CommandReplace, r.RequestID, quoteID.String(), strconv.FormatInt(r.ExpectedRevision, 10),
		r.Content.canonical())
}

// plainText checks a text of the user: valid UTF-8, no NUL and at most max characters counted as runes. It returns its code.
func plainText(s string, max int) string {
	switch {
	case !utf8.ValidString(s) || strings.ContainsRune(s, 0):
		return "invalid_value"
	case utf8.RuneCountInString(s) > max:
		return "too_long"
	}
	return ""
}

// trimmedText checks a required text that is kept trimmed: invalid_value when it is not valid UTF-8 or has a NUL, required when
// nothing is left once trimmed, too_long past max characters.
func trimmedText(s string, max int) (string, string) {
	if !utf8.ValidString(s) || strings.ContainsRune(s, 0) {
		return "", "invalid_value"
	}
	trimmed := strings.TrimSpace(s)
	switch {
	case trimmed == "":
		return "", "required"
	case utf8.RuneCountInString(trimmed) > max:
		return "", "too_long"
	}
	return trimmed, ""
}

func validMoney(m Money) bool { return m.AmountCents >= 0 && m.AmountCents <= maxSafeInteger }

// normalizeReplacement validates a replacement without reading anything: texts, ranges, the shape of the discount, the VAT, each line
// and each payment term, and then the computed lines and totals. Field paths follow the request (items.3.quantity, discount.amount,
// payment_terms.0.offset_days); codes are those of the contract and the values are never kept. What depends on the draft (its
// currency, the lines it already has, the catalog) is checked under its lock (005/DD-3, DD-4, DD-9, INV-3).
// T-005-B202, T-005-B206 (005/FR-002, FR-003, FR-004, FR-016, DD-3, DD-4, DD-9, DD-12, INV-3)
func normalizeReplacement(in Replacement) (replacement, FieldErrors) {
	fields := FieldErrors{}
	out := replacement{RequestID: in.RequestID, ExpectedRevision: in.ExpectedRevision}
	c := &out.Content
	if in.RequestID == uuid.Nil {
		fields["request_id"] = "required"
	}
	if !validRevision(in.ExpectedRevision) {
		fields["expected_revision"] = "invalid_value"
	}
	if title, fs := normalizeNewQuote(NewQuote{RequestID: in.RequestID, Title: in.Title}); fs["title"] != "" {
		fields["title"] = fs["title"]
	} else {
		c.Title = title.Title
	}
	c.ValidityDays = in.ValidityDays
	if in.ValidityDays < 1 || in.ValidityDays > maxValidityDays {
		fields["validity_days"] = "invalid_value"
	}
	for name, text := range map[string]*string{"terms": in.Terms, "observations": in.Observations} {
		if text != nil {
			if code := plainText(*text, maxTextRunes); code != "" {
				fields[name] = code
			}
		}
	}
	c.Terms, c.Observations = in.Terms, in.Observations
	c.Discount = normalizeDiscount(in.Discount, fields)
	c.VAT = normalizeVAT(in.VAT, fields)
	if len(in.Items) > maxItems {
		fields["items"] = "invalid_value"
	}
	c.Items = make([]itemContent, 0, len(in.Items))
	seen := map[uuid.UUID]bool{}
	for i, item := range in.Items {
		path := "items." + strconv.Itoa(i) + "."
		if item.ID != nil {
			if seen[*item.ID] {
				fields[path+"id"] = "invalid_value" // the same line twice
			}
			seen[*item.ID] = true
		}
		c.Items = append(c.Items, normalizeItem(item, path, fields))
	}
	if len(in.PaymentTerms) > maxPaymentTerms {
		fields["payment_terms"] = "invalid_value"
	}
	c.PaymentTerms = make([]termContent, 0, len(in.PaymentTerms))
	sum := 0
	for i, term := range in.PaymentTerms {
		t := normalizeTerm(term, "payment_terms."+strconv.Itoa(i)+".", fields)
		sum += t.BasisPoints
		c.PaymentTerms = append(c.PaymentTerms, t)
	}
	// A list of terms is the whole amount: exactly 100 %. An empty one is no terms at all (005/US-4.3, P-4).
	if len(in.PaymentTerms) > 0 && sum != fullBasisPoints && fields["payment_terms"] == "" {
		fields["payment_terms"] = "invalid_value"
	}
	if len(fields) > 0 {
		return replacement{}, fields
	}
	if out.Lines, out.Amounts, fields = c.compute(); fields != nil {
		return replacement{}, fields
	}
	return out, nil
}

// compute is the subtotal of each line and the totals of a content. The fields are those of the input that goes past the largest amount.
func (c draftContent) compute() ([]int64, amounts, FieldErrors) {
	fields := FieldErrors{}
	lines := make([]int64, len(c.Items))
	for i, item := range c.Items {
		line, ok := lineSubtotal(lineInput{unit: item.Unit, quantity: item.Quantity, width: item.Width, height: item.Height, length: item.Length,
			price: item.PriceCents})
		if !ok {
			fields["items."+strconv.Itoa(i)+".unit_price"] = "invalid_value"
		}
		lines[i] = line
	}
	if len(fields) > 0 {
		return nil, amounts{}, fields
	}
	totals, field := computeAmounts(lines, c.Discount, c.vat())
	if field != "" {
		return nil, amounts{}, FieldErrors{field: "invalid_value"}
	}
	return lines, totals, nil
}

// normalizeDiscount checks the two kinds, which exclude each other: percent with 0..10000 basis points and no amount, amount with its
// money and no basis points. nil is no discount (005/DD-4).
func normalizeDiscount(d *Discount, fields FieldErrors) *discountContent {
	if d == nil {
		return nil
	}
	switch d.Kind {
	case "percent":
		switch {
		case d.Amount != nil:
			fields["discount.amount"] = "invalid_value" // never both kinds
		case d.BasisPoints == nil:
			fields["discount.basis_points"] = "required"
		case *d.BasisPoints < 0 || *d.BasisPoints > fullBasisPoints:
			fields["discount.basis_points"] = "invalid_value"
		default:
			bp := *d.BasisPoints
			return &discountContent{Kind: "percent", BasisPoints: &bp}
		}
	case "amount":
		switch {
		case d.BasisPoints != nil:
			fields["discount.basis_points"] = "invalid_value"
		case d.Amount == nil:
			fields["discount.amount"] = "required"
		case !validMoney(*d.Amount) || !validCurrency(d.Amount.Currency):
			fields["discount.amount"] = "invalid_value"
		default:
			cents, currency := d.Amount.AmountCents, d.Amount.Currency
			return &discountContent{Kind: "amount", AmountCents: &cents, Currency: &currency}
		}
	case "":
		fields["discount.kind"] = "required"
	default:
		fields["discount.kind"] = "invalid_value"
	}
	return nil
}

// normalizeVAT checks none (with no rate) and rate (0, 1050 or 2100): none is not a rate of 0 % (005/DD-4).
func normalizeVAT(v VAT, fields FieldErrors) vatContent {
	switch v.Kind {
	case "none":
		if v.BasisPoints != nil {
			fields["vat.basis_points"] = "invalid_value"
		}
		return vatContent{Kind: "none"}
	case "rate":
		if v.BasisPoints == nil {
			fields["vat.basis_points"] = "required"
			return vatContent{}
		}
		switch bp := *v.BasisPoints; bp {
		case 0, 1050, 2100:
			return vatContent{Kind: "rate", BasisPoints: &bp}
		}
		fields["vat.basis_points"] = "invalid_value"
	case "":
		fields["vat.kind"] = "required"
	default:
		fields["vat.kind"] = "invalid_value"
	}
	return vatContent{}
}

// normalizeItem checks a line: its description (trimmed, 1..500), its unit and label (other only, 1..20), its quantity and exactly
// the measures of its unit (a missing one is never 1, an extra one is refused) and its price (005/DD-3).
func normalizeItem(in ItemInput, path string, fields FieldErrors) itemContent {
	out := itemContent{InputID: in.ID, CatalogItemID: in.CatalogItemID, Unit: in.Unit, PriceCents: in.UnitPrice.AmountCents,
		Currency: in.UnitPrice.Currency}
	if description, code := trimmedText(in.Description, maxItemDescriptionRunes); code != "" {
		fields[path+"description"] = code
	} else {
		out.Description = description
	}
	switch in.Unit {
	case UnitUnit, UnitSquareMeter, UnitLinearMeter, UnitHour:
		if in.UnitLabel != nil {
			fields[path+"unit_label"] = "invalid_value" // a label belongs to other only
		}
	case UnitOther:
		if in.UnitLabel == nil {
			fields[path+"unit_label"] = "required"
		} else if label, code := trimmedText(*in.UnitLabel, maxUnitLabelRunes); code != "" {
			fields[path+"unit_label"] = code
		} else {
			out.UnitLabel = &label
		}
	case "":
		fields[path+"unit"] = "required"
	default:
		fields[path+"unit"] = "invalid_value"
	}
	if q, code := parseDecimal(in.Quantity); code != "" {
		fields[path+"quantity"] = code
	} else {
		out.Quantity = int64(q)
	}
	want := map[string]bool{}
	switch in.Unit {
	case UnitSquareMeter:
		want["width_m"], want["height_m"] = true, true
	case UnitLinearMeter:
		want["length_m"] = true
	}
	for _, m := range []struct {
		name string
		in   *string
		out  **int64
	}{{"width_m", in.Width, &out.Width}, {"height_m", in.Height, &out.Height}, {"length_m", in.Length, &out.Length}} {
		switch {
		case m.in == nil && want[m.name]:
			fields[path+m.name] = "required"
		case m.in == nil:
		case !want[m.name]:
			fields[path+m.name] = "invalid_value" // a measure the unit does not have, never silently dropped
		default:
			if d, code := parseDecimal(*m.in); code != "" {
				fields[path+m.name] = code
			} else {
				v := int64(d)
				*m.out = &v
			}
		}
	}
	if !validMoney(in.UnitPrice) || !validCurrency(in.UnitPrice.Currency) {
		fields[path+"unit_price"] = "invalid_value"
	}
	return out
}

// normalizeTerm checks a payment term: 1..10000 basis points, a description of up to 120 characters, and exactly the due of its
// mode: a valid date for fixed_date, 0..3650 days for the offsets, never both (005/DD-9). Free text is never parsed into terms.
func normalizeTerm(in PaymentTerm, path string, fields FieldErrors) termContent {
	out := termContent{Description: in.Description, BasisPoints: in.BasisPoints, DueKind: in.DueKind}
	if in.Description != nil {
		if code := plainText(*in.Description, maxTermDescriptionRunes); code != "" {
			fields[path+"description"] = code
		}
	}
	if in.BasisPoints < 1 || in.BasisPoints > fullBasisPoints {
		fields[path+"basis_points"] = "invalid_value"
	}
	switch in.DueKind {
	case DueFixedDate:
		if in.OffsetDays != nil {
			fields[path+"offset_days"] = "invalid_value"
		}
		if in.DueDate == nil {
			fields[path+"due_date"] = "required"
		} else if day, err := time.Parse(dateLayout, *in.DueDate); err != nil {
			fields[path+"due_date"] = "invalid_format"
		} else {
			canonical := day.Format(dateLayout)
			out.DueDate = &canonical
		}
	case DueApprovalOffset, DueDeliveryOffset:
		if in.DueDate != nil {
			fields[path+"due_date"] = "invalid_value"
		}
		switch {
		case in.OffsetDays == nil:
			fields[path+"offset_days"] = "required"
		case *in.OffsetDays < 0 || *in.OffsetDays > maxOffsetDays:
			fields[path+"offset_days"] = "invalid_value"
		default:
			days := *in.OffsetDays
			out.OffsetDays = &days
		}
	case "":
		fields[path+"due_kind"] = "required"
	default:
		fields[path+"due_kind"] = "invalid_value"
	}
	return out
}
