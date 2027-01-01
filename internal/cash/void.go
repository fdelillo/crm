package cash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"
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

func isCashVoidableKind(kind operation.Kind) bool {
	return kind == operation.KindOpening || kind == operation.KindDirectIncome || kind == operation.KindDirectExpense || kind == operation.KindTransfer
}

type VoidOwner interface {
	PrepareVoidInTx(context.Context, db.Tx, authz.Principal, operation.OperationReference) (*CashVoidPlan, error)
	ValidateVoidInTx(context.Context, db.Tx, authz.Principal, *CashVoidPlan) error
	ApplyVoidInTx(context.Context, db.Tx, authz.Principal, *CashVoidPlan, *operation.VoidToken, audit.Entry) (VoidApplyResult, error)
}

type VoidApplyResult struct {
	AccountRevisions   []CommandRevision
	RestoredAccountIDs []uuid.UUID
	Warnings           []string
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
	effects       []voidEffect
	state         *voidPlanState
}

type voidEffect struct {
	accountID uuid.UUID
	currency  Currency
	signed    int64
}

type VoidCommand = operation.VoidInput

func validateVoidReason(reason string) AccountFields {
	if reason == "" || utf8.RuneCountInString(reason) > 2000 || strings.ContainsRune(reason, 0) {
		return AccountFields{"reason": "invalid_value"}
	}
	return nil
}

