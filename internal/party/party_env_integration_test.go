//go:build integration

package party_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/netip"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

// testClock is the injected clock: a test moves time by hand to see which rows an operation touches.
type testClock struct {
	mu sync.Mutex
	at time.Time
}

func newTestClock() *testClock {
	return &testClock{at: time.Date(2026, 5, 4, 10, 0, 0, 0, time.UTC)}
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

func (c *testClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = c.at.Add(d)
}

// company is a registered-like company: role, tenant, one administrator and one operator. The party module
// does not import tenant or settings, not even in tests, so the rows are written directly.
type company struct {
	ID       uuid.UUID
	Admin    authz.Principal
	Operator authz.Principal
}

// noRoleUsagePort is a customer with no projects: party never imports project, not even in tests. The guard of 004 is tested
// in role_usage_integration_test.go with a stand-in that says yes.
type noRoleUsagePort struct{}

func (noRoleUsagePort) HasUnarchivedProjects(context.Context, db.Tx, uuid.UUID, uuid.UUID) (bool, error) {
	return false, nil
}

func testRunner(t *testing.T) db.TxRunner {
	t.Helper()
	return db.NewTxRunner(pgtest.AppPool(t))
}

func newService(t *testing.T, clk *testClock) *party.Service {
	t.Helper()
	return newServiceWith(t, clk, audit.NewRecorder(), party.NoLedgers{})
}

func newServiceWith(t *testing.T, clk *testClock, recorder audit.Recorder, balances party.RoleBalances) *party.Service {
	t.Helper()
	return party.NewService(testRunner(t), recorder, balances, noRoleUsagePort{}, clk, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func newCompany(t *testing.T) company {
	t.Helper()
	c := company{ID: uuid.New()}
	adminID, operatorID := uuid.New(), uuid.New()
	err := testRunner(t).InSystemTx(context.Background(), db.RoleSignup, func(ctx context.Context, tx db.Tx) error {
		var role string
		if err := tx.QueryRow(ctx, `SELECT provisioning.provision_tenant_role($1)`, c.ID).Scan(&role); err != nil {
			return err
		}
		if err := tx.AsTenant(ctx, c.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO app.tenants (id, name, base_currency, industry_template_code, industry_template_version)
			VALUES ($1, 'Empresa', 'ARS', 'generic', 1)`, c.ID); err != nil {
			return err
		}
		for _, u := range []struct {
			id   uuid.UUID
			role string
		}{{adminID, "admin"}, {operatorID, "operator"}} {
			if _, err := tx.Exec(ctx, `INSERT INTO app.users (id, tenant_id, email, name, password_hash, role, status)
				VALUES ($1, $2, $3, 'Usuario', '$argon2id$fixture', $4, 'active')`,
				u.id, c.ID, u.id.String()+"@example.test", u.role); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("new company: %v", err)
	}
	c.Admin = authz.Principal{TenantID: c.ID, UserID: adminID, SessionID: uuid.New(), Role: authz.RoleAdmin}
	c.Operator = authz.Principal{TenantID: c.ID, UserID: operatorID, SessionID: uuid.New(), Role: authz.RoleOperator}
	return c
}

// env is a company with a service over it.
type env struct {
	t    *testing.T
	clk  *testClock
	svc  *party.Service
	co   company
	meta party.RequestMeta
}

func newEnv(t *testing.T) *env {
	t.Helper()
	clk := newTestClock()
	return &env{t: t, clk: clk, svc: newService(t, clk), co: newCompany(t),
		meta: party.RequestMeta{IP: netip.MustParseAddr("192.0.2.40"), UserAgent: "party-test/1.0"}}
}

func ptr[T any](v T) *T { return &v }

// create creates a party as the administrator, with the roles given, and fails the test on any error.
func (e *env) create(name string, phones []string, email string, roles ...party.Role) party.Party {
	e.t.Helper()
	in := party.NewParty{Name: name, Roles: roles}
	for _, p := range phones {
		in.Phones = append(in.Phones, party.PhoneInput{Number: p})
	}
	if email != "" {
		in.Email = ptr(email)
	}
	got, err := e.svc.Create(context.Background(), e.co.Admin, in, e.meta)
	if err != nil {
		e.t.Fatalf("Create(%q): %v", name, err)
	}
	return got
}

func (e *env) get(who authz.Principal, id uuid.UUID) (party.Party, error) {
	return e.svc.Get(context.Background(), who, id)
}

func (e *env) update(who authz.Principal, id uuid.UUID, ch party.Changes) (party.Party, error) {
	return e.svc.Update(context.Background(), who, id, ch, e.meta)
}

func (e *env) list(who authz.Principal, f party.ListFilter) party.Page {
	e.t.Helper()
	if f.Limit == 0 {
		f.Limit = 100
	}
	page, err := e.svc.List(context.Background(), who, f)
	if err != nil {
		e.t.Fatalf("List(%+v): %v", f, err)
	}
	return page
}

// names are the names of a page, in order.
func names(p party.Page) []string {
	out := make([]string, len(p.Items))
	for i, it := range p.Items {
		out[i] = it.Name
	}
	return out
}

// archiveBySQL archives a party directly with the instant the test chooses, for the tests of search and listing that
// do not go through Archive.
func archiveBySQL(t *testing.T, tenantID, id uuid.UUID, at time.Time) {
	t.Helper()
	err := testRunner(t).InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE app.parties SET archived_at = $3 WHERE tenant_id = $1 AND id = $2`, tenantID, id, at)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func equal(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s = %v, want %v", what, got, want)
	}
}

func wantFieldErrors(t *testing.T, err error, want party.FieldErrors) {
	t.Helper()
	var fields party.FieldErrors
	if !errors.As(err, &fields) || !reflect.DeepEqual(fields, want) {
		t.Fatalf("error = %v, want FieldErrors%v", err, want)
	}
}

// auditRow is one audit_log row as the company sees it.
type auditRow struct {
	Action     string
	ActorID    *uuid.UUID
	TargetType string
	TargetID   *uuid.UUID
	Data       map[string]any
	IP         *netip.Addr
	UserAgent  string
}

func readAudit(t *testing.T, tenantID uuid.UUID, actionPrefix string) []auditRow {
	t.Helper()
	var out []auditRow
	err := testRunner(t).InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
		rows, err := tx.Query(ctx, `SELECT action, actor_user_id, coalesce(target_type, ''), target_id, data, ip, coalesce(user_agent, '')
			FROM app.audit_log WHERE tenant_id = $1 AND action LIKE $2 ORDER BY occurred_at, id`, tenantID, actionPrefix+"%")
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var r auditRow
			var raw []byte
			if err := rows.Scan(&r.Action, &r.ActorID, &r.TargetType, &r.TargetID, &raw, &r.IP, &r.UserAgent); err != nil {
				return err
			}
			if err := json.Unmarshal(raw, &r.Data); err != nil {
				return err
			}
			out = append(out, r)
		}
		return rows.Err()
	})
	if err != nil {
		t.Fatalf("read audit: %v", err)
	}
	return out
}

// wantAudit checks that the audit log has exactly one more party row than before, with that action, actor and
// exact data keys (003/INV-9).
func (e *env) wantAudit(before []auditRow, actor authz.Principal, action string, target uuid.UUID, data map[string]any) {
	e.t.Helper()
	after := readAudit(e.t, e.co.ID, "party.")
	if len(after) != len(before)+1 {
		e.t.Fatalf("audit rows: %d before, %d after, want one more", len(before), len(after))
	}
	row := after[len(after)-1]
	if row.Action != action || row.TargetType != "party" || row.TargetID == nil || *row.TargetID != target ||
		row.ActorID == nil || *row.ActorID != actor.UserID || row.UserAgent != e.meta.UserAgent ||
		row.IP == nil || *row.IP != e.meta.IP {
		e.t.Fatalf("audit row = %+v, want %s on %s", row, action, target)
	}
	equal(e.t, "audit data", row.Data, data)
}

func (e *env) audit() []auditRow { return readAudit(e.t, e.co.ID, "party.") }

// storedParties reads every row of the three party tables of the company with every column an operation may
// touch: two equal snapshots mean "nothing changed".
func storedParties(t *testing.T, tenantID uuid.UUID) string {
	t.Helper()
	var lines []string
	err := testRunner(t).InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
		queries := []struct{ label, sql string }{
			{"party", `SELECT id, name, search_name, kind, coalesce(tax_id, '<nil>'), coalesce(document_key, '<nil>'),
					coalesce(email, '<nil>'), coalesce(email_search, '<nil>'), coalesce(address, '<nil>'), coalesce(notes, '<nil>'),
					coalesce(archived_at::text, '<nil>'), created_at, updated_at
				FROM app.parties WHERE tenant_id = $1 ORDER BY created_at, id`},
			{"role", `SELECT party_id, role, coalesce(removed_at::text, '<nil>'), coalesce(reference_pay_cents::text, '<nil>'),
					coalesce(reference_pay_currency, '<nil>'), coalesce(reference_pay_period, '<nil>'), created_at, updated_at
				FROM app.party_roles WHERE tenant_id = $1 ORDER BY party_id, role`},
			{"phone", `SELECT party_id, position, number, coalesce(label, '<nil>'), normalized_number, match_key, created_at
				FROM app.party_phones WHERE tenant_id = $1 ORDER BY party_id, position`},
		}
		for _, q := range queries {
			rows, err := tx.Query(ctx, q.sql, tenantID)
			if err != nil {
				return err
			}
			for rows.Next() {
				values, err := rows.Values()
				if err != nil {
					rows.Close()
					return err
				}
				lines = append(lines, fmt.Sprintf("%s|%v", q.label, values))
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read parties: %v", err)
	}
	return strings.Join(lines, "\n")
}

// assertNothingChanged runs op after the clock moved and checks that no party row and no audit row changed:
// an operation with nothing to write writes nothing (003/INV-10).
func (e *env) assertNothingChanged(op func()) {
	e.t.Helper()
	before, auditBefore := storedParties(e.t, e.co.ID), e.audit()
	e.clk.Advance(time.Hour)
	op()
	if after := storedParties(e.t, e.co.ID); after != before {
		e.t.Fatalf("parties changed:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if auditAfter := e.audit(); len(auditAfter) != len(auditBefore) {
		e.t.Fatalf("audit rows: %d before, %d after", len(auditBefore), len(auditAfter))
	}
}

// stored is one party row as the test reads it straight from the table.
type stored struct {
	Name, SearchName          string
	Email, EmailSearch        *string
	TaxID                     *string
	PhoneNumbers, PhoneNormal []string
	PhonePositions            []int
}

func readStored(t *testing.T, tenantID, id uuid.UUID) stored {
	t.Helper()
	var s stored
	err := testRunner(t).InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT name, search_name, email, email_search, tax_id FROM app.parties WHERE tenant_id = $1 AND id = $2`,
			tenantID, id).Scan(&s.Name, &s.SearchName, &s.Email, &s.EmailSearch, &s.TaxID); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT number, normalized_number, position FROM app.party_phones WHERE tenant_id = $1 AND party_id = $2 ORDER BY position`, tenantID, id)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var n, norm string
			var pos int
			if err := rows.Scan(&n, &norm, &pos); err != nil {
				return err
			}
			s.PhoneNumbers, s.PhoneNormal, s.PhonePositions = append(s.PhoneNumbers, n), append(s.PhoneNormal, norm), append(s.PhonePositions, pos)
		}
		return rows.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// holdPartyLock is mechanism E: T_admin takes the row lock of the party, the calls start, and the test waits until
// PostgreSQL reports all of them blocked behind it before rolling T_admin back. So the calls really overlap, with
// no sleeps. Without the lock in the service no call would block and the wait fails.
func holdPartyLock(t *testing.T, tenantID, partyID uuid.UUID, calls ...func(context.Context) error) {
	t.Helper()
	holdRowLockThen(t, tenantID, `SELECT 1 FROM app.parties WHERE tenant_id = $1 AND id = $2 FOR NO KEY UPDATE`, []any{tenantID, partyID}, nil, calls...)
}

// holdRowLockThen is the same mechanism over any row: lockSQL takes the lock the calls must wait for, with lockArgs.
// whileBlocked runs once every call is blocked and before T_admin releases the lock.
func holdRowLockThen(t *testing.T, tenantID uuid.UUID, lockSQL string, lockArgs []any, whileBlocked func(), calls ...func(context.Context) error) {
	t.Helper()
	if maxConns := pgtest.AppPool(t).Config().MaxConns; len(calls)+1 > int(maxConns) {
		t.Fatalf("app pool has %d connections: not enough for T_admin plus %d calls", maxConns, len(calls))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	// A separate crm_app connection watches the backends: it must not use the pool the calls compete for.
	// The waiters queue behind each other, so the count follows the chain of blockers from T_admin.
	monitor, err := pgx.Connect(ctx, pgtest.AppURL(t))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		closeCtx, closeCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer closeCancel()
		_ = monitor.Close(closeCtx)
	}()

	done := make(chan error, len(calls))
	started, returned := 0, 0
	release := errors.New("test: release the party lock")
	err = testRunner(t).InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, lockSQL, lockArgs...); err != nil {
			return err
		}
		var pid int32
		if err := tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
			return err
		}
		for _, call := range calls {
			started++
			go func() { done <- call(ctx) }()
		}
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				returned++
				return errors.New("a call returned before the lock was released: the service does not take the row lock")
			case <-ticker.C:
				var blocked int
				if err := monitor.QueryRow(ctx, `WITH RECURSIVE waiting(pid) AS (
						SELECT pid FROM pg_stat_activity WHERE $1 = ANY(pg_blocking_pids(pid))
						UNION SELECT a.pid FROM pg_stat_activity a JOIN waiting w ON w.pid = ANY(pg_blocking_pids(a.pid))
					) SELECT count(*) FROM waiting`, pid).Scan(&blocked); err != nil {
					return err
				}
				if blocked == len(calls) {
					if whileBlocked != nil {
						whileBlocked()
					}
					return release
				}
			case <-ctx.Done():
				return fmt.Errorf("waiting for %d blocked backends: %w", len(calls), ctx.Err())
			}
		}
	})
	// Join the calls also when the wait failed, so none of them outlives the test.
	for ; returned < started; returned++ {
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatal("a call never returned")
		}
	}
	if !errors.Is(err, release) {
		t.Fatal(err)
	}
}
