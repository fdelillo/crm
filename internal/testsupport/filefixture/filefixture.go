// Package filefixture builds the synthetic JPEG, PNG and PDF files the tests upload. Headers can declare dimensions the file has
// no pixels for, because the backend reads the header of an attachment and never decodes its pixels (004/NFR-002); the logo of a
// company is decoded whole.
package filefixture

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"math/bits"
	"testing"
)

// PNG is a small real image, with one color.
func PNG(t testing.TB, width, height int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// JPEG is a small real image, with one color.
func JPEG(t testing.TB, width, height int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, width, height)), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// PNGHeader is a PNG that is only its signature and a header that declares width by height: enough for DecodeConfig, with no
// pixels at all.
func PNGHeader(width, height uint32) []byte {
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:], width)
	binary.BigEndian.PutUint32(ihdr[4:], height)
	ihdr[8], ihdr[9] = 8, 6 // 8 bits per channel, truecolor with alpha: no palette to wait for
	var b bytes.Buffer
	b.WriteString("\x89PNG\r\n\x1a\n")
	chunk := append([]byte("IHDR"), ihdr...)
	_ = binary.Write(&b, binary.BigEndian, uint32(len(ihdr)))
	b.Write(chunk)
	_ = binary.Write(&b, binary.BigEndian, crc32.ChecksumIEEE(chunk))
	return b.Bytes()
}

// JPEGHeader is a JPEG that is only the start of image, a baseline frame header that declares width by height and the mark of the
// scan, with no scan: the decoder of the standard library stops reading at that mark when it only wants the dimensions.
func JPEGHeader(width, height uint16) []byte {
	frame := []byte{8, byte(height >> 8), byte(height), byte(width >> 8), byte(width), 3, 1, 0x22, 0, 2, 0x11, 1, 3, 0x11, 1}
	var b bytes.Buffer
	b.Write([]byte{0xff, 0xd8, 0xff, 0xc0})
	_ = binary.Write(&b, binary.BigEndian, uint16(len(frame)+2))
	b.Write(frame)
	b.Write([]byte{0xff, 0xda, 0x00, 0x02, 0xff, 0xd9})
	return b.Bytes()
}

//go:embed progressive.jpg
var progressiveJPEG []byte

// ProgressiveJPEG is an ordinary progressive JPEG in color of 320 by 200 pixels, with the 10 scans libjpeg writes by default.
func ProgressiveJPEG() []byte { return bytes.Clone(progressiveJPEG) }

// JPEGWithScans is a whole progressive JPEG, gray and of one color, whose image is sent in exactly that many scans. The first one has
// the color and each of the others is a few bytes that say "nothing new" for every block, which a decoder has to go through all the same.
func JPEGWithScans(width, height uint16, scans int) []byte {
	blocks := (int(width) + 7) / 8 * ((int(height) + 7) / 8)
	var b bytes.Buffer
	segment := func(marker byte, data []byte) {
		b.Write([]byte{0xff, marker})
		_ = binary.Write(&b, binary.BigEndian, uint16(len(data)+2))
		b.Write(data)
	}
	b.Write([]byte{0xff, 0xd8})
	segment(0xdb, append([]byte{0}, bytes.Repeat([]byte{1}, 64)...)) // quantization: all ones
	segment(0xc2, []byte{8, byte(height >> 8), byte(height), byte(width >> 8), byte(width), 1, 1, 0x11, 0})
	segment(0xc4, append([]byte{0x00, 1}, make([]byte, 16)...)) // DC: the code 0 is "the same as the block before"
	ends := append([]byte{0x10, 0, 0, 0, 15}, make([]byte, 12)...)
	for run := range 15 {
		ends = append(ends, byte(run<<4)) // AC: the code of 4 bits n is "the next 2^n blocks, and n bits more, have nothing"
	}
	segment(0xc4, ends)
	for scan := range scans {
		var w bitWriter
		if scan == 0 {
			segment(0xda, []byte{1, 1, 0x00, 0, 0, 0})
			for range blocks {
				w.write(0, 1)
			}
		} else {
			segment(0xda, []byte{1, 1, 0x00, 1, 63, 0})
			for left := blocks; left > 0; {
				n := min(bits.Len(uint(left))-1, 14)
				run := min(left, 1<<(n+1)-1)
				w.write(uint(n), 4)
				w.write(uint(run-1<<n), n)
				left -= run
			}
		}
		b.Write(w.bytes())
	}
	b.Write([]byte{0xff, 0xd9})
	return b.Bytes()
}

// bitWriter writes the data of a scan: bits from the highest one, filled with ones at the end and with a zero after each 0xff.
type bitWriter struct {
	out     []byte
	current byte
	used    int
}

func (w *bitWriter) write(value uint, width int) {
	for i := width - 1; i >= 0; i-- {
		w.current = w.current<<1 | byte(value>>i&1)
		if w.used++; w.used == 8 {
			w.out = append(w.out, w.current)
			if w.current == 0xff {
				w.out = append(w.out, 0)
			}
			w.current, w.used = 0, 0
		}
	}
}

func (w *bitWriter) bytes() []byte {
	for w.used != 0 {
		w.write(1, 1)
	}
	return w.out
}

// PDF is a minimal document: the signature is all the backend asks for.
func PDF() []byte {
	return []byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n")
}

// Pad appends zeros after the end of the file until it is exactly size bytes. Readers of the three formats stop at their own end,
// so the file keeps its type and dimensions.
func Pad(data []byte, size int) []byte {
	if len(data) > size {
		panic("filefixture: the file is already larger than the size asked for")
	}
	return append(append(make([]byte, 0, size), data...), make([]byte, size-len(data))...)
}
