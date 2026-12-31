package cash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/cash/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

var ErrAccountInvalidState = errors.New("cash: account lifecycle state conflict")

type OpeningCommand struct {
	RequestID        uuid.UUID `json:"request_id"`
	ExpectedRevision int64     `json:"expected_revision"`
	Balance          Money     `json:"balance"`
	EffectiveOn      string    `json:"effective_on"`
	Description      *string   `json:"description"`
}

type RevisionCommand struct {
	RequestID        uuid.UUID `json:"request_id"`
	ExpectedRevision int64     `json:"expected_revision"`
}

func (s *Service) CreateTransfer(ctx context.Context, p authz.Principal, input TransferCommand, meta audit.Entry) (CommandReceipt, error) {
	if !authz.Can(p.Role, authz.MoneyAccountsManage) || !authz.Can(p.Role, authz.FinancialOperationsManage) {
		return CommandReceipt{}, authz.ErrForbidden
	}
	if input.Description != nil {
		value := strings.TrimSpace(*input.Description)
		if value == "" {
			return CommandReceipt{}, s.rejectConsumedRequestID(ctx, p, input.RequestID, AccountFields{"description": "invalid_value"})
		}
		input.Description = &value
	}
	if input.RequestID == uuid.Nil {
		return CommandReceipt{}, AccountFields{"request_id": "invalid_value"}
	}
	fingerprint, err := operation.Fingerprint(input)
	if err != nil {
		return CommandReceipt{}, err
	}
	var receipt CommandReceipt
	err = s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := lockCashBook(ctx, tx, p.TenantID, true); err != nil {
			return err
		}
		ops := operation.Operations{}
		if found, err := readCommand(ctx, tx, p, input.RequestID, "cash.transfer.create", fingerprint, &receipt); found || err != nil {
			return err
		}
		location, err := s.locations.LocationInTx(ctx, tx, p.TenantID)
		if err != nil {
			return fmt.Errorf("cash: transfer timezone: %w", err)
		}
		date, err := parseLocalDate(input.EffectiveOn, location)
		if err != nil {
			return AccountFields{"effective_on": "invalid_value"}
		}
		now := s.clock.Now().In(location)
		if date.Format("2006-01-02") > now.AddDate(0, 0, 1).Format("2006-01-02") {
			return AccountFields{"effective_on": "after_tomorrow"}
		}
		source, err := getAccountInTx(ctx, tx, p.TenantID, input.SourceAccountID)
		if err != nil {
			return fmt.Errorf("cash: transfer source: %w", err)
		}
		destination, err := getAccountInTx(ctx, tx, p.TenantID, input.DestinationAccountID)
		if err != nil {
			return fmt.Errorf("cash: transfer destination: %w", err)
		}
		if fields := ValidateTransfer(input, source, destination); len(fields) > 0 {
			if fields["source_account_id"] == "invalid_state" || fields["destination_account_id"] == "invalid_state" {
				return ErrMovementInvalidState
			}
			return fields
		}
		if floor, err := s.openingFloorInTx(ctx, tx, p.TenantID, source); err != nil {
			return err
		} else if floor != nil && date.Before(*floor) {
			return AccountFields{"effective_on": "before_opening"}
		}
		if floor, err := s.openingFloorInTx(ctx, tx, p.TenantID, destination); err != nil {
			return err
		} else if floor != nil && date.Before(*floor) {
			return AccountFields{"effective_on": "before_opening"}
		}
		currentBalances, err := s.balanceReader.BalancesInTx(ctx, tx, p.TenantID, BalanceQuery{AccountIDs: []uuid.UUID{source.ID, destination.ID}})
		if err != nil {
			return err
		}
		if _, err := SumSignedAmounts([]int64{currentBalances.Accounts[source.ID].Current.AmountCents, -input.SourceAmount.AmountCents}); errors.Is(err, ErrAmountOutOfRange) {
			return AccountFields{"source_amount": "out_of_range"}
		} else if err != nil {
			return err
		}
		if _, err := SumSignedAmounts([]int64{currentBalances.Accounts[destination.ID].Current.AmountCents, input.DestinationAmount.AmountCents}); errors.Is(err, ErrAmountOutOfRange) {
			return AccountFields{"destination_amount": "out_of_range"}
		} else if err != nil {
			return err
		}
		op, err := ops.CreateInTx(ctx, tx, p.TenantID, operation.OwnerCash, operation.KindTransfer, date, p.UserID)
		if err != nil {
			return fmt.Errorf("cash: create transfer operation: %w", db.MapError(err))
		}
		postingMovements := []PostingMovement{
			{AccountID: source.ID, Direction: DirectionOut, Amount: input.SourceAmount},
			{AccountID: destination.ID, Direction: DirectionIn, Amount: input.DestinationAmount},
		}
		if input.Description != nil {
			postingMovements[0].Description = *input.Description
			postingMovements[1].Description = *input.Description
		}
		posted, err := s.PostInTx(ctx, tx, p, Posting{Operation: op, Owner: operation.OwnerCash, Kind: operation.KindTransfer,
			EffectiveOn: date, Classification: "internal_transfer", Movements: postingMovements})
		// PostInTx checks every chronological prefix and the totals per currency.
		if errors.Is(err, ErrAmountOutOfRange) {
			return AccountFields{"source_amount": "out_of_range"}
		}
		if err != nil {
			return fmt.Errorf("cash: post transfer: %w", err)
		}
		receipt = CommandReceipt{RequestID: input.RequestID, OperationID: ptrUUID(op.ID()), AccountRevisions: posted.AccountRevisions, Warnings: []string{}}
		for _, id := range []uuid.UUID{source.ID, destination.ID} {
			balances, err := s.balanceReader.BalancesInTx(ctx, tx, p.TenantID, BalanceQuery{AccountIDs: []uuid.UUID{id}})
			if err != nil {
				return err
			}
			if balances.Accounts[id].Current.AmountCents < 0 {
				receipt.Warnings = append(receipt.Warnings, "negative_balance")
			}
		}
		meta.TenantID, meta.ActorUserID, meta.Action, meta.TargetType, meta.TargetID = p.TenantID, &p.UserID, "cash.transfer_created", "operation", ptrUUID(op.ID())
		meta.Data = map[string]any{"source_account_id": source.ID, "destination_account_id": destination.ID, "source_currency": string(source.Currency), "destination_currency": string(destination.Currency)}
		if err := s.audit.Record(ctx, tx, meta); err != nil {
			return fmt.Errorf("cash: audit transfer: %w", err)
		}
		return saveLifecycleCommand(ctx, tx, p, "cash.transfer.create", op.ID(), input.RequestID, fingerprint, receipt)
	})
	if err != nil {
		reconciled, found, reconcileErr := s.reconcileCommand(context.WithoutCancel(ctx), p.TenantID, p.UserID, input.RequestID, uuid.Nil, "cash.transfer.create", fingerprint)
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

func (s *Service) CreateOpening(ctx context.Context, p authz.Principal, accountID uuid.UUID, input OpeningCommand, meta audit.Entry) (CommandReceipt, error) {
	if !authz.Can(p.Role, authz.MoneyAccountsManage) || !authz.Can(p.Role, authz.FinancialOperationsManage) {
		return CommandReceipt{}, authz.ErrForbidden
	}
	if input.RequestID == uuid.Nil {
		return CommandReceipt{}, AccountFields{"request_id": "invalid_value"}
	}
	if input.ExpectedRevision > MaxSafeAmount {
		return CommandReceipt{}, s.rejectConsumedRequestID(ctx, p, input.RequestID, AccountFields{"expected_revision": "invalid_value"})
	}
	if input.ExpectedRevision < 1 {
		return CommandReceipt{}, s.rejectConsumedRequestID(ctx, p, input.RequestID, AccountFields{"expected_revision": "invalid_value"})
	}
	if input.Description != nil {
		value := strings.TrimSpace(*input.Description)
		if value == "" || utf8.RuneCountInString(value) > 2000 || strings.ContainsRune(value, 0) {
			return CommandReceipt{}, s.rejectConsumedRequestID(ctx, p, input.RequestID, AccountFields{"description": "invalid_value"})
		}
		input.Description = &value
	}
	if err := ValidateOpening(input.Balance); err != nil {
		return CommandReceipt{}, s.rejectConsumedRequestID(ctx, p, input.RequestID, AccountFields{"balance": "invalid_value"})
	}
	fingerprint, err := operation.Fingerprint(struct {
		AccountID uuid.UUID
		Input     OpeningCommand
	}{accountID, input})
	if err != nil {
		return CommandReceipt{}, err
	}
	var receipt CommandReceipt
	err = s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := lockCashBook(ctx, tx, p.TenantID, true); err != nil {
			return err
		}
		ops := operation.Operations{}
		if found, err := readCommand(ctx, tx, p, input.RequestID, "cash.opening.create", fingerprint, &receipt); found || err != nil {
			return err
		}
		account, err := getAccountInTx(ctx, tx, p.TenantID, accountID)
		if err != nil {
			return err
		}
		if input.Balance.Currency != string(account.Currency) {
			return AccountFields{"balance": "currency_mismatch"}
		}
		if account.ArchivedAt != nil || input.ExpectedRevision != account.Revision {
			return ErrAccountInvalidState
		}
		openings, err := store.New(tx).ListCashOpeningsForAccounts(ctx, store.ListCashOpeningsForAccountsParams{TenantID: p.TenantID, AccountIds: []uuid.UUID{accountID}})
		if err != nil {
			return db.MapError(err)
		}
		validity, err := ops.ValidityInTx(ctx, tx, p.TenantID, openingOperationIDs(openings))
		if err != nil {
			return err
		}
		for _, row := range validity {
			if !row.Voided {
				return ErrAccountInvalidState
			}
		}
		location, err := s.locations.LocationInTx(ctx, tx, p.TenantID)
		if err != nil {
			return err
		}
		date, err := parseLocalDate(input.EffectiveOn, location)
		if err != nil {
			return AccountFields{"effective_on": "invalid_value"}
		}
		if date.Format("2006-01-02") > s.clock.Now().In(location).AddDate(0, 0, 1).Format("2006-01-02") {
			return AccountFields{"effective_on": "after_tomorrow"}
		}
		if account.OpeningDate != nil && date.Before(*account.OpeningDate) {
			return AccountFields{"effective_on": "before_opening"}
		}
		movements, err := store.New(tx).ListCashMovementsForAccounts(ctx, store.ListCashMovementsForAccountsParams{TenantID: p.TenantID, AccountIds: []uuid.UUID{accountID}})
		if err != nil {
			return db.MapError(err)
		}
		movementOperationIDs := make([]uuid.UUID, 0, len(movements))
		for _, movement := range movements {
			if movement.Classification != "opening" {
				movementOperationIDs = append(movementOperationIDs, movement.OperationID)
			}
		}
		movementValidity, err := ops.ValidityInTx(ctx, tx, p.TenantID, movementOperationIDs)
		if err != nil {
			return err
		}
		liveOperations := map[uuid.UUID]bool{}
		for _, state := range movementValidity {
			liveOperations[state.OperationID] = !state.Voided
		}
		for _, movement := range movements {
			if movement.Classification != "opening" && liveOperations[movement.OperationID] && movement.EffectiveOn.Time.Before(date) {
				return AccountFields{"effective_on": "after_first_movement"}
			}
		}
		op, err := ops.CreateInTx(ctx, tx, p.TenantID, operation.OwnerCash, operation.KindOpening, date, p.UserID)
		if err != nil {
			return db.MapError(err)
		}
		_, err = store.New(tx).InsertCashOpening(ctx, store.InsertCashOpeningParams{TenantID: p.TenantID, OperationID: op.ID(), AccountID: accountID,
			SignedBalanceCents: input.Balance.AmountCents, Currency: input.Balance.Currency, EffectiveOn: pgtype.Date{Time: date, Valid: true}})
		if err != nil {
			return db.MapError(err)
		}
		if input.Balance.AmountCents != 0 {
			amount, direction := input.Balance.AmountCents, DirectionIn
			if amount < 0 {
				amount, direction = -amount, DirectionOut
			}
			_, err = store.New(tx).InsertCashOpeningMovement(ctx, store.InsertCashOpeningMovementParams{TenantID: p.TenantID, OperationID: op.ID(), AccountID: accountID, Direction: string(direction), AmountCents: amount, AmountCurrency: input.Balance.Currency, EffectiveOn: pgtype.Date{Time: date, Valid: true}})
			if err != nil {
				return db.MapError(err)
			}
		}
		updated, err := store.New(tx).IncrementAccountActivity(ctx, store.IncrementAccountActivityParams{TenantID: p.TenantID, ID: accountID})
		if err != nil {
			return db.MapError(err)
		}
		receipt.AccountRevisions = []CommandRevision{{AccountID: accountID, Revision: updated.Revision, ActivityRevision: updated.ActivityRevision}}
		if err := s.validateAccountsAndTotalsInTx(ctx, tx, p.TenantID); err != nil {
			if errors.Is(err, ErrAmountOutOfRange) {
				return AccountFields{"balance": "out_of_range"}
			}
			return err
		}
		balances, err := s.balanceReader.BalancesInTx(ctx, tx, p.TenantID, BalanceQuery{AccountIDs: []uuid.UUID{accountID}})
		if err != nil {
			return err
		}
		if balances.Accounts[accountID].Current.AmountCents < 0 {
			receipt.Warnings = []string{"negative_balance"}
		} else {
			receipt.Warnings = []string{}
		}
		receipt.RequestID, receipt.OperationID, receipt.AccountID = input.RequestID, ptrUUID(op.ID()), ptrUUID(accountID)
		if receipt.AccountRevisions == nil {
			receipt.AccountRevisions = []CommandRevision{}
		}
		meta.TenantID, meta.ActorUserID, meta.Action, meta.TargetType, meta.TargetID = p.TenantID, &p.UserID, "cash.opening_created", "operation", ptrUUID(op.ID())
		meta.Data = map[string]any{"account_id": accountID, "currency": string(account.Currency)}
		if err := s.audit.Record(ctx, tx, meta); err != nil {
			return err
		}
		return saveLifecycleCommand(ctx, tx, p, "cash.opening.create", op.ID(), input.RequestID, fingerprint, receipt)
	})
	if err != nil {
		reconciled, found, reconcileErr := s.reconcileCommand(context.WithoutCancel(ctx), p.TenantID, p.UserID, input.RequestID, uuid.Nil, "cash.opening.create", fingerprint)
		if reconcileErr != nil {
			return CommandReceipt{}, reconcileErr
		}
		if found {
			return reconciled, nil
		}
	}
	return receipt, err
}

