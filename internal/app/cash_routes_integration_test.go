//go:build integration

package app_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
)

// newCashScenario registers its companies with the composed seeder so each owns the CashBook row and default account.
func newCashScenario(t *testing.T) *e2e.Scenario {
	t.Helper()
	return e2e.NewWithSeeder(t, pgtest.AppPool(t), app.NewTemplateSeeder(settings.NewTemplateSeeder(clock.Real{}), cash.Seeder{}))
}

// T-006-B103 (Q3, Q4): the live HTTP selector returns the reduced shape to Admin and Operator.
func TestCashAccountOptionsHTTPShapeForBothRoles(t *testing.T) {
	f := newCashScenario(t)
	service := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	api := app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, service)

	server := isolationRoot(t, f, api)
	server.Client.Jar = nil
	for _, actor := range []string{"admin", "operator"} {
		req, err := http.NewRequest(http.MethodGet, server.URL+"/api/v1/money-account-options", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.AddCookie(f.A.Users[actor].Cookie)
		res, err := server.Client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var payload struct {
			Items   []map[string]json.RawMessage `json:"items"`
			HasMore bool                         `json:"has_more"`
		}
		if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
			res.Body.Close()
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusOK || len(payload.Items) != 1 || payload.HasMore {
			t.Fatalf("%s selector status=%d payload=%+v", actor, res.StatusCode, payload)
		}
		item := payload.Items[0]
		keys := make([]string, 0, len(item))
		for key := range item {
			keys = append(keys, key)
		}
		if len(keys) != 4 || item["id"] == nil || item["name"] == nil || item["type"] == nil || item["currency"] == nil {
			t.Fatalf("%s selector item fields=%v", actor, keys)
		}
	}
}

// T-006-B103 (A3, A7, Q5, Q6): HTTP create/read/void/replay returns the same receipt and updated balance.
func TestCashOpeningLifecycleHTTPAndReplay(t *testing.T) {
	f := newCashScenario(t)
	service := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	api := app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, service)

	server := isolationRoot(t, f, api)
	server.Client.Jar = nil
	request := func(method, path string, body any) (*http.Response, []byte) {
		t.Helper()
		var input io.Reader
		if body != nil {
			encoded, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			input = strings.NewReader(string(encoded))
		}
		req, err := http.NewRequest(method, server.URL+"/api/v1"+path, input)
		if err != nil {
			t.Fatal(err)
		}
		req.AddCookie(f.A.Users["admin"].Cookie)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		res, err := server.Client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		return res, data
	}
	input := cash.CreateAccountCommand{RequestID: uuid.New(), Name: "HTTP ciclo caja", Type: "bank", Currency: "USD",
		OpeningBalance: cash.Money{AmountCents: 700, Currency: "USD"}, OpeningDate: time.Now().UTC().Format("2006-01-02")}
	future := input
	future.RequestID = uuid.New()
	future.OpeningDate = time.Now().UTC().AddDate(0, 0, 2).Format("2006-01-02")
	if res, body := request(http.MethodPost, "/money-accounts", future); res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("future date status=%d body=%s", res.StatusCode, body)
	}
	mismatch := input
	mismatch.RequestID = uuid.New()
	mismatch.OpeningBalance.Currency = "ARS"
	if res, body := request(http.MethodPost, "/money-accounts", mismatch); res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("currency mismatch status=%d body=%s", res.StatusCode, body)
	}
	createdResponse, createdBody := request(http.MethodPost, "/money-accounts", input)
	if createdResponse.StatusCode != http.StatusCreated && createdResponse.StatusCode != http.StatusOK {
		t.Fatalf("create status=%d body=%s", createdResponse.StatusCode, createdBody)
	}
	var created cash.CommandReceipt
	if err := json.Unmarshal(createdBody, &created); err != nil || created.AccountID == nil || created.OperationID == nil {
		t.Fatalf("create receipt=%s err=%v", createdBody, err)
	}
	duplicate := input
	duplicate.RequestID = uuid.New()
	if res, body := request(http.MethodPost, "/money-accounts", duplicate); res.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate name status=%d body=%s", res.StatusCode, body)
	}
	replayResponse, replayBody := request(http.MethodPost, "/money-accounts", input)
	var replay cash.CommandReceipt
	if err := json.Unmarshal(replayBody, &replay); err != nil || replayResponse.StatusCode != createdResponse.StatusCode || replay.AccountID == nil || replay.OperationID == nil ||
		*replay.AccountID != *created.AccountID || *replay.OperationID != *created.OperationID {
		t.Fatalf("create replay status=%d body=%s err=%v", replayResponse.StatusCode, replayBody, err)
	}
	accountResponse, accountBody := request(http.MethodGet, "/money-accounts/"+created.AccountID.String(), nil)
	var account cash.MoneyAccount
	if err := json.Unmarshal(accountBody, &account); err != nil || accountResponse.StatusCode != http.StatusOK || account.Balance.AmountCents != 700 {
		t.Fatalf("account before void status=%d account=%+v body=%s err=%v", accountResponse.StatusCode, account, accountBody, err)
	}
	historyResponse, historyBody := request(http.MethodGet, "/money-accounts/"+created.AccountID.String()+"/movements", nil)
	var history cash.MovementPage
	if err := json.Unmarshal(historyBody, &history); err != nil || historyResponse.StatusCode != http.StatusOK || len(history.Items) != 1 ||
		history.Items[0].Amount.AmountCents != 700 || history.Items[0].RunningBalance.AmountCents != 700 {
		t.Fatalf("history before void status=%d history=%+v body=%s err=%v", historyResponse.StatusCode, history, historyBody, err)
	}
	voidInput := cash.VoidCommand{RequestID: uuid.New(), Reason: "corregir apertura"}
	voidPath := "/operations/" + created.OperationID.String() + "/void"
	voidResponse, voidBody := request(http.MethodPost, voidPath, voidInput)
	if voidResponse.StatusCode != http.StatusOK && voidResponse.StatusCode != http.StatusCreated {
		t.Fatalf("void status=%d body=%s", voidResponse.StatusCode, voidBody)
	}
	voidReplayResponse, voidReplayBody := request(http.MethodPost, voidPath, voidInput)
	if voidReplayResponse.StatusCode != voidResponse.StatusCode {
		t.Fatalf("void replay status=%d body=%s, first status=%d", voidReplayResponse.StatusCode, voidReplayBody, voidResponse.StatusCode)
	}
	operationResponse, operationBody := request(http.MethodGet, "/operations/"+created.OperationID.String(), nil)
	var operation cash.CashOperation
	if err := json.Unmarshal(operationBody, &operation); err != nil || operationResponse.StatusCode != http.StatusOK || operation.Void == nil || len(operation.CashEffects) != 1 || operation.CashEffects[0].RunningBalance.AmountCents != 0 {
		t.Fatalf("operation after void status=%d operation=%+v body=%s err=%v", operationResponse.StatusCode, operation, operationBody, err)
	}
}

