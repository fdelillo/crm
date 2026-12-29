package cash

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// T-006-B103 (Q2, Q4): selector authorization precedes query validation and unavailable providers fail closed.
func TestAccountOptionsRouteChecksPermissionBeforeQueryAndProvider(t *testing.T) {
	r := chi.NewRouter()
	RegisterRoutes(r, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	for _, tc := range []struct {
		name       string
		principal  *authz.Principal
		query      string
		wantStatus int
		wantCode   httpx.Code
	}{
		{name: "unauthenticated", wantStatus: http.StatusUnauthorized, wantCode: httpx.CodeUnauthenticated},
		{name: "operator allowed then unavailable", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleOperator}, wantStatus: http.StatusServiceUnavailable, wantCode: httpx.CodeServiceUnavailable},
		{name: "bad currency", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}, query: "?currency=EUR", wantStatus: http.StatusBadRequest, wantCode: httpx.CodeMalformedRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/money-account-options"+tc.query, nil)
			if tc.principal != nil {
				req = req.WithContext(authz.WithPrincipal(req.Context(), *tc.principal))
			}
			res := httptest.NewRecorder()
			r.ServeHTTP(res, req)
			if res.Code != tc.wantStatus {
				t.Fatalf("status = %d, body=%s; want %d", res.Code, res.Body.String(), tc.wantStatus)
			}
			var problem struct {
				Code httpx.Code `json:"code"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &problem); err != nil || problem.Code != tc.wantCode {
				t.Fatalf("problem code = %q, err=%v; want %q", problem.Code, err, tc.wantCode)
			}
		})
	}
}

// T-006-B101 (A6, Q2): panel uses the contract's archived enum and rejects unsupported values.
func TestPanelArchivedFilterUsesContractEnum(t *testing.T) {
	for _, tc := range []struct {
		query, want string
		status      int
	}{
		{"?archived=include", "include", http.StatusOK},
		{"?archived=only", "only", http.StatusOK},
		{"?archived=exclude", "exclude", http.StatusOK},
		{"?archived=invalid", "", http.StatusBadRequest},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/money-accounts"+tc.query, nil)
		res := httptest.NewRecorder()
		filter, ok := panelFilterFrom(res, req)
		if tc.status == http.StatusBadRequest {
			if ok || res.Code != tc.status {
				t.Fatalf("query %s ok=%v status=%d", tc.query, ok, res.Code)
			}
			continue
		}
		if !ok || filter.Archived != tc.want {
			t.Fatalf("query %s filter=%+v ok=%v", tc.query, filter, ok)
		}
	}
}

// T-006-B101 (A12, Q2): account detail rejects malformed IDs and dates after permission, before a provider call.
func TestMoneyAccountRouteChecksPermissionAndDateBeforeProvider(t *testing.T) {
	r := chi.NewRouter()
	RegisterRoutes(r, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	accountID := uuid.New()
	for _, tc := range []struct {
		name       string
		path       string
		principal  *authz.Principal
		wantStatus int
		wantCode   httpx.Code
	}{
		{name: "unauthenticated", path: "/api/v1/money-accounts/invalid", wantStatus: http.StatusUnauthorized, wantCode: httpx.CodeUnauthenticated},
		{name: "operator forbidden before identifier", path: "/api/v1/money-accounts/invalid", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleOperator}, wantStatus: http.StatusForbidden, wantCode: httpx.CodeForbidden},
		{name: "malformed id", path: "/api/v1/money-accounts/invalid", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}, wantStatus: http.StatusNotFound, wantCode: httpx.CodeNotFound},
		{name: "malformed date", path: "/api/v1/money-accounts/" + accountID.String() + "?as_of=tomorrow", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}, wantStatus: http.StatusBadRequest, wantCode: httpx.CodeMalformedRequest},
		{name: "provider unavailable", path: "/api/v1/money-accounts/" + accountID.String(), principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}, wantStatus: http.StatusServiceUnavailable, wantCode: httpx.CodeServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if tc.principal != nil {
				req = req.WithContext(authz.WithPrincipal(req.Context(), *tc.principal))
			}
			res := httptest.NewRecorder()
			r.ServeHTTP(res, req)
			if res.Code != tc.wantStatus {
				t.Fatalf("status = %d, body=%s; want %d", res.Code, res.Body.String(), tc.wantStatus)
			}
			var problem struct {
				Code httpx.Code `json:"code"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &problem); err != nil || problem.Code != tc.wantCode {
				t.Fatalf("problem code = %q, err=%v; want %q", problem.Code, err, tc.wantCode)
			}
		})
	}
}

