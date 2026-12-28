package queryrules

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Tables of the company configuration (spec 002): foreign key targets of later specs.
var configurationTables = map[string]bool{"stages": true, "categories": true, "catalog_items": true, "tenant_settings": true}
var partyTables = map[string]bool{"parties": true, "party_roles": true}

// Tables of spec 004: projects is the foreign key target of 005 to 010; the counter is locked in the same mode.
var projectTables = map[string]bool{"projects": true, "project_counters": true}

// Tables of spec 005: quotes are subresources that later specs reference and lock after the project, and the counter is locked in
// the same mode; the receipts never take a lock (005/data-model §3.7).
var quoteTables = map[string]bool{"quotes": true, "quote_counters": true}

// Analyze each SELECT scope separately: an unqualified lock on a JOIN locks
// every relation, while OF limits it to the named aliases (DD-40).
func rowLockErrors(file, name, sql string) []string {
	flat, subs := extractSubqueries(sql)
	var errors []string
	for _, sub := range subs {
		errors = append(errors, rowLockErrors(file, name, sub)...)
	}
	refs := regexp.MustCompile(`(?i)\b(?:FROM|JOIN)\s+(?:app\.)?(users|tenants|[a-z_][a-z0-9_]*)\b(?:\s+(?:AS\s+)?([a-z_][a-z0-9_]*))?`).FindAllStringSubmatch(flat, -1)
	locks := regexp.MustCompile(`(?i)\bFOR\s+(NO\s+KEY\s+UPDATE|KEY\s+SHARE|UPDATE|SHARE)(?:\s+OF\s+([a-z_][a-z0-9_]*(?:\s*,\s*[a-z_][a-z0-9_]*)*))?`).FindAllStringSubmatch(flat, -1)
	for _, lock := range locks {
		mode := strings.Join(strings.Fields(strings.ToUpper(lock[1])), " ")
		for _, ref := range refs {
			table, alias := strings.ToLower(ref[1]), strings.ToLower(ref[2])
			if strings.Contains(" where join left right inner outer on for order limit ", " "+alias+" ") || alias == "" {
				alias = table
			}
			selected := lock[2] == ""
			for _, target := range strings.Split(strings.ToLower(lock[2]), ",") {
				if strings.TrimSpace(target) == alias {
					selected = true
				}
			}
			if !selected {
				continue
			}
			if configurationTables[table] && mode != "NO KEY UPDATE" {
				errors = append(errors, "DD-40: configuration rows only FOR NO KEY UPDATE")
			}
			if partyTables[table] && mode != "NO KEY UPDATE" {
				errors = append(errors, "DD-40: party rows only FOR NO KEY UPDATE")
			}
			if projectTables[table] && mode != "NO KEY UPDATE" {
				errors = append(errors, "DD-40: project rows only FOR NO KEY UPDATE")
			}
			if quoteTables[table] && mode != "NO KEY UPDATE" {
				errors = append(errors, "DD-40: quote rows only FOR NO KEY UPDATE")
			}
			if table == "quote_commands" {
				errors = append(errors, "005/data-model §3.7: the receipts of the quotes never take a lock")
			}
			if table == "users" && mode != "NO KEY UPDATE" {
				errors = append(errors, "DD-40: users must use FOR NO KEY UPDATE")
			}
			tenantLockAllowed := name == "LockUsersTenant" && file == "internal/identity/store/users.sql" || name == "LockTenant" && file == "internal/tenant/store/queries.sql"
			if table == "tenants" && (mode != "NO KEY UPDATE" || !tenantLockAllowed) {
				errors = append(errors, "DD-40: only the named identity and tenant locks may lock tenants, with FOR NO KEY UPDATE")
			}
		}
	}
	return errors
}