func (s *Service) UpdateAccount(ctx context.Context, p authz.Principal, accountID uuid.UUID, input AccountUpdateCommand, meta audit.Entry) (CommandReceipt, error) {
	if !authz.Can(p.Role, authz.MoneyAccountsManage) {
		return CommandReceipt{}, authz.ErrForbidden
	}
	if input.RequestID == uuid.Nil {
		return CommandReceipt{}, AccountFields{"request_id": "invalid_value"}
	}
	if input.ExpectedRevision > MaxSafeAmount {
		return CommandReceipt{}, s.rejectConsumedRequestID(ctx, p, input.RequestID, AccountFields{"expected_revision": "invalid_value"})
	}
	requestID := input.RequestID
	input, fields := NormalizeAccountUpdate(input)
	if len(fields) != 0 {
		return CommandReceipt{}, s.rejectConsumedRequestID(ctx, p, requestID, fields)
	}
	fingerprint, err := operation.Fingerprint(struct {
		AccountID uuid.UUID
		Input     AccountUpdateCommand
	}{accountID, input})
	if err != nil {
		return CommandReceipt{}, err
	}
	var receipt CommandReceipt
	err = s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := lockCashBook(ctx, tx, p.TenantID, true); err != nil {
			return err
		}
		if found, err := readCommand(ctx, tx, p, input.RequestID, "money_account.update", fingerprint, &receipt); found || err != nil {
			return err
		}
		account, err := getAccountInTx(ctx, tx, p.TenantID, accountID)
		if err != nil {
			return err
		}
		if account.Revision != input.ExpectedRevision {
			return ErrAccountInvalidState
		}
		hasHistory, err := store.New(tx).MoneyAccountHasHistory(ctx, store.MoneyAccountHasHistoryParams{TenantID: p.TenantID, ID: accountID})
		if err != nil {
			return db.MapError(err)
		}
		if hasHistory && (input.Type != nil || input.Currency != nil) {
			return ErrAccountInvalidState
		}
		name, typ, currency := account.Name, account.Type, account.Currency
		if input.Name != nil {
			name = *input.Name
		}
		if input.Type != nil {
			typ = *input.Type
		}
		if input.Currency != nil {
			currency = *input.Currency
		}
		updated, err := store.New(tx).UpdateMoneyAccount(ctx, store.UpdateMoneyAccountParams{TenantID: p.TenantID, ID: accountID, Name: name, Type: string(typ), Currency: string(currency), ExpectedRevision: input.ExpectedRevision})
		if err != nil {
			mapped := db.MapError(err)
			if constraintName(mapped, "money_accounts_active_name_key") {
				return ErrAccountNameTaken
			}
			if constraintName(mapped, "money_accounts_revision_chk") {
				return ErrAccountInvalidState
			}
			return mapped
		}
		receipt = CommandReceipt{RequestID: input.RequestID, AccountID: ptrUUID(accountID), AccountRevisions: []CommandRevision{{AccountID: accountID, Revision: updated.Revision, ActivityRevision: updated.ActivityRevision}}, Warnings: []string{}}
		meta.TenantID, meta.ActorUserID, meta.Action, meta.TargetType, meta.TargetID = p.TenantID, &p.UserID, "account.updated", "money_account", ptrUUID(accountID)
		meta.Data = map[string]any{"renamed": input.Name != nil, "type_changed": input.Type != nil, "currency_changed": input.Currency != nil}
		if err := s.audit.Record(ctx, tx, meta); err != nil {
			return err
		}
		return saveAccountCommand(ctx, tx, p, "money_account.update", accountID, input.RequestID, fingerprint, receipt)
	})
	if err != nil {
		reconciled, found, reconcileErr := s.reconcileCommand(context.WithoutCancel(ctx), p.TenantID, p.UserID, input.RequestID, accountID, "money_account.update", fingerprint)
		if reconcileErr != nil {
			return CommandReceipt{}, reconcileErr
		}
		if found {
			return reconciled, nil
		}
	}
	return receipt, err
}