// T-006-B402: cash uses the same Prepare -> Validate -> MarkVoided -> Apply protocol as dispatch owners.
// VoidOperation reverses supported cash operations by appending a tombstone; original facts remain immutable.
func (s *Service) VoidOperation(ctx context.Context, p authz.Principal, operationID uuid.UUID, input VoidCommand, meta audit.Entry) (CommandReceipt, error) {
	if !authz.Can(p.Role, authz.MovementsVoid) {
		return CommandReceipt{}, authz.ErrForbidden
	}
	input.Reason = strings.TrimSpace(input.Reason)
	if input.RequestID == uuid.Nil {
		return CommandReceipt{}, AccountFields{"request_id": "invalid_value"}
	}
	fingerprint, err := operation.Fingerprint(struct {
		OperationID uuid.UUID `json:"operation_id"`
		Reason      string    `json:"reason"`
	}{operationID, input.Reason})
	if err != nil {
		return CommandReceipt{}, err
	}
	preflight, err := s.preflightVoidOwner(ctx, p.TenantID, operationID)
	if err != nil {
		return CommandReceipt{}, err
	}
	policy, err := operation.DefaultOwnerCatalog().Policy(preflight.Owner)
	if err != nil {
		return CommandReceipt{}, ErrVoidInvalidState
	}
	if !operation.DefaultOwnerCatalog().Supports(preflight.Owner, preflight.Kind) {
		return CommandReceipt{}, ErrVoidInvalidState
	}
	if policy.VoidRoute == operation.VoidOwnRoute {
		return CommandReceipt{}, ErrVoidInvalidState
	}
	if preflight.Owner != operation.OwnerCash {
		if s.voidOwners == nil {
			return CommandReceipt{}, db.ErrUnavailable
		}
		if err := s.voidOwners.ValidateDataOwner(preflight.Owner); err != nil {
			return CommandReceipt{}, err
		}
		if fields := validateVoidReason(input.Reason); len(fields) != 0 {
			receipt, found, err := s.findConfirmedExternalVoid(ctx, p, operationID, input.RequestID, fingerprint)
			if err != nil {
				return CommandReceipt{}, err
			}
			if found {
				return receipt, nil
			}
			return CommandReceipt{}, fields
		}
		return s.voidOwners.Dispatch(ctx, p, preflight.Owner, operationID, input, meta)
	}
	var receipt CommandReceipt
	err = s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		operations := operation.Operations{}
		preflight, err := operations.GetInTx(ctx, tx, p.TenantID, operationID)
		if err != nil {
			return fmt.Errorf("cash: preflight operation for void: %w", db.MapError(err))
		}
		if preflight.Owner != operation.OwnerCash || !isCashVoidableKind(preflight.Kind) {
			return ErrVoidInvalidState
		}
		if !authz.Can(p.Role, authz.MoneyAccountsManage) {
			return authz.ErrForbidden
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
		if fields := validateVoidReason(input.Reason); len(fields) != 0 {
			return fields
		}
		op, err := operations.GetInTx(ctx, tx, p.TenantID, operationID)
		if err != nil {
			return fmt.Errorf("cash: get operation for void: %w", db.MapError(err))
		}
		if op.Owner != operation.OwnerCash || !isCashVoidableKind(op.Kind) || preflight.ID != op.ID {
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
		if s.reconciliations != nil && s.reconciliations.Available() {
			movements, err := store.New(tx).ListCashMovementsForOperation(ctx, store.ListCashMovementsForOperationParams{TenantID: p.TenantID, OperationID: operationID})
			if err != nil {
				return fmt.Errorf("cash: read movements for reconciliation release: %w", db.MapError(err))
			}
			ids := make([]uuid.UUID, 0, len(movements))
			for _, movement := range movements {
				ids = append(ids, movement.ID)
			}
			if err := s.reconciliations.ReleaseCashMatchesInTx(ctx, tx, p, ids, operationID); err != nil {
				return fmt.Errorf("cash: release reconciliation matches: %w", err)
			}
		}
		token, err := operations.MarkVoidedInTx(ctx, tx, p.TenantID, operationID, p.UserID, input.Reason)
		if err != nil {
			return fmt.Errorf("cash: mark operation voided: %w", db.MapError(err))
		}
		applied, err := owner.ApplyVoidInTx(ctx, tx, p, plan, &token, meta)
		if err != nil {
			return err
		}
		receipt.AccountRevisions = applied.AccountRevisions
		receipt.Warnings = append(receipt.Warnings, applied.Warnings...)
		if len(applied.AccountRevisions) > 0 {
			receipt.AccountID = &applied.AccountRevisions[0].AccountID
		}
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

// findConfirmedExternalVoid checks only committed request evidence. An external owner
// owns its upper-row wait and commit reconciliation; cash must not lock CashBook here.
func (s *Service) findConfirmedExternalVoid(ctx context.Context, p authz.Principal, operationID, requestID uuid.UUID,
	fingerprint operation.CommandFingerprint) (CommandReceipt, bool, error) {
	lookupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var receipt CommandReceipt
	var found bool
	err := s.runner.InTenantTx(lookupCtx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		prior, err := (operation.Operations{}).FindCommandInTx(ctx, tx, p.TenantID, requestID)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				return nil
			}
			return fmt.Errorf("cash: read confirmed external void command: %w", db.MapError(err))
		}
		found = true
		if prior.ActorID != p.UserID || prior.Kind != "operation.void" || prior.TargetID != operationID ||
			prior.FingerprintVersion != fingerprint.Version || !equalBytes(prior.Fingerprint, fingerprint.Sum[:]) {
			return ErrCommandConflict
		}
		if err := json.Unmarshal(prior.Receipt, &receipt); err != nil {
			return fmt.Errorf("cash: decode confirmed external void receipt: %w", err)
		}
		return nil
	})
	if err != nil {
		return CommandReceipt{}, false, db.MapError(err)
	}
	return receipt, found, nil
}

