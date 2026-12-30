package app

import (
	"log/slog"

	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/go-chi/chi/v5"
)

// RegisterQuoteRoutes mounts the quote routes of the contract that are delivered behind authentication; the approval and its void
// answer with the guard of their unavailable providers until 006, 007 and phases 7 and 8 of 004 exist (005/DD-1).
func RegisterQuoteRoutes(r chi.Router, users *identity.Service, quotes *quote.Service, logger *slog.Logger) {
	r.Group(func(r chi.Router) {
		r.Use(identity.Authenticate(users, logger))
		quote.RegisterRoutes(r, quotes, logger)
	})
}