func (s *Service) ArchiveAccount(ctx context.Context, p authz.Principal, accountID uuid.UUID, input RevisionCommand, meta audit.Entry) (CommandReceipt, error) {
	return s.setAccountArchived(ctx, p, accountID, input, true, meta)
}

func (s *Service) RestoreAccount(ctx context.Context, p authz.Principal, accountID uuid.UUID, input RevisionCommand, meta audit.Entry) (CommandReceipt, error) {
	return s.setAccountArchived(ctx, p, accountID, input, false, meta)
}

func (s *Service) setAccountArchived(ctx context.Context, p authz.Principal, accountID uuid.UUID, input RevisionCommand, archived bool, meta audit.Entry) (CommandReceipt, error) {
	if !authz.Can(p.Role, authz.MoneyAccountsManage) {
		return CommandReceipt{}, authz.ErrForbidden
	}
	fields := AccountFields{}
	if input.RequestID == uuid.Nil {
		fields["request_id"] = "invalid_value"
	}
	if input.ExpectedRevision > MaxSafeAmount {
		return CommandReceipt{}, s.rejectConsumedRequestID(ctx, p, input.RequestID, AccountFields{"expected_revision": "invalid_value"})
	}
	if input.ExpectedRevision < 1 {
		fields["expected_revision"] = "invalid_value"
	}
	if len(fields) > 0 {
		return CommandReceipt{}, s.rejectConsumedRequestID(ctx, p, input.RequestID, fields)
	}
	kind := "money_account.restore"
	action := "account.restored"
	if archived {
		kind, action = "money_account.archive", "account.archived"
	}
	fingerprint, err := operation.Fingerprint(struct {
		AccountID        uuid.UUID
		ExpectedRevision int64
		Archived         bool
	}{accountID, input.ExpectedRevision, archived})
	if err != nil {
		return CommandReceipt{}, err
	}
	var receipt CommandReceipt
	err = s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := lockCashBook(ctx, tx, p.TenantID, true); err != nil {
			return err
		}
		if found, err := readCommand(ctx, tx, p, input.RequestID, kind, fingerprint, &receipt); found || err != nil {
			return err
		}
		account, err := getAccountInTx(ctx, tx, p.TenantID, accountID)
		if err != nil {
			return err
		}
		isArchived := account.ArchivedAt != nil
		if isArchived == archived {
			receipt = CommandReceipt{RequestID: input.RequestID, AccountID: ptrUUID(accountID), AccountRevisions: []CommandRevision{{AccountID: accountID, Revision: account.Revision, ActivityRevision: account.ActivityRevision}}, Warnings: []string{}}
			return saveAccountCommand(ctx, tx, p, kind, accountID, input.RequestID, fingerprint, receipt)
		}
		if account.Revision != input.ExpectedRevision {
			return ErrAccountInvalidState
		}
		if archived {
			balances, err := s.balanceReader.BalancesInTx(ctx, tx, p.TenantID, BalanceQuery{AccountIDs: []uuid.UUID{accountID}})
			if err != nil {
				return err
			}
			if balances.Accounts[accountID].Current.AmountCents != 0 {
				return ErrAccountInvalidState
			}
		}
		updated, err := store.New(tx).SetMoneyAccountArchived(ctx, store.SetMoneyAccountArchivedParams{TenantID: p.TenantID, ID: accountID, Archived: archived, ExpectedRevision: input.ExpectedRevision})
		if err != nil {
			mapped := db.MapError(err)
			if constraintName(mapped, "money_accounts_active_name_key") {
				return ErrAccountNameTaken
			}
			if constraintName(mapped, "money_accounts_revision_chk") {
				return ErrAccountInvalidState
			}
			return mapped
		}
		receipt = CommandReceipt{RequestID: input.RequestID, AccountID: ptrUUID(accountID), AccountRevisions: []CommandRevision{{AccountID: accountID, Revision: updated.Revision, ActivityRevision: updated.ActivityRevision}}, Warnings: []string{}}
		meta.TenantID, meta.ActorUserID, meta.Action, meta.TargetType, meta.TargetID = p.TenantID, &p.UserID, action, "money_account", ptrUUID(accountID)
		meta.Data = map[string]any{}
		if err := s.audit.Record(ctx, tx, meta); err != nil {
			return err
		}
		return saveAccountCommand(ctx, tx, p, kind, accountID, input.RequestID, fingerprint, receipt)
	})
	if err != nil {
		reconciled, found, reconcileErr := s.reconcileCommand(context.WithoutCancel(ctx), p.TenantID, p.UserID, input.RequestID, accountID, kind, fingerprint)
		if reconcileErr != nil {
			return CommandReceipt{}, reconcileErr
		}
		if found {
			return reconciled, nil
		}
	}
	return receipt, err
}

