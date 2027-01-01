package cash

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/cash/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

var ErrInvalidPosting = errors.New("cash: invalid cash posting")

type Posting struct {
	Operation      operation.OperationDraft
	Owner          operation.Owner
	Kind           operation.Kind
	EffectiveOn    time.Time
	Classification string
	Movements      []PostingMovement
}

type PostingMovement struct {
	AccountID   uuid.UUID
	Direction   Direction
	Amount      Money
	CategoryID  *uuid.UUID
	PartyID     *uuid.UUID
	ProjectID   *uuid.UUID
	Description string
}

type PostingReceipt struct {
	MovementIDs      []uuid.UUID
	AccountRevisions []CommandRevision
	Balances         []Money
}

func cashMovementCreatedAt(ctx context.Context, tx db.Tx) (time.Time, error) {
	var createdAt time.Time
	if err := tx.QueryRow(ctx, `SELECT transaction_timestamp()`).Scan(&createdAt); err != nil {
		return time.Time{}, db.MapError(err)
	}
	return createdAt, nil
}

// PostInTx publishes cash effects using the operation draft created in the same transaction.
func (s *Service) PostInTx(ctx context.Context, tx db.Tx, p authz.Principal, posting Posting) (PostingReceipt, error) {
	if tx == nil || posting.Operation.ValidateFor(tx, p.TenantID, p.UserID, posting.Owner, posting.Kind) != nil {
		return PostingReceipt{}, ErrInvalidPosting
	}
	wantOwner, wantKind, rule, ok := postingRule(posting.Classification)
	if !ok || posting.Owner != wantOwner || posting.Kind != wantKind || !postingMovementCountAllowed(posting.Classification, len(posting.Movements)) || posting.EffectiveOn.IsZero() {
		return PostingReceipt{}, ErrInvalidPosting
	}
	if err := lockCashBook(ctx, tx, p.TenantID, true); err != nil {
		return PostingReceipt{}, err
	}
	q := store.New(tx)
	categoryIDs := make([]uuid.UUID, 0, len(posting.Movements))
	seenAccounts := make(map[uuid.UUID]struct{}, len(posting.Movements))
	for _, movement := range posting.Movements {
		if movement.AccountID == uuid.Nil || (rule.direction != "" && movement.Direction != rule.direction) ||
			movement.Direction != DirectionIn && movement.Direction != DirectionOut || movement.Amount.AmountCents < 1 ||
			movement.Amount.AmountCents > MaxSafeAmount || !validCurrency(movement.Amount.Currency) ||
			((posting.Classification == "direct_income" || posting.Classification == "direct_expense") && movement.Description == "") {
			return PostingReceipt{}, ErrInvalidPosting
		}
		if _, exists := seenAccounts[movement.AccountID]; exists {
			return PostingReceipt{}, ErrInvalidPosting
		}
		seenAccounts[movement.AccountID] = struct{}{}
		if movement.CategoryID == nil && rule.category != "none" || movement.CategoryID != nil && rule.category == "none" {
			return PostingReceipt{}, ErrInvalidPosting
		}
		if movement.CategoryID != nil {
			categoryIDs = append(categoryIDs, *movement.CategoryID)
		}
	}
	if posting.Classification == "internal_transfer" && posting.Movements[0].Direction == posting.Movements[1].Direction {
		return PostingReceipt{}, ErrInvalidPosting
	}
	createdAt, err := cashMovementCreatedAt(ctx, tx)
	if err != nil {
		return PostingReceipt{}, fmt.Errorf("cash: read posting timestamp: %w", err)
	}
	movementIDs := make([]uuid.UUID, len(posting.Movements))
	for i := range movementIDs {
		movementIDs[i], err = uuid.NewV7()
		if err != nil {
			return PostingReceipt{}, fmt.Errorf("cash: create posting movement id: %w", err)
		}
	}
	accounts, err := listAccountsInTx(ctx, tx, p.TenantID, true)
	if err != nil {
		return PostingReceipt{}, err
	}
	accountByID := make(map[uuid.UUID]AccountSnapshot, len(accounts))
	for _, account := range accounts {
		accountByID[account.ID] = account
	}
	for _, movement := range posting.Movements {
		account, found := accountByID[movement.AccountID]
		if !found {
			return PostingReceipt{}, db.ErrNotFound
		}
		if account.ArchivedAt != nil {
			return PostingReceipt{}, ErrMovementInvalidState
		}
		if account.Currency != Currency(movement.Amount.Currency) {
			return PostingReceipt{}, ErrInvalidPosting
		}
	}
	categories, err := s.categories.CategoriesInTx(ctx, tx, p.TenantID, categoryIDs)
	if err != nil {
		return PostingReceipt{}, fmt.Errorf("cash: posting category lookup: %w", err)
	}
	for _, movement := range posting.Movements {
		if movement.CategoryID == nil {
			continue
		}
		category, found := categories[*movement.CategoryID]
		if !found {
			return PostingReceipt{}, db.ErrNotFound
		}
		if err := validatePostingCategory(posting.Classification, category); err != nil {
			return PostingReceipt{}, err
		}
	}
	if posting.Classification == "customer_receipt" {
		for _, movement := range posting.Movements {
			floor, err := s.openingFloorInTx(ctx, tx, p.TenantID, accountByID[movement.AccountID])
			if err != nil {
				return PostingReceipt{}, err
			}
			if floor != nil && posting.EffectiveOn.Before(*floor) {
				return PostingReceipt{}, AccountFields{"effective_on": "before_opening"}
			}
		}
	}
	existing, err := q.ListCashMovementsForOperation(ctx, store.ListCashMovementsForOperationParams{TenantID: p.TenantID, OperationID: posting.Operation.ID()})
	if err != nil {
		return PostingReceipt{}, fmt.Errorf("cash: check existing post: %w", db.MapError(err))
	}
	if len(existing) != 0 {
		if len(existing) != len(posting.Movements) {
			return PostingReceipt{}, ErrInvalidPosting
		}
		ids := make([]uuid.UUID, len(existing))
		for i, row := range existing {
			movement := posting.Movements[i]
			if row.AccountID != movement.AccountID || row.Direction != string(movement.Direction) || row.AmountCents != movement.Amount.AmountCents ||
				row.AmountCurrency != movement.Amount.Currency || row.Classification != posting.Classification ||
				!sameOptionalUUID(row.CategoryID, movement.CategoryID) || !sameOptionalUUID(row.PartyID, movement.PartyID) ||
				!sameOptionalUUID(row.ProjectID, movement.ProjectID) || row.Description.String != movement.Description {
				return PostingReceipt{}, ErrInvalidPosting
			}
			ids[i] = row.ID
		}
		return PostingReceipt{MovementIDs: ids}, nil
	}
	if err := s.validatePostedBalances(ctx, tx, p.TenantID, posting.Operation.ID(), posting.Movements, posting.EffectiveOn, movementIDs, createdAt); err != nil {
		return PostingReceipt{}, err
	}
	ids := make([]uuid.UUID, 0, len(posting.Movements))
	revisions := make([]CommandRevision, 0, len(posting.Movements))
	for i, movement := range posting.Movements {
		row, err := q.InsertCashMovement(ctx, store.InsertCashMovementParams{
			ID: movementIDs[i], TenantID: p.TenantID, OperationID: posting.Operation.ID(), AccountID: movement.AccountID,
			LineNumber: int32(i + 1), Direction: string(movement.Direction), AmountCents: movement.Amount.AmountCents,
			AmountCurrency: movement.Amount.Currency, EffectiveOn: pgtype.Date{Time: posting.EffectiveOn, Valid: true},
			Classification: posting.Classification, CategoryID: nullableUUID(movement.CategoryID), PartyID: nullableUUID(movement.PartyID),
			ProjectID: nullableUUID(movement.ProjectID), Description: pgtype.Text{String: movement.Description, Valid: movement.Description != ""}, CreatedAt: createdAt,
		})
		if err != nil {
			return PostingReceipt{}, fmt.Errorf("cash: insert posting movement: %w", db.MapError(err))
		}
		ids = append(ids, row.ID)
		account, err := q.IncrementAccountActivity(ctx, store.IncrementAccountActivityParams{TenantID: p.TenantID, ID: movement.AccountID})
		if err != nil {
			return PostingReceipt{}, fmt.Errorf("cash: revise posted account: %w", db.MapError(err))
		}
		revisions = append(revisions, CommandRevision{AccountID: account.ID, Revision: account.Revision, ActivityRevision: account.ActivityRevision})
	}
	balances, err := s.balanceReader.BalancesInTx(ctx, tx, p.TenantID, BalanceQuery{AccountIDs: accountIDs(posting.Movements)})
	if err != nil {
		return PostingReceipt{}, fmt.Errorf("cash: read posted balances: %w", err)
	}
	current := make([]Money, 0, len(posting.Movements))
	for _, movement := range posting.Movements {
		balance, ok := balances.Accounts[movement.AccountID]
		if !ok {
			return PostingReceipt{}, ErrInvalidPosting
		}
		current = append(current, balance.Current)
	}
	return PostingReceipt{MovementIDs: ids, AccountRevisions: revisions, Balances: current}, nil
}

