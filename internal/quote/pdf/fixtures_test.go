package pdf

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
)

func ptr[T any](v T) *T { return &v }

func money(cents int64) quote.Money { return quote.Money{AmountCents: cents, Currency: "ARS"} }

// fixture is the document of the independent test of the phase: five items of every unit, accents, measures, a discount and VAT, with
// fictitious data. Its amounts are those of the calculator of quotes for that content.
func fixture() quote.DocumentSnapshot {
	item := func(n int, description string, unit quote.Unit, quantity quote.Decimal, price, subtotal int64) quote.Item {
		return quote.Item{ID: uuid.New(), Position: n, Description: description, Unit: unit, Quantity: quantity, UnitPrice: money(price), Subtotal: money(subtotal)}
	}
	window := item(1, "Ventana corrediza de aluminio línea Módena con DVH y cortinilla, según plano del ñandubay", quote.UnitSquareMeter, 200, 18550000, 111300000)
	window.Width, window.Height = ptr(quote.Decimal(150)), ptr(quote.Decimal(200))
	rail := item(2, "Baranda de acero inoxidable", quote.UnitLinearMeter, 100, 9000050, 31500175)
	rail.Length = ptr(quote.Decimal(350))
	kit := item(4, "Herrajes", quote.UnitOther, 300, 1250000, 3750000)
	kit.UnitLabel = ptr("juegos")
	return quote.DocumentSnapshot{
		Draft: true,
		Labels: settings.Labels{Project: settings.EntityLabel{Singular: "Obra"}, Customer: settings.EntityLabel{Singular: "Cliente"},
			Quote: settings.EntityLabel{Singular: "Presupuesto"}},
		Company: references.DocumentContact{Name: "Aberturas Ñandú S. R. L.", TaxID: ptr("30123456781"), Address: ptr("Av. Siempreviva 742, Córdoba"),
			Phone: ptr("0351 555-0100"), Email: ptr("ventas@example.test")},
		Customer: references.DocumentContact{Name: "María Agüero", TaxID: ptr("12345678"), Address: ptr("Pasaje Público 15, Río Tercero"),
			Phone: ptr("351 555-0199"), Email: ptr("maria@example.test")},
		Project: quote.DocumentProject{ID: uuid.New(), Number: "P-0007", Name: "Casa de la calle Güemes"},
		Number:  "PR-0042", Title: "Aberturas de la planta alta", Currency: "ARS",
		IssuedOn: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), ValidUntil: time.Date(2027, 1, 16, 0, 0, 0, 0, time.UTC),
		Terms: ptr("Los precios no incluyen la obra húmeda.\nEl plazo corre desde la aprobación."), Observations: ptr("Color: blanco."),
		Discount: &quote.Discount{Kind: "percent", BasisPoints: ptr(1000)}, VAT: quote.VAT{Kind: "rate", BasisPoints: ptr(2100)},
		Items: []quote.Item{window, rail, item(3, "Colocación", quote.UnitHour, 1250, 1500000, 18750000), kit,
			item(5, "Flete", quote.UnitUnit, 100, 4500000, 4500000)},
		PaymentTerms: []quote.PaymentTerm{
			{Description: ptr("Seña"), BasisPoints: 5000, DueKind: quote.DueApprovalOffset, OffsetDays: ptr(0)},
			{BasisPoints: 2550, DueKind: quote.DueFixedDate, DueDate: ptr("2027-02-10")},
			{Description: ptr("Saldo"), BasisPoints: 2450, DueKind: quote.DueDeliveryOffset, OffsetDays: ptr(30)},
		},
		Totals: quote.Totals{Subtotal: money(169800175), Discount: money(16980018), Net: money(152820157), VAT: money(32092233), Total: money(184912390)},
	}
}

// render renders a snapshot that has to be accepted. With QUOTE_PDF_DIR set it also saves the file there, to look at it.
func render(t *testing.T, s quote.DocumentSnapshot) quote.RenderedPDF {
	t.Helper()
	out, err := New().Render(context.Background(), s)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if dir := os.Getenv("QUOTE_PDF_DIR"); dir != "" {
		name := strings.NewReplacer("/", "_", " ", "_").Replace(t.Name()) + ".pdf"
		if err := os.WriteFile(filepath.Join(dir, name), out.Data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func testLogo(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			switch {
			case x < w/3:
				img.SetNRGBA(x, y, color.NRGBA{R: 200, G: 30, B: 30, A: 255})
			case x < 2*w/3:
				img.SetNRGBA(x, y, color.NRGBA{}) // transparent: the page shows
			default:
				img.SetNRGBA(x, y, color.NRGBA{B: 180, A: 128})
			}
		}
	}
	return img
}

func pngLogo(t testing.TB, img image.Image) *references.DocumentLogo {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return &references.DocumentLogo{ContentType: "image/png", Data: buf.Bytes()}
}

func jpegLogo(t testing.TB, img image.Image) *references.DocumentLogo {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return &references.DocumentLogo{ContentType: "image/jpeg", Data: buf.Bytes()}
}
