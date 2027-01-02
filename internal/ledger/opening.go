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
	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/ledger/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrOpeningConflict = errors.New("ledger: a current opening already exists")
	ErrRoleUnavailable = errors.New("ledger: party role is unavailable")
	ErrCommandConflict = errors.New("ledger: request id conflicts with an earlier command")
	ErrInvalidCommand  = errors.New("ledger: invalid opening command")
)

type OpeningCommand struct {
	RequestID       uuid.UUID  `json:"request_id"`
	PartyID         uuid.UUID  `json:"party_id"`
	Role            party.Role `json:"role"`
	BalanceCents    int64      `json:"balance_cents"`
	Currency        string     `json:"currency"`
	EffectiveOn     string     `json:"effective_on"`
	Description     string     `json:"description"`
	ConfirmResidual bool       `json:"confirm_residual"`
}

type CommandReceipt struct {
	RequestID          uuid.UUID   `json:"request_id"`
	OperationID        uuid.UUID   `json:"operation_id"`
	ResourceID         uuid.UUID   `json:"resource_id"`
	RelatedResourceIDs []uuid.UUID `json:"related_resource_ids"`
	Warnings           []string    `json:"warnings"`
}

type RoleLocker interface {
	LockRoleReferenceInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID, party.Role) (party.RoleReference, error)
}

type LocationReader interface {
	LocationInTx(context.Context, db.Tx, uuid.UUID) (*time.Location, error)
}

type AuthorReader interface {
	AuthorsInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) (map[uuid.UUID]identity.AuthorReference, error)
}

type Service struct {
	runner             db.TxRunner
	audit              audit.Recorder
	roles              RoleLocker
	locations          LocationReader
	authors            AuthorReader
	clock              clock.Clock
	cash               CashPoster
	cashVoid           CashVoidParticipant
	costProjects       CostProjectLocker
	purchaseCategories PurchaseCategoryReader
}

// CashPoster is the ledger's transaction-bound dependency on cash. The cash module remains
// the only writer of cash movements and account revisions.
type CashPoster interface {
	PostInTx(context.Context, db.Tx, authz.Principal, cash.Posting) (cash.PostingReceipt, error)
	SystemCategoryInTx(context.Context, db.Tx, uuid.UUID, settings.SystemKey) (settings.Category, error)
}

// CashVoidParticipant applies the cash-owned part of a ledger operation void in the caller's transaction.
type CashVoidParticipant interface {
	PrepareVoidInTx(context.Context, db.Tx, authz.Principal, operation.OperationReference) (*cash.CashVoidPlan, error)
	ValidateVoidInTx(context.Context, db.Tx, authz.Principal, *cash.CashVoidPlan) error
	ApplyVoidInTx(context.Context, db.Tx, authz.Principal, *cash.CashVoidPlan, *operation.VoidToken, audit.Entry) (cash.VoidApplyResult, error)
}

func (s *Service) SetCashPoster(poster CashPoster) { s.cash = poster }

func (s *Service) SetCashVoidParticipant(participant CashVoidParticipant) { s.cashVoid = participant }

func NewService(runner db.TxRunner, recorder audit.Recorder, roles RoleLocker, locations LocationReader, authors AuthorReader, c clock.Clock) *Service {
	if runner == nil || recorder == nil || roles == nil || locations == nil || authors == nil || c == nil {
		panic("ledger: invalid service dependencies")
	}
	return &Service{runner: runner, audit: recorder, roles: roles, locations: locations, authors: authors, clock: c}
}

