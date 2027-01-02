package app

import (
	"log/slog"

	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/platform/ratelimit"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/go-chi/chi/v5"
)

// RegisterQuoteRoutes mounts the quote routes of the contract: the private ones behind authentication, where the approval and its void
// answer with the guard of their unavailable providers until 006, 007 and phases 7 and 8 of 004 exist (005/DD-1), and the public download
// of a PDF, which has no session and has a quota per IP and another one per link (005/FR-014, ADR-039).
func RegisterQuoteRoutes(r chi.Router, users *identity.Service, quotes *quote.Service, perIP, perLink *ratelimit.Limiter, logger *slog.Logger) {
	quote.RegisterPublicRoutes(r, quotes, perIP, perLink, logger)
	r.Group(func(r chi.Router) {
		r.Use(identity.Authenticate(users, logger))
		quote.RegisterRoutes(r, quotes, logger)
	})
}
