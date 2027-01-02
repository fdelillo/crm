package references

import "time"

// DocumentContact is the identity and the contact a commercial document shows of a company or of its customer, and nothing else: no
// role, note, reference pay nor balance. An absent datum is nil (005/data-model §3.5).
type DocumentContact struct {
	Name    string
	TaxID   *string // digits only
	Address *string
	Phone   *string
	Email   *string
}

// DocumentLogo is the content of the logo of a company, already read. The key of its object never leaves the module that owns it.
type DocumentLogo struct {
	ContentType string // image/png | image/jpeg
	Data        []byte
}

// DocumentBranding is what a document takes from its company, read at one moment: a nil Logo means that the company has none, never
// that it could not be read (005/plan §4.3).
type DocumentBranding struct {
	Company  DocumentContact
	Logo     *DocumentLogo
	Location *time.Location
}

// CustomerState is a customer locked for an emission: whether it can still be given work, never a refusal, so the caller can recognize a
// command that already happened before it asks for an active customer (005/plan §4.3).
type CustomerState struct {
	// Active is false when the customer was archived or its role was removed.
	Active bool
}

// CustomerChannels is how a customer is reached now. WhatsApp is the number of the primary phone, digits only with its country, and is nil
// when there is none or it cannot be derived (003); Email is nil when there is none.
type CustomerChannels struct {
	WhatsApp *string
	Email    *string
}
