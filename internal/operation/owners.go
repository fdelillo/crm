// Package operation owns the shared identity and closed routing catalog for financial operations.
package operation

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

type Owner string
type Kind string
type VoidRoute string

const (
	OwnerCash    Owner = "cash"
	OwnerLedger  Owner = "ledger"
	OwnerProject Owner = "project"
	OwnerQuote   Owner = "quote"
)

const (
	KindOpening                   Kind = "opening"
	KindDirectIncome              Kind = "direct_income"
	KindDirectExpense             Kind = "direct_expense"
	KindTransfer                  Kind = "transfer"
	KindCashCount                 Kind = "cash_count"
	KindPartyOpening              Kind = "party_opening"
	KindCustomerReceipt           Kind = "customer_receipt"
	KindSupplierPurchase          Kind = "supplier_purchase"
	KindSupplierPayment           Kind = "supplier_payment"
	KindCashPurchase              Kind = "cash_purchase"
	KindSupplierCreditApplication Kind = "supplier_credit_application"
	KindEmployeeCharge            Kind = "employee_charge"
	KindEmployeePayment           Kind = "employee_payment"
	KindDirectEmployeePayment     Kind = "direct_employee_payment"
	KindPartnerContribution       Kind = "partner_contribution"
	KindPartnerWithdrawal         Kind = "partner_withdrawal"
	KindOngoing                   Kind = "ongoing"
	KindProjectAdjustment         Kind = "project_adjustment"
	KindQuoteApproval             Kind = "quote_approval"
)

const (
	VoidDispatch VoidRoute = "dispatch"
	VoidOwnRoute VoidRoute = "own_route"
)

var ErrUnknownOwner = errors.New("operation: unknown owner")
var ErrVoidOwnRoute = errors.New("operation: owner uses its own void route")
var ErrVoidOwnerUnavailable = errors.New("operation: void owner is unavailable")
var ErrVoidOwnerMisconfigured = errors.New("operation: installed owner lacks its coordinator")
var ErrReconciliationUnavailable = errors.New("operation: reconciliation participant unavailable")

type VoidInput struct {
	RequestID uuid.UUID `json:"request_id"`
	Reason    string    `json:"reason"`
}

type CommandRevision struct {
	AccountID        uuid.UUID `json:"account_id"`
	Revision         int64     `json:"revision"`
	ActivityRevision int64     `json:"activity_revision"`
}

type VoidReceipt struct {
	RequestID        uuid.UUID         `json:"request_id"`
	OperationID      *uuid.UUID        `json:"operation_id"`
	AccountID        *uuid.UUID        `json:"account_id"`
	AttachmentID     *uuid.UUID        `json:"attachment_id"`
	CashCountID      *uuid.UUID        `json:"cash_count_id"`
	AccountRevisions []CommandRevision `json:"account_revisions"`
	Warnings         []string          `json:"warnings"`
}

// VoidOwner owns the complete route-dispatched void transaction for one owner.
// It coordinates one db.Tx; participant ports run inside that transaction and never commit it.
type VoidOwner interface {
	VoidOperation(context.Context, authz.Principal, uuid.UUID, VoidInput, audit.Entry) (VoidReceipt, error)
}

// OwnRouteCoordinator marks an installed owner whose voids are only available from its own route.
type OwnRouteCoordinator interface {
	OwnsVoidRoute() Owner
}

// Reconciliations is implemented by an installed participant such as 008. It must run in the caller's transaction.
type Reconciliations interface {
	Available() bool
	ReleaseCashMatchesInTx(context.Context, db.Tx, authz.Principal, []uuid.UUID, uuid.UUID) error
}

// NeverInstalled is wired only while reconciliation data has never been created by an installed module.
type NeverInstalled struct{}

func (NeverInstalled) Available() bool { return false }
func (NeverInstalled) ReleaseCashMatchesInTx(context.Context, db.Tx, authz.Principal, []uuid.UUID, uuid.UUID) error {
	return ErrReconciliationUnavailable
}

func RequireReconciliations(hasData bool, participant Reconciliations) error {
	if !hasData {
		return nil
	}
	if participant == nil || !participant.Available() {
		return ErrReconciliationUnavailable
	}
	return nil
}

type OwnerInstallation struct {
	Owner     Owner
	Installed bool
	HasData   bool
}

type VoidOwnerRegistry struct {
	catalog       OwnerCatalog
	dispatch      map[Owner]VoidOwner
	coordinators  map[Owner]OwnRouteCoordinator
	validationMu  sync.RWMutex
	dataValidated bool
}

