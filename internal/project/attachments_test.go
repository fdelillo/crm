package project

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"

	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/google/uuid"
)

// T-004-B401 (004/US-6.2, US-6.3, P-5, ADR-036): the type comes from the content and never from a name; an image is read by its
// header and refused outside 12.000 pixels a side or 40 million pixels; the size is 1 byte to exactly 15 MiB.
func TestInspectAttachment(t *testing.T) {
	const mib15 = 15 * 1024 * 1024
	for _, tc := range []struct {
		name          string
		data          []byte
		contentType   string
		ext           string
		width, height int
		err           error
	}{
		{"PNG", filefixture.PNG(t, 30, 20), "image/png", "png", 30, 20, nil},
		{"JPEG", filefixture.JPEG(t, 30, 20), "image/jpeg", "jpg", 30, 20, nil},
		{"PDF", filefixture.PDF(), "application/pdf", "pdf", 0, 0, nil},
		{"PNG of exactly 15 MiB", filefixture.Pad(filefixture.PNG(t, 2, 2), mib15), "image/png", "png", 2, 2, nil},
		{"PDF of exactly 15 MiB", filefixture.Pad(filefixture.PDF(), mib15), "application/pdf", "pdf", 0, 0, nil},
		{"PNG one byte over 15 MiB", filefixture.Pad(filefixture.PNG(t, 2, 2), mib15+1), "", "", 0, 0, ErrAttachmentTooLarge},
		{"side of exactly 12000", filefixture.PNGHeader(12000, 3333), "image/png", "png", 12000, 3333, nil},
		{"width of 12001", filefixture.PNGHeader(12001, 1), "", "", 0, 0, ErrAttachmentInvalidImage},
		{"height of 12001", filefixture.JPEGHeader(1, 12001), "", "", 0, 0, ErrAttachmentInvalidImage},
		{"JPEG of exactly 12000 a side", filefixture.JPEGHeader(12000, 3333), "image/jpeg", "jpg", 12000, 3333, nil},
		{"exactly 40 million pixels", filefixture.PNGHeader(8000, 5000), "image/png", "png", 8000, 5000, nil},
		{"over 40 million pixels", filefixture.PNGHeader(4001, 10000), "", "", 0, 0, ErrAttachmentInvalidImage},
		{"zero width", filefixture.PNGHeader(0, 10), "", "", 0, 0, ErrAttachmentInvalidImage},
		{"zero height JPEG", filefixture.JPEGHeader(10, 0), "", "", 0, 0, ErrAttachmentInvalidImage},
		{"PNG cut inside its header", filefixture.PNGHeader(10, 10)[:20], "", "", 0, 0, ErrAttachmentInvalidImage},
		{"PNG that is only its signature", []byte("\x89PNG\r\n\x1a\n"), "", "", 0, 0, ErrAttachmentInvalidImage},
		{"JPEG that is only its signature", []byte{0xff, 0xd8, 0xff}, "", "", 0, 0, ErrAttachmentInvalidImage},
		{"SVG", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>`), "", "", 0, 0, ErrAttachmentUnsupportedType},
		{"GIF", []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"), "", "", 0, 0, ErrAttachmentUnsupportedType},
		{"HEIC", []byte("\x00\x00\x00\x18ftypheic\x00\x00\x00\x00mif1heic"), "", "", 0, 0, ErrAttachmentUnsupportedType},
		{"plain text called photo.jpg", []byte("esto no es una foto"), "", "", 0, 0, ErrAttachmentUnsupportedType},
		{"PDF signature in lower case", []byte("%pdf-1.4\n"), "", "", 0, 0, ErrAttachmentUnsupportedType},
		{"PDF signature after a first line", []byte("\n%PDF-1.4\n"), "", "", 0, 0, ErrAttachmentUnsupportedType},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := inspectAttachment(tc.data)
			if tc.err != nil {
				if !errors.Is(err, tc.err) {
					t.Fatalf("inspectAttachment = %+v, %v; want %v", got, err, tc.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("inspectAttachment: %v", err)
			}
			sum := sha256.Sum256(tc.data)
			if got.ContentType != tc.contentType || got.Extension != tc.ext || got.SHA256 != hex.EncodeToString(sum[:]) {
				t.Fatalf("file = %+v, want %s .%s with the digest of its content", got, tc.contentType, tc.ext)
			}
			if tc.width == 0 {
				if got.Width != nil || got.Height != nil {
					t.Fatalf("a PDF has no dimensions, got %v x %v", got.Width, got.Height)
				}
				return
			}
			if got.Width == nil || got.Height == nil || *got.Width != tc.width || *got.Height != tc.height {
				t.Fatalf("dimensions = %v x %v, want %d x %d", got.Width, got.Height, tc.width, tc.height)
			}
		})
	}
}

// T-004-B401 (004/FR-014, P-5): no bytes is a field that is required, not a file of a type; the check does not decode pixels, so
// a header that declares the largest allowed image is inspected with no memory for it.
func TestInspectAttachmentEmptyAndWithoutPixels(t *testing.T) {
	_, err := inspectAttachment(nil)
	var fields FieldErrors
	if !errors.As(err, &fields) || fields["file"] != "required" {
		t.Fatalf("inspectAttachment(nil) = %v, want file/required", err)
	}
	if _, err := inspectAttachment([]byte{}); !errors.As(err, &fields) {
		t.Fatalf("inspectAttachment(empty) = %v", err)
	}
	allocated := testing.AllocsPerRun(5, func() {
		if _, err := inspectAttachment(filefixture.PNGHeader(8000, 5000)); err != nil {
			t.Fatal(err)
		}
	})
	if allocated > 200 {
		t.Fatalf("inspecting a header made %v allocations: the pixels must not be read", allocated)
	}
}

// T-004-B401 (004/DD-6, data-model §2.5): the hash of a request names project, author, content, size and type, so the same request
// id with any of them different is not a replay.
func TestAttachmentHash(t *testing.T) {
	tenant, actor, projectID, request := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	file, err := inspectAttachment(filefixture.PNG(t, 4, 4))
	if err != nil {
		t.Fatal(err)
	}
	base := attachmentHash(tenant, actor, projectID, request, 100, file)
	if len(base) != 64 || base != attachmentHash(tenant, actor, projectID, request, 100, file) {
		t.Fatalf("hash %q is not a stable SHA-256 in hex", base)
	}
	otherContent, otherType := file, file
	otherContent.SHA256 = hex.EncodeToString(make([]byte, 32))
	otherType.ContentType = "image/jpeg"
	for name, got := range map[string]string{
		"tenant":  attachmentHash(uuid.New(), actor, projectID, request, 100, file),
		"actor":   attachmentHash(tenant, uuid.New(), projectID, request, 100, file),
		"project": attachmentHash(tenant, actor, uuid.New(), request, 100, file),
		"request": attachmentHash(tenant, actor, projectID, uuid.New(), 100, file),
		"size":    attachmentHash(tenant, actor, projectID, request, 101, file),
		"content": attachmentHash(tenant, actor, projectID, request, 100, otherContent),
		"type":    attachmentHash(tenant, actor, projectID, request, 100, otherType),
	} {
		if got == base {
			t.Errorf("changing the %s does not change the hash", name)
		}
	}
}

// T-004-B401 (004/DD-10, ADR-011): the ETag is the id of the attachment; a conditional request matches it in the forms HTTP allows
// (a list, a weak tag, any) and never by accident.
func TestEtagMatches(t *testing.T) {
	id := uuid.New()
	etag := attachmentETag(id)
	if etag != `"`+id.String()+`"` {
		t.Fatalf("etag = %s", etag)
	}
	for header, want := range map[string]bool{
		etag:                                  true,
		`W/` + etag:                           true,
		`"other", ` + etag:                    true,
		etag + `,"other"`:                     true,
		`*`:                                   true,
		``:                                    false,
		`"other"`:                             false,
		id.String():                           false,
		`"` + uuid.NewString() + `"`:          false,
		`"` + id.String() + `x"`:              false,
		`"other", "` + uuid.NewString() + `"`: false,
	} {
		if got := etagMatches(header, etag); got != want {
			t.Errorf("etagMatches(%q) = %v, want %v", header, got, want)
		}
	}
}

// T-004-B401 (004/DD-10): the name a client is offered is generated from the id and the type, and an image shows inline while a
// PDF is only downloaded.
func TestDownloadNameAndDisposition(t *testing.T) {
	id := uuid.New()
	for contentType, want := range map[string]struct{ name, disposition string }{
		"image/jpeg":      {"attachment-" + id.String() + ".jpg", `inline; filename="attachment-` + id.String() + `.jpg"`},
		"image/png":       {"attachment-" + id.String() + ".png", `inline; filename="attachment-` + id.String() + `.png"`},
		"application/pdf": {"attachment-" + id.String() + ".pdf", `attachment; filename="attachment-` + id.String() + `.pdf"`},
	} {
		name := downloadName(id, contentType)
		if name != want.name || len(name) > 100 || dispositionOf(contentType, name) != want.disposition {
			t.Errorf("%s: name %q disposition %q", contentType, name, dispositionOf(contentType, name))
		}
	}
}
