//go:build integration

package ledger

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/google/uuid"
)

type lifecycleRoleRow struct {
	ID        uuid.UUID
	RemovedAt *time.Time
}

func readRoleRowsForLedger(t *testing.T, runner db.TxRunner, tenantID, partyID uuid.UUID) map[string]lifecycleRoleRow {
	t.Helper()
	rows := make(map[string]lifecycleRoleRow)
	err := runner.InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
		result, err := tx.Query(ctx, `SELECT id, role, removed_at FROM app.party_roles WHERE tenant_id=$1 AND party_id=$2`, tenantID, partyID)
		if err != nil {
			return err
		}
		defer result.Close()
		for result.Next() {
			var role string
			var row lifecycleRoleRow
			if err := result.Scan(&row.ID, &role, &row.RemovedAt); err != nil {
				return err
			}
			rows[role] = row
		}
		return result.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// T-007-B103 (FR-001/008/009, ADR-031/045): balances are checked independently
// per currency, and role reactivation keeps the original role row and ledger.
func TestRoleRemovalUsesRealBalancesPerCurrencyAndReactivatesHistory(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	email := "multicurrency-lifecycle@example.test"
	created, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Multicurrency lifecycle", Email: &email,
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(service)
	service.SetCashVoidParticipant(cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock,
		cash.LabelProviders{Parties: f.Parties, Projects: f.Projects}))
	today := companyToday(t, f)

	open := func(currency string, cents int64) uuid.UUID {
		t.Helper()
		result, err := service.CreateOpening(ctx, admin, OpeningCommand{RequestID: uuid.New(), PartyID: created.ID,
			Role: party.RoleCustomer, BalanceCents: cents, Currency: currency, EffectiveOn: today,
			Description: "Lifecycle balance", ConfirmResidual: true}, audit.Entry{})
		if err != nil {
			t.Fatal(err)
		}
		return result.OperationID
	}

	arsOperation := open("ARS", 500)
	usdOperation := open("USD", -500)
	balances, err := service.Summary(ctx, admin.TenantID, created.ID, party.RoleCustomer, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(balances.Balances) != 2 || balances.Balances[0].Balance.AmountCents != 500 || balances.Balances[1].Balance.AmountCents != -500 {
		t.Fatalf("role balances = %+v, want +500 ARS and -500 USD independently", balances.Balances)
	}
	var roleHasBalance *party.RoleHasBalanceError
	if err := f.Parties.RemoveRole(ctx, admin, created.ID, party.RoleCustomer, party.RequestMeta{}); !errors.As(err, &roleHasBalance) {
		t.Fatalf("RemoveRole with globally offsetting currencies = %v, want RoleHasBalanceError", err)
	}
	if len(roleHasBalance.Balances) != 2 {
		t.Fatalf("balance rejection reports %+v, want both currencies", roleHasBalance.Balances)
	}
	if roleHasBalance.Balances[0].Currency != "ARS" || roleHasBalance.Balances[0].AmountCents != 500 ||
		roleHasBalance.Balances[1].Currency != "USD" || roleHasBalance.Balances[1].AmountCents != -500 {
		t.Fatalf("balance rejection reports %+v, want +500 ARS and -500 USD", roleHasBalance.Balances)
	}

	for _, operationID := range []uuid.UUID{arsOperation, usdOperation} {
		if _, err := service.VoidOperation(ctx, admin, operationID, operationVoidInput(), audit.Entry{}); err != nil {
			t.Fatalf("void opening %s: %v", operationID, err)
		}
	}
	rolesBefore := readRoleRowsForLedger(t, f.Runner, admin.TenantID, created.ID)
	roleID := rolesBefore[string(party.RoleCustomer)].ID
	if err := f.Parties.RemoveRole(ctx, admin, created.ID, party.RoleCustomer, party.RequestMeta{}); err != nil {
		t.Fatalf("remove zero-balance role: %v", err)
	}
	if got, err := service.VoidOperation(ctx, admin, arsOperation, operationVoidInput(), audit.Entry{}); err != nil {
		t.Fatalf("repeat void with removed role: %v", err)
	} else if got.OperationID == nil || *got.OperationID != arsOperation {
		t.Fatalf("void receipt operation = %s, want %s", got.OperationID, arsOperation)
	}
	if _, err := f.Parties.AssignRole(ctx, admin, created.ID, party.RoleCustomer, party.RoleData{}, party.RequestMeta{}); err != nil {
		t.Fatalf("reactivate customer role: %v", err)
	}
	rolesAfter := readRoleRowsForLedger(t, f.Runner, admin.TenantID, created.ID)
	if rolesAfter[string(party.RoleCustomer)].ID != roleID || rolesAfter[string(party.RoleCustomer)].RemovedAt != nil {
		t.Fatalf("reactivated role row = %+v, want original id %s and active", rolesAfter[string(party.RoleCustomer)], roleID)
	}
	page, err := service.Entries(ctx, admin.TenantID, created.ID, party.RoleCustomer, EntryFilter{Currency: "ARS", Status: "all", Limit: 20})
	if err != nil || len(page.Items) != 1 || page.Items[0].Void == nil || page.CurrentBalance.AmountCents != 0 {
		t.Fatalf("reactivated history = %+v, err=%v, want the voided ARS entry and zero balance", page, err)
	}
}

// T-007-B103 (FR-001/008/009, ADR-031/045): a role can be removed when its
// active entries net to zero in each currency; an active operation can then be
// voided while the role is retired, and reactivation keeps the same ledger.
func TestRetiredRoleAllowsVoidingAnActiveNetZeroOperation(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	email := "retired-void@example.test"
	created, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Retired void customer", Email: &email,
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(service)
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock,
		cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	service.SetCashPoster(cashService)
	service.SetCashVoidParticipant(cashService)
	today := companyToday(t, f)
	opening, err := service.CreateOpening(ctx, admin.Principal, OpeningCommand{RequestID: uuid.New(), PartyID: created.ID,
		Role: party.RoleCustomer, BalanceCents: 100, Currency: "ARS", EffectiveOn: today,
		Description: "Net-zero starting balance", ConfirmResidual: true}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Retired void account",
		Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := service.CreateCustomerReceipt(ctx, admin.Principal, CustomerReceiptCommand{RequestID: uuid.New(), PartyID: created.ID,
		TotalCents: 100, Currency: "ARS", EffectiveOn: today, Description: "Balances opening", ConfirmCredit: true,
		Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID, CashAmountCents: 100, CashCurrency: "ARS",
			SettlementAmountCents: 100, SettlementCurrency: "ARS", SettlementAmountProvided: true}}}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	page, err := service.Entries(ctx, admin.Principal.TenantID, created.ID, party.RoleCustomer, EntryFilter{Currency: "ARS", Status: "active", Limit: 20})
	if err != nil || len(page.Items) != 2 || page.CurrentBalance.AmountCents != 0 {
		t.Fatalf("before removal history=%+v err=%v, want two active entries and zero ARS balance", page, err)
	}
	roleID := readRoleRowsForLedger(t, f.Runner, admin.Principal.TenantID, created.ID)[string(party.RoleCustomer)].ID
	if err := f.Parties.RemoveRole(ctx, admin.Principal, created.ID, party.RoleCustomer, party.RequestMeta{}); err != nil {
		t.Fatalf("remove role with net-zero active entries: %v", err)
	}
	if _, err := service.VoidOperation(ctx, admin.Principal, receipt.OperationID, operationVoidInput(), audit.Entry{}); err != nil {
		t.Fatalf("new void of active receipt with role retired: %v", err)
	}
	if _, err := f.Parties.AssignRole(ctx, admin.Principal, created.ID, party.RoleCustomer, party.RoleData{}, party.RequestMeta{}); err != nil {
		t.Fatalf("reactivate role after void: %v", err)
	}
	if rows := readRoleRowsForLedger(t, f.Runner, admin.Principal.TenantID, created.ID); rows[string(party.RoleCustomer)].ID != roleID || rows[string(party.RoleCustomer)].RemovedAt != nil {
		t.Fatalf("reactivated role = %+v, want original role id %s active", rows[string(party.RoleCustomer)], roleID)
	}
	page, err = service.Entries(ctx, admin.Principal.TenantID, created.ID, party.RoleCustomer, EntryFilter{Currency: "ARS", Status: "all", Limit: 20})
	if err != nil || len(page.Items) != 2 || page.CurrentBalance.AmountCents != 100 {
		t.Fatalf("after reactivation history=%+v err=%v, want opening +100 ARS and voided receipt", page, err)
	}
	var foundOpening, foundVoidedReceipt bool
	for _, item := range page.Items {
		foundOpening = foundOpening || item.SourceID == opening.ResourceID
		foundVoidedReceipt = foundVoidedReceipt || (item.SourceID == receipt.ResourceID && item.Void != nil)
	}
	if !foundOpening || !foundVoidedReceipt {
		t.Fatalf("history items=%+v, want opening %s and newly voided receipt %s", page.Items, opening.ResourceID, receipt.ResourceID)
	}
}

// T-007-B103 (FR-008/009, ADR-031/045): archiving a third party does not block
// the corrective void of its existing customer ledger operation.
func TestArchivedPartyLedgerHistoryCanBeVoided(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	email := "archived-ledger@example.test"
	created, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Archived ledger customer", Email: &email,
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(service)
	service.SetCashVoidParticipant(cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock,
		cash.LabelProviders{Parties: f.Parties, Projects: f.Projects}))
	opening, err := service.CreateOpening(ctx, admin, OpeningCommand{RequestID: uuid.New(), PartyID: created.ID,
		Role: party.RoleCustomer, BalanceCents: 125, Currency: "ARS", EffectiveOn: companyToday(t, f),
		Description: "Before archive", ConfirmResidual: true}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Parties.Archive(ctx, admin, created.ID, party.RequestMeta{}); err != nil {
		t.Fatalf("archive party: %v", err)
	}
	if _, err := service.VoidOperation(ctx, admin, opening.OperationID, operationVoidInput(), audit.Entry{}); err != nil {
		t.Fatalf("void opening with archived party: %v", err)
	}
	page, err := service.Entries(ctx, admin.TenantID, created.ID, party.RoleCustomer, EntryFilter{Currency: "ARS", Status: "all", Limit: 20})
	if err != nil || len(page.Items) != 1 || page.Items[0].Void == nil || page.CurrentBalance.AmountCents != 0 {
		t.Fatalf("archived party history = %+v, err=%v, want readable voided entry and zero balance", page, err)
	}
}

// T-007-B103 (FR-008/009, ADR-031/045): RemoveRole and a real receipt serialize on the
// customer role mutex.
func TestRoleRemovalSerializesWithReceipt(t *testing.T) {
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"]
	email := "role-race@example.test"
	created, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Role race customer", Email: &email,
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(service)
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock,
		cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	service.SetCashPoster(cashService)
	service.SetCashVoidParticipant(cashService)
	today := companyToday(t, f)
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Role race account",
		Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	command := CustomerReceiptCommand{RequestID: uuid.New(), PartyID: created.ID, TotalCents: 100, Currency: "ARS", EffectiveOn: today,
		Description: "Race receipt", ConfirmCredit: true, Settlements: []ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID,
			CashAmountCents: 100, CashCurrency: "ARS", SettlementAmountCents: 100, SettlementCurrency: "ARS", SettlementAmountProvided: true}}}

	start := make(chan struct{})
	receiptResult := make(chan struct {
		result CommandReceipt
		err    error
	}, 1)
	removeResult := make(chan error, 1)
	go func() {
		<-start
		result, err := service.CreateCustomerReceipt(ctx, admin.Principal, command, audit.Entry{})
		receiptResult <- struct {
			result CommandReceipt
			err    error
		}{result: result, err: err}
	}()
	go func() {
		<-start
		removeResult <- f.Parties.RemoveRole(ctx, admin.Principal, created.ID, party.RoleCustomer, party.RequestMeta{})
	}()
	close(start)
	receipt := <-receiptResult
	removeErr := <-removeResult
	if receipt.err != nil {
		if !errors.Is(receipt.err, ErrRoleUnavailable) || removeErr != nil {
			t.Fatalf("receipt err=%v, remove err=%v; want retired-role rejection after successful remove", receipt.err, removeErr)
		}
		if _, err := f.Parties.AssignRole(ctx, admin.Principal, created.ID, party.RoleCustomer, party.RoleData{}, party.RequestMeta{}); err != nil {
			t.Fatalf("reactivate after remove won the race: %v", err)
		}
		return
	}
	var hasBalance *party.RoleHasBalanceError
	if !errors.As(removeErr, &hasBalance) {
		t.Fatalf("receipt won but RemoveRole error=%v, want balance rejection", removeErr)
	}
}

