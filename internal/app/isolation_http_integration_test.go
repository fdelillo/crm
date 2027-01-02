//go:build integration

package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/ledger"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/testsupport/apitest"
	"github.com/fdelillo/crm/internal/testsupport/contract"
	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func routeCoverage(t *testing.T, api chi.Router) int {
	t.Helper()
	seen := map[string]bool{}
	if err := chi.Walk(api, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		key := method + " " + route
		if seen[key] {
			t.Errorf("duplicate API route: %s", key)
		}
		seen[key] = true
		if _, ok := isolationCases[key]; !ok {
			t.Errorf("missing isolation case: %s", key)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	ops := contract.Default(t).Operations()
	for _, problem := range contractRouteProblems(ops, seen, pendingOperations) {
		t.Error(problem)
	}
	for key := range isolationCases {
		if !seen[key] {
			t.Errorf("isolation case without API route: %s", key)
		}
	}
	t.Logf("API routes=%d; contract operations=%d", len(seen), len(ops))
	return len(seen)
}

// T-B801: every route of the API router has a declared isolation case and matches the OpenAPI paths.
func TestIsolationRouteCoverage(t *testing.T) {
	routeCoverage(t, app.BuildAPIRouter(nil, nil, nil, nil, nil, nil, clock.Real{}, slog.New(slog.NewTextHandler(io.Discard, nil)), (*cash.Service)(nil), nil))
}

// Expectations are declared independently of both the router and the contract.
var isolationCases = map[string]string{
	"GET /api/v1/industry-templates":                                          "catalog",
	"POST /api/v1/auth/signup":                                                "duplicate_signup",
	"POST /api/v1/auth/login":                                                 "login",
	"POST /api/v1/auth/logout":                                                "logout",
	"POST /api/v1/auth/password-reset":                                        "reset_request",
	"POST /api/v1/auth/password-reset/confirm":                                "reset_confirm",
	"POST /api/v1/auth/email-verification/confirm":                            "verification_confirm",
	"POST /api/v1/auth/email-verification/resend":                             "verification_resend",
	"POST /api/v1/auth/invitations/preview":                                   "invitation_preview",
	"POST /api/v1/auth/invitations/accept":                                    "invitation_accept",
	"GET /api/v1/me":                                                          "read",
	"GET /api/v1/tenant":                                                      "read",
	"PATCH /api/v1/tenant":                                                    "patch",
	"GET /api/v1/tenant/logo":                                                 "logo_read",
	"PUT /api/v1/tenant/logo":                                                 "logo_put",
	"DELETE /api/v1/tenant/logo":                                              "logo_delete",
	"GET /api/v1/users":                                                       "read",
	"POST /api/v1/users/invitations":                                          "invite",
	"PUT /api/v1/users/{userId}/role":                                         "foreign_id",
	"POST /api/v1/users/{userId}/deactivate":                                  "foreign_id",
	"POST /api/v1/users/{userId}/reactivate":                                  "foreign_id",
	"GET /api/v1/stages":                                                      "read",
	"POST /api/v1/stages":                                                     "stage_create",
	"PATCH /api/v1/stages/{stageId}":                                          "foreign_stage_id",
	"DELETE /api/v1/stages/{stageId}":                                         "foreign_stage_id",
	"POST /api/v1/stages/{stageId}/move":                                      "foreign_stage_id",
	"GET /api/v1/categories":                                                  "read",
	"POST /api/v1/categories":                                                 "category_create",
	"PATCH /api/v1/categories/{categoryId}":                                   "foreign_category_id",
	"POST /api/v1/categories/{categoryId}/archive":                            "foreign_category_id",
	"POST /api/v1/categories/{categoryId}/restore":                            "foreign_category_id",
	"GET /api/v1/catalog-items":                                               "catalog_item_list",
	"POST /api/v1/catalog-items":                                              "catalog_item_create",
	"GET /api/v1/catalog-items/{catalogItemId}":                               "foreign_catalog_item_id",
	"PATCH /api/v1/catalog-items/{catalogItemId}":                             "foreign_catalog_item_id",
	"POST /api/v1/catalog-items/{catalogItemId}/archive":                      "foreign_catalog_item_id",
	"POST /api/v1/catalog-items/{catalogItemId}/restore":                      "foreign_catalog_item_id",
	"GET /api/v1/settings/labels":                                             "labels_read",
	"PUT /api/v1/settings/labels":                                             "labels_replace",
	"GET /api/v1/settings/quote-defaults":                                     "quote_defaults_read",
	"PUT /api/v1/settings/quote-defaults":                                     "quote_defaults_replace",
	"GET /api/v1/projects":                                                    "project_list",
	"POST /api/v1/projects":                                                   "project_create",
	"POST /api/v1/projects/ongoing":                                           "project_unavailable",
	"GET /api/v1/projects/{projectId}":                                        "foreign_project_id",
	"PATCH /api/v1/projects/{projectId}":                                      "foreign_project_id",
	"PUT /api/v1/projects/{projectId}/stage":                                  "foreign_project_id",
	"PUT /api/v1/projects/{projectId}/archive":                                "foreign_project_id",
	"DELETE /api/v1/projects/{projectId}/archive":                             "foreign_project_id",
	"GET /api/v1/projects/{projectId}/stage-history":                          "foreign_project_id",
	"GET /api/v1/projects/{projectId}/currency-history":                       "foreign_project_id",
	"GET /api/v1/projects/{projectId}/notes":                                  "foreign_project_id",
	"POST /api/v1/projects/{projectId}/notes":                                 "foreign_project_id",
	"GET /api/v1/projects/{projectId}/attachments":                            "foreign_project_id",
	"POST /api/v1/projects/{projectId}/attachments":                           "foreign_project_id",
	"DELETE /api/v1/projects/{projectId}/attachments/{attachmentId}":          "foreign_project_id",
	"GET /api/v1/projects/{projectId}/attachments/{attachmentId}/content":     "foreign_project_id",
	"GET /api/v1/projects/{projectId}/finance":                                "foreign_project_id",
	"GET /api/v1/projects/{projectId}/receipts":                               "foreign_project_id",
	"GET /api/v1/projects/{projectId}/adjustments":                            "foreign_project_id",
	"POST /api/v1/projects/{projectId}/adjustments":                           "foreign_project_id",
	"POST /api/v1/projects/{projectId}/adjustments/{adjustmentId}/void":       "foreign_project_id",
	"GET /api/v1/projects/{projectId}/payment-schedule/history":               "foreign_project_id",
	"GET /api/v1/projects/{projectId}/payment-schedule":                       "foreign_project_id",
	"PUT /api/v1/projects/{projectId}/payment-schedule":                       "foreign_project_id",
	"DELETE /api/v1/projects/{projectId}/payment-schedule":                    "foreign_project_id",
	"POST /api/v1/projects/{projectId}/opening/void":                          "foreign_project_id",
	"GET /api/v1/projects/{projectId}/costs":                                  "foreign_project_id",
	"POST /api/v1/projects/{projectId}/margin-query":                          "foreign_project_id",
	"GET /api/v1/projects/{projectId}/quotes":                                 "foreign_project_id",
	"POST /api/v1/projects/{projectId}/quotes":                                "foreign_project_id",
	"GET /api/v1/quotes/{quoteId}":                                            "foreign_quote_id",
	"PUT /api/v1/quotes/{quoteId}":                                            "foreign_quote_id",
	"POST /api/v1/quotes/{quoteId}/duplicate":                                 "foreign_quote_id",
	"POST /api/v1/quotes/{quoteId}/discard":                                   "foreign_quote_id",
	"POST /api/v1/quotes/{quoteId}/cancel":                                    "foreign_quote_id",
	"POST /api/v1/quotes/{quoteId}/preview":                                   "foreign_quote_id",
	"POST /api/v1/quotes/{quoteId}/approve":                                   "foreign_quote_id",
	"POST /api/v1/quotes/{quoteId}/void-approval":                             "foreign_quote_id",
	"POST /api/v1/quotes/{quoteId}/send":                                      "foreign_quote_id",
	"GET /api/v1/quotes/{quoteId}/pdf":                                        "foreign_quote_id",
	"GET /api/v1/quotes/{quoteId}/share":                                      "foreign_quote_id",
	"POST /api/v1/quotes/{quoteId}/revoke-link":                               "foreign_quote_id",
	"GET /api/v1/public/quotes/{tenantId}/{linkId}/{signature}/pdf":           "public_quote_link",
	"GET /api/v1/parties":                                                     "party_list",
	"POST /api/v1/parties":                                                    "party_create",
	"POST /api/v1/parties/possible-duplicates":                                "party_duplicates",
	"GET /api/v1/parties/{partyId}":                                           "foreign_party_id",
	"PATCH /api/v1/parties/{partyId}":                                         "foreign_party_id",
	"POST /api/v1/parties/{partyId}/archive":                                  "foreign_party_id",
	"POST /api/v1/parties/{partyId}/restore":                                  "foreign_party_id",
	"PUT /api/v1/parties/{partyId}/roles/{role}":                              "foreign_party_id",
	"DELETE /api/v1/parties/{partyId}/roles/{role}":                           "foreign_party_id",
	"GET /api/v1/money-account-options":                                       "cash_options",
	"GET /api/v1/operations/{operationId}":                                    "cash_operation_read",
	"GET /api/v1/money-accounts/{accountId}/movements":                        "cash_movements",
	"POST /api/v1/money-accounts":                                             "cash_account_create",
	"GET /api/v1/money-accounts":                                              "cash_accounts_read",
	"GET /api/v1/money-accounts/{accountId}":                                  "cash_account_read",
	"POST /api/v1/operations/{operationId}/void":                              "cash_void",
	"PATCH /api/v1/money-accounts/{accountId}":                                "cash_account_guard",
	"POST /api/v1/money-accounts/{accountId}/opening":                         "cash_account_guard",
	"GET /api/v1/parties/{partyId}/ledgers/{role}":                            "ledger_read",
	"GET /api/v1/parties/{partyId}/ledgers/{role}/entries":                    "ledger_entries",
	"POST /api/v1/parties/{partyId}/ledgers/{role}/openings":                  "ledger_opening",
	"GET /api/v1/ledger-operations/{operationId}":                             "ledger_operation_read",
	"GET /api/v1/customer-receipts/{receiptId}":                               "receipt_read",
	"POST /api/v1/customer-receipts":                                          "receipt_create",
	"POST /api/v1/purchases":                                                  "purchase_create",
	"GET /api/v1/purchases":                                                   "purchase_list",
	"GET /api/v1/purchases/{purchaseId}":                                      "purchase_read",
	"POST /api/v1/money-accounts/{accountId}/archive":                         "cash_account_guard",
	"POST /api/v1/money-accounts/{accountId}/restore":                         "cash_account_guard",
	"POST /api/v1/money-accounts/{accountId}/cash-count-preview":              "cash_account_guard",
	"GET /api/v1/money-accounts/{accountId}/cash-counts":                      "cash_account_guard",
	"POST /api/v1/money-accounts/{accountId}/cash-counts":                     "cash_account_guard",
	"GET /api/v1/operations/{operationId}/attachments":                        "cash_operation_guard",
	"POST /api/v1/operations/{operationId}/attachments":                       "cash_operation_guard",
	"DELETE /api/v1/operations/{operationId}/attachments/{attachmentId}":      "cash_operation_guard",
	"GET /api/v1/operations/{operationId}/attachments/{attachmentId}/content": "cash_operation_guard",
	"POST /api/v1/cash-expenses":                                              "cash_financial_guard",
	"POST /api/v1/cash-incomes":                                               "cash_financial_guard",
	"POST /api/v1/cash-transfers":                                             "cash_financial_guard",
}

func isolationRoot(t *testing.T, f *e2e.Scenario, api chi.Router) *apitest.Server {
	t.Helper()
	root := app.NewRootHandler(app.RootDeps{API: api, Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()}, app.NewCommonMiddleware(f.Logger, true, nil))
	server := apitest.NewServer(t, root)
	// Each request explicitly selects its actor; a previous response cookie must not replace it.
	server.Client.Jar = nil
	return server
}

func isolationRequest(t *testing.T, target any, ctx context.Context, cookie *http.Cookie, method, path, ct string, body []byte, etag string, want int, checks ...func(*httptest.ResponseRecorder)) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(ctx, method, path, bytes.NewReader(body))
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	rec := httptest.NewRecorder()
	switch h := target.(type) {
	case http.Handler:
		h.ServeHTTP(rec, req)
	case *apitest.Server:
		origin, err := url.Parse(h.URL)
		if err != nil {
			t.Fatal(err)
		}
		req.URL.Scheme, req.URL.Host = origin.Scheme, origin.Host
		req.RequestURI = ""
		response, err := h.Client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		for name, values := range response.Header {
			rec.Header()[name] = values
		}
		rec.WriteHeader(response.StatusCode)
		_, err = io.Copy(rec, response.Body)
		response.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatalf("unsupported isolation request target %T", target)
	}
	for _, check := range checks {
		check(rec)
	}
	if rec.Code != want {
		t.Fatalf("%s %s: status=%d want=%d body=%s", method, path, rec.Code, want, rec.Body.String())
	}
	req.Body = io.NopCloser(bytes.NewReader(body))
	contract.Default(t).RequireRecorded(t, req, rec)
	return rec
}

func jsonBody(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func createIsolationCashAccount(t *testing.T, f *e2e.Scenario, service *cash.Service, company e2e.Company, name string) cash.CommandReceipt {
	t.Helper()
	// The company's own base currency keeps a legitimate response from carrying the other company's currency sentinel.
	currency := company.Details.BaseCurrency
	command := cash.CreateAccountCommand{RequestID: uuid.New(), Name: name, Type: "bank", Currency: currency,
		OpeningBalance: cash.Money{AmountCents: 100, Currency: currency}, OpeningDate: time.Now().UTC().Format("2006-01-02")}
	receipt, err := service.CreateAccount(context.Background(), company.Users["admin"].Principal, command, audit.Entry{})
	if err != nil || receipt.AccountID == nil || receipt.OperationID == nil {
		t.Fatalf("create isolation cash account for %s: receipt=%+v err=%v", company.ID, receipt, err)
	}
	return receipt
}

// Only T-B801 supplies a counter. Other tests reuse the same assertions without
// contributing to its report; no global state or extra connection is involved.
type isolationCount struct{ detections, sentinelChecks, stateChecks int }

func counterFor(counters []*isolationCount) *isolationCount {
	if len(counters) == 0 {
		return nil
	}
	return counters[0]
}
func (c *isolationCount) verify(t *testing.T, isolated bool, format string, args ...any) {
	t.Helper()
	if c != nil {
		c.stateChecks++
	}
	c.check(t, isolated, format, args...)
}
func (c *isolationCount) verifySentinel(t *testing.T, isolated bool, format string, args ...any) {
	t.Helper()
	if c != nil {
		c.sentinelChecks++
	}
	c.check(t, isolated, format, args...)
}
func (c *isolationCount) check(t *testing.T, isolated bool, format string, args ...any) {
	t.Helper()
	if !isolated {
		if c != nil {
			c.detections++
		}
		t.Errorf(format, args...)
	}
}
func (c *isolationCount) report(covered, total int) string {
	return fmt.Sprintf("Isolation: covered routes=%d/%d; cross-company accesses=%d; sentinel_checks=%d; state_checks=%d", covered, total, c.detections, c.sentinelChecks, c.stateChecks)
}

func assertUnchanged(t *testing.T, f *e2e.Scenario, id uuid.UUID, before map[string]string, counters ...*isolationCount) {
	t.Helper()
	after := f.Snapshot(t, id)
	for table, want := range before {
		counterFor(counters).verify(t, after[table] == want, "company %s changed %s across isolation boundary\nbefore=%s\nafter=%s", id, table, want, after[table])
	}
}
func assertChanged(t *testing.T, f *e2e.Scenario, id uuid.UUID, before map[string]string, tables ...string) {
	t.Helper()
	after := f.Snapshot(t, id)
	for _, table := range tables {
		if after[table] == before[table] {
			t.Errorf("%s: expected observable change in %s", id, table)
		}
	}
}

// Sentinels are independent of the response schema. Only the public catalog's template
// code is exempt; all other company data is forbidden in every body and header.
func companySentinels(c e2e.Company, catalog bool) []string {
	values := []string{c.ID.String(), c.Details.Name, c.Details.Timezone, c.Details.BaseCurrency,
		c.Details.CreatedAt.Format(time.RFC3339Nano), c.Details.UpdatedAt.Format(time.RFC3339Nano),
		c.LogoKey, c.ETag, strings.Trim(c.ETag, `"`), c.Reset, c.Verification, c.Invitation, c.Suffix}
	if !catalog {
		values = append(values, c.Details.IndustryTemplateCode)
	}
	for _, v := range []*string{c.Details.LegalName, c.Details.TaxID, c.Details.Address, c.Details.Phone, c.Details.Email} {
		if v != nil {
			values = append(values, *v)
		}
	}
	for _, u := range c.Users {
		values = append(values, u.ID.String(), u.Email, u.Name)
		if u.Cookie != nil {
			values = append(values, u.Cookie.Value)
		}
	}
	unique := map[string]bool{}
	for _, value := range values {
		if value != "" {
			unique[value] = true
		}
	}
	values = values[:0]
	for value := range unique {
		values = append(values, value)
	}
	sort.Strings(values)
	return values
}

type sentinelCheck struct {
	location, value string
	found           bool
}

// Values shorter than eight bytes require both base64url/UUID word boundaries.
func containsSentinel(data, value []byte) bool {
	if len(value) >= 8 {
		return bytes.Contains(data, value)
	}
	word := func(b byte) bool {
		return b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z' || b >= '0' && b <= '9' || b == '_' || b == '-'
	}
	for start := 0; start <= len(data)-len(value); {
		i := bytes.Index(data[start:], value)
		if i < 0 {
			return false
		}
		i += start
		end := i + len(value)
		if (i == 0 || !word(data[i-1])) && (end == len(data) || !word(data[end])) {
			return true
		}
		start = i + 1
	}
	return false
}

func responseSentinelChecks(rec *httptest.ResponseRecorder, c e2e.Company, catalog bool) []sentinelCheck {
	type part struct {
		location string
		data     []byte
	}
	parts := []part{{"raw body", rec.Body.Bytes()}}
	names := make([]string, 0, len(rec.Header()))
	for name := range rec.Header() {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		parts = append(parts, part{"header name " + name, []byte(name)})
		for _, value := range rec.Header()[name] {
			parts = append(parts, part{"header value " + name, []byte(value)})
		}
	}
	var checks []sentinelCheck
	for _, value := range companySentinels(c, catalog) {
		for _, p := range parts {
			checks = append(checks, sentinelCheck{p.location, value, containsSentinel(p.data, []byte(value))})
		}
	}
	return checks
}

func assertNoCompanyResponseData(t *testing.T, rec *httptest.ResponseRecorder, c e2e.Company, catalog bool, counters ...*isolationCount) {
	t.Helper()
	for _, check := range responseSentinelChecks(rec, c, catalog) {
		counterFor(counters).verifySentinel(t, !check.found, "cross-company data in %s: %q", check.location, check.value)
	}
}

func assertNoCompanyData(t *testing.T, body []byte, c e2e.Company) {
	t.Helper()
	rec := httptest.NewRecorder()
	rec.Body.Write(body)
	assertNoCompanyResponseData(t, rec, c, false)
}

// T-B801: the sentinels the isolation matrix looks for in responses are detected when present.
func TestIsolationResponseSentinels(t *testing.T) {
	c := e2e.Company{Suffix: "foreign-suffix", Reset: "raw-reset", Verification: "raw-verification", Invitation: "raw-invitation",
		ETag: `"018fdcca-06d0-7b20-8c58-0842a9900239"`, Users: map[string]e2e.User{"operator": {Cookie: &http.Cookie{Value: "raw-cookie"}}}}
	c.Details.IndustryTemplateCode = "foreign-template"
	for _, tc := range []struct {
		name, header, value string
		status              int
	}{
		{"body", "", c.Reset, 200}, {"header-value", "Location", c.Verification, 202},
		{"header-name", "X-" + c.Invitation, "safe", 204}, {"cookie", "Set-Cookie", c.Users["operator"].Cookie.Value, 204},
		{"unquoted-logo", "ETag", strings.Trim(c.ETag, `"`), 304}, {"suffix", "", c.Suffix, 404},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			if tc.header == "" {
				rec.Body.WriteString(tc.value)
			} else {
				rec.Header()[tc.header] = []string{tc.value}
			}
			rec.WriteHeader(tc.status)
			found := 0
			for _, check := range responseSentinelChecks(rec, c, false) {
				if check.found {
					found++
				}
			}
			if found != 1 {
				t.Fatalf("detections=%d want=1", found)
			}
		})
	}
	if len(c.Suffix) < 8 {
		t.Fatal("fixture suffix must contain at least 8 bytes")
	}
	fixture := e2e.New(t, pgtest.AppPool(t))
	if len(fixture.A.Suffix) < 8 || len(fixture.B.Suffix) < 8 {
		t.Fatal("real fixture suffix must contain at least 8 bytes")
	}
	c.Details.BaseCurrency = "ARS"
	for _, tc := range []struct {
		name, header, value string
		want                bool
	}{
		{"short-json", "", `{"currency":"ARS"}`, true},
		{"short-header", "X-Currency", "ARS", true},
		{"short-list", "X-Currency", "ARS, USD", true},
		{"short-spaces", "", "texto ARS texto", true},
		{"short-cookie", "Set-Cookie", "token=Z0_ARS-zzz", false},
		{"short-left", "", "xARS", false},
		{"short-right", "", "ARSx", false},
		{"short-left-digit", "", "1ARS", false},
		{"short-right-digit", "", "ARS2", false},
		{"short-underscore", "", "ARS_", false},
		{"short-dash", "", "-ARS", false},
		{"suffix-in-text", "", "prefix" + c.Suffix + "tail", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			if tc.header == "" {
				rec.Body.WriteString(tc.value)
			} else {
				rec.Header().Set(tc.header, tc.value)
			}
			found := false
			for _, check := range responseSentinelChecks(rec, c, false) {
				found = found || check.found
			}
			if found != tc.want {
				t.Fatalf("found=%v want=%v", found, tc.want)
			}
		})
	}
	rec := httptest.NewRecorder()
	rec.Body.WriteString(c.Details.IndustryTemplateCode)
	for _, check := range responseSentinelChecks(rec, c, true) {
		if check.found {
			t.Fatalf("catalog exception: %+v", check)
		}
	}
	rec.Header().Set("Location", c.Reset)
	found := false
	for _, check := range responseSentinelChecks(rec, c, true) {
		found = found || check.found
	}
	if !found {
		t.Fatal("catalog exception also hid a forbidden token")
	}
}

