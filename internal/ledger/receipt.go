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
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrReceiptConflict           = errors.New("ledger: customer receipt request conflicts with an earlier command")
	ErrProjectReceiptUnavailable = errors.New("ledger: project receipt is unavailable in the a-account slice")
)

type ReceiptPart struct {
	Medium                   string    `json:"medium"`
	AccountID                uuid.UUID `json:"account_id"`
	CashAmountCents          int64     `json:"cash_amount_cents"`
	CashCurrency             string    `json:"cash_currency"`
	SettlementAmountCents    int64     `json:"settlement_amount_cents"`
	SettlementCurrency       string    `json:"settlement_currency"`
	SettlementAmountProvided bool      `json:"settlement_amount_provided"`
}

type CustomerReceiptCommand struct {
	RequestID     uuid.UUID
	PartyID       uuid.UUID
	ProjectID     *uuid.UUID
	TotalCents    int64
	Currency      string
	EffectiveOn   string
	Description   string
	ConfirmCredit bool
	Settlements   []ReceiptPart
}

type ReceiptSettlement struct {
	ID      uuid.UUID      `json:"id"`
	Medium  string         `json:"medium"`
	Account ReceiptAccount `json:"account"`
	Cash    SignedMoney    `json:"cash_amount"`
	Settled SignedMoney    `json:"settlement_amount"`
}

type ReceiptAccount struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	Currency string    `json:"currency"`
}
type ReceiptAuthor struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}
type ReceiptVoid struct {
	ID        uuid.UUID     `json:"id"`
	Reason    string        `json:"reason"`
	Author    ReceiptAuthor `json:"author"`
	CreatedAt time.Time     `json:"created_at"`
}

type CustomerReceipt struct {
	ID          uuid.UUID           `json:"id"`
	OperationID uuid.UUID           `json:"operation_id"`
	PartyID     uuid.UUID           `json:"customer_id"`
	ProjectID   *uuid.UUID          `json:"project_id"`
	Total       SignedMoney         `json:"amount"`
	EffectiveOn string              `json:"effective_on"`
	Description string              `json:"description"`
	Settlements []ReceiptSettlement `json:"settlements"`
	Author      ReceiptAuthor       `json:"author"`
	CreatedAt   time.Time           `json:"created_at"`
	Void        *ReceiptVoid        `json:"void"`
}

