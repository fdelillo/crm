package ledger

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// T-007-B201 (S2–S3): purchase allocations preserve exact original-currency costs.
func TestCalculatePurchaseAllocations(t *testing.T) {
	projectA, projectB := uuid.New(), uuid.New()
	tests := []struct {
		name  string
		total int64
		items []PurchaseAllocationInput
		want  []int64
		valid bool
	}{
		{name: "percentage rounding excess rejected", total: 101, items: []PurchaseAllocationInput{{ProjectID: projectA, Mode: "percentage", BasisPoints: 5000}, {ProjectID: projectB, Mode: "percentage", BasisPoints: 5000}}, valid: false},
		{name: "exact amounts", total: 101, items: []PurchaseAllocationInput{{ProjectID: projectA, Mode: "amount", AmountCents: 51}, {ProjectID: projectB, Mode: "amount", AmountCents: 50}}, want: []int64{51, 50}, valid: true},
		{name: "rounded zero rejected", total: 1, items: []PurchaseAllocationInput{{ProjectID: projectA, Mode: "percentage", BasisPoints: 1}}, valid: false},
		{name: "excess after rounding rejected", total: 101, items: []PurchaseAllocationInput{{ProjectID: projectA, Mode: "percentage", BasisPoints: 5000}, {ProjectID: projectB, Mode: "percentage", BasisPoints: 5000}, {ProjectID: uuid.New(), Mode: "amount", AmountCents: 1}}, valid: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calculatePurchaseAllocations(tt.total, tt.items)
			if (err == nil) != tt.valid {
				t.Fatalf("error = %v, valid %v", err, tt.valid)
			}
			if tt.valid && len(got) != len(tt.want) {
				t.Fatalf("got %d allocations, want %d", len(got), len(tt.want))
			}
			for i := range tt.want {
				if got[i].AmountCents != tt.want[i] {
					t.Errorf("allocation[%d] = %d, want %d", i, got[i].AmountCents, tt.want[i])
				}
			}
		})
	}
}

func TestPurchaseQueriesUsePortsAndBulkPageReads(t *testing.T) {
	queries, err := os.ReadFile("store/queries.sql")
	if err != nil {
		t.Fatal(err)
	}
	text := string(queries)
	listStart := strings.Index(text, "-- name: ListPurchases :many")
	listEnd := strings.Index(text[listStart+1:], "-- name:") + listStart + 1
	if listStart < 0 || listEnd <= listStart {
		t.Fatal("ListPurchases query not found")
	}
	listQuery := text[listStart:listEnd]
	if strings.Contains(listQuery, "operation_voids") {
		t.Fatal("ledger list query must obtain validity through the operation module")
	}
	if !strings.Contains(text, "-- name: ListPurchaseAllocationsByPurchaseIDs :many") {
		t.Fatal("purchase pages need one grouped allocation query")
	}
}

func TestPurchaseEffectiveDateRange(t *testing.T) {
	for _, tc := range []struct {
		date string
		want bool
	}{
		{"2026-12-31", true},
		{"2027-01-01", true},
		{"2027-01-02", true},
		{"2027-01-03", false},
		{"not-a-date", false},
	} {
		t.Run(tc.date, func(t *testing.T) {
			if got := purchaseEffectiveDateAllowed(tc.date, "2027-01-02"); got != tc.want {
				t.Fatalf("purchaseEffectiveDateAllowed(%q) = %v, want %v", tc.date, got, tc.want)
			}
		})
	}
}

func TestPurchaseRequestRejectsNullAllocationCurrency(t *testing.T) {
	var request purchaseRequest
	err := json.Unmarshal([]byte(`{"request_id":"0ef3bd8e-e902-4e14-9732-c47e5d9a81a7","supplier_id":"0ef3bd8e-e902-4e14-9732-c47e5d9a81a8","effective_on":"2027-01-01","purchase":{"amount":{"amount_cents":1,"currency":"ARS"},"category_id":"0ef3bd8e-e902-4e14-9732-c47e5d9a81a9","description":"Compra","allocations":[{"project_id":"0ef3bd8e-e902-4e14-9732-c47e5d9a81aa","amount":{"amount_cents":1,"currency":null}}]}}`), &request)
	if err != nil {
		t.Fatal(err)
	}
	if !request.Malformed {
		t.Fatal("null allocation amount currency must be marked malformed")
	}
}

func TestPurchaseRequestRejectsMissingAllocationCurrency(t *testing.T) {
	var request purchaseRequest
	err := json.Unmarshal([]byte(`{"request_id":"0ef3bd8e-e902-4e14-9732-c47e5d9a81a7","supplier_id":"0ef3bd8e-e902-4e14-9732-c47e5d9a81a8","effective_on":"2027-01-01","purchase":{"amount":{"amount_cents":1,"currency":"ARS"},"category_id":"0ef3bd8e-e902-4e14-9732-c47e5d9a81a9","description":"Compra","allocations":[{"project_id":"0ef3bd8e-e902-4e14-9732-c47e5d9a81aa","amount":{"amount_cents":1}}]}}`), &request)
	if err != nil {
		t.Fatal(err)
	}
	if !request.Malformed {
		t.Fatal("missing allocation amount currency must be marked malformed")
	}
}

func TestPurchaseRequestRejectsNullRequiredAmounts(t *testing.T) {
	base := `{"request_id":"0ef3bd8e-e902-4e14-9732-c47e5d9a81a7","supplier_id":"0ef3bd8e-e902-4e14-9732-c47e5d9a81a8","effective_on":"2027-01-01","purchase":{"amount":{"amount_cents":1,"currency":"ARS"},"category_id":"0ef3bd8e-e902-4e14-9732-c47e5d9a81a9","description":"Compra","allocations":[{"project_id":"0ef3bd8e-e902-4e14-9732-c47e5d9a81aa","amount":{"amount_cents":1,"currency":"ARS"}}]}}`
	for name, body := range map[string]string{
		"purchase amount":   strings.Replace(base, `"amount_cents":1,"currency":"ARS"`, `"amount_cents":null,"currency":"ARS"`, 1),
		"allocation amount": strings.Replace(base, `"amount_cents":1,"currency":"ARS"}}]`, `"amount_cents":null,"currency":"ARS"}}]`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			var request purchaseRequest
			if err := json.Unmarshal([]byte(body), &request); err != nil {
				t.Fatal(err)
			}
			if !request.Malformed {
				t.Fatal("null mandatory amount_cents must be marked malformed")
			}
		})
	}
}
