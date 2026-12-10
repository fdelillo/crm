package project

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// registerNoteRoutes installs the log of a project: read it and append to it. There is no route to edit or delete a note.
// Like every route of the module they sit behind projects.manage, decided before the id is read, and the append looks the
// project up before it reads the body, so a project that is not the company's is a 404 whatever the body says (004/DD-13).
// T-004-B302 (004/US-6.1, FR-006, FR-012, FR-013, DD-13, P-5)
func registerNoteRoutes(r chi.Router, service *Service, logger *slog.Logger) {
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authz.ProjectsManage))
		r.Get("/api/v1/projects/{projectId}/notes", func(w http.ResponseWriter, req *http.Request) {
			id, ok := projectIDParam(w, req)
			if !ok {
				return
			}
			paging, ok := pagingFrom(w, req)
			if !ok {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			page, err := service.Notes(req.Context(), p, id, paging)
			if writeError(w, req, err, logger) {
				return
			}
			items := make([]noteJSON, len(page.Items))
			for i, it := range page.Items {
				items[i] = noteJSONOf(it)
			}
			writeJSON(w, http.StatusOK, noteListJSON{Items: items, HasMore: page.HasMore})
		})
		r.Post("/api/v1/projects/{projectId}/notes", func(w http.ResponseWriter, req *http.Request) {
			id, p, ok := ownedProject(w, req, service, logger)
			if !ok {
				return
			}
			var body noteCreateRequest
			if err := httpx.DecodeJSON(w, req, &body); err != nil {
				return
			}
			in, fields := body.toNewNote()
			if fields != nil {
				// The rest of the fields are reported with the ones that are absent, so the form marks them all at once.
				if _, more := normalizeNote(in); more != nil {
					for k, v := range more {
						if _, taken := fields[k]; !taken {
							fields[k] = v
						}
					}
				}
				httpx.ValidationError(w, req, fields)
				return
			}
			res, err := service.AddNote(req.Context(), p, id, in, RequestMeta{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
			if writeError(w, req, err, logger) {
				return
			}
			writeJSON(w, http.StatusCreated, noteResultJSON{Note: noteJSONOf(res.Note), ProjectRevision: res.ProjectRevision})
		})
	})
}

var errInvalidUTF8 = errors.New("project: request body is not valid UTF-8")

// hasLoneSurrogateEscape tells whether a JSON text has a \uD800-\uDFFF escape that is not half of a valid pair (a high one followed
// by a low one): the decoder would swap it for U+FFFD. An escaped backslash is skipped as a pair, so "\\ud800" is the literal text.
func hasLoneSurrogateEscape(data []byte) bool {
	for i := 0; i < len(data); {
		if data[i] != '\\' {
			i++
			continue
		}
		code, ok := unicodeEscapeAt(data, i)
		switch {
		case !ok:
			i += 2 // any other escape, the escaped backslash included
		case code >= 0xDC00 && code <= 0xDFFF:
			return true
		case code >= 0xD800 && code <= 0xDBFF:
			low, ok := unicodeEscapeAt(data, i+6)
			if !ok || low < 0xDC00 || low > 0xDFFF {
				return true
			}
			i += 12
		default:
			i += 6
		}
	}
	return false
}

// unicodeEscapeAt reads the value of a \uXXXX escape that starts at i.
func unicodeEscapeAt(data []byte, i int) (int, bool) {
	if i+6 > len(data) || data[i] != '\\' || data[i+1] != 'u' {
		return 0, false
	}
	v, err := strconv.ParseUint(string(data[i+2:i+6]), 16, 16)
	return int(v), err == nil
}

type noteCreateRequest struct {
	RequestID field[string] `json:"request_id"`
	Body      field[string] `json:"body"`
}

type plainNoteCreateRequest noteCreateRequest

// UnmarshalJSON rejects a repeated member (a 400) instead of keeping the last one: the text the client meant must be the one
// the server saves.
func (b *noteCreateRequest) UnmarshalJSON(data []byte) error {
	// encoding/json would swap invalid bytes for U+FFFD and the note would be saved altered: it is a malformed body instead.
	if !utf8.Valid(data) || hasLoneSurrogateEscape(data) {
		return errInvalidUTF8
	}
	return httpx.DecodeStrict(data, (*plainNoteCreateRequest)(b))
}

// toNewNote builds the command; fields is non-nil when a member is absent or the request id is not a UUID. A well-formed body
// with a bad text is reported by the service, with the same codes.
func (b noteCreateRequest) toNewNote() (NewNote, FieldErrors) {
	fields := FieldErrors{}
	in := NewNote{Body: b.Body.value}
	if !b.RequestID.present {
		fields["request_id"] = "required"
	} else if id, err := uuid.Parse(b.RequestID.value); err != nil || id == uuid.Nil {
		fields["request_id"] = "invalid_format"
	} else {
		in.RequestID = id
	}
	if !b.Body.present {
		fields["body"] = "required"
	}
	if len(fields) == 0 {
		return in, nil
	}
	return in, fields
}

type noteJSON struct {
	ID        uuid.UUID  `json:"id"`
	Body      string     `json:"body"`
	Author    authorJSON `json:"author"`
	CreatedAt time.Time  `json:"created_at"`
}

func noteJSONOf(n Note) noteJSON {
	return noteJSON{ID: n.ID, Body: n.Body, Author: authorJSON(n.Author), CreatedAt: n.CreatedAt}
}

type noteResultJSON struct {
	Note            noteJSON `json:"note"`
	ProjectRevision int64    `json:"project_revision"`
}

type noteListJSON struct {
	Items   []noteJSON `json:"items"`
	HasMore bool       `json:"has_more"`
}
