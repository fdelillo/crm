// Package operation owns the shared identity and closed routing catalog for financial operations.
package operation

import (
	"errors"

	"github.com/fdelillo/crm/internal/authz"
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
