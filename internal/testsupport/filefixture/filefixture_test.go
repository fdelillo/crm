package filefixture

import (
	"bytes"
	"image"
	"testing"
)

// The JPEG files with many scans are whole images for the decoder of the standard library: a test that sees one refused knows it was
// for its scans.
func TestJPEGWithScansIsAWholeImage(t *testing.T) {
	for _, size := range [][2]uint16{{1, 1}, {64, 40}, {2000, 2000}} {
		for _, scans := range []int{1, 2, 101} {
			data := JPEGWithScans(size[0], size[1], scans)
			img, format, err := image.Decode(bytes.NewReader(data))
			if err != nil || format != "jpeg" || img.Bounds() != image.Rect(0, 0, int(size[0]), int(size[1])) {
				t.Fatalf("%v with %d scans: %s, %v", size, scans, format, err)
			}
			if got := bytes.Count(data, []byte{0xff, 0xda}); got != scans {
				t.Errorf("%v: %d scans, want %d", size, got, scans)
			}
		}
	}
	if got := bytes.Count(ProgressiveJPEG(), []byte{0xff, 0xda}); got != 10 {
		t.Errorf("the ordinary progressive JPEG has %d scans", got)
	}
}
