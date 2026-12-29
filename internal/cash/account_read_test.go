package cash

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
)

func stringPointer(value string) *string { return &value }

// T-006-B101 (A12, Q2): a single-account response exposes derived balance and public metadata only.
func TestMoneyAccountDTOContainsOnlyContractFields(t *testing.T) {
	id := uuid.New()
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	account := accountDTO(AccountSnapshot{ID: id, Name: "Banco", Type: AccountBank, Currency: CurrencyUSD,
		SystemKey: stringPointer("default_cash"), Revision: 1, ActivityRevision: 2, CreatedAt: now, UpdatedAt: now},
		Money{AmountCents: -150, Currency: string(CurrencyUSD)})
	encoded, err := json.Marshal(account)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	want := []string{"id", "name", "type", "currency", "system_key", "opening_date", "revision", "activity_revision", "archived", "balance", "created_at", "updated_at"}
	keys := make([]string, 0, len(got))
	for key := range got {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	slices.Sort(want)
	if !reflect.DeepEqual(keys, want) {
		t.Fatalf("account fields = %v; want %v", keys, want)
	}
	if got["balance"].(map[string]any)["amount_cents"] != float64(-150) {
		t.Fatalf("balance = %v; want signed USD amount", got["balance"])
	}
}
