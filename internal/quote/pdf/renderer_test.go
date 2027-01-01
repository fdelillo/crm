package pdf

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/google/uuid"
)

func checkLayout(t *testing.T, pages []textPage) {
	t.Helper()
	for i, problem := range layoutProblems(pages) {
		if i == 10 {
			t.Fatal("and more")
		}
		t.Error(problem)
	}
}

func wantTexts(t *testing.T, text string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("the document does not say %q", w)
		}
	}
}

// T-005-B401 (005/US-3.1, FR-005, INV-4): five items of every unit with the company, the customer, the project, the dates, the
// measures, the totals of the calculator and the terms, all of it readable as text.
func TestRenderWritesTheWholeDocument(t *testing.T) {
	s := fixture()
	s.Logo = pngLogo(t, testLogo(600, 200))
	out := render(t, s)
	pages := readPDF(t, out.Data)
	if out.Pages != 1 || len(pages) != 1 {
		t.Fatalf("pages = %d, read %d", out.Pages, len(pages))
	}
	checkLayout(t, pages)
	text := wholeText(pages)
	wantTexts(t, text, "Aberturas Ñandú S. R. L.", "CUIT 30-12345678-1", "Av. Siempreviva 742, Córdoba", "0351 555-0100", "ventas@example.test",
		"Presupuesto", "PR-0042", "Fecha: 01/01/2027", "Válido hasta el 16/01/2027 inclusive",
		"Cliente", "María Agüero", "DNI 12.345.678", "Pasaje Público 15, Río Tercero", "351 555-0199", "maria@example.test",
		"Obra", "Casa de la calle Güemes", "P-0007", "Aberturas de la planta alta",
		"Ventana corrediza de aluminio línea Módena con", "según plano del ñandubay", "Ancho 1,5 m × alto 2 m. Superficie total: 6 m²", "por m²",
		"Largo 3,5 m. Longitud total: 3,5 m", "por metro lineal", "12,5 h", "3 juegos", "ARS 1.113.000,00", "ARS 315.001,75",
		"Subtotal ARS 1.698.001,75", "Descuento (10 %) − ARS 169.800,18", "Neto ARS 1.528.201,57", "IVA 21 % ARS 320.922,33", "Total ARS 1.849.123,90",
		"50 % · Seña · al aprobar", "25,5 % · el 10/02/2027", "24,5 % · Saldo · a 30 días de la entrega",
		"Los precios no incluyen la obra húmeda. El plazo corre desde la aprobación.", "Color: blanco.", "Página 1 de 1")
}

// T-005-B401 (005/US-3.1): a datum the company or the customer does not have leaves no empty label behind, and a document with no logo,
// texts nor payment terms has none of their headings.
func TestRenderWithOnlyTheRequiredData(t *testing.T) {
	s := fixture()
	s.Company, s.Customer = references.DocumentContact{Name: "Taller"}, references.DocumentContact{Name: "Ana"}
	s.Terms, s.Observations, s.PaymentTerms, s.Discount, s.VAT = nil, nil, nil, nil, quote.VAT{Kind: "none"}
	pages := readPDF(t, render(t, s).Data)
	checkLayout(t, pages)
	text := wholeText(pages)
	wantTexts(t, text, "Taller", "Ana")
	for _, unwanted := range []string{"CUIT", "DNI", "Condiciones", "Observaciones", "@"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("the document says %q", unwanted)
		}
	}
}