func (s *Service) CreateCustomerReceipt(ctx context.Context, p authz.Principal, input CustomerReceiptCommand, meta audit.Entry) (CommandReceipt, error) {
	if !authz.Can(p.Role, authz.CustomerReceiptsCreate) {
		return CommandReceipt{}, authz.ErrForbidden
	}
	if input.RequestID == uuid.Nil {
		return CommandReceipt{}, ErrInvalidCommand
	}
	fingerprint, err := operation.Fingerprint(struct {
		PartyID                     uuid.UUID
		ProjectID                   *uuid.UUID
		Total                       int64
		Currency, Date, Description string
		Confirm                     bool
		Settlements                 []ReceiptPart
	}{
		input.PartyID, input.ProjectID, input.TotalCents, input.Currency, input.EffectiveOn, input.Description, input.ConfirmCredit, input.Settlements})
	if err != nil {
		return CommandReceipt{}, err
	}
	var receipt CommandReceipt
	err = s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		ops := operation.Operations{}
		readPrior := func() (bool, error) {
			prior, err := ops.FindCommandInTx(ctx, tx, p.TenantID, input.RequestID)
			if err == nil {
				if prior.ActorID != p.UserID || prior.Kind != "customer.receipt.create" || prior.TargetType != "customer_receipt" || prior.FingerprintVersion != fingerprint.Version || subtle.ConstantTimeCompare(prior.Fingerprint, fingerprint.Sum[:]) != 1 {
					return true, ErrReceiptConflict
				}
				return true, json.Unmarshal(prior.Receipt, &receipt)
			}
			if mapped := db.MapError(err); !errors.Is(mapped, db.ErrNotFound) {
				return false, mapped
			}
			return false, nil
		}
		if found, err := readPrior(); found || err != nil {
			return err
		}
		if s.cash == nil {
			return db.ErrUnavailable
		}
		if input.PartyID == uuid.Nil {
			return ErrInvalidCommand
		}
		ref, err := s.roles.LockRoleReferenceInTx(ctx, tx, p.TenantID, input.PartyID, party.RoleCustomer)
		if err != nil {
			return err
		}
		if found, err := readPrior(); found || err != nil {
			return err
		}
		if !ref.RoleActive || ref.Archived {
			return ErrRoleUnavailable
		}
		if input.ProjectID != nil {
			return ErrProjectReceiptUnavailable
		}
		location, err := s.locations.LocationInTx(ctx, tx, p.TenantID)
		if err != nil {
			return err
		}
		date, err := time.Parse("2006-01-02", input.EffectiveOn)
		if err != nil {
			return party.FieldErrors{"effective_on": "invalid_value"}
		}
		latest := s.clock.Now().In(location).AddDate(0, 0, 1).Format("2006-01-02")
		fields := validateReceipt(input, date, latest)
		if len(fields) != 0 {
			return fields
		}
		q := store.New(tx)
		ledgerID, err := customerLedgerID(ctx, q, p.TenantID, input.PartyID, input.Currency)
		if err != nil {
			return err
		}
		balance, err := customerLedgerBalanceInTx(ctx, tx, p.TenantID, ledgerID, input.Currency)
		if err != nil {
			return err
		}
		if !receiptBalanceWithinRange(balance, input.TotalCents) {
			return party.FieldErrors{"total.amount_cents": "invalid_value"}
		}
		if input.TotalCents > balance && !input.ConfirmCredit {
			return ErrReceiptCreditConfirmation
		}
		category, err := s.cash.SystemCategoryInTx(ctx, tx, p.TenantID, settings.SystemKey("customer_receipts"))
		if err != nil {
			return err
		}
		draft, err := ops.CreateInTx(ctx, tx, p.TenantID, operation.OwnerLedger, operation.KindCustomerReceipt, date, p.UserID)
		if err != nil {
			return err
		}
		row, err := q.InsertCustomerReceipt(ctx, store.InsertCustomerReceiptParams{TenantID: p.TenantID, OperationID: draft.ID(), LedgerID: ledgerID, TotalCents: input.TotalCents, Currency: input.Currency, Description: strings.TrimSpace(input.Description), CreditConfirmed: input.ConfirmCredit})
		if err != nil {
			return db.MapError(err)
		}
		if _, err := q.InsertEntry(ctx, store.InsertEntryParams{TenantID: p.TenantID, LedgerID: ledgerID, OperationID: draft.ID(), LineNumber: 1, Kind: string(operation.KindCustomerReceipt), SourceID: row.ID, SignedAmountCents: -input.TotalCents, Currency: input.Currency, EffectiveOn: pgtype.Date{Time: date, Valid: true}, Description: strings.TrimSpace(input.Description)}); err != nil {
			return db.MapError(err)
		}
		if err := validateLedgerPrefixesInTx(ctx, tx, p.TenantID, ledgerID); err != nil {
			if errors.Is(err, ErrInvalidLedger) {
				return party.FieldErrors{"total.amount_cents": "invalid_value"}
			}
			return fmt.Errorf("ledger: validate customer receipt prefixes: %w", err)
		}
		movements := make([]cash.PostingMovement, len(input.Settlements))
		for i, part := range input.Settlements {
			movements[i] = cash.PostingMovement{AccountID: part.AccountID, Direction: cash.DirectionIn, Amount: cash.Money{AmountCents: part.CashAmountCents, Currency: part.CashCurrency}, CategoryID: &category.ID, PartyID: &input.PartyID, Description: strings.TrimSpace(input.Description)}
		}
		posted, err := s.cash.PostInTx(ctx, tx, p, cash.Posting{Operation: draft, Owner: operation.OwnerLedger, Kind: operation.KindCustomerReceipt, EffectiveOn: date, Classification: "customer_receipt", Movements: movements})
		if err != nil {
			if errors.Is(err, cash.ErrAmountOutOfRange) || errors.Is(err, cash.ErrInvalidPosting) {
				return party.FieldErrors{"settlements": "invalid_value"}
			}
			var cashFields cash.AccountFields
			if errors.As(err, &cashFields) {
				return party.FieldErrors{"effective_on": "invalid_value"}
			}
			return err
		}
		for i, part := range input.Settlements {
			if _, err := q.InsertSettlementPart(ctx, store.InsertSettlementPartParams{TenantID: p.TenantID, OperationID: draft.ID(), Position: int16(i + 1), AccountID: part.AccountID, CashMovementID: posted.MovementIDs[i], CashAmountCents: part.CashAmountCents, CashCurrency: part.CashCurrency, SettlementAmountCents: part.SettlementAmountCents, SettlementCurrency: part.SettlementCurrency}); err != nil {
				return db.MapError(err)
			}
		}
		warnings := []string{}
		if input.TotalCents > balance {
			warnings = append(warnings, "customer_credit")
		}
		receipt = CommandReceipt{RequestID: input.RequestID, OperationID: draft.ID(), ResourceID: row.ID, RelatedResourceIDs: []uuid.UUID{}, Warnings: warnings}
		encoded, err := json.Marshal(receipt)
		if err != nil {
			return err
		}
		if err := ops.RecordCommandInTx(ctx, tx, p.TenantID, operation.Command{RequestID: input.RequestID, ActorID: p.UserID, Kind: "customer.receipt.create", TargetType: "customer_receipt", TargetID: row.ID, OperationID: uuid.NullUUID{UUID: draft.ID(), Valid: true}, FingerprintVersion: fingerprint.Version, Fingerprint: fingerprint.Sum[:], Receipt: encoded}); err != nil {
			return db.MapError(err)
		}
		meta.TenantID, meta.ActorUserID, meta.Action, meta.TargetType, meta.TargetID = p.TenantID, &p.UserID, "customer_receipt.created", "customer_receipt", &row.ID
		meta.Data = map[string]any{"party_id": input.PartyID, "operation_id": draft.ID(), "currency": input.Currency}
		return s.audit.Record(ctx, tx, meta)
	})
	if err != nil {
		mapped := db.MapError(err)
		if errors.Is(mapped, db.ErrUnavailable) || isRequestIDCollision(mapped) {
			reconciled, found, reconcileErr := s.reconcileCustomerReceiptCommand(context.WithoutCancel(ctx), p, input, fingerprint)
			if reconcileErr != nil {
				return CommandReceipt{}, reconcileErr
			}
			if found {
				return reconciled, nil
			}
		}
		return CommandReceipt{}, err
	}
	return receipt, nil
}

