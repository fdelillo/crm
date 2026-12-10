//go:build bench

package perfbench_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/textsearch"
	"github.com/fdelillo/crm/internal/project"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The decision rule of T-003-B801, as written in tasks.md before measuring. It adds no tolerance.
const (
	searchP95LimitMS     = 50.0 // M-1: p95 of every term
	duplicatesP95LimitMS = 20.0 // M-2
	busyLoad             = 6.0  // a run with a load average above this is not a quiet one
	maxRepeats           = 3
	calmCheckEvery       = 30 * time.Second
	calmMaxWait          = 20 * time.Minute
)

// partySearchGateVerdict applies the three conditions: every M-1 term has p95 <= 50 ms, M-2 has p95 <= 20 ms, and
// every EXPLAIN starts by an index with tenant_id. Without measurements there is no pass.
func partySearchGateVerdict(m1P95 []float64, m2P95 float64, plansStartByTenantIndex []bool) (conditions [3]bool, passed bool) {
	conditions = [3]bool{len(m1P95) > 0, m2P95 <= duplicatesP95LimitMS, len(plansStartByTenantIndex) > 0}
	for _, v := range m1P95 {
		conditions[0] = conditions[0] && v <= searchP95LimitMS
	}
	for _, ok := range plansStartByTenantIndex {
		conditions[2] = conditions[2] && ok
	}
	return conditions, conditions[0] && conditions[1] && conditions[2]
}

var accessNode = regexp.MustCompile(`(Seq Scan|Index Only Scan|Index Scan|Bitmap Index Scan)(?: Backward)? (?:on|using) (?:\w+\.)?(\w+)`)

// firstAccessNode is the first node of an EXPLAIN text, top to bottom, that reads a table or an index: the
// relation for a sequential scan, the index for the others.
func firstAccessNode(plan string) (kind, relation string, ok bool) {
	m := accessNode.FindStringSubmatch(plan)
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

var leadingTenant = regexp.MustCompile(`USING \w+ \(tenant_id[,)]`)

// indexLeadsWithTenant reports whether the first column of an index (pg_indexes.indexdef) is tenant_id.
func indexLeadsWithTenant(indexdef string) bool { return leadingTenant.MatchString(indexdef) }

// planStartsByTenantIndex is the third condition for one plan: the first access is an index, not a sequential scan,
// and that index starts with tenant_id.
func planStartsByTenantIndex(plan string, indexdefs map[string]string) (string, bool) {
	kind, relation, ok := firstAccessNode(plan)
	if !ok {
		return "no scan node", false
	}
	if kind == "Seq Scan" {
		return "Seq Scan on " + relation, false
	}
	return kind + " using " + relation, indexLeadsWithTenant(indexdefs[relation])
}

var loadAverage = regexp.MustCompile(`load averages?:\s*([0-9]+(?:[.,][0-9]+)?)`)

// parseLoadAverage reads the 1-minute load average from the output of uptime (macOS prints a comma as the
// decimal separator in some locales and Linux a point).
func parseLoadAverage(out string) (float64, error) {
	m := loadAverage.FindStringSubmatch(out)
	if m == nil {
		return 0, fmt.Errorf("no load average in %q", strings.TrimSpace(out))
	}
	return strconv.ParseFloat(strings.Replace(m[1], ",", ".", 1), 64)
}

// repeatMeasurement: a term is measured again only when its p95 is over the threshold and the machine was busy.
func repeatMeasurement(p95, threshold, load float64) bool { return p95 > threshold && load > busyLoad }

func currentLoad(t *testing.T) float64 {
	t.Helper()
	out, err := exec.Command("uptime").Output()
	if err != nil {
		t.Fatalf("uptime: %v", err)
	}
	load, err := parseLoadAverage(string(out))
	if err != nil {
		t.Fatal(err)
	}
	return load
}

// waitForCalm polls uptime every 30 s, up to 20 minutes, until the load average is not above 6.
func waitForCalm(t *testing.T, ctx context.Context) bool {
	t.Helper()
	deadline := time.Now().Add(calmMaxWait)
	for {
		load := currentLoad(t)
		if load <= busyLoad {
			t.Logf("BENCH calm load=%.2f", load)
			return true
		}
		if time.Now().Add(calmCheckEvery).After(deadline) {
			t.Logf("BENCH no calm window: load=%.2f after %s", load, calmMaxWait)
			return false
		}
		t.Logf("BENCH waiting for calm load=%.2f", load)
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(calmCheckEvery):
		}
	}
}

// --- seeding -------------------------------------------------------------------------------------------------

