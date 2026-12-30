//go:build integration

package project_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/netip"
	"os"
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
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/fdelillo/crm/internal/testsupport/s3test"
	"github.com/google/uuid"
)

func TestMain(m *testing.M) { os.Exit(s3test.Main(pgtest.Main(m))) }

type testClock struct {
	mu   sync.Mutex
	at   time.Time
	step time.Duration // each reading moves the clock by this much, to prove an operation reads the day once
}

func newTestClock() *testClock { return &testClock{at: time.Date(2026, 5, 4, 15, 0, 0, 0, time.UTC)} }

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.at
	c.at = c.at.Add(c.step)
	return now
}

func (c *testClock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = t
}

type fixedLocation struct{ loc *time.Location }

func (f fixedLocation) LocationInTx(context.Context, db.Tx, uuid.UUID) (*time.Location, error) {
	return f.loc, nil
}

type company struct {
	ID       uuid.UUID
	Admin    authz.Principal
	Operator authz.Principal
}

func testRunner(t *testing.T) db.TxRunner { t.Helper(); return db.NewTxRunner(pgtest.AppPool(t)) }

// newCompany does what the registration does (role, tenant, users, seeding of the "generic" pipeline) without importing tenant.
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

// env is a company with the project service over the real party and settings services.
type env struct {
	t        *testing.T
	clk      *testClock
	svc      *project.Service
	parties  *party.Service
	settings *settings.Service
	co       company
	storage  objectstore.ObjectStorage // what the attachments of the service are kept in
	meta     project.RequestMeta
	partyMet party.RequestMeta
	phoneSeq *atomic.Int32
}

type envOption func(*project.Deps)

