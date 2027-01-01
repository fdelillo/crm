package pdf

import (
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/fdelillo/crm/internal/quote"
)

// Every amount, quantity and percentage arrives as an integer and is written from integers: a float is only ever a position on the page
// (constitution IV, ADR-029).

// groupThousands writes a number with no sign with the points of es-AR: 1234567 is 1.234.567.
func groupThousands(digits string) string {
	var b strings.Builder
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// formatMoney writes an amount with the code of its currency, as the screens do: ARS 1.234,50.
func formatMoney(m quote.Money) string {
	return m.Currency + "\u00a0" + groupThousands(strconv.FormatInt(m.AmountCents/100, 10)) + "," + strconv.FormatInt(100+m.AmountCents%100, 10)[1:]
}

// formatScaled writes n / 10^scale exactly, with no trailing zeros: 1250 at a scale of 3 is 1,25.
func formatScaled(n *big.Int, scale int) string {
	digits := n.String()
	if len(digits) <= scale {
		digits = strings.Repeat("0", scale-len(digits)+1) + digits
	}
	whole, frac := digits[:len(digits)-scale], strings.TrimRight(digits[len(digits)-scale:], "0")
	if frac == "" {
		return groupThousands(whole)
	}
	return groupThousands(whole) + "," + frac
}

func formatDecimal(d quote.Decimal) string { return formatScaled(big.NewInt(int64(d)), 2) }

// formatProduct writes the exact product of some decimals: a surface or a length that is never rounded.
func formatProduct(factors ...quote.Decimal) string {
	n := big.NewInt(1)
	for _, f := range factors {
		n.Mul(n, big.NewInt(int64(f)))
	}
	return formatScaled(n, 2*len(factors))
}

// formatPercent writes basis points: 1050 is 10,5 %.
func formatPercent(basisPoints int) string {
	return formatScaled(big.NewInt(int64(basisPoints)), 2) + "\u00a0%"
}

func formatDate(day time.Time) string { return day.Format("02/01/2006") }

// formatTaxID writes the digits of a CUIT or CUIL as 30-12345678-1 and those of a DNI as 12.345.678.
func formatTaxID(digits string) string {
	if len(digits) == 11 {
		return digits[:2] + "-" + digits[2:10] + "-" + digits[10:]
	}
	return groupThousands(digits)
}

// customerTaxID names the document of a customer, as its sheet does.
func customerTaxID(digits string) string {
	if len(digits) == 11 {
		return "CUIT o CUIL " + formatTaxID(digits)
	}
	return "DNI " + formatTaxID(digits)
}

func textOf(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// quantityText is the quantity of a line with its unit. In square and linear metres it counts pieces: their measures go in
// measureText.
func quantityText(it quote.Item) string {
	n := formatDecimal(it.Quantity)
	switch it.Unit {
	case quote.UnitHour:
		return n + " h"
	case quote.UnitOther:
		return n + " " + textOf(it.UnitLabel)
	default:
		return n + " u."
	}
}

// priceUnit completes the unit price of a line.
func priceUnit(it quote.Item) string {
	switch it.Unit {
	case quote.UnitSquareMeter:
		return "por m²"
	case quote.UnitLinearMeter:
		return "por metro lineal"
	case quote.UnitHour:
		return "por hora"
	case quote.UnitOther:
		return "por " + textOf(it.UnitLabel)
	default:
		return "por unidad"
	}
}

// measureText is the measures of a line and the exact total the price multiplies, or nothing for a unit with no measures.
func measureText(it quote.Item) string {
	switch {
	case it.Unit == quote.UnitSquareMeter && it.Width != nil && it.Height != nil:
		return "Ancho " + formatDecimal(*it.Width) + " m × alto " + formatDecimal(*it.Height) + " m. Superficie total: " +
			formatProduct(*it.Width, *it.Height, it.Quantity) + " m²"
	case it.Unit == quote.UnitLinearMeter && it.Length != nil:
		return "Largo " + formatDecimal(*it.Length) + " m. Longitud total: " + formatProduct(*it.Length, it.Quantity) + " m"
	}
	return ""
}

// paymentTermText is a payment term in one sentence: its share, what it is and when it is due. A share is never turned into an amount:
// the instalments exist only after the approval (005/P-4).
func paymentTermText(t quote.PaymentTerm) string {
	out := formatPercent(t.BasisPoints)
	if d := textOf(t.Description); d != "" {
		out += " · " + d
	}
	return out + " · " + dueText(t)
}

func dueText(t quote.PaymentTerm) string {
	if t.DueKind == quote.DueFixedDate {
		day, err := time.Parse("2006-01-02", textOf(t.DueDate))
		if err != nil {
			return textOf(t.DueDate)
		}
		return "el " + formatDate(day)
	}
	days, at, after := 0, "al aprobar", "de la aprobación"
	if t.OffsetDays != nil {
		days = *t.OffsetDays
	}
	if t.DueKind == quote.DueDeliveryOffset {
		at, after = "contra entrega", "de la entrega"
	}
	switch days {
	case 0:
		return at
	case 1:
		return "a 1 día " + after
	default:
		return "a " + groupThousands(strconv.Itoa(days)) + " días " + after
	}
}
