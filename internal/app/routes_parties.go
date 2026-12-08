package app

import (
	"log/slog"

	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/party"
	"github.com/go-chi/chi/v5"
)

// RegisterPartyRoutes mounts third-party routes behind authentication; endpoint registration is staged.
func RegisterPartyRoutes(r chi.Router, users *identity.Service, parties *party.Service, logger *slog.Logger) {
	r.Group(func(r chi.Router) {
		r.Use(identity.Authenticate(users, logger))
		party.RegisterRoutes(r, parties, logger)
	})
}