// T-006-B101 (A6, Q2): panel validation happens after permission and before database access.
func TestMoneyAccountPanelRouteChecksPermissionAndFilterBeforeProvider(t *testing.T) {
	r := chi.NewRouter()
	RegisterRoutes(r, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	for _, tc := range []struct {
		name       string
		query      string
		principal  *authz.Principal
		wantStatus int
		wantCode   httpx.Code
	}{
		{name: "operator forbidden", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleOperator}, wantStatus: http.StatusForbidden, wantCode: httpx.CodeForbidden},
		{name: "bad date", query: "?as_of=2026-13-45", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}, wantStatus: http.StatusBadRequest, wantCode: httpx.CodeMalformedRequest},
		{name: "provider unavailable", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}, wantStatus: http.StatusServiceUnavailable, wantCode: httpx.CodeServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/money-accounts"+tc.query, nil)
			if tc.principal != nil {
				req = req.WithContext(authz.WithPrincipal(req.Context(), *tc.principal))
			}
			res := httptest.NewRecorder()
			r.ServeHTTP(res, req)
			if res.Code != tc.wantStatus {
				t.Fatalf("status = %d, body=%s; want %d", res.Code, res.Body.String(), tc.wantStatus)
			}
			var problem struct {
				Code httpx.Code `json:"code"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &problem); err != nil || problem.Code != tc.wantCode {
				t.Fatalf("problem code = %q, err=%v; want %q", problem.Code, err, tc.wantCode)
			}
		})
	}
}

// T-006-B101 (A3, A4, Q1, Q4): create checks the base permission before decoding and fails closed without its service.
func TestCreateMoneyAccountRouteChecksPermissionAndBodyBeforeProvider(t *testing.T) {
	r := chi.NewRouter()
	RegisterRoutes(r, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	for _, tc := range []struct {
		name       string
		principal  *authz.Principal
		body       string
		wantStatus int
		wantCode   httpx.Code
	}{
		{name: "operator forbidden before body", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleOperator}, body: "invalid", wantStatus: http.StatusForbidden, wantCode: httpx.CodeForbidden},
		{name: "malformed body", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}, body: "[]", wantStatus: http.StatusBadRequest, wantCode: httpx.CodeMalformedRequest},
		{name: "provider unavailable", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}, body: `{"request_id":"a6af6654-44af-4eb7-9dc8-312f75808e09","name":"Banco","type":"bank","currency":"ARS","opening_balance":{"amount_cents":0,"currency":"ARS"},"opening_date":"2026-12-28"}`, wantStatus: http.StatusServiceUnavailable, wantCode: httpx.CodeServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/money-accounts", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req = req.WithContext(authz.WithPrincipal(req.Context(), *tc.principal))
			res := httptest.NewRecorder()
			r.ServeHTTP(res, req)
			if res.Code != tc.wantStatus {
				t.Fatalf("status = %d, body=%s; want %d", res.Code, res.Body.String(), tc.wantStatus)
			}
			var problem struct {
				Code httpx.Code `json:"code"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &problem); err != nil || problem.Code != tc.wantCode {
				t.Fatalf("problem code = %q, err=%v; want %q", problem.Code, err, tc.wantCode)
			}
		})
	}
}

// T-006-B101 (A7, Q1, Q4): the shared void route checks permission before operation ID/body and fails closed.
func TestVoidOperationRouteChecksPermissionAndRequestBeforeProvider(t *testing.T) {
	r := chi.NewRouter()
	RegisterRoutes(r, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	operationID := uuid.New()
	for _, tc := range []struct {
		name       string
		path       string
		principal  *authz.Principal
		body       string
		wantStatus int
		wantCode   httpx.Code
	}{
		{name: "operator forbidden before identifier", path: "/api/v1/operations/invalid/void", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleOperator}, body: "invalid", wantStatus: http.StatusForbidden, wantCode: httpx.CodeForbidden},
		{name: "malformed operation id", path: "/api/v1/operations/invalid/void", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}, body: "{}", wantStatus: http.StatusNotFound, wantCode: httpx.CodeNotFound},
		{name: "malformed body", path: "/api/v1/operations/" + operationID.String() + "/void", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}, body: "[]", wantStatus: http.StatusBadRequest, wantCode: httpx.CodeMalformedRequest},
		{name: "provider unavailable", path: "/api/v1/operations/" + operationID.String() + "/void", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}, body: `{"request_id":"a6af6654-44af-4eb7-9dc8-312f75808e09","reason":"corrección"}`, wantStatus: http.StatusServiceUnavailable, wantCode: httpx.CodeServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req = req.WithContext(authz.WithPrincipal(req.Context(), *tc.principal))
			res := httptest.NewRecorder()
			r.ServeHTTP(res, req)
			if res.Code != tc.wantStatus {
				t.Fatalf("status = %d, body=%s; want %d", res.Code, res.Body.String(), tc.wantStatus)
			}
			var problem struct {
				Code httpx.Code `json:"code"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &problem); err != nil || problem.Code != tc.wantCode {
				t.Fatalf("problem code = %q, err=%v; want %q", problem.Code, err, tc.wantCode)
			}
		})
	}
}

// T-006-B101 (A3, A7, Q3, Q4): operation reads authorize before parsing identifiers and fail closed.
func TestGetCashOperationRouteChecksPermissionAndIdentifierBeforeProvider(t *testing.T) {
	r := chi.NewRouter()
	RegisterRoutes(r, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	operationID := uuid.New()
	for _, tc := range []struct {
		name       string
		path       string
		principal  *authz.Principal
		wantStatus int
		wantCode   httpx.Code
	}{
		{name: "unauthenticated", path: "/api/v1/operations/invalid", wantStatus: http.StatusUnauthorized, wantCode: httpx.CodeUnauthenticated},
		{name: "operator forbidden before identifier", path: "/api/v1/operations/invalid", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleOperator}, wantStatus: http.StatusForbidden, wantCode: httpx.CodeForbidden},
		{name: "malformed identifier", path: "/api/v1/operations/invalid", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}, wantStatus: http.StatusNotFound, wantCode: httpx.CodeNotFound},
		{name: "provider unavailable", path: "/api/v1/operations/" + operationID.String(), principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}, wantStatus: http.StatusServiceUnavailable, wantCode: httpx.CodeServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if tc.principal != nil {
				req = req.WithContext(authz.WithPrincipal(req.Context(), *tc.principal))
			}
			res := httptest.NewRecorder()
			r.ServeHTTP(res, req)
			if res.Code != tc.wantStatus {
				t.Fatalf("status = %d, body=%s; want %d", res.Code, res.Body.String(), tc.wantStatus)
			}
			var problem struct {
				Code httpx.Code `json:"code"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &problem); err != nil || problem.Code != tc.wantCode {
				t.Fatalf("problem code = %q, err=%v; want %q", problem.Code, err, tc.wantCode)
			}
		})
	}
}
