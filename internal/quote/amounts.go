package quote

import (
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

// Decimal is a quantity or a measure at a scale of 100: 1 is 0.01 and 100000000 is 1,000,000. It is never a float and never money
// (005/DD-3, data-model §2).
type Decimal int64

const (
	decimalScale = 100
	// maxDecimal is 1,000,000.00 at a scale of 100.
	maxDecimal Decimal = 100000000
)

// decimalPattern is QuoteDecimal of the contract: digits with no sign, exponent nor separator, no leading zero and up to two decimals.
var decimalPattern = regexp.MustCompile(`^(?:0|[1-9][0-9]{0,6})(?:\.[0-9]{1,2})?$`)

// parseDecimal reads a QuoteDecimal with no rounding: a text the pattern refuses is invalid_format (a third decimal included), and
// zero or more than a million is invalid_value.
// T-005-B202 (005/DD-3, P-3)
func parseDecimal(s string) (Decimal, string) {
	if !decimalPattern.MatchString(s) {
		return 0, "invalid_format"
	}
	whole, frac, _ := strings.Cut(s, ".")
	w, _ := strconv.ParseInt(whole, 10, 64) // at most 7 digits: the pattern says so
	f := int64(0)
	if frac != "" {
		f, _ = strconv.ParseInt(frac+strings.Repeat("0", 2-len(frac)), 10, 64)
	}
	d := Decimal(w*decimalScale + f)
	if d < 1 || d > maxDecimal {
		return 0, "invalid_value"
	}
	return d, ""
}

// String is the canonical text of a decimal: no trailing zeros and no point for a whole number (1, 1.5, 2.25).
func (d Decimal) String() string {
	whole, frac := int64(d)/decimalScale, int64(d)%decimalScale
	switch {
	case frac == 0:
		return strconv.FormatInt(whole, 10)
	case frac%10 == 0:
		return strconv.FormatInt(whole, 10) + "." + strconv.FormatInt(frac/10, 10)
	default:
		return strconv.FormatInt(whole, 10) + "." + strconv.FormatInt(100+frac, 10)[1:]
	}
}

// lineInput is what the subtotal of a line depends on: its unit, its quantity and measures at a scale of 100 and its price in cents.
type lineInput struct {
	unit                  Unit
	quantity              int64
	width, height, length *int64
	price                 int64
}

// lineSubtotal is quantity × price, times width × height for square metres and times length for linear metres, with a scale of 100
// per factor (a denominator of 100, 10000 or 1000000), rounded once half up to the cent. The product is exact whatever its size
// (math/big); ok is false when the rounded line is past 2^53 - 1 (005/DD-4, INV-3).
// T-005-B202 (005/FR-003, DD-4, ADR-029, INV-3)
func lineSubtotal(l lineInput) (int64, bool) {
	num := new(big.Int).Mul(big.NewInt(l.quantity), big.NewInt(l.price))
	den := int64(decimalScale)
	switch l.unit {
	case UnitSquareMeter:
		num.Mul(num, big.NewInt(*l.width))
		num.Mul(num, big.NewInt(*l.height))
		den *= decimalScale * decimalScale
	case UnitLinearMeter:
		num.Mul(num, big.NewInt(*l.length))
		den *= decimalScale
	}
	return roundHalfUp(num, big.NewInt(den))
}

// roundHalfUp divides a non-negative numerator, rounding half up, and says whether the result is within 0..2^53 - 1.
func roundHalfUp(num, den *big.Int) (int64, bool) {
	q, r := new(big.Int).QuoRem(num, den, new(big.Int))
	if r.Lsh(r, 1).Cmp(den) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if !q.IsInt64() || q.Int64() > maxSafeInteger {
		return 0, false
	}
	return q.Int64(), true
}

// amounts are the totals of a quote in cents of its currency.
type amounts struct {
	subtotal, discount, net, vat, total int64
}

// fullBasisPoints is 100 %.
const fullBasisPoints = 10000

// computeAmounts adds the rounded lines, takes the discount (a percent of the subtotal rounded half up, or an amount that is never
// past it) before the VAT, and adds the VAT rounded half up on the net; none has no VAT at all. When an output is out of range it
// returns the field of the request that caused it: items (the subtotal), discount.amount (more than the subtotal) or vat (the
// total). The discount and the VAT are already in range: normalizeReplacement checked them (005/DD-4, INV-3).
// T-005-B202 (005/FR-004, DD-4, INV-3)
func computeAmounts(lines []int64, discount *discountContent, vat VAT) (amounts, string) {
	var out amounts
	for _, line := range lines {
		out.subtotal += line // each line is at most 2^53 - 1 and there are at most 50: no int64 overflow
		if out.subtotal > maxSafeInteger {
			return amounts{}, "items"
		}
	}
	if discount != nil {
		switch discount.Kind {
		case "percent":
			out.discount, _ = roundHalfUp(new(big.Int).Mul(big.NewInt(out.subtotal), big.NewInt(int64(*discount.BasisPoints))), big.NewInt(fullBasisPoints))
		case "amount":
			if *discount.AmountCents > out.subtotal {
				return amounts{}, "discount.amount"
			}
			out.discount = *discount.AmountCents
		}
	}
	out.net = out.subtotal - out.discount
	if vat.Kind == "rate" {
		out.vat, _ = roundHalfUp(new(big.Int).Mul(big.NewInt(out.net), big.NewInt(int64(*vat.BasisPoints))), big.NewInt(fullBasisPoints))
	}
	out.total = out.net + out.vat
	if out.total > maxSafeInteger {
		return amounts{}, "vat"
	}
	return out, ""
}
