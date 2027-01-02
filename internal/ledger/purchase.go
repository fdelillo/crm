package ledger

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/ledger/store"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

var ErrInvalidPurchase = errors.New("ledger: invalid purchase")
var ErrCostProjectArchived = errors.New("ledger: cost project is archived")
var ErrMalformedPurchase = errors.New("ledger: malformed purchase")
var ErrCostProjectUnavailable = errors.New("ledger: cost project unavailable")
var ErrDuplicatePurchaseProject = errors.New("ledger: duplicate purchase project")

type PurchaseAllocationInput struct {
	ProjectID   uuid.UUID
	Mode        string
	AmountCents int64
	BasisPoints int32
	Currency    string
}

type PurchaseAllocation struct {
	ProjectID   uuid.UUID `json:"project_id"`
	AmountCents int64     `json:"amount_cents"`
	Mode        string    `json:"mode"`
	BasisPoints *int32    `json:"basis_points,omitempty"`
}

type CostProjectLocker interface {
	LockCostProjectsInTx(context.Context, db.Tx, authz.Principal, []uuid.UUID) ([]references.CostProject, error)
	ProjectLabelsInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]references.ProjectLabel, error)
}

type PurchaseCategoryReader interface {
	LockCategoryForPurchaseInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (settings.Category, error)
	CategoryForPurchaseInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (settings.Category, error)
	CategoriesForPurchaseInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) (map[uuid.UUID]settings.Category, error)
}

type PurchaseCommand struct {
	RequestID     uuid.UUID
	SupplierID    uuid.UUID
	EffectiveOn   string
	AmountCents   int64
	Currency      string
	CategoryID    uuid.UUID
	Description   string
	ReceiptNumber *string
	DueOn         *string
	Allocations   []PurchaseAllocationInput
	Malformed     bool
}

type PurchaseCategory struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	Archived bool      `json:"archived"`
}
type PurchaseProject struct {
	ID       uuid.UUID `json:"id"`
	Number   string    `json:"number"`
	Name     string    `json:"name"`
	Archived bool      `json:"archived"`
}
type PurchaseCost struct {
	AmountCents int64  `json:"amount_cents"`
	Currency    string `json:"currency"`
}
type PurchaseAllocationView struct {
	ID          uuid.UUID       `json:"id"`
	ProjectID   uuid.UUID       `json:"project_id"`
	Project     PurchaseProject `json:"project"`
	Amount      PurchaseCost    `json:"amount"`
	Mode        string          `json:"mode"`
	BasisPoints *int32          `json:"basis_points"`
}
type PurchaseAuthor struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}
type Purchase struct {
	ID            uuid.UUID                `json:"id"`
	OperationID   uuid.UUID                `json:"operation_id"`
	SupplierID    uuid.UUID                `json:"supplier_id"`
	EffectiveOn   string                   `json:"effective_on"`
	Amount        PurchaseCost             `json:"amount"`
	Category      PurchaseCategory         `json:"category"`
	Description   string                   `json:"description"`
	ReceiptNumber *string                  `json:"receipt_number"`
	DueOn         *string                  `json:"due_on"`
	Pending       PurchaseCost             `json:"pending"`
	Allocations   []PurchaseAllocationView `json:"allocations"`
	Void          *PurchaseVoid            `json:"void"`
	Author        PurchaseAuthor           `json:"author"`
	CreatedAt     time.Time                `json:"created_at"`
}
type PurchaseReceipt struct {
	RequestID          uuid.UUID   `json:"request_id"`
	OperationID        uuid.UUID   `json:"operation_id"`
	ResourceID         uuid.UUID   `json:"resource_id"`
	RelatedResourceIDs []uuid.UUID `json:"related_resource_ids"`
	Warnings           []string    `json:"warnings"`
}
type PurchaseVoid struct {
	ID        uuid.UUID      `json:"id"`
	Reason    string         `json:"reason"`
	CreatedAt time.Time      `json:"created_at"`
	Author    PurchaseAuthor `json:"author"`
}