// T-006-B103/B104 (Q3, Q4): every later route authorizes and resolves tenant-owned path resources before returning invalid_state.
func TestCashRoutesAuthorizeResolveOwnershipAndGuardLaterPhases(t *testing.T) {
	f := newCashScenario(t)
	service := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	api := app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, service)

	server := isolationRoot(t, f, api)
	server.Client.Jar = nil
	accountID := uuid.New()
	err := f.Runner.InTenantTx(context.Background(), f.A.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, f.A.ID).Scan(&accountID)
	})
	if err != nil {
		t.Fatal(err)
	}
	created, err := service.CreateAccount(context.Background(), f.A.Users["admin"].Principal, cash.CreateAccountCommand{
		RequestID: uuid.New(), Name: "Banco operación HTTP", Type: "bank", Currency: "ARS",
		OpeningBalance: cash.Money{AmountCents: 2500, Currency: "ARS"}, OpeningDate: "2026-12-28",
	}, audit.Entry{})
	if err != nil || created.OperationID == nil {
		t.Fatalf("create opening operation = %+v, err=%v", created, err)
	}
	request := func(actor, method, path string, want int) *http.Response {
		t.Helper()
		req, err := http.NewRequest(method, server.URL+"/api/v1"+path, strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		if actor != "" {
			req.AddCookie(f.A.Users[actor].Cookie)
		}
		if method != http.MethodGet {
			req.Header.Set("Content-Type", "application/json")
		}
		res, err := server.Client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != want {
			body, _ := io.ReadAll(res.Body)
			res.Body.Close()
			t.Fatalf("%s %s status=%d body=%s; want %d", method, path, res.StatusCode, body, want)
		}
		return res
	}
	operationResponse := request("admin", http.MethodGet, "/operations/"+created.OperationID.String(), http.StatusOK)
	var operation cash.CashOperation
	if err := json.NewDecoder(operationResponse.Body).Decode(&operation); err != nil {
		t.Fatal(err)
	}
	operationResponse.Body.Close()
	if operation.ID != *created.OperationID || operation.Owner != "cash" || operation.Kind != "opening" || len(operation.CashEffects) != 1 || !operation.CompleteEffects {
		t.Fatalf("operation response=%+v", operation)
	}
	accountPath := "/money-accounts/" + accountID.String()
	operationPath := "/operations/" + created.OperationID.String()
	for _, tc := range []struct{ method, path string }{
		{http.MethodPatch, accountPath}, {http.MethodPost, accountPath + "/opening"}, {http.MethodPost, accountPath + "/archive"},
		{http.MethodPost, accountPath + "/restore"}, {http.MethodPost, accountPath + "/cash-count-preview"},
		{http.MethodGet, accountPath + "/cash-counts"}, {http.MethodPost, accountPath + "/cash-counts"},
		{http.MethodPost, "/cash-transfers"},
		{http.MethodGet, operationPath + "/attachments"}, {http.MethodPost, operationPath + "/attachments"},
		{http.MethodDelete, operationPath + "/attachments/" + uuid.NewString()},
		{http.MethodGet, operationPath + "/attachments/" + uuid.NewString() + "/content"},
	} {
		response := request("admin", tc.method, tc.path, http.StatusConflict)
		response.Body.Close()
	}
	for _, path := range []string{"/cash-expenses", "/cash-incomes"} {
		response := request("admin", http.MethodPost, path, http.StatusUnprocessableEntity)
		response.Body.Close()
	}
	for _, path := range []string{"/money-accounts/invalid", "/operations/invalid"} {
		response := request("operator", http.MethodGet, path, http.StatusForbidden)
		response.Body.Close()
	}
	for _, path := range []string{accountPath, operationPath} {
		response := request("", http.MethodGet, path, http.StatusUnauthorized)
		response.Body.Close()
	}
	foreignAccountID := uuid.New()
	if err := f.Runner.InTenantTx(context.Background(), f.B.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, f.B.ID).Scan(&foreignAccountID)
	}); err != nil {
		t.Fatal(err)
	}
	foreignPath := "/money-accounts/" + foreignAccountID.String()
	response := request("admin", http.MethodPatch, foreignPath, http.StatusNotFound)
	response.Body.Close()
}

