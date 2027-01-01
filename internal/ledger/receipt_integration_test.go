//go:build integration

package ledger

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// T-007-B101 (R3–R7, R16): real cash/ledger HTTP creates one a-account receipt,
// retrieves it by its source id, and hides the receipt from a different tenant.
func TestCustomerReceiptHTTPIsolationAndRoundTrip(t *testing.T) {
	f := e2e.New(t, pgtest.AppPool(t))
	ctx := context.Background()
	admin := f.A.Users["admin"]
	created, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Receipt customer", Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location).Format("2006-01-02")
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Receipt account", Type: "bank", Currency: "ARS", OpeningDate: today}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	service.SetCashPoster(cashService)
	router := chi.NewRouter()
	RegisterRoutes(router, service, nil)
	requestID := uuid.New()
	body := `{"request_id":"` + requestID.String() + `","customer_id":"` + created.ID.String() + `","effective_on":"` + today + `","amount":{"amount_cents":1200,"currency":"ARS"},"description":"Cobro a cuenta","settlements":[{"medium":"money_account","account_id":"` + account.AccountID.String() + `","cash_amount":{"amount_cents":1200,"currency":"ARS"}}]}`
	missingCustomerBody := strings.Replace(body, created.ID.String(), uuid.New().String(), 1)
	missingCustomerRequest := httptest.NewRequest("POST", "/api/v1/customer-receipts", strings.NewReader(missingCustomerBody))
	missingCustomerRequest.Header.Set("Content-Type", "application/json")
	missingCustomerRequest = missingCustomerRequest.WithContext(authz.WithPrincipal(ctx, admin.Principal))
	missingCustomerResponse := httptest.NewRecorder()
	router.ServeHTTP(missingCustomerResponse, missingCustomerRequest)
	if missingCustomerResponse.Code != 404 {
		t.Fatalf("missing customer POST status=%d body=%s, want 404", missingCustomerResponse.Code, missingCustomerResponse.Body.String())
	}

	outOfRangeBody := strings.ReplaceAll(body, "1200", "9007199254740992")
	outOfRangeRequest := httptest.NewRequest("POST", "/api/v1/customer-receipts", strings.NewReader(outOfRangeBody))
	outOfRangeRequest.Header.Set("Content-Type", "application/json")
	outOfRangeRequest = outOfRangeRequest.WithContext(authz.WithPrincipal(ctx, admin.Principal))
	outOfRangeResponse := httptest.NewRecorder()
	router.ServeHTTP(outOfRangeResponse, outOfRangeRequest)
	if outOfRangeResponse.Code != 422 {
		t.Fatalf("out-of-range POST status=%d body=%s, want 422", outOfRangeResponse.Code, outOfRangeResponse.Body.String())
	}
	post := httptest.NewRequest("POST", "/api/v1/customer-receipts", strings.NewReader(body))
	post.Header.Set("Content-Type", "application/json")
	post = post.WithContext(authz.WithPrincipal(ctx, admin.Principal))
	createdResponse := httptest.NewRecorder()
	router.ServeHTTP(createdResponse, post)
	if createdResponse.Code != 201 {
		t.Fatalf("POST status=%d body=%s", createdResponse.Code, createdResponse.Body.String())
	}
	// An exact replay resolves before checking current command dependencies.
	service.SetCashPoster(nil)
	replay := httptest.NewRecorder()
	replayRequest := httptest.NewRequest("POST", "/api/v1/customer-receipts", strings.NewReader(body))
	replayRequest.Header.Set("Content-Type", "application/json")
	replayRequest = replayRequest.WithContext(authz.WithPrincipal(ctx, admin.Principal))
	router.ServeHTTP(replay, replayRequest)
	if replay.Code != 201 {
		t.Fatalf("matching replay status=%d body=%s, want original receipt", replay.Code, replay.Body.String())
	}
	service.SetCashPoster(cashService)
	// Reuse the committed request id with an unsupported medium. Idempotency lookup must
	// classify the changed command as a conflict before semantic medium validation.
	conflictBody := strings.Replace(body, `"medium":"money_account"`, `"medium":"check"`, 1)
	conflict := httptest.NewRecorder()
	conflictRequest := httptest.NewRequest("POST", "/api/v1/customer-receipts", strings.NewReader(conflictBody))
	conflictRequest.Header.Set("Content-Type", "application/json")
	conflictRequest = conflictRequest.WithContext(authz.WithPrincipal(ctx, admin.Principal))
	router.ServeHTTP(conflict, conflictRequest)
	if conflict.Code != 409 {
		t.Fatalf("conflicting replay status=%d body=%s, want 409 before semantic validation", conflict.Code, conflict.Body.String())
	}
	var receipt CommandReceipt
	if err := json.Unmarshal(createdResponse.Body.Bytes(), &receipt); err != nil {
		t.Fatal(err)
	}
	get := httptest.NewRequest("GET", "/api/v1/customer-receipts/"+receipt.ResourceID.String(), nil)
	get = get.WithContext(authz.WithPrincipal(ctx, admin.Principal))
	got := httptest.NewRecorder()
	router.ServeHTTP(got, get)
	if got.Code != 200 || !strings.Contains(got.Body.String(), `"customer_id":"`+created.ID.String()+`"`) || !strings.Contains(got.Body.String(), `"settlements"`) {
		t.Fatalf("GET status=%d body=%s", got.Code, got.Body.String())
	}
	foreign := httptest.NewRequest("GET", "/api/v1/customer-receipts/"+receipt.ResourceID.String(), nil)
	foreign = foreign.WithContext(authz.WithPrincipal(ctx, f.B.Users["admin"].Principal))
	notFound := httptest.NewRecorder()
	router.ServeHTTP(notFound, foreign)
	if notFound.Code != 404 {
		t.Fatalf("foreign GET status=%d body=%s, want 404", notFound.Code, notFound.Body.String())
	}
}