func (s *Service) CreateOpening(ctx context.Context, p authz.Principal, input OpeningCommand, meta audit.Entry) (CommandReceipt, error) {
	if !authz.Can(p.Role, authz.PartyFinancesManage) || !authz.Can(p.Role, authz.FinancialOperationsManage) {
		return CommandReceipt{}, authz.ErrForbidden
	}
	if input.RequestID == uuid.Nil || input.PartyID == uuid.Nil || input.Role == "" {
		return CommandReceipt{}, ErrInvalidCommand
	}
	fingerprint, err := operation.Fingerprint(struct {
		PartyID         uuid.UUID
		Role            party.Role
		Balance         int64
		Currency        string
		EffectiveOn     string
		Description     string
		ConfirmResidual bool
	}{input.PartyID, input.Role, input.BalanceCents, input.Currency, input.EffectiveOn, input.Description, input.ConfirmResidual})
	if err != nil {
		return CommandReceipt{}, err
	}
	var receipt CommandReceipt
	err = s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		ref, err := s.roles.LockRoleReferenceInTx(ctx, tx, p.TenantID, input.PartyID, input.Role)
		if err != nil {
			return err
		}
		ops := operation.Operations{}
		prior, err := ops.FindCommandInTx(ctx, tx, p.TenantID, input.RequestID)
		if err == nil {
			if prior.ActorID != p.UserID || prior.Kind != "party.opening.create" || prior.TargetID != input.PartyID ||
				prior.FingerprintVersion != fingerprint.Version || subtle.ConstantTimeCompare(prior.Fingerprint, fingerprint.Sum[:]) != 1 {
				return ErrCommandConflict
			}
			return json.Unmarshal(prior.Receipt, &receipt)
		}
		if mapped := db.MapError(err); !errors.Is(mapped, db.ErrNotFound) {
			return fmt.Errorf("ledger: find prior command: %w", mapped)
		}
		if !ref.RoleActive || ref.Archived {
			return ErrRoleUnavailable
		}
		location, err := s.locations.LocationInTx(ctx, tx, p.TenantID)
		if err != nil {
			return fmt.Errorf("ledger: tenant location: %w", err)
		}
		if fields := validateOpeningInput(input, s.clock.Now().In(location)); len(fields) != 0 {
			return fields
		}
		date, _ := time.Parse("2006-01-02", input.EffectiveOn)
		q := store.New(tx)
		ledgers, err := q.ListLedgersForParty(ctx, store.ListLedgersForPartyParams{TenantID: p.TenantID, PartyID: input.PartyID, Role: string(input.Role)})
		if err != nil {
			return fmt.Errorf("ledger: find party ledger: %w", db.MapError(err))
		}
		var ledgerID uuid.UUID
		for _, row := range ledgers {
			if row.Currency == input.Currency {
				ledgerID = row.ID
				break
			}
		}
		if ledgerID == uuid.Nil {
			row, err := q.EnsureLedger(ctx, store.EnsureLedgerParams{TenantID: p.TenantID, PartyID: input.PartyID, Role: string(input.Role), Currency: input.Currency})
			if err != nil {
				return fmt.Errorf("ledger: create party ledger: %w", db.MapError(err))
			}
			ledgerID = row.ID
		}
		openings, err := q.ListOpeningsForLedger(ctx, store.ListOpeningsForLedgerParams{TenantID: p.TenantID, LedgerID: ledgerID, Currency: input.Currency})
		if err != nil {
			return fmt.Errorf("ledger: check current opening: %w", db.MapError(err))
		}
		openingIDs := make([]uuid.UUID, len(openings))
		for i := range openings {
			openingIDs[i] = openings[i].OperationID
		}
		validity, err := ops.ValidityInTx(ctx, tx, p.TenantID, openingIDs)
		if err != nil {
			return fmt.Errorf("ledger: read opening validity: %w", db.MapError(err))
		}
		for _, item := range validity {
			if !item.Voided {
				return ErrOpeningConflict
			}
		}
		if err := validateLedgerPrefixesInTx(ctx, tx, p.TenantID, ledgerID); err != nil {
			return fmt.Errorf("ledger: existing opening prefixes are invalid: %w", err)
		}
		draft, err := ops.CreateInTx(ctx, tx, p.TenantID, operation.OwnerLedger, operation.KindPartyOpening, date, p.UserID)
		if err != nil {
			return fmt.Errorf("ledger: create operation: %w", err)
		}
		opening, err := q.InsertOpening(ctx, store.InsertOpeningParams{TenantID: p.TenantID, OperationID: draft.ID(), LedgerID: ledgerID,
			SignedBalanceCents: input.BalanceCents, Currency: input.Currency, EffectiveOn: pgtype.Date{Time: date, Valid: true},
			Description: strings.TrimSpace(input.Description)})
		if err != nil {
			return fmt.Errorf("ledger: insert opening: %w", db.MapError(err))
		}
		if _, err := q.InsertEntry(ctx, store.InsertEntryParams{TenantID: p.TenantID, LedgerID: ledgerID, OperationID: draft.ID(),
			LineNumber: 1, Kind: string(operation.KindPartyOpening), SourceID: opening.ID, SignedAmountCents: input.BalanceCents,
			Currency: input.Currency, EffectiveOn: pgtype.Date{Time: date, Valid: true}, Description: strings.TrimSpace(input.Description), ProjectID: uuid.NullUUID{}}); err != nil {
			return fmt.Errorf("ledger: insert opening entry: %w", db.MapError(err))
		}
		if err := validateLedgerPrefixesInTx(ctx, tx, p.TenantID, ledgerID); err != nil {
			if errors.Is(err, ErrInvalidLedger) {
				return party.FieldErrors{"balance.amount_cents": "invalid_value"}
			}
			return fmt.Errorf("ledger: validate opening prefixes: %w", err)
		}
		receipt = CommandReceipt{RequestID: input.RequestID, OperationID: draft.ID(), ResourceID: opening.ID,
			RelatedResourceIDs: []uuid.UUID{}, Warnings: []string{}}
		encoded, err := json.Marshal(receipt)
		if err != nil {
			return fmt.Errorf("ledger: encode command receipt: %w", err)
		}
		if err := ops.RecordCommandInTx(ctx, tx, p.TenantID, operation.Command{RequestID: input.RequestID, ActorID: p.UserID,
			Kind: "party.opening.create", TargetType: "party", TargetID: input.PartyID,
			OperationID: uuid.NullUUID{UUID: draft.ID(), Valid: true}, FingerprintVersion: fingerprint.Version,
			Fingerprint: fingerprint.Sum[:], Receipt: encoded}); err != nil {
			return fmt.Errorf("ledger: record command: %w", err)
		}
		meta.TenantID, meta.ActorUserID, meta.Action, meta.TargetType, meta.TargetID = p.TenantID, &p.UserID, "party.opening_created", "party_opening", &opening.ID
		meta.Data = map[string]any{"party_id": input.PartyID, "role": string(input.Role), "currency": input.Currency, "operation_id": draft.ID()}
		if err := s.audit.Record(ctx, tx, meta); err != nil {
			return fmt.Errorf("ledger: audit opening: %w", err)
		}
		return nil
	})
	if err != nil {
		mapped := db.MapError(err)
		if errors.Is(mapped, db.ErrUnavailable) || isRequestIDCollision(mapped) {
			reconciled, found, reconcileErr := s.reconcileOpeningCommand(context.WithoutCancel(ctx), p, input, fingerprint)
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

func isRequestIDCollision(err error) bool {
	var constraint *db.ConstraintError
	return errors.As(err, &constraint) && errors.Is(constraint, db.ErrUniqueViolation) && constraint.Constraint == "operation_commands_request_key"
}

func (s *Service) reconcileOpeningCommand(ctx context.Context, p authz.Principal, input OpeningCommand, fingerprint operation.CommandFingerprint) (CommandReceipt, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var receipt CommandReceipt
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if _, err := s.roles.LockRoleReferenceInTx(ctx, tx, p.TenantID, input.PartyID, input.Role); err != nil {
			return err
		}
		command, err := (operation.Operations{}).FindCommandInTx(ctx, tx, p.TenantID, input.RequestID)
		if errors.Is(db.MapError(err), db.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("ledger: reconcile opening command: %w", db.MapError(err))
		}
		if command.ActorID != p.UserID || command.Kind != "party.opening.create" || command.TargetID != input.PartyID ||
			command.FingerprintVersion != fingerprint.Version || subtle.ConstantTimeCompare(command.Fingerprint, fingerprint.Sum[:]) != 1 {
			return ErrCommandConflict
		}
		if err := json.Unmarshal(command.Receipt, &receipt); err != nil {
			return fmt.Errorf("ledger: decode reconciled command: %w", err)
		}
		return nil
	})
	if err != nil {
		return CommandReceipt{}, false, db.MapError(err)
	}
	return receipt, receipt.RequestID != uuid.Nil, nil
}

func validateOpeningInput(input OpeningCommand, now time.Time) party.FieldErrors {
	fields := party.FieldErrors{}
	if input.Role != party.RoleCustomer && input.Role != party.RoleSupplier {
		fields["role"] = "invalid_value"
	}
	if input.BalanceCents == 0 || input.BalanceCents < -MaxSafeAmountCents || input.BalanceCents > MaxSafeAmountCents {
		fields["balance.amount_cents"] = "invalid_value"
	}
	if !validCurrency(input.Currency) {
		fields["balance.currency"] = "invalid_value"
	}
	if !input.ConfirmResidual {
		fields["confirm_residual"] = "invalid_value"
	}
	if strings.TrimSpace(input.Description) == "" || strings.ContainsRune(input.Description, '\x00') || !utf8.ValidString(input.Description) || utf8.RuneCountInString(input.Description) > 2000 {
		fields["description"] = "invalid_value"
	}
	date, err := time.Parse("2006-01-02", input.EffectiveOn)
	if err != nil {
		fields["effective_on"] = "invalid_value"
	} else {
		local := now.In(now.Location())
		today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
		if date.After(today) {
			fields["effective_on"] = "invalid_value"
		}
	}
	if len(fields) == 0 {
		return nil
	}
	return fields
}
