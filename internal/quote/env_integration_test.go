//go:build integration

package quote_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/industrytemplate"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/quote/pdf"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/fdelillo/crm/internal/testsupport/s3test"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestMain(m *testing.M) { os.Exit(s3test.Main(pgtest.Main(m))) }

type testClock struct {
	mu sync.Mutex
	at time.Time
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

func (c *testClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = c.at.Add(d)
}

type fixedLocation struct{}

func (fixedLocation) LocationInTx(context.Context, db.Tx, uuid.UUID) (*time.Location, error) {
	return time.UTC, nil
}

// userNames answers like the authors of identity, which quote does not import: the current name of each user of the company, "Usuario"
// for one with none, and db.ErrNotFound for the whole read when one of the ids is not there. The real one is tested through the
// router.
type userNames struct{}

func (userNames) AuthorNamesInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	rows, err := tx.Query(ctx, `SELECT id, coalesce(nullif(name, ''), 'Usuario') FROM app.users WHERE tenant_id = $1 AND id = ANY($2)`, tenantID, ids)
	if err != nil {
		return nil, db.MapError(err)
	}
	defer rows.Close()
	names := map[uuid.UUID]string{}
	for rows.Next() {
		var id uuid.UUID
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, db.MapError(err)
		}
		names[id] = name
	}
	if err := rows.Err(); err != nil {
		return nil, db.MapError(err)
	}
	for _, id := range ids {
		if _, ok := names[id]; !ok {
			return nil, fmt.Errorf("test: historical author missing: %w", db.ErrNotFound)
		}
	}
	return names, nil
}

// testCompany is the identity of the company of these tests, with no logo. The real one, with its logo and its storage, is tested in
// tenant, which quote does not import, and through the router.
type testCompany struct{}

func (testCompany) BrandingDocument(context.Context, authz.Principal) (references.DocumentBranding, error) {
	return references.DocumentBranding{Company: references.DocumentContact{Name: "Empresa"}, Location: time.UTC}, nil
}

// memoryStorage is an object store in memory that can fail in each operation, and counts them: the protocol with a real store is tested
// against MinIO (TestSendQuote_RealStorage).
type memoryStorage struct {
	mu                        sync.Mutex
	objects                   map[string][]byte
	puts, gets, deletes       int
	putErr, getErr, deleteErr error
	// afterPut runs once after the next object is there, with the lock released.
	afterPut func()
	// using runs in every operation.
	using func()
}

func newMemoryStorage() *memoryStorage { return &memoryStorage{objects: map[string][]byte{}} }

func (m *memoryStorage) Put(_ context.Context, key string, r io.Reader, size int64, contentType string) error {
	data, err := io.ReadAll(r)
	if err != nil || int64(len(data)) != size || contentType != "application/pdf" {
		return fmt.Errorf("test: put of %d bytes of %d as %s: %w", len(data), size, contentType, err)
	}
	m.mu.Lock()
	m.used()
	m.puts++
	if m.putErr != nil {
		defer m.mu.Unlock()
		return m.putErr
	}
	if _, taken := m.objects[key]; taken {
		defer m.mu.Unlock()
		return errors.New("test: an object was overwritten")
	}
	m.objects[key] = data
	after := m.afterPut
	m.afterPut = nil
	m.mu.Unlock()
	if after != nil {
		after()
	}
	return nil
}

func (m *memoryStorage) Get(_ context.Context, key string) (io.ReadCloser, objectstore.ObjectInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.used()
	m.gets++
	if m.getErr != nil {
		return nil, objectstore.ObjectInfo{}, m.getErr
	}
	data, ok := m.objects[key]
	if !ok {
		return nil, objectstore.ObjectInfo{}, objectstore.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(data)), objectstore.ObjectInfo{Size: int64(len(data))}, nil
}

func (m *memoryStorage) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.used()
	m.deletes++
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.objects, key)
	return nil
}

func (m *memoryStorage) used() {
	if m.using != nil {
		m.using()
	}
}

func (m *memoryStorage) keys() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Sorted(maps.Keys(m.objects))
}

func testLinks(t *testing.T) *quote.PublicLinks {
	t.Helper()
	links, err := quote.NewPublicLinks("https://crm.example.test", []quote.LinkKey{{Version: "test", Key: bytes.Repeat([]byte("k"), 32)}})
	if err != nil {
		t.Fatal(err)
	}
	return links
}

type company struct {
	ID       uuid.UUID
	Admin    authz.Principal
	Operator authz.Principal
}

func testRunner(t *testing.T) db.TxRunner { t.Helper(); return db.NewTxRunner(pgtest.AppPool(t)) }

