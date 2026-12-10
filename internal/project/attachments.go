package project

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/project/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	// AttachmentMaxBytes is the largest file of an attachment: 15 MiB, measured on the content of the file part (004/P-5).
	AttachmentMaxBytes = 15_728_640
	// AttachmentMaxBodyBytes is the largest whole multipart body: the file plus 64 KiB for boundaries, headers and the id.
	AttachmentMaxBodyBytes = AttachmentMaxBytes + 65_536

	maxAttachmentSide     = 12_000
	maxAttachmentPixels   = 40_000_000
	attachmentHashVersion = "project.attachment.v1"
)

// NewAttachment is the command that uploads a file to a project: the request id of the client and the bytes of the single file
// part. The file name the client sent is ignored and never reaches this far.
type NewAttachment struct {
	RequestID uuid.UUID
	Data      []byte
}

// Attachment is a file of a project as the clients see it: no object key, no digest and no original name.
type Attachment struct {
	ID           uuid.UUID
	ContentType  string
	SizeBytes    int64
	Width        *int
	Height       *int
	DownloadName string
	Author       Author
	CanRemove    bool
	CreatedAt    time.Time
	RemovedAt    *time.Time
	// CleanupPending is true for a retired file whose object the store has not confirmed deleting. Only the administrator who
	// asks for the retired files sees it.
	CleanupPending bool
}

// AttachmentResult is an attachment just uploaded (or replayed) with the revision the project has after it.
type AttachmentResult struct {
	Attachment      Attachment
	ProjectRevision int64
}

// AttachmentPage is one page of the files of a project.
type AttachmentPage struct {
	Items   []Attachment
	HasMore bool
}

// AttachmentContent is what a download needs: the headers that identify the file and, unless the cache still has it, its bytes.
type AttachmentContent struct {
	ETag        string
	NotModified bool
	Body        io.ReadCloser
	ContentType string
	Size        int64
	// Disposition is the value of Content-Disposition: inline for the images, attachment for the PDF, with the generated name.
	Disposition string
}

// attachmentFile is what the content of an upload says about itself once it has been inspected.
type attachmentFile struct {
	ContentType string
	Extension   string
	Width       *int
	Height      *int
	SHA256      string
}

// inspectAttachment says what a file is by its content, the only thing that decides it: the signature picks JPEG, PNG or PDF, and an
// image is also read by its header, never by its pixels, so a file that declares an enormous image costs no memory to refuse.
// A PDF is checked by its signature and its size only: nothing says the document is harmless (004/P-5, DD-10).
// T-004-B401 (004/US-6.2, US-6.3, FR-006, NFR-002, P-5)
func inspectAttachment(data []byte) (attachmentFile, error) {
	if len(data) == 0 {
		return attachmentFile{}, FieldErrors{"file": "required"}
	}
	if len(data) > AttachmentMaxBytes {
		return attachmentFile{}, ErrAttachmentTooLarge
	}
	var out attachmentFile
	var config func(io.Reader) (image.Config, error)
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		out.ContentType, out.Extension, config = "image/png", "png", png.DecodeConfig
	case bytes.HasPrefix(data, []byte{0xff, 0xd8, 0xff}):
		out.ContentType, out.Extension, config = "image/jpeg", "jpg", jpeg.DecodeConfig
	case bytes.HasPrefix(data, []byte("%PDF-")):
		out.ContentType, out.Extension = "application/pdf", "pdf"
	default:
		return attachmentFile{}, ErrAttachmentUnsupportedType
	}
	if config != nil {
		cfg, err := config(bytes.NewReader(data))
		if err != nil || !imageWithinLimits(cfg.Width, cfg.Height) {
			return attachmentFile{}, ErrAttachmentInvalidImage
		}
		out.Width, out.Height = &cfg.Width, &cfg.Height
	}
	sum := sha256.Sum256(data)
	out.SHA256 = hex.EncodeToString(sum[:])
	return out, nil
}

// imageWithinLimits is the rule of P-5 for the dimensions: both sides positive and up to 12.000, and up to 40 million pixels.
func imageWithinLimits(width, height int) bool {
	return width > 0 && height > 0 && width <= maxAttachmentSide && height <= maxAttachmentSide &&
		int64(width)*int64(height) <= maxAttachmentPixels
}

