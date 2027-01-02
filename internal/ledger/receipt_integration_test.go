//go:build integration

package ledger

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/industrytemplate"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var errLedgerForcedRollback = errors.New("test: rollback instead of commit")

// receiptBarrierRunner pauses the transaction after its command row and every other write,
// immediately before the real runner commits it.
type receiptBarrierRunner struct {
	db.TxRunner
	request      uuid.UUID
	hold         func(context.Context, db.Tx, int32) error
	armed        atomic.Bool
	watchQueries atomic.Bool
	queryMu      sync.Mutex
	queries      []string
}

type receiptObservedTx struct {
	db.Tx
	runner *receiptBarrierRunner
}

func (tx *receiptObservedTx) observe(sql string) {
	if !tx.runner.watchQueries.Load() {
		return
	}
	tx.runner.queryMu.Lock()
	tx.runner.queries = append(tx.runner.queries, sql)
	tx.runner.queryMu.Unlock()
}

func (tx *receiptObservedTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	tx.observe(sql)
	return tx.Tx.Query(ctx, sql, args...)
}

func (tx *receiptObservedTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	tx.observe(sql)
	return tx.Tx.QueryRow(ctx, sql, args...)
}

func (tx *receiptObservedTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	tx.observe(sql)
	return tx.Tx.Exec(ctx, sql, args...)
}

