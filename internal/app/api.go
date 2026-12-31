package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/industrytemplate"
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
func BuildAPIRouter(users *identity.Service, companies *tenant.Service, configuration *settings.Service, parties *party.Service, projects *project.Service, quotes *quote.Service, c clock.Clock, logger *slog.Logger, cashServices ...*cash.Service) chi.Router {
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
	RegisterQuoteRoutes(api, users, quotes, logger)
	var cashService *cash.Service
	if len(cashServices) > 0 {
		cashService = cashServices[0]
	}
	if len(cashServices) > 0 {
		if cashService != nil {
			registry, err := operation.NewVoidOwnerRegistry(operation.DefaultOwnerCatalog(),
				map[operation.Owner]operation.VoidOwner{operation.OwnerCash: cashService}, nil,
				[]operation.OwnerInstallation{
					{Owner: operation.OwnerCash, Installed: true},
					{Owner: operation.OwnerLedger}, // 007 is NeverInstalled in this build; no ledger data may be present.
					{Owner: operation.OwnerProject},
					{Owner: operation.OwnerQuote},
				})
			if err != nil {
				panic(err) // invalid owner wiring must fail before the API serves requests
			}
			registry.RequireDataValidation()
			if err := operation.RequireReconciliations(false, operation.NeverInstalled{}); err != nil {
				panic(err)
			}
			if companies != nil {
				tenantIDs, err := companies.CompanyIDs(context.Background())
				if err != nil {
					logger.Error("void owner data validation unavailable; void dispatch remains disabled", "error", err)
				} else if err := cashService.ValidateVoidOwnerData(context.Background(), tenantIDs, registry); err != nil {
					logger.Error("void owner data validation failed; void dispatch remains disabled", "error", err)
				} else {
					registry.CompleteDataValidation(nil)
				}
			} else {
				logger.Error("void owner data validation unavailable; void dispatch remains disabled", "error", "tenant service missing")
			}
			cashService.SetVoidOwnerRegistry(registry)
		}
		RegisterCashRoutes(api, users, cashService, logger)
	}
	return api
}
