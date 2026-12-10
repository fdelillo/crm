//go:build integration

package project_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/fdelillo/crm/internal/testsupport/s3test"
	"github.com/google/uuid"
)

// newAttachmentEnv is a company whose attachments go to a real S3-compatible store (MinIO), seen through a faultStorage that
// breaks nothing until a test asks it to.
func newAttachmentEnv(t *testing.T, opts ...envOption) (*env, *faultStorage, *lockedBuffer) {
	t.Helper()
	fault := &faultStorage{ObjectStorage: s3test.New(t)}
	logs := &lockedBuffer{}
	e := newEnv(t, append([]envOption{func(d *project.Deps) { d.Storage, d.Logger = fault, logs.logger() }}, opts...)...)
	return e, fault, logs
}

// attachmentRow is the row of an attachment as the tests read it from the table, key and digest included.
type attachmentRow struct {
	ProjectID         uuid.UUID
	Author            uuid.UUID
	ObjectKey         string
	ContentType       string
	Size              int64
	SHA256            string
	RemovedAt         *time.Time
	RemovedBy         *uuid.UUID
	ObjectDeletedAt   *time.Time
	CreatedAt         time.Time
	RequestIDOfTheRow uuid.UUID
}

func (e *env) attachmentRow(id uuid.UUID) attachmentRow {
	e.t.Helper()
	var r attachmentRow
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT project_id, author_user_id, object_key, content_type, size_bytes, sha256, removed_at, removed_by_user_id,
			object_deleted_at, created_at, request_id FROM app.project_attachments WHERE id = $1`, id).
			Scan(&r.ProjectID, &r.Author, &r.ObjectKey, &r.ContentType, &r.Size, &r.SHA256, &r.RemovedAt, &r.RemovedBy, &r.ObjectDeletedAt, &r.CreatedAt, &r.RequestIDOfTheRow)
	})
	if err != nil {
		e.t.Fatalf("reading the attachment %s: %v", id, err)
	}
	return r
}

func (e *env) upload(projectID uuid.UUID, data []byte) (project.AttachmentResult, error) {
	e.t.Helper()
	return e.uploadAs(e.co.Admin, projectID, uuid.New(), data)
}

func (e *env) uploadAs(p authz.Principal, projectID, requestID uuid.UUID, data []byte) (project.AttachmentResult, error) {
	e.t.Helper()
	return e.svc.UploadAttachment(context.Background(), p, projectID, project.NewAttachment{RequestID: requestID, Data: data}, e.meta)
}

func (e *env) mustUpload(projectID uuid.UUID, data []byte) project.AttachmentResult {
	e.t.Helper()
	got, err := e.upload(projectID, data)
	if err != nil {
		e.t.Fatalf("UploadAttachment: %v", err)
	}
	return got
}

func (e *env) remove(p authz.Principal, projectID, attachmentID uuid.UUID) error {
	e.t.Helper()
	return e.svc.RemoveAttachment(context.Background(), p, projectID, attachmentID, e.meta)
}

func (e *env) archive(projectID uuid.UUID) {
	e.t.Helper()
	e.exec(`UPDATE app.projects SET archived_at = now() WHERE id = $1`, projectID)
}

func (e *env) list(p authz.Principal, projectID uuid.UUID, paging project.Paging, includeRemoved bool) project.AttachmentPage {
	e.t.Helper()
	got, err := e.svc.Attachments(context.Background(), p, projectID, paging, includeRemoved)
	if err != nil {
		e.t.Fatalf("Attachments: %v", err)
	}
	return got
}

// download reads the whole content of an attachment and closes the reader.
func (e *env) download(p authz.Principal, projectID, attachmentID uuid.UUID, ifNoneMatch string) (project.AttachmentContent, []byte, error) {
	e.t.Helper()
	content, err := e.svc.OpenAttachment(context.Background(), p, projectID, attachmentID, ifNoneMatch)
	if err != nil {
		return project.AttachmentContent{}, nil, err
	}
	if content.Body == nil {
		return content, nil, nil
	}
	defer content.Body.Close()
	data, err := io.ReadAll(content.Body)
	return content, data, err
}

func objectExists(t *testing.T, store objectstore.ObjectStorage, key string) bool {
	t.Helper()
	body, _, err := store.Get(context.Background(), key)
	if errors.Is(err, objectstore.ErrNotFound) {
		return false
	}
	if err != nil {
		t.Fatalf("looking for the object: %v", err)
	}
	_ = body.Close()
	return true
}

func (e *env) auditRowsOf(action string) int {
	e.t.Helper()
	return countOf(e.auditActions(), action)
}

// T-004-B401 (004/US-6.2, FR-006, FR-013, P-5, ADR-036, INV-13): an upload keeps the exact bytes in the real store under a key
// of the project, publishes a reference with its author, type, size and dimensions, moves the revision of the project once, and
// is audited with ids, type and size only. The instant of the file and of the project is one reading of the clock.
func TestUploadAttachmentPublishesAPrivateReference(t *testing.T) {
	e, fault, _ := newAttachmentEnv(t)
	e.exec(`UPDATE app.users SET name = 'Beto Operador' WHERE id = $1`, e.co.Operator.UserID)
	p, _ := e.base("Casa")
	e.advance()
	e.clk.step = time.Second // every reading of the clock moves it: an operation that reads it twice gets two instants
	data := filefixture.PNG(t, 30, 20)

	got, err := e.uploadAs(e.co.Operator, p.ID, uuid.New(), data)
	if err != nil {
		t.Fatalf("UploadAttachment: %v", err)
	}
	a := got.Attachment
	if got.ProjectRevision != 2 || a.ID == uuid.Nil || a.ContentType != "image/png" || a.SizeBytes != int64(len(data)) || a.Width == nil || *a.Width != 30 ||
		a.Height == nil || *a.Height != 20 || a.DownloadName != "attachment-"+a.ID.String()+".png" || a.Author.ID != e.co.Operator.UserID ||
		a.Author.Name != "Beto Operador" || !a.CanRemove || a.RemovedAt != nil || a.CleanupPending || a.CreatedAt.Location().String() != "UTC" {
		t.Fatalf("result = %+v", got)
	}
	row := e.attachmentRow(a.ID)
	prefix := "tenants/" + e.co.ID.String() + "/projects/" + p.ID.String() + "/attachments/"
	if !strings.HasPrefix(row.ObjectKey, prefix) || !strings.HasSuffix(row.ObjectKey, ".png") || row.ContentType != "image/png" || len(row.SHA256) != 64 {
		t.Fatalf("row = %+v", row)
	}
	if puts := fault.putKeys(); len(puts) != 1 || puts[0] != row.ObjectKey {
		t.Fatalf("puts = %v, want the key of the row", puts)
	}
	body, info, err := fault.ObjectStorage.Get(context.Background(), row.ObjectKey)
	if err != nil {
		t.Fatalf("the object is not in the store: %v", err)
	}
	stored, _ := io.ReadAll(body)
	_ = body.Close()
	if !bytes.Equal(stored, data) || info.ContentType != "image/png" {
		t.Fatalf("the store holds %d bytes of %q, want the %d bytes uploaded", len(stored), info.ContentType, len(data))
	}
	after, err := e.svc.Get(context.Background(), e.co.Admin, p.ID)
	if err != nil || after.Revision != 2 || !after.UpdatedAt.Equal(a.CreatedAt) || !row.CreatedAt.Equal(a.CreatedAt) {
		t.Fatalf("project revision %d updated %s, attachment created %s, %v: one reading of the clock", after.Revision, after.UpdatedAt, a.CreatedAt, err)
	}
	if e.auditRowsOf("project.attachment_added") != 1 {
		t.Fatalf("audit actions = %v", e.auditActions())
	}
	var data2, targetType string
	var target uuid.UUID
	err = testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT data::text, target_type, target_id FROM app.audit_log WHERE action = 'project.attachment_added'`).Scan(&data2, &targetType, &target)
	})
	want := `{"project_id": "` + p.ID.String() + `", "size_bytes": ` + strconv.Itoa(len(data)) + `, "content_type": "image/png"}`
	if err != nil || targetType != "attachment" || target != a.ID || data2 != want {
		t.Fatalf("audit of the upload: %s %s data %s (want %s), %v", targetType, target, data2, want, err)
	}
	for _, secret := range []string{row.ObjectKey, row.SHA256, "attachments/", ".png"} {
		if n := e.auditRowsWith(secret); n != 0 {
			t.Errorf("%d rows of the audit carry %q", n, secret)
		}
	}
	pdf := e.mustUpload(p.ID, filefixture.PDF())
	if pdf.ProjectRevision != 3 || pdf.Attachment.ContentType != "application/pdf" || pdf.Attachment.Width != nil || pdf.Attachment.Height != nil ||
		pdf.Attachment.DownloadName != "attachment-"+pdf.Attachment.ID.String()+".pdf" {
		t.Fatalf("a PDF = %+v", pdf)
	}
	if jpg := e.mustUpload(p.ID, filefixture.JPEG(t, 8, 8)); jpg.Attachment.ContentType != "image/jpeg" || !strings.HasSuffix(e.attachmentRow(jpg.Attachment.ID).ObjectKey, ".jpg") {
		t.Fatalf("a JPEG = %+v", jpg)
	}
}