// hookedRoles runs a hook around the first role lock that a ledger transaction takes.
type hookedRoles struct {
	RoleLocker
	once          sync.Once
	before, after func(context.Context, db.Tx) error
}

func (r *hookedRoles) LockRoleReferenceInTx(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID, role party.Role) (party.RoleReference, error) {
	var ref party.RoleReference
	var err error
	first := false
	r.once.Do(func() {
		first = true
		if r.before != nil {
			if err = r.before(ctx, tx); err != nil {
				return
			}
		}
		if ref, err = r.RoleLocker.LockRoleReferenceInTx(ctx, tx, tenantID, partyID, role); err == nil && r.after != nil {
			err = r.after(ctx, tx)
		}
	})
	if first {
		return ref, err
	}
	return r.RoleLocker.LockRoleReferenceInTx(ctx, tx, tenantID, partyID, role)
}

// receiptWithRoleBalance leaves a customer with one active receipt, so a non-zero balance.
func receiptWithRoleBalance(t *testing.T) (*e2e.Scenario, *Service, *cash.Service, party.Party, CommandReceipt) {
	t.Helper()
	f := newReceiptScenario(t)
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	email := "role-void@example.test"
	created, err := f.Parties.Create(ctx, admin, party.NewParty{Name: "Role void customer", Email: &email,
		Roles: []party.Role{party.RoleCustomer, party.RoleSupplier}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock,
		cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	service := NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	f.Parties.SetRoleBalances(service)
	service.SetCashPoster(cashService)
	service.SetCashVoidParticipant(cashService)
	today := companyToday(t, f)
	account, err := cashService.CreateAccount(ctx, admin, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Role void account",
		Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := service.CreateCustomerReceipt(ctx, admin, CustomerReceiptCommand{RequestID: uuid.New(), PartyID: created.ID, TotalCents: 100,
		Currency: "ARS", EffectiveOn: today, Description: "Receipt to void", ConfirmCredit: true, Settlements: []ReceiptPart{{Medium: "money_account",
			AccountID: *account.AccountID, CashAmountCents: 100, CashCurrency: "ARS", SettlementAmountCents: 100, SettlementCurrency: "ARS", SettlementAmountProvided: true}}}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	return f, service, cashService, created, receipt
}

// T-007-B103 (INV-9): a removal that starts while a void holds the role waits for it, and
// then sees the zero balance that the void committed.
func TestRoleRemovalWaitsForTheVoidInFlight(t *testing.T) {
	f, service, cashService, created, receipt := receiptWithRoleBalance(t)
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	watch := ledgerMonitor(t)
	removed := make(chan struct{})
	var removeErr error
	started := false
	roles := &hookedRoles{RoleLocker: f.Parties, after: func(ctx context.Context, tx db.Tx) error {
		var pid int32
		if err := tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
			return err
		}
		started = true
		go func() {
			removeErr = f.Parties.RemoveRole(context.Background(), admin, created.ID, party.RoleCustomer, party.RequestMeta{})
			close(removed)
		}()
		_, err := waitLedgerBlockedBy(t, watch, pid, removed)
		return err
	}}
	voiding := NewService(f.Runner, audit.NewRecorder(), roles, f.Companies, f.Users, f.Clock)
	voiding.SetCashVoidParticipant(cashService)
	_, voidErr := voiding.VoidOperation(ctx, admin, receipt.OperationID, operationVoidInput(), audit.Entry{})
	if started {
		<-removed
	}
	if voidErr != nil || !started || removeErr != nil {
		t.Fatalf("void=%v removal started=%t error=%v; want both to succeed in order", voidErr, started, removeErr)
	}
	page, err := service.Entries(ctx, admin.TenantID, created.ID, party.RoleCustomer, EntryFilter{Currency: "ARS", Status: "all", Limit: 20})
	if err != nil || len(page.Items) != 1 || page.Items[0].Void == nil || page.CurrentBalance.AmountCents != 0 {
		t.Fatalf("history after the race=%+v err=%v, want one voided receipt", page, err)
	}
}

// T-007-B103 (INV-9): a removal that comes before the void is rejected by the balance.
func TestRoleRemovalBeforeTheVoidIsRejected(t *testing.T) {
	f, service, _, created, receipt := receiptWithRoleBalance(t)
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	var hasBalance *party.RoleHasBalanceError
	if err := f.Parties.RemoveRole(ctx, admin, created.ID, party.RoleCustomer, party.RequestMeta{}); !errors.As(err, &hasBalance) {
		t.Fatalf("removal before the void = %v, want balance rejection", err)
	}
	if _, err := service.VoidOperation(ctx, admin, receipt.OperationID, operationVoidInput(), audit.Entry{}); err != nil {
		t.Fatal(err)
	}
}

// T-007-B102 (INV-9): a void that commits while the detail waits for the role lock is seen
// as a whole: the tombstone and the balance agree.
func TestOperationDetailSeesAVoidCommittedBeforeItsLock(t *testing.T) {
	f, service, cashService, _, receipt := receiptWithRoleBalance(t)
	ctx := context.Background()
	admin := f.A.Users["admin"].Principal
	roles := &hookedRoles{RoleLocker: f.Parties, before: func(context.Context, db.Tx) error {
		_, err := service.VoidOperation(context.Background(), admin, receipt.OperationID, operationVoidInput(), audit.Entry{})
		return err
	}}
	reader := NewService(f.Runner, audit.NewRecorder(), roles, f.Companies, f.Users, f.Clock)
	reader.SetCashVoidParticipant(cashService)
	got, err := reader.GetLedgerOperation(ctx, admin, receipt.OperationID)
	if err != nil || got.Void == nil || len(got.Entries) != 1 || got.Entries[0].Void == nil || got.Entries[0].RunningBalance.AmountCents != 0 {
		t.Fatalf("detail=%+v err=%v, want the voided operation with a zero balance", got, err)
	}
}

func companyToday(t *testing.T, f *e2e.Scenario) string {
	t.Helper()
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	return f.Clock.Now().In(location).Format("2006-01-02")
}