func newEnv(t *testing.T, opts ...envOption) *env {
	t.Helper()
	clk := newTestClock()
	runner := testRunner(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	rec := audit.NewRecorder()
	parties := party.NewService(runner, rec, party.NoLedgers{}, project.Usage{}, clk, logger)
	stages := settings.NewService(runner, rec, project.Usage{}, clk, logger)
	deps := project.Deps{Runner: runner, Audit: rec, Clock: clk, Logger: logger, Pipeline: stages, Customers: parties,
		Locations: fixedLocation{time.UTC}, Finance: project.UnavailableFinance{}, Costs: project.UnavailableCosts{}, Links: project.NoCommercialLinks{}, Storage: newMemoryStorage()}
	for _, o := range opts {
		o(&deps)
	}
	return &env{t: t, clk: clk, svc: project.NewService(deps), parties: parties, settings: stages, co: newCompany(t, clk), storage: deps.Storage,
		meta:     project.RequestMeta{IP: netip.MustParseAddr("192.0.2.50"), UserAgent: "project-test/1.0"},
		partyMet: party.RequestMeta{IP: netip.MustParseAddr("192.0.2.50"), UserAgent: "project-test/1.0"}, phoneSeq: new(atomic.Int32)}
}

// sibling is a second company that shares the pool and the clock, to prove the isolation between companies.
func (e *env) sibling() *env {
	return &env{t: e.t, clk: e.clk, svc: e.svc, parties: e.parties, settings: e.settings, co: newCompany(e.t, e.clk), storage: e.storage, meta: e.meta, partyMet: e.partyMet, phoneSeq: e.phoneSeq}
}

func ptr[T any](v T) *T { return &v }

func (e *env) customer(name string, roles ...party.Role) party.Party {
	e.t.Helper()
	if len(roles) == 0 {
		roles = []party.Role{party.RoleCustomer}
	}
	got, err := e.parties.Create(context.Background(), e.co.Admin, party.NewParty{Name: name, Kind: party.KindPerson, Roles: roles, Phones: []party.PhoneInput{{Number: "11 4567-" + fmt.Sprintf("%04d", e.phoneSeq.Add(1))}}}, e.partyMet)
	if err != nil {
		e.t.Fatalf("create party %q: %v", name, err)
	}
	return got
}

func (e *env) input(customer uuid.UUID, name string) project.NewProject {
	return project.NewProject{RequestID: uuid.New(), Name: name, CustomerID: customer, Currency: "ARS"}
}

func (e *env) create(in project.NewProject) project.Project {
	e.t.Helper()
	got, err := e.svc.Create(context.Background(), e.co.Admin, in, e.meta)
	if err != nil {
		e.t.Fatalf("Create(%q): %v", in.Name, err)
	}
	return got
}

func (e *env) createErr(in project.NewProject) error {
	e.t.Helper()
	_, err := e.svc.Create(context.Background(), e.co.Admin, in, e.meta)
	return err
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

func (e *env) stageID(name string) uuid.UUID {
	e.t.Helper()
	var id uuid.UUID
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT id FROM app.stages WHERE name = $1`, name).Scan(&id)
	})
	if err != nil {
		e.t.Fatalf("stage %q: %v", name, err)
	}
	return id
}

type failingAudit struct{}

func (failingAudit) Record(context.Context, db.Tx, audit.Entry) error {
	return errors.New("audit down")
}

func pgtestAppURL(t *testing.T) string { t.Helper(); return pgtest.AppURL(t) }

// newEnvOn is a service over the same company of e with another audit recorder.
func newEnvOn(e *env, rec audit.Recorder) *env {
	runner := testRunner(e.t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	deps := project.Deps{Runner: runner, Audit: rec, Clock: e.clk, Logger: logger, Pipeline: e.settings, Customers: e.parties,
		Locations: fixedLocation{time.UTC}, Finance: project.UnavailableFinance{}, Costs: project.UnavailableCosts{}, Links: project.NoCommercialLinks{}, Storage: e.storage}
	return &env{t: e.t, clk: e.clk, svc: project.NewService(deps), parties: e.parties, settings: e.settings, co: e.co, storage: e.storage, meta: e.meta, partyMet: e.partyMet, phoneSeq: e.phoneSeq}
}

// fakeLinks stands for 005 and the ledger of 007 when the project is the consumer: the test says what links the project has
// and sees what the project asks of them.
type fakeLinks struct {
	mu          sync.Mutex
	state       project.IdentityChangeState
	checkErr    error
	result      project.CurrencyChangeResult
	changeErr   error
	checks      int
	changes     []project.CurrencyChangeInput
	changeTxSet bool
}

// CoveredLinkSources declares quotes and the ledger, the modules it stands for (ADR-048).
func (*fakeLinks) CoveredLinkSources() []project.LinkSource {
	return []project.LinkSource{project.LinkSourceQuotes, project.LinkSourceLedger}
}

func (f *fakeLinks) CheckIdentityChangeInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (project.IdentityChangeState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.checks++
	return f.state, f.checkErr
}

func (f *fakeLinks) ChangeProjectCurrencyInTx(_ context.Context, tx db.Tx, _ authz.Principal, _ uuid.UUID, in project.CurrencyChangeInput) (project.CurrencyChangeResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.changes = append(f.changes, in)
	f.changeTxSet = tx != nil
	return f.result, f.changeErr
}

// fakeFinance is an installed financial provider that answers one balance, for the closing warnings.
type fakeFinance struct {
	balance int64
	err     error
	calls   atomic.Int32
}

func (f *fakeFinance) Available() bool { return true }

func (f *fakeFinance) SnapshotInTx(_ context.Context, _ db.Tx, _ authz.Principal, _ uuid.UUID) (project.FinanceSnapshot, error) {
	f.calls.Add(1)
	return project.FinanceSnapshot{Balance: project.SignedMoney{AmountCents: f.balance, Currency: "ARS"}}, f.err
}

// patch applies a correction as the administrator.
func (e *env) patch(id uuid.UUID, ch project.ProjectChanges) (project.Result, error) {
	e.t.Helper()
	return e.svc.Update(context.Background(), e.co.Admin, id, ch, e.meta)
}

// mustPatch is patch for a correction that has to succeed.
func (e *env) mustPatch(id uuid.UUID, ch project.ProjectChanges) project.Result {
	e.t.Helper()
	got, err := e.patch(id, ch)
	if err != nil {
		e.t.Fatalf("Update: %v", err)
	}
	return got
}

// move moves a project to the stage called name, as the administrator.
func (e *env) move(id uuid.UUID, revision int64, stage uuid.UUID) (project.Result, error) {
	e.t.Helper()
	return e.svc.MoveStage(context.Background(), e.co.Admin, id, revision, stage, e.meta)
}

func (e *env) mustMove(id uuid.UUID, revision int64, stage uuid.UUID) project.Result {
	e.t.Helper()
	got, err := e.move(id, revision, stage)
	if err != nil {
		e.t.Fatalf("MoveStage: %v", err)
	}
	return got
}

// auditActions are the actions in the audit log of the company, oldest first.
func (e *env) auditActions() []string {
	e.t.Helper()
	var out []string
	err := testRunner(e.t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		rows, err := tx.Query(ctx, `SELECT action FROM app.audit_log ORDER BY occurred_at, id`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var a string
			if err := rows.Scan(&a); err != nil {
				return err
			}
			out = append(out, a)
		}
		return rows.Err()
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return out
}

func countOf(actions []string, want string) int {
	n := 0
	for _, a := range actions {
		if a == want {
			n++
		}
	}
	return n
}

// withDeps is a service over the same company as e with other collaborators.
func (e *env) withDeps(mutate func(*project.Deps)) *env {
	e.t.Helper()
	deps := project.Deps{Runner: testRunner(e.t), Audit: audit.NewRecorder(), Clock: e.clk, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Pipeline: e.settings, Customers: e.parties, Locations: fixedLocation{time.UTC}, Finance: project.UnavailableFinance{},
		Costs: project.UnavailableCosts{}, Links: project.NoCommercialLinks{}, Storage: e.storage}
	mutate(&deps)
	return &env{t: e.t, clk: e.clk, svc: project.NewService(deps), parties: e.parties, settings: e.settings, co: e.co, storage: deps.Storage, meta: e.meta, partyMet: e.partyMet, phoneSeq: e.phoneSeq}
}

// advance moves the clock, so two events never share the instant that orders the histories.
func (e *env) advance() { e.clk.Set(e.clk.Now().Add(time.Minute)) }