func customerLedgerBalanceInTx(ctx context.Context, tx db.Tx, tenantID, ledgerID uuid.UUID, currency string) (int64, error) {
	rows, err := store.New(tx).ListLedgerBalanceEntries(ctx, store.ListLedgerBalanceEntriesParams{TenantID: tenantID, LedgerID: ledgerID, Currency: currency})
	if err != nil {
		return 0, fmt.Errorf("ledger: read balance entries: %w", db.MapError(err))
	}
	operationIDs := make([]uuid.UUID, len(rows))
	entries := make([]Entry, len(rows))
	for i, row := range rows {
		operationIDs[i] = row.OperationID
		entries[i] = Entry{Currency: currency, SignedCents: row.SignedAmountCents}
	}
	validity, err := (operation.Operations{}).ValidityInTx(ctx, tx, tenantID, operationIDs)
	if err != nil {
		return 0, fmt.Errorf("ledger: read balance operation validity: %w", db.MapError(err))
	}
	voided := make(map[uuid.UUID]bool, len(validity))
	for _, item := range validity {
		voided[item.OperationID] = item.Voided
	}
	for i := range entries {
		entries[i].Voided = voided[operationIDs[i]]
	}
	balances, err := BalancesByCurrency(entries)
	if err != nil {
		return 0, fmt.Errorf("ledger: balance prefix is invalid: %w", err)
	}
	for _, balance := range balances {
		if balance.Currency == currency {
			return balance.AmountCents, nil
		}
	}
	return 0, nil
}

