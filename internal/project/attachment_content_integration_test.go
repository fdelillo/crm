//go:build integration

package project_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/google/uuid"
)

// T-004-B401 (004/US-6.2, US-6.6, DD-10, ADR-011): the bytes of an active file come from the real store with the type the row
// says, an ETag that is the id, a name made by the server and the disposition of its type; a matching ETag answers without
// reading the store; and the reader of the store is closed when the caller closes the content.
func TestOpenAttachmentServesBytesAndETag(t *testing.T) {
	e, fault, _ := newAttachmentEnv(t)
	p, _ := e.base("Casa")
	image, pdf := filefixture.PNG(t, 6, 6), filefixture.PDF()
	a, b := e.mustUpload(p.ID, image), e.mustUpload(p.ID, pdf)

	content, data, err := e.download(e.co.Operator, p.ID, a.Attachment.ID, "")
	if err != nil || !bytes.Equal(data, image) || content.ContentType != "image/png" || content.Size != int64(len(image)) || content.NotModified ||
		content.ETag != `"`+a.Attachment.ID.String()+`"` || content.Disposition != `inline; filename="attachment-`+a.Attachment.ID.String()+`.png"` {
		t.Fatalf("image = %+v, %d bytes, %v", content, len(data), err)
	}
	content, data, err = e.download(e.co.Admin, p.ID, b.Attachment.ID, `"x"`)
	if err != nil || !bytes.Equal(data, pdf) || content.ContentType != "application/pdf" || content.Disposition != `attachment; filename="attachment-`+b.Attachment.ID.String()+`.pdf"` {
		t.Fatalf("pdf = %+v, %d bytes, %v", content, len(data), err)
	}
	if open := fault.openReaders.Load(); open != 0 {
		t.Fatalf("%d readers of the store were left open", open)
	}

	gets := fault.getCount()
	content, data, err = e.download(e.co.Operator, p.ID, a.Attachment.ID, `W/"nope", "`+a.Attachment.ID.String()+`"`)
	if err != nil || !content.NotModified || content.Body != nil || data != nil || content.ETag != `"`+a.Attachment.ID.String()+`"` || fault.getCount() != gets {
		t.Fatalf("a matching ETag = %+v, %v, %d gets (was %d)", content, err, fault.getCount(), gets)
	}
}

// T-004-B401 (004/US-6.6, FR-012, ADR-036): access is decided before the ETag: a file of another company, of another project, one
// that does not exist and one that was retired are the same not found even with the ETag of the file, and a file of an archived
// project is still read.
func TestOpenAttachmentChecksAccessBeforeTheETag(t *testing.T) {
	e, fault, _ := newAttachmentEnv(t)
	p, _ := e.base("Casa")
	other, _ := e.base("Otra")
	file := e.mustUpload(p.ID, filefixture.PDF())
	etag := `"` + file.Attachment.ID.String() + `"`
	foreign := e.sibling()
	gets := fault.getCount()
	for name, try := range map[string]func() error{
		"another company": func() error {
			_, _, err := foreign.download(foreign.co.Admin, p.ID, file.Attachment.ID, etag)
			return err
		},
		"another project": func() error { _, _, err := e.download(e.co.Admin, other.ID, file.Attachment.ID, etag); return err },
		"unknown file":    func() error { _, _, err := e.download(e.co.Admin, p.ID, uuid.New(), etag); return err },
		"unknown project": func() error { _, _, err := e.download(e.co.Admin, uuid.New(), file.Attachment.ID, etag); return err },
	} {
		if err := try(); !errors.Is(err, project.ErrNotFound) {
			t.Errorf("%s: %v, want ErrNotFound", name, err)
		}
	}
	e.archive(p.ID)
	if _, data, err := e.download(e.co.Operator, p.ID, file.Attachment.ID, ""); err != nil || !bytes.Equal(data, filefixture.PDF()) {
		t.Fatalf("an archived project is read: %d bytes, %v", len(data), err)
	}
	if err := e.remove(e.co.Admin, p.ID, file.Attachment.ID); err != nil {
		t.Fatal(err)
	}
	for _, header := range []string{"", etag, "*"} {
		if _, _, err := e.download(e.co.Admin, p.ID, file.Attachment.ID, header); !errors.Is(err, project.ErrNotFound) {
			t.Errorf("a retired file with If-None-Match %q: %v, want ErrNotFound", header, err)
		}
	}
	if fault.getCount() != gets+1 { // only the read of the archived project
		t.Fatalf("the store was read %d times, want %d", fault.getCount(), gets+1)
	}
	if _, err := e.svc.OpenAttachment(t.Context(), authz.Principal{TenantID: e.co.ID, UserID: e.co.Admin.UserID, Role: authz.Role("none")}, p.ID, file.Attachment.ID, ""); err == nil {
		t.Fatal("a role without projects.manage opened a file")
	}
}
