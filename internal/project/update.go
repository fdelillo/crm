package project

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/textsearch"
	"github.com/fdelillo/crm/internal/project/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// requireCustomer is the lock of a customer that is about to be given to a project, with the refusals of the design told
// apart: one that is not the company's customer is ErrNotFound, one that is archived or lost its role is ErrInvalidState.
func (s *Service) requireCustomer(ctx context.Context, tx db.Tx, tenantID, customerID uuid.UUID) error {
	if err := s.d.Customers.RequireActiveCustomerInTx(ctx, tx, tenantID, customerID); err != nil {
		switch {
		case errors.Is(err, party.ErrNotFound):
			return ErrNotFound
		case errors.Is(err, party.ErrCustomerUnavailable):
			return ErrInvalidState
		}
		return fmt.Errorf("project: require customer: %w", err)
	}
	return nil
}

// Update corrects the data of a project. The locks go in the order of the design (004/DD-4): the new customer, when there is
// one, and then the project, after a read with no lock that only tells which customer and which revision the caller saw; if
// either changed by the time the project is locked, the answer is a conflict and nothing is written. A correction that changes
// nothing writes nothing: same revision, same updated_at, no audit. A revision that is not the current one is refused even
// then. A change of currency needs its reason, asks 005 to recode the quotes in the same transaction and leaves one event in
// the currency history; a change of customer or currency that quotes or the ledger forbid is a conflict.
// T-004-B202 (004/US-1.2, FR-002, FR-013, FR-016, DD-3, DD-4, DD-5, INV-3, INV-6, INV-7, INV-17)
func (s *Service) Update(ctx context.Context, p authz.Principal, id uuid.UUID, ch ProjectChanges, meta RequestMeta) (Result, error) {
	if !authz.Can(p.Role, authz.ProjectsManage) {
		return Result{}, authz.ErrForbidden
	}
	if !ch.hasEditableField() {
		return Result{}, ErrMalformedChanges
	}
	norm, fields := normalizeChanges(ch)
	if fields != nil {
		return Result{}, fields
	}
	var out Result
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		seen, err := q.GetProject(ctx, store.GetProjectParams{TenantID: p.TenantID, ID: id})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("project: get project: %w", db.MapError(err))
		}
		if err := requireNotArchived(seen); err != nil {
			return err
		}
		if seen.Revision != ch.ExpectedRevision {
			return ErrInvalidState
		}
		changesCustomer := norm.CustomerID != nil && *norm.CustomerID != seen.CustomerID
		if changesCustomer {
			if err := s.requireCustomer(ctx, tx, p.TenantID, *norm.CustomerID); err != nil {
				return err
			}
		}
		row, err := q.LockProject(ctx, store.LockProjectParams{TenantID: p.TenantID, ID: id})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("project: lock project: %w", db.MapError(err))
		}
		if err := requireNotArchived(row); err != nil {
			return err
		}
		if row.Revision != seen.Revision || row.CustomerID != seen.CustomerID {
			return ErrInvalidState
		}
		next, changed := applyChanges(row, norm)
		changesCurrency := norm.Currency != nil && *norm.Currency != row.Currency
		if changesCurrency {
			next.Currency = *norm.Currency
		}
		if reason := reasonFieldError(changesCurrency, norm.Reason); reason != nil {
			return reason
		}
		if !changesCurrency && len(changed) == 0 {
			out.Project, err = s.one(ctx, tx, p, row)
			return err
		}
		warnings, err := s.checkIdentityChange(ctx, tx, p, row, next.Currency, changesCustomer, changesCurrency, norm.Reason)
		if err != nil {
			return err
		}
		now := storedInstant(s.d.Clock.Now())
		next.Now, next.TenantID, next.ID = now, p.TenantID, id
		updated, err := q.UpdateProjectFields(ctx, next)
		if err != nil {
			return fmt.Errorf("project: update project: %w", db.MapError(err))
		}
		if len(changed) > 0 {
			if err := s.d.Audit.Record(ctx, tx, audit.Entry{TenantID: p.TenantID, ActorUserID: &p.UserID, Action: "project.updated", TargetType: "project",
				TargetID: &id, Data: map[string]any{"fields": changed}, IP: meta.IP, UserAgent: meta.UserAgent}); err != nil {
				return fmt.Errorf("project: audit updated: %w", err)
			}
		}
		if changesCurrency {
			event, err := q.InsertProjectCurrencyChange(ctx, store.InsertProjectCurrencyChangeParams{TenantID: p.TenantID, ProjectID: id, FromCurrency: row.Currency,
				ToCurrency: next.Currency, ProjectRevision: updated.Revision, ActorUserID: p.UserID, Reason: *norm.Reason, Now: now})
			if err != nil {
				return fmt.Errorf("project: insert currency change: %w", db.MapError(err))
			}
			// The reason lives only in the history: audit data carries ids and currencies (data-model §7, INV-15).
			if err := s.d.Audit.Record(ctx, tx, audit.Entry{TenantID: p.TenantID, ActorUserID: &p.UserID, Action: "project.currency_changed", TargetType: "project",
				TargetID: &id, Data: map[string]any{"currency_change_id": event.ID.String(), "from_currency": row.Currency, "to_currency": next.Currency},
				IP: meta.IP, UserAgent: meta.UserAgent}); err != nil {
				return fmt.Errorf("project: audit currency changed: %w", err)
			}
		}
		out.Project, err = s.one(ctx, tx, p, updated)
		out.Warnings = warnings
		return err
	})
	if err != nil {
		return Result{}, err
	}
	return out, nil
}

