package operation

import (
	"bytes"
	"testing"
)

// T-006-B101 (Q5): a typed command fingerprint is deterministic and changes with semantic input.
func TestFingerprintUsesVersionedTypedContent(t *testing.T) {
	type createAccount struct {
		Name     string `json:"name"`
		Currency string `json:"currency"`
	}
	a, err := Fingerprint(createAccount{Name: "Caja", Currency: "ARS"})
	if err != nil {
		t.Fatal(err)
	}
	again, err := Fingerprint(createAccount{Name: "Caja", Currency: "ARS"})
	if err != nil {
		t.Fatal(err)
	}
	changed, err := Fingerprint(createAccount{Name: "Caja", Currency: "USD"})
	if err != nil {
		t.Fatal(err)
	}
	if a.Version != FingerprintVersion || !bytes.Equal(a.Sum[:], again.Sum[:]) || bytes.Equal(a.Sum[:], changed.Sum[:]) {
		t.Fatalf("fingerprints: first=%x second=%x changed=%x", a.Sum, again.Sum, changed.Sum)
	}
}
