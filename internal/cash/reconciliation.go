package cash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

var errCommandAbsent = errors.New("cash: command absent after reconciliation lock")

func (s *Service) reconcileCommand(ctx context.Context, tenantID, actorID, requestID, targetID uuid.UUID,
	kind string, fingerprint operation.CommandFingerprint) (CommandReceipt, bool, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	var receipt CommandReceipt
	err := s.runner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		if err := lockCashBook(ctx, tx, tenantID, true); err != nil {
			return err
		}
		command, err := (operation.Operations{}).FindCommandInTx(ctx, tx, tenantID, requestID)
		if err != nil {
			mapped := db.MapError(err)
			if errors.Is(mapped, db.ErrNotFound) {
				return errCommandAbsent
			}
			return fmt.Errorf("cash: reconcile command lookup: %w", mapped)
		}
		if command.ActorID != actorID || command.Kind != kind || (targetID != uuid.Nil && command.TargetID != targetID) ||
			command.FingerprintVersion != fingerprint.Version || !equalBytes(command.Fingerprint, fingerprint.Sum[:]) {
			return ErrCommandConflict
		}
		if err := json.Unmarshal(command.Receipt, &receipt); err != nil {
			return fmt.Errorf("cash: reconcile command receipt: %w", err)
		}
		return nil
	})
	if errors.Is(err, errCommandAbsent) {
		return CommandReceipt{}, false, nil
	}
	if errors.Is(err, ErrCommandConflict) {
		return CommandReceipt{}, false, ErrCommandConflict
	}
	if err != nil {
		mapped := db.MapError(err)
		return CommandReceipt{}, false, fmt.Errorf("cash: reconcile command: %w", mapped)
	}
	return receipt, true, nil
}
