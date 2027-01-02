package quote

import (
	"bytes"
	"strings"
	"testing"
	"time"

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

// T-005-B301, T-005-B501, T-005-B505 (005/P-2, DD-1, DD-8, ui.md §9, INV-9, INV-10): what each role can do in each status, in an active and
// in an archived project. Both roles edit, preview and send a draft, copy anything that is not approved and discard a draft or a sent quote;
// only an administrator cancels, also in an archived project. The PDF of a quote that was sent is always there for both; it is shared, and an
// administrator closes its link, only while the link is open and the quote is neither over nor invalidated, whatever happened to its
// project. Approving and voiding wait for their providers. false is not an amount of zero.
func TestCapabilities(t *testing.T) {
	s := &Service{d: Deps{Ledger: UnavailableApprovalLedger{}, ProjectApprovals: UnavailableProjectApprovals{}}}
	admin, operator := authz.RoleAdmin, authz.RoleOperator
	at := time.Now()
	open, closed := &emission{}, &emission{link: Link{RevokedAt: &at}}
	for _, tc := range []struct {
		name        string
		role        authz.Role
		status      Status
		emission    *emission
		invalidated bool
		archived    bool
		want        Capabilities
	}{
		{"draft", operator, StatusDraft, nil, false, false, Capabilities{Edit: true, Duplicate: true, Discard: true, Preview: true, Send: true}},
		{"draft", admin, StatusDraft, nil, false, false, Capabilities{Edit: true, Duplicate: true, Discard: true, Preview: true, Send: true, Cancel: true}},
		{"sent", operator, StatusSent, open, false, false, Capabilities{Duplicate: true, Discard: true, DownloadPDF: true, Share: true}},
		{"sent", admin, StatusSent, open, false, false, Capabilities{Duplicate: true, Discard: true, Cancel: true, DownloadPDF: true, Share: true, RevokeLink: true}},
		{"link revoked", admin, StatusSent, closed, false, false, Capabilities{Duplicate: true, Discard: true, Cancel: true, DownloadPDF: true}},
		{"invalidated", admin, StatusSent, closed, true, false, Capabilities{Duplicate: true, Discard: true, Cancel: true, DownloadPDF: true}},
		{"invalidated with a link left open", admin, StatusSent, open, true, false, Capabilities{Duplicate: true, Discard: true, Cancel: true, DownloadPDF: true}},
		{"discarded draft", operator, StatusDiscarded, nil, false, false, Capabilities{Duplicate: true}},
		{"discarded after it was sent", operator, StatusDiscarded, closed, false, false, Capabilities{Duplicate: true, DownloadPDF: true}},
		{"discarded with a link left open", admin, StatusDiscarded, open, false, false, Capabilities{Duplicate: true, DownloadPDF: true}},
		{"cancelled draft", admin, StatusCancelled, nil, false, false, Capabilities{Duplicate: true}},
		{"approved", admin, StatusApproved, open, false, false, Capabilities{DownloadPDF: true, Share: true, RevokeLink: true}},
		{"draft, archived", operator, StatusDraft, nil, false, true, Capabilities{}},
		{"draft, archived", admin, StatusDraft, nil, false, true, Capabilities{Cancel: true}},
		{"sent, archived", operator, StatusSent, open, false, true, Capabilities{DownloadPDF: true, Share: true}},
		{"sent, archived", admin, StatusSent, open, false, true, Capabilities{Cancel: true, DownloadPDF: true, Share: true, RevokeLink: true}},
		{"discarded draft, archived", admin, StatusDiscarded, nil, false, true, Capabilities{}},
		{"draft", authz.Role("otro"), StatusDraft, nil, false, false, Capabilities{}},
		{"sent", authz.Role("otro"), StatusSent, open, false, false, Capabilities{}},
	} {
		row := testRow()
		row.StoredStatus = string(tc.status)
		if tc.invalidated {
			row.InvalidatedAt = &at
		}
		if got := s.capabilities(authz.Principal{Role: tc.role}, row, tc.emission, tc.archived); got != tc.want {
			t.Errorf("%s as %s: %+v, want %+v", tc.name, tc.role, got, tc.want)
		}
	}
}

// T-005-B301 (005/BR-03, DD-6, INV-17): a sent quote is valid through its last day in the zone its document froze, whatever the day in
// UTC, and expired from the first instant of the next one. Only a sent quote expires, and nothing is written: it is read off the
// clock. The zone is the one of the document, so another zone in the company later changes nothing.
func TestObservableStatus_Expiry(t *testing.T) {
	buenosAires, err := time.LoadLocation("America/Argentina/Buenos_Aires") // UTC-3
	if err != nil {
		t.Fatal(err)
	}
	tokyo, err := time.LoadLocation("Asia/Tokyo") // UTC+9
	if err != nil {
		t.Fatal(err)
	}
	last := time.Date(2027, 1, 14, 0, 0, 0, 0, time.UTC)
	local := &validity{until: last, zone: buenosAires}
	for _, tc := range []struct {
		name   string
		stored Status
		v      *validity
		now    time.Time
		want   Status
	}{
		{"during the last day", StatusSent, local, time.Date(2027, 1, 14, 15, 0, 0, 0, time.UTC), StatusSent},
		{"last instant of the last day, already the next day in UTC", StatusSent, local, time.Date(2027, 1, 15, 2, 59, 59, 999999000, time.UTC), StatusSent},
		{"first instant of the next day", StatusSent, local, time.Date(2027, 1, 15, 3, 0, 0, 0, time.UTC), StatusExpired},
		{"the same instant in the zone of another document", StatusSent, &validity{until: last, zone: tokyo}, time.Date(2027, 1, 14, 15, 0, 0, 0, time.UTC), StatusExpired},
		{"months later", StatusSent, local, time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC), StatusExpired},
		{"approved does not expire", StatusApproved, local, time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC), StatusApproved},
		{"discarded does not expire", StatusDiscarded, local, time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC), StatusDiscarded},
		{"cancelled does not expire", StatusCancelled, local, time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC), StatusCancelled},
		{"a draft has no document", StatusDraft, nil, time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC), StatusDraft},
	} {
		if got := observableStatus(string(tc.stored), tc.v, tc.now); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.want)
		}
	}
}