// T-005-B401 (005/US-2, P-3): with no VAT only the total, or the subtotal, the discount and the total when there is a discount, never a net
// nor a VAT; with a rate, 0 % included, the breakdown of the calculator.
func TestRenderTotals(t *testing.T) {
	rate := func(bp int) quote.VAT { return quote.VAT{Kind: "rate", BasisPoints: &bp} }
	totals := func(subtotal, discount, net, vat, total int64) quote.Totals {
		return quote.Totals{Subtotal: money(subtotal), Discount: money(discount), Net: money(net), VAT: money(vat), Total: money(total)}
	}
	half, percent, amount := quote.Discount{Kind: "percent", BasisPoints: ptr(5000)}, quote.Discount{Kind: "percent", BasisPoints: ptr(1)}, quote.Discount{Kind: "amount", Amount: ptr(money(50000))}
	for name, c := range map[string]struct {
		vat      quote.VAT
		discount *quote.Discount
		totals   quote.Totals
		want     string
	}{
		"no VAT": {quote.VAT{Kind: "none"}, nil, totals(100000, 0, 100000, 0, 100000), "Total ARS 1.000,00"},
		"no VAT and percent": {quote.VAT{Kind: "none"}, &half, totals(100001, 50001, 50000, 0, 50000),
			"Subtotal ARS 1.000,01 Descuento (50 %) − ARS 500,01 Total ARS 500,00"},
		"no VAT and amount": {quote.VAT{Kind: "none"}, &amount, totals(100000, 50000, 50000, 0, 50000),
			"Subtotal ARS 1.000,00 Descuento − ARS 500,00 Total ARS 500,00"},
		"0 %":    {rate(0), nil, totals(100000, 0, 100000, 0, 100000), "Neto ARS 1.000,00 IVA 0 % ARS 0,00 Total ARS 1.000,00"},
		"10.5 %": {rate(1050), nil, totals(100001, 0, 100001, 10500, 110501), "Neto ARS 1.000,01 IVA 10,5 % ARS 105,00 Total ARS 1.105,01"},
		"21 % and percent": {rate(2100), &percent, totals(100000, 10, 99990, 20998, 120988),
			"Subtotal ARS 1.000,00 Descuento (0,01 %) − ARS 0,10 Neto ARS 999,90 IVA 21 % ARS 209,98 Total ARS 1.209,88"},
		"21 % and amount": {rate(2100), &amount, totals(100000, 50000, 50000, 10500, 60500),
			"Subtotal ARS 1.000,00 Descuento − ARS 500,00 Neto ARS 500,00 IVA 21 % ARS 105,00 Total ARS 605,00"},
	} {
		t.Run(name, func(t *testing.T) {
			s := fixture()
			s.Items, s.PaymentTerms, s.Terms, s.Observations = s.Items[4:], nil, nil, nil
			s.VAT, s.Discount, s.Totals = c.vat, c.discount, c.totals
			pages := readPDF(t, render(t, s).Data)
			checkLayout(t, pages)
			// After the unit of the only item there are the totals and then the footer.
			_, after, _ := strings.Cut(wholeText(pages), "por unidad ")
			if got, _, _ := strings.Cut(after, " BORRADOR"); got != c.want {
				t.Errorf("totals = %q, want %q", got, c.want)
			}
		})
	}
}

// T-005-B401 (005/FR-017, INV-4): the document names a currency in each amount, and the draft band only in a draft.
func TestRenderCurrencyAndDraftMark(t *testing.T) {
	s := fixture()
	usd := func(m *quote.Money) { m.Currency = "USD" }
	s.Currency = "USD"
	for i := range s.Items {
		usd(&s.Items[i].UnitPrice)
		usd(&s.Items[i].Subtotal)
	}
	for _, m := range []*quote.Money{&s.Totals.Subtotal, &s.Totals.Discount, &s.Totals.Net, &s.Totals.VAT, &s.Totals.Total} {
		usd(m)
	}
	text := wholeText(readPDF(t, render(t, s).Data))
	wantTexts(t, text, "Total USD 1.849.123,90", "BORRADOR")
	if strings.Contains(text, "ARS") {
		t.Error("a document in USD says ARS")
	}
	s.Draft = false
	if text := wholeText(readPDF(t, render(t, s).Data)); strings.Contains(text, "BORRADOR") || strings.Contains(text, "Vista previa") {
		t.Error("an issued document is marked as a draft")
	}
}

// numbered are words that say their place, so a lost, repeated or moved one is seen.
func numbered(prefix string, n int) string {
	words := make([]string, n)
	for i := range words {
		words[i] = fmt.Sprintf("%s%d", prefix, i)
	}
	return strings.Join(words, " ")
}

