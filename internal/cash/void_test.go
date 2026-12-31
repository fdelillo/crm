package cash

import (
	"context"
	"errors"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type voidPlanTx struct{ marker byte }

func (*voidPlanTx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}
func (*voidPlanTx) Query(context.Context, string, ...any) (pgx.Rows, error) { return nil, nil }
func (*voidPlanTx) QueryRow(context.Context, string, ...any) pgx.Row        { return nil }
func (*voidPlanTx) TenantID() (uuid.UUID, bool)                             { return uuid.Nil, false }
func (*voidPlanTx) AsTenant(context.Context, uuid.UUID) error               { return nil }
func (*voidPlanTx) AsSystem(context.Context, db.SystemRole) error           { return nil }

// T-006-B101 (Q2): a void reason containing NUL is rejected before reaching PostgreSQL.
func TestVoidReasonRejectsNUL(t *testing.T) {
	if fields := validateVoidReason("bad\x00reason"); fields["reason"] != "invalid_value" {
		t.Fatalf("void reason fields = %v, want reason invalid_value", fields)
	}
}

func TestVoidRestorationResultRequiresArchivedAccountToBecomeNonzero(t *testing.T) {
	if !voidRestoresAccount(true, 25) {
		t.Fatal("void returning a nonzero balance to an archived account must report restoration")
	}
	if voidRestoresAccount(true, 0) {
		t.Fatal("void leaving an archived account at zero must not report restoration")
	}
	if voidRestoresAccount(false, 25) {
		t.Fatal("active account must not report restoration")
	}
}

// T-006-B301 (M1, M13): cash dispatch may tombstone openings, direct movements and transfers, preserving their immutable facts.
func TestCashOperationVoidDispatch(t *testing.T) {
	for _, tc := range []struct {
		kind operation.Kind
		want bool
	}{
		{operation.KindOpening, true},
		{operation.KindDirectIncome, true},
		{operation.KindDirectExpense, true},
		{operation.KindTransfer, true},
		{operation.KindCashCount, false},
		{operation.KindPartyOpening, false},
	} {
		if got := isCashVoidableKind(tc.kind); got != tc.want {
			t.Errorf("isCashVoidableKind(%q) = %v, want %v", tc.kind, got, tc.want)
		}
	}
}

// T-006-B404 (DD-8): an incomplete startup data scan returns unavailable before reading storage.
func TestVoidOperationDisabledUntilOwnerDataValidation(t *testing.T) {
	service := &Service{}
	registry, err := operation.NewVoidOwnerRegistry(operation.DefaultOwnerCatalog(), map[operation.Owner]operation.VoidOwner{operation.OwnerCash: service}, nil,
		[]operation.OwnerInstallation{{Owner: operation.OwnerCash, Installed: true}, {Owner: operation.OwnerLedger}, {Owner: operation.OwnerProject}, {Owner: operation.OwnerQuote}})
	if err != nil {
		t.Fatal(err)
	}
	registry.RequireDataValidation()
	service.voidOwners = registry
	p := authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}
	_, err = service.VoidOperation(context.Background(), p, uuid.New(), VoidCommand{RequestID: uuid.New(), Reason: "corrección"}, audit.Entry{})
	if !errors.Is(err, db.ErrUnavailable) {
		t.Fatalf("pending owner validation error = %v, want db.ErrUnavailable", err)
	}
	registry.CompleteDataValidation(errors.New("database scan failed"))
	_, err = service.VoidOperation(context.Background(), p, uuid.New(), VoidCommand{RequestID: uuid.New(), Reason: "corrección"}, audit.Entry{})
	if !errors.Is(err, db.ErrUnavailable) {
		t.Fatalf("failed owner validation error = %v, want db.ErrUnavailable", err)
	}
}

// T-006-B102 (DD-8, DD-12): a prepared cash void plan is tied to one transaction, tenant, and actor.
func TestCashVoidPlanRejectsForeignAndReusedContext(t *testing.T) {
	tx := &voidPlanTx{marker: 1}
	otherTx := &voidPlanTx{marker: 2}
	p := authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}
	state := voidPlanPrepared
	accountID := uuid.New()
	plan := &CashVoidPlan{tx: tx, tenantID: p.TenantID, actorID: p.UserID, operationID: uuid.New(), accountID: accountID,
		effects: []voidEffect{{accountID: accountID}}, state: &state}
	if err := validateVoidPlanBinding(otherTx, p, plan, voidPlanPrepared); !errors.Is(err, ErrVoidInvalidState) {
		t.Fatalf("foreign transaction binding error=%v", err)
	}
	foreignTenant := p
	foreignTenant.TenantID = uuid.New()
	if err := validateVoidPlanBinding(tx, foreignTenant, plan, voidPlanPrepared); !errors.Is(err, ErrVoidInvalidState) {
		t.Fatalf("foreign tenant binding error=%v", err)
	}
	foreignActor := p
	foreignActor.UserID = uuid.New()
	if err := validateVoidPlanBinding(tx, foreignActor, plan, voidPlanPrepared); !errors.Is(err, ErrVoidInvalidState) {
		t.Fatalf("foreign actor binding error=%v", err)
	}
	if err := validateVoidPlanBinding(tx, p, plan, voidPlanPrepared); err != nil {
		t.Fatalf("valid prepared plan error=%v", err)
	}
	state = voidPlanValidated
	if err := validateVoidPlanBinding(tx, p, plan, voidPlanPrepared); !errors.Is(err, ErrVoidInvalidState) {
		t.Fatalf("reused prepared plan error=%v", err)
	}
	if err := validateVoidPlanBinding(tx, p, plan, voidPlanValidated); err != nil {
		t.Fatalf("validated plan error=%v", err)
	}
}