func (s *Service) preflightVoidOwner(ctx context.Context, tenantID, operationID uuid.UUID) (operation.OperationReference, error) {
	lookupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var ref operation.OperationReference
	err := s.runner.InTenantTx(lookupCtx, tenantID, func(ctx context.Context, tx db.Tx) error {
		var err error
		ref, err = (operation.Operations{}).GetInTx(ctx, tx, tenantID, operationID)
		return db.MapError(err)
	})
	return ref, db.MapError(err)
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

func voidRestoresAccount(archived bool, postVoidBalance int64) bool {
	return archived && postVoidBalance != 0
}

func (s *Service) PrepareVoidInTx(ctx context.Context, tx db.Tx, p authz.Principal, op operation.OperationReference) (*CashVoidPlan, error) {
	if tx == nil || op.ID == uuid.Nil || op.Void != nil {
		return nil, ErrVoidInvalidState
	}
	if op.Owner == operation.OwnerLedger && isCashlessLedgerKind(op.Kind) {
		state := voidPlanPrepared
		return &CashVoidPlan{tx: tx, tenantID: p.TenantID, actorID: p.UserID, operationID: op.ID,
			kind: op.Kind, effects: []voidEffect{}, state: &state}, nil
	}
	if op.Owner == operation.OwnerLedger && isLedgerCashKind(op.Kind) {
		movements, err := store.New(tx).ListCashMovementsForOperation(ctx, store.ListCashMovementsForOperationParams{TenantID: p.TenantID, OperationID: op.ID})
		if err != nil {
			return nil, fmt.Errorf("cash: prepare ledger cash void: %w", db.MapError(err))
		}
		if len(movements) < 1 || len(movements) > 20 {
			return nil, ErrVoidInvalidState
		}
		seenAccounts := make(map[uuid.UUID]struct{}, len(movements))
		effects := make([]voidEffect, 0, len(movements))
		for _, movement := range movements {
			owner, kind, rule, ok := postingRule(movement.Classification)
			if !ok || owner != op.Owner || kind != op.Kind || (rule.direction != "" && movement.Direction != string(rule.direction)) {
				return nil, ErrVoidInvalidState
			}
			if _, exists := seenAccounts[movement.AccountID]; exists {
				return nil, ErrVoidInvalidState
			}
			seenAccounts[movement.AccountID] = struct{}{}
			signed := movement.AmountCents
			if movement.Direction == string(DirectionOut) {
				signed = -signed
			}
			effects = append(effects, voidEffect{accountID: movement.AccountID, currency: Currency(movement.AmountCurrency), signed: signed})
		}
		state := voidPlanPrepared
		return &CashVoidPlan{tx: tx, tenantID: p.TenantID, actorID: p.UserID, operationID: op.ID,
			accountID: effects[0].accountID, kind: op.Kind, currency: effects[0].currency, signedBalance: effects[0].signed,
			effects: effects, state: &state}, nil
	}
	if op.Owner != operation.OwnerCash || !isCashVoidableKind(op.Kind) {
		return nil, ErrVoidInvalidState
	}
	var effects []voidEffect
	switch op.Kind {
	case operation.KindOpening:
		opening, err := store.New(tx).GetCashOpeningByOperation(ctx, store.GetCashOpeningByOperationParams{TenantID: p.TenantID, OperationID: op.ID})
		if err != nil {
			return nil, fmt.Errorf("cash: prepare opening void: %w", db.MapError(err))
		}
		effects = []voidEffect{{accountID: opening.AccountID, currency: Currency(opening.Currency), signed: opening.SignedBalanceCents}}
	case operation.KindTransfer:
		movements, err := store.New(tx).ListCashMovementsForOperation(ctx, store.ListCashMovementsForOperationParams{TenantID: p.TenantID, OperationID: op.ID})
		if err != nil {
			return nil, fmt.Errorf("cash: prepare transfer void: %w", db.MapError(err))
		}
		if len(movements) != 2 || movements[0].Classification != "internal_transfer" || movements[1].Classification != "internal_transfer" || movements[0].AccountID == movements[1].AccountID {
			return nil, ErrVoidInvalidState
		}
		for _, movement := range movements {
			signed := movement.AmountCents
			if movement.Direction == string(DirectionOut) {
				signed = -signed
			}
			effects = append(effects, voidEffect{accountID: movement.AccountID, currency: Currency(movement.AmountCurrency), signed: signed})
		}
	default:
		movements, err := store.New(tx).ListCashMovementsForOperation(ctx, store.ListCashMovementsForOperationParams{TenantID: p.TenantID, OperationID: op.ID})
		if err != nil {
			return nil, fmt.Errorf("cash: prepare direct void: %w", db.MapError(err))
		}
		wantClassification := map[operation.Kind]string{
			operation.KindDirectIncome:  "direct_income",
			operation.KindDirectExpense: "direct_expense",
		}[op.Kind]
		if len(movements) != 1 || movements[0].Classification != wantClassification {
			return nil, ErrVoidInvalidState
		}
		movement := movements[0]
		signed := movement.AmountCents
		if movement.Direction == string(DirectionOut) {
			signed = -signed
		}
		effects = []voidEffect{{accountID: movement.AccountID, currency: Currency(movement.AmountCurrency), signed: signed}}
		allocations, err := store.New(tx).ListCashCostAllocationsForOperation(ctx, store.ListCashCostAllocationsForOperationParams{TenantID: p.TenantID, OperationID: op.ID})
		if err != nil {
			return nil, fmt.Errorf("cash: prepare direct cost void: %w", db.MapError(err))
		}
		projectIDs := make([]uuid.UUID, 0, len(allocations))
		for _, allocation := range allocations {
			projectIDs = append(projectIDs, allocation.ProjectID)
		}
		if _, err := s.labels.Projects.LockCostProjectsInTx(ctx, tx, p, projectIDs); err != nil {
			return nil, fmt.Errorf("cash: lock direct cost projects for void: %w", err)
		}
	}
	state := voidPlanPrepared
	return &CashVoidPlan{tx: tx, tenantID: p.TenantID, actorID: p.UserID, operationID: op.ID,
		accountID: effects[0].accountID, kind: op.Kind, currency: effects[0].currency,
		signedBalance: effects[0].signed, effects: effects, state: &state}, nil
}

func isCashlessLedgerKind(kind operation.Kind) bool {
	switch kind {
	case operation.KindPartyOpening, operation.KindSupplierPurchase, operation.KindSupplierCreditApplication, operation.KindEmployeeCharge:
		return true
	default:
		return false
	}
}

func isLedgerCashKind(kind operation.Kind) bool {
	switch kind {
	case operation.KindCustomerReceipt, operation.KindSupplierPayment, operation.KindCashPurchase,
		operation.KindEmployeePayment, operation.KindDirectEmployeePayment, operation.KindPartnerContribution,
		operation.KindPartnerWithdrawal:
		return true
	default:
		return false
	}
}

func (s *Service) ValidateVoidInTx(ctx context.Context, tx db.Tx, p authz.Principal, plan *CashVoidPlan) error {
	if err := validateVoidPlanBinding(tx, p, plan, voidPlanPrepared); err != nil {
		return err
	}
	if err := lockCashBook(ctx, tx, p.TenantID, true); err != nil {
		return err
	}
	if len(plan.effects) == 0 {
		if !isCashlessLedgerKind(plan.kind) {
			return ErrVoidInvalidState
		}
		*plan.state = voidPlanValidated
		return nil
	}
	accounts, err := listAccountsInTx(ctx, tx, p.TenantID, true)
	if err != nil {
		return fmt.Errorf("cash: validate void balance: %w", err)
	}
	ids := make([]uuid.UUID, 0, len(accounts))
	for _, account := range accounts {
		ids = append(ids, account.ID)
	}
	rows, err := store.New(tx).ListCashMovementsForAccounts(ctx, store.ListCashMovementsForAccountsParams{TenantID: p.TenantID, AccountIds: ids})
	if err != nil {
		return fmt.Errorf("cash: read movements for void balance: %w", db.MapError(err))
	}
	operationIDs := make([]uuid.UUID, 0, len(rows))
	movementsByAccount := make(map[uuid.UUID][]Movement, len(ids))
	for _, row := range rows {
		operationIDs = append(operationIDs, row.OperationID)
		movementsByAccount[row.AccountID] = append(movementsByAccount[row.AccountID], Movement{
			ID: row.ID, OperationID: row.OperationID, AccountID: row.AccountID, Direction: Direction(row.Direction),
			Amount: Money{AmountCents: row.AmountCents, Currency: row.AmountCurrency}, EffectiveOn: row.EffectiveOn.Time, CreatedAt: row.CreatedAt,
		})
	}
	validity, err := (operation.Operations{}).ValidityInTx(ctx, tx, p.TenantID, operationIDs)
	if err != nil {
		return fmt.Errorf("cash: read operation validity for void balance: %w", err)
	}
	voided := make(map[uuid.UUID]bool, len(validity)+1)
	for _, item := range validity {
		voided[item.OperationID] = item.Voided
	}
	voided[plan.operationID] = true
	totals := map[Currency][]int64{}
	for _, account := range accounts {
		balance, err := CalculateBalance(account.ID, string(account.Currency), movementsByAccount[account.ID], voided, nil)
		if err != nil {
			return ErrVoidBalanceRange
		}
		totals[account.Currency] = append(totals[account.Currency], balance.Current.AmountCents)
	}
	for _, amounts := range totals {
		if _, err := SumSignedAmounts(amounts); err != nil {
			return ErrVoidBalanceRange
		}
	}
	*plan.state = voidPlanValidated
	return nil
}

func validateVoidPlanBinding(tx db.Tx, p authz.Principal, plan *CashVoidPlan, want voidPlanState) error {
	if plan == nil || plan.state == nil || *plan.state != want || !sameVoidTx(plan.tx, tx) || plan.tenantID != p.TenantID || plan.actorID != p.UserID ||
		plan.operationID == uuid.Nil || (len(plan.effects) > 0 && plan.accountID == uuid.Nil) || (len(plan.effects) == 0 && plan.accountID != uuid.Nil) {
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

func (s *Service) ApplyVoidInTx(ctx context.Context, tx db.Tx, p authz.Principal, plan *CashVoidPlan, token *operation.VoidToken, meta audit.Entry) (VoidApplyResult, error) {
	if err := validateVoidPlanBinding(tx, p, plan, voidPlanValidated); err != nil {
		return VoidApplyResult{}, err
	}
	if err := token.ConsumeFor(tx, p.TenantID, p.UserID, plan.operationID); err != nil {
		return VoidApplyResult{}, ErrVoidInvalidState
	}
	*plan.state = voidPlanApplied
	if len(plan.effects) == 0 {
		return VoidApplyResult{AccountRevisions: []CommandRevision{}, RestoredAccountIDs: []uuid.UUID{}}, nil
	}
	unique := map[uuid.UUID]struct{}{}
	ids := make([]uuid.UUID, 0, len(plan.effects))
	for _, effect := range plan.effects {
		if _, ok := unique[effect.accountID]; !ok {
			unique[effect.accountID] = struct{}{}
			ids = append(ids, effect.accountID)
		}
	}
	revisions := make([]CommandRevision, 0, len(ids))
	restored := make([]uuid.UUID, 0, len(ids))
	negativeBalance := false
	for _, id := range ids {
		account, err := store.New(tx).IncrementAccountActivity(ctx, store.IncrementAccountActivityParams{TenantID: p.TenantID, ID: id})
		if err != nil {
			return VoidApplyResult{}, fmt.Errorf("cash: revise voided account: %w", db.MapError(err))
		}
		balance, err := s.balanceReader.BalancesInTx(ctx, tx, p.TenantID, BalanceQuery{AccountIDs: []uuid.UUID{id}})
		if err != nil {
			return VoidApplyResult{}, err
		}
		if voidRestoresAccount(account.ArchivedAt != nil, balance.Accounts[id].Current.AmountCents) {
			updated, err := store.New(tx).SetMoneyAccountArchived(ctx, store.SetMoneyAccountArchivedParams{TenantID: p.TenantID, ID: id, Archived: false, ExpectedRevision: account.Revision})
			if err != nil {
				mapped := db.MapError(err)
				if constraintName(mapped, "money_accounts_active_name_key") {
					return VoidApplyResult{}, ErrVoidInvalidState
				}
				return VoidApplyResult{}, mapped
			}
			account = updated
			restored = append(restored, id)
			meta.TenantID, meta.ActorUserID, meta.Action, meta.TargetType, meta.TargetID = p.TenantID, &p.UserID, "account.restored", "money_account", &id
			meta.Data = map[string]any{"cause": "operation_void"}
			if err := s.audit.Record(ctx, tx, meta); err != nil {
				return VoidApplyResult{}, err
			}
		}
		if balance.Accounts[id].Current.AmountCents < 0 {
			negativeBalance = true
		}
		revisions = append(revisions, CommandRevision{AccountID: account.ID, Revision: account.Revision, ActivityRevision: account.ActivityRevision})
	}
	meta.TenantID, meta.ActorUserID, meta.Action, meta.TargetType, meta.TargetID = p.TenantID, &p.UserID, "cash.operation_voided", "operation", &plan.operationID
	meta.Data = map[string]any{"kind": string(plan.kind)}
	if err := s.audit.Record(ctx, tx, meta); err != nil {
		return VoidApplyResult{}, fmt.Errorf("cash: audit void: %w", err)
	}
	warnings := []string{}
	if len(restored) != 0 {
		warnings = append(warnings, "account_restored")
	}
	if negativeBalance {
		warnings = append(warnings, "negative_balance")
	}
	return VoidApplyResult{AccountRevisions: revisions, RestoredAccountIDs: restored, Warnings: warnings}, nil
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
