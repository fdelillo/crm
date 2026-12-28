package quote

import (
	"bytes"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/google/uuid"
)

// T-005-B101 (005/data-model §2, plan §8.1): the title of a new draft is trimmed and has 1 to 120 characters counted as runes, not
// bytes; an empty one, one with a NUL and one that is not UTF-8 are refused with the code of the contract and never with the value.
func TestNormalizeNewQuote_Title(t *testing.T) {
	request := uuid.New()
	for _, tc := range []struct {
		name, title, want, code string
	}{
		{"plain", "Portón corredizo", "Portón corredizo", ""},
		{"trimmed", "  Propuesta A \t", "Propuesta A", ""},
		{"exactly 120 runes of four bytes", strings.Repeat("😀", 120), strings.Repeat("😀", 120), ""},
		{"exactly 120 runes once trimmed", " " + strings.Repeat("ñ", 120) + " ", strings.Repeat("ñ", 120), ""},
		{"121 runes", strings.Repeat("a", 121), "", "too_long"},
		{"empty", "", "", "required"},
		{"only spaces", "   ", "", "required"},
		{"NUL", "Propuesta\x00A", "", "invalid_value"},
		{"invalid UTF-8", "Propuesta \xff", "", "invalid_value"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, fields := normalizeNewQuote(NewQuote{RequestID: request, ProjectID: uuid.New(), Title: tc.title})
			if tc.code == "" {
				if fields != nil || got.Title != tc.want || got.RequestID != request {
					t.Fatalf("normalize = %+v, %v; want title %q", got, fields, tc.want)
				}
				return
			}
			if fields["title"] != tc.code || len(fields) != 1 {
				t.Fatalf("fields = %v, want title:%s", fields, tc.code)
			}
			if strings.Contains(fields.Error(), tc.title) && tc.title != "" {
				t.Fatalf("the error carries the value: %q", fields.Error())
			}
		})
	}
	if _, fields := normalizeNewQuote(NewQuote{ProjectID: uuid.New(), Title: "Propuesta"}); fields["request_id"] != "required" {
		t.Fatalf("a missing request id = %v, want request_id:required", fields)
	}
}

// T-005-B101 (005/BR-01, DD-5): the commercial number has at least four digits and goes on after PR-9999 with no limit.
func TestFormatNumber(t *testing.T) {
	for n, want := range map[int64]string{1: "PR-0001", 42: "PR-0042", 9999: "PR-9999", 10000: "PR-10000", maxSafeInteger: "PR-9007199254740991"} {
		if got := FormatNumber(n); got != want {
			t.Errorf("FormatNumber(%d) = %q, want %q", n, got, want)
		}
	}
}

// T-005-B101 (005/DD-2, BR-04, data-model §3.7): the fingerprint of a creation is stable for the same company, actor, request,
// project and title, and changes with any of them, so the same request id with another actor or another content is never taken
// for a replay. Fields are length-prefixed: moving a character from one field to the next changes it.
func TestCreateFingerprint(t *testing.T) {
	tenant, actor, request, project := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	p := authz.Principal{TenantID: tenant, UserID: actor, Role: authz.RoleOperator}
	base := createFingerprint(p, NewQuote{RequestID: request, ProjectID: project, Title: "Propuesta"})
	if len(base) != 32 {
		t.Fatalf("fingerprint has %d bytes, want 32", len(base))
	}
	if again := createFingerprint(p, NewQuote{RequestID: request, ProjectID: project, Title: "Propuesta"}); !bytes.Equal(base, again) {
		t.Fatal("the same command gives two fingerprints")
	}
	other := authz.Principal{TenantID: tenant, UserID: uuid.New(), Role: authz.RoleOperator}
	elsewhere := authz.Principal{TenantID: uuid.New(), UserID: actor, Role: authz.RoleOperator}
	for name, fp := range map[string][]byte{
		"another actor":   createFingerprint(other, NewQuote{RequestID: request, ProjectID: project, Title: "Propuesta"}),
		"another company": createFingerprint(elsewhere, NewQuote{RequestID: request, ProjectID: project, Title: "Propuesta"}),
		"another project": createFingerprint(p, NewQuote{RequestID: request, ProjectID: uuid.New(), Title: "Propuesta"}),
		"another title":   createFingerprint(p, NewQuote{RequestID: request, ProjectID: project, Title: "Propuesta B"}),
		"another request": createFingerprint(p, NewQuote{RequestID: uuid.New(), ProjectID: project, Title: "Propuesta"}),
		"another kind":    fingerprint(tenant, actor, CommandDuplicate, request, project.String(), "Propuesta"),
	} {
		if bytes.Equal(base, fp) {
			t.Errorf("%s: same fingerprint", name)
		}
	}
	if bytes.Equal(fingerprint(tenant, actor, CommandCreate, request, "ab", "c"), fingerprint(tenant, actor, CommandCreate, request, "a", "bc")) {
		t.Error("two different contents share a representation")
	}
}

// T-005-B105 (005/DD-1, INV-10): in this phase no action of a quote is on, for any role: the operations that would use them arrive
// with their phases, and approving and voiding wait for their providers. false is not an amount of zero.
func TestCapabilitiesAreOffUntilTheirPhase(t *testing.T) {
	s := &Service{d: Deps{Ledger: UnavailableApprovalLedger{}, ProjectApprovals: UnavailableProjectApprovals{}}}
	for _, role := range []authz.Role{authz.RoleAdmin, authz.RoleOperator} {
		if got := s.capabilities(authz.Principal{Role: role}, testRow()); got != (Capabilities{}) {
			t.Errorf("%s: capabilities %+v, want every one off", role, got)
		}
	}
}