// attachmentHash is the SHA-256 (hex) of the typed representation of an upload with the company, the author and the project: the
// same request id with another author, project or content must not look like a replay (004/DD-6, data-model §2.5).
// T-004-B401 (004/DD-6)
func attachmentHash(tenantID, actorID, projectID, requestID uuid.UUID, size int64, f attachmentFile) string {
	h := sha256.New()
	for _, part := range []string{attachmentHashVersion, tenantID.String(), actorID.String(), projectID.String(), requestID.String(),
		f.SHA256, strconv.FormatInt(size, 10), f.ContentType} {
		writeHashField(h, part)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// attachmentETag is the entity tag of a file: the id of its reference, which names those bytes forever (ADR-011).
func attachmentETag(id uuid.UUID) string { return `"` + id.String() + `"` }

// etagMatches reads an If-None-Match: a list of tags, weak or strong (the comparison of that header is the weak one), or any.
func etagMatches(header, etag string) bool {
	for _, tag := range strings.Split(header, ",") {
		tag = strings.TrimPrefix(strings.TrimSpace(tag), "W/")
		if tag == "*" || tag == etag {
			return true
		}
	}
	return false
}

// downloadName is the name offered for a file: generated from its id and type, never from what the client called it.
func downloadName(id uuid.UUID, contentType string) string {
	return "attachment-" + id.String() + "." + extensionOf(contentType)
}

func extensionOf(contentType string) string {
	switch contentType {
	case "image/jpeg":
		return "jpg"
	case "image/png":
		return "png"
	default:
		return "pdf"
	}
}

// dispositionOf shows an image in the page and downloads a PDF, which can carry active content (004/P-5).
func dispositionOf(contentType, name string) string {
	kind := "inline"
	if contentType == "application/pdf" {
		kind = "attachment"
	}
	return kind + `; filename="` + name + `"`
}

// attachmentOf is the attachment a caller sees. canAdmin is whether the caller may use the administrative faculty of the
// matrix (settings.manage): it lets them retire any file and see the cleanup that is still pending.
func attachmentOf(row store.AppProjectAttachment, author Author, p authz.Principal) Attachment {
	canAdmin := authz.Can(p.Role, authz.SettingsManage)
	out := Attachment{ID: row.ID, ContentType: row.ContentType, SizeBytes: row.SizeBytes, Width: intFrom(row.Width), Height: intFrom(row.Height),
		DownloadName: downloadName(row.ID, row.ContentType), Author: author, CanRemove: row.AuthorUserID == p.UserID || canAdmin,
		CreatedAt: row.CreatedAt.UTC(), CleanupPending: canAdmin && row.RemovedAt != nil && row.ObjectDeletedAt == nil}
	if row.RemovedAt != nil {
		at := row.RemovedAt.UTC()
		out.RemovedAt = &at
	}
	return out
}

func intFrom(v pgtype.Int4) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int32)
	return &n
}

// attachmentResult is a row with its author resolved, as the answer of an upload.
func (s *Service) attachmentResult(ctx context.Context, q *store.Queries, p authz.Principal, row store.AppProjectAttachment, revision int64) (AttachmentResult, error) {
	authors, err := s.authorsOf(ctx, q, p.TenantID, []uuid.UUID{row.AuthorUserID})
	if err != nil {
		return AttachmentResult{}, err
	}
	author, err := authorOf(authors, row.AuthorUserID)
	if err != nil {
		return AttachmentResult{}, err
	}
	return AttachmentResult{Attachment: attachmentOf(row, author, p), ProjectRevision: revision}, nil
}