func (r *receiptBarrierRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		observedTx := &receiptObservedTx{Tx: tx, runner: r}
		if err := fn(ctx, observedTx); err != nil {
			return err
		}
		var wrote bool
		if err := observedTx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app.operation_commands WHERE request_id = $1)`, r.request).Scan(&wrote); err != nil {
			return err
		}
		if !wrote || !r.armed.CompareAndSwap(true, false) {
			return nil
		}
		var pid int32
		if err := observedTx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
			return err
		}
		return r.hold(ctx, observedTx, pid)
	})
}

func ledgerMonitor(t *testing.T) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(context.Background(), pgtest.AppURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	return conn
}

func waitLedgerBlockedBy(t *testing.T, conn *pgx.Conn, pid int32, done <-chan struct{}) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return "", errors.New("ledger reconciliation answered before the in-flight command ended")
		case <-ticker.C:
			var query string
			err := conn.QueryRow(ctx, `SELECT query FROM pg_stat_activity WHERE $1 = ANY(pg_blocking_pids(pid)) LIMIT 1`, pid).Scan(&query)
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			if err != nil {
				return "", err
			}
			return query, nil
		case <-ctx.Done():
			return "", fmt.Errorf("no backend blocked by in-flight ledger command: %w", ctx.Err())
		}
	}
}

// T-007-B101 (R3–R7, R16): real cash/ledger HTTP creates one a-account receipt,
// retrieves it by its source id, and hides the receipt from a different tenant.
func TestCustomerReceiptHTTPIsolationAndRoundTrip(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	created, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Receipt customer", Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location).Format("2006-01-02")
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Receipt account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	service.SetCashPoster(cashService)
	router := chi.NewRouter()
	RegisterRoutes(router, service, nil)
	postReceipt := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/api/v1/customer-receipts", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req = req.WithContext(authz.WithPrincipal(ctx, admin.Principal))
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		return response
	}
	requestID := uuid.New()
	body := `{"request_id":"` + requestID.String() + `","customer_id":"` + created.ID.String() + `","effective_on":"` + today + `","amount":{"amount_cents":1200,"currency":"ARS"},"description":"Cobro a cuenta","confirm_credit":true,"settlements":[{"medium":"money_account","account_id":"` + account.AccountID.String() + `","cash_amount":{"amount_cents":1200,"currency":"ARS"}}]}`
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
	unconfirmedBody := strings.Replace(body, `"confirm_credit":true,`, "", 1)
	unconfirmedBody = strings.Replace(unconfirmedBody, requestID.String(), uuid.NewString(), 1)
	unconfirmedRequest := httptest.NewRequest("POST", "/api/v1/customer-receipts", strings.NewReader(unconfirmedBody))
	unconfirmedRequest.Header.Set("Content-Type", "application/json")
	unconfirmedRequest = unconfirmedRequest.WithContext(authz.WithPrincipal(ctx, admin.Principal))
	unconfirmedResponse := httptest.NewRecorder()
	router.ServeHTTP(unconfirmedResponse, unconfirmedRequest)
	if unconfirmedResponse.Code != 409 {
		t.Fatalf("unconfirmed credit POST status=%d body=%s, want 409", unconfirmedResponse.Code, unconfirmedResponse.Body.String())
	}
	positionBody := strings.Replace(body, `"medium":"money_account"`, `"position":1,"medium":"money_account"`, 1)
	positionBody = strings.Replace(positionBody, requestID.String(), uuid.NewString(), 1)
	positionRequest := httptest.NewRequest("POST", "/api/v1/customer-receipts", strings.NewReader(positionBody))
	positionRequest.Header.Set("Content-Type", "application/json")
	positionRequest = positionRequest.WithContext(authz.WithPrincipal(ctx, admin.Principal))
	positionResponse := httptest.NewRecorder()
	router.ServeHTTP(positionResponse, positionRequest)
	if positionResponse.Code != 400 {
		t.Fatalf("position field POST status=%d body=%s, want 400", positionResponse.Code, positionResponse.Body.String())
	}
	projectBody := strings.Replace(body, `"confirm_credit":true`, `"confirm_credit":true,"project_id":"`+uuid.NewString()+`"`, 1)
	projectBody = strings.Replace(projectBody, requestID.String(), uuid.NewString(), 1)
	projectRequest := httptest.NewRequest("POST", "/api/v1/customer-receipts", strings.NewReader(projectBody))
	projectRequest.Header.Set("Content-Type", "application/json")
	projectRequest = projectRequest.WithContext(authz.WithPrincipal(ctx, admin.Principal))
	projectResponse := httptest.NewRecorder()
	router.ServeHTTP(projectResponse, projectRequest)
	if projectResponse.Code != 503 {
		t.Fatalf("project receipt POST status=%d body=%s, want 503", projectResponse.Code, projectResponse.Body.String())
	}
	wrongCurrencyBody := strings.Replace(body, `"cash_amount":{"amount_cents":1200,"currency":"ARS"}`, `"cash_amount":{"amount_cents":1200,"currency":"USD"},"settlement_amount":{"amount_cents":1200,"currency":"ARS"}`, 1)
	wrongCurrencyBody = strings.Replace(wrongCurrencyBody, requestID.String(), uuid.NewString(), 1)
	if response := postReceipt(wrongCurrencyBody); response.Code != 422 {
		t.Errorf("cash currency mismatch status=%d body=%s, want 422", response.Code, response.Body.String())
	}
	archivedAccount, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Archived receipt account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	var archivedRevision int64
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT revision FROM app.money_accounts WHERE tenant_id=$1 AND id=$2`, admin.Principal.TenantID, archivedAccount.AccountID).Scan(&archivedRevision)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := cashService.ArchiveAccount(ctx, admin.Principal, *archivedAccount.AccountID, cash.RevisionCommand{RequestID: uuid.New(), ExpectedRevision: archivedRevision}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	archivedBody := strings.Replace(body, account.AccountID.String(), archivedAccount.AccountID.String(), 1)
	archivedBody = strings.Replace(archivedBody, requestID.String(), uuid.NewString(), 1)
	if response := postReceipt(archivedBody); response.Code != 409 {
		t.Errorf("archived account receipt status=%d body=%s, want 409", response.Code, response.Body.String())
	}
	// A mixed-currency receipt preserves each cash amount and explicit ledger equivalent.
	usdAccount, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "USD receipt account", Type: "bank", Currency: "USD", OpeningBalance: cash.Money{Currency: "USD"}, OpeningDate: today}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	mixedBody := `{"request_id":"` + uuid.NewString() + `","customer_id":"` + created.ID.String() + `","effective_on":"` + today + `","amount":{"amount_cents":1100,"currency":"USD"},"description":"Mixed currency receipt","confirm_credit":true,"settlements":[{"medium":"money_account","account_id":"` + account.AccountID.String() + `","cash_amount":{"amount_cents":10000,"currency":"ARS"},"settlement_amount":{"amount_cents":1000,"currency":"USD"}},{"medium":"money_account","account_id":"` + usdAccount.AccountID.String() + `","cash_amount":{"amount_cents":100,"currency":"USD"},"settlement_amount":{"amount_cents":100,"currency":"USD"}}]}`
	mixedResponse := postReceipt(mixedBody)
	if mixedResponse.Code != 201 {
		t.Fatalf("mixed-currency receipt status=%d body=%s, want 201", mixedResponse.Code, mixedResponse.Body.String())
	}
	var mixedCommand CommandReceipt
	if err := json.Unmarshal(mixedResponse.Body.Bytes(), &mixedCommand); err != nil {
		t.Fatal(err)
	}
	type settlementFact struct {
		AccountID       uuid.UUID
		CashAmount      int64
		CashCurrency    string
		SettledAmount   int64
		SettledCurrency string
	}
	var mixedFacts []settlementFact
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		rows, err := tx.Query(ctx, `SELECT account_id, cash_amount_cents, cash_currency, settlement_amount_cents, settlement_currency
			FROM app.settlement_parts WHERE tenant_id=$1 AND operation_id=$2 ORDER BY position`, admin.Principal.TenantID, mixedCommand.OperationID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var fact settlementFact
			if err := rows.Scan(&fact.AccountID, &fact.CashAmount, &fact.CashCurrency, &fact.SettledAmount, &fact.SettledCurrency); err != nil {
				return err
			}
			mixedFacts = append(mixedFacts, fact)
		}
		return rows.Err()
	}); err != nil {
		t.Fatal(err)
	}
	if len(mixedFacts) != 2 || mixedFacts[0] != (settlementFact{AccountID: *account.AccountID, CashAmount: 10000, CashCurrency: "ARS", SettledAmount: 1000, SettledCurrency: "USD"}) || mixedFacts[1] != (settlementFact{AccountID: *usdAccount.AccountID, CashAmount: 100, CashCurrency: "USD", SettledAmount: 100, SettledCurrency: "USD"}) {
		t.Fatalf("persisted mixed settlement facts = %+v", mixedFacts)
	}
	// End-to-end cardinality: 20 unique accounts succeed; 21 unique accounts fail as one request.
	boundaryAccounts := []uuid.UUID{*account.AccountID}
	for i := 1; i < 21; i++ {
		createdAccount, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: fmt.Sprintf("Receipt boundary account %02d", i), Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
		if err != nil {
			t.Fatal(err)
		}
		boundaryAccounts = append(boundaryAccounts, *createdAccount.AccountID)
	}
	boundaryBody := func(count int) string {
		var settlements strings.Builder
		settlements.WriteByte('[')
		for i := 0; i < count; i++ {
			if i > 0 {
				settlements.WriteByte(',')
			}
			fmt.Fprintf(&settlements, `{"medium":"money_account","account_id":"%s","cash_amount":{"amount_cents":1,"currency":"ARS"}}`, boundaryAccounts[i])
		}
		settlements.WriteByte(']')
		return fmt.Sprintf(`{"request_id":"%s","customer_id":"%s","effective_on":"%s","amount":{"amount_cents":%d,"currency":"ARS"},"description":"Cardinality receipt","confirm_credit":true,"settlements":%s}`,
			uuid.NewString(), created.ID, today, count, settlements.String())
	}
	if response := postReceipt(boundaryBody(20)); response.Code != 201 {
		t.Errorf("20-settlement receipt status=%d body=%s, want 201", response.Code, response.Body.String())
	}
	if response := postReceipt(boundaryBody(21)); response.Code != 422 {
		t.Errorf("21-settlement receipt status=%d body=%s, want 422", response.Code, response.Body.String())
	}
	for label, effectiveOn := range map[string]string{
		"future":         f.Clock.Now().In(location).AddDate(0, 0, 2).Format("2006-01-02"),
		"before_opening": f.Clock.Now().In(location).AddDate(0, 0, -1).Format("2006-01-02"),
	} {
		dateBody := strings.Replace(body, `"effective_on":"`+today+`"`, `"effective_on":"`+effectiveOn+`"`, 1)
		dateBody = strings.Replace(dateBody, requestID.String(), uuid.NewString(), 1)
		dateRequest := httptest.NewRequest("POST", "/api/v1/customer-receipts", strings.NewReader(dateBody))
		dateRequest.Header.Set("Content-Type", "application/json")
		dateRequest = dateRequest.WithContext(authz.WithPrincipal(ctx, admin.Principal))
		dateResponse := httptest.NewRecorder()
		router.ServeHTTP(dateResponse, dateRequest)
		if dateResponse.Code != 422 {
			t.Errorf("%s effective_on POST status=%d body=%s, want 422", label, dateResponse.Code, dateResponse.Body.String())
		}
	}
	tomorrowBody := strings.Replace(body, `"effective_on":"`+today+`"`, `"effective_on":"`+f.Clock.Now().In(location).AddDate(0, 0, 1).Format("2006-01-02")+`"`, 1)
	tomorrowBody = strings.Replace(tomorrowBody, requestID.String(), uuid.NewString(), 1)
	tomorrowRequest := httptest.NewRequest("POST", "/api/v1/customer-receipts", strings.NewReader(tomorrowBody))
	tomorrowRequest.Header.Set("Content-Type", "application/json")
	tomorrowRequest = tomorrowRequest.WithContext(authz.WithPrincipal(ctx, admin.Principal))
	tomorrowResponse := httptest.NewRecorder()
	router.ServeHTTP(tomorrowResponse, tomorrowRequest)
	if tomorrowResponse.Code != 201 {
		t.Errorf("tomorrow effective_on POST status=%d body=%s, want 201", tomorrowResponse.Code, tomorrowResponse.Body.String())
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
	if !strings.Contains(replay.Body.String(), `"customer_credit"`) {
		t.Fatalf("matching replay omitted customer_credit warning: %s", replay.Body.String())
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
	var categoryKey string
	var auditHasTotal bool
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT c.system_key FROM app.cash_movements m JOIN app.categories c ON c.tenant_id=m.tenant_id AND c.id=m.category_id WHERE m.tenant_id=$1 AND m.operation_id=$2`, admin.Principal.TenantID, receipt.OperationID).Scan(&categoryKey); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT data ? 'total_cents' FROM app.audit_log WHERE tenant_id=$1 AND target_type='customer_receipt' AND target_id=$2`, admin.Principal.TenantID, receipt.ResourceID).Scan(&auditHasTotal)
	}); err != nil {
		t.Fatal(err)
	}
	if categoryKey != "customer_receipts" || auditHasTotal {
		t.Fatalf("receipt category=%q auditHasTotal=%v; want customer_receipts and no total_cents", categoryKey, auditHasTotal)
	}
	get := httptest.NewRequest("GET", "/api/v1/customer-receipts/"+receipt.ResourceID.String(), nil)
	get = get.WithContext(authz.WithPrincipal(ctx, admin.Principal))
	got := httptest.NewRecorder()
	router.ServeHTTP(got, get)
	if got.Code != 200 || !strings.Contains(got.Body.String(), `"customer_id":"`+created.ID.String()+`"`) || !strings.Contains(got.Body.String(), `"settlements"`) || strings.Contains(got.Body.String(), `"position"`) {
		t.Fatalf("GET status=%d body=%s", got.Code, got.Body.String())
	}
	service.authors = missingReceiptAuthors{}
	missingAuthor := httptest.NewRecorder()
	missingAuthorRequest := httptest.NewRequest("GET", "/api/v1/customer-receipts/"+receipt.ResourceID.String(), nil)
	missingAuthorRequest = missingAuthorRequest.WithContext(authz.WithPrincipal(ctx, admin.Principal))
	router.ServeHTTP(missingAuthor, missingAuthorRequest)
	if missingAuthor.Code != 500 {
		t.Fatalf("missing receipt author GET status=%d body=%s, want 500", missingAuthor.Code, missingAuthor.Body.String())
	}
	foreign := httptest.NewRequest("GET", "/api/v1/customer-receipts/"+receipt.ResourceID.String(), nil)
	foreign = foreign.WithContext(authz.WithPrincipal(ctx, f.B.Users["admin"].Principal))
	notFound := httptest.NewRecorder()
	router.ServeHTTP(notFound, foreign)
	if notFound.Code != 404 {
		t.Fatalf("foreign GET status=%d body=%s, want 404", notFound.Code, notFound.Body.String())
	}
}