var (
	firstNames = []string{"María", "José", "Juan", "Ana", "Luis", "Carmen", "Martín", "Marta", "Pedro", "Lucía", "Mario", "Sofía",
		"Andrés", "Inés", "Gabriel", "Valeria", "Ramón", "Josefina", "Marcos", "Rocío", "Héctor", "Julián", "Mariana", "Tomás",
		"Natalia", "Sebastián", "Florencia", "Nicolás", "Agustina", "Fabián"}
	surnames = []string{"Pérez", "García", "González", "Rodríguez", "Fernández", "López", "Martínez", "Gómez", "Díaz", "Sánchez",
		"Romero", "Álvarez", "Torres", "Ruiz", "Ramírez", "Flores", "Acosta", "Benítez", "Medina", "Herrera", "Suárez", "Aguirre",
		"Peralta", "Márquez"}
	businessKinds = []string{"Vidriería", "Aberturas", "Ferretería", "Aluminios", "Carpintería", "Corralón"}
	roleWeights   = []struct {
		role   string
		weight int
	}{{"customer", 50}, {"supplier", 25}, {"employee", 15}, {"partner", 10}}
)

type seededTenant struct {
	ID                    uuid.UUID
	Phones, Emails, Taxes []string // values stored for the parties of the tenant, to build probes that do match
	Parties               int
}

func pickRole(r *rand.Rand) string {
	n := r.IntN(100)
	for _, w := range roleWeights {
		if n < w.weight {
			return w.role
		}
		n -= w.weight
	}
	return "customer"
}

func digitsN(r *rand.Rand, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte('0' + r.IntN(10))
	}
	return string(b)
}

func accentless(s string) string {
	return strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "Á", "A").Replace(strings.ToLower(s))
}

// seedParties loads n parties with 2 phones each into one company with COPY as the database owner (RLS does not apply
// to a superuser), computing the search columns with the same textsearch.Fold the service uses. Names carry accents
// and repeat surnames; half have an email, some with accents; 3% are archived and 3% have their only role removed.
func seedParties(t *testing.T, ctx context.Context, e *environment, tenantID uuid.UUID, n int, r *rand.Rand, keep bool) *seededTenant {
	t.Helper()
	out := &seededTenant{ID: tenantID, Parties: n}
	var parties, roles, phones [][]any
	for i := 0; i < n; i++ {
		id := uuid.Must(uuid.NewV7())
		first, last := firstNames[r.IntN(len(firstNames))], surnames[r.IntN(len(surnames))]
		name, kind := first+" "+last, "person"
		switch {
		case i%7 == 0:
			name, kind = businessKinds[r.IntN(len(businessKinds))]+" "+last, "company"
		case i%3 == 0:
			name += " " + surnames[r.IntN(len(surnames))]
		}
		var email, emailSearch, taxID any
		if i%2 == 0 {
			local := strings.ToLower(first) // keeps the accent in some emails, which is the case the design names
			if i%10 != 0 {
				local = accentless(first)
			}
			addr := fmt.Sprintf("%s.%s%d@example.test", local, accentless(last), i)
			email, emailSearch = addr, textsearchFold(addr)
			if keep {
				out.Emails = append(out.Emails, addr)
			}
		}
		switch {
		case kind == "company" && i%4 == 0:
			taxID = "30" + digitsN(r, 8) + "1"
		case i%5 < 3:
			taxID = digitsN(r, 8)
		}
		if keep && taxID != nil {
			out.Taxes = append(out.Taxes, taxID.(string))
		}
		var archivedAt any
		if i%33 == 0 {
			archivedAt = time.Now().Add(-time.Hour)
		}
		parties = append(parties, []any{id, tenantID, name, textsearchFold(name), kind, taxID, email, emailSearch, archivedAt})
		var removed any
		if i%31 == 0 {
			removed = time.Now().Add(-time.Hour)
		}
		roles = append(roles, []any{tenantID, id, pickRole(r), removed})
		a := "+549" + digitsN(r, 10)
		b := "+549" + digitsN(r, 10)
		for b == a {
			b = "+549" + digitsN(r, 10)
		}
		phones = append(phones, []any{tenantID, id, 1, a, a}, []any{tenantID, id, 2, b, b})
		if keep {
			out.Phones = append(out.Phones, a, b)
		}
	}
	for _, c := range []struct {
		table pgx.Identifier
		cols  []string
		rows  [][]any
	}{
		{pgx.Identifier{"app", "parties"}, []string{"id", "tenant_id", "name", "search_name", "kind", "tax_id", "email", "email_search", "archived_at"}, parties},
		{pgx.Identifier{"app", "party_roles"}, []string{"tenant_id", "party_id", "role", "removed_at"}, roles},
		{pgx.Identifier{"app", "party_phones"}, []string{"tenant_id", "party_id", "position", "number", "normalized_number"}, phones},
	} {
		if _, err := e.super.CopyFrom(ctx, c.table, c.cols, pgx.CopyFromRows(c.rows)); err != nil {
			t.Fatalf("copy %s: %v", c.table[1], err)
		}
	}
	return out
}

