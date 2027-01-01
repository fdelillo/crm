// Package pdf writes the documents of the quotes with gopdf. It is the only package of the module that knows the library: the quotes
// see quote.DocumentRenderer (ADR-040). It reads nothing from the network nor from the disk, and it computes no amount: it writes the
// ones of the snapshot.
package pdf

import (
	"context"
	"fmt"
	"unicode"
	"unicode/utf8"

	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/signintech/gopdf"
)

var (
	body      = style{regular, 9, false}
	small     = style{regular, 8, true}
	strong    = style{bold, 9, false}
	heading   = style{bold, 10, false}
	nameStyle = style{bold, 13, false}
	docName   = style{bold, 16, false}
)

const (
	logoMaxWidth  = 150.0
	logoMaxHeight = 56.0
	// headerSplit is where the identity of the company ends and that of the document starts.
	headerSplit = 300.0
	gap         = 12.0
)

// The columns of the items: x is relative to the content.
var (
	descriptionCol = column{x: marginX, width: 212}
	quantityCol    = column{x: marginX + 220, width: 78, align: right}
	priceCol       = column{x: marginX + 304, width: 100, align: right}
	subtotalCol    = column{x: marginX + 410, width: contentWidth - 410, align: right}
)

// Renderer implements quote.DocumentRenderer. It has no state, so it can render several documents at once.
type Renderer struct{}

// New is a renderer with the embedded fonts.
func New() Renderer { return Renderer{} }

// Render writes the document of a snapshot. Two renders of the same snapshot are the same bytes.
// T-005-B402 (005/US-2, US-3.1, FR-005, FR-018, P-3, ADR-040, INV-4, INV-5)
func (Renderer) Render(ctx context.Context, s quote.DocumentSnapshot) (quote.RenderedPDF, error) {
	p := newPage(ctx)
	writeHeader(p, s)
	writeParties(p, s)
	writeItems(p, s)
	writeTotals(p, s)
	writePaymentTerms(p, s.PaymentTerms)
	writeText(p, "Condiciones comerciales", s.Terms)
	writeText(p, "Observaciones", s.Observations)
	return p.finish(s.Number, s.Draft)
}

func (c column) with(lines ...[]line) column {
	c.lines = nil
	for _, l := range lines {
		c.lines = append(c.lines, l...)
	}
	return c
}

// contactLines are the data of a company or a customer that exist, one under the other.
func contactLines(p *page, width float64, taxID string, c references.DocumentContact) []line {
	out := p.lines(body, width, taxID)
	for _, datum := range []*string{c.Address, c.Phone, c.Email} {
		out = append(out, p.lines(body, width, textOf(datum))...)
	}
	return out
}

func writeHeader(p *page, s quote.DocumentSnapshot) {
	if s.Logo != nil {
		writeLogo(p, *s.Logo)
	}
	companyTaxID := ""
	if s.Company.TaxID != nil {
		companyTaxID = "CUIT " + formatTaxID(*s.Company.TaxID)
	}
	company := column{x: marginX, width: headerSplit - gap}
	company = company.with(p.lines(nameStyle, company.width, s.Company.Name), contactLines(p, company.width, companyTaxID, s.Company))
	document := column{x: marginX + headerSplit, width: contentWidth - headerSplit, align: right}
	document = document.with(p.lines(docName, document.width, capitalized(s.Labels.Quote.Singular)), p.lines(nameStyle, document.width, s.Number),
		p.lines(body, document.width, "Fecha: "+formatDate(s.IssuedOn)),
		p.lines(body, document.width, "Válido hasta el "+formatDate(s.ValidUntil)+" inclusive"))
	p.row(company, document)
	p.space(8)
	p.rule(120)
	p.space(8)
}

// writeLogo draws the logo at the top left, inside its box and with its own proportions, never larger than one point per pixel.
func writeLogo(p *page, logo references.DocumentLogo) {
	if p.err != nil {
		return
	}
	img, err := prepareLogo(logo)
	if err != nil {
		p.fail(err)
		return
	}
	scale := min(logoMaxWidth/float64(img.width), logoMaxHeight/float64(img.height), 1)
	box := gopdf.Rect{W: float64(img.width) * scale, H: float64(img.height) * scale}
	holder, err := gopdf.ImageHolderByBytes(img.data)
	if err == nil {
		err = p.pdf.ImageByHolder(holder, marginX, p.y, &box)
	}
	if err != nil {
		p.fail(fmt.Errorf("pdf: draw logo: %w", err))
		return
	}
	p.space(box.H + 6)
}

