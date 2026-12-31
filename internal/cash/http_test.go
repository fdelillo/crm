package cash

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func TestParsePaginationIsSharedAndEnforcesLimitMinimum(t *testing.T) {
	for _, tc := range []struct {
		query   string
		limit   int
		offset  int
		wantErr bool
	}{
		{"limit=1&offset=4", 1, 4, false},
		{"limit=0", 0, 0, true},
		{"limit=-1", 0, 0, true},
		{"limit=101", 0, 0, true},
		{"limit=1&limit=2", 0, 0, true},
	} {
		limit, offset, err := parsePagination(url.Values(parseQuery(tc.query)))
		if (err != nil) != tc.wantErr || (err == nil && (limit != tc.limit || offset != tc.offset)) {
			t.Errorf("parsePagination(%q) = %d, %d, %v", tc.query, limit, offset, err)
		}
	}
}

func parseQuery(raw string) map[string][]string {
	values, _ := url.ParseQuery(raw)
	return values
}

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

func TestCashErrorMapsForbiddenTo403(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	writeCashError(response, request, authz.ErrForbidden, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if response.Code != http.StatusForbidden || !strings.Contains(response.Body.String(), `"code":"forbidden"`) {
		t.Fatalf("response = %d %s; want 403 forbidden", response.Code, response.Body.String())
	}
}

// T-006-B202 (C1, C2): direct commands require both capabilities before decoding request content.
func TestDirectMovementRoutesRequireBothPermissionsBeforeBody(t *testing.T) {
	r := chi.NewRouter()
	RegisterRoutes(r, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	for _, tc := range []struct {
		name       string
		principal  *authz.Principal
		wantStatus int
		wantCode   httpx.Code
	}{
		{name: "unauthenticated", wantStatus: http.StatusUnauthorized, wantCode: httpx.CodeUnauthenticated},
		{name: "operator lacks money management", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleOperator}, wantStatus: http.StatusForbidden, wantCode: httpx.CodeForbidden},
		{name: "admin reaches malformed body", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}, wantStatus: http.StatusBadRequest, wantCode: httpx.CodeMalformedRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/cash-expenses", strings.NewReader("{"))
			req.Header.Set("Content-Type", "application/json")
			if tc.principal != nil {
				req = req.WithContext(authz.WithPrincipal(req.Context(), *tc.principal))
			}
			res := httptest.NewRecorder()
			r.ServeHTTP(res, req)
			if res.Code != tc.wantStatus {
				t.Fatalf("status=%d body=%s want=%d", res.Code, res.Body.String(), tc.wantStatus)
			}
			var problem struct {
				Code httpx.Code `json:"code"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &problem); err != nil || problem.Code != tc.wantCode {
				t.Fatalf("problem code=%q err=%v want=%q", problem.Code, err, tc.wantCode)
			}
		})
	}
}

// T-006-B301 (M1, M6): transfer and explicit opening routes require both permissions before decoding.
func TestTransferAndOpeningRoutesRequireBothPermissionsBeforeBody(t *testing.T) {
	r := chi.NewRouter()
	RegisterRoutes(r, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	for _, path := range []string{"/api/v1/cash-transfers", "/api/v1/money-accounts/" + uuid.NewString() + "/opening"} {
		for _, tc := range []struct {
			name      string
			principal *authz.Principal
			status    int
			code      httpx.Code
		}{
			{"unauthenticated", nil, http.StatusUnauthorized, httpx.CodeUnauthenticated},
			{"operator denied before body", &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleOperator}, http.StatusForbidden, httpx.CodeForbidden},
			{"admin reaches malformed body", &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}, http.StatusBadRequest, httpx.CodeMalformedRequest},
		} {
			t.Run(path+"/"+tc.name, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodPost, path, strings.NewReader("{"))
				req.Header.Set("Content-Type", "application/json")
				if tc.principal != nil {
					req = req.WithContext(authz.WithPrincipal(req.Context(), *tc.principal))
				}
				res := httptest.NewRecorder()
				r.ServeHTTP(res, req)
				if res.Code != tc.status {
					t.Fatalf("status=%d body=%s want=%d", res.Code, res.Body.String(), tc.status)
				}
				var problem struct {
					Code httpx.Code `json:"code"`
				}
				if err := json.Unmarshal(res.Body.Bytes(), &problem); err != nil || problem.Code != tc.code {
					t.Fatalf("problem code=%q err=%v want=%q", problem.Code, err, tc.code)
				}
			})
		}
	}
}

func TestPanelErrorMapsOnlyAsOfSubtotalTo422(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{"aggregate as_of overflow", ErrAsOfSubtotalOutOfRange, http.StatusUnprocessableEntity},
		{"account or current total overflow", ErrAmountOutOfRange, http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/api/v1/money-accounts", nil)
			writePanelError(response, request, tc.err, slog.New(slog.NewTextHandler(io.Discard, nil)))
			if response.Code != tc.want {
				t.Fatalf("response = %d %s; want %d", response.Code, response.Body.String(), tc.want)
			}
		})
	}
}

func TestOpeningIntegrityEmitsAlertAndKeepsServerError(t *testing.T) {
	var logs strings.Builder
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/money-accounts", nil)
	writeCashError(response, request, ErrOpeningIntegrity, slog.New(slog.NewTextHandler(&logs, nil)))
	if response.Code != http.StatusInternalServerError || !strings.Contains(logs.String(), "cash_opening_integrity_failure") {
		t.Fatalf("response = %d %s; log=%s; want 500 and integrity alert", response.Code, response.Body.String(), logs.String())
	}
}

// T-006-B201 (M2/M3): income DTO rejects allocations and expense row errors carry their exact path.
func TestDirectMovementRequestShapes(t *testing.T) {
	base := `"request_id":"` + uuid.NewString() + `","effective_on":"2026-12-30","account_id":"` + uuid.NewString() + `","amount":{"amount_cents":100,"currency":"ARS"},"category_id":"` + uuid.NewString() + `","description":"test"`
	zeroAmountBase := strings.Replace(base, `"amount_cents":100`, `"amount_cents":0`, 1)
	duplicateProjectID := uuid.NewString()
	for _, tc := range []struct {
		name   string
		income bool
		body   string
		status int
		field  string
	}{
		{name: "income allocations are unknown", income: true, body: "{" + base + `,"allocations":[]}`, status: http.StatusBadRequest},
		{name: "expense allocations null is malformed", body: "{" + base + `,"allocations":null}`, status: http.StatusBadRequest},
		{name: "invalid expense amount takes precedence over empty allocations", body: "{" + zeroAmountBase + `,"allocations":[]}`, status: http.StatusUnprocessableEntity, field: "amount"},
		{name: "expense zero percentage reports row field", body: "{" + base + `,"allocations":[{"project_id":"` + uuid.NewString() + `","basis_points":0}]}`, status: http.StatusUnprocessableEntity, field: "allocations.0.basis_points"},
		{name: "expense amount and basis points reports row field", body: "{" + base + `,"allocations":[{"project_id":"` + uuid.NewString() + `","amount":{"amount_cents":10,"currency":"ARS"},"basis_points":0}]}`, status: http.StatusUnprocessableEntity, field: "allocations.0.basis_points"},
		{name: "duplicate project reports second row", body: "{" + base + `,"allocations":[{"project_id":"` + duplicateProjectID + `","amount":{"amount_cents":10,"currency":"ARS"}},{"project_id":"` + duplicateProjectID + `","amount":{"amount_cents":10,"currency":"ARS"}}]}`, status: http.StatusUnprocessableEntity, field: "allocations.1.project_id"},
		{name: "mixed allocation modes report second row", body: "{" + base + `,"allocations":[{"project_id":"` + uuid.NewString() + `","amount":{"amount_cents":10,"currency":"ARS"}},{"project_id":"` + uuid.NewString() + `","basis_points":5000}]}`, status: http.StatusUnprocessableEntity, field: "allocations.1.basis_points"},
		{name: "amount sum above expense reports row", body: "{" + base + `,"allocations":[{"project_id":"` + uuid.NewString() + `","amount":{"amount_cents":60,"currency":"ARS"}},{"project_id":"` + uuid.NewString() + `","amount":{"amount_cents":50,"currency":"ARS"}}]}`, status: http.StatusUnprocessableEntity, field: "allocations.1.amount"},
		{name: "101 allocations exceed the limit", body: "{" + base + `,"allocations":[` + strings.Repeat(`{"project_id":"`+uuid.NewString()+`","basis_points":1},`, 100) + `{"project_id":"` + uuid.NewString() + `","basis_points":1}]}`, status: http.StatusUnprocessableEntity, field: "allocations"},
		{name: "percentage sum above 100 percent reports row", body: "{" + base + `,"allocations":[{"project_id":"` + uuid.NewString() + `","basis_points":6000},{"project_id":"` + uuid.NewString() + `","basis_points":5000}]}`, status: http.StatusUnprocessableEntity, field: "allocations.1.basis_points"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/api/v1/cash-expenses", strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/json")
			directMovementHandler(nil, slog.Default(), tc.income).ServeHTTP(response, request)
			if response.Code != tc.status {
				t.Fatalf("status=%d body=%s; want %d", response.Code, response.Body.String(), tc.status)
			}
			if tc.field != "" && !strings.Contains(response.Body.String(), tc.field) {
				t.Fatalf("response=%s; want field %s", response.Body.String(), tc.field)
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
		{"?limit=0", "", http.StatusBadRequest},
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
		{name: "null amount is malformed", principal: &authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}, body: `{"request_id":"a6af6654-44af-4eb7-9dc8-312f75808e09","name":"Banco","type":"bank","currency":"ARS","opening_balance":{"amount_cents":null,"currency":"ARS"},"opening_date":"2026-12-28"}`, wantStatus: http.StatusBadRequest, wantCode: httpx.CodeMalformedRequest},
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

// T-006-B304 (AccountUpdate contract): an empty PATCH is malformed, not a field validation failure.
func TestUpdateMoneyAccountRouteRejectsEmptyPatchAsMalformed(t *testing.T) {
	r := chi.NewRouter()
	RegisterRoutes(r, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/money-accounts/"+uuid.NewString(), strings.NewReader(`{"request_id":"a6af6654-44af-4eb7-9dc8-312f75808e09","expected_revision":1}`))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(authz.WithPrincipal(req.Context(), authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}))
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("empty PATCH status = %d, body=%s; want 400", res.Code, res.Body.String())
	}
	var problem struct {
		Code httpx.Code `json:"code"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &problem); err != nil || problem.Code != httpx.CodeMalformedRequest {
		t.Fatalf("empty PATCH problem code = %q, err=%v; want malformed_request", problem.Code, err)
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

func TestAccountUpdateRejectsExplicitNull(t *testing.T) {
	for _, body := range []string{`{"name":null}`, `{"name":"Banco","type":null}`, `{"currency":null}`, `{"extra":1}`} {
		var command AccountUpdateCommand
		if err := json.Unmarshal([]byte(body), &command); err == nil {
			t.Errorf("%s decoded; want error", body)
		}
	}
}