// Attachments is a page of the files of a project, newest first, each with its author even if the user was deactivated since.
// Archived projects are read too. The retired files only come to whoever has the administrative faculty (settings.manage), who
// reviews the cleanups that are pending: for anybody else asking for them it is ErrForbidden, before anything is read.
// T-004-B402 (004/US-6.2, US-6.4, FR-006, P-5, DD-10)
func (s *Service) Attachments(ctx context.Context, p authz.Principal, projectID uuid.UUID, paging Paging, includeRemoved bool) (AttachmentPage, error) {
	if !authz.Can(p.Role, authz.ProjectsManage) || includeRemoved && !authz.Can(p.Role, authz.SettingsManage) {
		return AttachmentPage{}, authz.ErrForbidden
	}
	paging = normalizePaging(paging)
	page := AttachmentPage{Items: []Attachment{}}
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		if err := s.requireVisibleProject(ctx, q, p.TenantID, projectID); err != nil {
			return err
		}
		var rows []store.AppProjectAttachment
		var err error
		if includeRemoved {
			rows, err = q.ListProjectAttachmentsWithRemoved(ctx, store.ListProjectAttachmentsWithRemovedParams{TenantID: p.TenantID, ProjectID: projectID,
				RowLimit: int32(paging.Limit + 1), RowOffset: int32(paging.Offset)})
		} else {
			rows, err = q.ListProjectAttachments(ctx, store.ListProjectAttachmentsParams{TenantID: p.TenantID, ProjectID: projectID,
				RowLimit: int32(paging.Limit + 1), RowOffset: int32(paging.Offset)})
		}
		if err != nil {
			return fmt.Errorf("project: list attachments: %w", db.MapError(err))
		}
		rows, page.HasMore = pageRows(rows, paging.Limit)
		ids := make([]uuid.UUID, len(rows))
		for i, r := range rows {
			ids[i] = r.AuthorUserID
		}
		authors, err := s.authorsOf(ctx, q, p.TenantID, ids)
		if err != nil {
			return err
		}
		for _, r := range rows {
			author, err := authorOf(authors, r.AuthorUserID)
			if err != nil {
				return err
			}
			page.Items = append(page.Items, attachmentOf(r, author, p))
		}
		return nil
	})
	if err != nil {
		return AttachmentPage{}, err
	}
	return page, nil
}

// OpenAttachment opens the bytes of an active file of a project. The reference is read in a transaction that is over before the
// store is called, and access (the company, the project, an active file) is decided before the ETag is looked at, so a retired or
// foreign file is a not found even with the tag of its content. A matching ETag answers without reading the store. The reader
// is the caller's to close.
// A key the store does not have is read again after looking at the reference once more: if the file was retired in between it is
// a not found, and if it is still active it is a broken invariant (ErrObjectMissing), never an empty answer or a missing project.
// T-004-B402 (004/US-6.6, DD-10, DD-11, ADR-011, ADR-036)
func (s *Service) OpenAttachment(ctx context.Context, p authz.Principal, projectID, attachmentID uuid.UUID, ifNoneMatch string) (AttachmentContent, error) {
	if !authz.Can(p.Role, authz.ProjectsManage) {
		return AttachmentContent{}, authz.ErrForbidden
	}
	row, err := s.activeAttachment(ctx, p, projectID, attachmentID)
	if err != nil {
		return AttachmentContent{}, err
	}
	for attempt := 0; ; attempt++ {
		out := AttachmentContent{ETag: attachmentETag(row.ID), ContentType: row.ContentType,
			Disposition: dispositionOf(row.ContentType, downloadName(row.ID, row.ContentType))}
		if etagMatches(ifNoneMatch, out.ETag) {
			out.NotModified = true
			return out, nil
		}
		body, info, err := s.d.Storage.Get(ctx, row.ObjectKey)
		if err == nil {
			out.Body, out.Size = body, info.Size
			return out, nil
		}
		if !errors.Is(err, objectstore.ErrNotFound) {
			return AttachmentContent{}, fmt.Errorf("project: get attachment object: %w", err)
		}
		// The object is not there: was the file retired meanwhile? (the transaction of the retirement commits before its Delete)
		if row, err = s.activeAttachment(ctx, p, projectID, attachmentID); err != nil {
			return AttachmentContent{}, err
		}
		if attempt == 1 {
			countIntegrityFailure("attachment_object_missing")
			s.d.Logger.ErrorContext(ctx, "referenced attachment object missing", "event", "attachment_object_missing",
				"tenant_id", p.TenantID.String(), "project_id", projectID.String(), "attachment_id", attachmentID.String(),
				"request_id", requestIDOf(ctx))
			return AttachmentContent{}, ErrObjectMissing
		}
	}
}

// activeAttachment reads, in a transaction of its own, a file that is not retired of a project of the company: any other case is
// ErrNotFound and says nothing about which it was.
func (s *Service) activeAttachment(ctx context.Context, p authz.Principal, projectID, attachmentID uuid.UUID) (store.AppProjectAttachment, error) {
	var row store.AppProjectAttachment
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		if err := s.requireVisibleProject(ctx, q, p.TenantID, projectID); err != nil {
			return err
		}
		var err error
		row, err = q.GetProjectAttachment(ctx, store.GetProjectAttachmentParams{TenantID: p.TenantID, ProjectID: projectID, ID: attachmentID})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("project: get attachment: %w", db.MapError(err))
		}
		if row.RemovedAt != nil {
			return ErrNotFound
		}
		return nil
	})
	return row, err
}