// NewVoidOwnerRegistry validates installed owners before the router is served.
// An absent module is represented by Installed=false, HasData=false.
func NewVoidOwnerRegistry(catalog OwnerCatalog, dispatch map[Owner]VoidOwner,
	coordinators map[Owner]OwnRouteCoordinator, installations []OwnerInstallation) (*VoidOwnerRegistry, error) {
	registry := &VoidOwnerRegistry{catalog: catalog, dispatch: cloneVoidOwners(dispatch), coordinators: cloneVoidCoordinators(coordinators), dataValidated: true}
	seen := make(map[Owner]bool, len(installations))
	installed := make(map[Owner]bool, len(installations))
	for _, installation := range installations {
		if seen[installation.Owner] {
			return nil, fmt.Errorf("%w: duplicate installation state for %s", ErrVoidOwnerMisconfigured, installation.Owner)
		}
		seen[installation.Owner] = true
		installed[installation.Owner] = installation.Installed
		policy, err := catalog.Policy(installation.Owner)
		if err != nil {
			return nil, err
		}
		if installation.HasData && !installation.Installed {
			return nil, fmt.Errorf("%w: data exists for uninstalled owner %s", ErrVoidOwnerMisconfigured, installation.Owner)
		}
		if !installation.Installed {
			continue
		}
		if policy.VoidRoute == VoidDispatch && registry.dispatch[installation.Owner] == nil {
			return nil, fmt.Errorf("%w: missing VoidOwner for %s", ErrVoidOwnerMisconfigured, installation.Owner)
		}
		if policy.VoidRoute == VoidOwnRoute {
			coordinator := registry.coordinators[installation.Owner]
			if coordinator == nil || coordinator.OwnsVoidRoute() != installation.Owner {
				return nil, fmt.Errorf("%w: missing own-route coordinator for %s", ErrVoidOwnerMisconfigured, installation.Owner)
			}
		}
	}
	for owner := range registry.dispatch {
		policy, err := catalog.Policy(owner)
		if err != nil || policy.VoidRoute != VoidDispatch || !seen[owner] || !installed[owner] {
			return nil, fmt.Errorf("%w: dispatch provider has no matching installed owner %s", ErrVoidOwnerMisconfigured, owner)
		}
	}
	for owner := range registry.coordinators {
		policy, err := catalog.Policy(owner)
		if err != nil || policy.VoidRoute != VoidOwnRoute || !seen[owner] || !installed[owner] {
			return nil, fmt.Errorf("%w: own-route coordinator has no matching installed owner %s", ErrVoidOwnerMisconfigured, owner)
		}
	}
	return registry, nil
}

// RequireDataValidation closes dispatch until the persisted owner set has been checked.
func (r *VoidOwnerRegistry) RequireDataValidation() {
	if r == nil {
		return
	}
	r.validationMu.Lock()
	r.dataValidated = false
	r.validationMu.Unlock()
}

// CompleteDataValidation opens dispatch only after the database scan succeeds.
func (r *VoidOwnerRegistry) CompleteDataValidation(err error) {
	if r == nil {
		return
	}
	r.validationMu.Lock()
	r.dataValidated = err == nil
	r.validationMu.Unlock()
}

// Ready reports whether persisted owner data passed the startup validation.
func (r *VoidOwnerRegistry) Ready() bool {
	if r == nil {
		return false
	}
	r.validationMu.RLock()
	defer r.validationMu.RUnlock()
	return r.dataValidated
}

// Dispatch enforces the closed catalog before invoking any owner. Own-route owners never reach this callback.
func (r *VoidOwnerRegistry) Dispatch(ctx context.Context, p authz.Principal, owner Owner, id uuid.UUID,
	input VoidInput, meta audit.Entry) (VoidReceipt, error) {
	if r == nil {
		return VoidReceipt{}, ErrVoidOwnerUnavailable
	}
	if !r.Ready() {
		return VoidReceipt{}, ErrVoidOwnerUnavailable
	}
	policy, err := r.catalog.Policy(owner)
	if err != nil {
		return VoidReceipt{}, err
	}
	if policy.VoidRoute != VoidDispatch {
		return VoidReceipt{}, ErrVoidOwnRoute
	}
	provider := r.dispatch[owner]
	if provider == nil {
		return VoidReceipt{}, ErrVoidOwnerUnavailable
	}
	return provider.VoidOperation(ctx, p, id, input, meta)
}

