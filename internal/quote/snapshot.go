package quote

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/google/uuid"
)

// snapshotVersion is the version of the form of the snapshots. A change of the form needs another one: the snapshots already saved are
// never written again (005/data-model §3.5).
const snapshotVersion = 1

// documentSnapshot is what an emission keeps of what its PDF says, as a closed form: who, to whom, for what, the content, the amounts and
// the dates. It has no image, no key of an object, no balance, cost or margin. It is never answered by an endpoint.
type documentSnapshot struct {
	Company      companySnapshot   `json:"company"`
	Customer     customerSnapshot  `json:"customer"`
	Project      projectSnapshot   `json:"project"`
	Quote        quoteSnapshot     `json:"quote"`
	Items        []itemSnapshot    `json:"items"`
	Totals       totalsSnapshot    `json:"totals"`
	PaymentTerms []paymentTermJSON `json:"payment_terms"`
}

type contactSnapshot struct {
	Name    string  `json:"name"`
	TaxID   *string `json:"tax_id"`
	Address *string `json:"address"`
	Phone   *string `json:"phone"`
	Email   *string `json:"email"`
}

type companySnapshot struct {
	contactSnapshot
	LogoIncluded bool `json:"logo_included"`
}

type customerSnapshot struct {
	ID uuid.UUID `json:"id"`
	contactSnapshot
}

type projectSnapshot struct {
	ID     uuid.UUID `json:"id"`
	Number string    `json:"number"`
	Name   string    `json:"name"`
}

type quoteSnapshot struct {
	ID           uuid.UUID `json:"id"`
	Number       string    `json:"number"`
	Title        string    `json:"title"`
	CreatedAt    time.Time `json:"created_at"`
	IssuedOn     string    `json:"issued_on"`
	ValidUntil   string    `json:"valid_until"`
	Currency     string    `json:"currency"`
	Terms        *string   `json:"terms"`
	Observations *string   `json:"observations"`
}

type itemSnapshot struct {
	Description string    `json:"description"`
	Unit        Unit      `json:"unit"`
	UnitLabel   *string   `json:"unit_label"`
	Quantity    string    `json:"quantity"`
	WidthM      *string   `json:"width_m"`
	HeightM     *string   `json:"height_m"`
	LengthM     *string   `json:"length_m"`
	UnitPrice   moneyJSON `json:"unit_price"`
	Subtotal    moneyJSON `json:"subtotal"`
}

type totalsSnapshot struct {
	totalsJSON
	DiscountRule *discountJSON `json:"discount_rule"`
	VATRule      vatJSON       `json:"vat_rule"`
}

func contactSnapshotOf(c references.DocumentContact) contactSnapshot { return contactSnapshot(c) }

func snapshotOf(s DocumentSnapshot) documentSnapshot {
	out := documentSnapshot{
		Company:  companySnapshot{contactSnapshot: contactSnapshotOf(s.Company), LogoIncluded: s.Logo != nil},
		Customer: customerSnapshot{ID: s.CustomerID, contactSnapshot: contactSnapshotOf(s.Customer)},
		Project:  projectSnapshot(s.Project),
		Quote: quoteSnapshot{ID: s.QuoteID, Number: s.Number, Title: s.Title, CreatedAt: s.CreatedAt.UTC(), IssuedOn: s.IssuedOn.Format(dateLayout),
			ValidUntil: s.ValidUntil.Format(dateLayout), Currency: s.Currency, Terms: s.Terms, Observations: s.Observations},
		Items:        make([]itemSnapshot, len(s.Items)),
		Totals:       totalsSnapshot{totalsJSON: totalsJSONOf(s.Totals), DiscountRule: discountJSONOf(s.Discount), VATRule: vatJSON(s.VAT)},
		PaymentTerms: paymentTermsJSONOf(s.PaymentTerms),
	}
	for i, it := range s.Items {
		out.Items[i] = itemSnapshot{Description: it.Description, Unit: it.Unit, UnitLabel: it.UnitLabel, Quantity: it.Quantity.String(),
			WidthM: decimalText(it.Width), HeightM: decimalText(it.Height), LengthM: decimalText(it.Length), UnitPrice: moneyJSONOf(it.UnitPrice),
			Subtotal: moneyJSONOf(it.Subtotal)}
	}
	return out
}

func encodeSnapshot(s DocumentSnapshot) ([]byte, error) {
	data, err := json.Marshal(snapshotOf(s))
	if err != nil {
		return nil, fmt.Errorf("quote: encode snapshot: %w", err)
	}
	return data, nil
}

// decodeSnapshot reads a snapshot back. One of another version, or with a member this form does not have, is an error: history is never
// read as something it is not.
func decodeSnapshot(version int, data []byte) (documentSnapshot, error) {
	if version != snapshotVersion {
		return documentSnapshot{}, fmt.Errorf("quote: snapshot of version %d", version)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var out documentSnapshot
	if err := dec.Decode(&out); err != nil {
		return documentSnapshot{}, errors.New("quote: the snapshot of a document cannot be read") // the cause could quote it
	}
	return out, nil
}
