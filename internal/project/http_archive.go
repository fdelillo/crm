package project

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// registerArchiveRoutes installs the archive and the restore of a project. Like every route of the module they sit behind
// projects.manage, decided before the id is read, and they look the project up before they read the body, so a project that is
// not the company's is a 404 whatever the body says. Restoring is the DELETE of the archive: the contract gives it a body with the
// revision, like the archive.
// T-004-B501 (004/US-7.1, US-7.3, FR-011, FR-012, FR-013, DD-13)
func registerArchiveRoutes(r chi.Router, service *Service, logger *slog.Logger) {
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authz.ProjectsManage))
		for _, route := range []struct {
			method  string
			command func(context.Context, authz.Principal, uuid.UUID, int64, RequestMeta) (Result, error)
		}{{http.MethodPut, service.Archive}, {http.MethodDelete, service.Restore}} {
			r.MethodFunc(route.method, "/api/v1/projects/{projectId}/archive", func(w http.ResponseWriter, req *http.Request) {
				id, p, ok := ownedProject(w, req, service, logger)
				if !ok {
					return
				}
				var body revisionRequest
				if err := httpx.DecodeJSON(w, req, &body); err != nil {
					return
				}
				revision, fields := body.toRevision()
				if fields != nil {
					httpx.ValidationError(w, req, fields)
					return
				}
				res, err := route.command(req.Context(), p, id, revision, RequestMeta{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
				if writeError(w, req, err, logger) {
					return
				}
				writeJSON(w, http.StatusOK, resultJSONOf(res))
			})
		}
	})
}

type revisionRequest struct {
	ExpectedRevision field[int64] `json:"expected_revision"`
}

type plainRevisionRequest revisionRequest

// UnmarshalJSON rejects a repeated member (a 400) instead of keeping the last one, like the other commands.
func (b *revisionRequest) UnmarshalJSON(data []byte) error {
	return httpx.DecodeStrict(data, (*plainRevisionRequest)(b))
}

func (b revisionRequest) toRevision() (int64, FieldErrors) {
	switch {
	case !b.ExpectedRevision.present:
		return 0, FieldErrors{"expected_revision": "required"}
	case b.ExpectedRevision.value < 1 || b.ExpectedRevision.value > maxRevisionValue:
		return 0, FieldErrors{"expected_revision": "invalid_value"}
	}
	return b.ExpectedRevision.value, nil
}