// T-004-B401 (004/US-6.3, P-5, NFR-002): a file of exactly 15 MiB is kept; one byte more, an empty one, a type that is not allowed
// and an image outside its limits are refused with their own error before anything is put in the store or written to the database.
func TestUploadAttachmentLimitsAndTypes(t *testing.T) {
	e, fault, _ := newAttachmentEnv(t)
	p, _ := e.base("Casa")
	const mib15 = 15 * 1024 * 1024

	big := e.mustUpload(p.ID, filefixture.Pad(filefixture.PDF(), mib15))
	if big.Attachment.SizeBytes != mib15 {
		t.Fatalf("size = %d", big.Attachment.SizeBytes)
	}
	if _, data, err := e.download(e.co.Admin, p.ID, big.Attachment.ID, ""); err != nil || len(data) != mib15 {
		t.Fatalf("the 15 MiB file reads back as %d bytes, %v", len(data), err)
	}
	pngMax := e.mustUpload(p.ID, filefixture.Pad(filefixture.PNGHeader(12000, 3333), 1024))
	if pngMax.Attachment.Width == nil || *pngMax.Attachment.Width != 12000 {
		t.Fatalf("an image of 12000 pixels = %+v", pngMax)
	}
	e.mustUpload(p.ID, filefixture.Pad(filefixture.JPEGHeader(8000, 5000), 1024))

	before, putsBefore, revision := e.count("project_attachments"), len(fault.putKeys()), e.revisionOf(p.ID)
	var fields project.FieldErrors
	for _, tc := range []struct {
		name string
		data []byte
		want error
	}{
		{"one byte over 15 MiB", filefixture.Pad(filefixture.PDF(), mib15+1), project.ErrAttachmentTooLarge},
		{"SVG", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), project.ErrAttachmentUnsupportedType},
		{"GIF", []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"), project.ErrAttachmentUnsupportedType},
		{"HEIC", []byte("\x00\x00\x00\x18ftypheic\x00\x00\x00\x00mif1heic"), project.ErrAttachmentUnsupportedType},
		{"text with the extension of a photo", []byte("foto.jpg"), project.ErrAttachmentUnsupportedType},
		{"image cut inside its header", filefixture.PNGHeader(10, 10)[:20], project.ErrAttachmentInvalidImage},
		{"a side of 12001", filefixture.PNGHeader(12001, 1), project.ErrAttachmentInvalidImage},
		{"more than 40 million pixels", filefixture.JPEGHeader(4001, 10000), project.ErrAttachmentInvalidImage},
		{"zero dimensions", filefixture.PNGHeader(0, 0), project.ErrAttachmentInvalidImage},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := e.upload(p.ID, tc.data); !errors.Is(err, tc.want) {
				t.Fatalf("UploadAttachment = %v, want %v", err, tc.want)
			}
		})
	}
	if _, err := e.upload(p.ID, nil); !errors.As(err, &fields) || fields["file"] != "required" {
		t.Fatalf("an empty file = %v, want file/required", err)
	}
	_, err := e.svc.UploadAttachment(context.Background(), e.co.Admin, p.ID, project.NewAttachment{Data: filefixture.PDF()}, e.meta)
	if !errors.As(err, &fields) || fields["request_id"] != "required" {
		t.Fatalf("no request id = %v, want request_id/required", err)
	}
	if e.count("project_attachments") != before || len(fault.putKeys()) != putsBefore || e.revisionOf(p.ID) != revision {
		t.Fatalf("a refused file left something: %d rows, %d puts, revision %d", e.count("project_attachments"), len(fault.putKeys()), e.revisionOf(p.ID))
	}
}

