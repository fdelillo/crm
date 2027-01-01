package pdf

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/fdelillo/crm/internal/quote"
)

// T-005-B401 (005/INV-3, ADR-029): amounts and quantities are written from integers, exact up to their limits.
func TestFormatsAreExact(t *testing.T) {
	spaced := func(s string) string { return strings.ReplaceAll(s, "\u00a0", " ") }
	for cents, want := range map[int64]string{0: "ARS 0,00", 5: "ARS 0,05", 99: "ARS 0,99", 100: "ARS 1,00", 123456: "ARS 1.234,56", 100000000: "ARS 1.000.000,00",
		1<<53 - 1: "ARS 90.071.992.547.409,91"} {
		if got := spaced(formatMoney(money(cents))); got != want {
			t.Errorf("formatMoney(%d) = %q, want %q", cents, got, want)
		}
	}
	for n, want := range map[quote.Decimal]string{1: "0,01", 10: "0,1", 100: "1", 125: "1,25", 100000000: "1.000.000"} {
		if got := formatDecimal(n); got != want {
			t.Errorf("formatDecimal(%d) = %q, want %q", n, got, want)
		}
	}
	for _, c := range []struct {
		factors []quote.Decimal
		want    string
	}{{[]quote.Decimal{1, 1, 1}, "0,000001"}, {[]quote.Decimal{150, 200, 200}, "6"}, {[]quote.Decimal{333, 333}, "11,0889"},
		{[]quote.Decimal{100000000, 100000000, 100000000}, "1.000.000.000.000.000.000"}} {
		if got := formatProduct(c.factors...); got != c.want {
			t.Errorf("formatProduct(%v) = %q, want %q", c.factors, got, c.want)
		}
	}
	for bp, want := range map[int]string{0: "0 %", 1: "0,01 %", 1050: "10,5 %", 2100: "21 %", 10000: "100 %"} {
		if got := spaced(formatPercent(bp)); got != want {
			t.Errorf("formatPercent(%d) = %q, want %q", bp, got, want)
		}
	}
	for digits, want := range map[string]string{"30123456781": "CUIT o CUIL 30-12345678-1", "12345678": "DNI 12.345.678", "1234567": "DNI 1.234.567"} {
		if got := customerTaxID(digits); got != want {
			t.Errorf("customerTaxID(%s) = %q, want %q", digits, got, want)
		}
	}
}

// T-005-B401 (005/P-4, DD-9): each way to set the date of a payment term.
func TestPaymentTermText(t *testing.T) {
	for _, c := range []struct {
		term quote.PaymentTerm
		want string
	}{
		{quote.PaymentTerm{BasisPoints: 10000, DueKind: quote.DueApprovalOffset, OffsetDays: ptr(0)}, "100 % · al aprobar"},
		{quote.PaymentTerm{BasisPoints: 10000, DueKind: quote.DueApprovalOffset, OffsetDays: ptr(1)}, "100 % · a 1 día de la aprobación"},
		{quote.PaymentTerm{BasisPoints: 10000, DueKind: quote.DueDeliveryOffset, OffsetDays: ptr(0)}, "100 % · contra entrega"},
		{quote.PaymentTerm{BasisPoints: 3333, Description: ptr("Saldo"), DueKind: quote.DueDeliveryOffset, OffsetDays: ptr(45)}, "33,33 % · Saldo · a 45 días de la entrega"},
		{quote.PaymentTerm{BasisPoints: 1, DueKind: quote.DueFixedDate, DueDate: ptr("2027-12-31")}, "0,01 % · el 31/12/2027"},
	} {
		if got := strings.ReplaceAll(paymentTermText(c.term), "\u00a0", " "); got != c.want {
			t.Errorf("payment term = %q, want %q", got, c.want)
		}
	}
}

// T-005-B401 (005/INV-4): lines never lose a character, except the spaces where they are broken, and never pass the width.
func TestWrap(t *testing.T) {
	measure := func(s string) float64 { return float64(utf8.RuneCountInString(s)) }
	for _, c := range []struct {
		text string
		want []string
	}{
		{"", []string{""}},
		{"uno dos tres", []string{"uno dos", "tres"}},
		{"uno dos  tres", []string{"uno dos", "tres"}},
		{"1234567 9", []string{"1234567", "9"}},
		{"12345678", []string{"12345678"}},
		{"ñandúñandúñandú x", []string{"ñandúñan", "dúñandú", "x"}},
		{"a 123456789", []string{"a", "12345678", "9"}},
		{" a b", []string{" a b"}},
		{"uno\n\ndos\n", []string{"uno", "", "dos", ""}},
		{"  sangría", []string{"sangría"}},
	} {
		if got := wrap(c.text, 8, measure); !slices.Equal(got, c.want) {
			t.Errorf("wrap(%q) = %q, want %q", c.text, got, c.want)
		}
	}
	if got := wrap("ab", 0.5, measure); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("a width under a character: %q", got)
	}
}
