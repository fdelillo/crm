package project

import (
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// T-004-B301 (004/US-6.1, FR-006, FR-014, P-5): the body of a note is plain text of 1 to 2.000 characters, counted before
// trimming like every text of the module, kept as written inside (lines, markup) and trimmed at both ends.
func TestNormalizeNote(t *testing.T) {
	request := uuid.New()
	for _, tc := range []struct {
		name, body, want, code string
	}{
		{"plain text", "Medir el vano", "Medir el vano", ""},
		{"trimmed at both ends", "  \n Medir el vano \t", "Medir el vano", ""},
		{"inner lines are kept", "Uno\n\nDos\r\nTres", "Uno\n\nDos\r\nTres", ""},
		{"markup is text", `<script>alert("x")</script> & <b>negrita</b>`, `<script>alert("x")</script> & <b>negrita</b>`, ""},
		{"exactly 2000 characters", strings.Repeat("ñ", 2000), strings.Repeat("ñ", 2000), ""},
		{"2001 characters", strings.Repeat("ñ", 2001), "", "too_long"},
		{"limit is measured before trimming", " " + strings.Repeat("a", 2000), "", "too_long"},
		{"empty", "", "", "required"},
		{"only blanks", " \n\t  ", "", "required"},
		{"NUL character", "a\x00b", "", "invalid_value"},
		{"invalid UTF-8", "a\xffb", "", "invalid_value"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, fields := normalizeNote(NewNote{RequestID: request, Body: tc.body})
			if tc.code != "" {
				if fields["body"] != tc.code || len(fields) != 1 {
					t.Fatalf("fields = %v, want body/%s", fields, tc.code)
				}
				return
			}
			if fields != nil || got.Body != tc.want || got.RequestID != request {
				t.Fatalf("normalizeNote: body of %d characters, %d fields, request %s; want %d characters", len(got.Body), len(fields), got.RequestID, len(tc.want))
			}
		})
	}
	if _, fields := normalizeNote(NewNote{Body: "x"}); fields["request_id"] != "required" || len(fields) != 1 {
		t.Fatalf("a nil request id: %v, want request_id/required", fields)
	}
	if _, fields := normalizeNote(NewNote{Body: ""}); fields["request_id"] != "required" || fields["body"] != "required" {
		t.Fatalf("both wrong: %v, want both reported at once", fields)
	}
}

// T-004-B301 (004/DD-6): the hash tells a replay from another command: it changes with any of the company, the author, the
// project, the request id and the normalized body, and it does not with the blanks the normalization drops.
func TestNoteHashIdentifiesTheCommand(t *testing.T) {
	tenant, actor, project, request := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	base := noteHash(tenant, actor, project, normalizedNote{RequestID: request, Body: "Medir"})
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(base) {
		t.Fatalf("hash %q is not 64 hex characters", base)
	}
	if again := noteHash(tenant, actor, project, normalizedNote{RequestID: request, Body: "Medir"}); again != base {
		t.Fatalf("the hash is not deterministic: %s != %s", again, base)
	}
	norm, _ := normalizeNote(NewNote{RequestID: request, Body: "  Medir \n"})
	if got := noteHash(tenant, actor, project, norm); got != base {
		t.Errorf("blanks around the body change the hash")
	}
	for name, other := range map[string]string{
		"company":    noteHash(uuid.New(), actor, project, normalizedNote{RequestID: request, Body: "Medir"}),
		"author":     noteHash(tenant, uuid.New(), project, normalizedNote{RequestID: request, Body: "Medir"}),
		"project":    noteHash(tenant, actor, uuid.New(), normalizedNote{RequestID: request, Body: "Medir"}),
		"request id": noteHash(tenant, actor, project, normalizedNote{RequestID: uuid.New(), Body: "Medir"}),
		"body":       noteHash(tenant, actor, project, normalizedNote{RequestID: request, Body: "Medir otra vez"}),
	} {
		if other == base {
			t.Errorf("the hash does not change with the %s", name)
		}
	}
}

// T-004-B302 (004/FR-014): an escaped surrogate that is not half of a valid pair is found; pairs, the literal text of an escaped
// backslash and U+FFFD, written or escaped, are not.
func TestHasLoneSurrogateEscape(t *testing.T) {
	for text, want := range map[string]bool{
		`{"body":"\ud800"}`:                true,
		`{"body":"\uDC00"}`:                true,
		`{"body":"\ud800x"}`:               true,
		`{"body":"\ud800\u0041"}`:          true,
		`{"body":"\ud800\ud800"}`:          true,
		`{"body":"\udc00\ud800"}`:          true,
		`{"body":"ok \\\ud800"}`:           true,
		`{"body":"\ud83d\ude00"}`:          false,
		`{"body":"\uD83D\uDE00 y \u00f1"}`: false,
		`{"body":"\\ud800"}`:               false,
		`{"body":"\\\\ud800"}`:             false,
		`{"body":"\ufffd \uFFFD \u00e9"}`:  false,
		"{\"body\":\"\ufffd\"}":            false,
		`{"body":"\n\t\"x"}`:               false,
	} {
		if got := hasLoneSurrogateEscape([]byte(text)); got != want {
			t.Errorf("hasLoneSurrogateEscape(%s) = %v, want %v", text, got, want)
		}
	}
}
