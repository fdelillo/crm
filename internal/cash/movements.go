package cash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/cash/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

var ErrMovementInvalidState = errors.New("cash: movement reference is unavailable")

type DirectMovementCommand struct {
	RequestID   uuid.UUID         `json:"request_id"`
	EffectiveOn string            `json:"effective_on"`
	AccountID   uuid.UUID         `json:"account_id"`
	Amount      Money             `json:"amount"`
	CategoryID  uuid.UUID         `json:"category_id"`
	Description string            `json:"description"`
	PartyID     *uuid.UUID        `json:"party_id"`
	Allocations []AllocationInput `json:"allocations,omitempty"`
}

// CreateIncome and CreateExpense publish one direct operation and its complete effects atomically.
func (s *Service) CreateIncome(ctx context.Context, p authz.Principal, input DirectMovementCommand, meta audit.Entry) (CommandReceipt, error) {
	return s.createDirect(ctx, p, input, true, meta)
}

func (s *Service) CreateExpense(ctx context.Context, p authz.Principal, input DirectMovementCommand, meta audit.Entry) (CommandReceipt, error) {
	return s.createDirect(ctx, p, input, false, meta)
}

func (s *Service) createDirect(ctx context.Context, p authz.Principal, input DirectMovementCommand, income bool, meta audit.Entry) (CommandReceipt, error) {
	if !authz.Can(p.Role, authz.MoneyAccountsManage) || !authz.Can(p.Role, authz.FinancialOperationsManage) {
		return CommandReceipt{}, authz.ErrForbidden
	}
	kind, classification, direction, commandKind := operation.KindDirectExpense, "direct_expense", DirectionOut, "cash.expense.create"
	if income {
		kind, classification, direction, commandKind = operation.KindDirectIncome, "direct_income", DirectionIn, "cash.income.create"
	}
	if utf8.RuneCountInString(input.Description) > 2000 || strings.ContainsRune(input.Description, 0) {
		return CommandReceipt{}, AccountFields{"description": "invalid_value"}
	}
	input.Description = strings.TrimSpace(input.Description)
	fingerprint, err := operation.Fingerprint(struct {
		EffectiveOn string            `json:"effective_on"`
		AccountID   uuid.UUID         `json:"account_id"`
		Amount      Money             `json:"amount"`
		CategoryID  uuid.UUID         `json:"category_id"`
		Description string            `json:"description"`
		PartyID     *uuid.UUID        `json:"party_id"`
		Allocations []AllocationInput `json:"allocations"`
	}{input.EffectiveOn, input.AccountID, input.Amount, input.CategoryID, input.Description, input.PartyID, input.Allocations})
	if err != nil {
		return CommandReceipt{}, err
	}
	if input.RequestID != uuid.Nil {
		var replay CommandReceipt
		lookupErr := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
			prior, lookupErr := (operation.Operations{}).FindCommandInTx(ctx, tx, p.TenantID, input.RequestID)
			if errors.Is(db.MapError(lookupErr), db.ErrNotFound) {
				return nil
			}
			if lookupErr != nil {
				return fmt.Errorf("cash: find direct replay: %w", db.MapError(lookupErr))
			}
			if prior.ActorID != p.UserID || prior.Kind != commandKind || prior.FingerprintVersion != fingerprint.Version || !equalBytes(prior.Fingerprint, fingerprint.Sum[:]) {
				return ErrCommandConflict
			}
			if err := json.Unmarshal(prior.Receipt, &replay); err != nil {
				return fmt.Errorf("cash: decode direct receipt: %w", err)
			}
			return nil
		})
		if lookupErr != nil {
			return CommandReceipt{}, lookupErr
		}
		if replay.OperationID != nil {
			return replay, nil
		}
	}
	fields := AccountFields{}
	if input.RequestID == uuid.Nil {
		fields["request_id"] = "invalid_value"
	}
	if input.AccountID == uuid.Nil {
		fields["account_id"] = "invalid_value"
	}
	if input.CategoryID == uuid.Nil {
		fields["category_id"] = "invalid_value"
	}
	if input.Amount.AmountCents < 1 || input.Amount.AmountCents > MaxSafeAmount || !validCurrency(input.Amount.Currency) {
		fields["amount"] = "invalid_value"
	}
	if input.Description == "" {
		fields["description"] = "invalid_value"
	}
	if len(fields) != 0 {
		return CommandReceipt{}, fields
	}
	if income && len(input.Allocations) != 0 {
		return CommandReceipt{}, AccountFields{"allocations": "invalid_value"}
	}
	if !income {
		if _, err := MaterializeAllocations(input.Amount.AmountCents, Currency(input.Amount.Currency), input.Allocations); err != nil {
			return CommandReceipt{}, AccountFields{"allocations": "invalid_value"}
		}
	}
	var receipt CommandReceipt
	err = s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		recoverReplay := func() (bool, error) {
			prior, lookupErr := (operation.Operations{}).FindCommandInTx(ctx, tx, p.TenantID, input.RequestID)
			if lookupErr != nil {
				mapped := db.MapError(lookupErr)
				if errors.Is(mapped, db.ErrNotFound) {
					return false, nil
				}
				return false, fmt.Errorf("cash: find direct replay: %w", mapped)
			}
			if prior.ActorID != p.UserID || prior.Kind != commandKind || prior.FingerprintVersion != fingerprint.Version || !equalBytes(prior.Fingerprint, fingerprint.Sum[:]) {
				return false, ErrCommandConflict
			}
			if err := json.Unmarshal(prior.Receipt, &receipt); err != nil {
				return false, fmt.Errorf("cash: decode direct receipt: %w", err)
			}
			return true, nil
		}
		// Recover a committed replay before locking descriptive references: a rename/archive after
		// publication cannot make the same request unreplayable.
		if recovered, err := recoverReplay(); recovered || err != nil {
			return err
		}
		location, err := s.locations.LocationInTx(ctx, tx, p.TenantID)
		if err != nil {
			return fmt.Errorf("cash: direct movement timezone: %w", err)
		}
		date, err := parseLocalDate(input.EffectiveOn, location)
		if err != nil {
			return AccountFields{"effective_on": "invalid_value"}
		}
		today := s.clock.Now().In(location)
		dateText := date.Format("2006-01-02")
		latestText := today.AddDate(0, 0, 1).Format("2006-01-02")
		if dateText > latestText {
			return AccountFields{"effective_on": "after_tomorrow"}
		}
		materialized, err := MaterializeAllocations(input.Amount.AmountCents, Currency(input.Amount.Currency), input.Allocations)
		if err != nil {
			return AccountFields{"allocations": "invalid_value"}
		}
		categoryMap, err := s.categories.LockCategoriesInTx(ctx, tx, p.TenantID, []uuid.UUID{input.CategoryID})
		if err != nil {
			if errors.Is(db.MapError(err), db.ErrNotFound) {
				if recovered, recoverErr := recoverReplay(); recovered || recoverErr != nil {
					return recoverErr
				}
			}
			return fmt.Errorf("cash: lock category: %w", err)
		}
		category, ok := categoryMap[input.CategoryID]
		if !ok {
			if recovered, recoverErr := recoverReplay(); recovered || recoverErr != nil {
				return recoverErr
			}
			return db.ErrNotFound
		}
		if err := validateDirectCategory(category, income); err != nil {
			if recovered, recoverErr := recoverReplay(); recovered || recoverErr != nil {
				return recoverErr
			}
			return err
		}
		if input.PartyID != nil {
			party, err := s.labels.Parties.LockPartyReferenceInTx(ctx, tx, p.TenantID, *input.PartyID)
			if err != nil {
				if errors.Is(db.MapError(err), db.ErrNotFound) {
					if recovered, recoverErr := recoverReplay(); recovered || recoverErr != nil {
						return recoverErr
					}
				}
				return fmt.Errorf("cash: lock descriptive party: %w", err)
			}
			if party.Archived {
				if recovered, recoverErr := recoverReplay(); recovered || recoverErr != nil {
					return recoverErr
				}
				return ErrMovementInvalidState
			}
		}
		projectIDs := make([]uuid.UUID, 0, len(materialized))
		for _, allocation := range materialized {
			projectIDs = append(projectIDs, allocation.ProjectID)
		}
		projectRefs, err := s.labels.Projects.LockCostProjectsInTx(ctx, tx, p, projectIDs)
		if err != nil {
			if errors.Is(db.MapError(err), db.ErrNotFound) {
				if recovered, recoverErr := recoverReplay(); recovered || recoverErr != nil {
					return recoverErr
				}
			}
			return fmt.Errorf("cash: lock cost projects: %w", err)
		}
		projectByID := make(map[uuid.UUID]references.CostProject, len(projectRefs))
		for _, project := range projectRefs {
			projectByID[project.ID] = project
		}
		for _, allocation := range materialized {
			project, found := projectByID[allocation.ProjectID]
			if !found {
				if recovered, recoverErr := recoverReplay(); recovered || recoverErr != nil {
					return recoverErr
				}
				return db.ErrNotFound
			}
			if project.Archived {
				if recovered, recoverErr := recoverReplay(); recovered || recoverErr != nil {
					return recoverErr
				}
				return ErrMovementInvalidState
			}
		}
		if err := s.validateDirectCostTotalsInTx(ctx, tx, p.TenantID, materialized); err != nil {
			if errors.Is(err, ErrAmountOutOfRange) {
				return AccountFields{"allocations": "out_of_range"}
			}
			return err
		}
		if err := lockCashBook(ctx, tx, p.TenantID, true); err != nil {
			return err
		}
		prior, err := (operation.Operations{}).FindCommandInTx(ctx, tx, p.TenantID, input.RequestID)
		if err == nil {
			if prior.ActorID != p.UserID || prior.Kind != commandKind || prior.FingerprintVersion != fingerprint.Version || !equalBytes(prior.Fingerprint, fingerprint.Sum[:]) {
				return ErrCommandConflict
			}
			if err := json.Unmarshal(prior.Receipt, &receipt); err != nil {
				return fmt.Errorf("cash: decode direct receipt: %w", err)
			}
			return nil
		}
		if mapped := db.MapError(err); !errors.Is(mapped, db.ErrNotFound) {
			return fmt.Errorf("cash: find direct replay: %w", mapped)
		}
		account, err := s.reader.AccountInTx(ctx, tx, p.TenantID, input.AccountID)
		if err != nil {
			return fmt.Errorf("cash: direct account: %w", err)
		}
		if account.ArchivedAt != nil {
			return ErrMovementInvalidState
		}
		if account.Currency != Currency(input.Amount.Currency) {
			return AccountFields{"amount": "currency_mismatch"}
		}
		floor, err := s.openingFloorInTx(ctx, tx, p.TenantID, account)
		if err != nil {
			return err
		}
		if floor != nil && date.Before(*floor) {
			return AccountFields{"effective_on": "before_opening"}
		}
		draft, err := (operation.Operations{}).CreateInTx(ctx, tx, p.TenantID, operation.OwnerCash, kind, date, p.UserID)
		if err != nil {
			return fmt.Errorf("cash: create direct operation: %w", db.MapError(err))
		}
		posted, err := s.PostInTx(ctx, tx, p, Posting{Operation: draft, Owner: operation.OwnerCash, Kind: kind, EffectiveOn: date,
			Classification: classification, Movements: []PostingMovement{{AccountID: input.AccountID, Direction: direction, Amount: input.Amount,
				CategoryID: &input.CategoryID, PartyID: input.PartyID, Description: input.Description}}})
		if errors.Is(err, ErrAmountOutOfRange) {
			return AccountFields{"amount": "out_of_range"}
		}
		if err != nil {
			return err
		}
		for _, allocation := range materialized {
			points := pgtype.Int4{}
			if allocation.BasisPoints != nil {
				points = pgtype.Int4{Int32: *allocation.BasisPoints, Valid: true}
			}
			if _, err := store.New(tx).InsertCashCostAllocation(ctx, store.InsertCashCostAllocationParams{TenantID: p.TenantID,
				MovementID: posted.MovementIDs[0], OperationID: draft.ID(), ProjectID: allocation.ProjectID, AmountCents: allocation.Amount.AmountCents,
				AmountCurrency: allocation.Amount.Currency, Mode: allocation.Mode, BasisPoints: points, EffectiveOn: pgtype.Date{Time: date, Valid: true}}); err != nil {
				return fmt.Errorf("cash: insert original project cost: %w", db.MapError(err))
			}
		}
		opID, accountID := draft.ID(), input.AccountID
		warnings := []string{}
		if len(posted.Balances) == 1 && posted.Balances[0].AmountCents < 0 {
			warnings = append(warnings, "negative_balance")
		}
		receipt = CommandReceipt{RequestID: input.RequestID, OperationID: &opID, AccountID: &accountID,
			AccountRevisions: posted.AccountRevisions, Warnings: warnings}
		action := "cash.income_created"
		if !income {
			action = "cash.expense_created"
		}
		meta.TenantID, meta.ActorUserID, meta.Action, meta.TargetType, meta.TargetID = p.TenantID, &p.UserID, action, "operation", &opID
		meta.Data = map[string]any{"account_id": accountID, "currency": input.Amount.Currency, "classification": classification}
		if err := s.audit.Record(ctx, tx, meta); err != nil {
			return fmt.Errorf("cash: audit direct operation: %w", err)
		}
		encoded, err := json.Marshal(receipt)
		if err != nil {
			return err
		}
		return (operation.Operations{}).RecordCommandInTx(ctx, tx, p.TenantID, operation.Command{RequestID: input.RequestID, ActorID: p.UserID,
			Kind: commandKind, TargetType: "operation", TargetID: opID, OperationID: uuid.NullUUID{UUID: opID, Valid: true},
			FingerprintVersion: fingerprint.Version, Fingerprint: fingerprint.Sum[:], Receipt: encoded})
	})
	if err != nil {
		reconciled, found, reconcileErr := s.reconcileCommand(context.WithoutCancel(ctx), p.TenantID, p.UserID, input.RequestID, uuid.Nil, commandKind, fingerprint)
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

func validateDirectCategory(category settings.Category, income bool) error {
	if category.Archived {
		return ErrMovementInvalidState
	}
	if category.SystemKey != nil || (income && category.Type != "income") || (!income && category.Type != "expense") {
		return AccountFields{"category_id": "invalid_value"}
	}
	return nil
}

func (s *Service) validateDirectCostTotalsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, allocations []MaterializedAllocation) error {
	projectIDs := make([]uuid.UUID, 0, len(allocations))
	for _, allocation := range allocations {
		projectIDs = append(projectIDs, allocation.ProjectID)
	}
	const batchSize = 1000
	type savedCost struct {
		projectID, operationID uuid.UUID
		amount                 int64
		currency               string
	}
	byCurrency := map[string]map[uuid.UUID]int64{"ARS": {}, "USD": {}}
	for offset := 0; ; {
		rows, err := tx.Query(ctx, `SELECT project_id, operation_id, amount_cents, amount_currency
			FROM app.cash_cost_allocations WHERE tenant_id=$1 AND project_id=ANY($2::uuid[])
			ORDER BY project_id, effective_on, id LIMIT $3 OFFSET $4`, tenantID, projectIDs, batchSize, offset)
		if err != nil {
			return fmt.Errorf("cash: read active project costs: %w", db.MapError(err))
		}
		costs := make([]savedCost, 0, batchSize)
		operationIDs := make([]uuid.UUID, 0, batchSize)
		for rows.Next() {
			var cost savedCost
			if err := rows.Scan(&cost.projectID, &cost.operationID, &cost.amount, &cost.currency); err != nil {
				rows.Close()
				return fmt.Errorf("cash: scan active project cost: %w", db.MapError(err))
			}
			costs = append(costs, cost)
			operationIDs = append(operationIDs, cost.operationID)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return fmt.Errorf("cash: iterate active project costs: %w", db.MapError(err))
		}
		rows.Close()
		validity, err := (operation.Operations{}).ValidityInTx(ctx, tx, tenantID, operationIDs)
		if err != nil {
			return fmt.Errorf("cash: read active project cost validity: %w", err)
		}
		voided := make(map[uuid.UUID]bool, len(validity))
		for _, item := range validity {
			voided[item.OperationID] = item.Voided
		}
		for _, cost := range costs {
			if voided[cost.operationID] {
				continue
			}
			if cost.amount < 1 || cost.amount > MaxSafeAmount || (cost.currency != "ARS" && cost.currency != "USD") {
				return ErrCostIntegrity
			}
			current := byCurrency[cost.currency][cost.projectID]
			if cost.amount > MaxSafeAmount-current {
				return ErrCostIntegrity
			}
			byCurrency[cost.currency][cost.projectID] = current + cost.amount
		}
		if len(costs) < batchSize {
			break
		}
		offset += len(costs)
	}
	for _, allocation := range allocations {
		current := byCurrency[allocation.Amount.Currency][allocation.ProjectID]
		if allocation.Amount.AmountCents > MaxSafeAmount-current {
			return ErrAmountOutOfRange
		}
	}
	return nil
}

type directCostRows interface {
	Next() bool
	Scan(...any) error
	Err() error
	Close()
}

func (s *Service) openingFloorInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, account AccountSnapshot) (*time.Time, error) {
	floor := account.OpeningDate
	openings, err := store.New(tx).ListCashOpeningsForAccounts(ctx, store.ListCashOpeningsForAccountsParams{TenantID: tenantID, AccountIds: []uuid.UUID{account.ID}})
	if err != nil {
		return nil, db.MapError(err)
	}
	ids := make([]uuid.UUID, 0, len(openings))
	for _, opening := range openings {
		ids = append(ids, opening.OperationID)
	}
	validity, err := (operation.Operations{}).ValidityInTx(ctx, tx, tenantID, ids)
	if err != nil {
		return nil, err
	}
	active := make(map[uuid.UUID]bool, len(validity))
	for _, item := range validity {
		active[item.OperationID] = !item.Voided
	}
	activeCount := 0
	for _, opening := range openings {
		if active[opening.OperationID] {
			activeCount++
			date := opening.EffectiveOn.Time
			floor = &date
		}
	}
	if activeCount > 1 {
		return nil, ErrOpeningIntegrity
	}
	return floor, nil
}