// T-005-B301 (005/DD-2, data-model §3.7): no reason is not an empty one, nor no title the title of the origin: presence is part of the
// fingerprint of a command, like its kind, its quote and its revisions.
func TestFingerprintsOfCopiesAndRetirements(t *testing.T) {
	p := authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}
	id, request := uuid.New(), uuid.New()
	text := func(s string) *string { return &s }
	seen := map[string]string{}
	for name, fp := range map[string][]byte{
		"copy":                          copyFingerprint(p, id, NewCopy{RequestID: request, ExpectedRevision: 1, ExpectedProjectRevision: 2}),
		"copy with the revisions moved": copyFingerprint(p, id, NewCopy{RequestID: request, ExpectedRevision: 2, ExpectedProjectRevision: 1}),
		"copy with a title":             copyFingerprint(p, id, NewCopy{RequestID: request, ExpectedRevision: 1, ExpectedProjectRevision: 2, Title: text("A")}),
		"copy of another quote":         copyFingerprint(p, uuid.New(), NewCopy{RequestID: request, ExpectedRevision: 1, ExpectedProjectRevision: 2}),
		"discard":                       retirementFingerprint(p, id, NewRetirement{RequestID: request, ExpectedRevision: 1}, discardRule),
		"discard with a reason":         retirementFingerprint(p, id, NewRetirement{RequestID: request, ExpectedRevision: 1, Reason: text("A")}, discardRule),
		"discard with an empty reason":  retirementFingerprint(p, id, NewRetirement{RequestID: request, ExpectedRevision: 1, Reason: text("")}, discardRule),
		"discard of another revision":   retirementFingerprint(p, id, NewRetirement{RequestID: request, ExpectedRevision: 2}, discardRule),
		"cancellation":                  retirementFingerprint(p, id, NewRetirement{RequestID: request, ExpectedRevision: 1, Reason: text("A")}, cancelRule),
	} {
		if other, taken := seen[string(fp)]; taken {
			t.Errorf("%s and %s share a fingerprint", name, other)
		}
		seen[string(fp)] = name
	}
}
