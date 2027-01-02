package quote

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

const (
	// linkPurpose is the namespace of the signature: a signature made for something else, even with the same key, opens no PDF.
	linkPurpose = "quote-pdf"
	linkKeySize = 32
	// maxSignatureLength is a version of 16, the dot and 43 characters of base64url: a longer one is refused without looking at it.
	maxSignatureLength = 16 + 1 + 43
)

var linkVersionFormat = regexp.MustCompile(`^[A-Za-z0-9_-]{1,16}$`)

// LinkKey is a secret that signs public links, with the version the link says. It is a key of its own, never the one of the sessions.
type LinkKey struct {
	Version string
	Key     []byte
}

// PublicLinks signs and verifies the public links to the PDFs (005/ADR-039). A link is a capability: who has it downloads that PDF and
// nothing else. Nothing of it is stored: the address is rebuilt from the ids of the link, the version of its key and the key.
// T-005-B502 (005/FR-014, DD-7, ADR-039, INV-15)
type PublicLinks struct {
	baseURL  string
	signer   string
	versions []string // in the order of the configuration
	keys     map[string][]byte
}

// PublicLink is a link whose signature was verified. Only Verify makes one, so nothing can read a document for a link that was not.
type PublicLink struct {
	tenantID uuid.UUID
	linkID   uuid.UUID
}

// Key tells a link from the others in the quota of the downloads. It is not a secret, but it is never logged.
func (l PublicLink) Key() string { return l.linkID.String() }

// NewPublicLinks takes the public origin of the application (https, with no path) and the keys: the first one signs the new links, and
// the others only verify the links they already signed, so a rotation closes none. No error says a key.
func NewPublicLinks(baseURL string, keys []LinkKey) (*PublicLinks, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("quote: the public links need the https origin of the application")
	}
	if len(keys) == 0 {
		return nil, errors.New("quote: the public links need a key")
	}
	out := &PublicLinks{baseURL: baseURL, signer: keys[0].Version, keys: make(map[string][]byte, len(keys))}
	for i, k := range keys {
		if !linkVersionFormat.MatchString(k.Version) {
			return nil, fmt.Errorf("quote: the version of the link key #%d is not valid", i+1)
		}
		if len(k.Key) != linkKeySize {
			return nil, fmt.Errorf("quote: the link key #%d must have %d bytes", i+1, linkKeySize)
		}
		if _, repeated := out.keys[k.Version]; repeated {
			return nil, fmt.Errorf("quote: the version of the link key #%d is repeated", i+1)
		}
		out.versions = append(out.versions, k.Version)
		out.keys[k.Version] = append([]byte(nil), k.Key...)
	}
	return out, nil
}

// current is the version of the key that signs the new links.
func (l *PublicLinks) current() string { return l.signer }

// KeyFingerprint is a version of the configured keys with a short mark of its key, which says nothing of it. Two instances that share their
// keys write the same marks: it is how a deployment with the same version and another key is seen (ADR-039, plan §12.3 D-3).
type KeyFingerprint struct {
	Version string
	Mark    string
}

// Fingerprints are the marks of the keys, in order: the first one signs the new links.
func (l *PublicLinks) Fingerprints() []KeyFingerprint {
	out := make([]KeyFingerprint, len(l.versions))
	for i, version := range l.versions {
		mac := hmac.New(sha256.New, l.keys[version])
		mac.Write([]byte("quote-link-key-fingerprint"))
		out[i] = KeyFingerprint{Version: version, Mark: hex.EncodeToString(mac.Sum(nil)[:4])}
	}
	return out
}

// has says whether the links signed with a version can be opened.
func (l *PublicLinks) has(version string) bool { _, ok := l.keys[version]; return ok }

// sign is the HMAC-SHA256 of the purpose, the version and both ids, each one written with its length.
func sign(key []byte, version string, tenantID, linkID uuid.UUID) []byte {
	mac := hmac.New(sha256.New, key)
	for _, part := range [][]byte{[]byte(linkPurpose), []byte(version), tenantID[:], linkID[:]} {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(part)))
		mac.Write(n[:])
		mac.Write(part)
	}
	return mac.Sum(nil)
}

// url is the address of a link, or false when its key is not configured any more.
func (l *PublicLinks) url(version string, tenantID, linkID uuid.UUID) (string, bool) {
	key, ok := l.keys[version]
	if !ok {
		return "", false
	}
	return l.baseURL + "/api/v1/public/quotes/" + tenantID.String() + "/" + linkID.String() + "/" + version + "." +
		base64.RawURLEncoding.EncodeToString(sign(key, version, tenantID, linkID)) + "/pdf", true
}

// Verify checks the parts of a public address with no database: the ids in their one canonical form and the signature in constant time.
// false says nothing of why.
func (l *PublicLinks) Verify(tenant, link, signature string) (PublicLink, bool) {
	if len(signature) > maxSignatureLength {
		return PublicLink{}, false
	}
	version, encoded, _ := strings.Cut(signature, ".")
	key, known := l.keys[version]
	tenantID, tenantErr := uuid.Parse(tenant)
	linkID, linkErr := uuid.Parse(link)
	got, macErr := base64.RawURLEncoding.Strict().DecodeString(encoded)
	if !known || tenantErr != nil || linkErr != nil || macErr != nil || tenantID.String() != tenant || linkID.String() != link {
		return PublicLink{}, false
	}
	if !hmac.Equal(got, sign(key, version, tenantID, linkID)) {
		return PublicLink{}, false
	}
	return PublicLink{tenantID: tenantID, linkID: linkID}, true
}