// customerLedgerID returns the customer's ledger in one currency, creating it on first use.
// The caller holds the party role lock, which serializes the creation.
func customerLedgerID(ctx context.Context, q *store.Queries, tenantID, partyID uuid.UUID, currency string) (uuid.UUID, error) {
	ledgers, err := q.ListLedgersForParty(ctx, store.ListLedgersForPartyParams{TenantID: tenantID, PartyID: partyID, Role: string(party.RoleCustomer)})
	if err != nil {
		return uuid.Nil, fmt.Errorf("ledger: find party ledger: %w", db.MapError(err))
	}
	for _, row := range ledgers {
		if row.Currency == currency {
			return row.ID, nil
		}
	}
	row, err := q.EnsureLedger(ctx, store.EnsureLedgerParams{TenantID: tenantID, PartyID: partyID, Role: string(party.RoleCustomer), Currency: currency})
	if err != nil {
		return uuid.Nil, fmt.Errorf("ledger: create party ledger: %w", db.MapError(err))
	}
	return row.ID, nil
}

func (s *Service) reconcileCustomerReceiptCommand(ctx context.Context, p authz.Principal, input CustomerReceiptCommand, fingerprint operation.CommandFingerprint) (CommandReceipt, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var receipt CommandReceipt
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if _, err := s.roles.LockRoleReferenceInTx(ctx, tx, p.TenantID, input.PartyID, party.RoleCustomer); err != nil {
			return err
		}
		command, err := (operation.Operations{}).FindCommandInTx(ctx, tx, p.TenantID, input.RequestID)
		if errors.Is(db.MapError(err), db.ErrNotFound) {
			return nil
		}
		if err != nil {
			return db.MapError(err)
		}
		if command.ActorID != p.UserID || command.Kind != "customer.receipt.create" || command.TargetType != "customer_receipt" || command.FingerprintVersion != fingerprint.Version || subtle.ConstantTimeCompare(command.Fingerprint, fingerprint.Sum[:]) != 1 {
			return ErrReceiptConflict
		}
		if err := json.Unmarshal(command.Receipt, &receipt); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return CommandReceipt{}, false, db.MapError(err)
	}
	return receipt, receipt.RequestID != uuid.Nil, nil
}

var ErrReceiptCreditConfirmation = errors.New("ledger: customer credit confirmation required")

func receiptBalanceWithinRange(balance, total int64) bool {
	return balance >= -MaxSafeAmountCents && balance <= MaxSafeAmountCents && total >= 1 && total <= MaxSafeAmountCents && total <= balance+MaxSafeAmountCents
}

func validateReceipt(input CustomerReceiptCommand, date time.Time, today string) party.FieldErrors {
	f := party.FieldErrors{}
	if input.TotalCents < 1 || input.TotalCents > MaxSafeAmountCents {
		f["total.amount_cents"] = "invalid_value"
	}
	if !validCurrency(input.Currency) {
		f["total.currency"] = "invalid_value"
	}
	if date.Format("2006-01-02") != input.EffectiveOn || input.EffectiveOn > today {
		f["effective_on"] = "invalid_value"
	}
	if !utf8.ValidString(input.Description) || strings.ContainsRune(input.Description, '\x00') || utf8.RuneCountInString(input.Description) > 2000 || strings.TrimSpace(input.Description) == "" {
		f["description"] = "invalid_value"
	}
	if len(input.Settlements) < 1 || len(input.Settlements) > 20 {
		f["settlements"] = "invalid_value"
	}
	seen := map[uuid.UUID]bool{}
	var total int64
	for i, part := range input.Settlements {
		prefix := fmt.Sprintf("settlements.%d", i)
		if part.Medium != "money_account" {
			f[prefix+".medium"] = "invalid_value"
		}
		if part.AccountID == uuid.Nil || seen[part.AccountID] {
			f[prefix+".account_id"] = "invalid_value"
		}
		seen[part.AccountID] = true
		if part.CashAmountCents < 1 || part.CashAmountCents > MaxSafeAmountCents || !validCurrency(part.CashCurrency) {
			f[prefix+".cash"] = "invalid_value"
		}
		if part.SettlementAmountCents < 1 || part.SettlementAmountCents > MaxSafeAmountCents || part.SettlementCurrency != input.Currency {
			f[prefix+".settlement"] = "invalid_value"
		}
		if part.CashCurrency == input.Currency {
			if part.CashAmountCents != part.SettlementAmountCents {
				f[prefix+".settlement"] = "invalid_value"
			}
		} else {
			if part.CashCurrency != "ARS" && part.CashCurrency != "USD" {
				f[prefix+".cash.currency"] = "invalid_value"
			}
			if !part.SettlementAmountProvided {
				f[prefix+".settlement"] = "invalid_value"
			}
		}
		if part.SettlementAmountCents > MaxSafeAmountCents-total {
			f["settlements"] = "invalid_value"
		} else {
			total += part.SettlementAmountCents
		}
	}
	if total != input.TotalCents {
		f["settlements"] = "invalid_value"
	}
	if len(f) == 0 {
		return nil
	}
	return f
}