// T-004-B401 (004/US-6.2, DD-6, P-5, FR-013): a request id names one attachment; sending the same one again is the same answer
// with no second object, revision or audit, even after the project was archived or the file retired; the same id with other bytes,
// another author or another project is a conflict that says nothing of the other file.
func TestUploadAttachmentReplayAndConflicts(t *testing.T) {
	e, fault, _ := newAttachmentEnv(t)
	p, _ := e.base("Casa")
	other, _ := e.base("Otra")
	request := uuid.New()
	data := filefixture.PNG(t, 5, 5)
	first, err := e.uploadAs(e.co.Operator, p.ID, request, data)
	if err != nil {
		t.Fatal(err)
	}
	putsBefore, revision, audits := len(fault.putKeys()), e.revisionOf(p.ID), e.auditRowsOf("project.attachment_added")

	replay, err := e.uploadAs(e.co.Operator, p.ID, request, data)
	if err != nil || replay.Attachment.ID != first.Attachment.ID || replay.ProjectRevision != revision || replay.Attachment.CreatedAt != first.Attachment.CreatedAt {
		t.Fatalf("replay = %+v, %v; want %+v", replay, err, first)
	}
	if len(fault.putKeys()) != putsBefore || e.count("project_attachments") != 1 || e.auditRowsOf("project.attachment_added") != audits || e.revisionOf(p.ID) != revision {
		t.Fatalf("a replay wrote: %d puts, %d rows, %d audits", len(fault.putKeys()), e.count("project_attachments"), e.auditRowsOf("project.attachment_added"))
	}
	for name, try := range map[string]func() error{
		"other bytes":    func() error { _, err := e.uploadAs(e.co.Operator, p.ID, request, filefixture.PNG(t, 6, 6)); return err },
		"another author": func() error { _, err := e.uploadAs(e.co.Admin, p.ID, request, data); return err },
		"another project": func() error {
			_, err := e.uploadAs(e.co.Operator, other.ID, request, data)
			return err
		},
	} {
		if err := try(); !errors.Is(err, project.ErrRequestConflict) {
			t.Errorf("%s: %v, want ErrRequestConflict", name, err)
		}
	}
	if len(fault.putKeys()) != putsBefore || e.count("project_attachments") != 1 {
		t.Fatalf("a conflict wrote: %d puts, %d rows", len(fault.putKeys()), e.count("project_attachments"))
	}
	// A confirmed upload is answered again after the project is archived and after the file is retired.
	e.archive(p.ID)
	if again, err := e.uploadAs(e.co.Operator, p.ID, request, data); err != nil || again.Attachment.ID != first.Attachment.ID {
		t.Fatalf("replay on an archived project = %+v, %v", again, err)
	}
	if err := e.remove(e.co.Operator, p.ID, first.Attachment.ID); err != nil {
		t.Fatal(err)
	}
	if again, err := e.uploadAs(e.co.Operator, p.ID, request, data); err != nil || again.Attachment.ID != first.Attachment.ID || again.Attachment.RemovedAt == nil || again.Attachment.CleanupPending {
		t.Fatalf("replay of a retired file = %+v, %v", again, err)
	}
	if len(fault.putKeys()) != putsBefore {
		t.Fatalf("a replay put an object: %v", fault.putKeys())
	}
}

