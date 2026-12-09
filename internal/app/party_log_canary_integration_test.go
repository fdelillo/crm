//go:build integration

package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
)

// T-003-B902 (003/INV-13, DD-21, requirements D-1 and D-2 of plan 12.3): the server of the application is the first
// component of the canary check. The logger is the one of `crm serve` (JSON, default level) and the middleware is the
// production one (not local mode). Invented canary values travel in the query string of the search and in the body of
// each D-2 route, including requests the server rejects, and none of them may appear in what the server logs.
func TestPartyRoutesLeaveNoCanaryInTheServerLog(t *testing.T) {
	var logs bytes.Buffer
	newClient, runner := newAgendaAPI(t, slog.New(slog.NewJSONHandler(&logs, nil)))
	admin := newClient()
	signup := decodeInto[map[string]any](t, admin.do("POST", "/api/v1/auth/signup",
		`{"name":"Ana","email":"`+uuid.NewString()+`@example.com","password":"valid-password","company_name":"Empresa de Prueba SA","base_currency":"ARS","industry_template_code":"generic"}`, 201))
	tenantID := uuid.MustParse(signup["tenant"].(map[string]any)["id"].(string))
	// matchKey reads the notice key (match_key) that the database derives from the phone of a stored party: the same
	// value phoneMatchKey computes in the service (003/INV-12), so the canaries cannot drift from production.
	matchKey := func(partyID string) string {
		t.Helper()
		var key string
		if err := runner.InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
			return tx.QueryRow(ctx, `SELECT match_key FROM app.party_phones WHERE tenant_id=$1 AND party_id=$2`, tenantID, partyID).Scan(&key)
		}); err != nil {
			t.Fatal(err)
		}
		return key
	}

	const (
		d1       = "d1-canary-20261208"
		nameA    = "Canario D2 Sonda"
		phoneA   = "+99 555 0100 7731"
		emailA   = "d2-canary-20261208@example.test"
		taxIDA   = "20-99887766-5"
		nameB    = "Canario D2 Alta"
		phoneB   = "+99 555 0100 7732"
		emailB   = "d2-canary-alta-20261208@example.test"
		taxIDB   = "20-99887755-4"
		addressB = "Calle Canario 7733"
		notesB   = "nota-canario-d2-7734"
		nameC    = "Canario D2 Cambio"
		phoneC   = "+99 555 0100 7735"
		emailC   = "d2-canary-cambio-20261208@example.test"
		addressC = "Pasaje Canario 7736"
		notesC   = "nota-canario-d2-7737"
		pay      = "987654321"
		rejected = "rechazado-canario-d2-7738"
	)

	// A stored party with the phone of the duplicates probe (and of the rejected request), only to read its derived key.
	probe := decodeInto[partyBody](t, admin.do("POST", "/api/v1/parties",
		`{"name":"`+nameA+`","phones":[{"number":"`+phoneA+`"}],"roles":["customer"]}`, 201))
	keyA := matchKey(probe.ID)
	// D-1: the search term travels in the query string.
	admin.do("GET", "/api/v1/parties?q="+d1, "", 200)
	// D-2: possible duplicates (the query that is not a write).
	admin.do("POST", "/api/v1/parties/possible-duplicates",
		`{"phones":["`+phoneA+`"],"email":"`+emailA+`","tax_id":"`+taxIDA+`"}`, 200)
	// D-2: create a test party with canary values.
	created := decodeInto[partyBody](t, admin.do("POST", "/api/v1/parties",
		`{"name":"`+nameB+`","phones":[{"number":"`+phoneB+`"}],"email":"`+emailB+`","tax_id":"`+taxIDB+`","address":"`+addressB+`","notes":"`+notesB+`","roles":["customer"]}`, 201))
	keyB := matchKey(created.ID)
	// D-2: update it with new canary values.
	admin.do("PATCH", "/api/v1/parties/"+created.ID,
		`{"name":"`+nameC+`","phones":[{"number":"`+phoneC+`"}],"email":"`+emailC+`","address":"`+addressC+`","notes":"`+notesC+`"}`, 200)
	keyC := matchKey(created.ID)
	// D-2: assign the employee role with a canary reference pay.
	admin.do("PUT", "/api/v1/parties/"+created.ID+"/roles/employee",
		`{"reference_pay":{"amount":{"amount_cents":`+pay+`,"currency":"ARS"},"period":"day"}}`, 200)
	// Rejected requests carry canary values too: a 422 (no roles) and a 400 (unknown field).
	admin.do("POST", "/api/v1/parties", `{"name":"`+rejected+`","phones":[{"number":"`+phoneA+`"}],"roles":[]}`, 422)
	admin.do("POST", "/api/v1/parties/possible-duplicates", `{"email":"`+rejected+`@example.test","unknown":"`+rejected+`"}`, 400)
	// The test party is archived at the end.
	admin.do("POST", "/api/v1/parties/"+created.ID+"/archive", "", 200)

	// The check is not vacuous: the log has a line for each request of the routes under test.
	routes := map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var entry struct{ Method, Route string }
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("log line is not JSON: %q", line)
		}
		if strings.HasPrefix(entry.Route, "/api/v1/parties") {
			routes[entry.Method+" "+entry.Route]++
		}
	}
	for route, want := range map[string]int{"GET /api/v1/parties": 1, "POST /api/v1/parties/possible-duplicates": 2,
		"POST /api/v1/parties": 3, "PATCH /api/v1/parties/{partyId}": 1,
		"PUT /api/v1/parties/{partyId}/roles/{role}": 1, "POST /api/v1/parties/{partyId}/archive": 1} {
		if routes[route] != want {
			t.Errorf("log lines of %s: %d, want %d (all: %v)", route, routes[route], want, routes)
		}
	}

	if keyA != "01007731" || keyB != "01007732" || keyC != "01007735" {
		t.Fatalf("derived keys %q %q %q: the premise of the check changed", keyA, keyB, keyC)
	}
	for _, canary := range []string{d1, nameA, keyA, keyB, keyC, phoneA, emailA, taxIDA, nameB, phoneB, emailB, taxIDB, addressB, notesB, nameC, phoneC, emailC,
		addressC, notesC, pay, rejected,
		// Normalized forms the server computes from them.
		"995550100773", "99887766", "99887755", "canario", "d2-canary"} {
		if strings.Contains(strings.ToLower(logs.String()), strings.ToLower(canary)) {
			t.Errorf("the server log carries the canary %q", canary)
		}
	}
	t.Logf("log lines checked: %d", strings.Count(logs.String(), "\n"))
}