// newCompany does what the registration does (role, tenant, users, seeding of the "generic" configuration) without importing
// tenant. A company created like this after migration 00017 has no quote counter: its first quote creates it.
func newCompany(t *testing.T, clk *testClock) company {
	t.Helper()
	tpl, ok := industrytemplate.Lookup("generic")
	if !ok {
		t.Fatal("no generic template")
	}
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
			VALUES ($1, 'Empresa', 'ARS', $2, $3)`, c.ID, tpl.Code, tpl.Version); err != nil {
			return err
		}
		for _, u := range []struct {
			id   uuid.UUID
			role string
		}{{adminID, "admin"}, {operatorID, "operator"}} {
			if _, err := tx.Exec(ctx, `INSERT INTO app.users (id, tenant_id, email, name, password_hash, role, status)
				VALUES ($1, $2, $3, 'Usuario', '$argon2id$fixture', $4, 'active')`, u.id, c.ID, u.id.String()+"@example.test", u.role); err != nil {
				return err
			}
		}
		return settings.NewTemplateSeeder(clk).Seed(ctx, tx, industrytemplate.SeedInput{TenantID: c.ID, Template: tpl, BaseCurrency: "ARS"})
	})
	if err != nil {
		t.Fatalf("new company: %v", err)
	}
	c.Admin = authz.Principal{TenantID: c.ID, UserID: adminID, SessionID: uuid.New(), Role: authz.RoleAdmin}
	c.Operator = authz.Principal{TenantID: c.ID, UserID: operatorID, SessionID: uuid.New(), Role: authz.RoleOperator}
	return c
}

// env is a company with the quote service over the real project, settings and party services.
type env struct {
	t        *testing.T
	clk      *testClock
	svc      *quote.Service
	projects *project.Service
	parties  *party.Service
	settings *settings.Service
	co       company
	meta     quote.RequestMeta
	deps     quote.Deps
	// projectDeps are the dependencies of projects, to build another projects service over the same company with other
	// collaborators (a runner that fails or stops, a recorder that fails).
	projectDeps project.Deps
	storage     *memoryStorage
	logs        *lockedBuffer
	phoneSeq    *atomic.Int32
}

type lockedBuffer struct {
	mu  sync.Mutex
	buf strings.Builder
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func newEnv(t *testing.T, opts ...func(*quote.Deps)) *env {
	t.Helper()
	clk := &testClock{at: time.Date(2026, 12, 28, 15, 0, 0, 0, time.UTC)}
	runner := testRunner(t)
	logs := &lockedBuffer{}
	logger := slog.New(slog.NewTextHandler(logs, nil))
	rec := audit.NewRecorder()
	parties := party.NewService(runner, rec, party.NoLedgers{}, project.Usage{}, clk, logger)
	configuration := settings.NewService(runner, rec, project.Usage{}, clk, logger)
	storage := newMemoryStorage()
	projectDeps := project.Deps{Runner: runner, Audit: rec, Clock: clk, Logger: logger, Pipeline: configuration, Customers: parties,
		Locations: fixedLocation{}, Finance: project.UnavailableFinance{}, Costs: project.UnavailableCosts{}, Links: quote.NewProjectLinks(rec, clk), Storage: storage}
	projects := project.NewService(projectDeps)
	deps := quote.Deps{Runner: runner, Audit: rec, Clock: clk, Logger: logger, Projects: projects, Defaults: configuration,
		Authors: userNames{}, Customers: parties, Company: testCompany{}, Renderer: pdf.New(), Storage: storage, Links: testLinks(t), Ledger: quote.UnavailableApprovalLedger{}, ProjectApprovals: quote.UnavailableProjectApprovals{}}
	for _, o := range opts {
		o(&deps)
	}
	return &env{t: t, clk: clk, svc: quote.NewService(deps), projects: projects, parties: parties, settings: configuration, co: newCompany(t, clk),
		meta: quote.RequestMeta{IP: netip.MustParseAddr("192.0.2.50"), UserAgent: "quote-test/1.0"}, deps: deps, projectDeps: projectDeps, storage: storage, logs: logs,
		phoneSeq: new(atomic.Int32)}
}

// with is a service over the same company and the same project and settings services, with other collaborators.
func (e *env) with(opts ...func(*quote.Deps)) *env {
	e.t.Helper()
	deps := e.deps
	for _, o := range opts {
		o(&deps)
	}
	out := *e
	out.svc, out.deps = quote.NewService(deps), deps
	return &out
}

// sibling is a second company over the same services, to prove the isolation between companies.
func (e *env) sibling() *env {
	out := *e
	out.co = newCompany(e.t, e.clk)
	return &out
}

// project creates a customer and a project of the company in the given currency.
func (e *env) project(name, currency string) project.Project {
	e.t.Helper()
	customer, err := e.parties.Create(context.Background(), e.co.Admin, party.NewParty{Name: "Cliente de " + name, Kind: party.KindPerson,
		Roles: []party.Role{party.RoleCustomer}, Phones: []party.PhoneInput{{Number: "11 4567-" + fmt.Sprintf("%04d", e.phoneSeq.Add(1))}}}, party.RequestMeta{})
	if err != nil {
		e.t.Fatalf("create customer: %v", err)
	}
	p, err := e.projects.Create(context.Background(), e.co.Admin, project.NewProject{RequestID: uuid.New(), Name: name, CustomerID: customer.ID, Currency: currency}, project.RequestMeta{})
	if err != nil {
		e.t.Fatalf("create project %q: %v", name, err)
	}
	return p
}

func (e *env) input(projectID uuid.UUID, title string) quote.NewQuote {
	return quote.NewQuote{RequestID: uuid.New(), ProjectID: projectID, Title: title}
}

func (e *env) create(in quote.NewQuote) quote.Result {
	e.t.Helper()
	got, err := e.svc.Create(context.Background(), e.co.Operator, in, e.meta)
	if err != nil {
		e.t.Fatalf("Create(%q): %v", in.Title, err)
	}
	return got
}

func (e *env) count(table string) int {
	e.t.Helper()
	var n int
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.`+table).Scan(&n)
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return n
}

