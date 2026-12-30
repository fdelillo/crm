package quote

import (
	"maps"
	"strconv"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/google/uuid"
)

func ars(cents int64) Money { return Money{AmountCents: cents, Currency: "ARS"} }

func unitLine(description string, quantity string, price int64) ItemInput {
	return ItemInput{Description: description, Unit: UnitUnit, Quantity: quantity, UnitPrice: ars(price)}
}

// validReplacement is a draft with one line of each kind of unit, no discount and no VAT.
func validReplacement() Replacement {
	return Replacement{RequestID: uuid.New(), ExpectedRevision: 1, Title: "Propuesta", ValidityDays: 15, VAT: VAT{Kind: "none"},
		Items: []ItemInput{
			unitLine("Portón", "1", 150000),
			{Description: "Ventana", Unit: UnitSquareMeter, Quantity: "2", Width: ptr("1.5"), Height: ptr("2.2"), UnitPrice: ars(10000)},
			{Description: "Zócalo", Unit: UnitLinearMeter, Quantity: "3", Length: ptr("1.25"), UnitPrice: ars(2000)},
		}}
}

// T-005-B201 (005/US-1.2–1.8, FR-002, FR-003, DD-3, data-model §2): the three kinds of lines of the independent test of the phase are
// computed by the server, and a line is refused for what it is, with the field of the request and never with its value.
func TestNormalizeReplacement_Lines(t *testing.T) {
	got, fields := normalizeReplacement(validReplacement())
	if fields != nil {
		t.Fatalf("a valid replacement: %v", fields)
	}
	if want := []int64{150000, 66000, 7500}; !equalInts(got.Lines, want) || got.Amounts != (amounts{223500, 0, 223500, 0, 223500}) {
		t.Fatalf("lines %v and amounts %+v, want %v and 223500", got.Lines, got.Amounts, want)
	}
	for _, tc := range []struct {
		name   string
		change func(*ItemInput)
		want   map[string]string
	}{
		{"fractional hours", func(i *ItemInput) { i.Unit, i.Quantity = UnitHour, "2.5" }, nil},
		{"other with its label", func(i *ItemInput) { i.Unit, i.UnitLabel = UnitOther, ptr(" viaje ") }, nil},
		{"other without a label", func(i *ItemInput) { i.Unit = UnitOther }, map[string]string{"items.0.unit_label": "required"}},
		{"other with a blank label", func(i *ItemInput) { i.Unit, i.UnitLabel = UnitOther, ptr("  ") }, map[string]string{"items.0.unit_label": "required"}},
		{"other with a long label", func(i *ItemInput) { i.Unit, i.UnitLabel = UnitOther, ptr(strings.Repeat("v", 21)) },
			map[string]string{"items.0.unit_label": "too_long"}},
		{"label on another unit", func(i *ItemInput) { i.UnitLabel = ptr("u") }, map[string]string{"items.0.unit_label": "invalid_value"}},
		{"unknown unit", func(i *ItemInput) { i.Unit = "kilogram" }, map[string]string{"items.0.unit": "invalid_value"}},
		{"no unit", func(i *ItemInput) { i.Unit = "" }, map[string]string{"items.0.unit": "required"}},
		{"blank description", func(i *ItemInput) { i.Description = " " }, map[string]string{"items.0.description": "required"}},
		{"description of 500 characters", func(i *ItemInput) { i.Description = strings.Repeat("😀", 500) }, nil},
		{"description of 501 characters", func(i *ItemInput) { i.Description = strings.Repeat("ñ", 501) }, map[string]string{"items.0.description": "too_long"}},
		{"description with a NUL", func(i *ItemInput) { i.Description = "a\x00b" }, map[string]string{"items.0.description": "invalid_value"}},
		{"quantity zero", func(i *ItemInput) { i.Quantity = "0" }, map[string]string{"items.0.quantity": "invalid_value"}},
		{"quantity with three decimals", func(i *ItemInput) { i.Quantity = "1.001" }, map[string]string{"items.0.quantity": "invalid_format"}},
		{"square metre without its height", func(i *ItemInput) { i.Unit, i.Width = UnitSquareMeter, ptr("1") }, map[string]string{"items.0.height_m": "required"}},
		{"square metre with a length", func(i *ItemInput) {
			i.Unit, i.Width, i.Height, i.Length = UnitSquareMeter, ptr("1"), ptr("1"), ptr("1")
		},
			map[string]string{"items.0.length_m": "invalid_value"}},
		{"linear metre without its length", func(i *ItemInput) { i.Unit = UnitLinearMeter }, map[string]string{"items.0.length_m": "required"}},
		{"linear metre with a width", func(i *ItemInput) { i.Unit, i.Length, i.Width = UnitLinearMeter, ptr("1"), ptr("1") },
			map[string]string{"items.0.width_m": "invalid_value"}},
		{"unit with a measure", func(i *ItemInput) { i.Width = ptr("1") }, map[string]string{"items.0.width_m": "invalid_value"}},
		{"measure zero", func(i *ItemInput) { i.Unit, i.Length = UnitLinearMeter, ptr("0") }, map[string]string{"items.0.length_m": "invalid_value"}},
		{"measure past a million", func(i *ItemInput) { i.Unit, i.Length = UnitLinearMeter, ptr("1000000.01") }, map[string]string{"items.0.length_m": "invalid_value"}},
		{"price zero", func(i *ItemInput) { i.UnitPrice = ars(0) }, nil},
		{"price past 2^53 - 1", func(i *ItemInput) { i.UnitPrice = ars(maxSafeInteger + 1) }, map[string]string{"items.0.unit_price": "invalid_value"}},
		{"negative price", func(i *ItemInput) { i.UnitPrice = ars(-1) }, map[string]string{"items.0.unit_price": "invalid_value"}},
		{"unknown currency", func(i *ItemInput) { i.UnitPrice.Currency = "EUR" }, map[string]string{"items.0.unit_price": "invalid_value"}},
		{"line past 2^53 - 1", func(i *ItemInput) { i.Quantity, i.UnitPrice = "1.01", ars(maxSafeInteger) }, map[string]string{"items.0.unit_price": "invalid_value"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := validReplacement()
			in.Items = in.Items[:1]
			tc.change(&in.Items[0])
			_, fields := normalizeReplacement(in)
			if !maps.Equal(map[string]string(fields), tc.want) {
				t.Fatalf("fields = %v, want %v", fields, tc.want)
			}
		})
	}
}

