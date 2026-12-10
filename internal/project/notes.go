package project

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project/store"
	"github.com/google/uuid"
)

const (
	maxNoteRunes    = 2000
	noteHashVersion = "project.note.v1"
	// noteRequestKey is the unique key of the request id of a note: when it is the one that fails, the id is taken.
	noteRequestKey = "project_notes_request_key"
)

// NewNote is the command that adds a note to the log of a project.
type NewNote struct {
	RequestID uuid.UUID
	Body      string
}

// Note is an entry of the log of a project, with the author it had when it was written.
type Note struct {
	ID        uuid.UUID
	Body      string
	Author    Author
	CreatedAt time.Time
}

// NoteResult is a note just added (or replayed) with the revision the project has after it.
type NoteResult struct {
	Note            Note
	ProjectRevision int64
}

// NotePage is one page of the log of a project.
type NotePage struct {
	Items   []Note
	HasMore bool
}

// normalizedNote is a note command after the validation of its fields.
type normalizedNote struct {
	RequestID uuid.UUID
	Body      string
}

// normalizeNote validates and normalizes the fields of a note: the text is plain, 1 to 2.000 characters counted before trimming
// like every text of the module, trimmed at both ends and otherwise kept exactly as written. Every problem comes back at once.
// T-004-B301 (004/US-6.1, FR-006, FR-014, P-5)
func normalizeNote(in NewNote) (normalizedNote, FieldErrors) {
	fields := FieldErrors{}
	out := normalizedNote{RequestID: in.RequestID}
	if in.RequestID == uuid.Nil {
		fields["request_id"] = "required"
	}
	if body, code := requiredText(in.Body, maxNoteRunes); code != "" {
		fields["body"] = code
	} else {
		out.Body = body
	}
	if len(fields) > 0 {
		return normalizedNote{}, fields
	}
	return out, nil
}

// noteHash is the SHA-256 (hex) of the typed, normalized representation of a note command, with the company, the author and the
// project: the same request id with another author, project or text must not look like a replay (004/DD-6).
// T-004-B301 (004/DD-6)
func noteHash(tenantID, actorID, projectID uuid.UUID, n normalizedNote) string {
	h := sha256.New()
	for _, part := range []string{noteHashVersion, tenantID.String(), actorID.String(), projectID.String(), n.RequestID.String(), n.Body} {
		writeHashField(h, part)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// AddNote appends a note to the log of a project and moves the project's revision by one, with its audit, in one transaction.
// Closed projects take notes; archived ones do not. The project is locked alone, after the read that tells it is the company's
// (a note changes no reference, so no other lock is taken: 004/DD-4). A request id that already created this very note for this
// author is answered again with that note and the current revision, even if the project was archived since and without a new
// revision or audit; the same id with another author, project or text is ErrRequestConflict and says nothing of the other note.
// T-004-B301 (004/US-6.1, FR-006, FR-013, DD-4, DD-6, INV-5, INV-6, INV-15)
func (s *Service) AddNote(ctx context.Context, p authz.Principal, projectID uuid.UUID, in NewNote, meta RequestMeta) (NoteResult, error) {
	if !authz.Can(p.Role, authz.ProjectsManage) {
		return NoteResult{}, authz.ErrForbidden
	}
	norm, fields := normalizeNote(in)
	if fields != nil {
		return NoteResult{}, fields
	}
	hash := noteHash(p.TenantID, p.UserID, projectID, norm)
	var out NoteResult
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		_, err := s.visibleProject(ctx, q, p.TenantID, projectID)
		if err != nil {
			return err
		}
		if note, found, err := s.findNoteRequest(ctx, q, p, norm.RequestID, hash); err != nil || found {
			if err != nil {
				return err
			}
			// The original may have committed between the read of the project and this lookup: its note and its revision move in one
			// transaction, so a read after finding the note never sees the older revision.
			current, err := s.visibleProject(ctx, q, p.TenantID, projectID)
			if err != nil {
				return err
			}
			out, err = s.noteResult(ctx, q, p, note, current.Revision)
			return err
		}
		row, err := q.LockProject(ctx, store.LockProjectParams{TenantID: p.TenantID, ID: projectID})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("project: lock project: %w", db.MapError(err))
		}
		// The same command may have committed while this one waited for the lock.
		if note, found, err := s.findNoteRequest(ctx, q, p, norm.RequestID, hash); err != nil || found {
			if err != nil {
				return err
			}
			out, err = s.noteResult(ctx, q, p, note, row.Revision)
			return err
		}
		if err := requireNotArchived(row); err != nil {
			return err
		}
		now := storedInstant(s.d.Clock.Now()) // the one reading of the clock: the note and the project move together
		note, err := q.InsertProjectNote(ctx, store.InsertProjectNoteParams{TenantID: p.TenantID, ProjectID: projectID, AuthorUserID: p.UserID,
			Body: norm.Body, RequestID: norm.RequestID, RequestHash: hash, Now: now})
		if err != nil {
			var taken *db.ConstraintError
			if errors.As(db.MapError(err), &taken) && taken.Constraint == noteRequestKey {
				return ErrRequestConflict // the id was taken at the same time by a note of another project
			}
			return fmt.Errorf("project: insert note: %w", db.MapError(err))
		}
		updated, err := q.BumpProjectRevision(ctx, store.BumpProjectRevisionParams{TenantID: p.TenantID, ID: projectID, Now: now})
		if err != nil {
			return fmt.Errorf("project: bump revision: %w", db.MapError(err))
		}
		// The audit names the note and its project, never its text (data-model §7, INV-15).
		if err := s.d.Audit.Record(ctx, tx, audit.Entry{TenantID: p.TenantID, ActorUserID: &p.UserID, Action: "project.note_added", TargetType: "note",
			TargetID: &note.ID, Data: map[string]any{"project_id": projectID.String()}, IP: meta.IP, UserAgent: meta.UserAgent}); err != nil {
			return fmt.Errorf("project: audit note added: %w", err)
		}
		out, err = s.noteResult(ctx, q, p, note, updated.Revision)
		return err
	})
	if err != nil {
		return NoteResult{}, err
	}
	return out, nil
}

