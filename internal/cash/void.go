package cash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/cash/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

var ErrVoidInvalidState = errors.New("cash: operation cannot be voided by this route")
var ErrVoidBalanceRange = errors.New("cash: void would make balance unsafe")

type VoidOwner interface {
	PrepareVoidInTx(context.Context, db.Tx, authz.Principal, operation.OperationReference) (*CashVoidPlan, error)
	ValidateVoidInTx(context.Context, db.Tx, authz.Principal, *CashVoidPlan) error
	ApplyVoidInTx(context.Context, db.Tx, authz.Principal, *CashVoidPlan, *operation.VoidToken, audit.Entry) (CommandRevision, error)
}

type voidPlanState uint8

const (
	voidPlanPrepared voidPlanState = iota + 1
	voidPlanValidated
	voidPlanApplied
)

// CashVoidPlan holds immutable cash references prepared for one transaction and actor.
// Its fields and state are private so callers cannot forge or retarget a plan.
type CashVoidPlan struct {
	tx            db.Tx
	tenantID      uuid.UUID
	actorID       uuid.UUID
	operationID   uuid.UUID
	accountID     uuid.UUID
	kind          operation.Kind
	currency      Currency
	signedBalance int64
	state         *voidPlanState
}

type VoidCommand struct {
	RequestID uuid.UUID `json:"request_id"`
	Reason    string    `json:"reason"`
}

// VoidOperation reverses an opening by appending a tombstone; the opening facts remain immutable.
func (s *Service) VoidOperation(ctx context.Context, p authz.Principal, operationID uuid.UUID, input VoidCommand, meta audit.Entry) (CommandReceipt, error) {
	if !authz.Can(p.Role, authz.MovementsVoid) {
		return CommandReceipt{}, authz.ErrForbidden
	}
	if !authz.Can(p.Role, authz.MoneyAccountsManage) {
		return CommandReceipt{}, authz.ErrForbidden
	}
	input.Reason = strings.TrimSpace(input.Reason)
	if input.RequestID == uuid.Nil || input.Reason == "" || utf8.RuneCountInString(input.Reason) > 2000 || strings.ContainsRune(input.Reason, 0) {
		fields := AccountFields{}
		if input.RequestID == uuid.Nil {
			fields["request_id"] = "invalid_value"
		}
		if input.Reason == "" || utf8.RuneCountInString(input.Reason) > 2000 || strings.ContainsRune(input.Reason, 0) {
			fields["reason"] = "invalid_value"
		}
		return CommandReceipt{}, fields
	}
	fingerprint, err := operation.Fingerprint(struct {
		OperationID uuid.UUID `json:"operation_id"`
		Reason      string    `json:"reason"`
	}{operationID, input.Reason})
	if err != nil {
		return CommandReceipt{}, err
	}
	var receipt CommandReceipt
	err = s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		operations := operation.Operations{}
		preflight, err := operations.GetInTx(ctx, tx, p.TenantID, operationID)
		if err != nil {
			return fmt.Errorf("cash: preflight operation for void: %w", db.MapError(err))
		}
		if preflight.Owner != operation.OwnerCash || preflight.Kind != operation.KindOpening {
			return ErrVoidInvalidState
		}
		policy, err := operation.DefaultOwnerCatalog().Policy(preflight.Owner)
		if err != nil || policy.VoidRoute != operation.VoidDispatch {
			return authz.ErrForbidden
		}
		owner := VoidOwner(s)
		var plan *CashVoidPlan
		lock := func() error { return lockCashBook(ctx, tx, p.TenantID, true) }
		if preflight.Void == nil {
			plan, err = prepareVoidBeforeCashBook(ctx, tx, p, preflight, owner, lock)
			if err != nil {
				return err
			}
		} else if err := lock(); err != nil {
			return err
		}
		prior, err := operations.FindCommandInTx(ctx, tx, p.TenantID, input.RequestID)
		if err == nil {
			if prior.ActorID != p.UserID || prior.Kind != "operation.void" || prior.TargetID != operationID ||
				prior.FingerprintVersion != fingerprint.Version || !equalBytes(prior.Fingerprint, fingerprint.Sum[:]) {
				return ErrCommandConflict
			}
			if err := json.Unmarshal(prior.Receipt, &receipt); err != nil {
				return fmt.Errorf("cash: decode void receipt: %w", err)
			}
			return nil
		}
		if mapped := db.MapError(err); !errors.Is(mapped, db.ErrNotFound) {
			return fmt.Errorf("cash: find previous void command: %w", mapped)
		}
		op, err := operations.GetInTx(ctx, tx, p.TenantID, operationID)
		if err != nil {
			return fmt.Errorf("cash: get operation for void: %w", db.MapError(err))
		}
		if op.Owner != operation.OwnerCash || op.Kind != operation.KindOpening || preflight.ID != op.ID {
			return ErrVoidInvalidState
		}
		receipt = CommandReceipt{RequestID: input.RequestID, OperationID: &operationID, AccountRevisions: []CommandRevision{}, Warnings: []string{}}
		if op.Void != nil {
			return saveVoidCommand(ctx, operations, tx, p, operationID, input.RequestID, fingerprint, receipt)
		}
		if plan == nil || plan.operationID != op.ID || plan.kind != op.Kind {
			return ErrVoidInvalidState
		}
		if err := owner.ValidateVoidInTx(ctx, tx, p, plan); err != nil {
			return err
		}
		token, err := operations.MarkVoidedInTx(ctx, tx, p.TenantID, operationID, p.UserID, input.Reason)
		if err != nil {
			return fmt.Errorf("cash: mark operation voided: %w", db.MapError(err))
		}
		revision, err := owner.ApplyVoidInTx(ctx, tx, p, plan, &token, meta)
		if err != nil {
			return err
		}
		receipt.AccountID = &revision.AccountID
		receipt.AccountRevisions = []CommandRevision{revision}
		return saveVoidCommand(ctx, operations, tx, p, operationID, input.RequestID, fingerprint, receipt)
	})
	if err != nil {
		reconciled, found, reconcileErr := s.reconcileCommand(context.WithoutCancel(ctx), p.TenantID, p.UserID,
			input.RequestID, operationID, "operation.void", fingerprint)
		if reconcileErr != nil {
			return CommandReceipt{}, reconcileErr
		}
		if found {
			return reconciled, nil
		}
		return CommandReceipt{}, err
	}
	return receipt, nil
}