func TestRowLockRuleScopes(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		fail bool
	}{
		{`SELECT * FROM app.users FOR UPDATE`, true},
		{`SELECT * FROM app.users FOR SHARE`, true},
		{`SELECT * FROM app.users FOR KEY SHARE`, true},
		{`SELECT * FROM app.users FOR NO KEY UPDATE`, false},
		{`SELECT * FROM app.user_tokens t JOIN app.users u ON u.id=t.user_id FOR UPDATE`, true},
		{`SELECT * FROM app.user_tokens t JOIN app.users u ON u.id=t.user_id FOR UPDATE OF t`, false},
		{`SELECT * FROM app.user_tokens t JOIN app.users u ON u.id=t.user_id FOR UPDATE OF u`, true},
		{`SELECT * FROM app.user_tokens WHERE user_id IN (SELECT id FROM app.users) FOR UPDATE`, false},
		{`SELECT * FROM app.user_tokens WHERE user_id IN (SELECT id FROM app.users FOR UPDATE)`, true},
		{`SELECT * FROM app.tenants FOR NO KEY UPDATE`, true},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			if got := len(rowLockErrors("internal/example/store/queries.sql", "Example", tc.sql)) > 0; got != tc.fail {
				t.Fatalf("violations=%v", got)
			}
		})
	}
	if errs := rowLockErrors("internal/identity/store/users.sql", "LockUsersTenant", `SELECT id FROM app.tenants FOR NO KEY UPDATE`); len(errs) != 0 {
		t.Fatal(errs)
	}
	for _, mode := range []string{"UPDATE", "SHARE", "KEY SHARE", "NO KEY UPDATE"} {
		errs := rowLockErrors("internal/tenant/store/queries.sql", "LockTenant", `SELECT * FROM app.tenants WHERE id = @tenant_id FOR `+mode)
		if (len(errs) > 0) != (mode != "NO KEY UPDATE") {
			t.Fatalf("tenant mode %s: %v", mode, errs)
		}
	}
}

// T-003-B103 (003/INV-7, 003/DD-1): party rows are FK targets and only use the lock mode that permits FK KEY SHARE.
func TestPartyRowLocks(t *testing.T) {
	for _, table := range []string{"parties", "party_roles"} {
		for _, mode := range []string{"UPDATE", "SHARE", "KEY SHARE", "NO KEY UPDATE"} {
			got := rowLockErrors("internal/party/store/queries.sql", "LockParty", `SELECT id FROM app.`+table+` FOR `+mode)
			if mode == "NO KEY UPDATE" {
				if len(got) != 0 {
					t.Errorf("%s FOR %s: %v, want none", table, mode, got)
				}
			} else if len(got) != 1 || got[0] != "DD-40: party rows only FOR NO KEY UPDATE" {
				t.Errorf("%s FOR %s: %v, want party lock violation", table, mode, got)
			}
		}
	}
	upsert := `INSERT INTO app.party_roles (tenant_id, party_id, role) VALUES (@tenant_id, @party_id, 'customer')
		ON CONFLICT (tenant_id, party_id, role) DO UPDATE SET removed_at = NULL`
	if got := rowLockErrors("internal/party/store/queries.sql", "AssignPartyRole", upsert); len(got) != 0 {
		t.Errorf("role reactivation upsert: %v, want no lock violation", got)
	}
}

// T-004-B101 (004/DD-4, INV-3): projects and their counter are only locked FOR NO KEY UPDATE, the mode that lets the foreign
// keys of the tables of later specs take their KEY SHARE.
func TestProjectRowLocks(t *testing.T) {
	for _, table := range []string{"projects", "project_counters"} {
		for _, mode := range []string{"UPDATE", "SHARE", "KEY SHARE", "NO KEY UPDATE"} {
			got := rowLockErrors("internal/project/store/projects.sql", "LockProject", `SELECT id FROM app.`+table+` WHERE tenant_id = @tenant_id FOR `+mode)
			if mode == "NO KEY UPDATE" {
				if len(got) != 0 {
					t.Errorf("%s FOR %s: %v, want none", table, mode, got)
				}
			} else if len(got) != 1 || got[0] != "DD-40: project rows only FOR NO KEY UPDATE" {
				t.Errorf("%s FOR %s: %v, want project lock violation", table, mode, got)
			}
		}
	}
}