// T-007-B101 (DD-2): an operational prefix-read failure stays unavailable and rolls back receipt writes.
func TestCustomerReceiptPrefixReadFailurePropagatesUnavailable(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	customer, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Prefix failure receipt customer", Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location).Format("2006-01-02")
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	account, err := cashService.CreateAccount(ctx, admin, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Prefix failure account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(prefixReadFailureRunner{TxRunner: f.Runner}, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	service.SetCashPoster(cashService)
	_, err = service.CreateCustomerReceipt(ctx, admin, CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID, TotalCents: 100, Currency: "ARS", EffectiveOn: today,
		Description: "Prefix read failure", ConfirmCredit: true, Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID, CashAmountCents: 100,
			CashCurrency: "ARS", SettlementAmountCents: 100, SettlementCurrency: "ARS", SettlementAmountProvided: true}}}, audit.Entry{})
	if !errors.Is(err, db.ErrUnavailable) {
		t.Fatalf("receipt prefix read error=%v, want db.ErrUnavailable rather than validation error", err)
	}
	var receipts int
	if err := f.Runner.InTenantTx(ctx, admin.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.customer_receipts WHERE tenant_id=$1 AND ledger_id IN (SELECT id FROM app.party_ledgers WHERE tenant_id=$1 AND party_id=$2)`, admin.TenantID, customer.ID).Scan(&receipts)
	}); err != nil {
		t.Fatal(err)
	}
	if receipts != 0 {
		t.Fatalf("failed prefix read persisted %d receipt(s), want none", receipts)
	}
}

type missingReceiptAuthors struct{}

func (missingReceiptAuthors) AuthorsInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) (map[uuid.UUID]identity.AuthorReference, error) {
	return map[uuid.UUID]identity.AuthorReference{}, nil
}

type uncertainReceiptRunner struct {
	db.TxRunner
	calls         int
	failReconcile bool
}

var errInjectedReceiptPosting = errors.New("injected receipt posting failure")

type failingReceiptPoster struct{ CashPoster }

func (p failingReceiptPoster) PostInTx(context.Context, db.Tx, authz.Principal, cash.Posting) (cash.PostingReceipt, error) {
	return cash.PostingReceipt{}, errInjectedReceiptPosting
}

var errInjectedReceiptAudit = errors.New("injected receipt audit failure")

type failingReceiptAudit struct{}

func (failingReceiptAudit) Record(context.Context, db.Tx, audit.Entry) error {
	return errInjectedReceiptAudit
}

var errInjectedReceiptWrite = errors.New("injected receipt write failure")

type injectedReceiptTx struct {
	db.Tx
	needle string
}

func (tx injectedReceiptTx) Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	if strings.Contains(query, tx.needle) {
		return pgconn.CommandTag{}, errInjectedReceiptWrite
	}
	return tx.Tx.Exec(ctx, query, args...)
}

type injectedReceiptRunner struct {
	db.TxRunner
	needle string
}

func (tx injectedReceiptTx) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	if strings.Contains(query, tx.needle) {
		return failedRow{}
	}
	return tx.Tx.QueryRow(ctx, query, args...)
}

type failedRow struct{}

func (failedRow) Scan(...any) error { return errInjectedReceiptWrite }

func (r injectedReceiptRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		return fn(ctx, &injectedReceiptTx{Tx: tx, needle: r.needle})
	})
}

func (r injectedReceiptRunner) InSystemTx(ctx context.Context, role db.SystemRole, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InSystemTx(ctx, role, fn)
}

// T-007-B101 (R): a cash posting failure rolls back the ledger receipt and operation writes.
func TestCustomerReceiptPostingFailureRollsBack(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	customer, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Failed receipt", Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location).Format("2006-01-02")
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Failed receipt account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	service.SetCashPoster(failingReceiptPoster{CashPoster: cashService})
	input := CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID, TotalCents: 100, Currency: "ARS", EffectiveOn: today, Description: "posting failure", ConfirmCredit: true,
		Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID, CashAmountCents: 100, CashCurrency: "ARS", SettlementAmountCents: 100, SettlementCurrency: "ARS"}}}
	if _, err := service.CreateCustomerReceipt(ctx, admin.Principal, input, audit.Entry{}); !errors.Is(err, errInjectedReceiptPosting) {
		t.Fatalf("create error=%v, want injected cash failure", err)
	}
	var receipts, entries, commands int
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM app.customer_receipts WHERE tenant_id=$1),
			(SELECT count(*) FROM app.ledger_entries WHERE tenant_id=$1 AND ledger_id IN (SELECT id FROM app.party_ledgers WHERE tenant_id=$1 AND party_id=$2)),
			(SELECT count(*) FROM app.operation_commands WHERE tenant_id=$1 AND request_id=$3)`, admin.Principal.TenantID, customer.ID, input.RequestID).
			Scan(&receipts, &entries, &commands)
	}); err != nil {
		t.Fatal(err)
	}
	if receipts != 0 || entries != 0 || commands != 0 {
		t.Fatalf("posting failure left receipt facts: receipts=%d entries=%d commands=%d", receipts, entries, commands)
	}
}

