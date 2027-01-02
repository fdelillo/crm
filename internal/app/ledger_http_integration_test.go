//go:build integration

package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/ledger"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
)

type recordingCostProjectLocker struct {
	ledger.CostProjectLocker
	lockCalls   atomic.Int64
	labelsError error
}

func (r *recordingCostProjectLocker) ProjectLabelsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) ([]references.ProjectLabel, error) {
	if r.labelsError != nil {
		return nil, r.labelsError
	}
	return r.CostProjectLocker.ProjectLabelsInTx(ctx, tx, tenantID, ids)
}

func (r *recordingCostProjectLocker) LockCostProjectsInTx(ctx context.Context, tx db.Tx, p authz.Principal, ids []uuid.UUID) ([]references.CostProject, error) {
	r.lockCalls.Add(1)
	return r.CostProjectLocker.LockCostProjectsInTx(ctx, tx, p, ids)
}

type uncertainPurchaseRunner struct {
	db.TxRunner
	calls atomic.Int64
}

func (r *uncertainPurchaseRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	call := r.calls.Add(1)
	err := r.TxRunner.InTenantTx(ctx, tenantID, fn)
	if call == 1 && err == nil {
		return db.ErrUnavailable // simulate a successful COMMIT whose acknowledgement was lost
	}
	return err
}