// T-002-B103 (002/INV-8, DD-40 of 001): stages, categories, catalog_items and tenant_settings are lock
// targets of foreign keys of later specs (or of the lock that serializes the configuration), so they are
// only locked FOR NO KEY UPDATE, in any query and any store file.
func TestConfigurationRowLocks(t *testing.T) {
	const message = "DD-40: configuration rows only FOR NO KEY UPDATE"
	for _, table := range []string{"stages", "categories", "catalog_items", "tenant_settings"} {
		for _, mode := range []string{"UPDATE", "SHARE", "KEY SHARE", "NO KEY UPDATE"} {
			sql := `SELECT id FROM app.` + table + ` WHERE tenant_id = @tenant_id FOR ` + mode
			errs := rowLockErrors("internal/settings/store/queries.sql", "LockSomething", sql)
			if mode == "NO KEY UPDATE" {
				if len(errs) != 0 {
					t.Errorf("%s FOR %s: violations %v, want none", table, mode, errs)
				}
				continue
			}
			if len(errs) != 1 || errs[0] != message {
				t.Errorf("%s FOR %s: violations %v, want [%q]", table, mode, errs, message)
			}
		}
	}
	for _, tc := range []struct {
		name string
		sql  string
		fail bool
	}{
		{"unqualified table", `SELECT id FROM stages FOR UPDATE`, true},
		{"alias with AS", `SELECT s.id FROM app.stages AS s FOR SHARE`, true},
		{"join locks both without OF", `SELECT c.id FROM app.categories c JOIN app.catalog_items i ON i.tenant_id = c.tenant_id FOR UPDATE`, true},
		{"join locking only another configuration table", `SELECT c.id FROM app.categories c JOIN app.stages s ON s.tenant_id = c.tenant_id FOR UPDATE OF s`, true},
		{"join with OF on a configuration table", `SELECT c.id FROM app.categories c JOIN app.users u ON u.tenant_id = c.tenant_id FOR NO KEY UPDATE OF c`, false},
		{"join with NO KEY UPDATE OF one of two configuration tables", `SELECT c.id FROM app.categories c JOIN app.stages s ON s.tenant_id = c.tenant_id FOR NO KEY UPDATE OF c`, false},
		{"configuration table inside a subquery", `SELECT 1 WHERE EXISTS (SELECT 1 FROM app.catalog_items FOR KEY SHARE)`, true},
		{"read without lock", `SELECT id FROM app.stages WHERE tenant_id = @tenant_id`, false},
		{"locking a different table with FOR UPDATE", `SELECT * FROM app.user_tokens WHERE user_id IN (SELECT id FROM app.stages) FOR UPDATE`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := len(rowLockErrors("internal/settings/store/queries.sql", "Example", tc.sql)) > 0; got != tc.fail {
				t.Fatalf("violations=%v, want %v", got, tc.fail)
			}
		})
	}
}

// DD-40's two tenant lock queries are allowlisted by name and owning SQL file.
func TestTenantLockAllowlist(t *testing.T) {
	for _, owner := range []struct{ file, name string }{
		{"internal/identity/store/users.sql", "LockUsersTenant"},
		{"internal/tenant/store/queries.sql", "LockTenant"},
	} {
		for _, mode := range []string{"NO KEY UPDATE", "UPDATE", "SHARE", "KEY SHARE"} {
			sql := "SELECT * FROM app.tenants FOR " + mode
			if got := len(rowLockErrors(owner.file, owner.name, sql)); (got == 0) != (mode == "NO KEY UPDATE") {
				t.Fatalf("%s %s: violations=%d", owner.name, mode, got)
			}
			if len(rowLockErrors(owner.file, "UnexpectedTenantLock", sql)) == 0 {
				t.Fatal("unnamed exception admitted a tenant lock")
			}
			if len(rowLockErrors("internal/other/store/queries.sql", owner.name, sql)) == 0 {
				t.Fatal("exception admitted a lock outside its owning store")
			}
		}
	}
}