func (e *env) lastNumber() int64 {
	e.t.Helper()
	var n int64
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		err := tx.QueryRow(ctx, `SELECT last_number FROM app.quote_counters`).Scan(&n)
		if errors.Is(err, pgx.ErrNoRows) {
			n = -1
			return nil
		}
		return err
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return n
}

func (e *env) auditCount(action string) int {
	e.t.Helper()
	var n int
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log WHERE action = $1`, action).Scan(&n)
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return n
}

func (e *env) exec(sql string, args ...any) {
	e.t.Helper()
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, sql, args...)
		return err
	})
	if err != nil {
		e.t.Fatal(err)
	}
}

// archive archives a project as the administrator, with its current revision.
func (e *env) archive(projectID uuid.UUID) {
	e.t.Helper()
	p, err := e.projects.Get(context.Background(), e.co.Admin, projectID)
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.projects.Archive(context.Background(), e.co.Admin, projectID, p.Revision, project.RequestMeta{}); err != nil {
		e.t.Fatalf("archive project: %v", err)
	}
}

// faultyRunner gives the function of the service a transaction whose statement matching one of the fragments fails, as if the
// database refused that write: every write of a command can be made to fail in turn.
type faultyRunner struct {
	db.TxRunner
	fragment string
	armed    atomic.Bool
}

var errInjected = errors.New("test: injected statement failure")

func (r *faultyRunner) InTenantTx(ctx context.Context, id uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InTenantTx(ctx, id, func(ctx context.Context, tx db.Tx) error {
		if !r.armed.Load() {
			return fn(ctx, tx)
		}
		return fn(ctx, faultyTx{Tx: tx, fragment: r.fragment})
	})
}

type faultyTx struct {
	db.Tx
	fragment string
}

func (f faultyTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if strings.Contains(sql, f.fragment) {
		return pgconn.CommandTag{}, errInjected
	}
	return f.Tx.Exec(ctx, sql, args...)
}

func (f faultyTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if strings.Contains(sql, f.fragment) {
		return errRow{}
	}
	return f.Tx.QueryRow(ctx, sql, args...)
}

func (f faultyTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if strings.Contains(sql, f.fragment) {
		return nil, errInjected
	}
	return f.Tx.Query(ctx, sql, args...)
}

type errRow struct{}

func (errRow) Scan(...any) error { return errInjected }

// failingAudit is an audit recorder that refuses every entry.
type failingAudit struct{}

func (failingAudit) Record(context.Context, db.Tx, audit.Entry) error { return errInjected }

// ongoingProject writes a project with origin ongoing as the module of 007 will: no service can create one yet. It takes the
// customer and the stage of a normal project of the company.
func (e *env) ongoingProject(currency string) uuid.UUID {
	e.t.Helper()
	normal := e.project("Base", currency)
	var id uuid.UUID
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `INSERT INTO app.projects (tenant_id, number, name, search_name, customer_id, stage_id, currency, origin,
				request_id, request_actor_id, request_hash)
			SELECT tenant_id, (SELECT max(number) + 1 FROM app.projects), 'En curso', 'en curso', customer_id, stage_id, currency, 'ongoing',
				gen_random_uuid(), request_actor_id, repeat('0', 64)
			FROM app.projects WHERE id = $1 RETURNING id`, normal.ID).Scan(&id)
	})
	if err != nil {
		e.t.Fatalf("ongoing project: %v", err)
	}
	return id
}