// --- measurement ---------------------------------------------------------------------------------------------

type attempt struct {
	LoadStart float64      `json:"load_start"`
	LoadEnd   float64      `json:"load_end"`
	Service   distribution `json:"service"`
	Statement distribution `json:"statement"`
}

type termResult struct {
	Term      string    `json:"term"`
	Matches   int       `json:"matching_parties"`
	Attempts  []attempt `json:"attempts"`
	FirstNode string    `json:"explain_first_node"`
	TenantIdx bool      `json:"explain_starts_by_tenant_index"`
	QuietRun  bool      `json:"quiet_run"`
}

type partySample struct {
	total, statements time.Duration
	events            []event
}

// timed runs call with a trace sample in its context and returns the wall time of the whole service call, the time
// spent in the statements with one of the labels, and the traced events.
func timed(ctx context.Context, id string, labels []string, call func(context.Context) error) (partySample, error) {
	s := &sample{ID: id, Start: time.Now()}
	started := time.Now()
	err := call(context.WithValue(ctx, sampleKey{}, s))
	total := time.Since(started)
	out := partySample{total: total, events: s.Events}
	for _, ev := range s.Events {
		for _, l := range labels {
			if ev.Label == l {
				out.statements += ev.End.Sub(ev.Start)
			}
		}
	}
	return out, err
}

// measureCalm measures a workload with 20 unmeasured warm-up calls and 200 measured ones, and repeats it (up to three
// times, after waiting for the machine to calm down) only when it is over the threshold while the load was above 6.
func measureCalm(t *testing.T, ctx context.Context, label string, threshold float64, run func(i int) partySample) ([]attempt, bool) {
	t.Helper()
	var attempts []attempt
	for n := 0; ; n++ {
		for i := 0; i < 20; i++ {
			run(-1 - i)
		}
		a := attempt{LoadStart: currentLoad(t)}
		var service, statement []time.Duration
		for i := 0; i < 200; i++ {
			s := run(i)
			service, statement = append(service, s.total), append(statement, s.statements)
		}
		a.LoadEnd = currentLoad(t)
		a.Service, a.Statement = summarize(service), summarize(statement)
		attempts = append(attempts, a)
		busy := max(a.LoadStart, a.LoadEnd)
		t.Logf("BENCH %s attempt=%d service_p50=%.3f service_p95=%.3f statement_p50=%.3f statement_p95=%.3f load_start=%.2f load_end=%.2f",
			label, n+1, a.Service.P50MS, a.Service.P95MS, a.Statement.P50MS, a.Statement.P95MS, a.LoadStart, a.LoadEnd)
		if !repeatMeasurement(a.Service.P95MS, threshold, busy) || n == maxRepeats {
			return attempts, busy <= busyLoad
		}
		if !waitForCalm(t, ctx) {
			return attempts, false
		}
	}
}

