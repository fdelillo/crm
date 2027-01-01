package tenant

import (
	"bytes"
	"errors"
	"image"
	"runtime"
	"testing"

	"github.com/fdelillo/crm/internal/testsupport/filefixture"
)

// T-005-B402 (ADR-011 note of 2027-01-01, 001/DD-31, R-24): a JPEG that sends its image in more than 100 scans is refused before its
// pixels are decoded, because a small file can keep a processor busy for many seconds. An ordinary progressive one is a logo.
func TestValidateLogo_JPEGScans(t *testing.T) {
	for name, data := range map[string][]byte{"ordinary progressive": filefixture.ProgressiveJPEG(), "100 scans": filefixture.JPEGWithScans(64, 64, 100)} {
		if ct, ext, err := validateLogo(data); err != nil || ct != "image/jpeg" || ext != "jpg" {
			t.Errorf("%s: %s %s, %v", name, ct, ext, err)
		}
	}
	data := filefixture.JPEGWithScans(2000, 2000, 101)
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		t.Fatalf("the file with 101 scans is not a whole image: %v", err)
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	_, _, err := validateLogo(data)
	runtime.ReadMemStats(&after)
	if !errors.Is(err, ErrLogoInvalidImage) {
		t.Errorf("101 scans: %v", err)
	}
	if used := after.TotalAlloc - before.TotalAlloc; used > 1<<20 {
		t.Errorf("101 scans: %d bytes used, so its pixels were decoded", used)
	}
}