func TestRemovedCustomerRoleLedgerRemainsReadableOverHTTP(t *testing.T) {
	f := e2e.New(t, pgtest.AppPool(t))
	admin := f.A.Users["admin"]
	ctx := context.Background()
	email := "removed-ledger-role@example.test"
	created, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Removed ledger role", Email: &email,
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	ledgerService := ledger.NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(ledgerService)
	if err := f.Parties.RemoveRole(ctx, admin.Principal, created.ID, party.RoleCustomer, party.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	root := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, nil, ledgerService),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()}, app.NewCommonMiddleware(f.Logger, true, nil))
	rec := isolationRequest(t, root, ctx, admin.Cookie, "GET", "/api/v1/parties/"+created.ID.String()+"/ledgers/customer", "", nil, "", 200)
	if rec.Code != 200 {
		t.Fatalf("status=%d body=%s, want history available for removed role", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"opening_payables"`) {
		t.Fatalf("customer ledger leaked private opening_payables: %s", rec.Body.String())
	}
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	body := `{"request_id":"` + uuid.NewString() + `","balance":{"amount_cents":1,"currency":"ARS"},"effective_on":"` + f.Clock.Now().In(location).Format("2006-01-02") + `","description":"retired role","confirm_residual":true}`
	opening := isolationRequest(t, root, ctx, admin.Cookie, "POST", "/api/v1/parties/"+created.ID.String()+"/ledgers/customer/openings", "application/json", []byte(body), "", 409)
	if !strings.Contains(opening.Body.String(), `"code":"invalid_state"`) {
		t.Fatalf("retired role opening response=%s, want 409 invalid_state", opening.Body.String())
	}
}

// T-007-B102 (R16): private operation detail returns ledger resources only to finance managers.
func TestLedgerOperationDetailIsPrivateAndTenantScoped(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	ledgerService := ledger.NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(ledgerService)
	api := app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, nil, ledgerService)
	root := app.NewRootHandler(app.RootDeps{API: api, Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()}, app.NewCommonMiddleware(f.Logger, true, nil))
	email := uuid.NewString() + "@example.test"
	customer, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Private detail customer", Email: &email, Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	opening, err := ledgerService.CreateOpening(ctx, admin.Principal, ledger.OpeningCommand{RequestID: uuid.New(), PartyID: customer.ID, Role: party.RoleCustomer,
		BalanceCents: 125, Currency: "ARS", EffectiveOn: f.Clock.Now().In(location).Format("2006-01-02"), Description: "Residual", ConfirmResidual: true}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/ledger-operations/" + opening.OperationID.String()
	adminResponse := isolationRequest(t, root, ctx, admin.Cookie, http.MethodGet, path, "", nil, "", http.StatusOK)
	if adminResponse.Code != http.StatusOK || !strings.Contains(adminResponse.Body.String(), `"kind":"party_opening"`) || !strings.Contains(adminResponse.Body.String(), `"kind":"opening"`) {
		t.Fatalf("admin detail status=%d body=%s, want opening detail", adminResponse.Code, adminResponse.Body.String())
	}
	operatorResponse := isolationRequest(t, root, ctx, f.A.Users["operator"].Cookie, http.MethodGet, path, "", nil, "", http.StatusForbidden)
	if operatorResponse.Code != http.StatusForbidden {
		t.Fatalf("operator detail status=%d body=%s, want 403", operatorResponse.Code, operatorResponse.Body.String())
	}
	foreignResponse := isolationRequest(t, root, ctx, f.B.Users["admin"].Cookie, http.MethodGet, path, "", nil, "", http.StatusNotFound)
	if foreignResponse.Code != http.StatusNotFound {
		t.Fatalf("foreign detail status=%d body=%s, want 404", foreignResponse.Code, foreignResponse.Body.String())
	}
}

// T-007-B102 (R8/Q5): real void route enforces tenant/role access and persists one exact command, tombstone, and audit pair.
func TestLedgerVoidRouteAndReplay(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	ledgerService := ledger.NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(ledgerService)
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock,
		cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	api := app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, cashService, ledgerService)
	root := app.NewRootHandler(app.RootDeps{API: api, Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()}, app.NewCommonMiddleware(f.Logger, true, nil))
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location).Format("2006-01-02")
	email := uuid.NewString() + "@example.test"
	customer, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Route void customer", Email: &email, Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Route void account", Type: "bank", Currency: "ARS",
		OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	opening, err := ledgerService.CreateOpening(ctx, admin.Principal, ledger.OpeningCommand{RequestID: uuid.New(), PartyID: customer.ID,
		Role: party.RoleCustomer, BalanceCents: 50, Currency: "ARS", EffectiveOn: today, Description: "Route opening", ConfirmResidual: true}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := ledgerService.CreateCustomerReceipt(ctx, admin.Principal, ledger.CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID,
		TotalCents: 10, Currency: "ARS", EffectiveOn: today, Description: "Route receipt", ConfirmCredit: true,
		Settlements: []ledger.ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID, CashAmountCents: 10, CashCurrency: "ARS", SettlementAmountCents: 10, SettlementCurrency: "ARS", SettlementAmountProvided: true}}}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	detail := func(operationID uuid.UUID) ledger.PrivateOperation {
		t.Helper()
		rec := isolationRequest(t, root, ctx, admin.Cookie, http.MethodGet, "/api/v1/ledger-operations/"+operationID.String(), "", nil, "", http.StatusOK)
		var got ledger.PrivateOperation
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	checkDetail := func(got ledger.PrivateOperation, resource string, resourceID uuid.UUID, amount, running int64, settlements int, voidReason string) {
		t.Helper()
		if len(got.Resources) != 1 || got.Resources[0].Kind != resource || got.Resources[0].ID != resourceID ||
			got.PartyID != customer.ID || got.Role != party.RoleCustomer || got.EffectiveOn != today ||
			got.ApplicationCount != 0 || len(got.Allocations) != 0 || len(got.Settlements) != settlements ||
			len(got.Entries) != 1 || got.Entries[0].Amount.AmountCents != amount || got.Entries[0].RunningBalance.AmountCents != running ||
			got.Entries[0].Author.ID != admin.Principal.UserID || got.Author.ID != admin.Principal.UserID {
			t.Fatalf("operation detail = %+v, want %s %s amount %d balance %d with %d settlements", got, resource, resourceID, amount, running, settlements)
		}
		if voidReason == "" && got.Void != nil || voidReason != "" && (got.Void == nil || got.Void.Reason != voidReason) {
			t.Fatalf("operation detail void = %+v, want reason %q", got.Void, voidReason)
		}
	}
	checkDetail(detail(opening.OperationID), "opening", opening.ResourceID, 50, 50, 0, "")
	active := detail(receipt.OperationID)
	checkDetail(active, "receipt", receipt.ResourceID, -10, 40, 1, "")
	if part := active.Settlements[0]; part.Account.ID != *account.AccountID || part.Cash.AmountCents != 10 || part.Settled.AmountCents != 10 {
		t.Fatalf("operation detail settlement = %+v, want 10 into the account", part)
	}
	post := func(operationID, requestID uuid.UUID, reason string, want int) {
		t.Helper()
		body := fmt.Sprintf(`{"request_id":%q,"reason":%q}`, requestID.String(), reason)
		rec := isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/operations/"+operationID.String()+"/void", "application/json", []byte(body), "", want)
		if rec.Code != want {
			t.Fatalf("void status=%d body=%s, want %d", rec.Code, rec.Body.String(), want)
		}
	}
	openingVoidRequest := uuid.New()
	post(opening.OperationID, openingVoidRequest, "Error de PIN: opening correction", http.StatusOK)
	post(opening.OperationID, openingVoidRequest, "Error de PIN: opening correction", http.StatusOK)
	post(opening.OperationID, openingVoidRequest, "different reason", http.StatusConflict)
	// With the opening voided, the active receipt is all that is left in the book.
	checkDetail(detail(opening.OperationID), "opening", opening.ResourceID, 50, 0, 0, "Error de PIN: opening correction")
	checkDetail(detail(receipt.OperationID), "receipt", receipt.ResourceID, -10, -10, 1, "")
	receiptVoidRequest := uuid.New()
	post(receipt.OperationID, receiptVoidRequest, "token: 123", http.StatusOK)
	checkDetail(detail(receipt.OperationID), "receipt", receipt.ResourceID, -10, 0, 1, "token: 123")
	operatorRec := isolationRequest(t, root, ctx, f.A.Users["operator"].Cookie, http.MethodPost,
		"/api/v1/operations/"+opening.OperationID.String()+"/void", "application/json", []byte(fmt.Sprintf(`{"request_id":%q,"reason":"operator"}`, uuid.NewString())), "", http.StatusForbidden)
	if operatorRec.Code != http.StatusForbidden {
		t.Fatalf("operator void status=%d body=%s, want 403", operatorRec.Code, operatorRec.Body.String())
	}
	foreignRec := isolationRequest(t, root, ctx, f.B.Users["admin"].Cookie, http.MethodPost,
		"/api/v1/operations/"+opening.OperationID.String()+"/void", "application/json", []byte(fmt.Sprintf(`{"request_id":%q,"reason":"foreign"}`, uuid.NewString())), "", http.StatusNotFound)
	if foreignRec.Code != http.StatusNotFound {
		t.Fatalf("foreign tenant void status=%d body=%s, want 404", foreignRec.Code, foreignRec.Body.String())
	}
	var openingVoidRows, openingCommandRows, openingCommandMatchRows, receiptVoidRows, receiptCommandRows, receiptCommandMatchRows int
	var openingAuditRows, receiptLedgerAuditRows, receiptCashAuditRows, openingReasonRows, receiptReasonRows int
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.operation_voids WHERE tenant_id=$1 AND operation_id=$2 AND actor_user_id=$3 AND reason=$4`, admin.Principal.TenantID, opening.OperationID, admin.Principal.UserID, "Error de PIN: opening correction").Scan(&openingVoidRows); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE request_id=$3) FROM app.operation_commands WHERE tenant_id=$1 AND command_kind='operation.void' AND operation_id=$2 AND target_id=$2`, admin.Principal.TenantID, opening.OperationID, openingVoidRequest).Scan(&openingCommandRows, &openingCommandMatchRows); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.operation_voids WHERE tenant_id=$1 AND operation_id=$2 AND actor_user_id=$3 AND reason=$4`, admin.Principal.TenantID, receipt.OperationID, admin.Principal.UserID, "token: 123").Scan(&receiptVoidRows); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE request_id=$3) FROM app.operation_commands WHERE tenant_id=$1 AND command_kind='operation.void' AND operation_id=$2 AND target_id=$2`, admin.Principal.TenantID, receipt.OperationID, receiptVoidRequest).Scan(&receiptCommandRows, &receiptCommandMatchRows); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log WHERE tenant_id=$1 AND target_id=$2 AND action='operation.voided' AND data->>'owner'='ledger' AND data->>'kind'='party_opening' AND NOT (data ? 'reason')`, admin.Principal.TenantID, opening.OperationID).Scan(&openingAuditRows); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log WHERE tenant_id=$1 AND target_id=$2 AND action='operation.voided' AND data->>'owner'='ledger' AND data->>'kind'='customer_receipt' AND NOT (data ? 'reason')`, admin.Principal.TenantID, receipt.OperationID).Scan(&receiptLedgerAuditRows); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log WHERE tenant_id=$1 AND target_id=$2 AND action='cash.operation_voided' AND data->>'kind'='customer_receipt' AND NOT (data ? 'reason') AND NOT (data ? 'owner')`, admin.Principal.TenantID, receipt.OperationID).Scan(&receiptCashAuditRows); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log WHERE tenant_id=$1 AND target_id=$2 AND action IN ('operation.voided','cash.operation_voided') AND data ? 'reason'`, admin.Principal.TenantID, opening.OperationID).Scan(&openingReasonRows); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log WHERE tenant_id=$1 AND target_id=$2 AND action IN ('operation.voided','cash.operation_voided') AND data ? 'reason'`, admin.Principal.TenantID, receipt.OperationID).Scan(&receiptReasonRows)
	}); err != nil {
		t.Fatal(err)
	}
	if openingVoidRows != 1 || openingCommandRows != 1 || openingCommandMatchRows != 1 || openingAuditRows != 1 || openingReasonRows != 0 || receiptVoidRows != 1 || receiptCommandRows != 1 || receiptCommandMatchRows != 1 || receiptLedgerAuditRows != 1 || receiptCashAuditRows != 1 || receiptReasonRows != 0 {
		t.Fatalf("void persistence: opening tombstones/commands/match/audit/reason=%d/%d/%d/%d/%d receipt tombstones/commands/match/ledger audit/cash audit/reason=%d/%d/%d/%d/%d/%d; want 1/1/1/1/0 and 1/1/1/1/1/0", openingVoidRows, openingCommandRows, openingCommandMatchRows, openingAuditRows, openingReasonRows, receiptVoidRows, receiptCommandRows, receiptCommandMatchRows, receiptLedgerAuditRows, receiptCashAuditRows, receiptReasonRows)
	}
}