// T-006-B201/B202 (C1, C2, C3): direct income, replay, and full void use the public HTTP surface.
func TestDirectIncomeLifecycleHTTP(t *testing.T) {
	f := newCashScenario(t)
	service := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock,
		cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	api := app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, service)
	server := isolationRoot(t, f, api)
	server.Client.Jar = nil
	var accountID, categoryID uuid.UUID
	err := f.Runner.InTenantTx(context.Background(), f.A.ID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, f.A.ID).Scan(&accountID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Ingreso HTTP prueba','income') RETURNING id`, f.A.ID).Scan(&categoryID)
	})
	if err != nil {
		t.Fatal(err)
	}
	request := func(path string, body any) (*http.Response, []byte) {
		t.Helper()
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequest(http.MethodPost, server.URL+"/api/v1"+path, strings.NewReader(string(encoded)))
		if err != nil {
			t.Fatal(err)
		}
		req.AddCookie(f.A.Users["admin"].Cookie)
		req.Header.Set("Content-Type", "application/json")
		res, err := server.Client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		return res, data
	}
	input := cash.DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: time.Now().UTC().Format("2006-01-02"), AccountID: accountID,
		Amount: cash.Money{AmountCents: 250, Currency: "ARS"}, CategoryID: categoryID, Description: "Ingreso HTTP"}
	createdResponse, createdBody := request("/cash-incomes", input)
	var created cash.CommandReceipt
	if err := json.Unmarshal(createdBody, &created); err != nil || createdResponse.StatusCode != http.StatusCreated || created.OperationID == nil {
		t.Fatalf("create status=%d body=%s receipt=%+v err=%v", createdResponse.StatusCode, createdBody, created, err)
	}
	replayResponse, replayBody := request("/cash-incomes", input)
	var replay cash.CommandReceipt
	if err := json.Unmarshal(replayBody, &replay); err != nil || replayResponse.StatusCode != http.StatusCreated || replay.OperationID == nil || *replay.OperationID != *created.OperationID {
		t.Fatalf("replay status=%d body=%s receipt=%+v err=%v", replayResponse.StatusCode, replayBody, replay, err)
	}
	invalidReplay := input
	invalidReplay.Amount.AmountCents = 0
	conflictResponse, conflictBody := request("/cash-incomes", invalidReplay)
	if conflictResponse.StatusCode != http.StatusConflict {
		t.Fatalf("invalid replay status=%d body=%s; want conflict", conflictResponse.StatusCode, conflictBody)
	}
	voidResponse, voidBody := request("/operations/"+created.OperationID.String()+"/void", cash.VoidCommand{RequestID: uuid.New(), Reason: "corrección"})
	if voidResponse.StatusCode != http.StatusOK {
		t.Fatalf("void status=%d body=%s", voidResponse.StatusCode, voidBody)
	}
}
