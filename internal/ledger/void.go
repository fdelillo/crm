package ledger

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/ledger/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

type voidReference struct {
	partyID  uuid.UUID
	role     party.Role
	ledgerID uuid.UUID
}

func (s *Service) VoidOperation(ctx context.Context, p authz.Principal, operationID uuid.UUID, input operation.VoidInput, meta audit.Entry) (operation.VoidReceipt, error) {
	if !authz.Can(p.Role, authz.MovementsVoid) || !authz.Can(p.Role, authz.PartyFinancesManage) {
		return operation.VoidReceipt{}, authz.ErrForbidden
	}
	input.Reason = strings.TrimSpace(input.Reason)
	if input.RequestID == uuid.Nil || operationID == uuid.Nil {
		return operation.VoidReceipt{}, cash.AccountFields{"request_id": "invalid_value"}
	}
	fingerprint, err := operation.Fingerprint(struct {
		OperationID uuid.UUID `json:"operation_id"`
		Reason      string    `json:"reason"`
	}{operationID, input.Reason})
	if err != nil {
		return operation.VoidReceipt{}, err
	}
	if s.cashVoid == nil {
		return operation.VoidReceipt{}, db.ErrUnavailable
	}
	preflight, ref, err := s.preflightLedgerVoid(ctx, p.TenantID, operationID)
	if err != nil {
		return operation.VoidReceipt{}, err
	}
	if preflight.Owner != operation.OwnerLedger || (preflight.Kind != operation.KindPartyOpening && preflight.Kind != operation.KindCustomerReceipt && preflight.Kind != operation.KindSupplierPurchase) || ref.partyID == uuid.Nil {
		return operation.VoidReceipt{}, cash.ErrVoidInvalidState
	}
	var receipt operation.VoidReceipt
	err = s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		// The stable role row is both the ledger mutex and the COMMIT reconciliation point.
		if _, err := s.roles.LockRoleReferenceInTx(ctx, tx, p.TenantID, ref.partyID, ref.role); err != nil {
			return err
		}
		ops := operation.Operations{}
		prior, err := ops.FindCommandInTx(ctx, tx, p.TenantID, input.RequestID)
		if err == nil {
			if prior.ActorID != p.UserID || prior.Kind != "operation.void" || prior.TargetID != operationID ||
				prior.FingerprintVersion != fingerprint.Version || subtle.ConstantTimeCompare(prior.Fingerprint, fingerprint.Sum[:]) != 1 {
				return cash.ErrCommandConflict
			}
			return json.Unmarshal(prior.Receipt, &receipt)
		}
		if mapped := db.MapError(err); !errors.Is(mapped, db.ErrNotFound) {
			return fmt.Errorf("ledger: find prior void command: %w", mapped)
		}
		if input.Reason == "" || utf8.RuneCountInString(input.Reason) > 2000 || strings.ContainsRune(input.Reason, 0) {
			return cash.AccountFields{"reason": "invalid_value"}
		}
		op, err := ops.GetInTx(ctx, tx, p.TenantID, operationID)
		if err != nil {
			return fmt.Errorf("ledger: get operation for void: %w", db.MapError(err))
		}
		currentRef, err := voidReferenceInTx(ctx, tx, p.TenantID, operationID)
		if err != nil || currentRef != ref || op.Owner != operation.OwnerLedger || op.Kind != preflight.Kind {
			return cash.ErrVoidInvalidState
		}
		receipt = operation.VoidReceipt{RequestID: input.RequestID, OperationID: &operationID,
			AccountRevisions: []operation.CommandRevision{}, Warnings: []string{}}
		if op.Void != nil {
			return saveLedgerVoidCommand(ctx, ops, tx, p, operationID, input.RequestID, fingerprint, receipt)
		}
		if op.Kind == operation.KindSupplierPurchase {
			purchaseID, err := store.New(tx).GetPurchaseByOperation(ctx, store.GetPurchaseByOperationParams{TenantID: p.TenantID, OperationID: operationID})
			if err != nil {
				return db.MapError(err)
			}
			projectIDs, err := store.New(tx).ListPurchaseCostProjectIDs(ctx, store.ListPurchaseCostProjectIDsParams{TenantID: p.TenantID, PurchaseID: uuid.NullUUID{UUID: purchaseID, Valid: true}})
			if err != nil {
				return db.MapError(err)
			}
			if len(projectIDs) > 0 {
				if s.costProjects == nil {
					return db.ErrUnavailable
				}
				if _, err := s.costProjects.LockCostProjectsInTx(ctx, tx, p, projectIDs); err != nil {
					return err
				}
			}
		}
		plan, err := s.cashVoid.PrepareVoidInTx(ctx, tx, p, op)
		if err != nil {
			return err
		}
		if err := s.cashVoid.ValidateVoidInTx(ctx, tx, p, plan); err != nil {
			return err
		}
		token, err := ops.MarkVoidedInTx(ctx, tx, p.TenantID, operationID, p.UserID, input.Reason)
		if err != nil {
			return fmt.Errorf("ledger: mark operation voided: %w", err)
		}
		if err := validateLedgerPrefixesInTx(ctx, tx, p.TenantID, ref.ledgerID); err != nil {
			if errors.Is(err, ErrInvalidLedger) {
				return cash.ErrVoidInvalidState
			}
			return fmt.Errorf("ledger: validate prefixes after void: %w", err)
		}
		applied, err := s.cashVoid.ApplyVoidInTx(ctx, tx, p, plan, &token, meta)
		if err != nil {
			return err
		}
		meta.TenantID, meta.ActorUserID, meta.Action, meta.TargetType, meta.TargetID = p.TenantID, &p.UserID, "operation.voided", "operation", &operationID
		meta.Data = map[string]any{"owner": "ledger", "kind": string(op.Kind)}
		if err := s.audit.Record(ctx, tx, meta); err != nil {
			return fmt.Errorf("ledger: audit operation void: %w", err)
		}
		receipt.AccountRevisions = applied.AccountRevisions
		receipt.Warnings = append(receipt.Warnings, applied.Warnings...)
		if len(applied.AccountRevisions) != 0 {
			id := applied.AccountRevisions[0].AccountID
			receipt.AccountID = &id
		}
		return saveLedgerVoidCommand(ctx, ops, tx, p, operationID, input.RequestID, fingerprint, receipt)
	})
	if err != nil {
		reconciled, found, reconcileErr := s.reconcileLedgerVoid(context.WithoutCancel(ctx), p, ref, operationID, input.RequestID, fingerprint)
		if reconcileErr != nil {
			return operation.VoidReceipt{}, reconcileErr
		}
		if found {
			return reconciled, nil
		}
		return operation.VoidReceipt{}, db.MapError(err)
	}
	return receipt, nil
}

