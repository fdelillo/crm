//go:build integration

package app_test

import (
	"log/slog"
	"testing"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/quote/pdf"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
)

// newQuotesAPI is the router of production with a quote service whose collaborators adjust may replace, and with the whole server logging
// to logger in the way of `crm serve`, when there is one.
func newQuotesAPI(t *testing.T, logger *slog.Logger, adjust ...func(*quote.Deps)) *projectsAPI {
	t.Helper()
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	f := e2e.NewWithLogger(t, pgtest.AppPool(t), logger)
	return withQuotes(&projectsAPI{&stagesAPI{t: t, f: f}}, adjust...)
}

// withQuotes is the same API over the same company, with quotes that have other collaborators.
func withQuotes(a *projectsAPI, adjust ...func(*quote.Deps)) *projectsAPI {
	f := *a.f
	deps := quote.Deps{Runner: f.Runner, Audit: audit.NewRecorder(), Clock: f.Clock, Logger: f.Logger, Projects: f.Projects, Defaults: f.Settings,
		Authors: f.Users, Customers: f.Parties, Company: f.Companies, Renderer: pdf.New(), Storage: f.Storage, Links: f.Links,
		Ledger: quote.UnavailableApprovalLedger{}, ProjectApprovals: quote.UnavailableProjectApprovals{}}
	for _, change := range adjust {
		change(&deps)
	}
	f.Quotes = quote.NewService(deps)
	root := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, nil, nil),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()},
		app.NewCommonMiddleware(f.Logger, true, nil))
	return &projectsAPI{&stagesAPI{t: a.t, f: &f, h: root}}
}