// T-005-B401 (005/P-3, INV-4): fifty items and the longest texts, over several pages: every word is there, in its order, inside the
// margins and over nothing else; the header of the items is repeated, every page has its mark and number, and the totals stay together.
func TestRenderLongDocumentLosesNothing(t *testing.T) {
	s := fixture()
	s.Items = nil
	var descriptions []string
	for i := range 50 {
		d := fmt.Sprintf("Ítem%d ", i+1) + numbered("ñ"+fmt.Sprint(i+1)+"_", 55)
		descriptions = append(descriptions, d)
		s.Items = append(s.Items, quote.Item{ID: uuid.New(), Position: i + 1, Description: d, Unit: quote.UnitOther, UnitLabel: ptr("pieza de 20 letras.."),
			Quantity: 100000000, UnitPrice: money(1<<53 - 1), Subtotal: money(1<<53 - 1)})
	}
	s.Title = numbered("título", 12)
	terms, observations := numbered("condición", 150), numbered("observación", 140)+"\n\nFin: "+strings.Repeat("sinespacios", 40)
	s.Terms, s.Observations = &terms, &observations
	s.PaymentTerms = nil
	for i := range 60 {
		s.PaymentTerms = append(s.PaymentTerms, quote.PaymentTerm{Description: ptr(numbered(fmt.Sprintf("cuota%d_", i), 10)), BasisPoints: 166,
			DueKind: quote.DueApprovalOffset, OffsetDays: ptr(3650)})
	}
	s.Totals = quote.Totals{Subtotal: money(1<<53 - 1), Discount: money(1<<53 - 1), Net: money(1<<53 - 1), VAT: money(1<<53 - 1), Total: money(1<<53 - 1)}
	out := render(t, s)
	pages := readPDF(t, out.Data)
	if out.Pages != len(pages) || out.Pages < 5 {
		t.Fatalf("pages = %d, read %d", out.Pages, len(pages))
	}
	checkLayout(t, pages)

	// The description column alone, so the amounts beside it do not cut the sentences; a long word is split, so it is looked for with
	// no spaces.
	var left, all strings.Builder
	headers, totals := 0, 0
	for i, p := range pages {
		if !strings.Contains(p.text(), "BORRADOR") || !strings.Contains(p.text(), fmt.Sprintf("Página %d de %d", i+1, len(pages))) {
			t.Errorf("page %d has no mark or no number", i+1)
		}
		for _, r := range p.runs {
			if r.x < marginX+1 && r.y < contentBottom {
				left.WriteString(r.text + " ")
				all.WriteString(r.text)
			}
			if r.text == "Descripción" {
				headers++
			}
		}
		if strings.Contains(p.text(), "Neto") && strings.Contains(p.text(), "IVA 21") && strings.Contains(p.text(), "\nTotal\n") {
			totals++
		}
	}
	text := strings.Join(strings.Fields(strings.ReplaceAll(left.String(), "Descripción ", "")), " ")
	wantTexts(t, text, descriptions...)
	wantTexts(t, text, s.Title, terms, numbered("observación", 140))
	wantTexts(t, all.String(), strings.Repeat("sinespacios", 40))
	for i := range 60 {
		wantTexts(t, strings.ReplaceAll(text, "\u00a0", " "), "1,66 % · "+numbered(fmt.Sprintf("cuota%d_", i), 10)+" · a 3.650 días de la aprobación")
	}
	if headers < 3 || totals != 1 {
		t.Errorf("item headers = %d, pages with the whole totals = %d", headers, totals)
	}
	if got := strings.Count(strings.ReplaceAll(wholeText(pages), " ", ""), "ARS90.071.992.547.409,91"); got != 50*2+5 {
		t.Errorf("amounts = %d, want %d", got, 50*2+5)
	}
}

// T-005-B401 (005/P-3): 99 and 100 pages are a document; 101 is refused whole. The pages come from the texts, not from the items.
func TestRenderPageLimit(t *testing.T) {
	withPages := func(lines int) quote.DocumentSnapshot {
		s := fixture()
		s.Items[0].Description = strings.Repeat("a\n", lines) + "fin"
		return s
	}
	// The lines that fill 99 pages are found once; each page of the table holds the same number of them.
	pagesOf := func(lines int) int {
		out, err := New().Render(context.Background(), withPages(lines))
		if errors.Is(err, quote.ErrDocumentTooLarge) {
			return quote.MaxDocumentPages + 1
		}
		if err != nil {
			t.Fatal(err)
		}
		return out.Pages
	}
	perPage := 0
	for n := 100; perPage == 0; n++ {
		if pagesOf(n) > pagesOf(100) {
			first := n
			for m := n + 1; perPage == 0; m++ {
				if pagesOf(m) > pagesOf(first) {
					perPage = m - first
				}
			}
		}
	}
	lines := 100
	for pagesOf(lines) < 99 {
		lines += perPage * max(1, 99-pagesOf(lines))
	}
	for i, want := range []int{99, 100} {
		out := render(t, withPages(lines+i*perPage))
		if out.Pages != want || len(readPDF(t, out.Data)) != want {
			t.Fatalf("pages = %d, want %d", out.Pages, want)
		}
	}
	if out, err := New().Render(context.Background(), withPages(lines+2*perPage)); !errors.Is(err, quote.ErrDocumentTooLarge) || out.Data != nil {
		t.Fatalf("101 pages: %d bytes, %v", len(out.Data), err)
	}
}