// T-005-B201 (005/FR-004, DD-4, DD-12, INV-3): the discount has one kind, the VAT none or one of the three rates, the subtotal and
// the total stay within 2^53 - 1, and a draft has at most 50 lines; the same line cannot be kept twice.
func TestNormalizeReplacement_DiscountVATAndLimits(t *testing.T) {
	both := 1000
	for _, tc := range []struct {
		name   string
		change func(*Replacement)
		want   map[string]string
	}{
		{"percent 100", func(r *Replacement) { r.Discount = &Discount{Kind: "percent", BasisPoints: ptr(10000)} }, nil},
		{"percent 100.01", func(r *Replacement) { r.Discount = &Discount{Kind: "percent", BasisPoints: ptr(10001)} },
			map[string]string{"discount.basis_points": "invalid_value"}},
		{"amount equal to the subtotal", func(r *Replacement) { r.Discount = &Discount{Kind: "amount", Amount: ptr(ars(223500))} }, nil},
		{"amount past the subtotal", func(r *Replacement) { r.Discount = &Discount{Kind: "amount", Amount: ptr(ars(223501))} },
			map[string]string{"discount.amount": "invalid_value"}},
		{"both kinds as percent", func(r *Replacement) {
			r.Discount = &Discount{Kind: "percent", BasisPoints: &both, Amount: ptr(ars(1))}
		}, map[string]string{"discount.amount": "invalid_value"}},
		{"both kinds as amount", func(r *Replacement) {
			r.Discount = &Discount{Kind: "amount", BasisPoints: &both, Amount: ptr(ars(1))}
		}, map[string]string{"discount.basis_points": "invalid_value"}},
		{"amount in an unknown currency", func(r *Replacement) {
			r.Discount = &Discount{Kind: "amount", Amount: &Money{AmountCents: 1, Currency: "EUR"}}
		},
			map[string]string{"discount.amount": "invalid_value"}},
		{"unknown kind of discount", func(r *Replacement) { r.Discount = &Discount{Kind: "gift"} }, map[string]string{"discount.kind": "invalid_value"}},
		{"VAT rate 0", func(r *Replacement) { r.VAT = VAT{Kind: "rate", BasisPoints: ptr(0)} }, nil},
		{"VAT 10.5", func(r *Replacement) { r.VAT = VAT{Kind: "rate", BasisPoints: ptr(1050)} }, nil},
		{"VAT 21", func(r *Replacement) { r.VAT = VAT{Kind: "rate", BasisPoints: ptr(2100)} }, nil},
		{"VAT rate not offered", func(r *Replacement) { r.VAT = VAT{Kind: "rate", BasisPoints: ptr(500)} }, map[string]string{"vat.basis_points": "invalid_value"}},
		{"VAT rate without its rate", func(r *Replacement) { r.VAT = VAT{Kind: "rate"} }, map[string]string{"vat.basis_points": "required"}},
		{"no VAT with a rate", func(r *Replacement) { r.VAT = VAT{Kind: "none", BasisPoints: ptr(2100)} }, map[string]string{"vat.basis_points": "invalid_value"}},
		{"unknown VAT", func(r *Replacement) { r.VAT = VAT{Kind: "exempt"} }, map[string]string{"vat.kind": "invalid_value"}},
		{"subtotal past 2^53 - 1", func(r *Replacement) {
			r.Items = []ItemInput{unitLine("a", "1", maxSafeInteger), unitLine("b", "0.01", 100)}
		}, map[string]string{"items": "invalid_value"}},
		{"net plus VAT past 2^53 - 1", func(r *Replacement) {
			r.Items, r.VAT = []ItemInput{unitLine("a", "1", maxSafeInteger)}, VAT{Kind: "rate", BasisPoints: ptr(2100)}
		}, map[string]string{"vat": "invalid_value"}},
		{"49 lines", func(r *Replacement) { r.Items = lines(49) }, nil},
		{"50 lines", func(r *Replacement) { r.Items = lines(50) }, nil},
		{"51 lines", func(r *Replacement) { r.Items = lines(51) }, map[string]string{"items": "invalid_value"}},
		{"the same line twice", func(r *Replacement) {
			id := uuid.New()
			r.Items[0].ID, r.Items[2].ID = &id, &id
		}, map[string]string{"items.2.id": "invalid_value"}},
		{"title too long", func(r *Replacement) { r.Title = strings.Repeat("a", 121) }, map[string]string{"title": "too_long"}},
		{"validity zero", func(r *Replacement) { r.ValidityDays = 0 }, map[string]string{"validity_days": "invalid_value"}},
		{"validity 366", func(r *Replacement) { r.ValidityDays = 366 }, map[string]string{"validity_days": "invalid_value"}},
		{"terms of 2000 characters and empty observations", func(r *Replacement) { r.Terms, r.Observations = ptr(strings.Repeat("ñ", 2000)), ptr("") }, nil},
		{"terms of 2001 characters", func(r *Replacement) { r.Terms = ptr(strings.Repeat("ñ", 2001)) }, map[string]string{"terms": "too_long"}},
		{"observations with a NUL", func(r *Replacement) { r.Observations = ptr("a\x00") }, map[string]string{"observations": "invalid_value"}},
		{"revision zero", func(r *Replacement) { r.ExpectedRevision = 0 }, map[string]string{"expected_revision": "invalid_value"}},
		{"no request", func(r *Replacement) { r.RequestID = uuid.Nil }, map[string]string{"request_id": "required"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := validReplacement()
			tc.change(&in)
			_, fields := normalizeReplacement(in)
			if !maps.Equal(map[string]string(fields), tc.want) {
				t.Fatalf("fields = %v, want %v", fields, tc.want)
			}
		})
	}
}

