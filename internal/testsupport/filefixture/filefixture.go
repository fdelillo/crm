// Package filefixture builds the synthetic JPEG, PNG and PDF files the tests upload. Headers can declare dimensions the file has
// no pixels for, because the backend reads the header and never decodes the pixels (004/NFR-002).
package filefixture

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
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
