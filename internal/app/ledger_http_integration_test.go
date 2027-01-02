//go:build integration

package app_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/ledger"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
)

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
	receiptVoidRequest := uuid.New()
	post(receipt.OperationID, receiptVoidRequest, "token: 123", http.StatusOK)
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