// T-007-B101 (R9): audit failure after all receipt and cash writes rolls the transaction back.
func TestCustomerReceiptAuditFailureRollsBack(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	customer, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Audit failed receipt", Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location).Format("2006-01-02")
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Audit failed receipt account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, failingReceiptAudit{}, f.Parties, f.Companies, f.Users, f.Clock)
	service.SetCashPoster(cashService)
	input := CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID, TotalCents: 100, Currency: "ARS", EffectiveOn: today, Description: "audit failure", ConfirmCredit: true,
		Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID, CashAmountCents: 100, CashCurrency: "ARS", SettlementAmountCents: 100, SettlementCurrency: "ARS"}}}
	if _, err := service.CreateCustomerReceipt(ctx, admin.Principal, input, audit.Entry{}); !errors.Is(err, errInjectedReceiptAudit) {
		t.Fatalf("create error=%v, want injected audit failure", err)
	}
	var receipts, movements, parts, commands int
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM app.customer_receipts WHERE tenant_id=$1),
			(SELECT count(*) FROM app.cash_movements WHERE tenant_id=$1 AND account_id=$2),
			(SELECT count(*) FROM app.settlement_parts WHERE tenant_id=$1),
			(SELECT count(*) FROM app.operation_commands WHERE tenant_id=$1 AND request_id=$3)`, admin.Principal.TenantID, *account.AccountID, input.RequestID).
			Scan(&receipts, &movements, &parts, &commands)
	}); err != nil {
		t.Fatal(err)
	}
	if receipts != 0 || movements != 0 || parts != 0 || commands != 0 {
		t.Fatalf("audit failure left receipt facts: receipts=%d movements=%d parts=%d commands=%d", receipts, movements, parts, commands)
	}
}

// T-007-B101 (R9): each receipt write boundary rolls back earlier ledger/cash writes.
func TestCustomerReceiptWriteFailuresRollBack(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	customer, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Command failed receipt", Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location).Format("2006-01-02")
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Command failed receipt account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	for _, needle := range []string{"INSERT INTO app.customer_receipts", "INSERT INTO app.ledger_entries", "INSERT INTO app.cash_movements", "INSERT INTO app.settlement_parts", "INSERT INTO app.operation_commands"} {
		t.Run(needle, func(t *testing.T) {
			runner := injectedReceiptRunner{TxRunner: f.Runner, needle: needle}
			service := NewService(runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
			service.SetCashPoster(cashService)
			input := CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID, TotalCents: 100, Currency: "ARS", EffectiveOn: today, Description: "write failure", ConfirmCredit: true,
				Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID, CashAmountCents: 100, CashCurrency: "ARS", SettlementAmountCents: 100, SettlementCurrency: "ARS"}}}
			if _, err := service.CreateCustomerReceipt(ctx, admin.Principal, input, audit.Entry{}); !errors.Is(err, errInjectedReceiptWrite) {
				t.Fatalf("create error=%v (%#v), want injected %s failure", err, err, needle)
			}
			var receipts, entries, parts, commands int
			if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
				return tx.QueryRow(ctx, `SELECT
					(SELECT count(*) FROM app.customer_receipts WHERE tenant_id=$1 AND ledger_id IN (SELECT id FROM app.party_ledgers WHERE tenant_id=$1 AND party_id=$2)),
					(SELECT count(*) FROM app.ledger_entries WHERE tenant_id=$1 AND ledger_id IN (SELECT id FROM app.party_ledgers WHERE tenant_id=$1 AND party_id=$2) AND kind='customer_receipt'),
					(SELECT count(*) FROM app.settlement_parts WHERE tenant_id=$1 AND operation_id IN (SELECT id FROM app.operations WHERE tenant_id=$1 AND owner='ledger' AND kind='customer_receipt')),
					(SELECT count(*) FROM app.operation_commands WHERE tenant_id=$1 AND request_id=$3)`, admin.Principal.TenantID, customer.ID, input.RequestID).
					Scan(&receipts, &entries, &parts, &commands)
			}); err != nil {
				t.Fatal(err)
			}
			if receipts != 0 || entries != 0 || parts != 0 || commands != 0 {
				t.Fatalf("%s failure left facts: receipts=%d entries=%d parts=%d commands=%d", needle, receipts, entries, parts, commands)
			}
		})
	}
}

func (r *uncertainReceiptRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	r.calls++
	if r.calls > 1 && r.failReconcile {
		return db.ErrUnavailable
	}
	err := r.TxRunner.InTenantTx(ctx, tenantID, fn)
	if r.calls == 1 && err == nil {
		return db.ErrUnavailable
	}
	return err
}

// T-007-B101 (R): a committed receipt is returned after an uncertain COMMIT through command reconciliation.
func TestCustomerReceiptCommitUncertaintyReconciles(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	customer, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Uncertain receipt", Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location).Format("2006-01-02")
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Uncertain receipt account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	runner := &uncertainReceiptRunner{TxRunner: f.Runner}
	service := NewService(runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	service.SetCashPoster(cashService)
	input := CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID, TotalCents: 100, Currency: "ARS", EffectiveOn: today, Description: "uncertain commit", ConfirmCredit: true,
		Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID, CashAmountCents: 100, CashCurrency: "ARS", SettlementAmountCents: 100, SettlementCurrency: "ARS"}}}
	receipt, err := service.CreateCustomerReceipt(ctx, admin.Principal, input, audit.Entry{})
	if err != nil || runner.calls != 2 || receipt.RequestID != input.RequestID || receipt.ResourceID == uuid.Nil || receipt.OperationID == uuid.Nil {
		t.Fatalf("uncertain receipt=%+v err=%v calls=%d", receipt, err, runner.calls)
	}
}

// T-007-B101 (R6): an Operator's customer receipt response exposes its cash
// settlement, but never an account balance or another role's financial data.
func TestCustomerReceiptOperatorResponseOmitsCashBalancesAndLeavesProjectsAlone(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	operator := f.A.Users["operator"]
	customer, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Operator receipt", Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	projectRecord, err := f.Projects.Create(ctx, admin.Principal, project.NewProject{RequestID: uuid.New(), Name: "Unaffected project", CustomerID: customer.ID, Currency: "ARS"}, project.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	var projectRevisionBefore int64
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT revision FROM app.projects WHERE tenant_id=$1 AND id=$2`, admin.Principal.TenantID, projectRecord.ID).Scan(&projectRevisionBefore)
	}); err != nil {
		t.Fatal(err)
	}
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	today := companyToday(t, f)
	todayDate, err := time.Parse("2006-01-02", today)
	if err != nil {
		t.Fatal(err)
	}
	yesterday := todayDate.AddDate(0, 0, -1).Format("2006-01-02")
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Private account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: yesterday}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(service)
	service.SetCashPoster(cashService)
	opening, err := service.CreateOpening(ctx, admin.Principal, OpeningCommand{RequestID: uuid.New(), PartyID: customer.ID, Role: party.RoleCustomer,
		BalanceCents: 40, Currency: "ARS", EffectiveOn: today, Description: "Operator opening history", ConfirmResidual: true}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := service.CreateCustomerReceipt(ctx, operator.Principal, CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID, TotalCents: 100,
		Currency: "ARS", EffectiveOn: yesterday, Description: "A cuenta", ConfirmCredit: true, Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID,
			CashAmountCents: 100, CashCurrency: "ARS", SettlementAmountCents: 100, SettlementCurrency: "ARS", SettlementAmountProvided: true}}}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	// FR-009: the receipt of an Operator carries no cash warnings.
	// The customer credit is not a cash fact, so it is the only warning this receipt may carry.
	if len(receipt.Warnings) != 1 || receipt.Warnings[0] != "customer_credit" {
		t.Fatalf("operator receipt warnings=%v, want only customer_credit", receipt.Warnings)
	}
	// B103: the summary of a customer never carries the partner totals.
	summary, err := service.Summary(ctx, admin.Principal.TenantID, customer.ID, party.RoleCustomer, nil)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(summary)
	if err != nil || strings.Contains(string(encoded), "partner_totals") {
		t.Fatalf("customer summary = %s, %v; want no partner totals", encoded, err)
	}
	router := chi.NewRouter()
	RegisterRoutes(router, service, nil)
	historyRequest := httptest.NewRequest("GET", "/api/v1/parties/"+customer.ID.String()+"/ledgers/customer/entries?currency=ARS&status=all&limit=20", nil)
	historyRequest = historyRequest.WithContext(authz.WithPrincipal(ctx, operator.Principal))
	historyResponse := httptest.NewRecorder()
	router.ServeHTTP(historyResponse, historyRequest)
	var history EntryPage
	if err := json.Unmarshal(historyResponse.Body.Bytes(), &history); err != nil || historyResponse.Code != 200 || len(history.Items) != 2 {
		t.Fatalf("operator history status=%d page=%+v err=%v; want receipt and opening", historyResponse.Code, history, err)
	}
	var receiptSourceID, openingSourceID uuid.UUID
	for _, item := range history.Items {
		switch item.Kind {
		case "customer_receipt":
			receiptSourceID = item.SourceID
		case "party_opening":
			openingSourceID = item.SourceID
		}
	}
	if receiptSourceID != receipt.ResourceID || openingSourceID != opening.ResourceID {
		t.Fatalf("operator history source ids: receipt=%s want=%s opening=%s want=%s items=%+v",
			receiptSourceID, receipt.ResourceID, openingSourceID, opening.ResourceID, history.Items)
	}
	req := httptest.NewRequest("GET", "/api/v1/customer-receipts/"+receiptSourceID.String(), nil)
	req = req.WithContext(authz.WithPrincipal(ctx, operator.Principal))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	if response.Code != 200 {
		t.Fatalf("operator receipt GET status=%d body=%s, want 200", response.Code, response.Body.String())
	}
	var got CustomerReceipt
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil || len(got.Settlements) != 1 {
		t.Fatalf("operator receipt=%+v err=%v", got, err)
	}
	if strings.Contains(response.Body.String(), "balance") || strings.Contains(response.Body.String(), "opening_payables") || strings.Contains(response.Body.String(), "cash_accounts") || strings.Contains(response.Body.String(), "partner_totals") {
		t.Fatalf("operator response exposed cash balance/private role data: %s", response.Body.String())
	}
	detailRequest := httptest.NewRequest("GET", "/api/v1/ledger-operations/"+receipt.OperationID.String(), nil)
	detailRequest = detailRequest.WithContext(authz.WithPrincipal(ctx, operator.Principal))
	detailResponse := httptest.NewRecorder()
	router.ServeHTTP(detailResponse, detailRequest)
	if detailResponse.Code != 403 {
		t.Fatalf("operator private operation detail status=%d body=%s, want 403", detailResponse.Code, detailResponse.Body.String())
	}
	var projectRevisionAfter int64
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT revision FROM app.projects WHERE tenant_id=$1 AND id=$2`, admin.Principal.TenantID, projectRecord.ID).Scan(&projectRevisionAfter)
	}); err != nil {
		t.Fatal(err)
	}
	if projectRevisionAfter != projectRevisionBefore {
		t.Fatalf("a-account receipt changed project revision from %d to %d", projectRevisionBefore, projectRevisionAfter)
	}
}

// T-007-B101 (R15, N-2, INV-19): reconciliation waits on the existing party role row before
// checking a command that may still be uncommitted. The unlocked control sees no row.
func TestCustomerReceiptReconciliationWaitsForRoleLock(t *testing.T) {
	for _, variant := range []string{"commit", "rollback", "held past timeout"} {
		t.Run(variant, func(t *testing.T) {
			var runner *receiptBarrierRunner
			f := newReceiptScenario(t)
			ctx := context.Background()
			admin := f.A.Users["admin"]
			customer, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Reconcile customer", Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
			if err != nil {
				t.Fatal(err)
			}
			cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
			location, err := time.LoadLocation(f.A.Details.Timezone)
			if err != nil {
				t.Fatal(err)
			}
			today := f.Clock.Now().In(location).Format("2006-01-02")
			account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Reconcile account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
			if err != nil {
				t.Fatal(err)
			}
			input := CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID, TotalCents: 100, Currency: "ARS", EffectiveOn: today,
				Description: "reconcile role lock", ConfirmCredit: true,
				Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID, CashAmountCents: 100, CashCurrency: "ARS", SettlementAmountCents: 100, SettlementCurrency: "ARS"}}}
			fingerprint, err := operation.Fingerprint(struct {
				PartyID                     uuid.UUID
				ProjectID                   *uuid.UUID
				Total                       int64
				Currency, Date, Description string
				Confirm                     bool
				Settlements                 []ReceiptPart
			}{input.PartyID, input.ProjectID, input.TotalCents, input.Currency, input.EffectiveOn, input.Description, input.ConfirmCredit, input.Settlements})
			if err != nil {
				t.Fatal(err)
			}
			runner = &receiptBarrierRunner{TxRunner: f.Runner, request: input.RequestID}
			service := NewService(runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
			service.SetCashPoster(cashService)
			watch := ledgerMonitor(t)
			var reconciledReceipt CommandReceipt
			var reconciledFound bool
			var reconcileErr error
			reconciled := make(chan struct{})
			controlFound := true
			runner.hold = func(holdCtx context.Context, tx db.Tx, pid int32) error {
				if err := f.Runner.InTenantTx(holdCtx, admin.Principal.TenantID, func(ctx context.Context, controlTx db.Tx) error {
					return controlTx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app.operation_commands WHERE request_id = $1)`, input.RequestID).Scan(&controlFound)
				}); err != nil {
					return err
				}
				go func() {
					runner.watchQueries.Store(true)
					reconciledReceipt, reconciledFound, reconcileErr = service.reconcileCustomerReceiptCommand(context.Background(), admin.Principal, input, fingerprint)
					runner.watchQueries.Store(false)
					close(reconciled)
				}()
				blockedQuery, err := waitLedgerBlockedBy(t, watch, pid, reconciled)
				if err != nil {
					return err
				}
				lowerQuery := strings.ToLower(blockedQuery)
				if variant == "held past timeout" && !strings.Contains(lowerQuery, "app.parties") {
					return fmt.Errorf("reconciliation timed out before waiting on party lock: %s", blockedQuery)
				}
				if variant != "held past timeout" && !strings.Contains(lowerQuery, "app.parties") && !strings.Contains(lowerQuery, "app.party_roles") {
					return fmt.Errorf("reconciliation waited on unexpected relation query: %s", blockedQuery)
				}
				if strings.Contains(lowerQuery, "cash_books") || strings.Contains(lowerQuery, "operations") {
					return fmt.Errorf("reconciliation waited on a forbidden relation query: %s", blockedQuery)
				}
				switch variant {
				case "rollback":
					return errLedgerForcedRollback
				case "held past timeout":
					select {
					case <-reconciled:
					case <-time.After(10 * time.Second):
						return errors.New("reconciliation did not finish while the role lock was held")
					}
				}
				return nil
			}
			runner.armed.Store(true)
			created, createErr := service.CreateCustomerReceipt(ctx, admin.Principal, input, audit.Entry{})
			// A create that fails before the barrier never starts the reconciliation.
			if runner.armed.Load() {
				t.Fatalf("create never reached the barrier: %v", createErr)
			}
			<-reconciled
			runner.queryMu.Lock()
			reconcileQueries := append([]string(nil), runner.queries...)
			runner.queryMu.Unlock()
			for _, query := range reconcileQueries {
				lowerQuery := strings.ToLower(query)
				if strings.Contains(lowerQuery, "cash_books") || strings.Contains(lowerQuery, "app.operations") {
					t.Fatalf("reconciliation issued a forbidden cash/operation query: %s", query)
				}
			}
			if variant == "commit" || variant == "rollback" {
				sawRoleLock := false
				for _, query := range reconcileQueries {
					if strings.Contains(strings.ToLower(query), "lockpartyrole") {
						sawRoleLock = true
						break
					}
				}
				if !sawRoleLock {
					t.Fatalf("reconciliation did not execute LockPartyRole after party lock was released; queries=%v", reconcileQueries)
				}
			}
			if controlFound {
				t.Fatal("unlocked control unexpectedly saw the uncommitted operation command")
			}
			switch variant {
			case "commit":
				if createErr != nil || !reconciledFound || reconcileErr != nil || !reflect.DeepEqual(reconciledReceipt, created) {
					t.Fatalf("create=%+v, %v; reconciled=%+v, found=%t, %v", created, createErr, reconciledReceipt, reconciledFound, reconcileErr)
				}
			case "rollback":
				if !errors.Is(createErr, errLedgerForcedRollback) || reconciledFound || reconcileErr != nil {
					t.Fatalf("create error=%v, reconciled found=%t error=%v; want rollback and proved absence", createErr, reconciledFound, reconcileErr)
				}
			case "held past timeout":
				if createErr != nil || reconciledFound || !errors.Is(reconcileErr, db.ErrUnavailable) {
					t.Fatalf("create error=%v, reconciled found=%t error=%v; want committed create and unavailable reconciliation", createErr, reconciledFound, reconcileErr)
				}
			}
		})
	}
}

