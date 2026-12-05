package party

import (
	"log/slog"

	"github.com/go-chi/chi/v5"
)

// RegisterRoutes is populated by the later party endpoint phase.
func RegisterRoutes(chi.Router, *Service, *slog.Logger) {}
