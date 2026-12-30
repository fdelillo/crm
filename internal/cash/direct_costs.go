package cash

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

var ErrInvalidCostPage = errors.New("cash: invalid direct cost page")
var ErrCostIntegrity = errors.New("cash: persisted direct cost facts are invalid")

type CostPageFilter struct {
	Limit  int
	Offset int
}

type DirectCostItem struct {
	OperationID    uuid.UUID          `json:"operation_id"`
	EffectiveOn    time.Time          `json:"effective_on"`
	Amount         Money              `json:"amount"`
	Classification string             `json:"classification"`
	Category       *settings.Category `json:"category"`
	Description    string             `json:"description"`
	categoryID     uuid.NullUUID
}

type DirectCostSnapshot struct {
	Items   []DirectCostItem `json:"items"`
	Totals  []Money          `json:"totals"`
	HasMore bool             `json:"has_more"`
}

// HasCommittedProjectLinksInTx includes voided allocations because they remain historical facts.
func (s *Service) HasCommittedProjectLinksInTx(ctx context.Context, tx db.Tx, tenantID, projectID uuid.UUID) (bool, error) {
	var found bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app.cash_cost_allocations WHERE tenant_id=$1 AND project_id=$2)`, tenantID, projectID).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("cash: check historical project costs: %w", db.MapError(err))
	}
	return found, nil
}

// SnapshotInTx returns a current-label page and full active totals in the caller's project-locked snapshot.
func (s *Service) SnapshotInTx(ctx context.Context, tx db.Tx, p authz.Principal, projectID uuid.UUID, filter CostPageFilter) (DirectCostSnapshot, error) {
	if !authz.Can(p.Role, authz.ProjectsManage) || !authz.Can(p.Role, authz.ProjectCostsView) {
		return DirectCostSnapshot{}, authz.ErrForbidden
	}
	if tx == nil || projectID == uuid.Nil || filter.Limit < 1 || filter.Limit > maxOptionLimit || filter.Offset < 0 || filter.Offset > maxOptionOffset {
		return DirectCostSnapshot{}, ErrInvalidCostPage
	}
	const batchSize = 1000
	var totalARS, totalUSD int64
	items := make([]DirectCostItem, 0, filter.Limit)
	activeCount := 0
	batchOffset := 0
	for {
		rows, err := tx.Query(ctx, `SELECT a.operation_id, a.amount_cents, a.amount_currency, a.effective_on,
		 m.classification, m.category_id, m.description
		 FROM app.cash_cost_allocations a
		 JOIN app.cash_movements m ON m.tenant_id=a.tenant_id AND m.id=a.movement_id
		 WHERE a.tenant_id=$1 AND a.project_id=$2
		 ORDER BY a.effective_on DESC, m.created_at DESC, a.id DESC
		 LIMIT $3 OFFSET $4`, p.TenantID, projectID, batchSize, batchOffset)
		if err != nil {
			return DirectCostSnapshot{}, fmt.Errorf("cash: page project costs: %w", db.MapError(err))
		}
		batch := make([]DirectCostItem, 0, batchSize)
		operationIDs := make([]uuid.UUID, 0, batchSize)
		for rows.Next() {
			var item DirectCostItem
			var effectiveOn pgtype.Date
			var description pgtype.Text
			if err := rows.Scan(&item.OperationID, &item.Amount.AmountCents, &item.Amount.Currency, &effectiveOn,
				&item.Classification, &item.categoryID, &description); err != nil {
				rows.Close()
				return DirectCostSnapshot{}, fmt.Errorf("cash: scan project cost: %w", db.MapError(err))
			}
			item.EffectiveOn = effectiveOn.Time
			if description.Valid {
				item.Description = description.String
			}
			batch = append(batch, item)
			operationIDs = append(operationIDs, item.OperationID)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return DirectCostSnapshot{}, fmt.Errorf("cash: iterate project costs: %w", db.MapError(err))
		}
		rows.Close()
		validity, err := (operation.Operations{}).ValidityInTx(ctx, tx, p.TenantID, operationIDs)
		if err != nil {
			return DirectCostSnapshot{}, fmt.Errorf("cash: read project cost validity: %w", err)
		}
		active := make(map[uuid.UUID]bool, len(validity))
		for _, item := range validity {
			active[item.OperationID] = !item.Voided
		}
		for _, item := range batch {
			if !active[item.OperationID] {
				continue
			}
			if item.Amount.AmountCents < 1 || item.Amount.AmountCents > MaxSafeAmount {
				return DirectCostSnapshot{}, ErrCostIntegrity
			}
			total := &totalARS
			if item.Amount.Currency == "USD" {
				total = &totalUSD
			} else if item.Amount.Currency != "ARS" {
				return DirectCostSnapshot{}, ErrCostIntegrity
			}
			if item.Amount.AmountCents > MaxSafeAmount-*total {
				return DirectCostSnapshot{}, ErrCostIntegrity
			}
			*total += item.Amount.AmountCents
			if activeCount >= filter.Offset && len(items) < filter.Limit {
				items = append(items, item)
			}
			activeCount++
		}
		if len(batch) < batchSize {
			break
		}
		batchOffset += len(batch)
	}
	ars, usd := totalARS, totalUSD
	hasMore := filter.Offset+len(items) < activeCount
	categoryIDs := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		if item.categoryID.Valid {
			categoryIDs = append(categoryIDs, item.categoryID.UUID)
		}
	}
	if len(categoryIDs) > 0 {
		categories, err := s.categories.CategoriesInTx(ctx, tx, p.TenantID, categoryIDs)
		if err != nil {
			return DirectCostSnapshot{}, fmt.Errorf("cash: resolve cost category labels: %w", err)
		}
		for i := range items {
			if items[i].categoryID.Valid {
				category, ok := categories[items[i].categoryID.UUID]
				if !ok {
					return DirectCostSnapshot{}, db.ErrNotFound
				}
				items[i].Category = &category
			}
		}
	}
	return DirectCostSnapshot{Items: items, Totals: []Money{{AmountCents: ars, Currency: "ARS"}, {AmountCents: usd, Currency: "USD"}}, HasMore: hasMore}, nil
}

func parseSafeTotal(raw string) (int64, error) {
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < 0 || value > MaxSafeAmount {
		return 0, ErrAmountOutOfRange
	}
	return value, nil
}

// readActiveProjectCosts keeps cursor failures mapped at the database boundary for older callers/tests.
func readActiveProjectCosts(rows directCostRows) (map[uuid.UUID]int64, error) {
	defer rows.Close()
	totals := make(map[uuid.UUID]int64)
	for rows.Next() {
		var id uuid.UUID
		var raw string
		if err := rows.Scan(&id, &raw); err != nil {
			return nil, db.MapError(err)
		}
		total, err := parseSafeTotal(raw)
		if err != nil {
			return nil, err
		}
		totals[id] = total
	}
	if err := rows.Err(); err != nil {
		return nil, db.MapError(err)
	}
	return totals, nil
}