// SystemCategoryInTx exposes the settings port needed by a financial owner to prepare a
// cash posting. The posting itself remains responsible for validating the resolved category.
func (s *Service) SystemCategoryInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, key settings.SystemKey) (settings.Category, error) {
	return s.categories.SystemCategoryInTx(ctx, tx, tenantID, key)
}

func postingMovementCountAllowed(classification string, count int) bool {
	if classification == "customer_receipt" {
		return count >= 1 && count <= 20
	}
	_, _, rule, ok := postingRule(classification)
	return ok && count == rule.count
}

type postingRuleValue struct {
	owner     operation.Owner
	kind      operation.Kind
	direction Direction
	category  string
	count     int
}

func postingRule(classification string) (operation.Owner, operation.Kind, postingRuleValue, bool) {
	r := postingRuleValue{count: 1}
	switch classification {
	case "direct_income":
		r.owner, r.kind, r.direction, r.category = operation.OwnerCash, operation.KindDirectIncome, DirectionIn, "company_income"
	case "direct_expense":
		r.owner, r.kind, r.direction, r.category = operation.OwnerCash, operation.KindDirectExpense, DirectionOut, "company_expense"
	case "internal_transfer":
		r.owner, r.kind, r.category, r.count = operation.OwnerCash, operation.KindTransfer, "none", 2
	case "customer_receipt":
		r.owner, r.kind, r.direction, r.category, r.count = operation.OwnerLedger, operation.KindCustomerReceipt, DirectionIn, "customer_receipts", 0
	case "supplier_payment":
		r.owner, r.kind, r.direction, r.category = operation.OwnerLedger, operation.KindSupplierPayment, DirectionOut, "supplier_payments"
	case "cash_purchase":
		r.owner, r.kind, r.direction, r.category = operation.OwnerLedger, operation.KindCashPurchase, DirectionOut, "company_expense"
	case "employee_payment":
		r.owner, r.kind, r.direction, r.category = operation.OwnerLedger, operation.KindEmployeePayment, DirectionOut, "employee_payments"
	case "direct_employee_payment":
		r.owner, r.kind, r.direction, r.category = operation.OwnerLedger, operation.KindDirectEmployeePayment, DirectionOut, "employee_payments"
	case "partner_contribution":
		r.owner, r.kind, r.direction, r.category = operation.OwnerLedger, operation.KindPartnerContribution, DirectionIn, "partner_contributions"
	case "partner_withdrawal":
		r.owner, r.kind, r.direction, r.category = operation.OwnerLedger, operation.KindPartnerWithdrawal, DirectionOut, "partner_withdrawals"
	default:
		return "", "", postingRuleValue{}, false
	}
	return r.owner, r.kind, r, true
}

