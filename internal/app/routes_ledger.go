package app

import (
	"log/slog"

	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/ledger"
	"github.com/go-chi/chi/v5"
)

func RegisterLedgerRoutes(r chi.Router, users *identity.Service, service *ledger.Service, logger *slog.Logger) {
	r.Group(func(r chi.Router) {
		r.Use(identity.Authenticate(users, logger))
		ledger.RegisterRoutes(r, service, logger)
	})
}
