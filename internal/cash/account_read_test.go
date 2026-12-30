package cash

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/operation"
	"github.com/google/uuid"
)

func TestOpeningValidityErrorPreservesIntegrityClassification(t *testing.T) {
	err := openingValidityError(errors.Join(errors.New("lookup failed"), operation.ErrIntegrity))
	if !errors.Is(err, ErrOpeningIntegrity) {
		t.Fatalf("opening validity error = %v; want ErrOpeningIntegrity", err)
	}
	if !errors.Is(err, operation.ErrIntegrity) {
		t.Fatalf("opening validity error = %v; want underlying operation.ErrIntegrity", err)
	}
}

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
	want := []string{"id", "name", "type", "currency", "system_key", "opening_date", "current_opening", "revision", "activity_revision", "archived", "balance", "created_at", "updated_at"}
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
	if got["current_opening"] != nil {
		t.Fatalf("current_opening = %v; want null without a live opening", got["current_opening"])
	}
}

// T-006-B105 (A14, A19): the current opening is an explicit nullable contract field.
func TestMoneyAccountDTOEmitsCurrentOpening(t *testing.T) {
	operationID := uuid.New()
	account := accountDTO(AccountSnapshot{ID: uuid.New(), Currency: CurrencyUSD}, Money{Currency: "USD"})
	account.CurrentOpening = &CurrentOpening{OperationID: operationID, EffectiveOn: "2026-12-28", Balance: Money{AmountCents: -25, Currency: "USD"}}
	encoded, err := json.Marshal(account)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	opening := got["current_opening"].(map[string]any)
	if opening["operation_id"] != operationID.String() || opening["effective_on"] != "2026-12-28" || opening["balance"].(map[string]any)["amount_cents"] != float64(-25) {
		t.Fatalf("current_opening = %#v", opening)
	}
}

func TestCashMovementDTOEmitsNullPartyAndEmptyAllocations(t *testing.T) {
	movement := CashMovement{ID: uuid.New(), OperationID: uuid.New(), Party: nil, Allocations: []Allocation{},
		Amount: Money{AmountCents: 10, Currency: "ARS"}, RunningBalance: Money{AmountCents: 10, Currency: "ARS"}}
	encoded, err := json.Marshal(movement)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	want := []string{"id", "operation_id", "account", "direction", "amount", "effective_on", "created_at", "classification", "category", "party_id", "party", "project_id", "description", "allocations", "author", "void", "running_balance"}
	keys := make([]string, 0, len(got))
	for key := range got {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	slices.Sort(want)
	if !reflect.DeepEqual(keys, want) || string(got["party"]) != "null" || string(got["allocations"]) != "[]" {
		t.Fatalf("movement fields=%v party=%s allocations=%s; want contract keys, null, []", keys, got["party"], got["allocations"])
	}
}