func (s *Service) SetCostProjects(projects CostProjectLocker) { s.costProjects = projects }
func (s *Service) SetPurchaseCategories(categories PurchaseCategoryReader) {
	s.purchaseCategories = categories
}

func purchaseEffectiveDateAllowed(effectiveOn, latest string) bool {
	date, err := time.Parse("2006-01-02", effectiveOn)
	if err != nil {
		return false
	}
	maximum, err := time.Parse("2006-01-02", latest)
	return err == nil && !date.After(maximum)
}

func validatePurchase(input PurchaseCommand, latest string) error {
	if input.RequestID == uuid.Nil || input.SupplierID == uuid.Nil || input.CategoryID == uuid.Nil || input.AmountCents < 1 || input.AmountCents > MaxSafeAmountCents || !validCurrency(input.Currency) || !utf8.ValidString(input.Description) || strings.ContainsRune(input.Description, '\x00') || len(strings.TrimSpace(input.Description)) == 0 || len([]rune(input.Description)) > 2000 || len(input.Allocations) > 100 {
		return ErrInvalidPurchase
	}
	if !purchaseEffectiveDateAllowed(input.EffectiveOn, latest) {
		return ErrInvalidPurchase
	}
	if input.ReceiptNumber != nil && (!utf8.ValidString(*input.ReceiptNumber) || strings.ContainsRune(*input.ReceiptNumber, '\x00') || len([]rune(*input.ReceiptNumber)) > 120) {
		return ErrInvalidPurchase
	}
	if input.DueOn != nil {
		if _, err := time.Parse("2006-01-02", *input.DueOn); err != nil {
			return ErrInvalidPurchase
		}
	}
	for _, allocation := range input.Allocations {
		if allocation.Currency != "" && allocation.Currency != input.Currency {
			return ErrInvalidPurchase
		}
	}
	_, err := calculatePurchaseAllocations(input.AmountCents, input.Allocations)
	return err
}

