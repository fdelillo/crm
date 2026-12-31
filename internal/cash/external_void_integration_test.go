//go:build integration

package cash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// T-006-B403 (W1, V4): an external owner posts cash, then its void restores an archived account in the same transaction.
func TestExternalCashPurchaseVoidRestoresArchivedAccount(t *testing.T) {
	pgtest.ExpandFinancialChecks(t)
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	day := time.Now().UTC().Format("2006-01-02")
	created, err := service.CreateAccount(ctx, p, CreateAccountCommand{RequestID: uuid.New(), Name: "External purchase account",
		Type: "bank", Currency: "ARS", OpeningBalance: Money{Currency: "ARS"}, OpeningDate: day}, audit.Entry{})
	if err != nil || created.AccountID == nil {
		t.Fatalf("create account: %+v %v", created, err)
	}
	accountID := *created.AccountID
	var expenseCategory, incomeCategory uuid.UUID
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Fixture purchase','expense') RETURNING id`, p.TenantID).Scan(&expenseCategory); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Fixture compensation','income') RETURNING id`, p.TenantID).Scan(&incomeCategory)
	}); err != nil {
		t.Fatal(err)
	}
	var operationID uuid.UUID
	date, err := time.Parse("2006-01-02", day)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		draft, err := (operation.Operations{}).CreateInTx(ctx, tx, p.TenantID, operation.OwnerLedger, operation.KindCashPurchase, date, p.UserID)
		if err != nil {
			return err
		}
		operationID = draft.ID()
		_, err = service.PostInTx(ctx, tx, p, Posting{Operation: draft, Owner: operation.OwnerLedger, Kind: operation.KindCashPurchase,
			Classification: "cash_purchase", EffectiveOn: date, Movements: []PostingMovement{{AccountID: accountID, Direction: DirectionOut,
				Amount: Money{AmountCents: 100, Currency: "ARS"}, CategoryID: &expenseCategory, Description: "Purchase"}}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateIncome(ctx, p, DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: day, AccountID: accountID,
		Amount: Money{AmountCents: 100, Currency: "ARS"}, CategoryID: incomeCategory, Description: "Compensation"}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	before, err := service.GetAccount(ctx, p, accountID, nil)
	if err != nil || before.Balance.AmountCents != 0 {
		t.Fatalf("compensated account: %+v %v", before, err)
	}
	if _, err := service.ArchiveAccount(ctx, p, accountID, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: before.Revision}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	archived, err := service.GetAccount(ctx, p, accountID, nil)
	if err != nil {
		t.Fatal(err)
	}
	var result VoidApplyResult
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		ref, err := (operation.Operations{}).GetInTx(ctx, tx, p.TenantID, operationID)
		if err != nil {
			return err
		}
		plan, err := service.PrepareVoidInTx(ctx, tx, p, ref)
		if err != nil {
			return err
		}
		if err := service.ValidateVoidInTx(ctx, tx, p, plan); err != nil {
			return err
		}
		token, err := (operation.Operations{}).MarkVoidedInTx(ctx, tx, p.TenantID, operationID, p.UserID, "Correction")
		if err != nil {
			return err
		}
		result, err = service.ApplyVoidInTx(ctx, tx, p, plan, &token, audit.Entry{})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(result.RestoredAccountIDs) != 1 || result.RestoredAccountIDs[0] != accountID || len(result.AccountRevisions) != 1 ||
		result.AccountRevisions[0].Revision != archived.Revision+1 || result.AccountRevisions[0].ActivityRevision != archived.ActivityRevision+1 {
		t.Fatalf("void result=%+v; archived account=%+v", result, archived)
	}
	restored, err := service.GetAccount(ctx, p, accountID, nil)
	if err != nil || restored.Archived || restored.Balance.AmountCents != 100 {
		t.Fatalf("restored account=%+v err=%v", restored, err)
	}
}

// T-006-B401 (V9): real project and quote rows retain their own void route, before and after a tombstone.
func TestProjectAndQuoteVoidUseOwnRoutes(t *testing.T) {
	pgtest.ExpandFinancialChecks(t)
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	project := directCostProject(t, f, p, "Own route project", "ARS")
	createdQuote, err := f.Quotes.Create(ctx, p, quote.NewQuote{RequestID: uuid.New(), ProjectID: project.ID, Title: "Own route quote"}, quote.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	if createdQuote.Quote.ID == uuid.Nil {
		t.Fatal("quote fixture has no persisted row")
	}
	service := openingService(f, f.Runner, audit.NewRecorder())
	router := chi.NewRouter()
	RegisterRoutes(router, service, slog.New(slog.NewTextHandler(io.Discard, nil)))
	for _, owner := range []operation.Owner{operation.OwnerProject, operation.OwnerQuote} {
		for _, alreadyVoided := range []bool{false, true} {
			kind := operation.KindOngoing
			if owner == operation.OwnerQuote {
				kind = operation.KindQuoteApproval
			}
			var id uuid.UUID
			if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
				draft, err := (operation.Operations{}).CreateInTx(ctx, tx, p.TenantID, owner, kind, time.Now().UTC(), p.UserID)
				if err != nil {
					return err
				}
				id = draft.ID()
				if alreadyVoided {
					_, err = (operation.Operations{}).MarkVoidedInTx(ctx, tx, p.TenantID, id, p.UserID, "Own route correction")
				}
				return err
			}); err != nil {
				t.Fatal(err)
			}
			for _, actor := range []struct {
				principal authz.Principal
				status    int
			}{{f.A.Users["operator"].Principal, http.StatusForbidden}, {f.B.Users["admin"].Principal, http.StatusNotFound}, {p, http.StatusConflict}} {
				for _, reason := range []string{"Correction", ""} {
					requestID := uuid.New()
					body := `{"request_id":"` + requestID.String() + `","reason":"` + reason + `"}`
					req := httptest.NewRequest(http.MethodPost, "/api/v1/operations/"+id.String()+"/void", strings.NewReader(body))
					req.Header.Set("Content-Type", "application/json")
					req = req.WithContext(authz.WithPrincipal(req.Context(), actor.principal))
					response := httptest.NewRecorder()
					router.ServeHTTP(response, req)
					if response.Code != actor.status {
						t.Fatalf("%s voided=%v reason=%q status=%d body=%s, want=%d", owner, alreadyVoided, reason, response.Code, response.Body.String(), actor.status)
					}
				}
			}
			var commands, tombstones int
			if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
				return tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM app.operation_commands WHERE tenant_id=$1 AND target_id=$2),
					(SELECT count(*) FROM app.operation_voids WHERE tenant_id=$1 AND operation_id=$2)`, p.TenantID, id).Scan(&commands, &tombstones)
			}); err != nil {
				t.Fatal(err)
			}
			wantVoids := 0
			if alreadyVoided {
				wantVoids = 1
			}
			if commands != 0 || tombstones != wantVoids {
				t.Fatalf("%s voided=%v commands=%d tombstones=%d", owner, alreadyVoided, commands, tombstones)
			}
		}
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/operations/"+uuid.NewString()+"/void",
		strings.NewReader(`{"request_id":"`+uuid.NewString()+`","reason":""}`))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(authz.WithPrincipal(req.Context(), p))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	if response.Code != http.StatusNotFound {
		t.Fatalf("missing operation with blank reason status=%d body=%s", response.Code, response.Body.String())
	}
}

