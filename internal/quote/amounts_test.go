package quote

import (
	"strconv"
	"testing"
)

func scaled(v int64) *int64 { return &v }

// T-005-B201 (005/DD-3, data-model §2): a quantity or a measure is a decimal string with up to two decimals, from 0.01 to 1,000,000,
// kept as an integer at a scale of 100 with no rounding of the input: a third decimal, a sign, an exponent or a separator is a format
// error, and zero or more than a million is out of range. The canonical text has no trailing zeros.
func TestParseDecimal(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want int64
		code string
	}{
		{"0.01", 1, ""},
		{"1", 100, ""},
		{"1.5", 150, ""},
		{"1.50", 150, ""},
		{"2.25", 225, ""},
		{"1000000", 100000000, ""},
		{"1000000.00", 100000000, ""},
		{"0", 0, "invalid_value"},
		{"0.00", 0, "invalid_value"},
		{"1000000.01", 0, "invalid_value"},
		{"9999999.99", 0, "invalid_value"},
		{"0.001", 0, "invalid_format"},
		{"1.001", 0, "invalid_format"},
		{"10000000", 0, "invalid_format"},
		{"-1", 0, "invalid_format"},
		{"+1", 0, "invalid_format"},
		{"1e2", 0, "invalid_format"},
		{"1,5", 0, "invalid_format"},
		{"1.", 0, "invalid_format"},
		{".5", 0, "invalid_format"},
		{"01", 0, "invalid_format"},
		{" 1", 0, "invalid_format"},
		{"", 0, "invalid_format"},
		{"1_000", 0, "invalid_format"},
		{"١", 0, "invalid_format"},
	} {
		t.Run(tc.in, func(t *testing.T) {
			got, code := parseDecimal(tc.in)
			if code != tc.code || (code == "" && int64(got) != tc.want) {
				t.Fatalf("parseDecimal(%q) = %d, %q; want %d, %q", tc.in, got, code, tc.want, tc.code)
			}
		})
	}
	for in, want := range map[Decimal]string{1: "0.01", 10: "0.1", 100: "1", 150: "1.5", 225: "2.25", 100000000: "1000000", 105: "1.05"} {
		if got := in.String(); got != want {
			t.Errorf("Decimal(%d).String() = %q, want %q", in, got, want)
		}
	}
}

