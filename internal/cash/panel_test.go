package cash

import (
	"errors"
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

// T-006-B105 (A6, Q8): the panel validates the exact final total per currency, not the order-dependent intermediate sum.
func TestBuildPanelAllowsIntermediateTotalBeyondSafeRangeWhenFinalTotalFits(t *testing.T) {
	now := time.Now().UTC()
	accounts := []AccountSnapshot{
		{ID: uuid.New(), Currency: CurrencyARS, CreatedAt: now},
		{ID: uuid.New(), Currency: CurrencyARS, CreatedAt: now},
		{ID: uuid.New(), Currency: CurrencyARS, CreatedAt: now},
	}
	balances := map[uuid.UUID]Money{
		accounts[0].ID: {AmountCents: MaxSafeAmount, Currency: "ARS"},
		accounts[1].ID: {AmountCents: 1, Currency: "ARS"},
		accounts[2].ID: {AmountCents: -1, Currency: "ARS"},
	}
	page, err := buildPanel(accounts, balances, PanelFilter{Limit: 20, Archived: "include"})
	if err != nil {
		t.Fatalf("buildPanel() error = %v; want the representable final total", err)
	}
	if len(page.Totals) != 1 || page.Totals[0].AmountCents != MaxSafeAmount {
		t.Fatalf("totals = %+v; want one ARS total at the safe limit", page.Totals)
	}
}

func TestBuildPanelMarksOnlyAsOfSubtotalOverflowAsValidationError(t *testing.T) {
	id1, id2 := uuid.New(), uuid.New()
	accounts := []AccountSnapshot{{ID: id1, Currency: CurrencyARS}, {ID: id2, Currency: CurrencyARS}}
	balances := map[uuid.UUID]Money{
		id1: {AmountCents: MaxSafeAmount, Currency: "ARS"},
		id2: {AmountCents: 1, Currency: "ARS"},
	}
	asOf := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	_, err := buildPanel(accounts, balances, PanelFilter{Limit: 100, Archived: "include", AsOf: &asOf})
	if !errors.Is(err, ErrAsOfSubtotalOutOfRange) {
		t.Fatalf("as_of aggregate error = %v; want ErrAsOfSubtotalOutOfRange", err)
	}
	_, err = buildPanel(accounts, balances, PanelFilter{Limit: 100, Archived: "include"})
	if !errors.Is(err, ErrAmountOutOfRange) || errors.Is(err, ErrAsOfSubtotalOutOfRange) {
		t.Fatalf("current aggregate error = %v; want plain ErrAmountOutOfRange", err)
	}
}