type countingLedgerVoidOwner struct{ calls int }

func (o *countingLedgerVoidOwner) VoidOperation(context.Context, authz.Principal, uuid.UUID, operation.VoidInput, audit.Entry) (operation.VoidReceipt, error) {
	o.calls++
	return operation.VoidReceipt{}, nil
}

// T-006-B404 (DD-8): a ledger command is checked before an invalid reason, and no invalid reason reaches Dispatch.
func TestLedgerVoidReasonChecksConfirmedCommandBeforeDispatch(t *testing.T) {
	pgtest.ExpandFinancialChecks(t)
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	runner := &failingVoidStatementRunner{TxRunner: f.Runner, statement: "FROM app.cash_books"}
	service := openingService(f, runner, audit.NewRecorder())
	owner := &countingLedgerVoidOwner{}
	registry, err := operation.NewVoidOwnerRegistry(operation.DefaultOwnerCatalog(),
		map[operation.Owner]operation.VoidOwner{operation.OwnerLedger: owner}, nil,
		[]operation.OwnerInstallation{{Owner: operation.OwnerLedger, Installed: true, HasData: true}})
	if err != nil {
		t.Fatal(err)
	}
	service.SetVoidOwnerRegistry(registry)
	var operationID uuid.UUID
	requests := []struct {
		id     uuid.UUID
		reason string
	}{
		{id: uuid.New(), reason: "Original reason"},
		{id: uuid.New(), reason: ""},
	}
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		draft, err := (operation.Operations{}).CreateInTx(ctx, tx, p.TenantID,
			operation.OwnerLedger, operation.KindPartyOpening, time.Now().UTC(), p.UserID)
		if err != nil {
			return err
		}
		operationID = draft.ID()
		for _, request := range requests {
			fingerprint, err := operation.Fingerprint(struct {
				OperationID uuid.UUID `json:"operation_id"`
				Reason      string    `json:"reason"`
			}{operationID, request.reason})
			if err != nil {
				return err
			}
			if err := saveVoidCommand(ctx, operation.Operations{}, tx, p, operationID, request.id, fingerprint,
				CommandReceipt{RequestID: request.id, OperationID: &operationID, AccountRevisions: []CommandRevision{}, Warnings: []string{"prior_receipt"}}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.VoidOperation(ctx, p, operationID,
		VoidCommand{RequestID: requests[0].id, Reason: ""}, audit.Entry{}); !errors.Is(err, ErrCommandConflict) {
		t.Fatalf("changed reason on confirmed ledger command error=%v, want conflict", err)
	}
	receipt, err := service.VoidOperation(ctx, p, operationID,
		VoidCommand{RequestID: requests[1].id, Reason: ""}, audit.Entry{})
	if err != nil || receipt.RequestID != requests[1].id || len(receipt.Warnings) != 1 || receipt.Warnings[0] != "prior_receipt" {
		t.Fatalf("confirmed ledger receipt=%+v err=%v", receipt, err)
	}
	_, err = service.VoidOperation(ctx, p, operationID,
		VoidCommand{RequestID: uuid.New(), Reason: ""}, audit.Entry{})
	var fields AccountFields
	if !errors.As(err, &fields) || fields["reason"] != "invalid_value" {
		t.Fatalf("new ledger command with blank reason error=%v, want validation", err)
	}
	if _, err := service.VoidOperation(ctx, p, uuid.New(),
		VoidCommand{RequestID: uuid.New(), Reason: ""}, audit.Entry{}); !errors.Is(err, db.ErrNotFound) {
		t.Fatalf("missing ledger operation with blank reason error=%v, want not found", err)
	}
	if owner.calls != 0 {
		t.Fatalf("invalid reason reached ledger owner %d times", owner.calls)
	}
	if got := runner.hits.Load(); got != 0 {
		t.Fatalf("external reason handling took CashBook %d times", got)
	}
}

// T-006-B401 (V10): an external operation without cash takes CashBook and gets a tombstone with empty cash revisions.
func TestCashlessExternalVoidHasEmptyCashReceipt(t *testing.T) {
	pgtest.ExpandFinancialChecks(t)
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	requestID := uuid.New()
	var operationID uuid.UUID
	var result VoidApplyResult
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		draft, err := (operation.Operations{}).CreateInTx(ctx, tx, p.TenantID, operation.OwnerLedger, operation.KindPartyOpening, time.Now().UTC(), p.UserID)
		if err != nil {
			return err
		}
		operationID = draft.ID()
		ref, err := (operation.Operations{}).GetInTx(ctx, tx, p.TenantID, operationID)
		if err != nil {
			return err
		}
		plan, err := service.PrepareVoidInTx(ctx, tx, p, ref)
		if err != nil {
			return err
		}
		if err := service.ValidateVoidInTx(ctx, tx, p, plan); err != nil {
			return err
		}
		token, err := (operation.Operations{}).MarkVoidedInTx(ctx, tx, p.TenantID, operationID, p.UserID, "Correction")
		if err != nil {
			return err
		}
		result, err = service.ApplyVoidInTx(ctx, tx, p, plan, &token, audit.Entry{})
		if err != nil {
			return err
		}
		fingerprint, err := operation.Fingerprint(struct{ OperationID uuid.UUID }{operationID})
		if err != nil {
			return err
		}
		return saveVoidCommand(ctx, operation.Operations{}, tx, p, operationID, requestID, fingerprint,
			CommandReceipt{RequestID: requestID, OperationID: &operationID, AccountRevisions: []CommandRevision{}, Warnings: []string{}})
	}); err != nil {
		t.Fatal(err)
	}
	if len(result.AccountRevisions) != 0 || len(result.RestoredAccountIDs) != 0 {
		t.Fatalf("cashless result=%+v", result)
	}
	var voids, cashAudits int
	var receiptText string
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM app.operation_voids WHERE tenant_id=$1 AND operation_id=$2),
			(SELECT count(*) FROM app.audit_log WHERE tenant_id=$1 AND target_id=$2 AND action LIKE 'cash.%'),
			(SELECT receipt::text FROM app.operation_commands WHERE tenant_id=$1 AND request_id=$3)`,
			p.TenantID, operationID, requestID).Scan(&voids, &cashAudits, &receiptText)
	}); err != nil {
		t.Fatal(err)
	}
	var receipt CommandReceipt
	if err := json.Unmarshal([]byte(receiptText), &receipt); err != nil {
		t.Fatal(err)
	}
	if voids != 1 || cashAudits != 0 || len(receipt.AccountRevisions) != 0 {
		t.Fatalf("cashless voids=%d cashAudits=%d receipt=%+v", voids, cashAudits, receipt)
	}
}

// T-006-B403 (W1-W3): every approved posting medium persists one correctly classified movement;
// rejected combinations leave neither an operation header nor a movement.
func TestFinancialPostingClassificationsPersistAtomically(t *testing.T) {
	pgtest.ExpandFinancialChecks(t)
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	day := time.Now().UTC().Format("2006-01-02")
	date, err := time.Parse("2006-01-02", day)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.CreateAccount(ctx, p, CreateAccountCommand{RequestID: uuid.New(), Name: "Posting transfer destination",
		Type: "bank", Currency: "ARS", OpeningBalance: Money{Currency: "ARS"}, OpeningDate: day}, audit.Entry{})
	if err != nil || second.AccountID == nil {
		t.Fatalf("second account: %+v %v", second, err)
	}
	var accountID uuid.UUID
	categories := map[string]uuid.UUID{}
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, p.TenantID).Scan(&accountID); err != nil {
			return err
		}
		for _, category := range []struct{ key, kind string }{{"income", "income"}, {"expense", "expense"}} {
			var id uuid.UUID
			if err := tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,$2,$3) RETURNING id`,
				p.TenantID, "Fixture "+category.key, category.kind).Scan(&id); err != nil {
				return err
			}
			categories[category.key] = id
		}
		for _, key := range []string{"customer_receipts", "supplier_payments", "employee_payments", "partner_contributions", "partner_withdrawals"} {
			var id uuid.UUID
			if err := tx.QueryRow(ctx, `SELECT id FROM app.categories WHERE tenant_id=$1 AND system_key=$2`, p.TenantID, key).Scan(&id); err != nil {
				return err
			}
			categories[key] = id
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	classes := []struct {
		name, category string
		owner          operation.Owner
		kind           operation.Kind
		direction      Direction
	}{
		{"direct_income", "income", operation.OwnerCash, operation.KindDirectIncome, DirectionIn},
		{"direct_expense", "expense", operation.OwnerCash, operation.KindDirectExpense, DirectionOut},
		{"internal_transfer", "", operation.OwnerCash, operation.KindTransfer, DirectionOut},
		{"customer_receipt", "customer_receipts", operation.OwnerLedger, operation.KindCustomerReceipt, DirectionIn},
		{"supplier_payment", "supplier_payments", operation.OwnerLedger, operation.KindSupplierPayment, DirectionOut},
		{"cash_purchase", "expense", operation.OwnerLedger, operation.KindCashPurchase, DirectionOut},
		{"employee_payment", "employee_payments", operation.OwnerLedger, operation.KindEmployeePayment, DirectionOut},
		{"direct_employee_payment", "employee_payments", operation.OwnerLedger, operation.KindDirectEmployeePayment, DirectionOut},
		{"partner_contribution", "partner_contributions", operation.OwnerLedger, operation.KindPartnerContribution, DirectionIn},
		{"partner_withdrawal", "partner_withdrawals", operation.OwnerLedger, operation.KindPartnerWithdrawal, DirectionOut},
	}
	for _, tc := range classes {
		t.Run(tc.name, func(t *testing.T) {
			var id uuid.UUID
			if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
				draft, err := (operation.Operations{}).CreateInTx(ctx, tx, p.TenantID, tc.owner, tc.kind, date, p.UserID)
				if err != nil {
					return err
				}
				id = draft.ID()
				movement := PostingMovement{AccountID: accountID, Direction: tc.direction, Amount: Money{AmountCents: 10, Currency: "ARS"}, Description: "Fixture posting"}
				if tc.category != "" {
					categoryID := categories[tc.category]
					movement.CategoryID = &categoryID
				}
				movements := []PostingMovement{movement}
				if tc.name == "internal_transfer" {
					movements = append(movements, PostingMovement{AccountID: *second.AccountID, Direction: DirectionIn,
						Amount: Money{AmountCents: 10, Currency: "ARS"}, Description: "Fixture transfer"})
				}
				_, err = service.PostInTx(ctx, tx, p, Posting{Operation: draft, Owner: tc.owner, Kind: tc.kind,
					EffectiveOn: date, Classification: tc.name, Movements: movements})
				return err
			}); err != nil {
				t.Fatal(err)
			}
			var count, allocations int
			if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
				return tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM app.cash_movements WHERE tenant_id=$1 AND operation_id=$2 AND classification=$3),
					(SELECT count(*) FROM app.cash_cost_allocations WHERE tenant_id=$1 AND operation_id=$2)`,
					p.TenantID, id, tc.name).Scan(&count, &allocations)
			}); err != nil {
				t.Fatal(err)
			}
			wantCount := 1
			if tc.name == "internal_transfer" {
				wantCount = 2
			}
			if count != wantCount || allocations != 0 {
				t.Fatalf("%s movement count=%d allocations=%d", tc.name, count, allocations)
			}
		})
	}
	for _, tc := range []struct {
		name, classification string
		owner                operation.Owner
		kind                 operation.Kind
		direction            Direction
		category             uuid.UUID
	}{
		{"wrong owner kind", "cash_purchase", operation.OwnerLedger, operation.KindSupplierPayment, DirectionOut, categories["expense"]},
		{"inverse direction", "cash_purchase", operation.OwnerLedger, operation.KindCashPurchase, DirectionIn, categories["expense"]},
		{"wrong category type", "cash_purchase", operation.OwnerLedger, operation.KindCashPurchase, DirectionOut, categories["income"]},
		{"wrong system key", "cash_purchase", operation.OwnerLedger, operation.KindCashPurchase, DirectionOut, categories["supplier_payments"]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var id uuid.UUID
			err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
				draft, err := (operation.Operations{}).CreateInTx(ctx, tx, p.TenantID, tc.owner, tc.kind, date, p.UserID)
				if err != nil {
					return err
				}
				id = draft.ID()
				_, err = service.PostInTx(ctx, tx, p, Posting{Operation: draft, Owner: tc.owner, Kind: tc.kind,
					EffectiveOn: date, Classification: tc.classification, Movements: []PostingMovement{{AccountID: accountID,
						Direction: tc.direction, Amount: Money{AmountCents: 10, Currency: "ARS"}, CategoryID: &tc.category, Description: "Invalid fixture"}}})
				return err
			})
			if !errors.Is(err, ErrInvalidPosting) {
				t.Fatalf("invalid PostInTx error=%v", err)
			}
			var count int
			if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
				return tx.QueryRow(ctx, `SELECT count(*) FROM app.operations WHERE tenant_id=$1 AND id=$2`, p.TenantID, id).Scan(&count)
			}); err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatalf("invalid posting retained operation %s", id)
			}
		})
	}
}

// T-006-B403 (W4): an owner may publish against its previously validated category after another transaction archives it.
func TestExternalPostingSurvivesCategoryArchiveAfterOwnerValidation(t *testing.T) {
	pgtest.ExpandFinancialChecks(t)
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	var accountID, categoryID uuid.UUID
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, p.TenantID).Scan(&accountID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'External category race','expense') RETURNING id`, p.TenantID).Scan(&categoryID)
	}); err != nil {
		t.Fatal(err)
	}
	ready := make(chan struct{})
	resume := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
			draft, err := (operation.Operations{}).CreateInTx(ctx, tx, p.TenantID, operation.OwnerLedger, operation.KindCashPurchase, time.Now().UTC(), p.UserID)
			if err != nil {
				return err
			}
			if _, err := f.Settings.CategoriesInTx(ctx, tx, p.TenantID, []uuid.UUID{categoryID}); err != nil {
				return err
			}
			close(ready)
			<-resume
			_, err = service.PostInTx(ctx, tx, p, Posting{Operation: draft, Owner: operation.OwnerLedger, Kind: operation.KindCashPurchase,
				EffectiveOn: time.Now().UTC(), Classification: "cash_purchase", Movements: []PostingMovement{{AccountID: accountID,
					Direction: DirectionOut, Amount: Money{AmountCents: 10, Currency: "ARS"}, CategoryID: &categoryID, Description: "Archived after owner validation"}}})
			return err
		})
	}()
	select {
	case <-ready:
	case err := <-done:
		t.Fatalf("owner preparation failed: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("owner preparation timed out")
	}
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE app.categories SET archived_at=now() WHERE tenant_id=$1 AND id=$2`, p.TenantID, categoryID)
		return err
	}); err != nil {
		close(resume)
		t.Fatal(err)
	}
	close(resume)
	if err := <-done; err != nil {
		t.Fatalf("posting after category archive: %v", err)
	}
	if _, err := service.CreateExpense(ctx, p, DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: time.Now().UTC().Format("2006-01-02"),
		AccountID: accountID, Amount: Money{AmountCents: 1, Currency: "ARS"}, CategoryID: categoryID, Description: "Direct after archive"}, audit.Entry{}); !errors.Is(err, ErrMovementInvalidState) {
		t.Fatalf("direct expense after archive error=%v", err)
	}
}

// T-006-B403 (W5-W6, INV-21): reconciliation waits on a pre-existing role, while a role created
// inside the in-flight command is invisible and cannot be used as the waiting row.
func TestExternalCommandReconciliationWaitsForExistingRole(t *testing.T) {
	pgtest.ExpandFinancialChecks(t)
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	project := directCostProject(t, f, p, "Reconciliation role", "ARS")
	service := openingService(f, f.Runner, audit.NewRecorder())
	var accountID, categoryID uuid.UUID
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, p.TenantID).Scan(&accountID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Reconciliation purchase','expense') RETURNING id`, p.TenantID).Scan(&categoryID)
	}); err != nil {
		t.Fatal(err)
	}
	for _, rollback := range []bool{false, true} {
		t.Run(fmt.Sprintf("rollback=%v", rollback), func(t *testing.T) {
			requestID := uuid.New()
			ready := make(chan struct{})
			release := make(chan struct{})
			done := make(chan error, 1)
			go func() {
				done <- f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
					var roleID uuid.UUID
					if err := tx.QueryRow(ctx, `SELECT id FROM app.party_roles WHERE tenant_id=$1 AND party_id=$2 AND role='customer' FOR NO KEY UPDATE`,
						p.TenantID, project.Customer.ID).Scan(&roleID); err != nil {
						return err
					}
					if !rollback {
						if _, err := tx.Exec(ctx, `INSERT INTO app.party_roles (tenant_id,party_id,role) VALUES ($1,$2,'supplier')`,
							p.TenantID, project.Customer.ID); err != nil {
							return err
						}
					}
					draft, err := (operation.Operations{}).CreateInTx(ctx, tx, p.TenantID, operation.OwnerLedger, operation.KindCashPurchase, time.Now().UTC(), p.UserID)
					if err != nil {
						return err
					}
					if _, err := service.PostInTx(ctx, tx, p, Posting{Operation: draft, Owner: operation.OwnerLedger, Kind: operation.KindCashPurchase,
						EffectiveOn: time.Now().UTC(), Classification: "cash_purchase", Movements: []PostingMovement{{AccountID: accountID,
							Direction: DirectionOut, Amount: Money{AmountCents: 1, Currency: "ARS"}, CategoryID: &categoryID,
							Description: "In-flight purchase"}}}); err != nil {
						return err
					}
					fingerprint, err := operation.Fingerprint(struct{ OperationID uuid.UUID }{draft.ID()})
					if err != nil {
						return err
					}
					if err := (operation.Operations{}).RecordCommandInTx(ctx, tx, p.TenantID, operation.Command{RequestID: requestID,
						ActorID: p.UserID, Kind: "operation.void", TargetType: "operation", TargetID: draft.ID(),
						OperationID: uuid.NullUUID{UUID: draft.ID(), Valid: true}, FingerprintVersion: fingerprint.Version,
						Fingerprint: fingerprint.Sum[:], Receipt: []byte(`{}`)}); err != nil {
						return err
					}
					close(ready)
					<-release
					if rollback {
						return errors.New("fixture rollback")
					}
					return nil
				})
			}()
			select {
			case <-ready:
			case err := <-done:
				t.Fatalf("in-flight command failed: %v", err)
			case <-time.After(5 * time.Second):
				t.Fatal("in-flight command timed out")
			}
			var visible int
			if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
				return tx.QueryRow(ctx, `SELECT count(*) FROM app.operation_commands WHERE tenant_id=$1 AND request_id=$2`, p.TenantID, requestID).Scan(&visible)
			}); err != nil || visible != 0 {
				t.Fatalf("in-flight command visible=%d err=%v", visible, err)
			}
			if !rollback {
				var newRoleRows int
				if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
					rows, err := tx.Query(ctx, `SELECT id FROM app.party_roles WHERE tenant_id=$1 AND party_id=$2 AND role='supplier' FOR NO KEY UPDATE`,
						p.TenantID, project.Customer.ID)
					if err != nil {
						return err
					}
					defer rows.Close()
					for rows.Next() {
						newRoleRows++
					}
					return rows.Err()
				}); err != nil || newRoleRows != 0 {
					t.Fatalf("new role visible while commit held=%d err=%v", newRoleRows, err)
				}
			}
			waitCtx, cancel := context.WithTimeout(ctx, 120*time.Millisecond)
			waitErr := f.Runner.InTenantTx(waitCtx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
				var roleID uuid.UUID
				return tx.QueryRow(ctx, `SELECT id FROM app.party_roles WHERE tenant_id=$1 AND party_id=$2 AND role='customer' FOR NO KEY UPDATE`,
					p.TenantID, project.Customer.ID).Scan(&roleID)
			})
			cancel()
			if waitErr == nil {
				close(release)
				t.Fatal("pre-existing role did not wait for the in-flight command")
			}
			close(release)
			commitErr := <-done
			if rollback && commitErr == nil || !rollback && commitErr != nil {
				t.Fatalf("commit result=%v rollback=%v", commitErr, rollback)
			}
			if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
				var roleID uuid.UUID
				if err := tx.QueryRow(ctx, `SELECT id FROM app.party_roles WHERE tenant_id=$1 AND party_id=$2 AND role='customer' FOR NO KEY UPDATE`,
					p.TenantID, project.Customer.ID).Scan(&roleID); err != nil {
					return err
				}
				return tx.QueryRow(ctx, `SELECT count(*) FROM app.operation_commands WHERE tenant_id=$1 AND request_id=$2`, p.TenantID, requestID).Scan(&visible)
			}); err != nil {
				t.Fatal(err)
			}
			want := 1
			if rollback {
				want = 0
			}
			if visible != want {
				t.Fatalf("command after waiting for owner row=%d, want %d", visible, want)
			}
		})
	}
}