// applyChanges is the row as it would be after the correction, and the names of the fields that really change (the currency
// is decided apart: it has its own event and its own audit). A value equal to the stored one is not a change.
func applyChanges(row store.AppProject, norm normalizedChanges) (store.UpdateProjectFieldsParams, []string) {
	next := store.UpdateProjectFieldsParams{Name: row.Name, SearchName: row.SearchName, CustomerID: row.CustomerID, Currency: row.Currency,
		Address: row.Address, SearchAddress: row.SearchAddress, EstimatedDeliveryDate: row.EstimatedDeliveryDate, Description: row.Description}
	var changed []string
	if norm.Name != nil && *norm.Name != row.Name {
		next.Name, next.SearchName = *norm.Name, textsearch.Fold(*norm.Name)
		changed = append(changed, "name")
	}
	if norm.CustomerID != nil && *norm.CustomerID != row.CustomerID {
		next.CustomerID = *norm.CustomerID
		changed = append(changed, "customer_id")
	}
	if norm.Address.Set && !sameText(norm.Address.Value, textFrom(row.Address)) {
		next.Address, next.SearchAddress = textColumn(norm.Address.Value), pgtype.Text{}
		if norm.Address.Value != nil {
			next.SearchAddress = pgtype.Text{String: textsearch.Fold(*norm.Address.Value), Valid: true}
		}
		changed = append(changed, "address")
	}
	if norm.EstimatedDeliveryDate.Set && !sameText(norm.EstimatedDeliveryDate.Value, dateFrom(row.EstimatedDeliveryDate)) {
		next.EstimatedDeliveryDate = pgtype.Date{}
		if norm.EstimatedDeliveryDate.Value != nil {
			day, _ := time.Parse(time.DateOnly, *norm.EstimatedDeliveryDate.Value) // validated by normalizeChanges
			next.EstimatedDeliveryDate = pgtype.Date{Time: day, Valid: true}
		}
		changed = append(changed, "estimated_delivery_date")
	}
	if norm.Description.Set && !sameText(norm.Description.Value, textFrom(row.Description)) {
		next.Description = textColumn(norm.Description.Value)
		changed = append(changed, "description")
	}
	return next, changed
}

// reasonFieldError is the rule of the reason of a change of currency: it is required with an effective change and it is
// invalid without one, so the history never holds a reason for nothing nor a change without its reason.
func reasonFieldError(changesCurrency bool, reason *string) error {
	switch {
	case changesCurrency && reason == nil:
		return FieldErrors{"currency_change_reason": "required"}
	case !changesCurrency && reason != nil:
		return FieldErrors{"currency_change_reason": "invalid_value"}
	}
	return nil
}

// checkIdentityChange asks quotes and the ledger whether the customer or the currency may change, and when the currency does,
// has 005 recode its quotes in the same transaction. It returns the warnings of that recoding. A guard that fails is its error,
// never "no links".
func (s *Service) checkIdentityChange(ctx context.Context, tx db.Tx, p authz.Principal, row store.AppProject, toCurrency string, changesCustomer, changesCurrency bool, reason *string) ([]WarningCode, error) {
	warnings := []WarningCode{}
	if !changesCustomer && !changesCurrency {
		return warnings, nil
	}
	state, err := s.d.Links.CheckIdentityChangeInTx(ctx, tx, p.TenantID, row.ID)
	if err != nil {
		return nil, fmt.Errorf("project: check identity change: %w", err)
	}
	if changesCustomer && (state.HasEverSentQuote || state.HasCommittedLinks) {
		return nil, ErrInvalidState
	}
	if changesCurrency && state.HasCommittedLinks {
		return nil, ErrInvalidState
	}
	if !changesCurrency {
		return warnings, nil
	}
	result, err := s.d.Links.ChangeProjectCurrencyInTx(ctx, tx, p, row.ID, CurrencyChangeInput{FromCurrency: row.Currency, ToCurrency: toCurrency, Reason: *reason})
	if err != nil {
		return nil, fmt.Errorf("project: change currency of quotes: %w", err)
	}
	if result.DraftsChanged {
		warnings = append(warnings, WarningDraftQuotesCurrencyChanged)
	}
	if result.SentQuotesInvalidated {
		warnings = append(warnings, WarningSentQuotesInvalidated)
	}
	return warnings, nil
}