type orderedVoidOwner struct {
	locked  *bool
	prepare bool
}

func (o *orderedVoidOwner) PrepareVoidInTx(_ context.Context, tx db.Tx, p authz.Principal, op operation.OperationReference) (*CashVoidPlan, error) {
	if *o.locked {
		return nil, errors.New("prepare called after CashBook lock")
	}
	o.prepare = true
	state := voidPlanPrepared
	return &CashVoidPlan{tx: tx, tenantID: p.TenantID, actorID: p.UserID, operationID: op.ID,
		accountID: uuid.New(), effects: []voidEffect{{accountID: uuid.New()}}, state: &state}, nil
}

func (*orderedVoidOwner) ValidateVoidInTx(context.Context, db.Tx, authz.Principal, *CashVoidPlan) error {
	panic("unexpected validation in lock-order test")
}

func (*orderedVoidOwner) ApplyVoidInTx(context.Context, db.Tx, authz.Principal, *CashVoidPlan, *operation.VoidToken, audit.Entry) (VoidApplyResult, error) {
	panic("unexpected application in lock-order test")
}

// T-006-B102 (§7.2): preparation runs before the participant acquires CashBook's lock.
func TestVoidPreparationPrecedesCashBookLock(t *testing.T) {
	locked := false
	owner := &orderedVoidOwner{locked: &locked}
	tx := &voidPlanTx{marker: 3}
	p := authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}
	op := operation.OperationReference{ID: uuid.New(), Owner: operation.OwnerCash, Kind: operation.KindOpening}
	plan, err := prepareVoidBeforeCashBook(t.Context(), tx, p, op, owner, func() error {
		if !owner.prepare {
			t.Fatal("CashBook lock acquired before preparation")
		}
		locked = true
		return nil
	})
	if err != nil || plan == nil || !locked || !owner.prepare {
		t.Fatalf("prepare/lock order: plan=%v prepared=%v locked=%v err=%v", plan != nil, owner.prepare, locked, err)
	}
}

// T-006-B402 (V10): ledger operations with no cash effects prepare and validate an empty plan.
func TestCashVoidProtocolAcceptsCashlessLedgerReferences(t *testing.T) {
	tx := &voidPlanTx{marker: 4}
	p := authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}
	service := &Service{}
	for _, kind := range []operation.Kind{operation.KindPartyOpening, operation.KindSupplierPurchase,
		operation.KindSupplierCreditApplication, operation.KindEmployeeCharge} {
		plan, err := service.PrepareVoidInTx(t.Context(), tx, p, operation.OperationReference{
			ID: uuid.New(), Owner: operation.OwnerLedger, Kind: kind,
		})
		if err != nil {
			t.Fatalf("PrepareVoidInTx(%q): %v", kind, err)
		}
		if plan.accountID != uuid.Nil || len(plan.effects) != 0 {
			t.Fatalf("PrepareVoidInTx(%q) returned cash effects: %+v", kind, plan.effects)
		}
		if err := service.ValidateVoidInTx(t.Context(), tx, p, plan); err != nil {
			t.Fatalf("ValidateVoidInTx(%q): %v", kind, err)
		}
		if *plan.state != voidPlanValidated {
			t.Fatalf("plan state = %v, want validated", *plan.state)
		}
	}
}

// T-006-B402 (V10): no-cash references are limited to approved ledger kinds; own-route owners cannot use dispatch.
func TestCashVoidProtocolRejectsUnsupportedEmptyReferences(t *testing.T) {
	tx := &voidPlanTx{marker: 5}
	p := authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}
	service := &Service{}
	for _, op := range []operation.OperationReference{
		{ID: uuid.New(), Owner: operation.OwnerLedger, Kind: operation.KindCustomerReceipt},
		{ID: uuid.New(), Owner: operation.OwnerProject, Kind: operation.KindOngoing},
		{ID: uuid.New(), Owner: operation.OwnerQuote, Kind: operation.KindQuoteApproval},
	} {
		if _, err := service.PrepareVoidInTx(t.Context(), tx, p, op); !errors.Is(err, ErrVoidInvalidState) {
			t.Errorf("PrepareVoidInTx(%s/%s) error = %v, want invalid state", op.Owner, op.Kind, err)
		}
	}
}
