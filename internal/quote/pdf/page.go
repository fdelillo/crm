package pdf

import (
	"context"
	"fmt"

	"github.com/fdelillo/crm/internal/platform/notosans"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/signintech/gopdf"
)

// The page is an A4 in points. The draft band goes above the content and the footer below it, on every page.
const (
	pageWidth     = 595.0
	pageHeight    = 842.0
	marginX       = 40.0
	contentTop    = 52.0
	contentBottom = pageHeight - 48.0
	contentWidth  = pageWidth - 2*marginX

	// lineFactor is the height of a line and ascentFactor where its baseline falls, over the size of the letter.
	lineFactor   = 1.4
	ascentFactor = 1.07
	// measureSize is the size the widths are read at once, so each character is measured with no rounding that matters.
	measureSize = 1000.0
)

type weight int

const (
	regular weight = iota
	bold
)

var families = [...]string{regular: "noto", bold: "noto-bold"}

// style is how a line is written.
type style struct {
	weight weight
	size   float64
	muted  bool
}

func (s style) height() float64 { return s.size * lineFactor }

type align int

const (
	left align = iota
	right
)

// line is a line that already fits in its column.
type line struct {
	text  string
	style style
}

// column is a part of the width with its lines.
type column struct {
	x, width float64
	align    align
	lines    []line
}

// page writes on a PDF from top to bottom, opening pages as it needs them. The first error stops everything after it: no method
// writes once err is set.
type page struct {
	ctx      context.Context
	pdf      *gopdf.GoPdf
	y        float64
	count    int
	advances [2]map[rune]float64 // by weight, at a size of 1
	glyphs   [2]map[rune]bool    // by weight, whether the font draws a character
	missing  rune
	// onNewPage writes what a page that continues another one repeats, such as the header of a table.
	onNewPage func()
	err       error
}

func newPage(ctx context.Context) *page {
	p := &page{ctx: ctx, pdf: &gopdf.GoPdf{}, advances: [2]map[rune]float64{{}, {}}, glyphs: [2]map[rune]bool{{}, {}}}
	p.pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	for w, font := range [...][]byte{regular: notosans.Regular(), bold: notosans.Bold()} {
		if err := p.pdf.AddTTFFontData(families[w], font); err != nil {
			p.fail(fmt.Errorf("pdf: load font: %w", err))
			return p
		}
	}
	p.open()
	p.missing = '?'
	if p.hasGlyph(regular, '\ufffd') && p.hasGlyph(bold, '\ufffd') {
		p.missing = '\ufffd'
	}
	return p
}

func (p *page) fail(err error) {
	if p.err == nil && err != nil {
		p.err = err
	}
}

// open starts a page. A document that needs one more than the limit is refused whole, never cut (005/P-3).
func (p *page) open() {
	if p.err != nil {
		return
	}
	if err := p.ctx.Err(); err != nil {
		p.fail(err)
		return
	}
	if p.count == quote.MaxDocumentPages {
		p.fail(quote.ErrDocumentTooLarge)
		return
	}
	p.pdf.AddPage()
	p.count++
	p.y = contentTop
	if p.onNewPage != nil {
		p.onNewPage()
	}
}

// need opens a page unless there are h points left in this one. What is taller than a whole page starts where it is and flows.
func (p *page) need(h float64) {
	if p.y+h > contentBottom && h <= contentBottom-contentTop {
		p.open()
	}
}

func (p *page) space(h float64) { p.y += h }

func (p *page) setFont(w weight, size float64) {
	if p.err == nil {
		p.fail(p.pdf.SetFont(families[w], "", size))
	}
}

func (p *page) hasGlyph(w weight, r rune) bool {
	if ok, known := p.glyphs[w][r]; known {
		return ok
	}
	p.setFont(w, measureSize)
	if p.err != nil {
		return false
	}
	ok, err := p.pdf.IsCurrFontContainGlyph(r)
	p.fail(err)
	p.glyphs[w][r] = ok
	return ok
}

// advance is the width of a character at a size of 1. One the font does not have is measured, and later written, as the replacement
// character, so it is seen and never lost in silence.
func (p *page) advance(w weight, r rune) float64 {
	if a, ok := p.advances[w][r]; ok {
		return a
	}
	drawn := r
	if !p.hasGlyph(w, r) {
		drawn = p.missing
	}
	if p.err != nil {
		return 0
	}
	p.setFont(w, measureSize)
	points, err := p.pdf.MeasureTextWidth(string(drawn))
	p.fail(err)
	a := points / measureSize
	p.advances[w][r] = a
	return a
}