// T-B801 (SC-002): no request from one company reads or changes another company's data on any route.
func TestIsolationHTTPMatrix(t *testing.T) {
	counts := &isolationCount{}
	covered, total := 0, 0
	t.Cleanup(func() {
		t.Log(counts.report(covered, total))
		if counts.detections != 0 {
			t.Errorf("detected %d cross-company isolation violations", counts.detections)
		}
		if counts.sentinelChecks == 0 || counts.stateChecks == 0 {
			t.Error("sentinel_checks and state_checks must both be positive")
		}
	})
	total = routeCoverage(t, app.BuildAPIRouter(nil, nil, nil, nil, nil, nil, clock.Real{}, slog.New(slog.NewTextHandler(io.Discard, nil)), (*cash.Service)(nil), nil))
	keys := make([]string, 0, len(isolationCases))
	for k := range isolationCases {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		t.Run(key, func(t *testing.T) {
			f := newCashScenario(t)
			cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
			ledgerService := ledger.NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
			api := app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, cashService, ledgerService)

			h := isolationRoot(t, f, api)
			parts := strings.SplitN(key, " ", 2)
			method, path := parts[0], parts[1]
			aBefore, bBefore := f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
			foreignCompany := f.B
			switch isolationCases[key] {
			case "login", "reset_request", "reset_confirm", "verification_confirm", "invitation_preview", "invitation_accept":
				foreignCompany = f.A
			}
			checkResponse := func(rec *httptest.ResponseRecorder) {
				assertNoCompanyResponseData(t, rec, foreignCompany, isolationCases[key] == "catalog", counts)
			}
			call := func(path, ct string, body []byte, etag string, want int) *httptest.ResponseRecorder {
				return isolationRequest(t, h, context.Background(), f.A.Users["admin"].Cookie, method, path, ct, body, etag, want, func(rec *httptest.ResponseRecorder) {
					checkResponse(rec)
					if isolationCases[key] == "logo_read" && want == 200 {
						counts.verify(t, rec.Code == 200 && bytes.Equal(rec.Body.Bytes(), f.A.Logo) && rec.Header().Get("ETag") == f.A.ETag, "wrong company logo/ETag: status=%d ETag=%s", rec.Code, rec.Header().Get("ETag"))
					}
				})
			}
			switch isolationCases[key] {
			case "cash_options", "cash_operation_read", "cash_movements", "cash_account_create", "cash_accounts_read", "cash_account_read", "cash_void", "cash_account_guard", "cash_operation_guard", "cash_financial_guard":
				own := createIsolationCashAccount(t, f, cashService, f.A, "Isolation A")
				foreign := createIsolationCashAccount(t, f, cashService, f.B, "Isolation B")
				aBefore, bBefore = f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
				switch isolationCases[key] {
				case "cash_options", "cash_accounts_read":
					rec := call(path, "", nil, "", 200)
					counts.verifySentinel(t, !bytes.Contains(rec.Body.Bytes(), []byte(foreign.AccountID.String())), "foreign cash account in %s response", key)
				case "cash_operation_read":
					ownPath := strings.ReplaceAll(path, "{operationId}", own.OperationID.String())
					isolationRequest(t, h, context.Background(), f.A.Users["admin"].Cookie, method, ownPath, "", nil, "", 200, checkResponse)
					foreignPath := strings.ReplaceAll(path, "{operationId}", foreign.OperationID.String())
					isolationRequest(t, h, context.Background(), f.A.Users["admin"].Cookie, method, foreignPath, "", nil, "", 404, checkResponse)
				case "cash_movements", "cash_account_read":
					ownPath := strings.ReplaceAll(path, "{accountId}", own.AccountID.String())
					isolationRequest(t, h, context.Background(), f.A.Users["admin"].Cookie, method, ownPath, "", nil, "", 200, checkResponse)
					foreignPath := strings.ReplaceAll(path, "{accountId}", foreign.AccountID.String())
					isolationRequest(t, h, context.Background(), f.A.Users["admin"].Cookie, method, foreignPath, "", nil, "", 404, checkResponse)
				case "cash_account_create":
					payload := cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Isolation API account", Type: "bank", Currency: "ARS",
						OpeningBalance: cash.Money{AmountCents: 0, Currency: "ARS"}, OpeningDate: time.Now().UTC().Format("2006-01-02")}
					call(path, "application/json", jsonBody(payload), "", 201)
					assertUnchanged(t, f, f.B.ID, bBefore, counts)
				case "cash_void":
					foreignVoidPath := strings.ReplaceAll(path, "{operationId}", foreign.OperationID.String())
					foreignPayload := cash.VoidCommand{RequestID: uuid.New(), Reason: "cross-company isolation test"}
					isolationRequest(t, h, context.Background(), f.A.Users["admin"].Cookie, method, foreignVoidPath, "application/json", jsonBody(foreignPayload), "", 404, checkResponse)
					assertUnchanged(t, f, f.B.ID, bBefore, counts)
					voidPath := strings.ReplaceAll(path, "{operationId}", own.OperationID.String())
					payload := cash.VoidCommand{RequestID: uuid.New(), Reason: "isolation test"}
					isolationRequest(t, h, context.Background(), f.A.Users["admin"].Cookie, method, voidPath, "application/json", jsonBody(payload), "", 200, checkResponse)
					assertUnchanged(t, f, f.B.ID, bBefore, counts)
				case "cash_account_guard":
					ownPath := strings.ReplaceAll(path, "{accountId}", own.AccountID.String())
					foreignPath := strings.ReplaceAll(path, "{accountId}", foreign.AccountID.String())
					wantOwn := 409
					requestID := uuid.New()
					var payload any = cash.RevisionCommand{RequestID: requestID, ExpectedRevision: 1}
					switch {
					case method == http.MethodPatch:
						wantOwn = 200
						payload = cash.AccountUpdateCommand{RequestID: requestID, ExpectedRevision: 1, Name: stringPointer("Renamed through HTTP")}
					case strings.HasSuffix(path, "/restore"):
						wantOwn = 200
					case strings.HasSuffix(path, "/opening"):
						payload = cash.OpeningCommand{RequestID: requestID, ExpectedRevision: 1, Balance: cash.Money{AmountCents: 10, Currency: f.A.Details.BaseCurrency}, EffectiveOn: time.Now().UTC().Format("2006-01-02")}
					}
					isolationRequest(t, h, context.Background(), f.A.Users["admin"].Cookie, method, ownPath, "application/json", jsonBody(payload), "", wantOwn, checkResponse)
					// A fresh request_id: reusing the own one would answer 409 before ownership is looked at.
					foreignPayload := bytes.Replace(jsonBody(payload), []byte(requestID.String()), []byte(uuid.NewString()), 1)
					isolationRequest(t, h, context.Background(), f.A.Users["admin"].Cookie, method, foreignPath, "application/json", foreignPayload, "", 404, checkResponse)
					if wantOwn == 409 {
						assertUnchanged(t, f, f.A.ID, aBefore, counts)
					}
					assertUnchanged(t, f, f.B.ID, bBefore, counts)
				case "cash_operation_guard":
					ownPath := strings.ReplaceAll(path, "{operationId}", own.OperationID.String())
					ownPath = strings.ReplaceAll(ownPath, "{attachmentId}", uuid.NewString())
					foreignPath := strings.ReplaceAll(path, "{operationId}", foreign.OperationID.String())
					foreignPath = strings.ReplaceAll(foreignPath, "{attachmentId}", uuid.NewString())
					isolationRequest(t, h, context.Background(), f.A.Users["admin"].Cookie, method, ownPath, "application/json", []byte(`{}`), "", 409, checkResponse)
					isolationRequest(t, h, context.Background(), f.A.Users["admin"].Cookie, method, foreignPath, "application/json", []byte(`{}`), "", 404, checkResponse)
					assertUnchanged(t, f, f.A.ID, aBefore, counts)
					assertUnchanged(t, f, f.B.ID, bBefore, counts)
				case "cash_financial_guard":
					if path == "/api/v1/cash-transfers" {
						destination := createIsolationCashAccount(t, f, cashService, f.A, "Isolation destination")
						payload := cash.TransferCommand{RequestID: uuid.New(), EffectiveOn: time.Now().UTC().Format("2006-01-02"), SourceAccountID: *own.AccountID, DestinationAccountID: *destination.AccountID,
							SourceAmount: cash.Money{AmountCents: 1, Currency: f.A.Details.BaseCurrency}, DestinationAmount: cash.Money{AmountCents: 1, Currency: f.A.Details.BaseCurrency}}
						beforeTransfer := f.Snapshot(t, f.A.ID)
						call(path, "application/json", jsonBody(payload), "", 201)
						aAfterTransfer := f.Snapshot(t, f.A.ID)
						counts.verify(t, aAfterTransfer["audit_log"] != beforeTransfer["audit_log"], "successful own transfer did not persist for company A")
						for _, wrong := range []cash.TransferCommand{
							{RequestID: uuid.New(), EffectiveOn: payload.EffectiveOn, SourceAccountID: *foreign.AccountID, DestinationAccountID: *destination.AccountID, SourceAmount: payload.SourceAmount, DestinationAmount: payload.DestinationAmount},
							{RequestID: uuid.New(), EffectiveOn: payload.EffectiveOn, SourceAccountID: *own.AccountID, DestinationAccountID: *foreign.AccountID, SourceAmount: payload.SourceAmount, DestinationAmount: payload.DestinationAmount},
						} {
							call(path, "application/json", jsonBody(wrong), "", 404)
						}
						assertUnchanged(t, f, f.A.ID, aAfterTransfer, counts)
						assertUnchanged(t, f, f.B.ID, bBefore, counts)
						break
					}
					categoryType := "expense"
					if path == "/api/v1/cash-incomes" {
						categoryType = "income"
					}
					var categoryID uuid.UUID
					if err := f.Runner.InTenantTx(context.Background(), f.A.ID, func(ctx context.Context, tx db.Tx) error {
						return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Isolation direct category','`+categoryType+`') RETURNING id`, f.A.ID).Scan(&categoryID)
					}); err != nil {
						t.Fatal(err)
					}
					// The category is part of request setup, so take A's unchanged baseline after it exists.
					aBefore = f.Snapshot(t, f.A.ID)
					payload := []byte(`{"request_id":"` + uuid.NewString() + `","effective_on":"` + time.Now().UTC().Format("2006-01-02") + `","account_id":"` + own.AccountID.String() + `","amount":{"amount_cents":1,"currency":"ARS"},"category_id":"` + categoryID.String() + `","description":"isolation guard"}`)
					call(path, "application/json", payload, "", 201)
					aAfter := f.Snapshot(t, f.A.ID)
					counts.verify(t, aAfter["audit_log"] != aBefore["audit_log"],
						"%s: successful direct movement did not record its expected audit event", path)
					assertUnchanged(t, f, f.B.ID, bBefore, counts)
				}
			case "foreign_id":
				if !strings.Contains(path, "{userId}") {
					t.Fatalf("%s: user-id isolation case requires {userId}; other resources need their own case", key)
				}
				// RequestID is server-generated. Reuse one genuine request context for both API calls,
				// so every byte (including instance) is compared without stripping/rewriting the body.
				// DD-48: reactivate has an IP quota, so the router needs the client address that the
				// common middleware sets in production.
				withIP := httpx.ClientIP(nil, f.Logger)(api)
				httpx.RequestID(http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
					var payload []byte
					ct := ""
					if method == "PUT" {
						payload = []byte(`{"role":"operator"}`)
						ct = "application/json"
					}
					missing := isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, strings.ReplaceAll(path, "{userId}", uuid.NewString()), ct, payload, "", 404, checkResponse)
					for _, state := range []string{"admin", "operator", "invited", "disabled_password", "disabled_no_password"} {
						foreign := isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, strings.ReplaceAll(path, "{userId}", f.B.Users[state].ID.String()), ct, payload, "", 404, checkResponse)
						counts.verify(t, bytes.Equal(missing.Body.Bytes(), foreign.Body.Bytes()), "%s: foreign 404 differs byte for byte from absent id: %s != %s", state, foreign.Body.String(), missing.Body.String())
						counts.verify(t, reflect.DeepEqual(missing.Header(), foreign.Header()), "%s: foreign 404 headers differ from absent id: %v != %v", state, foreign.Header(), missing.Header())
						assertUnchanged(t, f, f.B.ID, bBefore, counts)
					}
				})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
			case "stage_create":
				rec := call(path, "application/json", []byte(`{"name":"Instalación","type":"open","color":"teal"}`), "", 201)
				var created struct{ ID uuid.UUID }
				if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
					t.Fatal(err)
				}
				own, err := f.Settings.ListStages(context.Background(), f.A.Users["admin"].Principal)
				if err != nil || len(own) != 6 || own[5].ID != created.ID {
					t.Fatalf("stage not created in company A: %v %v", own, err)
				}
				assertChanged(t, f, f.A.ID, aBefore, "stages", "audit_log")
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "foreign_stage_id":
				if !strings.Contains(path, "{stageId}") {
					t.Fatalf("%s: stage-id isolation case requires {stageId}", key)
				}
				var payload []byte
				ct := ""
				switch method {
				case "PATCH":
					payload, ct = []byte(`{"name":"Otra"}`), "application/json"
				case "POST":
					payload, ct = []byte(`{"position":1}`), "application/json"
				}
				// Same request context for every call, as in foreign_id: the 404 must match byte for byte.
				withIP := httpx.ClientIP(nil, f.Logger)(api)
				httpx.RequestID(http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
					missing := isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, strings.ReplaceAll(path, "{stageId}", uuid.NewString()), ct, payload, "", 404, checkResponse)
					foreign, err := f.Settings.ListStages(context.Background(), f.B.Users["admin"].Principal)
					if err != nil || len(foreign) == 0 {
						t.Fatalf("stages of B: %v %v", foreign, err)
					}
					for _, stage := range foreign {
						rec := isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, strings.ReplaceAll(path, "{stageId}", stage.ID.String()), ct, payload, "", 404, checkResponse)
						counts.verify(t, bytes.Equal(missing.Body.Bytes(), rec.Body.Bytes()), "foreign stage 404 differs byte for byte from absent id: %s != %s", rec.Body.String(), missing.Body.String())
						counts.verify(t, reflect.DeepEqual(missing.Header(), rec.Header()), "foreign stage 404 headers differ from absent id: %v != %v", rec.Header(), missing.Header())
						assertUnchanged(t, f, f.B.ID, bBefore, counts)
					}
				})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
			case "category_create":
				rec := call(path, "application/json", []byte(`{"name":"Combustible","type":"expense"}`), "", 201)
				var created struct{ ID uuid.UUID }
				if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
					t.Fatal(err)
				}
				own, err := f.Settings.ListCategories(context.Background(), f.A.Users["admin"].Principal, settings.CategoryFilter{})
				found := false
				for _, c := range own {
					found = found || c.ID == created.ID
				}
				if err != nil || !found {
					t.Fatalf("category not created in company A: %v %v", own, err)
				}
				assertChanged(t, f, f.A.ID, aBefore, "categories", "audit_log")
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "foreign_category_id":
				if !strings.Contains(path, "{categoryId}") {
					t.Fatalf("%s: category-id isolation case requires {categoryId}", key)
				}
				var payload []byte
				ct := ""
				if method == "PATCH" {
					payload, ct = []byte(`{"name":"Otra"}`), "application/json"
				}
				// Same request context for every call, as in foreign_id: the 404 must match byte for byte.
				withIP := httpx.ClientIP(nil, f.Logger)(api)
				httpx.RequestID(http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
					missing := isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, strings.ReplaceAll(path, "{categoryId}", uuid.NewString()), ct, payload, "", 404, checkResponse)
					foreign, err := f.Settings.ListCategories(context.Background(), f.B.Users["admin"].Principal, settings.CategoryFilter{IncludeArchived: true})
					if err != nil || len(foreign) == 0 {
						t.Fatalf("categories of B: %v %v", foreign, err)
					}
					for _, category := range foreign {
						rec := isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, strings.ReplaceAll(path, "{categoryId}", category.ID.String()), ct, payload, "", 404, checkResponse)
						counts.verify(t, bytes.Equal(missing.Body.Bytes(), rec.Body.Bytes()), "foreign category 404 differs byte for byte from absent id: %s != %s", rec.Body.String(), missing.Body.String())
						counts.verify(t, reflect.DeepEqual(missing.Header(), rec.Header()), "foreign category 404 headers differ from absent id: %v != %v", rec.Header(), missing.Header())
						assertUnchanged(t, f, f.B.ID, bBefore, counts)
					}
				})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
			case "catalog_item_list":
				// Company A brings no catalog of its own ("generic"), B does: A needs an item to be told apart from B's.
				own, err := f.Settings.CreateCatalogItem(context.Background(), f.A.Users["admin"].Principal, settings.NewCatalogItem{Name: "Portón corredizo", Unit: "unit"}, settings.RequestMeta{})
				if err != nil {
					t.Fatal(err)
				}
				aBefore = f.Snapshot(t, f.A.ID)
				rec := call(path, "", nil, "", 200)
				counts.verifySentinel(t, bytes.Contains(rec.Body.Bytes(), []byte(own.ID.String())), "own catalog item missing")
				assertCatalogItemsBelongTo(t, rec, f, f.B, counts)
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "catalog_item_create":
				rec := call(path, "application/json", []byte(`{"name":"Portón corredizo","unit":"unit"}`), "", 201)
				var created struct{ ID uuid.UUID }
				if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
					t.Fatal(err)
				}
				own, err := f.Settings.GetCatalogItem(context.Background(), f.A.Users["admin"].Principal, created.ID)
				if err != nil || own.Name != "Portón corredizo" {
					t.Fatalf("catalog item not created in company A: %v %v", own, err)
				}
				assertChanged(t, f, f.A.ID, aBefore, "catalog_items", "audit_log")
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "foreign_catalog_item_id":
				if !strings.Contains(path, "{catalogItemId}") {
					t.Fatalf("%s: catalog-item-id isolation case requires {catalogItemId}", key)
				}
				var payload []byte
				ct := ""
				if method == "PATCH" {
					payload, ct = []byte(`{"name":"Otra"}`), "application/json"
				}
				// Same request context for every call, as in foreign_id: the 404 must match byte for byte.
				withIP := httpx.ClientIP(nil, f.Logger)(api)
				httpx.RequestID(http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
					missing := isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, strings.ReplaceAll(path, "{catalogItemId}", uuid.NewString()), ct, payload, "", 404, checkResponse)
					foreign, err := f.Settings.ListCatalogItems(context.Background(), f.B.Users["admin"].Principal, true)
					if err != nil || len(foreign) == 0 {
						t.Fatalf("catalog of B: %v %v", foreign, err)
					}
					for _, item := range foreign {
						rec := isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, strings.ReplaceAll(path, "{catalogItemId}", item.ID.String()), ct, payload, "", 404, checkResponse)
						counts.verify(t, bytes.Equal(missing.Body.Bytes(), rec.Body.Bytes()), "foreign catalog item 404 differs byte for byte from absent id: %s != %s", rec.Body.String(), missing.Body.String())
						counts.verify(t, reflect.DeepEqual(missing.Header(), rec.Header()), "foreign catalog item 404 headers differ from absent id: %v != %v", rec.Header(), missing.Header())
						assertUnchanged(t, f, f.B.ID, bBefore, counts)
					}
				})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
			case "project_list":
				// T-004-B104 (004/INV-4): B has a project that matches every term A searches for.
				ownCustomer, foreignCustomer := createPartyAs(t, f, f.A, "Cliente propio", "11 4567-8901"), createPartyAs(t, f, f.B, "Cliente ajeno", "11 4567-8902")
				own := createProjectAs(t, f, f.A, ownCustomer.ID, "Casa propia")
				foreign := createProjectAs(t, f, f.B, foreignCustomer.ID, "Casa ajena")
				aBefore, bBefore = f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
				for _, query := range []string{"", "?q=casa", "?q=P-0001", "?status=open&archived=include", "?customer_id=" + foreignCustomer.ID.String(), "?stage_id=" + foreign.Stage.ID.String()} {
					rec := call(path+query, "", nil, "", 200)
					if query == "" || query == "?q=casa" || query == "?q=P-0001" {
						counts.verifySentinel(t, bytes.Contains(rec.Body.Bytes(), []byte(own.ID.String())), "own project missing from %q", query)
					}
					counts.verifySentinel(t, !bytes.Contains(rec.Body.Bytes(), []byte(foreign.ID.String())) && !bytes.Contains(rec.Body.Bytes(), []byte("ajena")) &&
						!bytes.Contains(rec.Body.Bytes(), []byte(foreignCustomer.ID.String())), "project of B listed for %q: %s", query, rec.Body.String())
				}
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "project_create":
				// T-004-B104 (004/INV-3, INV-4): the project is created in A; a customer of B is a 404 that writes nothing.
				ownCustomer, foreignCustomer := createPartyAs(t, f, f.A, "Cliente propio", "11 4567-8901"), createPartyAs(t, f, f.B, "Cliente ajeno", "11 4567-8902")
				aBefore, bBefore = f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
				call(path, "application/json", []byte(`{"request_id":"`+uuid.NewString()+`","name":"Casa","customer_id":"`+foreignCustomer.ID.String()+`","currency":"ARS"}`), "", 404)
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
				rec := call(path, "application/json", []byte(`{"request_id":"`+uuid.NewString()+`","name":"Casa","customer_id":"`+ownCustomer.ID.String()+`","currency":"ARS"}`), "", 201)
				var created struct{ Project struct{ ID uuid.UUID } }
				if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
					t.Fatal(err)
				}
				own, err := f.Projects.Get(context.Background(), f.A.Users["admin"].Principal, created.Project.ID)
				if err != nil || own.Name != "Casa" || own.Number != 1 {
					t.Fatalf("project not created in company A: %+v %v", own, err)
				}
				assertChanged(t, f, f.A.ID, aBefore, "projects", "project_counters", "project_stage_changes", "audit_log")
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "project_unavailable":
				// T-004-B106 (004/FR-012): a financial route with no provider answers 409 and writes nothing in either company.
				call(path, "application/json", []byte(`{}`), "", 409)
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "foreign_project_id":
				if !strings.Contains(path, "{projectId}") {
					t.Fatalf("%s: project-id isolation case requires {projectId}", key)
				}
				// T-004-B601 (004/INV-1, INV-15, FR-012): B's project has an address, a description, a note and a file, and none of
				// their values, the key or the digest of the file, nor the names of B's project and customer, is in any answer.
				foreign := foreignProjectWithContent(t, f, f.B)
				own := createProjectAs(t, f, f.A, createPartyAs(t, f, f.A, "Cliente propio", "11 4567-8901").ID, "Casa propia")
				template := path
				path = strings.ReplaceAll(strings.ReplaceAll(path, "{adjustmentId}", uuid.NewString()), "{attachmentId}", uuid.NewString())
				aBefore, bBefore = f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
				checkProject := func(rec *httptest.ResponseRecorder) {
					checkResponse(rec)
					assertNoValuesInResponse(t, rec, foreign.sentinels, counts)
				}
				var payload []byte
				ct := ""
				if method == "POST" || method == "PUT" || method == "PATCH" {
					payload, ct = []byte(`{}`), "application/json"
				}
				// Same request context for every call: the 404 of another company's project must match, byte for byte, the one
				// of an id that does not exist, and a malformed id is the same 404. Permission came first (admin has it).
				withIP := httpx.ClientIP(nil, f.Logger)(api)
				httpx.RequestID(http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
					missing := isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, strings.ReplaceAll(path, "{projectId}", uuid.NewString()), ct, payload, "", 404, checkProject)
					for _, id := range []string{foreign.project.String(), "no-uuid"} {
						rec := isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, strings.ReplaceAll(path, "{projectId}", id), ct, payload, "", 404, checkProject)
						counts.verify(t, bytes.Equal(missing.Body.Bytes(), rec.Body.Bytes()), "foreign project 404 differs byte for byte from absent id: %s != %s", rec.Body.String(), missing.Body.String())
						counts.verify(t, reflect.DeepEqual(missing.Header(), rec.Header()), "foreign project 404 headers differ from absent id: %v != %v", rec.Header(), missing.Header())
						assertUnchanged(t, f, f.B.ID, bBefore, counts)
					}
					// T-004-B601 (004/INV-1, INV-14): a parent of A with a child of B is the 404 of a child that does not exist; B's
					// file is neither read nor retired through A's project.
					if strings.Contains(template, "{attachmentId}") {
						ownPath := strings.ReplaceAll(template, "{projectId}", own.ID.String())
						absent := isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, strings.ReplaceAll(ownPath, "{attachmentId}", uuid.NewString()), ct, payload, "", 404, checkProject)
						crossed := isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, strings.ReplaceAll(ownPath, "{attachmentId}", foreign.attachment.String()), ct, payload, "", 404, checkProject)
						counts.verify(t, bytes.Equal(absent.Body.Bytes(), crossed.Body.Bytes()), "a file of B under A's project differs byte for byte from an absent file: %s != %s", crossed.Body.String(), absent.Body.String())
						counts.verify(t, reflect.DeepEqual(absent.Header(), crossed.Header()), "a file of B under A's project: headers differ from an absent file: %v != %v", crossed.Header(), absent.Header())
						assertUnchanged(t, f, f.B.ID, bBefore, counts)
					}
				})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
			case "foreign_quote_id":
				if !strings.Contains(path, "{quoteId}") {
					t.Fatalf("%s: quote-id isolation case requires {quoteId}", key)
				}
				// T-005-B101 (005/INV-1, INV-9): B's quote is the 404 of a quote that does not exist, byte for byte, and its title is in
				// no answer; nothing of A or B changes.
				foreign := createQuoteAs(t, f, f.B, "Propuesta ajena reservada")
				if strings.HasSuffix(path, "/pdf") || strings.HasSuffix(path, "/share") || strings.HasSuffix(path, "/revoke-link") {
					sendQuoteAs(t, f, f.B, foreign) // there is a PDF and a link to leak
				}
				aBefore, bBefore = f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
				checkQuote := func(rec *httptest.ResponseRecorder) {
					checkResponse(rec)
					counts.verifySentinel(t, !bytes.Contains(rec.Body.Bytes(), []byte("ajena reservada")), "B's quote title in an answer: %s", rec.Body.String())
				}
				var payload []byte
				ct := ""
				if method == "POST" || method == "PUT" {
					// T-005-B204: a body that is not valid still gets the 404 of the quote first (005/plan §8.1).
					payload, ct = []byte(`{}`), "application/json"
				}
				withIP := httpx.ClientIP(nil, f.Logger)(api)
				httpx.RequestID(http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
					missing := isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, strings.ReplaceAll(path, "{quoteId}", uuid.NewString()), ct, payload, "", 404, checkQuote)
					for _, id := range []string{foreign.ID.String(), "no-uuid"} {
						rec := isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, strings.ReplaceAll(path, "{quoteId}", id), ct, payload, "", 404, checkQuote)
						counts.verify(t, bytes.Equal(missing.Body.Bytes(), rec.Body.Bytes()), "foreign quote 404 differs byte for byte from absent id: %s != %s", rec.Body.String(), missing.Body.String())
						counts.verify(t, reflect.DeepEqual(missing.Header(), rec.Header()), "foreign quote 404 headers differ from absent id: %v != %v", rec.Header(), missing.Header())
						assertUnchanged(t, f, f.B.ID, bBefore, counts)
					}
				})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
			case "public_quote_link":
				// T-005-B501 (005/FR-014, ADR-039, INV-15): the signature ties the company and the link: with the session of A, no mix of an
				// address of A and one of B opens anything, every refusal is the one of an address nobody made, and each link gives its own PDF.
				own, foreign := createQuoteAs(t, f, f.A, "Propuesta propia"), createQuoteAs(t, f, f.B, "Propuesta ajena reservada")
				sendQuoteAs(t, f, f.A, own)
				sendQuoteAs(t, f, f.B, foreign)
				a, b := strings.Split(publicPathAs(t, f, f.A, own.ID), "/"), strings.Split(publicPathAs(t, f, f.B, foreign.ID), "/")
				aBefore, bBefore = f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
				with := func(tenantID, linkID, signature string) string {
					return strings.NewReplacer("{tenantId}", tenantID, "{linkId}", linkID, "{signature}", signature).Replace(path)
				}
				withIP := httpx.ClientIP(nil, f.Logger)(api)
				httpx.RequestID(http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
					get := func(path string, want int) *httptest.ResponseRecorder {
						return isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, path, "", nil, "", want, checkResponse)
					}
					missing := get(with(uuid.NewString(), uuid.NewString(), "test.nobody"), 404)
					for name, crossed := range map[string]string{
						"the link of B with the signature of A": with(b[5], b[6], a[7]), "the link of B in A": with(a[5], b[6], b[7]),
						"the link of B in A, signed for A": with(a[5], b[6], a[7]), "the link of A in B": with(b[5], a[6], a[7]),
					} {
						rec := get(crossed, 404)
						counts.verify(t, bytes.Equal(missing.Body.Bytes(), rec.Body.Bytes()), "%s: the 404 differs byte for byte from an address nobody made: %s != %s", name, rec.Body.String(), missing.Body.String())
						counts.verify(t, reflect.DeepEqual(missing.Header(), rec.Header()), "%s: the headers of the 404 differ: %v != %v", name, rec.Header(), missing.Header())
					}
					for _, c := range []struct {
						address []string
						company e2e.Company
						quote   uuid.UUID
					}{{a, f.A, own.ID}, {b, f.B, foreign.ID}} {
						rec := get(strings.Join(c.address, "/"), 200)
						counts.verify(t, bytes.Equal(rec.Body.Bytes(), emittedPDF(t, f, c.company, c.quote)), "the link of company %s gave another PDF", c.company.ID)
					}
				})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "party_list":
				// B has a party that matches every term A searches for; A needs one of its own to be told apart from it.
				own := createPartyAs(t, f, f.A, "Perez propio", "11 4567-8901")
				foreign := createPartyAs(t, f, f.B, "Perez ajeno", "11 4567-8901")
				aBefore, bBefore = f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
				for _, query := range []string{"", "?q=perez", "?q=8901", "?include_archived=true"} {
					rec := call(path+query, "", nil, "", 200)
					counts.verifySentinel(t, bytes.Contains(rec.Body.Bytes(), []byte(own.ID.String())), "own party missing from %q", query)
					counts.verifySentinel(t, !bytes.Contains(rec.Body.Bytes(), []byte(foreign.ID.String())) && !bytes.Contains(rec.Body.Bytes(), []byte("ajeno")),
						"party of B listed for %q: %s", query, rec.Body.String())
				}
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "party_duplicates":
				// T-003-B503 (003/DD-9, INV-12 de 001): B has a party with the same phone, email and document; A asks about them
				// and finds only its own, and a query leaves both companies as they were.
				own := createPartyAs(t, f, f.A, "Perez propio", "11 4567-8901")
				foreign := createPartyAs(t, f, f.B, "Perez ajeno", "11 4567-8901")
				aBefore, bBefore = f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
				rec := call(path, "application/json", []byte(`{"phones":["011 15 4567-8901"],"email":"perez@example.test","tax_id":"12345678","exclude_party_id":"`+uuid.NewString()+`"}`), "", 200)
				counts.verifySentinel(t, bytes.Contains(rec.Body.Bytes(), []byte(own.ID.String())), "own party missing from the duplicates: %s", rec.Body.String())
				counts.verifySentinel(t, !bytes.Contains(rec.Body.Bytes(), []byte(foreign.ID.String())) && !bytes.Contains(rec.Body.Bytes(), []byte("ajeno")) &&
					bytes.Contains(rec.Body.Bytes(), []byte(`"hidden_match_count":0`)), "party of B in the duplicates: %s", rec.Body.String())
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "party_create":
				rec := call(path, "application/json", []byte(`{"name":"Juan Pérez","phones":[{"number":"11 4567-8901"}],"roles":["customer"]}`), "", 201)
				var created struct{ ID uuid.UUID }
				if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
					t.Fatal(err)
				}
				own, err := f.Parties.Get(context.Background(), f.A.Users["admin"].Principal, created.ID)
				if err != nil || own.Name != "Juan Pérez" {
					t.Fatalf("party not created in company A: %v %v", own, err)
				}
				assertChanged(t, f, f.A.ID, aBefore, "parties", "party_roles", "party_phones", "audit_log")
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "foreign_party_id":
				if !strings.Contains(path, "{partyId}") {
					t.Fatalf("%s: party-id isolation case requires {partyId}", key)
				}
				// T-003-B603: the role routes name a role as well; customer is one every party of B has, so the 404 is only
				// about the id.
				path = strings.ReplaceAll(path, "{role}", "customer")
				foreign := createPartyAs(t, f, f.B, "Perez ajeno", "11 4567-8901", party.RoleCustomer, party.RoleSupplier)
				aBefore, bBefore = f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
				var payload []byte
				ct := ""
				switch method {
				case "PATCH":
					payload, ct = []byte(`{"name":"Otra"}`), "application/json"
				case "PUT":
					payload, ct = []byte(`{}`), "application/json"
				}
				// Same request context for every call: the 404 of another company's party must match, byte for byte, the
				// one of an id that does not exist, and a malformed id is the same 404.
				withIP := httpx.ClientIP(nil, f.Logger)(api)
				httpx.RequestID(http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
					missing := isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, strings.ReplaceAll(path, "{partyId}", uuid.NewString()), ct, payload, "", 404, checkResponse)
					for _, id := range []string{foreign.ID.String(), "no-uuid"} {
						rec := isolationRequest(t, withIP, req.Context(), f.A.Users["admin"].Cookie, method, strings.ReplaceAll(path, "{partyId}", id), ct, payload, "", 404, checkResponse)
						counts.verify(t, bytes.Equal(missing.Body.Bytes(), rec.Body.Bytes()), "foreign party 404 differs byte for byte from absent id: %s != %s", rec.Body.String(), missing.Body.String())
						counts.verify(t, reflect.DeepEqual(missing.Header(), rec.Header()), "foreign party 404 headers differ from absent id: %v != %v", rec.Header(), missing.Header())
						assertUnchanged(t, f, f.B.ID, bBefore, counts)
					}
				})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
			case "labels_read", "quote_defaults_read":
				// These resources have no id: the sweep proves the answer is the company's own row and carries nothing of B's.
				needles, foreignLabels, foreignDefaults := foreignPreferences(t, f)
				aBefore, bBefore = f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
				rec := call(path, "", nil, "", 200)
				if isolationCases[key] == "labels_read" {
					own, err := f.Settings.GetLabels(context.Background(), f.A.Users["admin"].Principal)
					got := decodeLabels(t, rec)
					counts.verify(t, err == nil && got == labelsBodyOf(own) && got != foreignLabels, "labels read %+v, want company A's %+v", got, own)
				} else {
					own, err := f.Settings.GetQuoteDefaults(context.Background(), f.A.Users["admin"].Principal)
					got := decodeQuoteDefaults(t, rec)
					counts.verify(t, err == nil && reflect.DeepEqual(got, quoteDefaultsBodyOf(own)) && !reflect.DeepEqual(got, foreignDefaults), "quote defaults read %+v, want company A's %+v", got, own)
				}
				for _, needle := range needles {
					counts.verifySentinel(t, !bytes.Contains(rec.Body.Bytes(), []byte(needle)), "company B's %q in the answer", needle)
				}
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "labels_replace", "quote_defaults_replace":
				// No id to forge: whatever the body says, only company A's row is written and B's stays as it was.
				_, foreignLabels, foreignDefaults := foreignPreferences(t, f)
				aBefore, bBefore = f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
				if isolationCases[key] == "labels_replace" {
					sent := labelsBody{Project: entityLabelBody{"Obra", "Obras", "feminine"}, Customer: entityLabelBody{"Comitente", "Comitentes", "masculine"}, Quote: entityLabelBody{"Cotización", "Cotizaciones", "feminine"}}
					call(path, "application/json", []byte(labelsJSON(sent)), "", 200)
					own, err := f.Settings.GetLabels(context.Background(), f.A.Users["admin"].Principal)
					counts.verify(t, err == nil && labelsBodyOf(own) == sent, "company A labels %+v, want %+v", own, sent)
					other, err := f.Settings.GetLabels(context.Background(), f.B.Users["admin"].Principal)
					counts.verify(t, err == nil && labelsBodyOf(other) == foreignLabels, "company B labels %+v changed from %+v", other, foreignLabels)
				} else {
					sent := quoteDefaultsBody{ValidityDays: 30, Terms: termsOf("Pago a 30 días")}
					call(path, "application/json", []byte(`{"validity_days":30,"terms":"Pago a 30 días"}`), "", 200)
					own, err := f.Settings.GetQuoteDefaults(context.Background(), f.A.Users["admin"].Principal)
					counts.verify(t, err == nil && reflect.DeepEqual(quoteDefaultsBodyOf(own), sent), "company A quote defaults %+v, want %+v", own, sent)
					other, err := f.Settings.GetQuoteDefaults(context.Background(), f.B.Users["admin"].Principal)
					counts.verify(t, err == nil && reflect.DeepEqual(quoteDefaultsBodyOf(other), foreignDefaults), "company B quote defaults %+v changed from %+v", other, foreignDefaults)
				}
				assertChanged(t, f, f.A.ID, aBefore, "tenant_settings", "audit_log")
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "read", "logo_read", "catalog":
				etag := ""
				if isolationCases[key] == "logo_read" {
					etag = f.B.ETag
				}
				rec := call(path, "", nil, etag, 200)
				switch path {
				case "/api/v1/me", "/api/v1/tenant":
					if !bytes.Contains(rec.Body.Bytes(), []byte(f.A.ID.String())) {
						t.Fatal("own company missing")
					}
				case "/api/v1/users":
					for _, u := range f.A.Users {
						if !bytes.Contains(rec.Body.Bytes(), []byte(u.ID.String())) {
							t.Errorf("own user missing: %s", u.ID)
						}
					}
				case "/api/v1/tenant/logo":
					call(path, "", nil, f.A.ETag, 304)
				case "/api/v1/stages":
					assertStagesBelongTo(t, rec, f, f.A, f.B, counts)
				case "/api/v1/categories":
					assertCategoriesBelongTo(t, rec, f, f.A, f.B, counts)
				}
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "patch":
				call(path, "application/json", []byte(`{"name":"Updated A"}`), "", 200)
				company, err := f.Companies.Get(context.Background(), f.A.Users["admin"].Principal)
				if err != nil || company.Name != "Updated A" {
					t.Fatalf("patch not persisted: %+v %v", company, err)
				}
				assertChanged(t, f, f.A.ID, aBefore, "tenants", "audit_log")
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "logo_put":
				data, ct := logoMultipart(t, f.B.Logo, "file")
				call(path, ct, data, "", 200)
				var newKey string
				err := f.Runner.InTenantTx(context.Background(), f.A.ID, func(ctx context.Context, tx db.Tx) error {
					return tx.QueryRow(ctx, `SELECT logo_object_key FROM app.tenants WHERE id=$1`, f.A.ID).Scan(&newKey)
				})
				if err != nil {
					t.Fatal(err)
				}
				counts.verify(t, strings.HasPrefix(newKey, "tenants/"+f.A.ID.String()+"/"), "wrong company logo key: %s", newKey)
				if newKey == f.A.LogoKey {
					t.Fatal("logo key was not replaced")
				}
				logo, err := f.Companies.GetLogo(context.Background(), f.A.Users["admin"].Principal, "")
				if err != nil {
					t.Fatal(err)
				}
				actual, err := io.ReadAll(logo.Body)
				logo.Body.Close()
				if err != nil || !bytes.Equal(actual, f.B.Logo) {
					t.Fatal("uploaded logo not persisted")
				}
				assertChanged(t, f, f.A.ID, aBefore, "tenants", "audit_log")
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "logo_delete":
				call(path, "", nil, "", 204)
				company, err := f.Companies.Get(context.Background(), f.A.Users["admin"].Principal)
				if err != nil || company.HasLogo {
					t.Fatal("logo not removed")
				}
				assertChanged(t, f, f.A.ID, aBefore, "tenants", "audit_log")
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "invite":
				f.VerifyAdmin(t, f.A) // DD-46
				email := "new-" + uuid.NewString() + "@example.test"
				call(path, "application/json", jsonBody(map[string]string{"email": email, "role": "operator"}), "", 201)
				list, err := f.Users.ListUsers(context.Background(), f.A.Users["admin"].Principal)
				if err != nil {
					t.Fatal(err)
				}
				if len(list) != 6 {
					t.Fatalf("invitation not persisted: %d users", len(list))
				}
				assertChanged(t, f, f.A.ID, aBefore, "users", "user_tokens", "outbox_messages", "audit_log")
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "duplicate_signup":
				// Exactly five requests: one per user state, matching the signup limiter burst of five.
				for _, state := range []string{"admin", "operator", "invited", "disabled_password", "disabled_no_password"} {
					rec := call(path, "application/json", signupBody(f.B.Users[state].Email), "", 409)
					if !bytes.Contains(rec.Body.Bytes(), []byte(`"code":"email_already_registered"`)) {
						t.Fatal("wrong duplicate error")
					}
				}
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "login":
				rec := call(path, "application/json", jsonBody(map[string]string{"email": f.B.Users["operator"].Email, "password": e2e.Password}), "", 200)
				assertSessionCompany(t, f, rec, f.B.ID, counts)
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				assertChanged(t, f, f.B.ID, bBefore, "sessions", "audit_log")
			case "logout":
				call(path, "", nil, "", 204)
				assertChanged(t, f, f.A.ID, aBefore, "sessions", "audit_log")
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "reset_request":
				call(path, "application/json", jsonBody(map[string]string{"email": f.B.Users["operator"].Email}), "", 202)
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				assertChanged(t, f, f.B.ID, bBefore, "user_tokens", "outbox_messages", "audit_log")
			case "reset_confirm":
				call(path, "application/json", jsonBody(map[string]string{"token": f.B.Reset, "password": e2e.NewPassword}), "", 204)
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				assertChanged(t, f, f.B.ID, bBefore, "users", "sessions", "user_tokens", "audit_log")
				// Exactly the token's user changes, including password and revoked sessions.
				bAfter := f.Snapshot(t, f.B.ID)
				assertOtherUsersUnchanged(t, bBefore["users"], bAfter["users"], f.B.Users["operator"].ID, counts)
				_, resolveErr := f.Users.ResolveSession(context.Background(), f.A.Users["operator"].Cookie.Value)
				counts.verify(t, resolveErr == nil, "A session revoked by B reset: %v", resolveErr)
				session, err := f.Users.Login(context.Background(), f.B.Users["operator"].Email, e2e.NewPassword, identity.RequestMeta{})
				counts.verify(t, err == nil && session.Principal.TenantID == f.B.ID, "reset login belongs to %s want B: %v", session.Principal.TenantID, err)
			case "verification_confirm":
				call(path, "application/json", jsonBody(map[string]string{"token": f.B.Verification}), "", 204)
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				assertChanged(t, f, f.B.ID, bBefore, "users", "user_tokens", "audit_log")
				current, err := f.Users.Me(context.Background(), f.B.Users["admin"].Principal)
				if err != nil || !current.EmailVerified {
					t.Fatalf("B not verified: %+v %v", current, err)
				}
			case "verification_resend":
				call(path, "", nil, "", 202)
				assertChanged(t, f, f.A.ID, aBefore, "user_tokens", "outbox_messages")
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "invitation_preview":
				rec := call(path, "application/json", jsonBody(map[string]string{"token": f.B.Invitation}), "", 200)
				if !bytes.Contains(rec.Body.Bytes(), []byte(f.B.Users["invited"].Email)) || !bytes.Contains(rec.Body.Bytes(), []byte(f.B.Details.Name)) {
					t.Fatal("preview did not resolve B")
				}
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "invitation_accept":
				rec := call(path, "application/json", jsonBody(map[string]string{"token": f.B.Invitation, "name": "Accepted B", "password": e2e.NewPassword}), "", 201)
				assertSessionCompany(t, f, rec, f.B.ID, counts)
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				assertChanged(t, f, f.B.ID, bBefore, "users", "sessions", "user_tokens", "audit_log")
			case "ledger_read", "ledger_entries", "ledger_opening", "ledger_operation_read":
				own := createPartyAs(t, f, f.A, "Cliente propio", "11 4567-8901")
				foreign := createPartyAs(t, f, f.B, "Cliente ajeno", "11 4567-8901")
				// A ledger summary carries both currencies by contract, so a currency code is not a sentinel here.
				foreignCompany.Details.BaseCurrency = f.B.Details.Name
				aBefore, bBefore = f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
				ownPath := strings.ReplaceAll(strings.ReplaceAll(path, "{partyId}", own.ID.String()), "{role}", "customer")
				foreignPath := strings.ReplaceAll(strings.ReplaceAll(path, "{partyId}", foreign.ID.String()), "{role}", "customer")
				ct, want := "", http.StatusOK
				payload := func() []byte { return nil }
				if isolationCases[key] == "ledger_entries" {
					ownPath, foreignPath = ownPath+"?currency=ARS", foreignPath+"?currency=ARS"
				}
				if isolationCases[key] == "ledger_opening" {
					ct, want = "application/json", http.StatusCreated
					payload = func() []byte {
						return jsonBody(map[string]any{"request_id": uuid.NewString(),
							"balance":      map[string]any{"amount_cents": 100, "currency": f.A.Details.BaseCurrency},
							"effective_on": time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02"), "description": "Test", "confirm_residual": true})
					}
				}
				if isolationCases[key] == "ledger_operation_read" {
					f.Parties.SetRoleBalances(ledgerService)
					createOpening := func(company e2e.Company, p party.Party) ledger.CommandReceipt {
						location, err := time.LoadLocation(company.Details.Timezone)
						if err != nil {
							t.Fatal(err)
						}
						opening, err := ledgerService.CreateOpening(context.Background(), company.Users["admin"].Principal,
							ledger.OpeningCommand{RequestID: uuid.New(), PartyID: p.ID, Role: party.RoleCustomer, BalanceCents: 100,
								Currency: "ARS", EffectiveOn: f.Clock.Now().In(location).Format("2006-01-02"), Description: "Isolation detail", ConfirmResidual: true}, audit.Entry{})
						if err != nil {
							t.Fatal(err)
						}
						return opening
					}
					ownOperation := createOpening(f.A, own)
					foreignOperation := createOpening(f.B, foreign)
					// The foreign operation is a valid ledger operation in B, while the same request
					// under A must be indistinguishable from a missing operation.
					aBefore, bBefore = f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
					ownPath := strings.ReplaceAll(path, "{operationId}", ownOperation.OperationID.String())
					foreignPath := strings.ReplaceAll(path, "{operationId}", foreignOperation.OperationID.String())
					ownRec := call(ownPath, "", nil, "", http.StatusOK)
					counts.verifySentinel(t, bytes.Contains(ownRec.Body.Bytes(), []byte(ownOperation.OperationID.String())) &&
						!bytes.Contains(ownRec.Body.Bytes(), []byte(foreignOperation.OperationID.String())), "ledger detail did not return only A operation")
					call(foreignPath, "", nil, "", http.StatusNotFound)
					assertUnchanged(t, f, f.A.ID, aBefore, counts)
					assertUnchanged(t, f, f.B.ID, bBefore, counts)
					return
				}
				call(foreignPath, ct, payload(), "", http.StatusNotFound)
				assertUnchanged(t, f, f.A.ID, aBefore, counts)
				call(ownPath, ct, payload(), "", want)
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "receipt_read", "receipt_create":
				own := createPartyAs(t, f, f.A, "Receipt own", "11 4567-8901")
				foreign := createPartyAs(t, f, f.B, "Receipt foreign", "11 4567-8901")
				loc, err := time.LoadLocation(f.A.Details.Timezone)
				if err != nil {
					t.Fatal(err)
				}
				today := f.Clock.Now().In(loc).Format("2006-01-02")
				account, err := cashService.CreateAccount(context.Background(), f.A.Users["admin"].Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Receipt isolation account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
				if err != nil {
					t.Fatal(err)
				}
				foreignAccount := createIsolationCashAccount(t, f, cashService, f.B, "Receipt foreign isolation")
				postBody := func(customer, accountID uuid.UUID) []byte {
					return jsonBody(map[string]any{"request_id": uuid.NewString(), "customer_id": customer.String(), "effective_on": today, "amount": map[string]any{"amount_cents": 100, "currency": "ARS"}, "description": "A cuenta", "confirm_credit": true, "settlements": []any{map[string]any{"medium": "money_account", "account_id": accountID.String(), "cash_amount": map[string]any{"amount_cents": 100, "currency": "ARS"}}}})
				}
				// The parties and the account are setup: compare against the state after creating them.
				aBefore, bBefore = f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
				// The read case also needs a receipt, so the creation names its method instead of using the case's.
				create := func(customer, accountID uuid.UUID, want int) *httptest.ResponseRecorder {
					return isolationRequest(t, h, context.Background(), f.A.Users["admin"].Cookie, "POST", "/api/v1/customer-receipts", "application/json", postBody(customer, accountID), "", want, checkResponse)
				}
				var command ledger.CommandReceipt
				if isolationCases[key] == "receipt_create" {
					create(foreign.ID, *account.AccountID, 404)
					assertUnchanged(t, f, f.B.ID, bBefore, counts)
					assertUnchanged(t, f, f.A.ID, aBefore, counts)
					create(own.ID, *foreignAccount.AccountID, 404)
					assertUnchanged(t, f, f.B.ID, bBefore, counts)
					assertUnchanged(t, f, f.A.ID, aBefore, counts)
					ownRec := create(own.ID, *account.AccountID, 201)
					if err := json.Unmarshal(ownRec.Body.Bytes(), &command); err != nil {
						t.Fatal(err)
					}
				} else {
					ownRec := create(own.ID, *account.AccountID, 201)
					if err := json.Unmarshal(ownRec.Body.Bytes(), &command); err != nil {
						t.Fatal(err)
					}
					call("/api/v1/customer-receipts/"+command.ResourceID.String(), "", nil, "", 200)
					isolationRequest(t, h, context.Background(), f.B.Users["admin"].Cookie, "GET", "/api/v1/customer-receipts/"+command.ResourceID.String(), "", nil, "", 404)
				}
				assertChanged(t, f, f.A.ID, aBefore, "operations", "customer_receipts", "ledger_entries", "settlement_parts", "cash_movements", "operation_commands", "audit_log")
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			case "purchase_create", "purchase_list", "purchase_read":
				own := createPartyAs(t, f, f.A, "Purchase own", "11 4567-8901", party.RoleSupplier)
				foreign := createPartyAs(t, f, f.B, "Purchase foreign", "11 4567-8901", party.RoleSupplier)
				loc, err := time.LoadLocation(f.A.Details.Timezone)
				if err != nil {
					t.Fatal(err)
				}
				today := f.Clock.Now().In(loc).Format("2006-01-02")
				category := func(company e2e.Company) uuid.UUID {
					created, err := f.Settings.CreateCategory(context.Background(), company.Users["admin"].Principal, "Isolation purchases", "expense", settings.RequestMeta{})
					if err != nil {
						t.Fatal(err)
					}
					return created.ID
				}
				ownCategory, foreignCategory := category(f.A), category(f.B)
				create := func(supplier, categoryID uuid.UUID, want int) *httptest.ResponseRecorder {
					body := jsonBody(map[string]any{"request_id": uuid.NewString(), "supplier_id": supplier.String(), "effective_on": today,
						"purchase": map[string]any{"amount": map[string]any{"amount_cents": 100, "currency": "ARS"}, "category_id": categoryID.String(), "description": "Isolation"}})
					return isolationRequest(t, h, context.Background(), f.A.Users["admin"].Cookie, "POST", "/api/v1/purchases", "application/json", body, "", want, checkResponse)
				}
				aBefore, bBefore = f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
				if isolationCases[key] == "purchase_create" {
					create(foreign.ID, ownCategory, 404)
					create(own.ID, foreignCategory, 404)
					assertUnchanged(t, f, f.A.ID, aBefore, counts)
				}
				var receipt ledger.PurchaseReceipt
				if err := json.Unmarshal(create(own.ID, ownCategory, 201).Body.Bytes(), &receipt); err != nil {
					t.Fatal(err)
				}
				switch isolationCases[key] {
				case "purchase_list":
					ownRec := call("/api/v1/purchases?supplier_id="+own.ID.String(), "", nil, "", 200)
					counts.verifySentinel(t, bytes.Contains(ownRec.Body.Bytes(), []byte(receipt.ResourceID.String())), "purchase list misses the A purchase")
					call("/api/v1/purchases?supplier_id="+foreign.ID.String(), "", nil, "", 404)
				case "purchase_read":
					call("/api/v1/purchases/"+receipt.ResourceID.String(), "", nil, "", 200)
					isolationRequest(t, h, context.Background(), f.B.Users["admin"].Cookie, "GET", "/api/v1/purchases/"+receipt.ResourceID.String(), "", nil, "", 404)
				}
				assertChanged(t, f, f.A.ID, aBefore, "operations", "purchases", "ledger_entries", "operation_commands", "audit_log")
				assertUnchanged(t, f, f.B.ID, bBefore, counts)
			default:
				t.Fatalf("unimplemented isolation case for %s", key)
			}
			if !t.Failed() {
				covered++
			}
		})
	}
	// Derive every successful operator GET from the independent permission expectations.
	operatorReads := []string{}
	for key, wants := range isolationPermissions {
		if strings.HasPrefix(key, "GET ") && wants[1] >= 200 && wants[1] < 300 {
			operatorReads = append(operatorReads, key)
		}
	}
	sort.Strings(operatorReads)
	if len(operatorReads) == 0 {
		t.Fatal("permission table has no successful operator reads")
	}
	for _, key := range operatorReads {
		t.Run("operator/"+key, func(t *testing.T) {
			f := newCashScenario(t)
			cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
			api := app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, cashService, nil)

			h := isolationRoot(t, f, api)
			path := strings.SplitN(key, " ", 2)[1]
			if strings.Contains(path, "{catalogItemId}") {
				own, err := f.Settings.CreateCatalogItem(context.Background(), f.A.Users["admin"].Principal, settings.NewCatalogItem{Name: "Portón corredizo", Unit: "unit"}, settings.RequestMeta{})
				if err != nil {
					t.Fatal(err)
				}
				path = strings.ReplaceAll(path, "{catalogItemId}", own.ID.String())
			}
			if strings.Contains(path, "{partyId}") {
				own := createPartyAs(t, f, f.A, "Juan Pérez", "11 4567-8901")
				path = strings.ReplaceAll(path, "{partyId}", own.ID.String())
			}
			if strings.Contains(path, "{projectId}") {
				customer := createPartyAs(t, f, f.A, "Juan Pérez", "11 4567-8901")
				own := createProjectAs(t, f, f.A, customer.ID, "Casa propia")
				path = strings.ReplaceAll(path, "{projectId}", own.ID.String())
				if strings.Contains(path, "{attachmentId}") {
					path = strings.ReplaceAll(path, "{attachmentId}", uploadPDFAs(t, f, f.A, own.ID).String())
				}
			}
			if strings.Contains(path, "{quoteId}") {
				own := createQuoteAs(t, f, f.A, "Propuesta propia")
				if strings.HasSuffix(path, "/pdf") || strings.HasSuffix(path, "/share") {
					sendQuoteAs(t, f, f.A, own)
				}
				path = strings.ReplaceAll(path, "{quoteId}", own.ID.String())
			}
			if strings.Contains(path, "{signature}") {
				own := createQuoteAs(t, f, f.A, "Propuesta propia")
				sendQuoteAs(t, f, f.A, own)
				path = publicPathAs(t, f, f.A, own.ID)
			}
			beforeA, beforeB := f.Snapshot(t, f.A.ID), f.Snapshot(t, f.B.ID)
			etag := ""
			if path == "/api/v1/tenant/logo" {
				etag = f.B.ETag
			}
			rec := isolationRequest(t, h, context.Background(), f.A.Users["operator"].Cookie, "GET", path, "", nil, etag, isolationPermissions[key][1], func(rec *httptest.ResponseRecorder) {
				assertNoCompanyResponseData(t, rec, f.B, isolationCases[key] == "catalog", counts)
				if path == "/api/v1/tenant/logo" {
					counts.verify(t, rec.Code == 200 && bytes.Equal(rec.Body.Bytes(), f.A.Logo) && rec.Header().Get("ETag") == f.A.ETag, "operator received wrong company logo/ETag: status=%d ETag=%s", rec.Code, rec.Header().Get("ETag"))
				}
			})
			if (path == "/api/v1/me" || path == "/api/v1/tenant") && !bytes.Contains(rec.Body.Bytes(), []byte(f.A.ID.String())) {
				t.Fatal("operator's own company missing")
			}
			// T-004-B601 (004/INV-12, SC-004): what the operator reads of a project carries no cost, margin or amount, and the
			// capability of the costs is off for it.
			if strings.HasPrefix(path, "/api/v1/projects") {
				for _, sensitive := range []string{"amount_cents", "margin", `"costs":true`, "cost_", "balance"} {
					counts.verifySentinel(t, !bytes.Contains(rec.Body.Bytes(), []byte(sensitive)), "the operator reads %q in %s: %s", sensitive, path, rec.Body.String())
				}
			}
			assertUnchanged(t, f, f.A.ID, beforeA, counts)
			assertUnchanged(t, f, f.B.ID, beforeB, counts)
		})
	}
}