func prepareVoidBeforeCashBook(ctx context.Context, tx db.Tx, p authz.Principal, op operation.OperationReference,
	owner VoidOwner, acquireCashBookLock func() error) (*CashVoidPlan, error) {
	plan, err := owner.PrepareVoidInTx(ctx, tx, p, op)
	if err != nil {
		return nil, err
	}
	if err := acquireCashBookLock(); err != nil {
		return nil, err
	}
	return plan, nil
}

func (s *Service) PrepareVoidInTx(ctx context.Context, tx db.Tx, p authz.Principal, op operation.OperationReference) (*CashVoidPlan, error) {
	if tx == nil || op.Owner != operation.OwnerCash || op.Kind != operation.KindOpening || op.ID == uuid.Nil || op.Void != nil {
		return nil, ErrVoidInvalidState
	}
	opening, err := store.New(tx).GetCashOpeningByOperation(ctx, store.GetCashOpeningByOperationParams{TenantID: p.TenantID, OperationID: op.ID})
	if err != nil {
		return nil, fmt.Errorf("cash: prepare opening void: %w", db.MapError(err))
	}
	state := voidPlanPrepared
	return &CashVoidPlan{tx: tx, tenantID: p.TenantID, actorID: p.UserID, operationID: op.ID,
		accountID: opening.AccountID, kind: op.Kind, currency: Currency(opening.Currency),
		signedBalance: opening.SignedBalanceCents, state: &state}, nil
}

