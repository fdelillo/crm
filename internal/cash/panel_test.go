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

// T-006-B301 (M11, M12): as_of totals evaluate chronological account balances before currency aggregation.
func TestMaxSafeMultiAccountAsOfAndVoidedOutflowScenarios(t *testing.T) {
	day1 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	day2, day3 := day1.AddDate(0, 0, 1), day1.AddDate(0, 0, 2)
	accountA, accountB := uuid.New(), uuid.New()
	makeMovement := func(accountID uuid.UUID, opID uuid.UUID, direction Direction, amount int64, date time.Time, currency string) Movement {
		return Movement{ID: uuid.New(), OperationID: opID, AccountID: accountID, Direction: direction,
			Amount: Money{AmountCents: amount, Currency: currency}, EffectiveOn: date}
	}

	t.Run("M11", func(t *testing.T) {
		opAIn, opAOut, opBIn := uuid.New(), uuid.New(), uuid.New()
		movements := []Movement{
			makeMovement(accountA, opAIn, DirectionIn, MaxSafeAmount, day1, "ARS"),
			makeMovement(accountA, opAOut, DirectionOut, MaxSafeAmount, day3, "ARS"),
			makeMovement(accountB, opBIn, DirectionIn, MaxSafeAmount, day2, "ARS"),
		}
		validity := map[uuid.UUID]bool{opAIn: false, opAOut: false, opBIn: false}
		asOfA, err := CalculateBalance(accountA, string(CurrencyARS), movements, validity, &day2)
		if err != nil || asOfA.Current.AmountCents != MaxSafeAmount {
			t.Fatalf("A as_of balance = %+v, %v; want MAX_SAFE", asOfA, err)
		}
		asOfB, err := CalculateBalance(accountB, string(CurrencyARS), movements, validity, &day2)
		if err != nil || asOfB.Current.AmountCents != MaxSafeAmount {
			t.Fatalf("B as_of balance = %+v, %v; want MAX_SAFE", asOfB, err)
		}
		accounts := []AccountSnapshot{{ID: accountA, Currency: CurrencyARS}, {ID: accountB, Currency: CurrencyARS}}
		if _, err := buildPanel(accounts, map[uuid.UUID]Money{
			accountA: asOfA.Current, accountB: asOfB.Current,
		}, PanelFilter{Limit: 10, Archived: "include", AsOf: &day2}); !errors.Is(err, ErrAsOfSubtotalOutOfRange) {
			t.Fatalf("M11 panel error = %v; want as_of total overflow", err)
		}
		fit, err := buildPanel(accounts[:1], map[uuid.UUID]Money{accountA: asOfA.Current}, PanelFilter{Limit: 10, Archived: "include", AsOf: &day2})
		if err != nil || len(fit.Totals) != 1 || fit.Totals[0].AmountCents != MaxSafeAmount {
			t.Fatalf("M11 one-account panel = %+v, %v; want exact MAX_SAFE", fit, err)
		}
	})

	t.Run("M12", func(t *testing.T) {
		opAIn, opAOutFirst, opAOutSecond, opBIn := uuid.New(), uuid.New(), uuid.New(), uuid.New()
		movements := []Movement{
			makeMovement(accountA, opAIn, DirectionIn, MaxSafeAmount, day1, "ARS"),
			makeMovement(accountA, opAOutFirst, DirectionOut, MaxSafeAmount, day2, "ARS"),
			makeMovement(accountA, opAOutSecond, DirectionOut, MaxSafeAmount, day3, "ARS"),
			makeMovement(accountB, opBIn, DirectionIn, MaxSafeAmount, day2, "ARS"),
		}
		validity := map[uuid.UUID]bool{opAIn: false, opAOutFirst: true, opAOutSecond: false, opBIn: false}
		asOfA, err := CalculateBalance(accountA, string(CurrencyARS), movements, validity, &day2)
		if err != nil || asOfA.Current.AmountCents != MaxSafeAmount {
			t.Fatalf("M12 A as_of balance after void = %+v, %v; want MAX_SAFE", asOfA, err)
		}
		asOfB, err := CalculateBalance(accountB, string(CurrencyARS), movements, validity, &day2)
		if err != nil || asOfB.Current.AmountCents != MaxSafeAmount {
			t.Fatalf("M12 B as_of balance = %+v, %v; want MAX_SAFE", asOfB, err)
		}
		accounts := []AccountSnapshot{{ID: accountA, Currency: CurrencyARS}, {ID: accountB, Currency: CurrencyARS}}
		if _, err := buildPanel(accounts, map[uuid.UUID]Money{accountA: asOfA.Current, accountB: asOfB.Current},
			PanelFilter{Limit: 10, Archived: "include", AsOf: &day2}); !errors.Is(err, ErrAsOfSubtotalOutOfRange) {
			t.Fatalf("M12 panel error = %v; want as_of total overflow", err)
		}
		currentA, err := CalculateBalance(accountA, string(CurrencyARS), movements, validity, nil)
		if err != nil || currentA.Current.AmountCents != 0 {
			t.Fatalf("M12 A current balance = %+v, %v; want zero", currentA, err)
		}
		currentB, err := CalculateBalance(accountB, string(CurrencyARS), movements, validity, nil)
		if err != nil || currentB.Current.AmountCents != MaxSafeAmount {
			t.Fatalf("M12 B current balance = %+v, %v; want MAX_SAFE", currentB, err)
		}
		current, err := buildPanel(accounts, map[uuid.UUID]Money{accountA: currentA.Current, accountB: currentB.Current},
			PanelFilter{Limit: 10, Archived: "include"})
		if err != nil || len(current.Totals) != 1 || current.Totals[0].AmountCents != MaxSafeAmount {
			t.Fatalf("M12 current panel = %+v, %v; want exact MAX_SAFE", current, err)
		}
		archivedAt := day3
		accounts[0].ArchivedAt = &archivedAt
		currentB.Current.Currency = "USD"
		accounts[1].Currency = CurrencyUSD
		for _, tc := range []struct {
			archived string
			count    int
		}{
			{archived: "exclude", count: 1}, {archived: "include", count: 2}, {archived: "only", count: 1},
		} {
			panel, err := buildPanel(accounts, map[uuid.UUID]Money{accountA: currentA.Current, accountB: currentB.Current}, PanelFilter{Limit: 10, Archived: tc.archived})
			if err != nil || len(panel.Items) != tc.count || len(panel.Totals) == 0 {
				t.Fatalf("M12 archived=%s panel = %+v, %v; want %d items and separated currency totals", tc.archived, panel, err, tc.count)
			}
			if tc.archived == "include" && len(panel.Totals) != 2 {
				t.Fatalf("M12 archived=include totals = %+v; want ARS and USD", panel.Totals)
			}
		}
	})
}
