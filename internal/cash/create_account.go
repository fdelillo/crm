package cash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/cash/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

var ErrCommandConflict = errors.New("cash: request id conflicts with a previous command")
var ErrAccountNameTaken = errors.New("cash: account name taken")

type CreateAccountCommand struct {
	RequestID      uuid.UUID `json:"request_id"`
	Name           string    `json:"name"`
	Type           string    `json:"type"`
	Currency       string    `json:"currency"`
	OpeningBalance Money     `json:"opening_balance"`
	OpeningDate    string    `json:"opening_date"`
}

type CommandRevision struct {
	AccountID        uuid.UUID `json:"account_id"`
	Revision         int64     `json:"revision"`
	ActivityRevision int64     `json:"activity_revision"`
}

type CommandReceipt struct {
	RequestID        uuid.UUID         `json:"request_id"`
	OperationID      *uuid.UUID        `json:"operation_id"`
	AccountID        *uuid.UUID        `json:"account_id"`
	AttachmentID     *uuid.UUID        `json:"attachment_id"`
	CashCountID      *uuid.UUID        `json:"cash_count_id"`
	AccountRevisions []CommandRevision `json:"account_revisions"`
	Warnings         []string          `json:"warnings"`
}

// CreateAccount makes the account and its initial opening effects one tenant transaction.
func (s *Service) CreateAccount(ctx context.Context, p authz.Principal, input CreateAccountCommand, meta audit.Entry) (CommandReceipt, error) {
	if !authz.Can(p.Role, authz.MoneyAccountsManage) {
		return CommandReceipt{}, authz.ErrForbidden
	}
	if input.OpeningBalance.AmountCents != 0 && !authz.Can(p.Role, authz.FinancialOperationsManage) {
		return CommandReceipt{}, authz.ErrForbidden
	}
	if input.RequestID == uuid.Nil {
		return CommandReceipt{}, AccountFields{"request_id": "invalid_value"}
	}
	date, err := parseLocalDate(input.OpeningDate, time.UTC)
	if err != nil {
		return CommandReceipt{}, s.rejectConsumedRequestID(ctx, p, input.RequestID, AccountFields{"opening_date": "invalid_value"})
	}
	fingerprint, err := operation.Fingerprint(normalizedCreateFingerprint{strings.TrimSpace(input.Name), AccountType(input.Type),
		Currency(input.Currency), input.OpeningBalance, date.Format("2006-01-02")})
	if err != nil {
		return CommandReceipt{}, err
	}
	var normalized NewAccountInput
	var fields AccountFields
	var receipt CommandReceipt
	err = s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := lockCashBook(ctx, tx, p.TenantID, true); err != nil {
			return err
		}
		operations := operation.Operations{}
		prior, err := operations.FindCommandInTx(ctx, tx, p.TenantID, input.RequestID)
		if err == nil {
			if prior.ActorID != p.UserID || prior.Kind != "money_account.create" || prior.FingerprintVersion != fingerprint.Version || !equalBytes(prior.Fingerprint, fingerprint.Sum[:]) {
				return ErrCommandConflict
			}
			if err := json.Unmarshal(prior.Receipt, &receipt); err != nil {
				return fmt.Errorf("cash: decode command receipt: %w", err)
			}
			return nil
		}
		if mapped := db.MapError(err); !errors.Is(mapped, db.ErrNotFound) {
			return fmt.Errorf("cash: find previous command: %w", mapped)
		}
		location, err := s.locations.LocationInTx(ctx, tx, p.TenantID)
		if err != nil {
			return fmt.Errorf("cash: account timezone: %w", err)
		}
		date, err = parseLocalDate(input.OpeningDate, location)
		if err != nil {
			return AccountFields{"opening_date": "invalid_value"}
		}
		normalized, fields = NormalizeNewAccount(NewAccountInput{Name: input.Name, Type: AccountType(input.Type),
			Currency: Currency(input.Currency), OpeningBalance: input.OpeningBalance, OpeningDate: date}, s.clock.Now().In(location))
		if len(fields) != 0 {
			return fields
		}
		dateValue := pgtype.Date{Time: normalized.OpeningDate, Valid: true}
		actor := uuid.NullUUID{UUID: p.UserID, Valid: true}
		accounts := store.New(tx)
		account, err := accounts.CreateMoneyAccount(ctx, store.CreateMoneyAccountParams{TenantID: p.TenantID,
			Name: normalized.Name, Type: string(normalized.Type), Currency: string(normalized.Currency), OpeningDate: dateValue, CreatedBy: actor})
		if err != nil {
			mapped := db.MapError(err)
			var constraint *db.ConstraintError
			if errors.As(mapped, &constraint) && constraint.Constraint == "money_accounts_active_name_key" {
				return ErrAccountNameTaken
			}
			return fmt.Errorf("cash: create account: %w", mapped)
		}
		receipt = CommandReceipt{RequestID: input.RequestID, AccountID: &account.ID,
			AccountRevisions: []CommandRevision{{AccountID: account.ID, Revision: account.Revision, ActivityRevision: account.ActivityRevision}},
			Warnings:         []string{}}
		var operationID uuid.UUID
		if normalized.OpeningBalance.AmountCents != 0 {
			opRow, err := operations.CreateInTx(ctx, tx, p.TenantID, operation.OwnerCash, operation.KindOpening, normalized.OpeningDate, p.UserID)
			if err != nil {
				return fmt.Errorf("cash: create opening operation: %w", db.MapError(err))
			}
			operationID = opRow.ID()
			receipt.OperationID = &operationID
			if _, err := accounts.InsertCashOpening(ctx, store.InsertCashOpeningParams{TenantID: p.TenantID,
				OperationID: operationID, AccountID: account.ID, SignedBalanceCents: normalized.OpeningBalance.AmountCents,
				Currency: string(normalized.Currency), EffectiveOn: dateValue}); err != nil {
				return fmt.Errorf("cash: record opening: %w", db.MapError(err))
			}
			amount := normalized.OpeningBalance.AmountCents
			direction := string(DirectionIn)
			if amount < 0 {
				amount = -amount
				direction = string(DirectionOut)
			}
			if _, err := accounts.InsertCashOpeningMovement(ctx, store.InsertCashOpeningMovementParams{TenantID: p.TenantID,
				OperationID: operationID, AccountID: account.ID, Direction: direction, AmountCents: amount,
				AmountCurrency: string(normalized.Currency), EffectiveOn: dateValue}); err != nil {
				return fmt.Errorf("cash: record opening movement: %w", db.MapError(err))
			}
			updated, err := accounts.IncrementAccountActivity(ctx, store.IncrementAccountActivityParams{TenantID: p.TenantID, ID: account.ID})
			if err != nil {
				return fmt.Errorf("cash: revise opening account: %w", db.MapError(err))
			}
			receipt.AccountRevisions[0].ActivityRevision = updated.ActivityRevision
		}
		if err := s.validateCurrencyTotalInTx(ctx, tx, p.TenantID, normalized.Currency); err != nil {
			if errors.Is(err, ErrAmountOutOfRange) {
				return AccountFields{"opening_balance": "out_of_range"}
			}
			return fmt.Errorf("cash: validate currency total: %w", err)
		}
		meta.TenantID, meta.ActorUserID, meta.Action, meta.TargetType, meta.TargetID = p.TenantID, &p.UserID, "account.created", "money_account", &account.ID
		meta.Data = map[string]any{"type": string(normalized.Type), "currency": string(normalized.Currency)}
		if err := s.audit.Record(ctx, tx, meta); err != nil {
			return fmt.Errorf("cash: audit account creation: %w", err)
		}
		if normalized.OpeningBalance.AmountCents != 0 {
			if normalized.OpeningBalance.AmountCents < 0 {
				receipt.Warnings = append(receipt.Warnings, "negative_balance")
			}
			meta.Action, meta.TargetType, meta.TargetID = "cash.opening_created", "operation", &operationID
			meta.Data = map[string]any{"account_id": account.ID, "kind": "opening", "currency": string(normalized.Currency)}
			if err := s.audit.Record(ctx, tx, meta); err != nil {
				return fmt.Errorf("cash: audit opening creation: %w", err)
			}
		}
		encoded, err := json.Marshal(receipt)
		if err != nil {
			return fmt.Errorf("cash: encode account receipt: %w", err)
		}
		err = operations.RecordCommandInTx(ctx, tx, p.TenantID, operation.Command{RequestID: input.RequestID,
			ActorID: p.UserID, Kind: "money_account.create", TargetType: "money_account", TargetID: account.ID,
			OperationID: nullOperationID(receipt.OperationID), FingerprintVersion: fingerprint.Version, Fingerprint: fingerprint.Sum[:], Receipt: encoded})
		if err != nil {
			return fmt.Errorf("cash: record account command: %w", db.MapError(err))
		}
		return nil
	})
	if err != nil {
		reconciled, found, reconcileErr := s.reconcileCommand(context.WithoutCancel(ctx), p.TenantID, p.UserID,
			input.RequestID, uuid.Nil, "money_account.create", fingerprint)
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

func (s *Service) validateCurrencyTotalInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, currency Currency) error {
	accounts, err := listAccountsInTx(ctx, tx, tenantID, true)
	if err != nil {
		return err
	}
	ids := make([]uuid.UUID, 0, len(accounts))
	for _, account := range accounts {
		if account.Currency == currency {
			ids = append(ids, account.ID)
		}
	}
	balances, err := s.balanceReader.BalancesInTx(ctx, tx, tenantID, BalanceQuery{AccountIDs: ids})
	if err != nil {
		return err
	}
	amounts := make([]int64, 0, len(ids))
	for _, accountID := range ids {
		amounts = append(amounts, balances.Accounts[accountID].Current.AmountCents)
	}
	_, err = SumSignedAmounts(amounts)
	if err != nil {
		return err
	}
	return nil
}

func parseLocalDate(value string, _ *time.Location) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.UTC), nil
}

type normalizedCreateFingerprint struct {
	Name           string
	Type           AccountType
	Currency       Currency
	OpeningBalance Money
	OpeningDate    string
}

func nullOperationID(id *uuid.UUID) uuid.NullUUID {
	if id == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *id, Valid: true}
}

func equalBytes(left, right []byte) bool {
	if len(left) != len(right) {
		return false
	}
	var difference byte
	for i := range left {
		difference |= left[i] ^ right[i]
	}
	return difference == 0
}