// T-B604 R0 (DD-40): store queries take only the allowed row locks.
func TestStoreQueriesUseAllowedRowLocks(t *testing.T) {
	root := "../../.."
	err := filepath.WalkDir(filepath.Join(root, "internal"), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Base(filepath.Dir(p)) != "store" || filepath.Ext(p) != ".sql" {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		for _, q := range splitQueries(string(data)) {
			for _, detail := range rowLockErrors(filepath.ToSlash(rel), q.name, q.sql) {
				t.Errorf("%s:%d %s: %s", rel, q.line, q.name, detail)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// T-004-B203 (004/DD-4, INV-7): the SQL of projects only ever locks the project and its counter, never a row of the settings, the
// parties, the tenants or the users it points at (those locks belong to their modules, taken before the project), and the
// two queries that settings and party ask for their guards read with no lock at all: they only consult.
func TestProjectStoreLocksOnlyItsOwnRows(t *testing.T) {
	files, err := filepath.Glob("../../project/store/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("project store SQL files: %v %v", files, err)
	}
	lock := regexp.MustCompile(`(?i)\bFOR\s+(?:NO\s+KEY\s+UPDATE|KEY\s+SHARE|UPDATE|SHARE)\b`)
	tables := regexp.MustCompile(`(?i)\b(?:FROM|JOIN)\s+(?:app\.)?([a-z_][a-z0-9_]*)`)
	own := map[string]bool{"projects": true, "project_counters": true}
	consultOnly := map[string]bool{"StageHasProjects": true, "CustomerHasUnarchivedProjects": true}
	seen := map[string]bool{}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, q := range splitQueries(string(data)) {
			seen[q.name] = true
			locks := lock.MatchString(q.sql)
			if consultOnly[q.name] && locks {
				t.Errorf("%s: a guard query must not lock", q.name)
			}
			if !locks {
				continue
			}
			for _, m := range tables.FindAllStringSubmatch(q.sql, -1) {
				if !own[strings.ToLower(m[1])] {
					t.Errorf("%s locks a statement that reads %s: a project query may only lock projects and project_counters", q.name, m[1])
				}
			}
		}
	}
	for name := range consultOnly {
		if !seen[name] {
			t.Errorf("guard query %s does not exist in the project store", name)
		}
	}
}

// T-005-B101 (005/DD-2, DD-5, INV-18): quotes and their counter are only locked FOR NO KEY UPDATE, and the receipts never; the SQL of
// quotes only ever locks its own rows, never a project, a setting, a party, a tenant or a user (the project is locked by its own
// module, through LockCommercialProjectInTx).
func TestQuoteRowLocks(t *testing.T) {
	for _, table := range []string{"quotes", "quote_counters"} {
		for _, mode := range []string{"UPDATE", "SHARE", "KEY SHARE", "NO KEY UPDATE"} {
			got := rowLockErrors("internal/quote/store/quotes.sql", "LockQuote", `SELECT id FROM app.`+table+` WHERE tenant_id = @tenant_id FOR `+mode)
			if mode == "NO KEY UPDATE" {
				if len(got) != 0 {
					t.Errorf("%s FOR %s: %v, want none", table, mode, got)
				}
			} else if len(got) != 1 || got[0] != "DD-40: quote rows only FOR NO KEY UPDATE" {
				t.Errorf("%s FOR %s: %v, want quote lock violation", table, mode, got)
			}
		}
	}
	if got := rowLockErrors("internal/quote/store/quotes.sql", "LockReceipt", `SELECT id FROM app.quote_commands FOR NO KEY UPDATE`); len(got) != 1 {
		t.Errorf("a lock on the receipts: %v, want one violation", got)
	}
	files, err := filepath.Glob("../../quote/store/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("quote store SQL files: %v %v", files, err)
	}
	lock := regexp.MustCompile(`(?i)\bFOR\s+(?:NO\s+KEY\s+UPDATE|KEY\s+SHARE|UPDATE|SHARE)\b`)
	tables := regexp.MustCompile(`(?i)\b(?:FROM|JOIN)\s+(?:app\.)?([a-z_][a-z0-9_]*)`)
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, q := range splitQueries(string(data)) {
			for _, m := range tables.FindAllStringSubmatch(q.sql, -1) {
				if !strings.HasPrefix(strings.ToLower(m[1]), "quote") {
					t.Errorf("%s reads %s: the SQL of quotes reads only its own tables", q.name, m[1])
				}
			}
			if !lock.MatchString(q.sql) {
				continue
			}
			for _, m := range tables.FindAllStringSubmatch(q.sql, -1) {
				if !quoteTables[strings.ToLower(m[1])] {
					t.Errorf("%s locks a statement that reads %s: a quote query may only lock quotes and quote_counters", q.name, m[1])
				}
			}
		}
	}
}