// rejectConsumedRequestID gives an already-used id precedence over validation errors on a resent command.
func (s *Service) rejectConsumedRequestID(ctx context.Context, p authz.Principal, requestID uuid.UUID, validationErr error) error {
	if requestID == uuid.Nil {
		return validationErr
	}
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := lockCashBook(ctx, tx, p.TenantID, true); err != nil {
			return err
		}
		_, err := (operation.Operations{}).FindCommandInTx(ctx, tx, p.TenantID, requestID)
		if errors.Is(db.MapError(err), db.ErrNotFound) {
			return nil
		}
		if err != nil {
			return db.MapError(err)
		}
		return ErrCommandConflict
	})
	if err != nil {
		return err
	}
	return validationErr
}

func (s *Service) validateAccountsAndTotalsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID) error {
	accounts, err := listAccountsInTx(ctx, tx, tenantID, true)
	if err != nil {
		return err
	}
	allIDs := make([]uuid.UUID, 0, len(accounts))
	byCurrency := map[Currency][]int64{}
	for _, account := range accounts {
		allIDs = append(allIDs, account.ID)
	}
	balances, err := s.balanceReader.BalancesInTx(ctx, tx, tenantID, BalanceQuery{AccountIDs: allIDs})
	if err != nil {
		return err
	}
	for _, account := range accounts {
		byCurrency[account.Currency] = append(byCurrency[account.Currency], balances.Accounts[account.ID].Current.AmountCents)
	}
	for currency, values := range byCurrency {
		if _, err := SumSignedAmounts(values); err != nil {
			return fmt.Errorf("cash: total %s: %w", currency, err)
		}
	}
	return nil
}