func indexDefinitions(t *testing.T, ctx context.Context, e *environment) map[string]string {
	t.Helper()
	rows, err := e.super.Query(ctx, `SELECT indexname, indexdef FROM pg_indexes WHERE schemaname = 'app'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	defs := map[string]string{}
	for rows.Next() {
		var name, def string
		if err := rows.Scan(&name, &def); err != nil {
			t.Fatal(err)
		}
		defs[name] = def
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return defs
}

// explain runs EXPLAIN (ANALYZE, BUFFERS) on the statement the service sent, with its arguments, as the role of the
// company, so row-level security shapes the plan the way it does in production.
func explain(t *testing.T, ctx context.Context, e *environment, tenantID uuid.UUID, ev event) string {
	t.Helper()
	var lines []string
	err := e.runner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		rows, err := tx.Query(ctx, "EXPLAIN (ANALYZE, BUFFERS) "+ev.SQL, ev.Args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err != nil {
				return err
			}
			lines = append(lines, line)
		}
		return rows.Err()
	})
	if err != nil {
		t.Fatalf("explain %s: %v", ev.Label, err)
	}
	return strings.Join(lines, "\n") + "\n"
}

func lastEvent(events []event, label string) (event, bool) {
	for i := len(events) - 1; i >= 0; i-- {
		if events[i].Label == label {
			return events[i], true
		}
	}
	return event{}, false
}

func artifactDir(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("PERFBENCH_ARTIFACT_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	return dir
}

// T-003-B801 (003/DD-6, ADR-032, S-1, R-2): the search by content without extensions, with 10,000 parties and 20,000
// phones in one company plus 50 other companies of 2,000 parties each. If the rule fails the phase stops: the way out
// is pg_trgm (ADR-032 section 6), as a new ADR the user approves; no index or query is changed here.
// Run alone with: PERFBENCH_ARTIFACT_DIR=<dir> go test -v -tags=bench -run '^TestPartySearchGate$' -timeout 90m ./internal/testsupport/perfbench/
func TestPartySearchGate(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 85*time.Minute)
	defer cancel()
	dir := artifactDir(t)
	e := newEnvironment(t, ctx)
	r := rand.New(rand.NewPCG(20261208, 3))

	main, _ := e.register(ctx, "gate/main")
	seeded := seedParties(t, ctx, e, main.Tenant.ID, 10000, r, true)
	for i := 0; i < 50; i++ {
		other, _ := e.register(ctx, fmt.Sprintf("gate/other/%02d", i+1))
		seedParties(t, ctx, e, other.Tenant.ID, 2000, r, false)
	}
	// What autovacuum would have done in a company that has been running for a while.
	if _, err := e.super.Exec(ctx, `VACUUM (ANALYZE) app.parties, app.party_roles, app.party_phones`); err != nil {
		t.Fatal(err)
	}
	var parties, phones, tenants int
	if err := e.super.QueryRow(ctx, `SELECT (SELECT count(*) FROM app.parties), (SELECT count(*) FROM app.party_phones), (SELECT count(DISTINCT tenant_id) FROM app.parties)`).Scan(&parties, &phones, &tenants); err != nil {
		t.Fatal(err)
	}
	if parties != 110000 || phones != 220000 || tenants != 51 {
		t.Fatalf("seeded parties=%d phones=%d companies=%d, want 110000, 220000 and 51", parties, phones, tenants)
	}
	t.Logf("BENCH seeded parties=%d phones=%d companies=%d (main company: 10000 parties, 20000 phones)", parties, phones, tenants)

	svc := party.NewService(e.runner, audit.NewRecorder(), party.NoLedgers{}, project.Usage{}, clock.Real{}, e.logger)
	admin := authz.Principal{TenantID: main.Tenant.ID, UserID: main.User.ID, SessionID: uuid.New(), Role: authz.RoleAdmin}
	indexdefs := indexDefinitions(t, ctx, e)
	var m1P95 []float64
	var planOK []bool
	m1Plans, m2Plans := map[string]bool{}, map[string]bool{}
	results := map[string]any{}

	// M-1: four terms, limit 21 (the service asks for limit + 1 rows with limit 20).
	var m1 []termResult
	for _, term := range []string{"mar", "zzqx", "4567", "m"} {
		res := termResult{Term: term}
		numeric := term[0] >= '0' && term[0] <= '9'
		query := `SELECT count(*) FROM app.parties p WHERE p.tenant_id = $1 AND (p.search_name LIKE $2 OR p.email_search LIKE $2)`
		if numeric {
			query = `SELECT count(*) FROM app.parties p WHERE p.tenant_id = $1 AND (p.search_name LIKE $2 OR p.email_search LIKE $2 OR p.tax_id LIKE $2
				OR EXISTS (SELECT 1 FROM app.party_phones ph WHERE ph.tenant_id = $1 AND ph.party_id = p.id AND ph.normalized_number LIKE $2))`
		}
		if err := e.super.QueryRow(ctx, query, main.Tenant.ID, "%"+term+"%").Scan(&res.Matches); err != nil {
			t.Fatal(err)
		}
		call := func(i int) partySample {
			s, err := timed(ctx, fmt.Sprintf("list/%s/%d", term, i), []string{"ListParties"}, func(ctx context.Context) error {
				page, err := svc.List(ctx, admin, party.ListFilter{Query: term, Limit: 20})
				if err == nil && res.Matches > 0 && len(page.Items) == 0 {
					return fmt.Errorf("term %q has %d matches and the page is empty", term, res.Matches)
				}
				return err
			})
			if err != nil {
				t.Fatalf("List(%q): %v", term, err)
			}
			return s
		}
		var quiet bool
		res.Attempts, quiet = measureCalm(t, ctx, "M-1 term="+term, searchP95LimitMS, func(i int) partySample { return call(i) })
		res.QuietRun = quiet
		// The plan of the statement as the service sent it.
		probe := call(0)
		ev, ok := lastEvent(probe.events, "ListParties")
		if !ok {
			t.Fatalf("no ListParties statement traced for %q", term)
		}
		plan := explain(t, ctx, e, main.Tenant.ID, ev)
		if err := os.WriteFile(filepath.Join(dir, "explain-m1-"+term+".txt"), []byte(plan), 0600); err != nil {
			t.Fatal(err)
		}
		res.FirstNode, res.TenantIdx = planStartsByTenantIndex(plan, indexdefs)
		m1Plans[term] = res.TenantIdx
		planOK = append(planOK, res.TenantIdx)
		m1P95 = append(m1P95, res.Attempts[len(res.Attempts)-1].Service.P95MS)
		m1 = append(m1, res)
		t.Logf("BENCH M-1 term=%q matches=%d explain_first=%s tenant_index=%t quiet_run=%t", term, res.Matches, res.FirstNode, res.TenantIdx, res.QuietRun)
	}
	results["m1"] = m1

	// M-2: five phones, an email and a document per probe; some values exist, some do not.
	probes := func(i int) party.DuplicateProbe {
		k := i
		if i < 0 {
			k = 1000 + -i
		}
		phones := []string{seeded.Phones[(k*37)%len(seeded.Phones)], seeded.Phones[(k*91+1)%len(seeded.Phones)]}
		for len(phones) < 5 {
			phones = append(phones, "+549"+digitsN(r, 10))
		}
		email, tax := "nadie"+strconv.Itoa(k)+"@example.test", digitsN(r, 8)
		if k%2 == 0 {
			email = seeded.Emails[k%len(seeded.Emails)]
		}
		if k%3 == 0 {
			tax = seeded.Taxes[k%len(seeded.Taxes)]
		}
		return party.DuplicateProbe{Phones: phones, Email: &email, TaxID: &tax}
	}
	dupLabels := []string{"FindPartiesByPhoneKeys", "FindPartiesByEmail", "FindPartiesByDocumentKey"}
	dupCall := func(i int) partySample {
		var found party.Duplicates
		s, err := timed(ctx, fmt.Sprintf("dup/%d", i), dupLabels, func(ctx context.Context) error {
			var err error
			found, err = svc.FindPossibleDuplicates(ctx, admin, probes(i))
			return err
		})
		if err != nil {
			t.Fatalf("FindPossibleDuplicates: %v", err)
		}
		// Party 0 of the seed is archived and has its role removed, so its coincidences may be hidden ones.
		if i == 0 && len(found.Matches)+found.HiddenMatchCount == 0 {
			t.Fatal("the probe 0 has values that exist and found nothing: the bench is not measuring a match")
		}
		return s
	}
	m2Attempts, m2Quiet := measureCalm(t, ctx, "M-2", duplicatesP95LimitMS, dupCall)
	probe := dupCall(0)
	for _, label := range dupLabels {
		ev, ok := lastEvent(probe.events, label)
		if !ok {
			t.Fatalf("no %s statement traced", label)
		}
		plan := explain(t, ctx, e, main.Tenant.ID, ev)
		if err := os.WriteFile(filepath.Join(dir, "explain-m2-"+label+".txt"), []byte(plan), 0600); err != nil {
			t.Fatal(err)
		}
		node, ok := planStartsByTenantIndex(plan, indexdefs)
		m2Plans[label] = ok
		planOK = append(planOK, ok)
		t.Logf("BENCH M-2 explain %s first=%s tenant_index=%t", label, node, ok)
	}
	m2P95 := m2Attempts[len(m2Attempts)-1].Service.P95MS
	results["m2"] = map[string]any{"attempts": m2Attempts, "quiet_run": m2Quiet, "explain_starts_by_tenant_index": m2Plans}

	conditions, passed := partySearchGateVerdict(m1P95, m2P95, planOK)
	results["conditions"] = map[string]bool{"m1_p95_le_50ms_each_term": conditions[0], "m2_p95_le_20ms": conditions[1], "explain_starts_by_tenant_index": conditions[2]}
	results["passed"] = passed
	logMeasurement(t, "T-003-B801", results)
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "results.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("BENCH gate T-003-B801 passed=%t conditions=%v", passed, conditions)
	if !passed {
		t.Errorf("BENCH gate T-003-B801 failed; report the numbers and the EXPLAIN and stop: the way out is a new ADR (pg_trgm), the decision is the user's")
	}
}

// textsearchFold is textsearch.Fold, the function the service uses to write search_name and email_search.
func textsearchFold(s string) string { return textsearch.Fold(s) }