// findNoteRequest looks up the note a request id already created. A note of another author or another hash (which covers another
// project or text) is ErrRequestConflict: the id is taken.
func (s *Service) findNoteRequest(ctx context.Context, q *store.Queries, p authz.Principal, requestID uuid.UUID, hash string) (store.AppProjectNote, bool, error) {
	row, err := q.FindProjectNoteByRequest(ctx, store.FindProjectNoteByRequestParams{TenantID: p.TenantID, RequestID: requestID})
	if err != nil {
		if isNotFound(err) {
			return store.AppProjectNote{}, false, nil
		}
		return store.AppProjectNote{}, false, fmt.Errorf("project: find note request: %w", db.MapError(err))
	}
	if row.AuthorUserID != p.UserID || row.RequestHash != hash {
		return store.AppProjectNote{}, false, ErrRequestConflict
	}
	return row, true, nil
}

func (s *Service) noteResult(ctx context.Context, q *store.Queries, p authz.Principal, row store.AppProjectNote, revision int64) (NoteResult, error) {
	authors, err := s.authorsOf(ctx, q, p.TenantID, []uuid.UUID{row.AuthorUserID})
	if err != nil {
		return NoteResult{}, err
	}
	author, err := authorOf(authors, row.AuthorUserID)
	if err != nil {
		return NoteResult{}, err
	}
	return NoteResult{Note: noteOf(row, author), ProjectRevision: revision}, nil
}

func noteOf(row store.AppProjectNote, author Author) Note {
	return Note{ID: row.ID, Body: row.Body, Author: author, CreatedAt: row.CreatedAt.UTC()}
}

// Notes is a page of the log of a project, newest first, with the name of each author: users deactivated since still resolve,
// and nothing else of the user is read. Archived projects are read too.
// T-004-B301 (004/US-6.1, FR-006, P-5, INV-5)
func (s *Service) Notes(ctx context.Context, p authz.Principal, projectID uuid.UUID, paging Paging) (NotePage, error) {
	if !authz.Can(p.Role, authz.ProjectsManage) {
		return NotePage{}, authz.ErrForbidden
	}
	paging = normalizePaging(paging)
	page := NotePage{Items: []Note{}}
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		if _, err := s.visibleProject(ctx, q, p.TenantID, projectID); err != nil {
			return err
		}
		rows, err := q.ListProjectNotes(ctx, store.ListProjectNotesParams{TenantID: p.TenantID, ProjectID: projectID,
			RowLimit: int32(paging.Limit + 1), RowOffset: int32(paging.Offset)})
		if err != nil {
			return fmt.Errorf("project: list notes: %w", db.MapError(err))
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
			page.Items = append(page.Items, noteOf(r, author))
		}
		return nil
	})
	if err != nil {
		return NotePage{}, err
	}
	return page, nil
}
