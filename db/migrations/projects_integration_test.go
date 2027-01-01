//go:build integration

package migrations_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/testsupport/fixture"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// projectRefs are the rows a project of company c points at: its customer role, its stage and its user.
type projectRefs struct {
	partyID, stageID, userID uuid.UUID
}

// newProjectRefs creates, inside tx (already the role of c), a customer party with an active customer role and
// a stage. The user is the one of the fixture company.
func newProjectRefs(t *testing.T, tx pgx.Tx, c fixture.Company) projectRefs {
	t.Helper()
	ctx := context.Background()
	refs := projectRefs{userID: c.UserID}
	if err := tx.QueryRow(ctx, `INSERT INTO app.parties (tenant_id, name, search_name, kind)
		VALUES ($1, 'Customer fixture', 'customer fixture', 'person') RETURNING id`, c.ID).Scan(&refs.partyID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO app.party_roles (tenant_id, party_id, role) VALUES ($1, $2, 'customer')`, c.ID, refs.partyID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO app.stages (tenant_id, name, type, color, position)
		VALUES ($1, 'Project fixture stage', 'open', 'blue', 9) RETURNING id`, c.ID).Scan(&refs.stageID); err != nil {
		t.Fatal(err)
	}
	return refs
}

const insertProject = `INSERT INTO app.projects (tenant_id, number, name, search_name, customer_id, stage_id, currency, origin, revision,
		request_id, request_actor_id, request_hash)
	VALUES ($1, $2, 'Obra', 'obra', $3, $4, 'ARS', 'normal', 1, $5, $6, repeat('a', 64))`

func beginAs(t *testing.T, c fixture.Company) pgx.Tx {
	t.Helper()
	ctx := context.Background()
	tx, err := pgtest.AppPool(t).Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })
	if err := fixture.SetRole(ctx, tx, c.Role); err != nil {
		t.Fatal(err)
	}
	return tx
}

// T-004-B101 (ADR-034, INV-5, INV-16): the company role reads and inserts projects, their stage changes and the
// counters, and never deletes or rewrites history.
func TestProjectsSchemaAndTenantPrivileges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	tx := beginAs(t, c)
	refs := newProjectRefs(t, tx, c)
	var projectID uuid.UUID
	if err := tx.QueryRow(ctx, insertProject+` RETURNING id`, c.ID, 100, refs.partyID, refs.stageID, uuid.New(), refs.userID).Scan(&projectID); err != nil {
		t.Fatalf("insert project: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO app.project_stage_changes (tenant_id, project_id, to_stage_id, to_name, to_type, actor_user_id)
		VALUES ($1, $2, $3, 'Presupuesto', 'open', $4)`, c.ID, projectID, refs.stageID, refs.userID); err != nil {
		t.Fatalf("insert stage change: %v", err)
	}
	// The company of the fixture already has its counter and its first project.
	var counters int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.project_counters WHERE tenant_id = $1`, c.ID).Scan(&counters); err != nil || counters != 1 {
		t.Fatalf("counters of the company: %d (err %v), want 1", counters, err)
	}
	for _, tc := range []struct {
		statement string
		arg       uuid.UUID
	}{
		{`DELETE FROM app.projects WHERE id = $1`, projectID},
		{`DELETE FROM app.project_stage_changes WHERE project_id = $1`, projectID},
		{`DELETE FROM app.project_counters WHERE tenant_id = $1`, c.ID},
		{`UPDATE app.project_stage_changes SET to_name = 'x' WHERE project_id = $1`, projectID},
	} {
		expectSQLState(t, tx, "42501", "", tc.statement, tc.arg)
	}
	if _, err := tx.Exec(ctx, `UPDATE app.project_counters SET last_number = 2, updated_at = now() WHERE tenant_id = $1`, c.ID); err != nil {
		t.Errorf("update counter: %v, want allowed", err)
	}
}