// ValidateDataOwner is called during startup for every owner with persisted operations.
func (r *VoidOwnerRegistry) ValidateDataOwner(owner Owner) error {
	if r == nil {
		return ErrVoidOwnerMisconfigured
	}
	policy, err := r.catalog.Policy(owner)
	if err != nil {
		return err
	}
	if policy.VoidRoute == VoidDispatch && r.dispatch[owner] == nil {
		return fmt.Errorf("%w: missing VoidOwner for data owner %s", ErrVoidOwnerMisconfigured, owner)
	}
	if policy.VoidRoute == VoidOwnRoute {
		coordinator := r.coordinators[owner]
		if coordinator == nil || coordinator.OwnsVoidRoute() != owner {
			return fmt.Errorf("%w: missing own-route coordinator for data owner %s", ErrVoidOwnerMisconfigured, owner)
		}
	}
	return nil
}

func cloneVoidOwners(src map[Owner]VoidOwner) map[Owner]VoidOwner {
	out := make(map[Owner]VoidOwner, len(src))
	for owner, provider := range src {
		out[owner] = provider
	}
	return out
}

func cloneVoidCoordinators(src map[Owner]OwnRouteCoordinator) map[Owner]OwnRouteCoordinator {
	out := make(map[Owner]OwnRouteCoordinator, len(src))
	for owner, provider := range src {
		out[owner] = provider
	}
	return out
}

type OwnerPolicy struct {
	Owner                Owner
	VoidRoute            VoidRoute
	AcceptsAttachments   bool
	AttachmentPermission authz.Permission
}

type ownerKind struct {
	owner Owner
	kind  Kind
}

// OwnerCatalog publishes the approved owner-kind set separately from the subset enabled by
// installed migrations. This prevents a future module's published contract from authorizing SQL.
type OwnerCatalog struct {
	policies map[Owner]OwnerPolicy
	allowed  map[ownerKind]struct{}
	enabled  map[ownerKind]struct{}
}

func DefaultOwnerCatalog() OwnerCatalog {
	policies := map[Owner]OwnerPolicy{
		OwnerCash:    {Owner: OwnerCash, VoidRoute: VoidDispatch, AcceptsAttachments: true, AttachmentPermission: authz.MoneyAccountsManage},
		OwnerLedger:  {Owner: OwnerLedger, VoidRoute: VoidDispatch, AcceptsAttachments: true, AttachmentPermission: authz.PartyFinancesManage},
		OwnerProject: {Owner: OwnerProject, VoidRoute: VoidOwnRoute},
		OwnerQuote:   {Owner: OwnerQuote, VoidRoute: VoidOwnRoute},
	}
	allowed := make(map[ownerKind]struct{})
	add := func(owner Owner, kinds ...Kind) {
		for _, kind := range kinds {
			allowed[ownerKind{owner: owner, kind: kind}] = struct{}{}
		}
	}
	add(OwnerCash, KindOpening, KindDirectIncome, KindDirectExpense, KindTransfer, KindCashCount)
	add(OwnerLedger, KindPartyOpening, KindCustomerReceipt, KindSupplierPurchase, KindSupplierPayment, KindCashPurchase,
		KindSupplierCreditApplication, KindEmployeeCharge, KindEmployeePayment, KindDirectEmployeePayment,
		KindPartnerContribution, KindPartnerWithdrawal)
	add(OwnerProject, KindOngoing, KindProjectAdjustment)
	add(OwnerQuote, KindQuoteApproval)
	enabled := map[ownerKind]struct{}{}
	for key := range allowed {
		if key.owner == OwnerCash {
			enabled[key] = struct{}{}
		}
	}
	return OwnerCatalog{policies: policies, allowed: allowed, enabled: enabled}
}

func (c OwnerCatalog) Supports(owner Owner, kind Kind) bool {
	_, ok := c.allowed[ownerKind{owner: owner, kind: kind}]
	return ok
}

func (c OwnerCatalog) Enabled(owner Owner, kind Kind) bool {
	_, ok := c.enabled[ownerKind{owner: owner, kind: kind}]
	return ok
}

func (c OwnerCatalog) Policy(owner Owner) (OwnerPolicy, error) {
	policy, ok := c.policies[owner]
	if !ok {
		return OwnerPolicy{}, ErrUnknownOwner
	}
	return policy, nil
}