func (s *Service) preflightLedgerVoid(ctx context.Context, tenantID, operationID uuid.UUID) (operation.OperationReference, voidReference, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var op operation.OperationReference
	var ref voidReference
	err := s.runner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		var err error
		op, err = (operation.Operations{}).GetInTx(ctx, tx, tenantID, operationID)
		if err != nil {
			return db.MapError(err)
		}
		ref, err = voidReferenceInTx(ctx, tx, tenantID, operationID)
		return db.MapError(err)
	})
	return op, ref, db.MapError(err)
}

func voidReferenceInTx(ctx context.Context, tx db.Tx, tenantID, operationID uuid.UUID) (voidReference, error) {
	row, err := store.New(tx).GetVoidReferenceByOperation(ctx, store.GetVoidReferenceByOperationParams{TenantID: tenantID, OperationID: operationID})
	if err != nil {
		return voidReference{}, db.MapError(err)
	}
	return voidReference{partyID: row.PartyID, role: party.Role(row.Role), ledgerID: row.LedgerID}, nil
}

func saveLedgerVoidCommand(ctx context.Context, ops operation.Operations, tx db.Tx, p authz.Principal, operationID, requestID uuid.UUID,
	fingerprint operation.CommandFingerprint, receipt operation.VoidReceipt) error {
	encoded, err := json.Marshal(receipt)
	if err != nil {
		return fmt.Errorf("ledger: encode void receipt: %w", err)
	}
	return ops.RecordCommandInTx(ctx, tx, p.TenantID, operation.Command{RequestID: requestID, ActorID: p.UserID, Kind: "operation.void",
		TargetType: "operation", TargetID: operationID, OperationID: uuid.NullUUID{UUID: operationID, Valid: true},
		FingerprintVersion: fingerprint.Version, Fingerprint: fingerprint.Sum[:], Receipt: encoded})
}

func (s *Service) reconcileLedgerVoid(ctx context.Context, p authz.Principal, ref voidReference, operationID, requestID uuid.UUID,
	fingerprint operation.CommandFingerprint) (operation.VoidReceipt, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var receipt operation.VoidReceipt
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if _, err := s.roles.LockRoleReferenceInTx(ctx, tx, p.TenantID, ref.partyID, ref.role); err != nil {
			return err
		}
		command, err := (operation.Operations{}).FindCommandInTx(ctx, tx, p.TenantID, requestID)
		if errors.Is(db.MapError(err), db.ErrNotFound) {
			return nil
		}
		if err != nil {
			return db.MapError(err)
		}
		if command.ActorID != p.UserID || command.Kind != "operation.void" || command.TargetID != operationID ||
			command.FingerprintVersion != fingerprint.Version || subtle.ConstantTimeCompare(command.Fingerprint, fingerprint.Sum[:]) != 1 {
			return cash.ErrCommandConflict
		}
		return json.Unmarshal(command.Receipt, &receipt)
	})
	if err != nil {
		return operation.VoidReceipt{}, false, db.MapError(err)
	}
	return receipt, receipt.RequestID != uuid.Nil, nil
}
