package app

import (
	"log/slog"

	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/identity"
	"github.com/go-chi/chi/v5"
)

func RegisterCashRoutes(r chi.Router, users *identity.Service, service *cash.Service, logger *slog.Logger) {
	r.Group(func(r chi.Router) {
		r.Use(identity.Authenticate(users, logger))
		cash.RegisterRoutes(r, service, logger)
	})
}