// T-005-B201 (005/US-1.2–1.8, FR-002, FR-003, DD-4, INV-3): each line is quantity × price, and m² and linear metres multiply their
// measures too; the base is exact (a scale of 100 per factor) and the line is rounded once, half up, to the cent. Nothing is rounded
// before the price multiplies the surface, and an intermediate past int64 is still exact.
func TestLineSubtotal(t *testing.T) {
	for _, tc := range []struct {
		name string
		line lineInput
		want int64
		ok   bool
	}{
		{"one unit", lineInput{unit: UnitUnit, quantity: 100, price: 150000}, 150000, true},
		{"fractional hours", lineInput{unit: UnitHour, quantity: 250, price: 1000}, 2500, true},
		{"other with a fractional quantity", lineInput{unit: UnitOther, quantity: 133, price: 999}, 1329, true}, // 13.2867
		{"half a cent rounds up", lineInput{unit: UnitUnit, quantity: 50, price: 1}, 1, true},
		{"less than half a cent rounds down", lineInput{unit: UnitUnit, quantity: 49, price: 1}, 0, true},
		{"price zero", lineInput{unit: UnitUnit, quantity: 100000000, price: 0}, 0, true},
		{"square metres", lineInput{unit: UnitSquareMeter, quantity: 200, width: scaled(150), height: scaled(220), price: 10000}, 66000, true},
		{"smallest surface keeps its six decimals", lineInput{unit: UnitSquareMeter, quantity: 1, width: scaled(1), height: scaled(1), price: 500000}, 1, true},
		{"smallest surface just under half a cent", lineInput{unit: UnitSquareMeter, quantity: 1, width: scaled(1), height: scaled(1), price: 499999}, 0, true},
		{"linear metres", lineInput{unit: UnitLinearMeter, quantity: 300, length: scaled(125), price: 2000}, 7500, true},
		{"linear half cent", lineInput{unit: UnitLinearMeter, quantity: 1, length: scaled(50), price: 100}, 1, true}, // 0.005 × 100 = 0.5
		{"intermediate past int64, exact result", lineInput{unit: UnitSquareMeter, quantity: 100000000, width: scaled(100), height: scaled(100), price: 9007199254},
			9007199254000000, true},
		{"largest quantity and price that still fit", lineInput{unit: UnitUnit, quantity: 100, price: maxSafeInteger}, maxSafeInteger, true},
		{"result past 2^53 - 1", lineInput{unit: UnitUnit, quantity: 101, price: maxSafeInteger}, 0, false},
		{"huge surface", lineInput{unit: UnitSquareMeter, quantity: 100000000, width: scaled(100000000), height: scaled(100000000), price: 1}, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := lineSubtotal(tc.line)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("lineSubtotal = %d, %v; want %d, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
	// Two lines of 0.50 × 1 cent: each one rounds to a cent and the subtotal adds the rounded lines.
	half := lineInput{unit: UnitUnit, quantity: 50, price: 1}
	a, _ := lineSubtotal(half)
	b, _ := lineSubtotal(half)
	got, field := computeAmounts([]int64{a, b}, nil, VAT{Kind: "none"})
	if field != "" || got.subtotal != 2 || got.total != 2 {
		t.Fatalf("two half cents = %+v, %q; want a subtotal of 2", got, field)
	}
}

func percent(bp int) *discountContent {
	return &discountContent{Kind: "percent", BasisPoints: &bp}
}

func amountOff(cents int64) *discountContent {
	return &discountContent{Kind: "amount", AmountCents: &cents, Currency: ptr("ARS")}
}

func ptr[T any](v T) *T { return &v }

func rate(bp int) VAT { return VAT{Kind: "rate", BasisPoints: &bp} }

// T-005-B201 (005/US-1.8, FR-004, DD-4, INV-3): the subtotal adds the rounded lines; the discount (a percent rounded half up, or an
// amount never past the subtotal) goes before the VAT; the VAT is rounded half up on the net; no VAT is not a rate of 0 % (both give
// a VAT of zero, only one shows it). Every output is checked against 2^53 - 1 and an excess names the field that caused it.
func TestComputeAmounts(t *testing.T) {
	for _, tc := range []struct {
		name     string
		lines    []int64
		discount *discountContent
		vat      VAT
		want     amounts
		field    string
	}{
		{"empty draft", nil, nil, VAT{Kind: "none"}, amounts{}, ""},
		{"no discount, no VAT", []int64{1000, 2000}, nil, VAT{Kind: "none"}, amounts{3000, 0, 3000, 0, 3000}, ""},
		{"percent zero", []int64{1000}, percent(0), VAT{Kind: "none"}, amounts{1000, 0, 1000, 0, 1000}, ""},
		{"percent ten", []int64{1000}, percent(1000), VAT{Kind: "none"}, amounts{1000, 100, 900, 0, 900}, ""},
		{"percent rounds half up", []int64{5}, percent(1000), VAT{Kind: "none"}, amounts{5, 1, 4, 0, 4}, ""}, // 0.5
		{"percent one hundred", []int64{1000}, percent(10000), VAT{Kind: "none"}, amounts{1000, 1000, 0, 0, 0}, ""},
		{"amount zero", []int64{1000}, amountOff(0), VAT{Kind: "none"}, amounts{1000, 0, 1000, 0, 1000}, ""},
		{"amount equal to the subtotal", []int64{1000}, amountOff(1000), VAT{Kind: "none"}, amounts{1000, 1000, 0, 0, 0}, ""},
		{"amount past the subtotal", []int64{1000}, amountOff(1001), VAT{Kind: "none"}, amounts{}, "discount.amount"},
		{"VAT rate zero", []int64{1000}, nil, rate(0), amounts{1000, 0, 1000, 0, 1000}, ""},
		{"VAT 10.5 after the discount", []int64{10000}, percent(1000), rate(1050), amounts{10000, 1000, 9000, 945, 9945}, ""},
		{"VAT 21 after an amount", []int64{10000}, amountOff(1), rate(2100), amounts{10000, 1, 9999, 2100, 12099}, ""}, // 2099.79
		{"VAT rounds half up", []int64{100}, nil, rate(1050), amounts{100, 0, 100, 11, 111}, ""},                       // 10.5
		{"largest subtotal", []int64{maxSafeInteger - 1, 1}, nil, VAT{Kind: "none"}, amounts{maxSafeInteger, 0, maxSafeInteger, 0, maxSafeInteger}, ""},
		{"subtotal past 2^53 - 1", []int64{maxSafeInteger, 1}, nil, VAT{Kind: "none"}, amounts{}, "items"},
		{"net plus VAT past 2^53 - 1", []int64{maxSafeInteger}, nil, rate(2100), amounts{}, "vat"},
		{"discount brings it back under", []int64{maxSafeInteger}, percent(5000), rate(2100), amounts{maxSafeInteger, 4503599627370496, 4503599627370495,
			945755921747804, 5449355549118299}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, field := computeAmounts(tc.lines, tc.discount, tc.vat)
			if field != tc.field || (field == "" && got != tc.want) {
				t.Fatalf("computeAmounts = %+v, %q; want %+v, %q", got, field, tc.want, tc.field)
			}
		})
	}
}

// T-005-B201: 0.000001 m² × price is exact for every price of a small table, never a float: the result is the price divided by a
// million, rounded half up.
func TestSmallestSurfaceIsExact(t *testing.T) {
	for _, price := range []int64{0, 1, 499999, 500000, 1499999, 1500000, 999999999999} {
		t.Run(strconv.FormatInt(price, 10), func(t *testing.T) {
			got, ok := lineSubtotal(lineInput{unit: UnitSquareMeter, quantity: 1, width: scaled(1), height: scaled(1), price: price})
			want := price / 1000000
			if price%1000000 >= 500000 {
				want++
			}
			if !ok || got != want {
				t.Fatalf("0.000001 m² × %d = %d, %v; want %d", price, got, ok, want)
			}
		})
	}
}