// T-006-B401 (V5): the seeded cash account has no historical floor until an explicit opening.
func TestSeededCashVoidsIncomeFrom1990AfterCategoryArchive(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	var accountID, categoryID uuid.UUID
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id FROM app.money_accounts WHERE tenant_id=$1 AND system_key='default_cash'`, p.TenantID).Scan(&accountID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Historical cash income','income') RETURNING id`, p.TenantID).Scan(&categoryID)
	}); err != nil {
		t.Fatal(err)
	}
	income, err := service.CreateIncome(ctx, p, DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: "1990-01-01", AccountID: accountID,
		Amount: Money{AmountCents: 100, Currency: "ARS"}, CategoryID: categoryID, Description: "Historical opening-free income"}, audit.Entry{})
	if err != nil || income.OperationID == nil {
		t.Fatalf("historical income=%+v err=%v", income, err)
	}
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE app.categories SET archived_at=now() WHERE tenant_id=$1 AND id=$2`, p.TenantID, categoryID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.VoidOperation(ctx, p, *income.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "Historical correction"}, audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	account, err := service.GetAccount(ctx, p, accountID, nil)
	if err != nil || account.Balance.AmountCents != 0 {
		t.Fatalf("seeded cash after historical void=%+v err=%v", account, err)
	}
}

type failingVoidStatementRunner struct {
	db.TxRunner
	statement string
	hits      atomic.Int32
}

type failingVoidStatementTx struct {
	db.Tx
	statement string
	hits      *atomic.Int32
}

type failedVoidRow struct{}

var errInjectedVoidStatement = errors.New("injected void statement failure")

func (failedVoidRow) Scan(...any) error { return errInjectedVoidStatement }

func (tx *failingVoidStatementTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if strings.Contains(sql, tx.statement) {
		tx.hits.Add(1)
		return failedVoidRow{}
	}
	return tx.Tx.QueryRow(ctx, sql, args...)
}

func (tx *failingVoidStatementTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if strings.Contains(sql, tx.statement) {
		tx.hits.Add(1)
		return pgconn.CommandTag{}, errInjectedVoidStatement
	}
	return tx.Tx.Exec(ctx, sql, args...)
}

func (r *failingVoidStatementRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		return fn(ctx, &failingVoidStatementTx{Tx: tx, statement: r.statement, hits: &r.hits})
	})
}

// T-006-B401 (V6): failures to persist the tombstone or command roll back all cash changes.
func TestVoidTombstoneAndCommandFailuresAreAtomic(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	base := openingService(f, f.Runner, audit.NewRecorder())
	for _, statement := range []string{"INSERT INTO app.operation_voids", "INSERT INTO app.operation_commands"} {
		t.Run(statement, func(t *testing.T) {
			created, err := base.CreateAccount(ctx, p, openingCommand(uuid.New(), "Failure "+statement), audit.Entry{})
			if err != nil || created.OperationID == nil || created.AccountID == nil {
				t.Fatalf("fixture account=%+v err=%v", created, err)
			}
			runner := &failingVoidStatementRunner{TxRunner: f.Runner, statement: statement}
			broken := openingService(f, runner, audit.NewRecorder())
			requestID := uuid.New()
			if _, err := broken.VoidOperation(ctx, p, *created.OperationID, VoidCommand{RequestID: requestID, Reason: "Correction"}, audit.Entry{}); !errors.Is(err, errInjectedVoidStatement) {
				t.Fatalf("void error=%v, want injected persistence failure", err)
			}
			if got := runner.hits.Load(); got != 1 {
				t.Fatalf("injected statement %q reached %d times, want 1", statement, got)
			}
			var tombstones, commands int
			if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
				return tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM app.operation_voids WHERE tenant_id=$1 AND operation_id=$2),
					(SELECT count(*) FROM app.operation_commands WHERE tenant_id=$1 AND request_id=$3)`,
					p.TenantID, *created.OperationID, requestID).Scan(&tombstones, &commands)
			}); err != nil {
				t.Fatal(err)
			}
			account, err := base.GetAccount(ctx, p, *created.AccountID, nil)
			if err != nil || tombstones != 0 || commands != 0 || account.Balance.AmountCents != 12345 {
				t.Fatalf("partial failure: tombstones=%d commands=%d account=%+v err=%v", tombstones, commands, account, err)
			}
		})
	}
}