// T-005-B401 (005/plan §10, 002/S-8): the texts are data. Marks, links and PDF operators are written as they are, no link or action is
// made, and what the font cannot draw is seen as a replacement and never lost in silence.
func TestRenderTreatsTextsAsData(t *testing.T) {
	s := fixture()
	hostile := `<img src="http://example.test/x.png"> <script>alert(1)</script> ) Tj ET endstream endobj %PDF \n (x) https://example.test/?a=1&b=2`
	s.Terms = &hostile
	s.Title = "Cafe\u0301 n\u0303andu\u0301\u200b\u00ad 漢 🙂\tfin\x00\x07"
	out := render(t, s)
	pages := readPDF(t, out.Data)
	checkLayout(t, pages)
	wantTexts(t, wholeText(pages), hostile, "Café ñandú \ufffd \ufffd fin")
	for _, forbidden := range []string{"/Annot", "/URI", "/JavaScript", "/Launch", "/OpenAction", "/EmbeddedFile"} {
		if bytes.Contains(out.Data, []byte(forbidden)) {
			t.Errorf("the document has %s", forbidden)
		}
	}
}

// T-005-B401 (005/US-3.1): every kind of image a company can have as its logo is drawn with its proportions and inside its box.
func TestRenderLogos(t *testing.T) {
	paletted := image.NewPaletted(image.Rect(0, 0, 300, 100), color.Palette{color.Transparent, color.NRGBA{G: 120, A: 255}})
	for i := range paletted.Pix {
		paletted.Pix[i] = uint8(i / 150 % 2)
	}
	deep := image.NewNRGBA64(image.Rect(0, 0, 40, 400))
	for i := range deep.Pix {
		deep.Pix[i] = uint8(i)
	}
	gray := image.NewGray(image.Rect(0, 0, 2000, 2000))
	for name, c := range map[string]struct {
		logo          *references.DocumentLogo
		width, height float64
	}{
		"png with transparency": {pngLogo(t, testLogo(600, 200)), 150, 50},
		"png with palette":      {pngLogo(t, paletted), 150, 50},
		"png of 16 bits":        {pngLogo(t, deep), 5.6, 56},
		"small png":             {pngLogo(t, testLogo(30, 10)), 30, 10},
		"jpeg in color":         {jpegLogo(t, testLogo(1000, 2000)), 28, 56},
		"jpeg in gray":          {jpegLogo(t, gray), 56, 56},
	} {
		t.Run(name, func(t *testing.T) {
			s := fixture()
			s.Logo = c.logo
			out := render(t, s)
			if got := bytes.Count(out.Data, []byte("/Subtype /Image")); got != 1 {
				t.Fatalf("images = %d", got)
			}
			if bytes.Contains(out.Data, []byte("/SMask")) {
				t.Error("the logo keeps its transparency")
			}
			var drawn []string
			for _, obj := range parseObjects(t, out.Data) {
				if m := imageEntry.FindStringSubmatch(string(obj.stream)); m != nil {
					drawn = m[1:]
				}
			}
			if drawn == nil {
				t.Fatal("the logo is not drawn on any page")
			}
			var w, h, x float64
			for i, v := range []*float64{&w, &h, &x} {
				*v, _ = strconv.ParseFloat(drawn[i], 64)
			}
			if w < c.width-0.1 || w > c.width+0.1 || h < c.height-0.1 || h > c.height+0.1 || x != marginX {
				t.Errorf("logo drawn %.2f × %.2f at %.2f, want %.2f × %.2f", w, h, x, c.width, c.height)
			}
			checkLayout(t, readPDF(t, out.Data))
		})
	}
}