// T-004-B101 (ADR-034, INV-5, INV-16): UPDATE is granted per column; identity, number, origin and the request
// columns are never updatable, and stage changes have no UPDATE at all.
func TestProjectUpdateColumnPrivilegesAreExact(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	want := map[string]map[string]bool{
		"project_counters": {"last_number": true, "updated_at": true},
		"projects": {
			"name": true, "search_name": true, "customer_id": true, "currency": true, "stage_id": true, "address": true,
			"search_address": true, "estimated_delivery_date": true, "description": true, "revision": true,
			"archived_at": true, "updated_at": true,
		},
		"project_stage_changes": {},
	}
	pool := pgtest.OwnerPool(t)
	for table, mutable := range want {
		rows, err := pool.Query(ctx, `SELECT a.attname, has_column_privilege('crm_tenant', c.oid, a.attnum, 'UPDATE')
			FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE n.nspname = 'app' AND c.relname = $1 AND a.attnum > 0 AND NOT a.attisdropped`, table)
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for rows.Next() {
			var column string
			var hasUpdate bool
			if err := rows.Scan(&column, &hasUpdate); err != nil {
				rows.Close()
				t.Fatal(err)
			}
			seen[column] = true
			if hasUpdate != mutable[column] {
				t.Errorf("crm_tenant UPDATE on app.%s.%s = %v, want %v", table, column, hasUpdate, mutable[column])
			}
		}
		rows.Close()
		if len(seen) == 0 {
			t.Errorf("app.%s does not exist", table)
		}
		for column := range mutable {
			if !seen[column] {
				t.Errorf("app.%s.%s is not a column", table, column)
			}
		}
	}
}

// T-004-B101 (FR-008, FR-013, INV-2, INV-5): the database defends the stored shape of the three tables.
func TestProjectConstraints(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	setup := beginAs(t, c)
	refs := newProjectRefs(t, setup, c)
	if err := setup.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	other := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	otherTx := beginAs(t, other)
	otherRefs := newProjectRefs(t, otherTx, other)
	if err := otherTx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	const columns = `(tenant_id, number, name, search_name, customer_id, stage_id, currency, origin, revision, request_id, request_actor_id, request_hash`
	row := func(extraCols, extraVals string) string {
		return `INSERT INTO app.projects ` + columns + extraCols + `) VALUES ($1, $2, 'Obra', 'obra', $3, $4, 'ARS', 'normal', 1, $5, $6, repeat('a', 64)` + extraVals + `)`
	}
	type args = []any
	cases := []struct {
		name, setup, sql, constraint string
		with                         func(a args) args // arguments of sql, from the defaults of the setup
	}{
		{name: "valid project", sql: insertProject},
		{name: "number zero", sql: insertProject, with: func(a args) args { a[1] = 0; return a }, constraint: "projects_number_chk"},
		{name: "number above exact range", sql: insertProject, with: func(a args) args { a[1] = int64(9007199254740992); return a }, constraint: "projects_number_chk"},
		{name: "maximum exact number", sql: insertProject, with: func(a args) args { a[1] = int64(9007199254740991); return a }},
		{name: "duplicate number in company", setup: insertProject, sql: insertProject, constraint: "projects_tenant_number_key",
			with: func(a args) args { a[4] = uuid.New(); return a }},
		{name: "duplicate request in company", setup: insertProject, sql: insertProject, constraint: "projects_tenant_request_key",
			with: func(a args) args { a[1] = 101; return a }},
		{name: "empty name", sql: strings.Replace(insertProject, "'Obra', 'obra'", "'', 'obra'", 1), constraint: "projects_name_chk"},
		{name: "name over limit", sql: strings.Replace(insertProject, "'Obra', 'obra'", "repeat('n', 121), 'obra'", 1), constraint: "projects_name_chk"},
		{name: "search name over limit", sql: strings.Replace(insertProject, "'Obra', 'obra'", "'Obra', repeat('n', 481)", 1), constraint: "projects_search_name_chk"},
		{name: "invalid currency", sql: strings.Replace(insertProject, "'ARS'", "'EUR'", 1), constraint: "projects_currency_chk"},
		{name: "invalid origin", sql: strings.Replace(insertProject, "'normal'", "'imported'", 1), constraint: "projects_origin_chk"},
		{name: "ongoing origin is storable", sql: strings.Replace(insertProject, "'normal'", "'ongoing'", 1)},
		{name: "revision zero", sql: strings.Replace(insertProject, "'normal', 1,", "'normal', 0,", 1), constraint: "projects_revision_chk"},
		{name: "short request hash", sql: strings.Replace(insertProject, "repeat('a', 64)", "'abc'", 1), constraint: "projects_request_hash_chk"},
		{name: "customer role must be customer", sql: row(", customer_role", ", 'supplier'"), constraint: "projects_customer_role_chk"},
		{name: "empty address", sql: row(", address, search_address", ", '', 'x'"), constraint: "projects_address_chk"},
		{name: "address over limit", sql: row(", address, search_address", ", repeat('a', 301), 'x'"), constraint: "projects_address_chk"},
		{name: "address without search address", sql: row(", address", ", 'Calle 1'"), constraint: "projects_search_address_pair_chk"},
		{name: "search address without address", sql: row(", search_address", ", 'calle 1'"), constraint: "projects_search_address_pair_chk"},
		{name: "search address over limit", sql: row(", address, search_address", ", 'Calle 1', repeat('a', 1201)"), constraint: "projects_search_address_chk"},
		{name: "empty description", sql: row(", description", ", ''"), constraint: "projects_description_chk"},
		{name: "description over limit", sql: row(", description", ", repeat('d', 2001)"), constraint: "projects_description_chk"},
		{name: "delivery date and description", sql: row(", estimated_delivery_date, description", ", '2020-02-29', 'Medidas'")},
		{name: "customer of another company", sql: insertProject, constraint: "projects_customer_fk",
			with: func(a args) args { a[2] = otherRefs.partyID; return a }},
		{name: "stage of another company", sql: insertProject, constraint: "projects_stage_fk",
			with: func(a args) args { a[3] = otherRefs.stageID; return a }},
		{name: "actor of another company", sql: insertProject, constraint: "projects_request_actor_fk",
			with: func(a args) args { a[5] = other.UserID; return a }},
		{name: "counter negative", sql: `INSERT INTO app.project_counters (tenant_id, last_number) VALUES ($1, -1)`, constraint: "project_counters_last_number_chk"},
		{name: "counter above exact range", sql: `INSERT INTO app.project_counters (tenant_id, last_number) VALUES ($1, 9007199254740992)`, constraint: "project_counters_last_number_chk"},
		{name: "one counter per company",
			sql: `INSERT INTO app.project_counters (tenant_id, last_number) VALUES ($1, 0)`, constraint: "project_counters_tenant_id_key"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tx := beginAs(t, c)
			args := args{c.ID, 100, refs.partyID, refs.stageID, uuid.New(), refs.userID}
			if tc.setup != "" {
				if _, err := tx.Exec(ctx, tc.setup, sqlArgs(tc.setup, args)...); err != nil {
					t.Fatalf("setup: %v", err)
				}
			}
			if tc.with != nil {
				args = tc.with(args)
			}
			if tc.constraint == "" {
				if _, err := tx.Exec(ctx, tc.sql, sqlArgs(tc.sql, args)...); err != nil {
					t.Fatalf("want success: %v", err)
				}
				return
			}
			code := "23514"
			switch {
			case strings.HasSuffix(tc.constraint, "_key"):
				code = "23505"
			case strings.HasSuffix(tc.constraint, "_fk"):
				code = "23503"
			}
			expectSQLState(t, tx, code, tc.constraint, tc.sql, sqlArgs(tc.sql, args)...)
		})
	}
}

