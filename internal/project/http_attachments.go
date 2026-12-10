package project

import (
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// maxRequestIDPart is the most a request_id part of an upload may carry: a UUID with room for blanks, never a file in disguise.
const maxRequestIDPart = 128

// registerAttachmentRoutes installs the files of a project: list, upload, retire and read the bytes. Like every route of the module
// they sit behind projects.manage, decided before the id is read; the upload and the retirement look the project up before the body
// is read (a project that is not the company's is a 404 whatever the body says); and the bytes go through the backend only: there is
// no URL of the store anywhere (004/DD-10, DD-13, ADR-011, ADR-036).
// T-004-B402 (004/US-6.2 to US-6.6, FR-006, FR-012, FR-013, DD-10, DD-13, P-5)
func registerAttachmentRoutes(r chi.Router, service *Service, logger *slog.Logger) {
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authz.ProjectsManage))
		r.Get("/api/v1/projects/{projectId}/attachments", func(w http.ResponseWriter, req *http.Request) {
			id, ok := projectIDParam(w, req)
			if !ok {
				return
			}
			paging, includeRemoved, ok := attachmentListQuery(w, req)
			if !ok {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			page, err := service.Attachments(req.Context(), p, id, paging, includeRemoved)
			if writeError(w, req, err, logger) {
				return
			}
			items := make([]attachmentJSON, len(page.Items))
			for i, it := range page.Items {
				items[i] = attachmentJSONOf(it)
			}
			writeJSON(w, http.StatusOK, attachmentListJSON{Items: items, HasMore: page.HasMore})
		})
		r.Post("/api/v1/projects/{projectId}/attachments", func(w http.ResponseWriter, req *http.Request) {
			id, p, ok := ownedProject(w, req, service, logger)
			if !ok {
				return
			}
			in, err := readAttachmentMultipart(w, req)
			if writeError(w, req, err, logger) {
				return
			}
			res, err := service.UploadAttachment(req.Context(), p, id, in, RequestMeta{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
			if writeError(w, req, err, logger) {
				return
			}
			writeJSON(w, http.StatusCreated, attachmentResultJSON{Attachment: attachmentJSONOf(res.Attachment), ProjectRevision: res.ProjectRevision})
		})
		r.Delete("/api/v1/projects/{projectId}/attachments/{attachmentId}", func(w http.ResponseWriter, req *http.Request) {
			id, attachmentID, ok := attachmentIDParams(w, req)
			if !ok {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			err := service.RemoveAttachment(req.Context(), p, id, attachmentID, RequestMeta{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
			if writeError(w, req, err, logger) {
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
		r.Get("/api/v1/projects/{projectId}/attachments/{attachmentId}/content", func(w http.ResponseWriter, req *http.Request) {
			id, attachmentID, ok := attachmentIDParams(w, req)
			if !ok {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			content, err := service.OpenAttachment(req.Context(), p, id, attachmentID, strings.Join(req.Header.Values("If-None-Match"), ","))
			if writeError(w, req, err, logger) {
				return
			}
			// The files of a company are private and the same URL never shows another company's: revalidate on every use, with the
			// ETag of the file, and never serve a stale copy from a shared cache (ADR-011).
			w.Header().Set("Cache-Control", "private, no-cache")
			w.Header().Set("ETag", content.ETag)
			if content.NotModified {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			defer func() { _ = content.Body.Close() }()
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Content-Type", content.ContentType)
			w.Header().Set("Content-Disposition", content.Disposition)
			w.Header().Set("Content-Length", strconv.FormatInt(content.Size, 10))
			w.WriteHeader(http.StatusOK)
			if _, err := io.Copy(w, content.Body); err != nil {
				if req.Context().Err() != nil {
					// The headers already went out; mark the existing request log as 499.
					httpx.WriteDBError(w, req, db.ErrCanceled, logger)
				} else {
					logger.WarnContext(req.Context(), "attachment response stream failed", "event", "attachment_stream_failed")
				}
			}
		})
	})
}

// attachmentIDParams reads the two ids of the path: a malformed one is a 404, like an id that is not the company's.
func attachmentIDParams(w http.ResponseWriter, req *http.Request) (uuid.UUID, uuid.UUID, bool) {
	projectID, ok := projectIDParam(w, req)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	attachmentID, err := uuid.Parse(chi.URLParam(req, "attachmentId"))
	if err != nil {
		httpx.WriteProblem(w, req, httpx.CodeNotFound)
		return uuid.Nil, uuid.Nil, false
	}
	return projectID, attachmentID, true
}

// attachmentListQuery is the paging of the list and include_removed; a repeated or invalid parameter is a 400.
func attachmentListQuery(w http.ResponseWriter, req *http.Request) (Paging, bool, bool) {
	query := req.URL.Query()
	paging, ok := pagingFrom(w, req)
	if !ok {
		return Paging{}, false, false
	}
	switch v, _ := single(query, "include_removed"); v {
	case "":
		if _, present := query["include_removed"]; present {
			httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
			return Paging{}, false, false
		}
		return paging, false, true
	case "true":
		return paging, true, true
	case "false":
		return paging, false, true
	}
	httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
	return Paging{}, false, false
}

// readAttachmentMultipart reads the body of an upload: exactly one file part and one request_id part, in any order, and nothing
// else. The body is limited as a whole (the file plus 64 KiB) and the file is read up to one byte past its own limit, so a file that
// is too large is known without keeping more than that. The name of the file and the type its part declares are ignored.
// A part that is missing, repeated or extra is a 400, the media type of the request that is not multipart is a 415, and the limits
// are 413.
func readAttachmentMultipart(w http.ResponseWriter, req *http.Request) (NewAttachment, error) {
	mediaType, _, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" {
		return NewAttachment{}, ErrAttachmentUnsupportedType
	}
	req.Body = http.MaxBytesReader(w, req.Body, AttachmentMaxBodyBytes)
	reader, err := req.MultipartReader()
	if err != nil {
		return NewAttachment{}, ErrMalformedUpload
	}
	var data []byte
	var requestID string
	haveFile, haveRequest := false, false
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return NewAttachment{}, multipartError(err)
		}
		switch part.FormName() {
		case "file":
			if haveFile {
				return NewAttachment{}, ErrMalformedUpload
			}
			haveFile = true
			// An oversize part is not drained: the request is refused and the connection closed by the server.
			data, err = io.ReadAll(io.LimitReader(part, AttachmentMaxBytes+1))
			if len(data) > AttachmentMaxBytes {
				return NewAttachment{}, ErrAttachmentTooLarge
			}
			if err != nil {
				return NewAttachment{}, multipartError(err)
			}
		case "request_id":
			if haveRequest {
				return NewAttachment{}, ErrMalformedUpload
			}
			haveRequest = true
			raw, err := io.ReadAll(io.LimitReader(part, maxRequestIDPart+1))
			if err != nil {
				return NewAttachment{}, multipartError(err)
			}
			if len(raw) > maxRequestIDPart {
				return NewAttachment{}, ErrMalformedUpload
			}
			requestID = strings.TrimSpace(string(raw))
		default:
			return NewAttachment{}, ErrMalformedUpload
		}
	}
	// NextPart ignores an epilogue: the limit is still enforced on the complete body.
	if _, err := io.Copy(io.Discard, req.Body); err != nil {
		return NewAttachment{}, multipartError(err)
	}
	if !haveFile || !haveRequest {
		return NewAttachment{}, ErrMalformedUpload
	}
	id, err := uuid.Parse(requestID)
	if err != nil || id == uuid.Nil {
		return NewAttachment{}, FieldErrors{"request_id": "invalid_format"}
	}
	return NewAttachment{RequestID: id, Data: data}, nil
}

// multipartError is a 413 for the limit of the body and a 400 for anything else the multipart reader refuses.
func multipartError(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return ErrAttachmentTooLarge
	}
	return ErrMalformedUpload
}

type attachmentJSON struct {
	ID             uuid.UUID  `json:"id"`
	ContentType    string     `json:"content_type"`
	SizeBytes      int64      `json:"size_bytes"`
	Width          *int       `json:"width"`
	Height         *int       `json:"height"`
	DownloadName   string     `json:"download_name"`
	Author         authorJSON `json:"author"`
	CanRemove      bool       `json:"can_remove"`
	CreatedAt      time.Time  `json:"created_at"`
	RemovedAt      *time.Time `json:"removed_at"`
	CleanupPending bool       `json:"cleanup_pending"`
}

func attachmentJSONOf(a Attachment) attachmentJSON {
	return attachmentJSON{ID: a.ID, ContentType: a.ContentType, SizeBytes: a.SizeBytes, Width: a.Width, Height: a.Height, DownloadName: a.DownloadName,
		Author: authorJSON(a.Author), CanRemove: a.CanRemove, CreatedAt: a.CreatedAt, RemovedAt: a.RemovedAt, CleanupPending: a.CleanupPending}
}

type attachmentResultJSON struct {
	Attachment      attachmentJSON `json:"attachment"`
	ProjectRevision int64          `json:"project_revision"`
}

type attachmentListJSON struct {
	Items   []attachmentJSON `json:"items"`
	HasMore bool             `json:"has_more"`
}