// T-005-B402 (ADR-011 note of 2027-01-01, 001/R-24): a logo saved before its upload counted the scans may have thousands of them, which
// would keep a processor busy for many seconds in each preview. It is an unreadable logo, known before its pixels are decoded; an
// ordinary progressive one is drawn.
func TestRenderRefusesALogoWithTooManyScans(t *testing.T) {
	jpeg := func(data []byte) *references.DocumentLogo {
		return &references.DocumentLogo{ContentType: "image/jpeg", Data: data}
	}
	for name, data := range map[string][]byte{"ordinary progressive": filefixture.ProgressiveJPEG(), "100 scans": filefixture.JPEGWithScans(64, 64, 100)} {
		s := fixture()
		s.Logo = jpeg(data)
		if out := render(t, s); bytes.Count(out.Data, []byte("/Subtype /Image")) != 1 {
			t.Errorf("%s: the logo is not in the document", name)
		}
	}
	s := fixture()
	s.Logo = jpeg(filefixture.JPEGWithScans(2000, 2000, 101))
	if out, err := New().Render(context.Background(), s); !errors.Is(err, quote.ErrUnreadableLogo) || out.Data != nil {
		t.Errorf("101 scans: %d bytes, %v", len(out.Data), err)
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	_, err := prepareLogo(*s.Logo)
	runtime.ReadMemStats(&after)
	if used := after.TotalAlloc - before.TotalAlloc; !errors.Is(err, quote.ErrUnreadableLogo) || used > 1<<20 {
		t.Errorf("101 scans: %d bytes used, %v; its pixels must not be decoded", used, err)
	}
}

// T-005-B401 (005/plan §4.3): a logo that exists and cannot be drawn is an error. The document is never made without it in silence.
func TestRenderRefusesAnUnreadableLogo(t *testing.T) {
	whole := pngLogo(t, testLogo(60, 20)).Data
	var wide bytes.Buffer
	if err := png.Encode(&wide, image.NewGray(image.Rect(0, 0, 4001, 1000))); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"cut": whole[:len(whole)/2], "not an image": []byte("hola"), "empty": nil, "too many pixels": wide.Bytes()} {
		s := fixture()
		s.Logo = &references.DocumentLogo{ContentType: "image/png", Data: data}
		if out, err := New().Render(context.Background(), s); !errors.Is(err, quote.ErrUnreadableLogo) || out.Data != nil {
			t.Errorf("%s: %d bytes, %v", name, len(out.Data), err)
		}
	}
}

// A client that left stops the render, and it is told apart from a document that cannot be made.
func TestRenderStopsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := New().Render(ctx, fixture()); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
}

// T-005-B401 (005/INV-5): the same snapshot is the same bytes, also when several are rendered at once.
func TestRenderIsRepeatableAndConcurrent(t *testing.T) {
	s := fixture()
	s.Logo = pngLogo(t, testLogo(600, 200))
	want := render(t, s)
	renderer := New()
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			got, err := renderer.Render(context.Background(), s)
			if err != nil || got.Pages != want.Pages || !bytes.Equal(got.Data, want.Data) {
				t.Errorf("another render: %d bytes, %v", len(got.Data), err)
			}
		})
	}
	wg.Wait()
}

// BenchmarkRenderHeavyDocument is the render part of SC-002 (005/spec): 50 items whose texts fill the body of a request, a logo of the
// largest size and 5 at once. The publication, which adds the storage and the transaction, is measured with its phase.
func BenchmarkRenderHeavyDocument(b *testing.B) {
	s := fixture()
	s.Items = nil
	for i := range 50 {
		s.Items = append(s.Items, quote.Item{Position: i + 1, Description: strings.Repeat("Ventana corrediza ñandú ", 20), Unit: quote.UnitUnit, Quantity: 100,
			UnitPrice: money(123456), Subtotal: money(123456)})
	}
	noisy := image.NewNRGBA(image.Rect(0, 0, 2000, 2000))
	seed := uint32(1)
	for i := range noisy.Pix {
		seed = seed*1664525 + 1013904223
		noisy.Pix[i] = uint8(seed>>24) & 0x10
	}
	s.Logo = pngLogo(b, noisy)
	b.Logf("logo of %d bytes", len(s.Logo.Data))
	b.SetParallelism(5)
	b.ResetTimer()
	started := time.Now()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if _, err := New().Render(context.Background(), s); err != nil {
				b.Error(err)
			}
		}
	})
	b.ReportMetric(float64(time.Since(started).Milliseconds())/float64(b.N), "ms/render-wall")
}