// assertStagesBelongTo checks that a GET /stages response lists the stages of own and none of foreign.
func assertStagesBelongTo(t *testing.T, rec *httptest.ResponseRecorder, f *e2e.Scenario, own, foreign e2e.Company, counters ...*isolationCount) {
	t.Helper()
	ownStages, err := f.Settings.ListStages(context.Background(), own.Users["admin"].Principal)
	if err != nil || len(ownStages) == 0 {
		t.Fatalf("stages of own company: %v %v", ownStages, err)
	}
	for _, s := range ownStages {
		if !bytes.Contains(rec.Body.Bytes(), []byte(s.ID.String())) {
			t.Errorf("own stage missing: %s", s.ID)
		}
	}
	foreignStages, err := f.Settings.ListStages(context.Background(), foreign.Users["admin"].Principal)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range foreignStages {
		counterFor(counters).verifySentinel(t, !bytes.Contains(rec.Body.Bytes(), []byte(s.ID.String())), "foreign stage in response: %s", s.ID)
	}
}

// assertCategoriesBelongTo checks that a GET /categories response lists the categories of own and none of foreign.
func assertCategoriesBelongTo(t *testing.T, rec *httptest.ResponseRecorder, f *e2e.Scenario, own, foreign e2e.Company, counters ...*isolationCount) {
	t.Helper()
	filter := settings.CategoryFilter{IncludeArchived: true}
	ownCategories, err := f.Settings.ListCategories(context.Background(), own.Users["admin"].Principal, filter)
	if err != nil || len(ownCategories) == 0 {
		t.Fatalf("categories of own company: %v %v", ownCategories, err)
	}
	for _, c := range ownCategories {
		if !bytes.Contains(rec.Body.Bytes(), []byte(c.ID.String())) {
			t.Errorf("own category missing: %s", c.ID)
		}
	}
	foreignCategories, err := f.Settings.ListCategories(context.Background(), foreign.Users["admin"].Principal, filter)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range foreignCategories {
		counterFor(counters).verifySentinel(t, !bytes.Contains(rec.Body.Bytes(), []byte(c.ID.String())), "foreign category in response: %s", c.ID)
	}
}

