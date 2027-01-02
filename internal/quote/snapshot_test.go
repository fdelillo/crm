package quote

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
)

// T-005-B501 (005/data-model §3.5, INV-5): the snapshot of a document is a closed form with a version: it says what the PDF says, with its
// measures as exact texts, and nothing of the logo but whether it was there. What was written is read back whole, and a member nobody
// declared, or another version, is refused instead of being ignored.
func TestDocumentSnapshotIsAClosedForm(t *testing.T) {
	text := func(s string) *string { return &s }
	width, rate := Decimal(150), 2100
	day := time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)
	s := DocumentSnapshot{Labels: settings.Labels{}, Company: references.DocumentContact{Name: "Aberturas Ñandú", TaxID: text("30123456781")},
		Logo: &references.DocumentLogo{ContentType: "image/png", Data: []byte("LOGO BYTES")}, Customer: references.DocumentContact{Name: "María", Phone: text("11 4567-8901")},
		CustomerID: uuid.New(), Project: DocumentProject{ID: uuid.New(), Number: "P-0001", Name: "Casa"}, QuoteID: uuid.New(), Number: "PR-0001", Title: "Propuesta",
		CreatedAt: day.Add(time.Hour), Currency: "ARS", IssuedOn: day, ValidUntil: day.AddDate(0, 0, 15), Terms: text("Seña del 50 %"),
		Discount: &Discount{Kind: "amount", Amount: &Money{500, "ARS"}}, VAT: VAT{Kind: "rate", BasisPoints: &rate},
		Items:        []Item{{ID: uuid.New(), Position: 1, Description: "Portón", Unit: UnitUnit, Quantity: 100, Width: &width, UnitPrice: Money{1000, "ARS"}, Subtotal: Money{1000, "ARS"}}},
		PaymentTerms: []PaymentTerm{{BasisPoints: 10000, DueKind: "approval_offset", OffsetDays: new(int)}},
		Totals:       Totals{Subtotal: Money{1000, "ARS"}, Discount: Money{500, "ARS"}, Net: Money{500, "ARS"}, VAT: Money{105, "ARS"}, Total: Money{605, "ARS"}}}
	data, err := encodeSnapshot(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"logo_included":true`, `"quantity":"1"`, `"width_m":"1.5"`, `"issued_on":"2027-01-02"`, `"valid_until":"2027-01-17"`,
		`"created_at":"2027-01-02T01:00:00Z"`, `"total":{"amount_cents":605,"currency":"ARS"}`, `"address":null`, `"offset_days":0`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("snapshot without %s:\n%s", want, data)
		}
	}
	if strings.Contains(string(data), "LOGO") {
		t.Error("the snapshot carries the image of the logo")
	}
	read, err := decodeSnapshot(snapshotVersion, data)
	if err != nil {
		t.Fatal(err)
	}
	if want := snapshotOf(s); !reflect.DeepEqual(read, want) {
		t.Errorf("read back = %+v, want %+v", read, want)
	}
	if _, err := decodeSnapshot(snapshotVersion, []byte(strings.Replace(string(data), `{"company":`, `{"balance":1,"company":`, 1))); err == nil {
		t.Error("a member that nobody declared was accepted")
	}
	if _, err := decodeSnapshot(snapshotVersion+1, data); err == nil {
		t.Error("another version was read as this one")
	}
}