// T-004-B401 (004/US-6.2, FR-012, P-5): both roles upload to a closed project; an archived one answers invalid state and one of
// another company is not found, and neither puts an object nor writes.
func TestUploadAttachmentProjectState(t *testing.T) {
	e, fault, _ := newAttachmentEnv(t)
	other := e.sibling()
	foreign, _ := other.base("Ajena")
	p, _ := e.base("Casa")
	if _, err := e.uploadAs(e.co.Operator, p.ID, uuid.New(), filefixture.PDF()); err != nil {
		t.Fatalf("the operator uploads: %v", err)
	}
	e.mustMove(p.ID, e.revisionOf(p.ID), e.stageID("Finalizado"))
	if _, err := e.upload(p.ID, filefixture.PDF()); err != nil {
		t.Fatalf("a closed project takes files: %v", err)
	}
	e.archive(p.ID)
	puts, rows := len(fault.putKeys()), e.count("project_attachments")
	if _, err := e.upload(p.ID, filefixture.PDF()); !errors.Is(err, project.ErrInvalidState) {
		t.Fatalf("an archived project = %v, want ErrInvalidState", err)
	}
	for _, id := range []uuid.UUID{foreign.ID, uuid.New()} {
		if _, err := e.upload(id, filefixture.PDF()); !errors.Is(err, project.ErrNotFound) {
			t.Fatalf("project %s = %v, want ErrNotFound", id, err)
		}
	}
	if len(fault.putKeys()) != puts || e.count("project_attachments") != rows || other.count("project_attachments") != 0 {
		t.Fatalf("a refused upload left something behind")
	}
}