// T-004-B101 (ADR-034, INV-5): a stage change keeps both snapshots or the origin one is absent, never half of it.
func TestProjectStageChangeConstraints(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	tx := beginAs(t, c)
	refs := newProjectRefs(t, tx, c)
	var projectID uuid.UUID
	if err := tx.QueryRow(ctx, insertProject+` RETURNING id`, c.ID, 100, refs.partyID, refs.stageID, uuid.New(), refs.userID).Scan(&projectID); err != nil {
		t.Fatal(err)
	}
	const head = `INSERT INTO app.project_stage_changes (tenant_id, project_id, from_stage_id, from_name, from_type, to_stage_id, to_name, to_type, actor_user_id) VALUES ($1, $2, `
	for _, tc := range []struct{ name, values, constraint string }{
		{"creation event", `NULL, NULL, NULL, $3, 'Presupuesto', 'open', $4)`, ""},
		{"move event", `$3, 'Presupuesto', 'open', $3, 'Final', 'won', $4)`, ""},
		{"from name without type", `$3, 'Presupuesto', NULL, $3, 'Final', 'won', $4)`, "project_stage_changes_from_snapshot_chk"},
		{"from stage without snapshot", `$3, NULL, NULL, $3, 'Final', 'won', $4)`, "project_stage_changes_from_snapshot_chk"},
		{"invalid from type", `$3, 'Presupuesto', 'closed', $3, 'Final', 'won', $4)`, "project_stage_changes_from_type_chk"},
		{"invalid to type", `NULL, NULL, NULL, $3, 'Final', 'closed', $4)`, "project_stage_changes_to_type_chk"},
		{"to name over limit", `NULL, NULL, NULL, $3, repeat('n', 61), 'open', $4)`, "project_stage_changes_to_name_chk"},
		{"empty to name", `NULL, NULL, NULL, $3, '', 'open', $4)`, "project_stage_changes_to_name_chk"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			statement := head + tc.values
			if tc.constraint == "" {
				if _, err := tx.Exec(ctx, "SAVEPOINT ok"); err != nil {
					t.Fatal(err)
				}
				if _, err := tx.Exec(ctx, statement, c.ID, projectID, refs.stageID, refs.userID); err != nil {
					t.Errorf("want success: %v", err)
				}
				if _, err := tx.Exec(ctx, "ROLLBACK TO SAVEPOINT ok"); err != nil {
					t.Fatal(err)
				}
				return
			}
			expectSQLState(t, tx, "23514", tc.constraint, statement, c.ID, projectID, refs.stageID, refs.userID)
		})
	}
}