// T-007-B101 (R4): unrelated customer receipts in one company serialize only as cash writers,
// without taking a shared CashBook lock before their promotion to a writer.
func TestConcurrentCustomerReceiptsDoNotDeadlockCashBook(t *testing.T) {
	f := newReceiptScenario(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	admin := f.A.Users["admin"]
	var customers [2]uuid.UUID
	for i := range customers {
		created, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Concurrent receipt customer " + string(rune('A'+i)), Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
		if err != nil {
			t.Fatal(err)
		}
		customers[i] = created.ID
	}
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location).Format("2006-01-02")
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Concurrent receipt account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	service.SetCashPoster(cashService)
	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, len(customers))
	for _, customerID := range customers {
		wg.Add(1)
		go func(customerID uuid.UUID) {
			defer wg.Done()
			<-start
			_, err := service.CreateCustomerReceipt(ctx, admin.Principal, CustomerReceiptCommand{
				RequestID: uuid.New(), PartyID: customerID, TotalCents: 500, Currency: "ARS", EffectiveOn: today,
				Description: "Concurrent receipt", ConfirmCredit: true,
				Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID, CashAmountCents: 500, CashCurrency: "ARS", SettlementAmountCents: 500, SettlementCurrency: "ARS"}},
			}, audit.Entry{})
			errs <- err
		}(customerID)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent customer receipt: %v", err)
		}
	}
}

