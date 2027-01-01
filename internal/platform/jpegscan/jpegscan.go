// Package jpegscan bounds the work of decoding a JPEG that comes from outside. A JPEG can send its image in many scans, and a decoder
// goes through every block of the image in each one: a file of less than 200 KB with 10,000 scans keeps a processor busy for more than
// ten seconds, and image.Decode takes no context that could stop it.
package jpegscan

import (
	"bytes"
	"errors"
	"fmt"
)

// Max is how many scans a JPEG may have. An ordinary progressive one has around 10.
const Max = 100

// ErrTooMany is a JPEG with more than Max scans.
var ErrTooMany = errors.New("jpegscan: too many scans")

var (
	startOfImage = []byte{0xff, 0xd8}
	startOfScan  = []byte{0xff, 0xda}
)

// Check refuses a JPEG with more than Max scans, reading its bytes and decoding nothing. Any other kind of file has no scans. Call it
// before image.Decode.
//
// It counts the start-of-scan marker wherever it is, instead of following the segments as a decoder does: no scan can be decoded
// without that pair of bytes, so a malformed file cannot hide one. The pair never is inside the pixels, where 0xff is always followed by
// a zero; in the metadata it can only add to the count, and by chance it is there once every 64 KiB.
// T-005-B402 (ADR-011 note of 2027-01-01, 001/R-24)
func Check(data []byte) error {
	if !bytes.HasPrefix(data, startOfImage) {
		return nil
	}
	if scans := bytes.Count(data, startOfScan); scans > Max {
		return fmt.Errorf("%w: %d, and the limit is %d", ErrTooMany, scans, Max)
	}
	return nil
}
