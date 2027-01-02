package app

import (
	"log/slog"
	"time"

	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/industrytemplate"
	"github.com/fdelillo/crm/internal/ledger"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/ratelimit"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/tenant"
	"github.com/go-chi/chi/v5"
	"golang.org/x/time/rate"
)

// BuildAPIRouter is the composition root for the API served by crm serve.
// Isolation tests walk this exact router (ADR-002, T-B801): new routes belong here.
// Rate limits, middleware order and registrations are preserved from serve.go.
func BuildAPIRouter(users *identity.Service, companies *tenant.Service, configuration *settings.Service, parties *party.Service, projects *project.Service, quotes *quote.Service, c clock.Clock, logger *slog.Logger, cashService *cash.Service, ledgerService *ledger.Service) chi.Router {
	if ledgerService != nil && cashService != nil {
		ledgerService.SetCashPoster(cashService)
		ledgerService.SetCashVoidParticipant(cashService)
	}
	if ledgerService != nil && projects != nil {
		ledgerService.SetCostProjects(projects)
	}
	if ledgerService != nil && configuration != nil {
		ledgerService.SetPurchaseCategories(configuration)
	}
	api := NewAPIRouter()
	industrytemplate.RegisterRoutes(api)
	// DD-49: besides the quota per IP, signups share a global one (30 + 1 per minute).
	tenant.RegisterRoutes(api, companies, ratelimit.NewLimiter(rate.Every(12*time.Minute), 5, c, time.Hour),
		ratelimit.NewLimiter(rate.Every(time.Minute), 30, c, time.Hour), logger)
	RegisterAuthRoutes(api, users, companies, ratelimit.NewLimiter(rate.Every(3*time.Second), 20, c, time.Minute), logger)
	RegisterMeRoute(api, users, companies, logger)
	// DD-46 (3): the resend also has a quota per user, 3 + 1 every 20 minutes.
	RegisterRecoveryRoutes(api, users, ratelimit.NewLimiter(rate.Every(12*time.Minute), 5, c, time.Hour),
		ratelimit.NewLimiter(rate.Every(3*time.Minute), 20, c, time.Hour),
		ratelimit.NewLimiter(rate.Every(20*time.Minute), 3, c, time.Hour), logger)
	// DD-48: invitation and reactivation share one quota per company and one per IP.
	RegisterUserRoutes(api, users, companies, ratelimit.NewLimiter(rate.Every(3*time.Minute), 20, c, time.Hour),
		ratelimit.NewLimiter(rate.Every(6*time.Minute), 10, c, time.Hour),
		ratelimit.NewLimiter(rate.Every(3*time.Minute), 20, c, time.Hour), logger)
	RegisterTenantRoutes(api, users, companies, logger)
	RegisterSettingsRoutes(api, users, configuration, logger)
	RegisterPartyRoutes(api, users, parties, logger)
	RegisterProjectRoutes(api, users, projects, logger)
	// 005/DD-7: the public download of a PDF, 20 + 1 every 3 seconds per IP and 10 + 1 every 6 seconds per link.
	RegisterQuoteRoutes(api, users, quotes, ratelimit.NewLimiter(rate.Every(3*time.Second), 20, c, time.Hour),
		ratelimit.NewLimiter(rate.Every(6*time.Second), 10, c, time.Hour), logger)
	if cashService != nil {
		owners := map[operation.Owner]operation.VoidOwner{operation.OwnerCash: cashService}
		if ledgerService != nil {
			owners[operation.OwnerLedger] = ledgerService
		}
		registry, err := operation.NewVoidOwnerRegistry(operation.DefaultOwnerCatalog(), owners, nil,
			[]operation.OwnerInstallation{
				{Owner: operation.OwnerCash, Installed: true},
				{Owner: operation.OwnerLedger, Installed: ledgerService != nil},
				{Owner: operation.OwnerProject}, {Owner: operation.OwnerQuote},
			})
		if err != nil {
			panic(err)
		}
		cashService.SetVoidOwnerRegistry(registry)
	}
	RegisterCashRoutes(api, users, cashService, logger)
	RegisterLedgerRoutes(api, users, ledgerService, logger)
	return api
}