// T-004-B101 (001/INV-07, INV-1): WITH CHECK rejects a forged tenant and the composite FKs reject a project of
// A that points at the customer, stage, user or project of B.
func TestProjectTenantIsolationWithCheck(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	b := fixture.NewCompanyWithoutLedgerData(t, pgtest.AppPool(t))
	setupB := beginAs(t, b)
	refsB := newProjectRefs(t, setupB, b)
	var projectB uuid.UUID
	if err := setupB.QueryRow(ctx, insertProject+` RETURNING id`, b.ID, 100, refsB.partyID, refsB.stageID, uuid.New(), refsB.userID).Scan(&projectB); err != nil {
		t.Fatal(err)
	}
	if err := setupB.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	setupA := beginAs(t, a)
	refsA := newProjectRefs(t, setupA, a)
	if err := setupA.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	tx := beginAs(t, a)
	expectSQLState(t, tx, "42501", "", insertProject, b.ID, 100, refsB.partyID, refsB.stageID, uuid.New(), refsB.userID)
	expectSQLState(t, tx, "23503", "projects_customer_fk", insertProject, a.ID, 100, refsB.partyID, refsA.stageID, uuid.New(), refsA.userID)
	expectSQLState(t, tx, "23503", "project_stage_changes_project_fk",
		`INSERT INTO app.project_stage_changes (tenant_id, project_id, to_stage_id, to_name, to_type, actor_user_id) VALUES ($1, $2, $3, 'x', 'open', $4)`,
		a.ID, projectB, refsA.stageID, refsA.userID)
	var visible int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.projects WHERE id = $1`, projectB).Scan(&visible); err != nil || visible != 0 {
		t.Errorf("A sees %d rows of B's project (err %v), want 0", visible, err)
	}
}

// T-004-B101 (ADR-034): the named constraints and the indexes of the design exist, because services map them.
func TestProjectTablesNamedIndexesExist(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := pgtest.OwnerPool(t)
	defs := map[string][]string{
		"projects_number_idx":            {"(tenant_id, number DESC, id)"},
		"projects_stage_idx":             {"(tenant_id, stage_id, number DESC, id)", "WHERE (archived_at IS NULL)"},
		"projects_customer_idx":          {"(tenant_id, customer_id, number DESC, id)"},
		"projects_search_name_idx":       {"(tenant_id, search_name, id)"},
		"projects_delivery_date_idx":     {"(tenant_id, estimated_delivery_date, id)", "WHERE (archived_at IS NULL)"},
		"project_stage_changes_idx":      {"(tenant_id, project_id, created_at DESC, id DESC)"},
		"projects_tenant_request_key":    {"UNIQUE", "(tenant_id, request_id)"},
		"projects_tenant_number_key":     {"UNIQUE", "(tenant_id, number)"},
		"projects_tenant_id_id_key":      {"UNIQUE", "(tenant_id, id)"},
		"project_counters_tenant_id_key": {"UNIQUE", "(tenant_id)"},
	}
	names := make([]string, 0, len(defs))
	for name := range defs {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		var def string
		if err := pool.QueryRow(ctx, `SELECT indexdef FROM pg_indexes WHERE schemaname = 'app' AND indexname = $1`, name).Scan(&def); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for _, part := range defs[name] {
			if !strings.Contains(def, part) {
				t.Errorf("%s = %s, want to contain %s", name, def, part)
			}
		}
	}
}