// assertCatalogItemsBelongTo checks that a GET /catalog-items response lists no item of foreign, by id and by name.
func assertCatalogItemsBelongTo(t *testing.T, rec *httptest.ResponseRecorder, f *e2e.Scenario, foreign e2e.Company, counters ...*isolationCount) {
	t.Helper()
	foreignItems, err := f.Settings.ListCatalogItems(context.Background(), foreign.Users["admin"].Principal, true)
	if err != nil || len(foreignItems) == 0 {
		t.Fatalf("catalog of the foreign company: %v %v", foreignItems, err)
	}
	for _, item := range foreignItems {
		counterFor(counters).verifySentinel(t, !bytes.Contains(rec.Body.Bytes(), []byte(item.ID.String())), "foreign catalog item in response: %s", item.ID)
		counterFor(counters).verifySentinel(t, !bytes.Contains(rec.Body.Bytes(), []byte(item.Name)), "foreign catalog item name in response: %s", item.Name)
	}
}

func signupBody(email string) []byte {
	return jsonBody(map[string]string{"name": "New Admin", "email": email, "password": e2e.Password, "company_name": "New Company", "base_currency": "ARS", "industry_template_code": "generic"})
}
func assertSessionCompany(t *testing.T, f *e2e.Scenario, rec *httptest.ResponseRecorder, id uuid.UUID, counters ...*isolationCount) {
	t.Helper()
	res := rec.Result()
	defer res.Body.Close()
	for _, cookie := range res.Cookies() {
		if cookie.Name != identity.SessionCookieName {
			continue
		}
		p, err := f.Users.ResolveSession(context.Background(), cookie.Value)
		counterFor(counters).verify(t, err == nil && p.TenantID == id, "session belongs to %s want %s: %v", p.TenantID, id, err)
		return
	}
	counterFor(counters).verify(t, false, "missing session cookie")
}
func assertOtherUsersUnchanged(t *testing.T, before, after string, changed uuid.UUID, counters ...*isolationCount) {
	t.Helper()
	var a, b []map[string]any
	if err := json.Unmarshal([]byte(before), &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(after), &b); err != nil {
		t.Fatal(err)
	}
	counterFor(counters).verify(t, len(a) == len(b), "reset changed number of users")
	if len(a) != len(b) {
		return
	}
	for i := range a {
		if a[i]["id"] != changed.String() {
			counterFor(counters).verify(t, reflect.DeepEqual(a[i], b[i]), "reset changed unrelated user %v", a[i]["id"])
		}
	}
}

