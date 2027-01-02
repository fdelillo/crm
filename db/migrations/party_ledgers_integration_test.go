//go:build integration

package migrations_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/db/migrations"
	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/ledger"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/testsupport/fixture"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3"
)

// T-007-B101: migration 00022 refuses to go down while a company has ledger facts, and keeps them.
func TestMigration00022_DownRefusesLedgerData(t *testing.T) {
	ctx := context.Background()
	migrationDB, err := sql.Open("pgx", pgtest.OwnerURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = migrationDB.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, migrationDB, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	c := fixture.NewCompany(t, pgtest.AppPool(t))
	t.Cleanup(func() {
		// The database is shared by the package: leave no ledger facts behind for the other rollbacks.
		super := pgtest.SuperuserPool(t)
		for _, query := range []string{
			`DELETE FROM app.payment_applications WHERE tenant_id=$1`,
			`DELETE FROM app.supplier_credit_applications WHERE tenant_id=$1`,
			`DELETE FROM app.supplier_payments WHERE tenant_id=$1`,
			`DELETE FROM app.ledger_cost_allocations WHERE tenant_id=$1`,
			`DELETE FROM app.employee_charges WHERE tenant_id=$1`,
			`DELETE FROM app.purchases WHERE tenant_id=$1`,
			`DELETE FROM app.settlement_parts WHERE tenant_id=$1`,
			`DELETE FROM app.customer_receipts WHERE tenant_id=$1`,
			`DELETE FROM app.party_openings WHERE tenant_id=$1`,
			`DELETE FROM app.ledger_entries WHERE tenant_id=$1`,
			`DELETE FROM app.party_ledgers WHERE tenant_id=$1`,
			`DELETE FROM app.operation_commands WHERE tenant_id=$1 AND operation_id IN (SELECT id FROM app.operations WHERE tenant_id=$1 AND owner='ledger')`,
			`DELETE FROM app.operation_voids WHERE tenant_id=$1 AND operation_id IN (SELECT id FROM app.operations WHERE tenant_id=$1 AND owner='ledger')`,
			`DELETE FROM app.operations WHERE tenant_id=$1 AND owner='ledger'`,
		} {
			if _, err := super.Exec(context.Background(), query, c.ID); err != nil {
				t.Error(err)
			}
		}
	})
	count := func() (n int) {
		asCompany(t, c, func(ctx context.Context, tx pgx.Tx) {
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.party_ledgers`).Scan(&n); err != nil {
				t.Fatal(err)
			}
		})
		return n
	}
	before := count()
	if before == 0 {
		t.Fatal("fixture seeded no ledger")
	}
	deleteEmissions(t, c.ID) // migration 00025 has its own guard
	// Migration 00024 refuses to go down while there are supplier facts.
	if _, err := provider.DownTo(ctx, 23); err == nil || !strings.Contains(err.Error(), "while supplier purchase facts exist") {
		t.Fatalf("down to 23 = %v; want the supplier purchase guard", err)
	}
	// Migration 00023 has its own guard: drop the receipt facts so that the rollback reaches 00022.
	super := pgtest.SuperuserPool(t)
	for _, query := range []string{
		`DELETE FROM app.payment_applications WHERE tenant_id=$1`,
		`DELETE FROM app.supplier_credit_applications WHERE tenant_id=$1`,
		`DELETE FROM app.supplier_payments WHERE tenant_id=$1`,
		`DELETE FROM app.ledger_cost_allocations WHERE tenant_id=$1`,
		`DELETE FROM app.employee_charges WHERE tenant_id=$1`,
		`DELETE FROM app.purchases WHERE tenant_id=$1`,
		`DELETE FROM app.ledger_entries WHERE tenant_id=$1 AND kind NOT IN ('party_opening','customer_receipt')`,
		`DELETE FROM app.operation_commands WHERE tenant_id=$1 AND (command_kind LIKE 'supplier.%' OR command_kind LIKE 'employee.%' OR command_kind LIKE 'partner.%' OR operation_id IN (SELECT id FROM app.operations WHERE tenant_id=$1 AND kind NOT IN ('party_opening','customer_receipt') AND owner='ledger'))`,
		`DELETE FROM app.operations WHERE tenant_id=$1 AND owner='ledger' AND kind NOT IN ('party_opening','customer_receipt') AND owner='ledger'`,
		`DELETE FROM app.settlement_parts WHERE tenant_id=$1`,
		`DELETE FROM app.cash_movements WHERE tenant_id=$1 AND classification='customer_receipt'`,
		`DELETE FROM app.ledger_entries WHERE tenant_id=$1 AND kind='customer_receipt'`,
		`DELETE FROM app.customer_receipts WHERE tenant_id=$1`,
		`DELETE FROM app.operation_commands WHERE tenant_id=$1 AND command_kind='customer.receipt.create'`,
		`DELETE FROM app.operations WHERE tenant_id=$1 AND owner='ledger' AND kind='customer_receipt'`,
	} {
		if _, err := super.Exec(ctx, query, c.ID); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		if _, err := provider.Up(context.Background()); err != nil {
			t.Error(err)
		}
	})
	_, err = provider.DownTo(ctx, 21)
	if err == nil || !strings.Contains(err.Error(), "cannot roll back migration 00022") {
		t.Fatalf("down = %v; want the ledger guard", err)
	}
	if after := count(); after != before || !forced(t, "app.party_ledgers") || !forced(t, "app.operations") {
		t.Fatalf("rows %d want %d; RLS must stay forced", after, before)
	}
}

// T-007-B101: migration 00023 can roll back when no customer receipt facts exist.
func TestMigration00023_DownWithoutReceiptFacts(t *testing.T) {
	ctx := context.Background()
	migrationDB, err := sql.Open("pgx", pgtest.OwnerURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = migrationDB.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, migrationDB, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { // the tests that follow need every later migration too
		if _, err := provider.Up(context.Background()); err != nil {
			t.Error(err)
		}
	})
	if _, err := provider.DownTo(ctx, 22); err != nil {
		t.Fatalf("down to 22 without receipt facts: %v", err)
	}
	var exists bool
	if err := migrationDB.QueryRowContext(ctx, `SELECT to_regclass('app.customer_receipts') IS NOT NULL`).Scan(&exists); err != nil || exists {
		t.Fatalf("customer_receipts exists=%v err=%v after Down 00023", exists, err)
	}
	if _, err := provider.UpTo(ctx, 23); err != nil {
		t.Fatalf("restore migration 00023: %v", err)
	}
}

// T-007-B101 (I4): Down 00023 refuses receipt and settlement facts and preserves both rows.
func TestMigration00023_DownRefusesReceiptFacts(t *testing.T) {
	ctx := context.Background()
	migrationDB, err := sql.Open("pgx", pgtest.OwnerURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = migrationDB.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, migrationDB, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { // the tests that follow need every later migration too
		if _, err := provider.Up(context.Background()); err != nil {
			t.Error(err)
		}
	})
	f := e2e.NewWithSeeder(t, pgtest.AppPool(t), app.NewTemplateSeeder(settings.NewTemplateSeeder(clock.Real{}), cash.Seeder{}))
	admin := f.A.Users["admin"]
	customer, err := f.Parties.Create(ctx, admin.Principal, party.NewParty{Name: "Migration guard receipt", Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	cashService := cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
	location, err := time.LoadLocation(f.A.Details.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	today := f.Clock.Now().In(location).Format("2006-01-02")
	account, err := cashService.CreateAccount(ctx, admin.Principal, cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Migration guard account", Type: "bank", Currency: "ARS", OpeningBalance: cash.Money{Currency: "ARS"}, OpeningDate: today}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	receiptService := ledger.NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	receiptService.SetCashPoster(cashService)
	created, err := receiptService.CreateCustomerReceipt(ctx, admin.Principal, ledger.CustomerReceiptCommand{RequestID: uuid.New(), PartyID: customer.ID,
		TotalCents: 10, Currency: "ARS", EffectiveOn: today, Description: "migration guard", ConfirmCredit: true,
		Settlements: []ledger.ReceiptPart{{Medium: "money_account", AccountID: *account.AccountID, CashAmountCents: 10, CashCurrency: "ARS", SettlementAmountCents: 10, SettlementCurrency: "ARS"}}}, audit.Entry{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		super := pgtest.SuperuserPool(t)
		for _, query := range []string{
			`DELETE FROM app.settlement_parts WHERE tenant_id=$1 AND operation_id=$2`,
			`DELETE FROM app.cash_movements WHERE tenant_id=$1 AND operation_id=$2`,
			`DELETE FROM app.ledger_entries WHERE tenant_id=$1 AND operation_id=$2`,
			`DELETE FROM app.customer_receipts WHERE tenant_id=$1 AND operation_id=$2`,
			`DELETE FROM app.operation_commands WHERE tenant_id=$1 AND operation_id=$2`,
			`DELETE FROM app.audit_log WHERE tenant_id=$1 AND target_id=$2`,
			`DELETE FROM app.operations WHERE tenant_id=$1 AND id=$2`,
			`DELETE FROM app.party_ledgers WHERE tenant_id=$1 AND $2::uuid IS NOT NULL`,
		} {
			if _, err := super.Exec(context.Background(), query, admin.Principal.TenantID, created.OperationID); err != nil {
				t.Error(err)
			}
		}
	})
	var receipts, parts int
	if err := f.Runner.InTenantTx(ctx, admin.Principal.TenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.customer_receipts WHERE tenant_id=$1 AND id=$2`, admin.Principal.TenantID, created.ResourceID).Scan(&receipts); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.settlement_parts WHERE tenant_id=$1 AND operation_id=$2`, admin.Principal.TenantID, created.OperationID).Scan(&parts)
	}); err != nil {
		t.Fatal(err)
	}
	if receipts != 1 || parts != 1 {
		t.Fatalf("receipt facts before Down: receipts=%d parts=%d", receipts, parts)
	}
	if _, err := provider.DownTo(ctx, 22); err == nil || !strings.Contains(err.Error(), "cannot roll back migration 00023") {
		t.Fatalf("Down 00023 error=%v, want receipt facts guard", err)
	}
	if !forced(t, "app.customer_receipts") || !forced(t, "app.settlement_parts") || !forced(t, "app.ledger_entries") || !forced(t, "app.operations") {
		t.Fatal("RLS FORCE was not restored after rejected Down 00023")
	}
}

// receiptEmail returns a contact address: a party needs a phone or an email.
func receiptEmail() *string {
	email := uuid.NewString() + "@example.test"
	return &email
}
