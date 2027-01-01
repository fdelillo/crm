package jpegscan

import (
	"bytes"
	"errors"
	"testing"

	"github.com/fdelillo/crm/internal/testsupport/filefixture"
)

// T-005-B402 (ADR-011 note of 2027-01-01): 100 scans are accepted and 101 are not, also when fill bytes come before the markers; an
// ordinary JPEG, progressive or not, and what is not a JPEG have nothing to refuse.
func TestCheck(t *testing.T) {
	filled := bytes.ReplaceAll(filefixture.JPEGWithScans(8, 8, Max+1), startOfScan, []byte{0xff, 0xff, 0xff, 0xda})
	for name, c := range map[string]struct {
		data []byte
		want error
	}{
		"baseline":                 {filefixture.JPEG(t, 300, 200), nil},
		"ordinary progressive":     {filefixture.ProgressiveJPEG(), nil},
		"the limit":                {filefixture.JPEGWithScans(8, 8, Max), nil},
		"one more":                 {filefixture.JPEGWithScans(8, 8, Max+1), ErrTooMany},
		"one more with fill bytes": {filled, ErrTooMany},
		"a PNG":                    {append(filefixture.PNG(t, 10, 10), bytes.Repeat(startOfScan, Max+1)...), nil},
		"empty":                    {nil, nil},
	} {
		if err := Check(c.data); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
}