func (p *page) width(s style, text string) float64 {
	total := 0.0
	for _, r := range text {
		total += p.advance(s.weight, r)
	}
	return total * s.size
}

// lines splits a text of the user, or one of the document, in lines of a column. An empty text has none.
func (p *page) lines(s style, width float64, text string) []line {
	text = cleanText(text)
	if text == "" {
		return nil
	}
	var out []line
	for _, l := range wrap(text, width, func(t string) float64 { return p.width(s, t) }) {
		out = append(out, line{l, s})
		if p.err != nil {
			return nil
		}
	}
	return out
}

// fitted is a text of the document in a single line: an amount is never broken in two, so the letter gets smaller if it does not fit.
func (p *page) fitted(s style, width float64, text string) []line {
	if w := p.width(s, text); w > width {
		s.size *= width / w * 0.995
	}
	return []line{{text, s}}
}

// text writes a line with its top at y.
func (p *page) text(x, y float64, l line) {
	if p.err != nil || l.text == "" {
		return
	}
	text := p.drawable(l)
	p.setFont(l.style.weight, l.style.size)
	if p.err != nil {
		return
	}
	if l.style.muted {
		p.pdf.SetTextColor(95, 95, 95)
	} else {
		p.pdf.SetTextColor(20, 20, 20)
	}
	p.pdf.SetXY(x, y+l.style.size*ascentFactor)
	p.fail(p.pdf.Text(text))
}

// drawable is the line with the replacement character where the font has no drawing.
func (p *page) drawable(l line) string {
	out := []rune(l.text)
	for i, r := range out {
		if !p.hasGlyph(l.style.weight, r) {
			out[i] = p.missing
		}
	}
	return string(out)
}

// row writes some columns side by side from the same top, line by line, so a row longer than what is left of the page continues in the
// next one with no line cut, lost or over another.
func (p *page) row(columns ...column) {
	total := 0
	for _, c := range columns {
		total = max(total, len(c.lines))
	}
	for i := 0; i < total && p.err == nil; i++ {
		height := 0.0
		for _, c := range columns {
			if i < len(c.lines) {
				height = max(height, c.lines[i].style.height())
			}
		}
		p.need(height)
		for _, c := range columns {
			if i >= len(c.lines) {
				continue
			}
			x := c.x
			if c.align == right {
				x += c.width - p.width(c.lines[i].style, c.lines[i].text)
			}
			p.text(x, p.y, c.lines[i])
		}
		p.y += height
	}
}

// height is how tall a row is.
func height(columns ...column) float64 {
	total := 0.0
	for i := 0; ; i++ {
		h := 0.0
		for _, c := range columns {
			if i < len(c.lines) {
				h = max(h, c.lines[i].style.height())
			}
		}
		if h == 0 {
			return total
		}
		total += h
	}
}

// rule writes a thin horizontal line across the content.
func (p *page) rule(gray uint8) {
	if p.err != nil {
		return
	}
	p.pdf.SetStrokeColor(gray, gray, gray)
	p.pdf.SetLineWidth(0.6)
	p.pdf.Line(marginX, p.y, marginX+contentWidth, p.y)
}

// finish writes the draft band and the footer of every page, now that it is known how many there are, and gives the bytes.
func (p *page) finish(number string, draft bool) (quote.RenderedPDF, error) {
	for i := 1; i <= p.count && p.err == nil; i++ {
		p.fail(p.pdf.SetPage(i))
		if draft {
			p.pdf.SetFillColor(236, 236, 236)
			p.pdf.RectFromUpperLeftWithStyle(marginX, 24, contentWidth, 17, "F")
			band := line{"BORRADOR · Vista previa, todavía no se envió", style{bold, 9, false}}
			p.text(marginX+(contentWidth-p.width(band.style, band.text))/2, 26.2, band)
		}
		foot := style{regular, 8, true}
		p.text(marginX, pageHeight-36, line{number, foot})
		of := fmt.Sprintf("Página %d de %d", i, p.count)
		p.text(marginX+contentWidth-p.width(foot, of), pageHeight-36, line{of, foot})
	}
	if p.err != nil {
		return quote.RenderedPDF{}, p.err
	}
	p.pdf.SetInfo(gopdf.PdfInfo{Title: number})
	data, err := p.pdf.GetBytesPdfReturnErr()
	if err != nil {
		return quote.RenderedPDF{}, fmt.Errorf("pdf: write: %w", err)
	}
	return quote.RenderedPDF{Data: data, Pages: p.count}, nil
}