// T-006-B401 (V7): simultaneous void and post leave one tombstone and the balance of the surviving post.
func TestVoidAndPostSerializeOnCashBook(t *testing.T) {
	f := newCashScenario(t)
	ctx := context.Background()
	p := f.A.Users["admin"].Principal
	service := openingService(f, f.Runner, audit.NewRecorder())
	created, err := service.CreateAccount(ctx, p, openingCommand(uuid.New(), "Concurrent post and void"), audit.Entry{})
	if err != nil || created.OperationID == nil || created.AccountID == nil {
		t.Fatalf("fixture account=%+v err=%v", created, err)
	}
	var categoryID uuid.UUID
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Concurrent income','income') RETURNING id`, p.TenantID).Scan(&categoryID)
	}); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	errs := make(chan error, 2)
	go func() {
		<-start
		_, err := service.VoidOperation(ctx, p, *created.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "Correction"}, audit.Entry{})
		errs <- err
	}()
	go func() {
		<-start
		_, err := service.CreateIncome(ctx, p, DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: time.Now().UTC().Format("2006-01-02"),
			AccountID: *created.AccountID, Amount: Money{AmountCents: 7, Currency: "USD"}, CategoryID: categoryID, Description: "Concurrent post"}, audit.Entry{})
		errs <- err
	}()
	close(start)
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	account, err := service.GetAccount(ctx, p, *created.AccountID, nil)
	if err != nil || account.Balance.AmountCents != 7 {
		t.Fatalf("post/void balance=%+v err=%v", account, err)
	}
}

