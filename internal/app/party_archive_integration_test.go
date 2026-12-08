//go:build integration

package app_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/party"
)

// T-003-B703 (Historia 5, 003/FR-006, DD-3, DD-5): the independent test of the phase through HTTP, every response checked against
// the contract. An operator archives a customer: it leaves GET /parties, shows with include_archived=true and in the possible
// duplicates, and is restored; archiving twice answers 200 with nothing changed; an operator cannot archive a supplier (403) and
// a party it does not see is a 404.
func TestPartyArchiveHTTPScenario(t *testing.T) {
	a := newPartiesAPI(t)
	created := decodeParty(t, a.json("operator", "POST", "/api/v1/parties", `{"name":"Juan Pérez","phones":[{"number":"11 4567-8901"}],"roles":["customer"]}`, 201))
	base := "/api/v1/parties/" + created.ID

	archived := decodeParty(t, a.do("operator", "POST", base+"/archive", "", "", 200))
	if !archived.Archived {
		t.Fatalf("archived=%v", archived.Archived)
	}
	if items, _ := a.parties("operator", ""); len(items) != 0 {
		t.Fatalf("the default list has %d parties after the archive", len(items))
	}
	if items, _ := a.parties("operator", "?include_archived=true"); len(items) != 1 || !items[0].Archived {
		t.Fatalf("include_archived=true lists %+v", items)
	}
	var dup duplicatesBody
	if err := json.Unmarshal(a.json("operator", "POST", "/api/v1/parties/possible-duplicates", `{"phones":["11 4567-8901"]}`, 200).Body.Bytes(), &dup); err != nil {
		t.Fatal(err)
	}
	if len(dup.Matches) != 1 || !dup.Matches[0].Party.Archived {
		t.Fatalf("duplicates %+v, want the archived party flagged", dup)
	}
	again := decodeParty(t, a.do("operator", "POST", base+"/archive", "", "", 200))
	if !again.Archived || again.UpdatedAt != archived.UpdatedAt {
		t.Fatalf("second archive: archived=%v updated_at %s -> %s", again.Archived, archived.UpdatedAt, again.UpdatedAt)
	}
	restored := decodeParty(t, a.do("operator", "POST", base+"/restore", "", "", 200))
	if restored.Archived {
		t.Fatal("the restored party is still archived")
	}
	if items, _ := a.parties("operator", ""); len(items) != 1 {
		t.Fatalf("the default list has %d parties after the restore", len(items))
	}

	supplier := createPartyAs(t, a.f, a.f.A, "Proveedor", "11 4567-0002", party.RoleSupplier)
	for _, op := range []string{"archive", "restore"} {
		if got := problemCode(t, a.do("operator", "POST", "/api/v1/parties/"+supplier.ID.String()+"/"+op, "", "", 403)); got != "forbidden" {
			t.Fatalf("operator %s supplier: %s", op, got)
		}
		a.do("admin", "POST", "/api/v1/parties/"+supplier.ID.String()+"/"+op, "", "", 200)
	}
	employee := createPartyAs(t, a.f, a.f.A, "Empleada", "11 4567-0003", party.RoleEmployee)
	for _, op := range []string{"archive", "restore"} {
		if got := problemCode(t, a.do("operator", "POST", "/api/v1/parties/"+employee.ID.String()+"/"+op, "", "", 404)); got != "not_found" {
			t.Fatalf("operator %s employee: %s", op, got)
		}
	}
}

// T-003-B703 (003/DD-30 de 001, DD-17 de 001): cross-origin protection and the session apply to both archive routes, and a
// refused call changes nothing.
func TestPartyArchiveHTTPTransportRules(t *testing.T) {
	a := newPartiesAPI(t)
	p := createPartyAs(t, a.f, a.f.A, "Ana Gómez", "11 4567-0001", party.RoleCustomer)
	before := a.f.Snapshot(t, a.f.A.ID)
	for _, op := range []string{"archive", "restore"} {
		path := "/api/v1/parties/" + p.ID.String() + "/" + op
		req := httptest.NewRequest("POST", path, nil)
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.AddCookie(a.f.A.Users["admin"].Cookie)
		rec := httptest.NewRecorder()
		a.h.ServeHTTP(rec, req)
		if rec.Code != 403 || problemCode(t, rec) != "forbidden" {
			t.Fatalf("%s cross-origin: %d %s", op, rec.Code, rec.Body.String())
		}
		a.do("", "POST", path, "", "", 401)
		a.do("admin", "GET", path, "", "", 405)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-003-B703 (003/INV-13, INV-9): archiving and restoring leave no line in the log, and no audit row, with the personal data of
// the party.
func TestPartyArchiveHTTPLogsCarryNoPersonalData(t *testing.T) {
	var logs bytes.Buffer
	a := newPartiesAPIWithLogger(t, slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	p := createPartyAs(t, a.f, a.f.A, "Canario Apellido", "11 4567-8123", party.RoleCustomer)
	base := "/api/v1/parties/" + p.ID.String()
	a.do("admin", "POST", base+"/archive", "", "", 200)
	a.do("admin", "POST", base+"/restore", "", "", 200)
	if !strings.Contains(logs.String(), `"route"`) {
		t.Fatalf("no request log line was captured: %q", logs.String())
	}
	rows, err := json.Marshal(auditDataOf(t, a))
	if err != nil {
		t.Fatal(err)
	}
	for _, canary := range []string{"canario", "4567-8123", "114567"} {
		if strings.Contains(strings.ToLower(logs.String()), canary) || strings.Contains(strings.ToLower(string(rows)), canary) {
			t.Fatalf("the log or the audit carries %q", canary)
		}
	}
}