func readCommand(ctx context.Context, tx db.Tx, p authz.Principal, id uuid.UUID, kind string, fingerprint operation.CommandFingerprint, receipt *CommandReceipt) (bool, error) {
	prior, err := (operation.Operations{}).FindCommandInTx(ctx, tx, p.TenantID, id)
	if errors.Is(db.MapError(err), db.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, db.MapError(err)
	}
	if prior.ActorID != p.UserID || prior.Kind != kind || prior.FingerprintVersion != fingerprint.Version || !equalBytes(prior.Fingerprint, fingerprint.Sum[:]) {
		return false, ErrCommandConflict
	}
	if err := json.Unmarshal(prior.Receipt, receipt); err != nil {
		return false, err
	}
	return true, nil
}

func saveLifecycleCommand(ctx context.Context, tx db.Tx, p authz.Principal, kind string, operationID, requestID uuid.UUID, fingerprint operation.CommandFingerprint, receipt CommandReceipt) error {
	encoded, err := json.Marshal(receipt)
	if err != nil {
		return err
	}
	return db.MapError((operation.Operations{}).RecordCommandInTx(ctx, tx, p.TenantID, operation.Command{RequestID: requestID, ActorID: p.UserID,
		Kind: kind, TargetType: "operation", TargetID: operationID, OperationID: uuid.NullUUID{UUID: operationID, Valid: true}, FingerprintVersion: fingerprint.Version, Fingerprint: fingerprint.Sum[:], Receipt: encoded}))
}

func saveAccountCommand(ctx context.Context, tx db.Tx, p authz.Principal, kind string, accountID, requestID uuid.UUID, fingerprint operation.CommandFingerprint, receipt CommandReceipt) error {
	encoded, err := json.Marshal(receipt)
	if err != nil {
		return err
	}
	return db.MapError((operation.Operations{}).RecordCommandInTx(ctx, tx, p.TenantID, operation.Command{RequestID: requestID, ActorID: p.UserID,
		Kind: kind, TargetType: "money_account", TargetID: accountID, FingerprintVersion: fingerprint.Version, Fingerprint: fingerprint.Sum[:], Receipt: encoded}))
}

func constraintName(err error, name string) bool {
	var constraint *db.ConstraintError
	if errors.As(err, &constraint) && constraint.Constraint == name {
		return true
	}
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.ConstraintName == name
}

func openingOperationIDs(rows []store.AppCashOpening) []uuid.UUID {
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.OperationID
	}
	return ids
}
func ptrUUID(id uuid.UUID) *uuid.UUID { return &id }
