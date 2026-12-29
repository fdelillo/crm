package cash

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
)

// T-006-B101 (A6, Q8): totals span all matching accounts, while each total remains in one currency.
func TestBuildPanelTotalsAcrossAllMatchingAccountsByCurrency(t *testing.T) {
	now := time.Now().UTC()
	accounts := []AccountSnapshot{
		{ID: uuid.New(), Name: "Caja", Type: AccountCash, Currency: CurrencyARS, CreatedAt: now},
		{ID: uuid.New(), Name: "Banco", Type: AccountBank, Currency: CurrencyARS, CreatedAt: now},
		{ID: uuid.New(), Name: "Dólares", Type: AccountBank, Currency: CurrencyUSD, CreatedAt: now},
		{ID: uuid.New(), Name: "Archivada", Type: AccountBank, Currency: CurrencyARS, ArchivedAt: &now, CreatedAt: now},
	}
	balances := map[uuid.UUID]Money{
		accounts[0].ID: {AmountCents: 10, Currency: "ARS"},
		accounts[1].ID: {AmountCents: -3, Currency: "ARS"},
		accounts[2].ID: {AmountCents: 22, Currency: "USD"},
		accounts[3].ID: {AmountCents: 100, Currency: "ARS"},
	}
	page, err := buildPanel(accounts, balances, PanelFilter{Limit: 1, Offset: 0})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || !page.HasMore || len(page.Totals) != 2 {
		t.Fatalf("panel = %+v; want one page item, more pages, and two currency totals", page)
	}
	want := []Money{{AmountCents: 7, Currency: "ARS"}, {AmountCents: 22, Currency: "USD"}}
	if !reflect.DeepEqual(page.Totals, want) {
		t.Fatalf("totals = %+v; want %+v", page.Totals, want)
	}
	archived, err := buildPanel(accounts, balances, PanelFilter{Limit: 20, Archived: "only"})
	if err != nil || len(archived.Items) != 1 || archived.Items[0].Name != "Archivada" || len(archived.Totals) != 1 || archived.Totals[0].AmountCents != 100 {
		t.Fatalf("archived only panel=%+v err=%v", archived, err)
	}
}