type firstReceiptGate struct {
	CashPoster
	entered chan struct{}
	release chan struct{}
	mu      sync.Mutex
	first   bool
}

func (g *firstReceiptGate) PostInTx(ctx context.Context, tx db.Tx, p authz.Principal, posting cash.Posting) (cash.PostingReceipt, error) {
	g.mu.Lock()
	gate := !g.first
	g.first = true
	g.mu.Unlock()
	if gate {
		close(g.entered)
		select {
		case <-g.release:
		case <-ctx.Done():
			return cash.PostingReceipt{}, ctx.Err()
		}
	}
	return g.CashPoster.PostInTx(ctx, tx, p, posting)
}

type receiptAttemptRunner struct {
	db.TxRunner
	started chan struct{}
	mu      sync.Mutex
	calls   int
}

func (r *receiptAttemptRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	r.mu.Lock()
	r.calls++
	call := r.calls
	r.mu.Unlock()
	if call == 2 {
		close(r.started)
	}
	return r.TxRunner.InTenantTx(ctx, tenantID, fn)
}

// T-007-B101 (R6): the second receipt waits on the customer role lock and rechecks the changed balance.
func TestConcurrentCustomerReceiptRechecksCreditAfterWaitingForRoleLock(t *testing.T) {
	f := newReceiptScenario(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	admin := f.A.Users["admin"]
	customer, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Concurrent credit customer", Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location).Format("2006-01-02")
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Concurrent credit account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	gate := &firstReceiptGate{CashPoster: cashService, entered: make(chan struct{}), release: make(chan struct{})}
	runner := &receiptAttemptRunner{TxRunner: f.Runner, started: make(chan struct{})}
	service := NewService(runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	service.SetCashPoster(gate)
	input := CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID, TotalCents: 500, Currency: "ARS", EffectiveOn: today, Description: "first confirmed credit", ConfirmCredit: true,
		Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID, CashAmountCents: 500, CashCurrency: "ARS", SettlementAmountCents: 500, SettlementCurrency: "ARS"}}}
	firstDone := make(chan error, 1)
	go func() {
		_, err := service.CreateCustomerReceipt(ctx, admin.Principal, input, audit.Entry{})
		firstDone <- err
	}()
	select {
	case <-gate.entered:
	case <-ctx.Done():
		t.Fatal("first receipt did not reach cash posting gate")
	}
	second := input
	second.RequestID = uuid.New()
	second.ConfirmCredit = false
	secondDone := make(chan error, 1)
	go func() {
		_, err := service.CreateCustomerReceipt(ctx, admin.Principal, second, audit.Entry{})
		secondDone <- err
	}()
	select {
	case <-runner.started:
	case <-ctx.Done():
		close(gate.release)
		t.Fatal("second receipt transaction did not start")
	}
	select {
	case err := <-secondDone:
		close(gate.release)
		t.Fatalf("second receipt finished before first released its role lock: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	close(gate.release)
	if err := <-firstDone; err != nil {
		t.Fatalf("first receipt: %v", err)
	}
	if err := <-secondDone; !errors.Is(err, ErrReceiptCreditConfirmation) {
		t.Fatalf("second receipt error=%v, want credit confirmation after refreshed balance", err)
	}
	var receipts int
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.customer_receipts WHERE tenant_id=$1 AND ledger_id IN (SELECT id FROM app.party_ledgers WHERE tenant_id=$1 AND party_id=$2)`, admin.Principal.TenantID, customer.ID).Scan(&receipts)
	}); err != nil {
		t.Fatal(err)
	}
	if receipts != 1 {
		t.Fatalf("committed customer receipts=%d, want only first", receipts)
	}
}

// receiptEmail returns a contact address: a party needs a phone or an email.
func receiptEmail() *string {
	email := uuid.NewString() + "@example.test"
	return &email
}

// receiptScenario seeds the cash book and the system categories that a registration creates.
func newReceiptScenario(t testing.TB) *e2e.Scenario {
	t.Helper()
	return e2e.NewWithSeeder(t, pgtest.AppPool(t), receiptSeeder{settings: settings.NewTemplateSeeder(clock.Real{})})
}

type receiptSeeder struct{ settings industrytemplate.Seeder }

func (s receiptSeeder) Seed(ctx context.Context, tx db.Tx, input industrytemplate.SeedInput) error {
	if err := s.settings.Seed(ctx, tx, input); err != nil {
		return err
	}
	return cash.Seeder{}.Seed(ctx, tx, input)
}