func lines(n int) []ItemInput {
	out := make([]ItemInput, n)
	for i := range out {
		out[i] = unitLine("Línea "+strconv.Itoa(i), "1", 100)
	}
	return out
}

func term(bp int, kind DueKind, date *string, days *int) PaymentTerm {
	return PaymentTerm{BasisPoints: bp, DueKind: kind, DueDate: date, OffsetDays: days}
}

// T-005-B205 (005/US-4.3, FR-016, P-4, DD-9, INV-4, INV-11): the terms are structured and their own: an empty list is no terms, a list
// has 1 to 60 terms of 1 to 10000 basis points that add up to exactly 10000, a fixed date is a real date, an offset is 0 to 3650 days,
// and a mode never carries the due of another. A delivery offset is kept as it is: the date of the delivery is asked at the approval,
// never taken as today. Text in the terms (a "50 %" in terms) never becomes a payment term.
func TestNormalizeReplacement_PaymentTerms(t *testing.T) {
	half := 5000
	for _, tc := range []struct {
		name  string
		terms []PaymentTerm
		want  map[string]string
	}{
		{"none", nil, nil},
		{"one of 100 %", []PaymentTerm{term(10000, DueApprovalOffset, nil, ptr(0))}, nil},
		{"deposit and delivery", []PaymentTerm{
			{Description: ptr("Seña"), BasisPoints: half, DueKind: DueApprovalOffset, OffsetDays: ptr(0)},
			{Description: ptr(""), BasisPoints: half, DueKind: DueDeliveryOffset, OffsetDays: ptr(3650)},
		}, nil},
		{"a fixed date", []PaymentTerm{term(10000, DueFixedDate, ptr("2028-02-29"), nil)}, nil},
		{"sixty terms", sixtyTerms(), nil},
		{"sixty-one terms", append(sixtyTerms(), term(1, DueApprovalOffset, nil, ptr(0))), map[string]string{"payment_terms": "invalid_value"}},
		{"less than 100 %", []PaymentTerm{term(9999, DueApprovalOffset, nil, ptr(0))}, map[string]string{"payment_terms": "invalid_value"}},
		{"more than 100 %", []PaymentTerm{term(10000, DueApprovalOffset, nil, ptr(0)), term(1, DueApprovalOffset, nil, ptr(0))},
			map[string]string{"payment_terms": "invalid_value"}},
		{"zero basis points", []PaymentTerm{term(0, DueApprovalOffset, nil, ptr(0)), term(10000, DueApprovalOffset, nil, ptr(0))},
			map[string]string{"payment_terms.0.basis_points": "invalid_value"}},
		{"offset of 3651 days", []PaymentTerm{term(10000, DueDeliveryOffset, nil, ptr(3651))}, map[string]string{"payment_terms.0.offset_days": "invalid_value"}},
		{"negative offset", []PaymentTerm{term(10000, DueApprovalOffset, nil, ptr(-1))}, map[string]string{"payment_terms.0.offset_days": "invalid_value"}},
		{"offset without its days", []PaymentTerm{term(10000, DueApprovalOffset, nil, nil)}, map[string]string{"payment_terms.0.offset_days": "required"}},
		{"offset with a date", []PaymentTerm{term(10000, DueDeliveryOffset, ptr("2027-01-31"), ptr(3))}, map[string]string{"payment_terms.0.due_date": "invalid_value"}},
		{"fixed date without its date", []PaymentTerm{term(10000, DueFixedDate, nil, nil)}, map[string]string{"payment_terms.0.due_date": "required"}},
		{"fixed date with an offset", []PaymentTerm{term(10000, DueFixedDate, ptr("2027-01-31"), ptr(3))}, map[string]string{"payment_terms.0.offset_days": "invalid_value"}},
		{"a date that does not exist", []PaymentTerm{term(10000, DueFixedDate, ptr("2027-02-29"), nil)}, map[string]string{"payment_terms.0.due_date": "invalid_format"}},
		{"a date with a time", []PaymentTerm{term(10000, DueFixedDate, ptr("2027-01-31T00:00:00Z"), nil)}, map[string]string{"payment_terms.0.due_date": "invalid_format"}},
		{"unknown mode", []PaymentTerm{term(10000, "next_month", nil, ptr(0))}, map[string]string{"payment_terms.0.due_kind": "invalid_value"}},
		{"description of 121 characters", []PaymentTerm{{Description: ptr(strings.Repeat("ñ", 121)), BasisPoints: 10000, DueKind: DueApprovalOffset,
			OffsetDays: ptr(0)}}, map[string]string{"payment_terms.0.description": "too_long"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := validReplacement()
			in.Terms = ptr("Seña del 50 % y saldo contra entrega")
			in.PaymentTerms = tc.terms
			got, fields := normalizeReplacement(in)
			if !maps.Equal(map[string]string(fields), tc.want) {
				t.Fatalf("fields = %v, want %v", fields, tc.want)
			}
			if tc.want == nil && len(got.Content.PaymentTerms) != len(tc.terms) {
				t.Fatalf("terms = %v, want the %d given and none from the text", got.Content.PaymentTerms, len(tc.terms))
			}
		})
	}
}

