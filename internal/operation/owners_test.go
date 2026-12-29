package operation

import "testing"

// T-006-B101 (A13, DD-12): the catalog publishes every approved owner-kind pair while
// the database migration can still enable only the cash pairs.
func TestOwnerCatalogPublishesApprovedKindsWithoutEnablingThem(t *testing.T) {
	catalog := DefaultOwnerCatalog()
	want := map[Owner][]Kind{
		OwnerCash:    {KindOpening, KindDirectIncome, KindDirectExpense, KindTransfer, KindCashCount},
		OwnerLedger:  {KindPartyOpening, KindCustomerReceipt, KindSupplierPurchase, KindSupplierPayment, KindCashPurchase, KindSupplierCreditApplication, KindEmployeeCharge, KindEmployeePayment, KindDirectEmployeePayment, KindPartnerContribution, KindPartnerWithdrawal},
		OwnerProject: {KindOngoing, KindProjectAdjustment},
		OwnerQuote:   {KindQuoteApproval},
	}
	for owner, kinds := range want {
		for _, kind := range kinds {
			if !catalog.Supports(owner, kind) {
				t.Errorf("catalog does not publish %s/%s", owner, kind)
			}
		}
	}
	if catalog.Enabled(OwnerLedger, KindCustomerReceipt) {
		t.Fatal("catalog publication must not enable a database owner-kind pair")
	}
	if !catalog.Enabled(OwnerCash, KindOpening) || !catalog.Enabled(OwnerCash, KindCashCount) {
		t.Fatal("cash pairs must be enabled")
	}
	if catalog.Supports(Owner("unknown"), Kind("unknown")) {
		t.Fatal("unknown owner-kind pair was accepted")
	}
}

// T-006-B101 (A13, DD-12): only cash and ledger route through the common void dispatcher.
func TestOwnerPoliciesKeepDispatchAndCapabilityClosed(t *testing.T) {
	catalog := DefaultOwnerCatalog()
	cases := []struct {
		owner       Owner
		voidRoute   VoidRoute
		attachments bool
		permission  string
	}{
		{OwnerCash, VoidDispatch, true, "money_accounts.manage"},
		{OwnerLedger, VoidDispatch, true, "party_finances.manage"},
		{OwnerProject, VoidOwnRoute, false, ""},
		{OwnerQuote, VoidOwnRoute, false, ""},
	}
	for _, tc := range cases {
		policy, err := catalog.Policy(tc.owner)
		if err != nil {
			t.Fatalf("Policy(%s): %v", tc.owner, err)
		}
		if policy.VoidRoute != tc.voidRoute || policy.AcceptsAttachments != tc.attachments || string(policy.AttachmentPermission) != tc.permission {
			t.Errorf("Policy(%s) = %+v", tc.owner, policy)
		}
	}
	if _, err := catalog.Policy(Owner("unknown")); err == nil {
		t.Fatal("unknown owner must fail closed")
	}
}
