package cash

import (
	"testing"
	"time"
)

// T-006-B101 (A3, A4, Q2): account input trims names, preserves a signed opening and rejects dates after tomorrow.
func TestValidateNewAccountNormalizesAndChecksOpening(t *testing.T) {
	today := time.Date(2026, 12, 28, 12, 0, 0, 0, time.FixedZone("company", -3*60*60))
	valid := NewAccountInput{Name: "  Banco  ", Type: AccountBank, Currency: CurrencyUSD,
		OpeningBalance: Money{AmountCents: -5_000, Currency: "USD"}, OpeningDate: today.AddDate(0, 0, 1)}
	got, fields := NormalizeNewAccount(valid, today)
	if len(fields) != 0 || got.Name != "Banco" || got.OpeningBalance.AmountCents != -5_000 {
		t.Fatalf("NormalizeNewAccount = %+v, fields=%v", got, fields)
	}
	for _, tc := range []struct {
		name  string
		input NewAccountInput
		field string
	}{
		{"empty name", NewAccountInput{Name: " \t", Type: AccountBank, Currency: CurrencyUSD, OpeningBalance: Money{Currency: "USD"}, OpeningDate: today}, "name"},
		{"nul name", NewAccountInput{Name: "Banco\x00", Type: AccountBank, Currency: CurrencyUSD, OpeningBalance: Money{Currency: "USD"}, OpeningDate: today}, "name"},
		{"name too long", NewAccountInput{Name: string(make([]byte, 121)), Type: AccountBank, Currency: CurrencyUSD, OpeningBalance: Money{Currency: "USD"}, OpeningDate: today}, "name"},
		{"reserved type", NewAccountInput{Name: "Cheques", Type: AccountType("own_checks_pending"), Currency: CurrencyUSD, OpeningBalance: Money{Currency: "USD"}, OpeningDate: today}, "type"},
		{"currency mismatch", NewAccountInput{Name: "Banco", Type: AccountBank, Currency: CurrencyUSD, OpeningBalance: Money{AmountCents: 1, Currency: "ARS"}, OpeningDate: today}, "opening_balance"},
		{"after tomorrow", NewAccountInput{Name: "Banco", Type: AccountBank, Currency: CurrencyUSD, OpeningBalance: Money{Currency: "USD"}, OpeningDate: today.AddDate(0, 0, 2)}, "opening_date"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, fields := NormalizeNewAccount(tc.input, today)
			if fields[tc.field] == "" {
				t.Fatalf("fields=%v, want %s", fields, tc.field)
			}
		})
	}
}

// T-006-B101 (A3, A4): a date-only value is interpreted as a wall date in the company's location.
func TestParseLocalDateKeepsCalendarDayInNegativeTimezone(t *testing.T) {
	location := time.FixedZone("company", -3*60*60)
	got, err := parseLocalDate("2026-12-28", location)
	if err != nil {
		t.Fatal(err)
	}
	if got.Year() != 2026 || got.Month() != time.December || got.Day() != 28 || got.Location() != time.UTC {
		t.Fatalf("parsed date = %v; want 2026-12-28 UTC", got)
	}
}

func TestNormalizeNewAccountPreservesCalendarDateAcrossDST(t *testing.T) {
	cases := []struct {
		name, zone, opening string
		now                 time.Time
	}{
		{"Santiago midnight jump", "America/Santiago", "2026-09-06", time.Date(2026, 9, 5, 12, 0, 0, 0, time.UTC)},
		{"Buenos Aires midnight jump", "America/Argentina/Buenos_Aires", "2008-10-19", time.Date(2008, 10, 18, 12, 0, 0, 0, time.UTC)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			location, err := time.LoadLocation(tc.zone)
			if err != nil {
				t.Fatal(err)
			}
			opening, err := parseLocalDate(tc.opening, location)
			if err != nil {
				t.Fatal(err)
			}
			input := NewAccountInput{Name: "Banco", Type: AccountBank, Currency: CurrencyARS,
				OpeningBalance: Money{Currency: "ARS"}, OpeningDate: opening}
			got, fields := NormalizeNewAccount(input, tc.now.In(location))
			if len(fields) != 0 || got.OpeningDate.Format("2006-01-02") != tc.opening || got.OpeningDate.Location() != time.UTC {
				t.Fatalf("normalized opening date = %v fields=%v; want %s UTC", got.OpeningDate, fields, tc.opening)
			}
		})
	}
}