func validatePostingCategory(classification string, category settings.Category) error {
	switch classification {
	case "direct_income":
		if category.Type != "income" || category.SystemKey != nil {
			return ErrInvalidPosting
		}
	case "direct_expense", "cash_purchase":
		if category.Type != "expense" || category.SystemKey != nil {
			return ErrInvalidPosting
		}
	case "customer_receipt", "partner_contribution":
		key := "customer_receipts"
		if classification == "partner_contribution" {
			key = "partner_contributions"
		}
		if category.Type != "income" || category.SystemKey == nil || string(*category.SystemKey) != key {
			return ErrInvalidPosting
		}
	case "employee_payment", "direct_employee_payment", "partner_withdrawal":
		key := "employee_payments"
		if classification == "partner_withdrawal" {
			key = "partner_withdrawals"
		}
		if category.Type != "expense" || category.SystemKey == nil || string(*category.SystemKey) != key {
			return ErrInvalidPosting
		}
	case "supplier_payment":
		if category.Type != "expense" || (category.SystemKey != nil && string(*category.SystemKey) != "supplier_payments") {
			return ErrInvalidPosting
		}
	}
	return nil
}

func nullableUUID(id *uuid.UUID) uuid.NullUUID {
	if id == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *id, Valid: true}
}

func sameOptionalUUID(value uuid.NullUUID, expected *uuid.UUID) bool {
	if expected == nil {
		return !value.Valid
	}
	return value.Valid && value.UUID == *expected
}

