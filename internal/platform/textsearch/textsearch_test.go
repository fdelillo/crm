package textsearch

import "testing"

// T-003-B301 (003/INV-15, 003/DD-6, ADR-032): search normalization is stable across accents, whitespace and SQL LIKE metacharacters.
func TestTextSearchHelpers(t *testing.T) {
	tests := []struct {
		name, input, want string
		fn                func(string) string
	}{
		{"fold whitespace", "  Juan   PÉREZ ", "juan perez", Fold},
		{"fold latin", "Peña|Ñandú|Müller|Ça|Àlex Ôtto", "pena|nandu|muller|ca|alex otto", Fold},
		{"fold email unicode", "JOÃO@Example.TEST", "joao@example.test", Fold},
		{"fold accented email search", "joão@example.test", "joao@example.test", Fold},
		{"fold empty string", "", "", Fold},
		{"fold whitespace only", "   ", "", Fold},
		{"fold non latin", "Ελλάδα", "ελλάδα", Fold},
		{"escape like", `50%_off\x`, `50\%\_off\\x`, EscapeLike},
		{"digits", "+54 (11) 4567-8901", "541145678901", Digits},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.fn(tt.input); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// T-003-B301 (003/INV-5, 003/DD-6): canonical Unicode forms must search the same name and email.
func TestFoldCanonicalEquivalence(t *testing.T) {
	for _, tc := range []struct{ field, composed, decomposed string }{
		{"name", "Pérez", "Pere\u0301z"},
		{"email", "JOÃO@example.test", "JOA\u0303O@example.test"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			if got, want := Fold(tc.composed), Fold(tc.decomposed); got != want {
				t.Fatalf("Fold(%q)=%q, Fold(%q)=%q", tc.composed, got, tc.decomposed, want)
			}
		})
	}
}
