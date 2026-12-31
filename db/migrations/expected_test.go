package migrations_test

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/fdelillo/crm/db/migrations"
)

func TestExpectedVersion(t *testing.T) {
	for _, tc := range []struct {
		fs   fstest.MapFS
		want int64
		bad  bool
	}{
		{fstest.MapFS{}, 0, true},
		{fstest.MapFS{"bad.sql": {Data: nil}}, 0, true},
		{fstest.MapFS{"00002_two.sql": {}, "00001_one.sql": {}, "note.txt": {}}, 2, false},
	} {
		v, err := migrations.ExpectedVersion(tc.fs)
		if (err != nil) != tc.bad || v != tc.want {
			t.Errorf("%v version=%d err=%v", tc.fs, v, err)
		}
	}
}

func TestCashLifecycleCommandKindsAreAllowedByMigration(t *testing.T) {
	sql, err := migrations.FS.ReadFile("00020_cash_lifecycle_commands.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"cash.transfer.create", "cash.opening.create", "money_account.update", "money_account.archive", "money_account.restore"} {
		if strings.Count(string(sql), "'"+kind+"'") != 1 {
			t.Errorf("migration command kind %q should appear exactly once in the up constraint", kind)
		}
	}
	previous, err := migrations.FS.ReadFile("00018_direct_cash_movements.sql")
	if err != nil {
		t.Fatal(err)
	}
	down := strings.SplitN(string(sql), "-- +goose Down", 2)
	if len(down) != 2 {
		t.Fatal("lifecycle migration has no Down section")
	}
	oldKinds := []string{"money_account.create", "operation.void", "cash.income.create", "cash.expense.create"}
	for _, kind := range oldKinds {
		if !strings.Contains(string(previous), "'"+kind+"'") || !strings.Contains(down[1], "'"+kind+"'") {
			t.Errorf("Down must restore 00018 command kind %q", kind)
		}
	}
	for _, kind := range []string{"cash.transfer.create", "cash.opening.create", "money_account.update", "money_account.archive", "money_account.restore"} {
		if strings.Contains(down[1], "'"+kind+"'") {
			t.Errorf("Down must remove lifecycle command kind %q", kind)
		}
	}
	owners, err := os.ReadFile("../../internal/operation/owners.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"KindOpening", "KindTransfer"} {
		if !strings.Contains(string(owners), kind) {
			t.Errorf("operation kind catalog is missing %s", kind)
		}
	}
	base, err := migrations.FS.ReadFile("00016_cash_accounts.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, classification := range []string{"opening", "direct_income", "direct_expense", "internal_transfer"} {
		if !strings.Contains(string(base), "'"+classification+"'") {
			t.Errorf("movement classification constraint is missing %q", classification)
		}
	}
}