// T-007-F2-A: purchase create/read/list and the shared 006 void route use real tenant-scoped services.
func TestPurchaseRoutesAndVoidAreTenantScoped(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	ledgerService := ledger.NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(ledgerService)
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock,
		cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	api := app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, cashService, ledgerService)
	projectLocks := &recordingCostProjectLocker{CostProjectLocker: f.Projects}
	ledgerService.SetCostProjects(projectLocks)
	root := app.NewRootHandler(app.RootDeps{API: api, Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()}, app.NewCommonMiddleware(f.Logger, true, nil))
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location).Format("2006-01-02")
	supplier := createPartyAs(t, f, f.A, "HTTP supplier", "11 4567-8901", party.RoleSupplier)
	category, err := f.Settings.CreateCategory(ctx, admin.Principal, "Purchase expense", "expense", settings.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	projectCustomer := createPartyAs(t, f, f.A, "Cost customer", "11 4567-8902", party.RoleCustomer)
	costProject := createProjectAs(t, f, f.A, projectCustomer.ID, "Cost project")
	requestID := uuid.New()
	dueYesterday := f.Clock.Now().In(location).AddDate(0, 0, -1).Format("2006-01-02")
	body := []byte(fmt.Sprintf(`{"request_id":"%s","supplier_id":"%s","effective_on":"%s","purchase":{"amount":{"amount_cents":101,"currency":"ARS"},"category_id":"%s","description":"Freight","receipt_number":"INV-1","due_on":"%s","allocations":[{"project_id":"%s","amount":{"amount_cents":51,"currency":"ARS"}}]}}`, requestID, supplier.ID, today, category.ID, dueYesterday, costProject.ID))
	created := isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", body, "", http.StatusCreated)
	var purchase ledger.PurchaseReceipt
	if err := json.Unmarshal(created.Body.Bytes(), &purchase); err != nil {
		t.Fatal(err)
	}
	checkLedgerLink := func(want bool) {
		t.Helper()
		var state project.IdentityChangeState
		if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
			var err error
			state, err = ledgerService.CheckIdentityChangeInTx(ctx, tx, admin.Principal.TenantID, costProject.ID)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if state.HasCommittedLinks != want {
			t.Fatalf("ledger link state=%+v, want committed=%v", state, want)
		}
	}
	checkLedgerLink(true)
	if purchase.ResourceID == uuid.Nil || len(purchase.RelatedResourceIDs) != 1 {
		t.Fatalf("purchase response=%s", created.Body.String())
	}
	var debit, cashRows, purchaseAudit int64
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT signed_amount_cents FROM app.ledger_entries WHERE tenant_id=$1 AND operation_id=$2`, admin.Principal.TenantID, purchase.OperationID).Scan(&debit); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.cash_movements WHERE tenant_id=$1 AND operation_id=$2`, admin.Principal.TenantID, purchase.OperationID).Scan(&cashRows); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log WHERE tenant_id=$1 AND target_id=$2 AND action='supplier_purchase.created'`, admin.Principal.TenantID, purchase.ResourceID).Scan(&purchaseAudit)
	}); err != nil {
		t.Fatal(err)
	}
	if debit != -101 || cashRows != 0 || purchaseAudit != 1 {
		t.Fatalf("purchase accounting debit=%d cash rows=%d audit=%d, want -101/0/1", debit, cashRows, purchaseAudit)
	}
	uncertainRunner := &uncertainPurchaseRunner{TxRunner: f.Runner}
	uncertainService := ledger.NewService(uncertainRunner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	uncertainService.SetPurchaseCategories(f.Settings)
	uncertainService.SetCostProjects(f.Projects)
	uncertainInput := ledger.PurchaseCommand{RequestID: uuid.New(), SupplierID: supplier.ID, EffectiveOn: today, AmountCents: 23, Currency: "ARS", CategoryID: category.ID, Description: "COMMIT acknowledgement lost"}
	uncertainReceipt, uncertainErr := uncertainService.CreatePurchase(ctx, admin.Principal, uncertainInput, audit.Entry{})
	if uncertainErr != nil || uncertainRunner.calls.Load() != 2 || uncertainReceipt.RequestID != uncertainInput.RequestID {
		t.Fatalf("uncertain purchase receipt=%+v err=%v calls=%d", uncertainReceipt, uncertainErr, uncertainRunner.calls.Load())
	}
	assertRejectedPurchaseDoesNotWrite := func(label, requestBody string, status int) {
		t.Helper()
		var before [5]int64
		readCounts := func(dst *[5]int64) error {
			return f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
				queries := []string{
					`SELECT count(*) FROM app.purchases WHERE tenant_id=$1`,
					`SELECT count(*) FROM app.operations WHERE tenant_id=$1`,
					`SELECT count(*) FROM app.ledger_entries WHERE tenant_id=$1`,
					`SELECT count(*) FROM app.ledger_cost_allocations WHERE tenant_id=$1`,
					`SELECT count(*) FROM app.audit_log WHERE tenant_id=$1`,
				}
				for i, query := range queries {
					if err := tx.QueryRow(ctx, query, admin.Principal.TenantID).Scan(&dst[i]); err != nil {
						return err
					}
				}
				return nil
			})
		}
		if err := readCounts(&before); err != nil {
			t.Fatal(err)
		}
		isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", []byte(requestBody), "", status)
		var after [5]int64
		if err := readCounts(&after); err != nil {
			t.Fatal(err)
		}
		if before != after {
			t.Fatalf("%s rejection wrote rows (purchases, operations, ledger entries, allocations, audit): %v -> %v", label, before, after)
		}
	}
	// HTTP boundaries: 100 distinct project allocations are accepted; 101 are rejected without writes.
	manyProjects := make([]project.Project, 100)
	for i := range manyProjects {
		manyProjects[i] = createProjectAs(t, f, f.A, projectCustomer.ID, fmt.Sprintf("Allocation project %03d", i))
	}
	type httpAllocation struct {
		ProjectID uuid.UUID `json:"project_id"`
		Amount    struct {
			AmountCents int64  `json:"amount_cents"`
			Currency    string `json:"currency"`
		} `json:"amount"`
	}
	allocations := make([]httpAllocation, len(manyProjects))
	for i, item := range manyProjects {
		allocations[i].ProjectID = item.ID
		allocations[i].Amount.AmountCents = 1
		allocations[i].Amount.Currency = "ARS"
	}
	makeAllocatedBody := func(requestID uuid.UUID, projectIDs []project.Project, currency string, amount int64) string {
		items := make([]httpAllocation, len(projectIDs))
		for i, item := range projectIDs {
			items[i].ProjectID = item.ID
			items[i].Amount.Currency = currency
			items[i].Amount.AmountCents = amount / int64(len(projectIDs))
		}
		payload := struct {
			RequestID   uuid.UUID `json:"request_id"`
			SupplierID  uuid.UUID `json:"supplier_id"`
			EffectiveOn string    `json:"effective_on"`
			Purchase    struct {
				Amount struct {
					AmountCents int64  `json:"amount_cents"`
					Currency    string `json:"currency"`
				} `json:"amount"`
				CategoryID  uuid.UUID        `json:"category_id"`
				Description string           `json:"description"`
				Allocations []httpAllocation `json:"allocations"`
			} `json:"purchase"`
		}{RequestID: requestID, SupplierID: supplier.ID, EffectiveOn: today}
		payload.Purchase.Amount.AmountCents = amount
		payload.Purchase.Amount.Currency = currency
		payload.Purchase.CategoryID = category.ID
		payload.Purchase.Description = "S2 allocation boundary"
		payload.Purchase.Allocations = items
		encoded, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		return string(encoded)
	}
	isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", []byte(makeAllocatedBody(uuid.New(), manyProjects, "ARS", 100)), "", http.StatusCreated)
	tooMany := append(append([]project.Project(nil), manyProjects...), project.Project{ID: uuid.New()})
	assertRejectedPurchaseDoesNotWrite("101 allocations", makeAllocatedBody(uuid.New(), tooMany, "ARS", 101), http.StatusUnprocessableEntity)
	duplicateBody := makeAllocatedBody(uuid.New(), []project.Project{manyProjects[0], manyProjects[0]}, "ARS", 2)
	assertRejectedPurchaseDoesNotWrite("duplicate project", duplicateBody, http.StatusUnprocessableEntity)
	foreignCustomer := createPartyAs(t, f, f.B, "Foreign allocation customer", "11 4567-8910", party.RoleCustomer)
	foreignProject := createProjectAs(t, f, f.B, foreignCustomer.ID, "Foreign allocation project")
	assertRejectedPurchaseDoesNotWrite("foreign project", makeAllocatedBody(uuid.New(), []project.Project{foreignProject}, "ARS", 1), http.StatusNotFound)
	assertRejectedPurchaseDoesNotWrite("missing project", makeAllocatedBody(uuid.New(), []project.Project{{ID: uuid.New()}}, "ARS", 1), http.StatusNotFound)
	closedCostProject := createProjectAs(t, f, f.A, projectCustomer.ID, "Closed cost project")
	stages, err := f.Settings.ListStages(ctx, admin.Principal)
	if err != nil {
		t.Fatal(err)
	}
	var lostStage uuid.UUID
	for _, stage := range stages {
		if stage.Type == "lost" {
			lostStage = stage.ID
			break
		}
	}
	if lostStage == uuid.Nil {
		t.Fatal("fixture has no lost stage")
	}
	if _, err := f.Projects.MoveStage(ctx, admin.Principal, closedCostProject.ID, 1, lostStage, project.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", []byte(makeAllocatedBody(uuid.New(), []project.Project{closedCostProject}, "ARS", 1)), "", http.StatusCreated)
	otherCurrencyProject := createProjectAs(t, f, f.A, projectCustomer.ID, "USD cost project")
	usd, currencyReason := "USD", "Project cost currency test"
	if _, err := f.Projects.Update(ctx, admin.Principal, otherCurrencyProject.ID, project.ProjectChanges{ExpectedRevision: 1, Currency: &usd, CurrencyChangeReason: &currencyReason}, project.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", []byte(makeAllocatedBody(uuid.New(), []project.Project{otherCurrencyProject}, "USD", 1)), "", http.StatusCreated)
	// Two supplier commands request the same pair in opposite order. The project adapter sorts
	// IDs before taking row locks, so both requests should finish without a deadlock.
	secondSupplier := createPartyAs(t, f, f.A, "Reverse lock supplier", "11 4567-8911", party.RoleSupplier)
	reverseProjects := []project.Project{manyProjects[0], manyProjects[1]}
	forwardProjects := []project.Project{reverseProjects[0], reverseProjects[1]}
	backwardProjects := []project.Project{reverseProjects[1], reverseProjects[0]}
	forwardBody := makeAllocatedBody(uuid.New(), forwardProjects, "ARS", 2)
	backwardBody := strings.Replace(makeAllocatedBody(uuid.New(), backwardProjects, "ARS", 2), supplier.ID.String(), secondSupplier.ID.String(), 1)
	statuses := make(chan int, 2)
	var concurrent sync.WaitGroup
	for _, requestBody := range []string{forwardBody, backwardBody} {
		concurrent.Add(1)
		go func(body string) {
			defer concurrent.Done()
			request := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/purchases", strings.NewReader(body))
			request.Header.Set("Content-Type", "application/json")
			request.AddCookie(admin.Cookie)
			response := httptest.NewRecorder()
			root.ServeHTTP(response, request)
			statuses <- response.Code
		}(requestBody)
	}
	concurrent.Wait()
	close(statuses)
	for status := range statuses {
		if status != http.StatusCreated {
			t.Fatalf("reverse project lock request status=%d, want 201", status)
		}
	}
	replay := isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", body, "", http.StatusCreated)
	if replay.Body.String() != created.Body.String() {
		t.Fatalf("replay differs: first=%s replay=%s", created.Body.String(), replay.Body.String())
	}
	if _, err := f.Settings.ArchiveCategory(ctx, admin.Principal, category.ID, settings.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	replayAfterCategoryArchive := isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", body, "", http.StatusCreated)
	if replayAfterCategoryArchive.Body.String() != created.Body.String() {
		t.Fatalf("replay after category archive differs: first=%s replay=%s", created.Body.String(), replayAfterCategoryArchive.Body.String())
	}

	// The remaining cases need a usable category, or they would be rejected for the wrong reason.
	if _, err := f.Settings.RestoreCategory(ctx, admin.Principal, category.ID, settings.RequestMeta{}); err != nil {
		t.Fatal(err)
	}

	// Invalid basis-point totals and mixed allocation modes fail through HTTP without persisting a purchase.
	for _, tc := range []struct {
		name, allocation string
		status           int
	}{
		{"zero_bps", `{"project_id":"` + costProject.ID.String() + `","basis_points":0}`, http.StatusUnprocessableEntity},
		{"over_10000_bps", `{"project_id":"` + costProject.ID.String() + `","basis_points":10001}`, http.StatusUnprocessableEntity},
		{"amount_and_bps", `{"project_id":"` + costProject.ID.String() + `","amount":{"amount_cents":1,"currency":"ARS"},"basis_points":5000}`, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var before int64
			if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
				return tx.QueryRow(ctx, `SELECT count(*) FROM app.purchases WHERE tenant_id=$1`, admin.Principal.TenantID).Scan(&before)
			}); err != nil {
				t.Fatal(err)
			}
			invalid := fmt.Sprintf(`{"request_id":"%s","supplier_id":"%s","effective_on":"%s","purchase":{"amount":{"amount_cents":10,"currency":"ARS"},"category_id":"%s","description":"Invalid allocation","allocations":[%s]}}`, uuid.New(), supplier.ID, today, category.ID, tc.allocation)
			isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", []byte(invalid), "", tc.status)
			var after int64
			if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
				return tx.QueryRow(ctx, `SELECT count(*) FROM app.purchases WHERE tenant_id=$1`, admin.Principal.TenantID).Scan(&after)
			}); err != nil {
				t.Fatal(err)
			}
			if after != before {
				t.Fatalf("invalid allocation created purchase: count %d -> %d", before, after)
			}
		})
	}
	conflictBody := strings.Replace(string(body), `"description":"Freight"`, `"description":"Changed"`, 1)
	isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", []byte(conflictBody), "", http.StatusConflict)
	// The receipt is looked up before the content is validated, so each rejection needs its own request_id.
	fresh := func(content string) []byte {
		return []byte(strings.Replace(content, requestID.String(), uuid.NewString(), 1))
	}
	nullBody := strings.Replace(string(body), `"description":"Freight"`, `"description":null`, 1)
	isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", fresh(nullBody), "", http.StatusBadRequest)
	nulDescription := strings.Replace(string(body), `"description":"Freight"`, `"description":"bad\u0000text"`, 1)
	isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", fresh(nulDescription), "", http.StatusUnprocessableEntity)
	nulReceiptNumber := strings.Replace(string(body), `"receipt_number":"INV-1"`, `"receipt_number":"bad\u0000text"`, 1)
	isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", fresh(nulReceiptNumber), "", http.StatusUnprocessableEntity)
	rangeBody := strings.Replace(string(body), `"amount_cents":101`, `"amount_cents":0`, 1)
	isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", fresh(rangeBody), "", http.StatusUnprocessableEntity)
	dateRangeBody := strings.Replace(string(body), today, f.Clock.Now().In(location).AddDate(0, 0, 2).Format("2006-01-02"), 1)
	isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", fresh(dateRangeBody), "", http.StatusUnprocessableEntity)
	nullAllocationCurrency := strings.Replace(string(body), `"currency":"ARS"}}]`, `"currency":null}}]`, 1)
	isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", fresh(nullAllocationCurrency), "", http.StatusBadRequest)
	for _, tc := range []struct {
		name       string
		malformed  string
		validValue string
	}{
		{name: "purchase amount", malformed: strings.Replace(string(body), `"amount_cents":101`, `"amount_cents":null`, 1), validValue: `"amount_cents":101`},
		{name: "allocation amount", malformed: strings.Replace(string(body), `"amount_cents":51`, `"amount_cents":null`, 1), validValue: `"amount_cents":51`},
	} {
		t.Run("null "+tc.name, func(t *testing.T) {
			replayID := uuid.New().String()
			malformed := strings.Replace(tc.malformed, requestID.String(), replayID, 1)
			isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", []byte(malformed), "", http.StatusBadRequest)
			valid := strings.Replace(malformed, `"amount_cents":null`, tc.validValue, 1)
			isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", []byte(valid), "", http.StatusCreated)
		})
	}
	t.Run("missing allocation currency", func(t *testing.T) {
		replayID := uuid.New().String()
		malformed := strings.Replace(string(body), requestID.String(), replayID, 1)
		malformed = strings.Replace(malformed, `,"currency":"ARS"}}]`, `}}]`, 1)
		isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", []byte(malformed), "", http.StatusBadRequest)
		valid := strings.Replace(malformed, `"amount_cents":51}}]`, `"amount_cents":51,"currency":"ARS"}}]`, 1)
		isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", []byte(valid), "", http.StatusCreated)
	})
	missingSupplier := strings.Replace(string(body), supplier.ID.String(), uuid.NewString(), 1)
	isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", fresh(missingSupplier), "", http.StatusNotFound)
	path := "/api/v1/purchases/" + purchase.ResourceID.String()
	detail := isolationRequest(t, root, ctx, admin.Cookie, http.MethodGet, path, "", nil, "", http.StatusOK)
	var purchaseDetail ledger.Purchase
	if err := json.Unmarshal(detail.Body.Bytes(), &purchaseDetail); err != nil {
		t.Fatal(err)
	}
	if len(purchaseDetail.Allocations) != 1 || purchaseDetail.Allocations[0].Amount.AmountCents != 51 || purchaseDetail.Pending.AmountCents != 101 || purchaseDetail.ReceiptNumber == nil || *purchaseDetail.ReceiptNumber != "INV-1" || purchaseDetail.DueOn == nil || *purchaseDetail.DueOn != dueYesterday {
		t.Fatalf("purchase detail=%s", detail.Body.String())
	}
	operationDetail := isolationRequest(t, root, ctx, admin.Cookie, http.MethodGet, "/api/v1/ledger-operations/"+purchase.OperationID.String(), "", nil, "", http.StatusOK)
	var privateOperation ledger.PrivateOperation
	if err := json.Unmarshal(operationDetail.Body.Bytes(), &privateOperation); err != nil {
		t.Fatal(err)
	}
	if len(privateOperation.Resources) != 1 || privateOperation.Resources[0].Kind != "purchase" || len(privateOperation.Allocations) != 1 || privateOperation.Allocations[0].Project.Name != "Cost project" {
		t.Fatalf("purchase operation detail=%s", operationDetail.Body.String())
	}
	renamedProject := "Renamed cost project"
	if _, err := f.Projects.Update(ctx, admin.Principal, costProject.ID, project.ProjectChanges{ExpectedRevision: 1, Name: &renamedProject}, project.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Projects.Archive(ctx, admin.Principal, costProject.ID, 2, project.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	operationDetail = isolationRequest(t, root, ctx, admin.Cookie, http.MethodGet, "/api/v1/ledger-operations/"+purchase.OperationID.String(), "", nil, "", http.StatusOK)
	if !strings.Contains(operationDetail.Body.String(), "Renamed cost project") || !strings.Contains(operationDetail.Body.String(), `"archived":true`) {
		t.Fatalf("purchase operation did not reflect renamed/archived project label: %s", operationDetail.Body.String())
	}
	renamedPurchaseDetail := isolationRequest(t, root, ctx, admin.Cookie, http.MethodGet, path, "", nil, "", http.StatusOK)
	if !strings.Contains(renamedPurchaseDetail.Body.String(), "Renamed cost project") || !strings.Contains(renamedPurchaseDetail.Body.String(), `"archived":true`) {
		t.Fatalf("purchase detail did not reflect renamed/archived project label: %s", renamedPurchaseDetail.Body.String())
	}
	projectLocks.labelsError = db.ErrUnavailable
	isolationRequest(t, root, ctx, admin.Cookie, http.MethodGet, "/api/v1/ledger-operations/"+purchase.OperationID.String(), "", nil, "", http.StatusServiceUnavailable)
	projectLocks.labelsError = nil
	if got := isolationRequest(t, root, ctx, f.B.Users["admin"].Cookie, http.MethodGet, path, "", nil, "", http.StatusNotFound); got.Code != http.StatusNotFound {
		t.Fatalf("foreign detail status=%d body=%s", got.Code, got.Body.String())
	}
	listPath := "/api/v1/purchases?supplier_id=" + supplier.ID.String()
	if got := isolationRequest(t, root, ctx, admin.Cookie, http.MethodGet, listPath, "", nil, "", http.StatusOK); !strings.Contains(got.Body.String(), purchase.ResourceID.String()) {
		t.Fatalf("list response=%s", got.Body.String())
	}
	// A real supplier role without a ledger yet is a valid empty listing; a missing role remains 404.
	emptySupplier := createPartyAs(t, f, f.A, "Empty supplier", "11 4567-8903", party.RoleSupplier)
	emptyList := isolationRequest(t, root, ctx, admin.Cookie, http.MethodGet, "/api/v1/purchases?supplier_id="+emptySupplier.ID.String(), "", nil, "", http.StatusOK)
	if !strings.Contains(emptyList.Body.String(), `"items":[]`) {
		t.Fatalf("empty supplier list=%s", emptyList.Body.String())
	}
	foreignEmptyList := isolationRequest(t, root, ctx, f.B.Users["admin"].Cookie, http.MethodGet, "/api/v1/purchases?supplier_id="+emptySupplier.ID.String(), "", nil, "", http.StatusNotFound)
	if foreignEmptyList.Code != http.StatusNotFound {
		t.Fatalf("foreign empty supplier status=%d", foreignEmptyList.Code)
	}
	archivedCategory, err := f.Settings.CreateCategory(ctx, admin.Principal, "Archived check", "expense", settings.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Settings.ArchiveCategory(ctx, admin.Principal, archivedCategory.ID, settings.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	incomeCategory, err := f.Settings.CreateCategory(ctx, admin.Principal, "Income check", "income", settings.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	var reservedCategory settings.Category
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		var err error
		reservedCategory, err = f.Settings.SystemCategoryInTx(ctx, tx, admin.Principal.TenantID, settings.SystemKey("supplier_payments"))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for name, categoryID := range map[string]uuid.UUID{"income": incomeCategory.ID, "reserved": reservedCategory.ID, "archived": archivedCategory.ID} {
		badCategoryBody := strings.Replace(string(body), category.ID.String(), categoryID.String(), 1)
		badCategoryBody = strings.Replace(badCategoryBody, requestID.String(), uuid.NewString(), 1)
		isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", []byte(badCategoryBody), "", http.StatusUnprocessableEntity)
		t.Log("rejected category:", name)
	}
	archivedCustomer := createPartyAs(t, f, f.A, "Archived cost customer", "11 4567-8904", party.RoleCustomer)
	archivedProject := createProjectAs(t, f, f.A, archivedCustomer.ID, "Archived cost project")
	if _, err := f.Projects.Archive(ctx, admin.Principal, archivedProject.ID, 1, project.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	archivedCostBody := []byte(fmt.Sprintf(`{"request_id":"%s","supplier_id":"%s","effective_on":"%s","purchase":{"amount":{"amount_cents":10,"currency":"ARS"},"category_id":"%s","description":"Archived project test","allocations":[{"project_id":"%s","amount":{"amount_cents":10,"currency":"ARS"}}]}}`, uuid.New(), supplier.ID, today, category.ID, archivedProject.ID))
	assertRejectedPurchaseDoesNotWrite("archived project", string(archivedCostBody), http.StatusConflict)
	voidBody := []byte(fmt.Sprintf(`{"request_id":"%s","reason":"Duplicate invoice"}`, uuid.New()))
	projectLocks.lockCalls.Store(0)
	voided := isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/operations/"+purchase.OperationID.String()+"/void", "application/json", voidBody, "", http.StatusOK)
	if !strings.Contains(voided.Body.String(), purchase.OperationID.String()) {
		t.Fatalf("void response=%s", voided.Body.String())
	}
	if projectLocks.lockCalls.Load() == 0 {
		t.Fatal("void did not lock cost projects; removing the lock must fail this mutation guard")
	}
	checkLedgerLink(true)
	// The voided purchase must still match the contract, with its void reference.
	if got := isolationRequest(t, root, ctx, admin.Cookie, http.MethodGet, path, "", nil, "", http.StatusOK); !strings.Contains(got.Body.String(), "Duplicate invoice") {
		t.Fatalf("voided detail=%s", got.Body.String())
	}
	voidedPurchaseDetail := isolationRequest(t, root, ctx, admin.Cookie, http.MethodGet, path, "", nil, "", http.StatusOK)
	if !strings.Contains(voidedPurchaseDetail.Body.String(), "Renamed cost project") || !strings.Contains(voidedPurchaseDetail.Body.String(), `"archived":true`) || !strings.Contains(voidedPurchaseDetail.Body.String(), "Duplicate invoice") {
		t.Fatalf("voided purchase detail=%s", voidedPurchaseDetail.Body.String())
	}
	voidedOperationDetail := isolationRequest(t, root, ctx, admin.Cookie, http.MethodGet, "/api/v1/ledger-operations/"+purchase.OperationID.String(), "", nil, "", http.StatusOK)
	if !strings.Contains(voidedOperationDetail.Body.String(), "Duplicate invoice") || !strings.Contains(voidedOperationDetail.Body.String(), "Renamed cost project") {
		t.Fatalf("voided purchase operation detail=%s", voidedOperationDetail.Body.String())
	}
	isolationRequest(t, root, ctx, admin.Cookie, http.MethodGet, listPath, "", nil, "", http.StatusOK)
	pendingList := isolationRequest(t, root, ctx, admin.Cookie, http.MethodGet, listPath+"&pending_only=true", "", nil, "", http.StatusOK)
	if strings.Contains(pendingList.Body.String(), purchase.ResourceID.String()) {
		t.Fatalf("voided purchase leaked into pending-only results: %s", pendingList.Body.String())
	}
	// Interleave a voided purchase between two live rows, then page past the newest live row.
	pageCategory, err := f.Settings.CreateCategory(ctx, admin.Principal, "Pending page", "expense", settings.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	createForPendingPage := func(label string) ledger.PurchaseReceipt {
		t.Helper()
		pageBody := []byte(fmt.Sprintf(`{"request_id":"%s","supplier_id":"%s","effective_on":"%s","purchase":{"amount":{"amount_cents":10,"currency":"ARS"},"category_id":"%s","description":"%s"}}`, uuid.New(), supplier.ID, today, pageCategory.ID, label))
		response := isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/purchases", "application/json", pageBody, "", http.StatusCreated)
		var receipt ledger.PurchaseReceipt
		if err := json.Unmarshal(response.Body.Bytes(), &receipt); err != nil {
			t.Fatal(err)
		}
		return receipt
	}
	olderLive := createForPendingPage("pending older")
	interleavedVoid := createForPendingPage("pending void")
	newerLive := createForPendingPage("pending newer")
	voidInterleaved := []byte(fmt.Sprintf(`{"request_id":"%s","reason":"Interleaved pagination"}`, uuid.New()))
	isolationRequest(t, root, ctx, admin.Cookie, http.MethodPost, "/api/v1/operations/"+interleavedVoid.OperationID.String()+"/void", "application/json", voidInterleaved, "", http.StatusOK)
	page := isolationRequest(t, root, ctx, admin.Cookie, http.MethodGet, listPath+"&pending_only=true&limit=1&offset=1", "", nil, "", http.StatusOK)
	if !strings.Contains(page.Body.String(), olderLive.ResourceID.String()) || strings.Contains(page.Body.String(), newerLive.ResourceID.String()) || strings.Contains(page.Body.String(), interleavedVoid.ResourceID.String()) {
		t.Fatalf("pending-only offset page did not skip interleaved void: %s", page.Body.String())
	}
}