func (s *Service) GetCustomerReceipt(ctx context.Context, tenantID, receiptID uuid.UUID) (CustomerReceipt, error) {
	var result CustomerReceipt
	err := s.runner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		row, err := q.GetCustomerReceipt(ctx, store.GetCustomerReceiptParams{TenantID: tenantID, ID: receiptID})
		if err != nil {
			return db.MapError(err)
		}
		parts, err := q.ListSettlementParts(ctx, store.ListSettlementPartsParams{TenantID: tenantID, OperationID: row.OperationID})
		if err != nil {
			return db.MapError(err)
		}
		operationRefs, err := (operation.Operations{}).ReferencesInTx(ctx, tx, tenantID, []uuid.UUID{row.OperationID})
		if err != nil {
			return err
		}
		opRef, ok := operationRefs[row.OperationID]
		if !ok {
			return operation.ErrIntegrity
		}
		authors, err := s.authors.AuthorsInTx(ctx, tx, tenantID, []uuid.UUID{opRef.ActorID})
		if err != nil && !errors.Is(err, db.ErrNotFound) {
			return db.MapError(err)
		}
		author, ok := authors[opRef.ActorID]
		if !ok || strings.TrimSpace(author.Name) == "" {
			return operation.ErrIntegrity
		}
		accountSnapshots, err := (cash.Reader{}).AccountsInTx(ctx, tx, tenantID, true)
		if err != nil {
			return db.MapError(err)
		}
		accounts := make(map[uuid.UUID]cash.AccountSnapshot, len(accountSnapshots))
		for _, account := range accountSnapshots {
			accounts[account.ID] = account
		}
		result = CustomerReceipt{ID: row.ID, OperationID: row.OperationID, PartyID: row.PartyID, ProjectID: nullUUIDPointer(row.ProjectID), Total: SignedMoney{AmountCents: row.TotalCents, Currency: row.Currency}, EffectiveOn: opRef.EffectiveOn.Format("2006-01-02"), Description: row.Description, Author: ReceiptAuthor{ID: opRef.ActorID, Name: author.Name}, CreatedAt: opRef.CreatedAt, Settlements: make([]ReceiptSettlement, 0, len(parts))}
		if opRef.Void != nil {
			voidAuthors, err := s.authors.AuthorsInTx(ctx, tx, tenantID, []uuid.UUID{opRef.Void.ActorID})
			if err != nil && !errors.Is(err, db.ErrNotFound) {
				return db.MapError(err)
			}
			voidAuthor, ok := voidAuthors[opRef.Void.ActorID]
			if !ok || strings.TrimSpace(voidAuthor.Name) == "" {
				return operation.ErrIntegrity
			}
			result.Void = &ReceiptVoid{ID: opRef.Void.ID, Reason: opRef.Void.Reason, Author: ReceiptAuthor{ID: opRef.Void.ActorID, Name: voidAuthor.Name}, CreatedAt: opRef.Void.CreatedAt}
		}
		for _, part := range parts {
			account, ok := accounts[part.AccountID]
			if !ok {
				return operation.ErrIntegrity
			}
			result.Settlements = append(result.Settlements, ReceiptSettlement{ID: part.ID, Medium: part.Medium, Account: ReceiptAccount{ID: account.ID, Name: account.Name, Type: string(account.Type), Currency: string(account.Currency)}, Cash: SignedMoney{AmountCents: part.CashAmountCents, Currency: part.CashCurrency}, Settled: SignedMoney{AmountCents: part.SettlementAmountCents, Currency: part.SettlementCurrency}})
		}
		return nil
	})
	return result, err
}

func nullUUIDPointer(value uuid.NullUUID) *uuid.UUID {
	if !value.Valid {
		return nil
	}
	id := value.UUID
	return &id
}
