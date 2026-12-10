package app

import (
	"log/slog"

	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/project"
	"github.com/go-chi/chi/v5"
)

// RegisterProjectRoutes mounts the project routes behind authentication. The operations of the contract that are not
// delivered yet are not registered: the route test lists them one by one as pending.
func RegisterProjectRoutes(r chi.Router, users *identity.Service, projects *project.Service, logger *slog.Logger) {
	r.Group(func(r chi.Router) {
		r.Use(identity.Authenticate(users, logger))
		project.RegisterRoutes(r, projects, logger)
	})
}
