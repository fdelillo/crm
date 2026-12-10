package project

import (
	"log/slog"
	"net/http"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// financialRoute is one route that depends on a provider that is not installed yet.
type financialRoute struct {
	method, pattern string
	kind            Kind
	permissions     []authz.Permission // projects.manage always comes first
	subID           string             // the second id of the path, when there is one
}

var financialRoutes = []financialRoute{
	{http.MethodPost, "/api/v1/projects/ongoing", KindFinance, []authz.Permission{authz.ProjectsManage, authz.FinancialOperationsManage}, ""},
	{http.MethodGet, "/api/v1/projects/{projectId}/finance", KindFinance, []authz.Permission{authz.ProjectsManage, authz.BalancesView}, ""},
	{http.MethodGet, "/api/v1/projects/{projectId}/receipts", KindFinance, []authz.Permission{authz.ProjectsManage, authz.BalancesView}, ""},
	{http.MethodGet, "/api/v1/projects/{projectId}/adjustments", KindFinance, []authz.Permission{authz.ProjectsManage, authz.BalancesView}, ""},
	{http.MethodPost, "/api/v1/projects/{projectId}/adjustments", KindFinance, []authz.Permission{authz.ProjectsManage, authz.FinancialOperationsManage}, ""},
	{http.MethodPost, "/api/v1/projects/{projectId}/adjustments/{adjustmentId}/void", KindFinance, []authz.Permission{authz.ProjectsManage, authz.MovementsVoid}, "adjustmentId"},
	{http.MethodGet, "/api/v1/projects/{projectId}/payment-schedule/history", KindFinance, []authz.Permission{authz.ProjectsManage, authz.BalancesView}, ""},
	{http.MethodGet, "/api/v1/projects/{projectId}/payment-schedule", KindFinance, []authz.Permission{authz.ProjectsManage, authz.BalancesView}, ""},
	{http.MethodPut, "/api/v1/projects/{projectId}/payment-schedule", KindFinance, []authz.Permission{authz.ProjectsManage}, ""},
	{http.MethodDelete, "/api/v1/projects/{projectId}/payment-schedule", KindFinance, []authz.Permission{authz.ProjectsManage}, ""},
	{http.MethodPost, "/api/v1/projects/{projectId}/opening/void", KindFinance, []authz.Permission{authz.ProjectsManage, authz.MovementsVoid}, ""},
	{http.MethodGet, "/api/v1/projects/{projectId}/costs", KindCosts, []authz.Permission{authz.ProjectsManage, authz.ProjectCostsView}, ""},
	{http.MethodPost, "/api/v1/projects/{projectId}/margin-query", KindCosts, []authz.Permission{authz.ProjectsManage, authz.ProjectCostsView}, ""},
}

// registerFinancialRoutes installs the financial routes of the contract with the providers the service has. Until 007 and the
// costs exist those are the unavailable ones, so each route answers what its guard says: 403 by permission before anything is
// looked up, 404 for a project that is not the company's, and 409 invalid_state because the capability is not there. No route
// answers a success or an amount that was not computed (004/FR-012, INV-8).
// T-004-B106 (004/FR-004, FR-005, FR-010, FR-012, DD-13, INV-8, INV-12)
func registerFinancialRoutes(r chi.Router, service *Service, logger *slog.Logger) {
	for _, route := range financialRoutes {
		guards := make([]func(http.Handler) http.Handler, len(route.permissions))
		for i, permission := range route.permissions {
			guards[i] = authz.RequirePermission(permission)
		}
		r.With(guards...).MethodFunc(route.method, route.pattern, func(w http.ResponseWriter, req *http.Request) {
			p, _ := authz.PrincipalFrom(req.Context())
			if chi.URLParam(req, "projectId") != "" {
				id, ok := projectIDParam(w, req)
				if !ok {
					return
				}
				if writeError(w, req, service.Exists(req.Context(), p, id), logger) {
					return
				}
			}
			if route.subID != "" {
				if _, err := uuid.Parse(chi.URLParam(req, route.subID)); err != nil {
					httpx.WriteProblem(w, req, httpx.CodeNotFound)
					return
				}
			}
			if writeError(w, req, service.CapabilityGuard(req.Context(), route.kind), logger) {
				return
			}
			// A provider that is installed has no handler in this phase: that is a wiring bug, never a success with no body.
			logger.ErrorContext(req.Context(), "financial provider installed without a handler", "route", route.pattern)
			httpx.WriteProblem(w, req, httpx.CodeInternal)
		})
	}
}
