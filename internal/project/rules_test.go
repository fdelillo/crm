package project

import (
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func ptr[T any](v T) *T { return &v }

// T-004-B102 (004/FR-008): P-0001 and no ceiling at four digits.
func TestFormatNumber(t *testing.T) {
	for n, want := range map[int64]string{1: "P-0001", 42: "P-0042", 9999: "P-9999", 10000: "P-10000", 9007199254740991: "P-9007199254740991"} {
		if got := formatNumber(n); got != want {
			t.Errorf("formatNumber(%d) = %q, want %q", n, got, want)
		}
	}
}

// T-004-B102 (004/FR-007, DD-7): a term is folded, its LIKE wildcards are literal, and numeric forms also ask for the number.
func TestParseSearchTerm(t *testing.T) {
	for _, tc := range []struct {
		name, q string
		want    searchTerm
	}{
		{"empty", "", searchTerm{}},
		{"only blanks", "   ", searchTerm{}},
		{"text with accent and case", "  CASA Peña ", searchTerm{Has: true, Pattern: "%casa pena%"}},
		{"percent and underscore are literal", "50%_x", searchTerm{Has: true, Pattern: `%50\%\_x%`}},
		{"backslash is literal", `a\b`, searchTerm{Has: true, Pattern: `%a\\b%`}},
		{"full number", "P-0001", searchTerm{Has: true, Pattern: "%p-0001%", HasNumber: true, Number: 1}},
		{"lower number without dash", "p12", searchTerm{Has: true, Pattern: "%p12%", HasNumber: true, Number: 12}},
		{"bare digits", "0042", searchTerm{Has: true, Pattern: "%0042%", HasNumber: true, Number: 42}},
		{"number past four digits", "P-12345", searchTerm{Has: true, Pattern: "%p-12345%", HasNumber: true, Number: 12345}},
		{"not a number", "P-12a", searchTerm{Has: true, Pattern: "%p-12a%"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseSearchTerm(tc.q); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("parseSearchTerm(%q) = %+v, want %+v", tc.q, got, tc.want)
			}
		})
	}
}

func valid() NewProject {
	return NewProject{RequestID: uuid.New(), Name: "Casa Perez", CustomerID: uuid.New(), Currency: "ARS"}
}

// T-004-B102 (004/FR-001, FR-014): the contract's codes, every problem at once, optional empties become absent, and
// the length counts what was sent, not what is left after trimming.
func TestNormalizeNewProject(t *testing.T) {
	long := func(n int) string { return strings.Repeat("a", n) }
	for _, tc := range []struct {
		name   string
		mutate func(*NewProject)
		fields FieldErrors
	}{
		{"valid", func(*NewProject) {}, nil},
		{"name required", func(p *NewProject) { p.Name = "   " }, FieldErrors{"name": "required"}},
		{"name too long measured before trim", func(p *NewProject) { p.Name = " " + long(120) }, FieldErrors{"name": "too_long"}},
		{"name at the limit", func(p *NewProject) { p.Name = long(120) }, nil},
		{"name with NUL", func(p *NewProject) { p.Name = "a\x00b" }, FieldErrors{"name": "invalid_value"}},
		{"name with invalid utf8", func(p *NewProject) { p.Name = "a\xffb" }, FieldErrors{"name": "invalid_value"}},
		{"customer required", func(p *NewProject) { p.CustomerID = uuid.Nil }, FieldErrors{"customer_id": "required"}},
		{"currency unknown", func(p *NewProject) { p.Currency = "EUR" }, FieldErrors{"currency": "invalid_value"}},
		{"currency lower case", func(p *NewProject) { p.Currency = "usd" }, FieldErrors{"currency": "invalid_value"}},
		{"address too long", func(p *NewProject) { p.Address = ptr(long(301)) }, FieldErrors{"address": "too_long"}},
		{"description too long", func(p *NewProject) { p.Description = ptr(long(2001)) }, FieldErrors{"description": "too_long"}},
		{"date malformed", func(p *NewProject) { p.EstimatedDeliveryDate = ptr("2026-13-01") }, FieldErrors{"estimated_delivery_date": "invalid_format"}},
		{"date with time", func(p *NewProject) { p.EstimatedDeliveryDate = ptr("2026-05-01T00:00:00Z") }, FieldErrors{"estimated_delivery_date": "invalid_format"}},
		{"date empty", func(p *NewProject) { p.EstimatedDeliveryDate = ptr("") }, FieldErrors{"estimated_delivery_date": "invalid_format"}},
		{"every problem at once", func(p *NewProject) { p.Name = ""; p.Currency = "x"; p.Description = ptr(long(2001)) },
			FieldErrors{"name": "required", "currency": "invalid_value", "description": "too_long"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := valid()
			tc.mutate(&in)
			_, fields := normalizeNewProject(in)
			if !reflect.DeepEqual(fields, tc.fields) {
				t.Fatalf("fields = %v, want %v", fields, tc.fields)
			}
		})
	}
	in := valid()
	in.Name, in.Address, in.Description, in.EstimatedDeliveryDate = "  Casa  ", ptr("   "), ptr(" nota "), ptr("2026-02-28")
	got, fields := normalizeNewProject(in)
	if fields != nil || got.Name != "Casa" || got.Address != nil || got.Description == nil || *got.Description != "nota" || *got.EstimatedDeliveryDate != "2026-02-28" {
		t.Fatalf("normalized = %+v, %v", got, fields)
	}
}

// T-004-B102 (004/DD-4): the hash tells the commands apart by every field, by actor and by company, and is stable.
func TestCommandHash(t *testing.T) {
	tenant, actor := uuid.New(), uuid.New()
	base := normalizedProject{RequestID: uuid.New(), Name: "Casa", CustomerID: uuid.New(), Currency: "ARS", Address: ptr("Calle 1")}
	h := commandHash(tenant, actor, base)
	if len(h) != 64 || h != commandHash(tenant, actor, base) {
		t.Fatalf("hash %q is not a stable SHA-256 hex", h)
	}
	other := func(mut func(*normalizedProject)) string { c := base; mut(&c); return commandHash(tenant, actor, c) }
	for name, got := range map[string]string{
		"actor":       commandHash(tenant, uuid.New(), base),
		"tenant":      commandHash(uuid.New(), actor, base),
		"request":     other(func(p *normalizedProject) { p.RequestID = uuid.New() }),
		"name":        other(func(p *normalizedProject) { p.Name = "Casa2" }),
		"customer":    other(func(p *normalizedProject) { p.CustomerID = uuid.New() }),
		"currency":    other(func(p *normalizedProject) { p.Currency = "USD" }),
		"address":     other(func(p *normalizedProject) { p.Address = ptr("Calle 2") }),
		"no address":  other(func(p *normalizedProject) { p.Address = nil }),
		"date":        other(func(p *normalizedProject) { p.EstimatedDeliveryDate = ptr("2026-01-01") }),
		"description": other(func(p *normalizedProject) { p.Description = ptr("x") }),
	} {
		if got == h {
			t.Errorf("changing the %s does not change the hash", name)
		}
	}
	// A field that moves its boundary must not collide: ("ab","c") against ("a","bc").
	a := other(func(p *normalizedProject) { p.Name, p.Address = "ab", ptr("c") })
	b := other(func(p *normalizedProject) { p.Name, p.Address = "a", ptr("bc") })
	if a == b {
		t.Error("the representation is ambiguous between fields")
	}
	if e, n := other(func(p *normalizedProject) { p.Address = ptr("") }), other(func(p *normalizedProject) { p.Address = nil }); e == n {
		t.Error("an empty text and an absent one hash the same")
	}
}