// foreignContent is a project of another company with everything a project can carry before the financial phases.
type foreignContent struct {
	project, attachment uuid.UUID
	sentinels           []string // values of it that no answer to the other company may carry
}

// foreignProjectWithContent creates in c a project with an address, a description, a note and a file whose bytes carry a marker,
// and returns its ids and the values to look for: those texts, the names of the project and its customer, the file's id, object
// key and digest, and the project's id.
func foreignProjectWithContent(t *testing.T, f *e2e.Scenario, c e2e.Company) foreignContent {
	t.Helper()
	ctx := context.Background()
	customer := createPartyAs(t, f, c, "Cliente ajeno", "11 4567-8902")
	address, description, note, marker := "Calle Ajena 9101", "detalle-ajeno-9102", "nota-ajena-9103", "bytes-ajenos-9104"
	p, err := f.Projects.Create(ctx, c.Users["admin"].Principal, project.NewProject{RequestID: uuid.New(), Name: "Casa ajena", CustomerID: customer.ID,
		Currency: "ARS", Address: &address, Description: &description}, project.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Projects.AddNote(ctx, c.Users["operator"].Principal, p.ID, project.NewNote{RequestID: uuid.New(), Body: note}, project.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	file, err := f.Projects.UploadAttachment(ctx, c.Users["operator"].Principal, p.ID,
		project.NewAttachment{RequestID: uuid.New(), Data: append(filefixture.PDF(), []byte("\n%"+marker)...)}, project.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	var digest, key string
	if err := f.Runner.InTenantTx(ctx, c.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT sha256, object_key FROM app.project_attachments WHERE id = $1`, file.Attachment.ID).Scan(&digest, &key)
	}); err != nil {
		t.Fatal(err)
	}
	return foreignContent{project: p.ID, attachment: file.Attachment.ID, sentinels: []string{p.ID.String(), "Casa ajena", customer.ID.String(), "Cliente ajeno",
		address, description, note, marker, file.Attachment.ID.String(), key, digest}}
}

// assertNoValuesInResponse looks for each value in the body and in every header name and value of an answer.
func assertNoValuesInResponse(t *testing.T, rec *httptest.ResponseRecorder, values []string, counters ...*isolationCount) {
	t.Helper()
	parts := [][]byte{rec.Body.Bytes()}
	for name, vs := range rec.Header() {
		parts = append(parts, []byte(name))
		for _, v := range vs {
			parts = append(parts, []byte(v))
		}
	}
	for _, value := range values {
		found := false
		for _, part := range parts {
			found = found || bytes.Contains(part, []byte(value))
		}
		counterFor(counters).verifySentinel(t, !found, "another company's value in the answer: %q", value)
	}
}

func discardLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// T-B801: the isolation counters are plain values that report detections and checks.
func TestIsolationCounterTypes(t *testing.T) {
	counts := &isolationCount{}
	counts.verify(t, true, "state check")
	rec := httptest.NewRecorder()
	company := e2e.Company{Suffix: "foreign-suffix"}
	assertNoCompanyResponseData(t, rec, company, false, counts)
	report := counts.report(1, 1)
	if !strings.Contains(report, fmt.Sprintf("sentinel_checks=%d; state_checks=1", len(responseSentinelChecks(rec, company, false)))) || !strings.Contains(report, "cross-company accesses=0") {
		t.Fatalf("wrong typed report: %s", report)
	}
}