// CreatePurchase records the supplier debt and all original-currency project costs atomically.
func (s *Service) CreatePurchase(ctx context.Context, p authz.Principal, input PurchaseCommand, meta audit.Entry) (PurchaseReceipt, error) {
	if !authz.Can(p.Role, authz.PartyFinancesManage) || !authz.Can(p.Role, authz.FinancialOperationsManage) {
		return PurchaseReceipt{}, authz.ErrForbidden
	}
	fingerprint, err := operation.Fingerprint(input)
	if err != nil {
		return PurchaseReceipt{}, err
	}
	var result PurchaseReceipt
	err = s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		ops := operation.Operations{}
		readPrior := func() (bool, error) {
			prior, err := ops.FindCommandInTx(ctx, tx, p.TenantID, input.RequestID)
			if err != nil {
				if errors.Is(db.MapError(err), db.ErrNotFound) {
					return false, nil
				}
				return false, db.MapError(err)
			}
			if prior.ActorID != p.UserID || prior.Kind != "supplier.purchase.create" || prior.FingerprintVersion != fingerprint.Version || subtle.ConstantTimeCompare(prior.Fingerprint, fingerprint.Sum[:]) != 1 {
				return true, ErrCommandConflict
			}
			return true, json.Unmarshal(prior.Receipt, &result)
		}
		if found, err := readPrior(); found || err != nil {
			return err
		}
		if input.Malformed {
			return ErrMalformedPurchase
		}
		if s.purchaseCategories == nil {
			return db.ErrUnavailable
		}
		category, err := s.purchaseCategories.LockCategoryForPurchaseInTx(ctx, tx, p.TenantID, input.CategoryID)
		if err != nil {
			return err
		}
		if category.Type != settings.CategoryType("expense") || category.Archived || category.SystemKey != nil {
			return party.FieldErrors{"purchase.category_id": "invalid_value"}
		}
		role, err := s.roles.LockRoleReferenceInTx(ctx, tx, p.TenantID, input.SupplierID, party.RoleSupplier)
		if err != nil {
			return err
		}
		if found, err := readPrior(); found || err != nil {
			return err
		}
		if !role.RoleActive || role.Archived {
			return ErrRoleUnavailable
		}
		location, err := s.locations.LocationInTx(ctx, tx, p.TenantID)
		if err != nil {
			return err
		}
		latest := s.clock.Now().In(location).AddDate(0, 0, 1).Format("2006-01-02")
		if err := validatePurchase(input, latest); err != nil {
			if errors.Is(err, ErrDuplicatePurchaseProject) {
				return party.FieldErrors{"purchase.allocations": "invalid_value"}
			}
			return party.FieldErrors{"purchase": "invalid_value"}
		}
		costs, err := calculatePurchaseAllocations(input.AmountCents, input.Allocations)
		if err != nil {
			if errors.Is(err, ErrDuplicatePurchaseProject) {
				return party.FieldErrors{"purchase.allocations": "invalid_value"}
			}
			return party.FieldErrors{"purchase.allocations": "invalid_value"}
		}
		if len(costs) > 0 && s.costProjects == nil {
			return db.ErrUnavailable
		}
		ids := make([]uuid.UUID, len(costs))
		for i := range costs {
			ids[i] = costs[i].ProjectID
		}
		if len(ids) > 0 {
			locked, err := s.costProjects.LockCostProjectsInTx(ctx, tx, p, ids)
			if err != nil {
				return err
			}
			byID := make(map[uuid.UUID]references.CostProject, len(locked))
			for _, item := range locked {
				byID[item.ID] = item
			}
			for _, id := range ids {
				item, ok := byID[id]
				if !ok {
					return db.ErrNotFound
				}
				if item.Archived {
					return ErrCostProjectArchived
				}
			}
			if err := validateProjectCostTotalsInTx(ctx, tx, p.TenantID, ids, costs, input.Currency); err != nil {
				return err
			}
		}
		date, _ := time.Parse("2006-01-02", input.EffectiveOn)
		ledgers, err := store.New(tx).ListLedgersForParty(ctx, store.ListLedgersForPartyParams{TenantID: p.TenantID, PartyID: input.SupplierID, Role: string(party.RoleSupplier)})
		if err != nil {
			return db.MapError(err)
		}
		var ledgerID uuid.UUID
		for _, item := range ledgers {
			if item.Currency == input.Currency {
				ledgerID = item.ID
				break
			}
		}
		if ledgerID == uuid.Nil {
			row, err := store.New(tx).EnsureLedger(ctx, store.EnsureLedgerParams{TenantID: p.TenantID, PartyID: input.SupplierID, Role: string(party.RoleSupplier), Currency: input.Currency})
			if err != nil {
				return db.MapError(err)
			}
			ledgerID = row.ID
		}
		draft, err := ops.CreateInTx(ctx, tx, p.TenantID, operation.OwnerLedger, operation.KindSupplierPurchase, date, p.UserID)
		if err != nil {
			return err
		}
		var receipt pgtype.Text
		if input.ReceiptNumber != nil {
			receipt = pgtype.Text{String: *input.ReceiptNumber, Valid: true}
		}
		var due pgtype.Date
		if input.DueOn != nil {
			d, _ := time.Parse("2006-01-02", *input.DueOn)
			due = pgtype.Date{Time: d, Valid: true}
		}
		purchase, err := store.New(tx).InsertPurchase(ctx, store.InsertPurchaseParams{TenantID: p.TenantID, OperationID: draft.ID(), LedgerID: ledgerID, TotalCents: input.AmountCents, Currency: input.Currency, CategoryID: input.CategoryID, ReceiptNumber: receipt, DueOn: due, Description: strings.TrimSpace(input.Description), EffectiveOn: pgtype.Date{Time: date, Valid: true}})
		if err != nil {
			return db.MapError(err)
		}
		if _, err := store.New(tx).InsertEntry(ctx, store.InsertEntryParams{TenantID: p.TenantID, LedgerID: ledgerID, OperationID: draft.ID(), LineNumber: 1, Kind: string(operation.KindSupplierPurchase), SourceID: purchase.ID, SignedAmountCents: -input.AmountCents, Currency: input.Currency, EffectiveOn: pgtype.Date{Time: date, Valid: true}, Description: strings.TrimSpace(input.Description)}); err != nil {
			return db.MapError(err)
		}
		if err := validateLedgerPrefixesInTx(ctx, tx, p.TenantID, ledgerID); err != nil {
			if errors.Is(err, ErrInvalidLedger) {
				return party.FieldErrors{"purchase.amount": "invalid_value"}
			}
			return err
		}
		costIDs := make([]uuid.UUID, len(costs))
		for i, item := range costs {
			var bp pgtype.Int4
			if item.BasisPoints != nil {
				bp = pgtype.Int4{Int32: *item.BasisPoints, Valid: true}
			}
			allocation, err := store.New(tx).InsertLedgerCostAllocation(ctx, store.InsertLedgerCostAllocationParams{TenantID: p.TenantID, OperationID: draft.ID(), ProjectID: item.ProjectID, PurchaseID: uuid.NullUUID{UUID: purchase.ID, Valid: true}, AmountCents: item.AmountCents, Currency: input.Currency, Mode: item.Mode, BasisPoints: bp, EffectiveOn: pgtype.Date{Time: date, Valid: true}})
			if err != nil {
				return db.MapError(err)
			}
			costIDs[i] = allocation.ID
		}
		result = PurchaseReceipt{RequestID: input.RequestID, OperationID: draft.ID(), ResourceID: purchase.ID, RelatedResourceIDs: costIDs, Warnings: []string{}}
		encoded, err := json.Marshal(result)
		if err != nil {
			return err
		}
		if err := ops.RecordCommandInTx(ctx, tx, p.TenantID, operation.Command{RequestID: input.RequestID, ActorID: p.UserID, Kind: "supplier.purchase.create", TargetType: "purchase", TargetID: purchase.ID, OperationID: uuid.NullUUID{UUID: draft.ID(), Valid: true}, FingerprintVersion: fingerprint.Version, Fingerprint: fingerprint.Sum[:], Receipt: encoded}); err != nil {
			return db.MapError(err)
		}
		meta.TenantID, meta.ActorUserID, meta.Action, meta.TargetType, meta.TargetID = p.TenantID, &p.UserID, "supplier_purchase.created", "purchase", &purchase.ID
		meta.Data = map[string]any{"operation_id": draft.ID(), "supplier_id": input.SupplierID}
		return s.audit.Record(ctx, tx, meta)
	})
	if err != nil {
		mapped := db.MapError(err)
		if errors.Is(mapped, db.ErrUnavailable) || isRequestIDCollision(mapped) {
			reconciled, found, reconcileErr := s.reconcilePurchaseCommand(context.WithoutCancel(ctx), p, input, fingerprint)
			if reconcileErr != nil {
				return PurchaseReceipt{}, reconcileErr
			}
			if found {
				return reconciled, nil
			}
		}
		return PurchaseReceipt{}, err
	}
	return result, nil
}

func validateProjectCostTotalsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, projectIDs []uuid.UUID, proposed []PurchaseAllocation, currency string) error {
	rows, err := store.New(tx).ListLedgerCostAllocationsForProjects(ctx, store.ListLedgerCostAllocationsForProjectsParams{TenantID: tenantID, ProjectIds: projectIDs})
	if err != nil {
		return db.MapError(err)
	}
	operationIDs := make([]uuid.UUID, len(rows))
	for i := range rows {
		operationIDs[i] = rows[i].OperationID
	}
	validity, err := (operation.Operations{}).ValidityInTx(ctx, tx, tenantID, operationIDs)
	if err != nil {
		return db.MapError(err)
	}
	voided := make(map[uuid.UUID]bool, len(validity))
	for _, item := range validity {
		voided[item.OperationID] = item.Voided
	}
	totals := make(map[uuid.UUID]int64, len(projectIDs))
	for _, row := range rows {
		if row.Currency != currency || voided[row.OperationID] {
			continue
		}
		if row.AmountCents < 1 || row.AmountCents > MaxSafeAmountCents || totals[row.ProjectID] > MaxSafeAmountCents-row.AmountCents {
			return party.FieldErrors{"purchase.allocations": "invalid_value"}
		}
		totals[row.ProjectID] += row.AmountCents
	}
	for _, allocation := range proposed {
		if totals[allocation.ProjectID] > MaxSafeAmountCents-allocation.AmountCents {
			return party.FieldErrors{"purchase.allocations": "invalid_value"}
		}
	}
	return nil
}