func (s *Service) ValidateVoidInTx(ctx context.Context, tx db.Tx, p authz.Principal, plan *CashVoidPlan) error {
	if err := validateVoidPlanBinding(tx, p, plan, voidPlanPrepared); err != nil {
		return err
	}
	accounts, err := listAccountsInTx(ctx, tx, p.TenantID, true)
	if err != nil {
		return fmt.Errorf("cash: validate void balance: %w", err)
	}
	ids := make([]uuid.UUID, 0, len(accounts))
	for _, account := range accounts {
		if account.Currency == plan.currency {
			ids = append(ids, account.ID)
		}
	}
	balances, err := s.balanceReader.BalancesInTx(ctx, tx, p.TenantID, BalanceQuery{AccountIDs: ids})
	if err != nil {
		return fmt.Errorf("cash: validate void balance: %w", err)
	}
	var total int64
	for _, id := range ids {
		var addErr error
		total, addErr = AddSigned(total, balances.Accounts[id].Current.AmountCents)
		if addErr != nil {
			return ErrVoidBalanceRange
		}
	}
	if _, err := AddSigned(total, -plan.signedBalance); err != nil {
		return ErrVoidBalanceRange
	}
	*plan.state = voidPlanValidated
	return nil
}

func validateVoidPlanBinding(tx db.Tx, p authz.Principal, plan *CashVoidPlan, want voidPlanState) error {
	if plan == nil || plan.state == nil || *plan.state != want || !sameVoidTx(plan.tx, tx) || plan.tenantID != p.TenantID || plan.actorID != p.UserID ||
		plan.operationID == uuid.Nil || plan.accountID == uuid.Nil {
		return ErrVoidInvalidState
	}
	return nil
}

func sameVoidTx(a, b db.Tx) bool {
	if a == nil || b == nil {
		return false
	}
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	return va.IsValid() && vb.IsValid() && va.Type() == vb.Type() && va.Kind() == reflect.Pointer && va.Pointer() == vb.Pointer()
}

func (s *Service) ApplyVoidInTx(ctx context.Context, tx db.Tx, p authz.Principal, plan *CashVoidPlan, token *operation.VoidToken, meta audit.Entry) (CommandRevision, error) {
	if err := validateVoidPlanBinding(tx, p, plan, voidPlanValidated); err != nil {
		return CommandRevision{}, err
	}
	if err := token.ConsumeFor(tx, p.TenantID, p.UserID, plan.operationID); err != nil {
		return CommandRevision{}, ErrVoidInvalidState
	}
	*plan.state = voidPlanApplied
	account, err := store.New(tx).IncrementAccountActivity(ctx, store.IncrementAccountActivityParams{TenantID: p.TenantID, ID: plan.accountID})
	if err != nil {
		return CommandRevision{}, fmt.Errorf("cash: revise voided account: %w", db.MapError(err))
	}
	meta.TenantID, meta.ActorUserID, meta.Action, meta.TargetType, meta.TargetID = p.TenantID, &p.UserID, "cash.operation_voided", "operation", &plan.operationID
	meta.Data = map[string]any{"kind": string(plan.kind)}
	if err := s.audit.Record(ctx, tx, meta); err != nil {
		return CommandRevision{}, fmt.Errorf("cash: audit void: %w", err)
	}
	return CommandRevision{AccountID: account.ID, Revision: account.Revision, ActivityRevision: account.ActivityRevision}, nil
}

func saveVoidCommand(ctx context.Context, operations operation.Operations, tx db.Tx, p authz.Principal, operationID, requestID uuid.UUID,
	fingerprint operation.CommandFingerprint, receipt CommandReceipt) error {
	encoded, err := json.Marshal(receipt)
	if err != nil {
		return fmt.Errorf("cash: encode void receipt: %w", err)
	}
	if err := operations.RecordCommandInTx(ctx, tx, p.TenantID, operation.Command{RequestID: requestID,
		ActorID: p.UserID, Kind: "operation.void", TargetType: "operation", TargetID: operationID,
		OperationID: uuid.NullUUID{UUID: operationID, Valid: true}, FingerprintVersion: fingerprint.Version,
		Fingerprint: fingerprint.Sum[:], Receipt: encoded}); err != nil {
		return fmt.Errorf("cash: record void command: %w", db.MapError(err))
	}
	return nil
}
