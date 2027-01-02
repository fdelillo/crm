package quote

import (
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func testKey(fill byte) []byte { return []byte(strings.Repeat(string(rune(fill)), 32)) }

func testLinks(t *testing.T, keys ...LinkKey) *PublicLinks {
	t.Helper()
	links, err := NewPublicLinks("https://crm.example.test", keys)
	if err != nil {
		t.Fatal(err)
	}
	return links
}

// T-005-B501 (005/US-3.7, FR-014, ADR-039, INV-15): a link opens only with the exact signature of its company, its id, its version and the
// purpose of these PDFs. Any change of one of its parts, another way of writing the same ids or bits that say nothing are refused.
func TestPublicLinkSignature(t *testing.T) {
	links := testLinks(t, LinkKey{"v1", testKey('a')})
	tenant, link := uuid.New(), uuid.New()
	raw, ok := links.url("v1", tenant, link)
	if !ok {
		t.Fatal("no address with the current key")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != "crm.example.test" || u.RawQuery != "" {
		t.Fatalf("address = %q, %v", raw, err)
	}
	parts := strings.Split(strings.TrimPrefix(u.Path, "/api/v1/public/quotes/"), "/")
	if len(parts) != 4 || parts[0] != tenant.String() || parts[1] != link.String() || parts[3] != "pdf" {
		t.Fatalf("path = %q", u.Path)
	}
	signature := parts[2]
	got, ok := links.Verify(tenant.String(), link.String(), signature)
	if !ok || got.tenantID != tenant || got.linkID != link {
		t.Fatalf("its own signature = %+v, %v", got, ok)
	}
	mac := strings.TrimPrefix(signature, "v1.")
	if b, err := base64.RawURLEncoding.DecodeString(mac); err != nil || len(b) != 32 || len(mac) != 43 {
		t.Fatalf("signature = %d characters, %v", len(mac), err)
	}
	// The last character carries two bits that decode to nothing: only the canonical one is the signature.
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	twin := mac[:42] + string(alphabet[strings.IndexByte(alphabet, mac[42])^1])
	flipped := "A" + mac[1:]
	if mac[0] == 'A' {
		flipped = "B" + mac[1:]
	}
	other := testLinks(t, LinkKey{"v1", testKey('b')})
	foreign, _ := other.url("v1", tenant, link)
	for name, c := range map[string][3]string{
		"another company":        {uuid.NewString(), link.String(), signature},
		"another link":           {tenant.String(), uuid.NewString(), signature},
		"ids exchanged":          {link.String(), tenant.String(), signature},
		"another key":            {tenant.String(), link.String(), strings.Split(foreign, "/")[9]},
		"a changed character":    {tenant.String(), link.String(), "v1." + flipped},
		"a twin character":       {tenant.String(), link.String(), "v1." + twin},
		"a version with no key":  {tenant.String(), link.String(), "v2." + mac},
		"no version":             {tenant.String(), link.String(), mac},
		"an empty version":       {tenant.String(), link.String(), "." + mac},
		"no signature":           {tenant.String(), link.String(), "v1."},
		"padding":                {tenant.String(), link.String(), signature + "="},
		"something after it":     {tenant.String(), link.String(), signature + ".x"},
		"a company that is not":  {"empresa", link.String(), signature},
		"a link that is not":     {tenant.String(), "1", signature},
		"ids in upper case":      {strings.ToUpper(tenant.String()), link.String(), signature},
		"ids without hyphens":    {strings.ReplaceAll(tenant.String(), "-", ""), link.String(), signature},
		"ids in braces":          {"{" + tenant.String() + "}", link.String(), signature},
		"nothing":                {"", "", ""},
		"a very long signature":  {tenant.String(), link.String(), "v1." + strings.Repeat("A", 1<<16)},
		"a signature with a NUL": {tenant.String(), link.String(), "v1\x00." + mac},
	} {
		if _, ok := links.Verify(c[0], c[1], c[2]); ok {
			t.Errorf("%s: accepted", name)
		}
	}
}

// T-005-B501 (005/plan §12.3 D-3, ADR-039): the first key signs the new links; the ones after it keep opening the links they signed, and
// a key that is not there any more opens nothing.
func TestPublicLinksRotateTheirKeys(t *testing.T) {
	before := testLinks(t, LinkKey{"2026", testKey('a')})
	after := testLinks(t, LinkKey{"2027", testKey('b')}, LinkKey{"2026", testKey('a')})
	gone := testLinks(t, LinkKey{"2027", testKey('b')})
	if before.current() != "2026" || after.current() != "2027" {
		t.Fatalf("current = %q and %q", before.current(), after.current())
	}
	tenant, link := uuid.New(), uuid.New()
	old, _ := before.url("2026", tenant, link)
	same, ok := after.url("2026", tenant, link)
	if !ok || same != old {
		t.Fatalf("the address of an old link changed with the rotation: %q, want %q", same, old)
	}
	signature := strings.Split(old, "/")[9]
	if _, ok := after.Verify(tenant.String(), link.String(), signature); !ok {
		t.Error("the rotation closed an old link")
	}
	if _, ok := gone.Verify(tenant.String(), link.String(), signature); ok {
		t.Error("a link of a key that was removed opens")
	}
	if _, ok := gone.url("2026", tenant, link); ok {
		t.Error("there is an address for a key that was removed")
	}
}

// T-005-B501 (005/plan §12.3 D-3, ADR-039): with no key, a key of another length, a repeated version or one that does not fit in the
// address, the service does not start, and the error never says the key.
func TestNewPublicLinksRefusesBadKeys(t *testing.T) {
	good := LinkKey{"v1", testKey('a')}
	for name, c := range map[string]struct {
		base string
		keys []LinkKey
	}{
		"no keys":             {"https://crm.example.test", nil},
		"short key":           {"https://crm.example.test", []LinkKey{{"v1", testKey('a')[:31]}}},
		"long key":            {"https://crm.example.test", []LinkKey{{"v1", append(testKey('a'), 'a')}}},
		"repeated version":    {"https://crm.example.test", []LinkKey{good, {"v1", testKey('b')}}},
		"no version":          {"https://crm.example.test", []LinkKey{{"", testKey('a')}}},
		"version with a dot":  {"https://crm.example.test", []LinkKey{{"v.1", testKey('a')}}},
		"version of 17":       {"https://crm.example.test", []LinkKey{{strings.Repeat("v", 17), testKey('a')}}},
		"no address":          {"", []LinkKey{good}},
		"address with a path": {"https://crm.example.test/x", []LinkKey{good}},
		"plain http":          {"http://crm.example.test", []LinkKey{good}},
	} {
		if _, err := NewPublicLinks(c.base, c.keys); err == nil {
			t.Errorf("%s: accepted", name)
		} else if strings.Contains(err.Error(), "aaaa") {
			t.Errorf("%s: the error says the key", name)
		}
	}
}

// T-005-B601, T-005-B602 (005/plan §12.3 D-3, ADR-039): the mark of a key is the same in every instance that has that key, in any order,
// is another one for another key, and says nothing of the key.
func TestPublicLinksMarkTheirKeys(t *testing.T) {
	first, second := testKey('a'), testKey('b')
	one := testLinks(t, LinkKey{"2", second}, LinkKey{"1", first}).Fingerprints()
	other := testLinks(t, LinkKey{"1", first}, LinkKey{"2", second}).Fingerprints()
	if len(one) != 2 || one[0].Version != "2" || one[1].Version != "1" || one[0] != other[1] || one[1] != other[0] || one[0].Mark == one[1].Mark {
		t.Fatalf("marks = %+v and %+v", one, other)
	}
	// The same version with another key: the deployment the marks are for.
	if wrong := testLinks(t, LinkKey{"1", second}).Fingerprints(); wrong[0].Mark == one[1].Mark {
		t.Error("another key with the same version has the same mark")
	}
	for _, k := range one {
		if len(k.Mark) != 8 || strings.Contains(hex.EncodeToString(first)+hex.EncodeToString(second), k.Mark) {
			t.Errorf("mark = %q", k.Mark)
		}
	}
}