// T-006-B401 (V7): archiving a zero-balance account races safely with voiding one of its movements.
func TestVoidAndAccountArchiveSerialize(t *testing.T) {
	f, p, service, accountID, expenseCategory := directExpenseSetup(t)
	ctx := context.Background()
	var incomeCategory uuid.UUID
	if err := f.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,'Archive race income','income') RETURNING id`, p.TenantID).Scan(&incomeCategory)
	}); err != nil {
		t.Fatal(err)
	}
	income, err := service.CreateIncome(ctx, p, DirectMovementCommand{RequestID: uuid.New(), EffectiveOn: time.Now().UTC().Format("2006-01-02"),
		AccountID: accountID, Amount: Money{AmountCents: 10, Currency: "ARS"}, CategoryID: incomeCategory, Description: "Race income"}, audit.Entry{})
	if err != nil || income.OperationID == nil {
		t.Fatalf("income=%+v err=%v", income, err)
	}
	if _, err := service.CreateExpense(ctx, p, directExpenseInput(accountID, expenseCategory, 10), audit.Entry{}); err != nil {
		t.Fatal(err)
	}
	account, err := service.GetAccount(ctx, p, accountID, nil)
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	voidDone := make(chan error, 1)
	archiveDone := make(chan error, 1)
	go func() {
		<-start
		_, err := service.VoidOperation(ctx, p, *income.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "Correction"}, audit.Entry{})
		voidDone <- err
	}()
	go func() {
		<-start
		_, err := service.ArchiveAccount(ctx, p, accountID, RevisionCommand{RequestID: uuid.New(), ExpectedRevision: account.Revision}, audit.Entry{})
		archiveDone <- err
	}()
	close(start)
	if err := <-voidDone; err != nil {
		t.Fatal(err)
	}
	archiveErr := <-archiveDone
	if archiveErr != nil && !errors.Is(archiveErr, ErrAccountInvalidState) {
		t.Fatalf("archive race error=%v", archiveErr)
	}
	account, err = service.GetAccount(ctx, p, accountID, nil)
	if err != nil || account.Archived || account.Balance.AmountCents != -10 {
		t.Fatalf("account after archive/void=%+v err=%v", account, err)
	}
}

// T-006-B401 (V7): a project metadata edit and void of its allocated expense retain both outcomes.
func TestVoidAndProjectEditSerialize(t *testing.T) {
	f, p, service, accountID, categoryID := directExpenseSetup(t)
	projectRow := directCostProject(t, f, p, "Concurrent project edit", "ARS")
	created, err := service.CreateExpense(context.Background(), p, directExpenseInput(accountID, categoryID, 10,
		AllocationInput{ProjectID: projectRow.ID, Amount: Money{AmountCents: 10, Currency: "ARS"}}), audit.Entry{})
	if err != nil || created.OperationID == nil {
		t.Fatalf("expense=%+v err=%v", created, err)
	}
	newName := "Edited during cash void"
	start := make(chan struct{})
	voidDone := make(chan error, 1)
	editDone := make(chan error, 1)
	go func() {
		<-start
		_, err := service.VoidOperation(context.Background(), p, *created.OperationID, VoidCommand{RequestID: uuid.New(), Reason: "Correction"}, audit.Entry{})
		voidDone <- err
	}()
	go func() {
		<-start
		_, err := f.Projects.Update(context.Background(), p, projectRow.ID,
			project.ProjectChanges{ExpectedRevision: projectRow.Revision, Name: &newName}, project.RequestMeta{})
		editDone <- err
	}()
	close(start)
	if err := <-voidDone; err != nil {
		t.Fatal(err)
	}
	if err := <-editDone; err != nil {
		t.Fatal(err)
	}
	var persistedName string
	if err := f.Runner.InTenantTx(context.Background(), p.TenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM app.projects WHERE tenant_id=$1 AND id=$2`, p.TenantID, projectRow.ID).Scan(&persistedName)
	}); err != nil {
		t.Fatal(err)
	}
	if persistedName != newName {
		t.Fatalf("project name after concurrent void=%q, want %q", persistedName, newName)
	}
}