func (s *Service) reconcilePurchaseCommand(ctx context.Context, p authz.Principal, input PurchaseCommand, fingerprint operation.CommandFingerprint) (PurchaseReceipt, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var receipt PurchaseReceipt
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if _, err := s.roles.LockRoleReferenceInTx(ctx, tx, p.TenantID, input.SupplierID, party.RoleSupplier); err != nil {
			return err
		}
		command, err := (operation.Operations{}).FindCommandInTx(ctx, tx, p.TenantID, input.RequestID)
		if errors.Is(db.MapError(err), db.ErrNotFound) {
			return nil
		}
		if err != nil {
			return db.MapError(err)
		}
		if command.ActorID != p.UserID || command.Kind != "supplier.purchase.create" || command.TargetType != "purchase" || command.FingerprintVersion != fingerprint.Version || subtle.ConstantTimeCompare(command.Fingerprint, fingerprint.Sum[:]) != 1 {
			return ErrCommandConflict
		}
		return json.Unmarshal(command.Receipt, &receipt)
	})
	if err != nil {
		return PurchaseReceipt{}, false, db.MapError(err)
	}
	return receipt, receipt.RequestID != uuid.Nil, nil
}

func calculatePurchaseAllocations(total int64, inputs []PurchaseAllocationInput) ([]PurchaseAllocation, error) {
	if total < 1 || total > MaxSafeAmountCents || len(inputs) > 100 {
		return nil, ErrInvalidPurchase
	}
	if len(inputs) == 0 {
		return []PurchaseAllocation{}, nil
	}
	mode := inputs[0].Mode
	if mode != "amount" && mode != "percentage" {
		return nil, ErrInvalidPurchase
	}
	seen := make(map[uuid.UUID]struct{}, len(inputs))
	out := make([]PurchaseAllocation, 0, len(inputs))
	var sum int64
	var percentageTotal int64
	if mode == "percentage" {
		for _, item := range inputs {
			if item.Mode != mode || item.BasisPoints < 1 || item.BasisPoints > 10000 {
				return nil, ErrInvalidPurchase
			}
			percentageTotal += int64(item.BasisPoints)
		}
		if percentageTotal > 10000 {
			return nil, ErrInvalidPurchase
		}
	}
	for _, item := range inputs {
		if item.ProjectID == uuid.Nil || item.Mode != mode {
			return nil, ErrInvalidPurchase
		}
		if _, exists := seen[item.ProjectID]; exists {
			return nil, ErrDuplicatePurchaseProject
		}
		seen[item.ProjectID] = struct{}{}
		amount := item.AmountCents
		var basis *int32
		if mode == "percentage" {
			if item.BasisPoints < 1 || item.BasisPoints > 10000 {
				return nil, ErrInvalidPurchase
			}
			whole, remainder := total/10000, total%10000
			amount = whole*int64(item.BasisPoints) + (remainder*int64(item.BasisPoints)+5000)/10000
			value := item.BasisPoints
			basis = &value
		} else if item.AmountCents < 1 || item.AmountCents > MaxSafeAmountCents {
			return nil, ErrInvalidPurchase
		}
		if amount < 1 || amount > total-sum {
			return nil, ErrInvalidPurchase
		}
		sum += amount
		out = append(out, PurchaseAllocation{ProjectID: item.ProjectID, AmountCents: amount, Mode: mode, BasisPoints: basis})
	}
	return out, nil
}

func textPtr(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	out := value.String
	return &out
}
func datePtr(value pgtype.Date) *string {
	if !value.Valid {
		return nil
	}
	out := value.Time.Format("2006-01-02")
	return &out
}