func accountIDs(movements []PostingMovement) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(movements))
	for _, movement := range movements {
		ids = append(ids, movement.AccountID)
	}
	return ids
}

func (s *Service) validatePostedBalances(ctx context.Context, tx db.Tx, tenantID, operationID uuid.UUID, movements []PostingMovement, effectiveOn time.Time, movementIDs []uuid.UUID, createdAt time.Time) error {
	accounts, err := listAccountsInTx(ctx, tx, tenantID, true)
	if err != nil {
		return err
	}
	ids := make([]uuid.UUID, 0, len(accounts))
	for _, account := range accounts {
		ids = append(ids, account.ID)
	}
	rows, err := store.New(tx).ListCashMovementsForAccounts(ctx, store.ListCashMovementsForAccountsParams{TenantID: tenantID, AccountIds: ids})
	if err != nil {
		return fmt.Errorf("cash: read chronological posting movements: %w", db.MapError(err))
	}
	operationIDs := make([]uuid.UUID, 0, len(rows))
	movementsByAccount := make(map[uuid.UUID][]Movement, len(accounts))
	for _, row := range rows {
		operationIDs = append(operationIDs, row.OperationID)
		movementsByAccount[row.AccountID] = append(movementsByAccount[row.AccountID], Movement{
			ID: row.ID, OperationID: row.OperationID, AccountID: row.AccountID, Direction: Direction(row.Direction),
			Amount: Money{AmountCents: row.AmountCents, Currency: row.AmountCurrency}, EffectiveOn: row.EffectiveOn.Time, CreatedAt: row.CreatedAt,
		})
	}
	validityRows, err := (operation.Operations{}).ValidityInTx(ctx, tx, tenantID, operationIDs)
	if err != nil {
		return fmt.Errorf("cash: read chronological operation validity: %w", err)
	}
	voided := make(map[uuid.UUID]bool, len(validityRows)+1)
	for _, item := range validityRows {
		voided[item.OperationID] = item.Voided
	}
	voided[operationID] = false
	for i, movement := range movements {
		movementsByAccount[movement.AccountID] = append(movementsByAccount[movement.AccountID], Movement{
			ID: movementIDs[i], OperationID: operationID, AccountID: movement.AccountID, Direction: movement.Direction,
			Amount: movement.Amount, EffectiveOn: effectiveOn, CreatedAt: createdAt,
		})
	}
	byCurrency := make(map[Currency][]int64)
	for _, account := range accounts {
		balance, err := CalculateBalance(account.ID, string(account.Currency), movementsByAccount[account.ID], voided, nil)
		if err != nil {
			return err
		}
		byCurrency[account.Currency] = append(byCurrency[account.Currency], balance.Current.AmountCents)
	}
	for _, amounts := range byCurrency {
		if _, err := SumSignedAmounts(amounts); err != nil {
			return err
		}
	}
	return nil
}
