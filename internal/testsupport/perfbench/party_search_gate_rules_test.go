//go:build bench

package perfbench_test

import "testing"

// T-003-B801 (003/DD-6, ADR-032): the decision rule is the one fixed in tasks.md before measuring, with no tolerance.
func TestPartySearchGateDecisionRule(t *testing.T) {
	ok := []bool{true, true, true, true}
	for _, tc := range []struct {
		name     string
		m1       []float64
		m2       float64
		plans    []bool
		want     [3]bool
		wantPass bool
	}{
		{"all hold", []float64{10, 12, 30, 49}, 5, ok, [3]bool{true, true, true}, true},
		{"at the limits", []float64{50, 50, 50, 50}, 20, ok, [3]bool{true, true, true}, true},
		{"one term over 50 ms", []float64{10, 12, 50.001, 9}, 5, ok, [3]bool{false, true, true}, false},
		{"M-2 over 20 ms", []float64{10, 12, 30, 9}, 20.001, ok, [3]bool{true, false, true}, false},
		{"one plan does not start by a tenant index", []float64{10, 12, 30, 9}, 5, []bool{true, false, true, true}, [3]bool{true, true, false}, false},
		{"no measurement is not a pass", nil, 5, nil, [3]bool{false, true, false}, false},
	} {
		got, pass := partySearchGateVerdict(tc.m1, tc.m2, tc.plans)
		if got != tc.want || pass != tc.wantPass {
			t.Errorf("%s: conditions=%v pass=%t, want %v %t", tc.name, got, pass, tc.want, tc.wantPass)
		}
	}
}

// T-003-B801: what "the query starts by an index with tenant_id" means, read from the text of EXPLAIN.
func TestFirstAccessNode(t *testing.T) {
	for _, tc := range []struct {
		name, plan, kind, relation string
		ok                         bool
	}{
		{"index scan under a sort", "Limit  (cost=1..2 rows=21 width=9)\n  ->  Sort  (cost=1..2)\n        ->  Index Scan using parties_search_name_idx on parties p  (cost=0.29..8.31)\n              Index Cond: (tenant_id = $1)\n", "Index Scan", "parties_search_name_idx", true},
		{"bitmap index scan, not its heap", "Bitmap Heap Scan on parties p  (cost=4..5)\n  ->  Bitmap Index Scan on parties_email_idx  (cost=0..4)\n", "Bitmap Index Scan", "parties_email_idx", true},
		{"sequential scan", "Limit\n  ->  Sort\n        ->  Seq Scan on parties p  (cost=0..9)\n", "Seq Scan", "parties", true},
		{"index only scan", "Index Only Scan using party_phones_match_key_idx on party_phones ph\n", "Index Only Scan", "party_phones_match_key_idx", true},
		{"no scan node", "Result  (cost=0..0)\n", "", "", false},
	} {
		kind, relation, ok := firstAccessNode(tc.plan)
		if kind != tc.kind || relation != tc.relation || ok != tc.ok {
			t.Errorf("%s: got (%q, %q, %t), want (%q, %q, %t)", tc.name, kind, relation, ok, tc.kind, tc.relation, tc.ok)
		}
	}
}

func TestIndexLeadsWithTenant(t *testing.T) {
	for def, want := range map[string]bool{
		"CREATE INDEX parties_search_name_idx ON app.parties USING btree (tenant_id, search_name, id)":                                   true,
		"CREATE INDEX parties_email_idx ON app.parties USING btree (tenant_id, email) WHERE (email IS NOT NULL)":                         true,
		"CREATE UNIQUE INDEX parties_pkey ON app.parties USING btree (id)":                                                               false,
		"CREATE INDEX x ON app.parties USING btree (search_name, tenant_id)":                                                             false,
		"CREATE INDEX x ON app.parties USING btree (tenant_id)":                                                                          true,
		"CREATE INDEX party_roles_active_role_idx ON app.party_roles USING btree (tenant_id, role, party_id) WHERE (removed_at IS NULL)": true,
	} {
		if got := indexLeadsWithTenant(def); got != want {
			t.Errorf("indexLeadsWithTenant(%q) = %t, want %t", def, got, want)
		}
	}
}

// T-003-B801: the load average comes from `uptime`, whose decimal separator depends on the locale.
func TestParseLoadAverage(t *testing.T) {
	for _, tc := range []struct {
		out  string
		want float64
	}{
		{"22:20  up 8 days, 11:23, 2 users, load averages: 2,30 1,85 2,58", 2.30},
		{"22:20  up 8 days, 11:23, 2 users, load averages: 61.04 40.1 20.0", 61.04},
		{" 10:00:01 up 3 days,  2:11,  1 user,  load average: 0.52, 0.41, 0.30\n", 0.52},
	} {
		got, err := parseLoadAverage(tc.out)
		if err != nil || got != tc.want {
			t.Errorf("parseLoadAverage(%q) = %v, %v, want %v", tc.out, got, err, tc.want)
		}
	}
	if _, err := parseLoadAverage("no load here"); err == nil {
		t.Error("an output without a load average must be an error")
	}
}

// T-003-B801: a term is measured again only when it is over its threshold and the machine was busy.
func TestRepeatOnlyWhenOverAndBusy(t *testing.T) {
	for _, tc := range []struct {
		p95, threshold, load float64
		want                 bool
	}{
		{51, 50, 7, true},
		{51, 50, 6, false}, // load must be greater than 6
		{50, 50, 30, false},
		{10, 50, 30, false},
		{51, 50, 2, false}, // over the threshold on a quiet machine is a real failure
	} {
		if got := repeatMeasurement(tc.p95, tc.threshold, tc.load); got != tc.want {
			t.Errorf("repeatMeasurement(%v, %v, %v) = %t, want %t", tc.p95, tc.threshold, tc.load, got, tc.want)
		}
	}
}
