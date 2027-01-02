package quote

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/fdelillo/crm/internal/platform/ratelimit"
	"github.com/go-chi/chi/v5"
)

type publicLinkKey struct{}

// RegisterPublicRoutes mounts the download of a PDF by its public link, which has no session: a cookie neither opens nor closes anything.
// It expects no Authenticate outside. perIP is spent before the signature is looked at, so guessing costs; perLink only by a link whose
// signature is right, so no made-up link ever takes memory. Every refusal is the same 404, and the whole path is a secret: nothing here
// logs it nor puts it in an answer (ADR-039).
// T-005-B502 (005/US-3.7, FR-014, DD-7, ADR-039, INV-15, INV-16)
func RegisterPublicRoutes(r chi.Router, service *Service, perIP, perLink *ratelimit.Limiter, logger *slog.Logger) {
	publishQuotaKeys(perIP, perLink)
	r.Group(func(r chi.Router) {
		r.Use(observeOperations(logger), notIndexed, ratelimit.Middleware(perIP), requireSignature(service), ratelimit.MiddlewareBy(perLink, func(req *http.Request) (string, bool) {
			link, ok := req.Context().Value(publicLinkKey{}).(PublicLink)
			return link.Key(), ok
		}))
		r.Get("/api/v1/public/quotes/{tenantId}/{linkId}/{signature}/pdf", func(w http.ResponseWriter, req *http.Request) {
			link, _ := req.Context().Value(publicLinkKey{}).(PublicLink)
			serveDownload(w, req, "public", logger, func(ctx context.Context) (StoredPDF, error) { return service.DownloadPublicPDF(ctx, link) })
		})
	})
}

// notIndexed keeps every answer of the public routes, the refusals included, out of the search engines.
func notIndexed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive")
		next.ServeHTTP(w, req)
	})
}

// requireSignature lets through only an address the server signed, before any database is touched.
func requireSignature(service *Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			link, ok := service.d.Links.Verify(chi.URLParam(req, "tenantId"), chi.URLParam(req, "linkId"), chi.URLParam(req, "signature"))
			if !ok {
				downloadsTotal.Add("public/invalid", 1)
				httpx.WriteProblem(w, req, httpx.CodeNotFound)
				return
			}
			next.ServeHTTP(w, req.WithContext(context.WithValue(req.Context(), publicLinkKey{}, link)))
		})
	}
}
