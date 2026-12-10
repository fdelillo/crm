package app

import (
	"log/slog"

	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/project"
	"github.com/go-chi/chi/v5"
)

// RegisterProjectRoutes mounts the 28 project routes of the contract behind authentication: the operational ones and the
// financial ones, which answer with the guard of their unavailable provider until 007 and the costs exist (004/DD-1).
func RegisterProjectRoutes(r chi.Router, users *identity.Service, projects *project.Service, logger *slog.Logger) {
	r.Group(func(r chi.Router) {
		r.Use(identity.Authenticate(users, logger))
		project.RegisterRoutes(r, projects, logger)
	})
}