// T-004-B401 (004/US-6.2, FR-006): the list gives the active files newest first with pages and the author of each, even if the
// author was deactivated; the retired ones come only with include_removed and only for settings.manage, with the cleanup pending
// observable; can_remove says what the caller may do.
func TestAttachmentListPagesAuthorsAndRetired(t *testing.T) {
	e, fault, _ := newAttachmentEnv(t)
	e.exec(`UPDATE app.users SET name = 'Beto Operador' WHERE id = $1`, e.co.Operator.UserID)
	p, _ := e.base("Casa")
	var ids []uuid.UUID
	for i, who := range []authz.Principal{e.co.Admin, e.co.Operator, e.co.Admin} {
		e.advance()
		got, err := e.uploadAs(who, p.ID, uuid.New(), filefixture.PNG(t, 2+i, 2))
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, got.Attachment.ID)
	}
	e.exec(`UPDATE app.users SET status = 'disabled' WHERE id = $1`, e.co.Operator.UserID)

	page := e.list(e.co.Admin, p.ID, project.Paging{}, false)
	if len(page.Items) != 3 || page.HasMore || page.Items[0].ID != ids[2] || page.Items[1].ID != ids[1] || page.Items[2].ID != ids[0] {
		t.Fatalf("list = %+v", page)
	}
	if got := page.Items[1].Author; got.ID != e.co.Operator.UserID || got.Name != "Beto Operador" {
		t.Fatalf("the author of a deactivated user = %+v", got)
	}
	for _, it := range page.Items {
		if !it.CanRemove || it.CleanupPending || it.RemovedAt != nil {
			t.Fatalf("the administrator may remove every active file: %+v", it)
		}
	}
	if second := e.list(e.co.Operator, p.ID, project.Paging{Limit: 1, Offset: 1}, false); len(second.Items) != 1 || !second.HasMore || second.Items[0].ID != ids[1] {
		t.Fatalf("second page = %+v", second)
	}
	if last := e.list(e.co.Operator, p.ID, project.Paging{Limit: 2, Offset: 2}, false); len(last.Items) != 1 || last.HasMore || last.Items[0].ID != ids[0] {
		t.Fatalf("last page = %+v", last)
	}
	operator := e.list(e.co.Operator, p.ID, project.Paging{}, false)
	if operator.Items[0].CanRemove || !operator.Items[1].CanRemove || operator.Items[2].CanRemove {
		t.Fatalf("an operator may remove only their own file: %+v", operator.Items)
	}
	if empty := e.list(e.co.Admin, e.base2(), project.Paging{}, false); empty.Items == nil || len(empty.Items) != 0 || empty.HasMore {
		t.Fatalf("a project with no files = %+v", empty)
	}

	fault.set(func(f *faultStorage) { f.deleteErr = objectstore.ErrUnavailable })
	if err := e.remove(e.co.Admin, p.ID, ids[1]); err != nil {
		t.Fatalf("RemoveAttachment: %v", err)
	}
	if err := e.remove(e.co.Admin, p.ID, ids[0]); err != nil {
		t.Fatalf("RemoveAttachment: %v", err)
	}
	fault.set(func(f *faultStorage) { f.deleteErr = nil })
	if err := e.remove(e.co.Admin, p.ID, ids[0]); err != nil { // the second try cleans up the first file
		t.Fatalf("RemoveAttachment: %v", err)
	}
	if active := e.list(e.co.Admin, p.ID, project.Paging{}, false); len(active.Items) != 1 || active.Items[0].ID != ids[2] {
		t.Fatalf("the active files = %+v", active)
	}
	withRetired := e.list(e.co.Admin, p.ID, project.Paging{}, true)
	if len(withRetired.Items) != 3 {
		t.Fatalf("with the retired = %+v", withRetired)
	}
	byID := map[uuid.UUID]project.Attachment{}
	for _, it := range withRetired.Items {
		byID[it.ID] = it
	}
	if a := byID[ids[1]]; a.RemovedAt == nil || !a.CleanupPending {
		t.Fatalf("the file whose Delete failed = %+v, want retired with its cleanup pending", a)
	}
	if a := byID[ids[0]]; a.RemovedAt == nil || a.CleanupPending {
		t.Fatalf("the file whose Delete was retried = %+v, want retired and clean", a)
	}
	if a := byID[ids[2]]; a.RemovedAt != nil || a.CleanupPending {
		t.Fatalf("the active file = %+v", a)
	}
	if _, err := e.svc.Attachments(context.Background(), e.co.Operator, p.ID, project.Paging{}, true); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("an operator asking for the retired = %v, want ErrForbidden", err)
	}
	foreign := e.sibling()
	if _, err := foreign.svc.Attachments(context.Background(), foreign.co.Admin, p.ID, project.Paging{}, false); !errors.Is(err, project.ErrNotFound) {
		t.Fatalf("another company's project = %v, want ErrNotFound", err)
	}
}

// base2 is a second project of the company with nothing in it, to read an empty list.
func (e *env) base2() uuid.UUID { p, _ := e.base("Vacía"); return p.ID }