// writeParties writes who the document is for, which project it belongs to and its title.
func writeParties(p *page, s quote.DocumentSnapshot) {
	customerTax := ""
	if s.Customer.TaxID != nil {
		customerTax = customerTaxID(*s.Customer.TaxID)
	}
	customer := column{x: marginX, width: headerSplit - gap}
	customer = customer.with(p.lines(small, customer.width, capitalized(s.Labels.Customer.Singular)), p.lines(strong, customer.width, s.Customer.Name),
		contactLines(p, customer.width, customerTax, s.Customer))
	project := column{x: marginX + headerSplit, width: contentWidth - headerSplit}
	project = project.with(p.lines(small, project.width, capitalized(s.Labels.Project.Singular)), p.lines(strong, project.width, s.Project.Name),
		p.lines(body, project.width, s.Project.Number))
	p.row(customer, project)
	p.space(gap)
	title := column{x: marginX, width: contentWidth}
	p.row(title.with(p.lines(style{bold, 12, false}, title.width, s.Title)))
	p.space(6)
}

func writeItems(p *page, s quote.DocumentSnapshot) {
	header := func() {
		p.row(descriptionCol.with(p.lines(strong, descriptionCol.width, "Descripción")), quantityCol.with(p.lines(strong, quantityCol.width, "Cantidad")),
			priceCol.with(p.lines(strong, priceCol.width, "Precio")), subtotalCol.with(p.lines(strong, subtotalCol.width, "Subtotal")))
		p.space(2)
		p.rule(120)
		p.space(4)
	}
	// The header needs room for itself and for the first lines of an item, so it is never alone at the end of a page.
	p.need(strong.height() + 6 + 3*body.height())
	header()
	p.onNewPage = header
	defer func() { p.onNewPage = nil }()
	for _, it := range s.Items {
		if p.err != nil {
			return
		}
		cells := []column{
			descriptionCol.with(p.lines(body, descriptionCol.width, it.Description), p.lines(small, descriptionCol.width, measureText(it))),
			quantityCol.with(p.lines(body, quantityCol.width, quantityText(it))),
			priceCol.with(p.fitted(body, priceCol.width, formatMoney(it.UnitPrice)), p.lines(small, priceCol.width, priceUnit(it))),
			subtotalCol.with(p.fitted(body, subtotalCol.width, formatMoney(it.Subtotal))),
		}
		p.need(min(height(cells...), 4*body.height()))
		p.row(cells...)
		p.space(3)
		p.rule(215)
		p.space(4)
	}
}

// writeTotals writes the amounts the server computed: the subtotal and the discount when there is a discount, the net and the VAT when
// there is a rate, even of 0 %, and always the total. With no VAT there is never a net nor a VAT (005/US-2, P-3).
func writeTotals(p *page, s quote.DocumentSnapshot) {
	type total struct {
		label  string
		amount string
		style  style
	}
	var rows []total
	if s.Discount != nil {
		label := "Descuento"
		if s.Discount.Kind == "percent" && s.Discount.BasisPoints != nil {
			label += " (" + formatPercent(*s.Discount.BasisPoints) + ")"
		}
		rows = append(rows, total{"Subtotal", formatMoney(s.Totals.Subtotal), body}, total{label, "− " + formatMoney(s.Totals.Discount), body})
	}
	if s.VAT.Kind == "rate" && s.VAT.BasisPoints != nil {
		rows = append(rows, total{"Neto", formatMoney(s.Totals.Net), body}, total{"IVA " + formatPercent(*s.VAT.BasisPoints), formatMoney(s.Totals.VAT), body})
	}
	rows = append(rows, total{"Total", formatMoney(s.Totals.Total), style{bold, 12, false}})
	label := column{x: marginX + 220, width: 120}
	amount := column{x: marginX + 340, width: contentWidth - 340, align: right}
	var block []column
	h := 0.0
	for _, r := range rows {
		cells := []column{label.with(p.lines(r.style, label.width, r.label)), amount.with(p.fitted(r.style, amount.width, r.amount))}
		block = append(block, cells...)
		h += height(cells...) + 2
	}
	p.space(4)
	p.need(h) // the totals are never split between pages
	for i := 0; i < len(block); i += 2 {
		p.row(block[i], block[i+1])
		p.space(2)
	}
	p.space(gap)
}

func writePaymentTerms(p *page, terms []quote.PaymentTerm) {
	if len(terms) == 0 {
		return
	}
	full := column{x: marginX, width: contentWidth}
	p.need(heading.height() + 2*body.height())
	p.row(full.with(p.lines(heading, full.width, "Condiciones de pago")))
	for _, t := range terms {
		p.row(full.with(p.lines(body, full.width, paymentTermText(t))))
	}
	p.space(gap)
}

// writeText writes a free text of the quote under its heading, with its own line breaks.
func writeText(p *page, title string, text *string) {
	full := column{x: marginX, width: contentWidth}
	lines := p.lines(body, full.width, textOf(text))
	if len(lines) == 0 {
		return
	}
	p.need(heading.height() + 2*body.height())
	p.row(full.with(p.lines(heading, full.width, title)))
	p.row(full.with(lines))
	p.space(gap)
}

// capitalized starts a name of the company with a capital letter: they may be saved as "obra" or as "Obra".
func capitalized(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 || r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}
