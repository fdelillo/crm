package operation

import (
	"context"
	"errors"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

type fakeVoidOwner struct{ calls int }

func (f *fakeVoidOwner) VoidOperation(_ context.Context, _ authz.Principal, id uuid.UUID, input VoidInput, _ audit.Entry) (VoidReceipt, error) {
	f.calls++
	return VoidReceipt{RequestID: input.RequestID, OperationID: &id, AccountRevisions: []CommandRevision{}, Warnings: []string{}}, nil
}

type fakeOwnRouteCoordinator struct{ owner Owner }

func (f fakeOwnRouteCoordinator) OwnsVoidRoute() Owner { return f.owner }

type fakeReconciliations struct{ available bool }

func (f fakeReconciliations) Available() bool { return f.available }
func (fakeReconciliations) ReleaseCashMatchesInTx(context.Context, db.Tx, authz.Principal, []uuid.UUID, uuid.UUID) error {
	return nil
}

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

// T-006-B404 (DD-8/DD-12): installed owners must have the coordinator matching their closed route.
func TestVoidOwnerRegistryFailsClosedForInstalledDataWithoutCoordinator(t *testing.T) {
	catalog := DefaultOwnerCatalog()
	dispatch := &fakeVoidOwner{}
	cases := []struct {
		name          string
		owners        map[Owner]VoidOwner
		coordinators  map[Owner]OwnRouteCoordinator
		installations []OwnerInstallation
	}{
		{name: "dispatch owner missing provider", installations: []OwnerInstallation{{Owner: OwnerLedger, Installed: true}}},
		{name: "data without installed owner", installations: []OwnerInstallation{{Owner: OwnerLedger, HasData: true}}},
		{name: "own route missing coordinator", installations: []OwnerInstallation{{Owner: OwnerProject, Installed: true}}},
		{name: "mismatched own route coordinator", coordinators: map[Owner]OwnRouteCoordinator{OwnerProject: fakeOwnRouteCoordinator{owner: OwnerQuote}}, installations: []OwnerInstallation{{Owner: OwnerProject, Installed: true}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewVoidOwnerRegistry(catalog, tc.owners, tc.coordinators, tc.installations); !errors.Is(err, ErrVoidOwnerMisconfigured) {
				t.Fatalf("registry error = %v, want fail-closed misconfiguration", err)
			}
		})
	}
	registry, err := NewVoidOwnerRegistry(catalog, map[Owner]VoidOwner{OwnerLedger: dispatch}, nil,
		[]OwnerInstallation{{Owner: OwnerLedger, Installed: true, HasData: true}, {Owner: OwnerProject}, {Owner: OwnerQuote}})
	if err != nil {
		t.Fatalf("valid installed ledger registry: %v", err)
	}
	if _, err := NewVoidOwnerRegistry(catalog, nil, nil, []OwnerInstallation{{Owner: Owner("unknown"), Installed: true}}); !errors.Is(err, ErrUnknownOwner) {
		t.Fatalf("unknown installation state error = %v", err)
	}
	neverInstalled, err := NewVoidOwnerRegistry(catalog, map[Owner]VoidOwner{OwnerCash: &fakeVoidOwner{}}, nil,
		[]OwnerInstallation{{Owner: OwnerCash, Installed: true}, {Owner: OwnerLedger}, {Owner: OwnerProject}, {Owner: OwnerQuote}})
	if err != nil {
		t.Fatalf("never-installed registry: %v", err)
	}
	if err := neverInstalled.ValidateDataOwner(OwnerLedger); !errors.Is(err, ErrVoidOwnerMisconfigured) {
		t.Fatalf("persisted ledger data without adapter = %v; want startup failure", err)
	}
	if _, err := NewVoidOwnerRegistry(catalog, map[Owner]VoidOwner{OwnerLedger: dispatch}, nil,
		[]OwnerInstallation{{Owner: OwnerLedger}}); !errors.Is(err, ErrVoidOwnerMisconfigured) {
		t.Fatalf("provider registered for uninstalled owner = %v; want fail closed", err)
	}
	if _, err := NewVoidOwnerRegistry(catalog, nil,
		map[Owner]OwnRouteCoordinator{OwnerProject: fakeOwnRouteCoordinator{owner: OwnerProject}},
		[]OwnerInstallation{{Owner: OwnerProject, Installed: true}}); err != nil {
		t.Fatalf("valid project own-route coordinator: %v", err)
	}
	if _, err := registry.Dispatch(context.Background(), authz.Principal{}, OwnerLedger, uuid.New(), VoidInput{RequestID: uuid.New()}, audit.Entry{}); err != nil || dispatch.calls != 1 {
		t.Fatalf("ledger dispatch calls=%d err=%v; want one call", dispatch.calls, err)
	}
}

// T-006-B401 (V9): own-route project/quote operations return 409 before an external VoidOwner can run.
func TestVoidOwnerRegistryRejectsProjectAndQuoteBeforeDispatch(t *testing.T) {
	fake := &fakeVoidOwner{}
	registry, err := NewVoidOwnerRegistry(DefaultOwnerCatalog(),
		map[Owner]VoidOwner{OwnerLedger: fake}, nil,
		[]OwnerInstallation{{Owner: OwnerLedger, Installed: true}, {Owner: OwnerProject}, {Owner: OwnerQuote}})
	if err != nil {
		t.Fatal(err)
	}
	for _, owner := range []Owner{OwnerProject, OwnerQuote} {
		for _, alreadyVoided := range []bool{false, true} {
			if _, err := registry.Dispatch(context.Background(), authz.Principal{}, owner, uuid.New(), VoidInput{RequestID: uuid.New()}, audit.Entry{}); !errors.Is(err, ErrVoidOwnRoute) {
				t.Errorf("Dispatch(%s, alreadyVoided=%v) error = %v, want own-route conflict", owner, alreadyVoided, err)
			}
		}
	}
	if fake.calls != 0 {
		t.Fatalf("dispatch fake called %d times for own-route owners; want 0", fake.calls)
	}
}

// T-006-B404 (DD-8/DD-12): a failed or pending persisted-owner scan keeps dispatch unavailable.
func TestVoidOwnerRegistryDataValidationGate(t *testing.T) {
	fake := &fakeVoidOwner{}
	registry, err := NewVoidOwnerRegistry(DefaultOwnerCatalog(), map[Owner]VoidOwner{OwnerLedger: fake}, nil,
		[]OwnerInstallation{{Owner: OwnerLedger, Installed: true}, {Owner: OwnerProject}, {Owner: OwnerQuote}})
	if err != nil {
		t.Fatal(err)
	}
	principal := authz.Principal{Role: authz.RoleAdmin}
	input := VoidInput{RequestID: uuid.New()}
	registry.RequireDataValidation()
	if registry.Ready() {
		t.Fatal("registry ready before persisted-owner validation")
	}
	if _, err := registry.Dispatch(context.Background(), principal, OwnerLedger, uuid.New(), input, audit.Entry{}); !errors.Is(err, ErrVoidOwnerUnavailable) {
		t.Fatalf("pending validation dispatch error = %v, want unavailable", err)
	}
	registry.CompleteDataValidation(db.ErrUnavailable)
	if registry.Ready() {
		t.Fatal("registry became ready after failed data validation")
	}
	if _, err := registry.Dispatch(context.Background(), principal, OwnerLedger, uuid.New(), input, audit.Entry{}); !errors.Is(err, ErrVoidOwnerUnavailable) {
		t.Fatalf("failed validation dispatch error = %v, want unavailable", err)
	}
	registry.CompleteDataValidation(nil)
	if !registry.Ready() {
		t.Fatal("registry did not become ready after successful data validation")
	}
	if _, err := registry.Dispatch(context.Background(), principal, OwnerLedger, uuid.New(), input, audit.Entry{}); err != nil {
		t.Fatalf("validated dispatch error = %v", err)
	}
	if fake.calls != 1 {
		t.Fatalf("owner calls = %d after gate transitions, want 1", fake.calls)
	}
}

// T-006-B404 (DD-8): NeverInstalled is safe only without reconciliation data and fails closed otherwise.
func TestNeverInstalledReconciliationsFailsClosedWhenDataExists(t *testing.T) {
	never := NeverInstalled{}
	if never.Available() {
		t.Fatal("NeverInstalled reports an available participant")
	}
	if err := RequireReconciliations(false, never); err != nil {
		t.Fatalf("absent reconciliation module: %v", err)
	}
	if err := RequireReconciliations(true, never); !errors.Is(err, ErrReconciliationUnavailable) {
		t.Fatalf("reconciliation data without adapter = %v, want unavailable", err)
	}
	if err := RequireReconciliations(true, nil); !errors.Is(err, ErrReconciliationUnavailable) {
		t.Fatalf("reconciliation data without provider = %v, want unavailable", err)
	}
	if err := RequireReconciliations(true, fakeReconciliations{available: true}); err != nil {
		t.Fatalf("installed reconciliation participant: %v", err)
	}
}
