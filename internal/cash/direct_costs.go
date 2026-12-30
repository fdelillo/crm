package cash

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

var ErrInvalidCostPage = errors.New("cash: invalid direct cost page")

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
	var totalARS, totalUSD string
	if err := tx.QueryRow(ctx, `SELECT
	 COALESCE(SUM(a.amount_cents) FILTER (WHERE a.amount_currency='ARS'),0)::text,
	 COALESCE(SUM(a.amount_cents) FILTER (WHERE a.amount_currency='USD'),0)::text
	 FROM app.cash_cost_allocations a
	 LEFT JOIN app.operation_voids v ON v.tenant_id=a.tenant_id AND v.operation_id=a.operation_id
	 WHERE a.tenant_id=$1 AND a.project_id=$2 AND v.id IS NULL`, p.TenantID, projectID).Scan(&totalARS, &totalUSD); err != nil {
		return DirectCostSnapshot{}, fmt.Errorf("cash: sum project cost snapshot: %w", db.MapError(err))
	}
	ars, err := parseSafeTotal(totalARS)
	if err != nil {
		return DirectCostSnapshot{}, err
	}
	usd, err := parseSafeTotal(totalUSD)
	if err != nil {
		return DirectCostSnapshot{}, err
	}
	rows, err := tx.Query(ctx, `SELECT a.operation_id, a.amount_cents, a.amount_currency, a.effective_on,
	 m.classification, m.category_id, m.description
	 FROM app.cash_cost_allocations a
	 JOIN app.cash_movements m ON m.tenant_id=a.tenant_id AND m.id=a.movement_id
	 LEFT JOIN app.operation_voids v ON v.tenant_id=a.tenant_id AND v.operation_id=a.operation_id
	 WHERE a.tenant_id=$1 AND a.project_id=$2 AND v.id IS NULL
	 ORDER BY a.effective_on DESC, m.created_at DESC, a.id DESC LIMIT $3 OFFSET $4`, p.TenantID, projectID, filter.Limit+1, filter.Offset)
	if err != nil {
		return DirectCostSnapshot{}, fmt.Errorf("cash: page project costs: %w", db.MapError(err))
	}
	defer rows.Close()
	items := make([]DirectCostItem, 0, filter.Limit+1)
	categoryIDs := make([]uuid.UUID, 0, filter.Limit+1)
	for rows.Next() {
		var item DirectCostItem
		var effectiveOn pgtype.Date
		var description pgtype.Text
		if err := rows.Scan(&item.OperationID, &item.Amount.AmountCents, &item.Amount.Currency, &effectiveOn,
			&item.Classification, &item.categoryID, &description); err != nil {
			return DirectCostSnapshot{}, fmt.Errorf("cash: scan project cost: %w", err)
		}
		item.EffectiveOn = effectiveOn.Time
		if description.Valid {
			item.Description = description.String
		}
		if item.categoryID.Valid {
			categoryIDs = append(categoryIDs, item.categoryID.UUID)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return DirectCostSnapshot{}, fmt.Errorf("cash: iterate project costs: %w", err)
	}
	hasMore := len(items) > filter.Limit
	if hasMore {
		items = items[:filter.Limit]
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