func sixtyTerms() []PaymentTerm {
	out := make([]PaymentTerm, 60)
	for i := range out {
		bp := 166
		if i == 0 {
			bp = 10000 - 59*166
		}
		out[i] = term(bp, DueApprovalOffset, nil, ptr(i))
	}
	return out
}

// T-005-B203 (005/DD-2, data-model §3.7): the fingerprint of a replacement covers its quote, its revision and every part of its content,
// and a request with the same content has the same one.
func TestReplaceFingerprint(t *testing.T) {
	p := authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleOperator}
	quoteID := uuid.New()
	base, _ := normalizeReplacement(validReplacement())
	same := base
	if string(replaceFingerprint(p, quoteID, base)) != string(replaceFingerprint(p, quoteID, same)) {
		t.Fatal("the same replacement has two fingerprints")
	}
	for name, change := range map[string]func(*Replacement){
		"revision":    func(r *Replacement) { r.ExpectedRevision = 2 },
		"title":       func(r *Replacement) { r.Title = "Otra" },
		"price":       func(r *Replacement) { r.Items[0].UnitPrice = ars(150001) },
		"order":       func(r *Replacement) { r.Items[0], r.Items[1] = r.Items[1], r.Items[0] },
		"kept line":   func(r *Replacement) { id := uuid.New(); r.Items[0].ID = &id },
		"origin":      func(r *Replacement) { id := uuid.New(); r.Items[0].CatalogItemID = &id },
		"no terms":    func(r *Replacement) { r.Terms = ptr("") },
		"VAT":         func(r *Replacement) { r.VAT = VAT{Kind: "rate", BasisPoints: ptr(0)} },
		"payment due": func(r *Replacement) { r.PaymentTerms = []PaymentTerm{term(10000, DueApprovalOffset, nil, ptr(1))} },
	} {
		in := validReplacement()
		in.RequestID = base.RequestID
		change(&in)
		other, fields := normalizeReplacement(in)
		if fields != nil {
			t.Fatalf("%s: %v", name, fields)
		}
		if string(replaceFingerprint(p, quoteID, other)) == string(replaceFingerprint(p, quoteID, base)) {
			t.Errorf("a change of %s keeps the fingerprint", name)
		}
	}
	if string(replaceFingerprint(p, uuid.New(), base)) == string(replaceFingerprint(p, quoteID, base)) {
		t.Error("another quote keeps the fingerprint")
	}
}

func equalInts(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
