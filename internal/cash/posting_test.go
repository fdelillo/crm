package cash

import (
	"errors"
	"testing"

	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/settings"
)

// T-006-B403 (W1–W3, plan DD-12): publishing checks each classification's owner/kind, cash direction,
// required category family, and the category distinction between cash purchases and supplier payments.
func TestPostingClassificationRulesAndCategoryFamilies(t *testing.T) {
	tests := []struct {
		classification string
		owner          operation.Owner
		kind           operation.Kind
		direction      Direction
		category       string
		count          int
	}{
		{"direct_income", operation.OwnerCash, operation.KindDirectIncome, DirectionIn, "company_income", 1},
		{"direct_expense", operation.OwnerCash, operation.KindDirectExpense, DirectionOut, "company_expense", 1},
		{"internal_transfer", operation.OwnerCash, operation.KindTransfer, "", "none", 2},
		{"customer_receipt", operation.OwnerLedger, operation.KindCustomerReceipt, DirectionIn, "customer_receipts", 0},
		{"supplier_payment", operation.OwnerLedger, operation.KindSupplierPayment, DirectionOut, "supplier_payments", 1},
		{"cash_purchase", operation.OwnerLedger, operation.KindCashPurchase, DirectionOut, "company_expense", 1},
		{"employee_payment", operation.OwnerLedger, operation.KindEmployeePayment, DirectionOut, "employee_payments", 1},
		{"direct_employee_payment", operation.OwnerLedger, operation.KindDirectEmployeePayment, DirectionOut, "employee_payments", 1},
		{"partner_contribution", operation.OwnerLedger, operation.KindPartnerContribution, DirectionIn, "partner_contributions", 1},
		{"partner_withdrawal", operation.OwnerLedger, operation.KindPartnerWithdrawal, DirectionOut, "partner_withdrawals", 1},
	}
	for _, tc := range tests {
		t.Run(tc.classification, func(t *testing.T) {
			owner, kind, rule, ok := postingRule(tc.classification)
			if !ok || owner != tc.owner || kind != tc.kind || rule.direction != tc.direction || rule.category != tc.category || rule.count != tc.count {
				t.Fatalf("postingRule = (%q, %q, %+v, %v), want (%q, %q, direction=%q category=%q count=%d)", owner, kind, rule, ok,
					tc.owner, tc.kind, tc.direction, tc.category, tc.count)
			}
		})
	}

	expense := settings.Category{Type: "expense"}
	income := settings.Category{Type: "income"}
	supplierPaymentsKey := settings.SystemKey("supplier_payments")
	supplierPayments := settings.Category{Type: settings.CategoryType("expense"), SystemKey: &supplierPaymentsKey}
	for _, tc := range []struct {
		name           string
		classification string
		category       settings.Category
		wantError      bool
	}{
		{"cash purchase keeps purchase expense", "cash_purchase", expense, false},
		{"cash purchase can retain category archived after owner validation", "cash_purchase", settings.Category{Type: "expense", Archived: true}, false},
		{"cash purchase rejects supplier payments", "cash_purchase", supplierPayments, true},
		{"supplier payment may use supplier payments", "supplier_payment", supplierPayments, false},
		{"supplier payment may use selected expense", "supplier_payment", expense, false},
		{"supplier payment rejects income", "supplier_payment", income, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validatePostingCategory(tc.classification, tc.category)
			if tc.wantError != errors.Is(err, ErrInvalidPosting) {
				t.Fatalf("validatePostingCategory() = %v, wantError=%v", err, tc.wantError)
			}
		})
	}

	// T-006-B403 (W4): the family validator deliberately leaves archive state to the owner boundary.
	archivedExpense := settings.Category{Type: "expense", Archived: true}
	if err := validatePostingCategory("cash_purchase", archivedExpense); err != nil {
		t.Fatalf("archived category after owner validation = %v; want accepted historical reference", err)
	}
}

// T-007-B101 (R4): receipt posting accepts one through twenty distinct account movements.
func TestPostingMovementCountAllowed(t *testing.T) {
	for _, tc := range []struct {
		classification string
		count          int
		want           bool
	}{
		{"customer_receipt", 0, false},
		{"customer_receipt", 1, true},
		{"customer_receipt", 20, true},
		{"customer_receipt", 21, false},
		{"direct_income", 1, true},
		{"direct_income", 2, false},
	} {
		t.Run(tc.classification+"/"+string(rune('0'+tc.count)), func(t *testing.T) {
			if got := postingMovementCountAllowed(tc.classification, tc.count); got != tc.want {
				t.Fatalf("postingMovementCountAllowed(%q, %d) = %v, want %v", tc.classification, tc.count, got, tc.want)
			}
		})
	}
}
