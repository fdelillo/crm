// Package e2e extends fixture with service-created companies for HTTP isolation tests.
// It is separate from fixture's low-level helpers so same-package domain tests can still use
// those helpers without an import cycle through the real services.
package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/industrytemplate"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/platform/outbox"
	"github.com/fdelillo/crm/internal/platform/password"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/quote/pdf"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/tenant"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const Password = "Fixture-password-892!"
const NewPassword = "Replacement-password-736!"

type User struct {
	ID                  uuid.UUID
	Email, Name, Status string
	Principal           authz.Principal
	Cookie              *http.Cookie
}

type Company struct {
	ID                              uuid.UUID
	Users                           map[string]User
	Details                         tenant.Tenant
	Logo                            []byte
	ETag, LogoKey, Suffix           string
	Reset, Verification, Invitation string
}

// Scenario owns no connections: construction and all assertions use sequential transactions.
type Scenario struct {
	A, B      Company
	Users     *identity.Service
	Companies *tenant.Service
	Settings  *settings.Service
	Parties   *party.Service
	Projects  *project.Service
	Quotes    *quote.Service
	Runner    db.TxRunner
	Clock     clock.Clock
	Logger    *slog.Logger
	Storage   *Storage
	Links     *quote.PublicLinks
}

// PublicOrigin is the origin of the public links of the scenario.
const PublicOrigin = "https://crm.example.test"

// NewLinks signs the public links of the scenario with a key that is not a secret.
func NewLinks(t testing.TB) *quote.PublicLinks {
	t.Helper()
	links, err := quote.NewPublicLinks(PublicOrigin, []quote.LinkKey{{Version: "test", Key: []byte("quote-link-test-only-not-a-secre")}})
	require(t, err)
	return links
}

// New uses Register, Invite, AcceptInvitation, Deactivate, Update, SetLogo and token services.
// Invited cookies use CreateSession; disabled cookies use it after Deactivate. Each disabled
// session is verified unrevoked, reproducing DD-41 so rejection exercises INV-11 status checks.
func New(t testing.TB, pool *pgxpool.Pool) *Scenario {
	return NewWithSeeder(t, pool, nil)
}

// NewWithSeeder builds the same real-service scenario with an optional composed registration seeder.
// Passing the app seeder lets app-level integration tests exercise modules added after settings.
func NewWithSeeder(t testing.TB, pool *pgxpool.Pool, seeder industrytemplate.Seeder) *Scenario {
	t.Helper()
	return newScenario(t, pool, seeder, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

// NewWithLogger builds the same scenario with every service logging to logger, for the tests that read what the server logs.
func NewWithLogger(t testing.TB, pool *pgxpool.Pool, logger *slog.Logger) *Scenario {
	t.Helper()
	return newScenario(t, pool, nil, logger)
}

func newScenario(t testing.TB, pool *pgxpool.Pool, seeder industrytemplate.Seeder, logger *slog.Logger) *Scenario {
	t.Helper()
	c := clock.Real{}
	runner := db.NewTxRunner(pool, db.WithLogger(logger))
	h := password.NewHasher(2)
	recorder := audit.NewRecorder()
	storage := NewStorage()
	users := identity.NewService(runner, outbox.NewEnqueuer(c), c, 24*time.Hour, 7*24*time.Hour,
		identity.WithAuthentication(h, recorder, []byte("0123456789abcdef0123456789abcdef"), logger))
	if seeder == nil {
		seeder = settings.NewTemplateSeeder(c)
	}
	companies := tenant.NewService(runner, users, seeder, h, recorder, logger, tenant.WithObjectStorage(storage))
	f := &Scenario{Users: users, Companies: companies, Settings: settings.NewService(runner, recorder, project.Usage{}, c, logger),
		Parties: party.NewService(runner, recorder, party.NoLedgers{}, project.Usage{}, c, logger), Runner: runner, Clock: c, Logger: logger, Storage: storage}
	// Quotes and cash are installed, so the project guard covers both link sources.
	links := project.NewCompositeLinks(quote.NewProjectLinks(recorder, c), fixtureCashLinks{})
	f.Projects = project.NewService(project.Deps{Runner: runner, Audit: recorder, Clock: c, Logger: logger, Pipeline: f.Settings,
		Customers: f.Parties, Locations: companies, Finance: project.UnavailableFinance{}, Costs: project.UnavailableCosts{}, Links: links, Storage: storage})
	f.Links = NewLinks(t)
	f.Quotes = quote.NewService(quote.Deps{Runner: runner, Audit: recorder, Clock: c, Logger: logger, Projects: f.Projects, Defaults: f.Settings,
		Authors: users, Customers: f.Parties, Company: companies, Renderer: pdf.New(),
		Storage: storage, Links: f.Links, Ledger: quote.UnavailableApprovalLedger{}, ProjectApprovals: quote.UnavailableProjectApprovals{}})
	f.A = f.company(t, "A", color.NRGBA{R: 241, A: 255}, "30123456781", "America/Argentina/Buenos_Aires")
	f.B = f.company(t, "B", color.NRGBA{B: 239, A: 255}, "20123456786", "America/Montevideo")
	return f
}

// fixtureCashLinks mirrors cash's leaf provider without importing cash, which would cycle through package integration tests.
type fixtureCashLinks struct{}

func (fixtureCashLinks) CoveredLinkSources() []project.LinkSource {
	return []project.LinkSource{project.LinkSourceCash}
}

func (fixtureCashLinks) CheckIdentityChangeInTx(ctx context.Context, tx db.Tx, tenantID, projectID uuid.UUID) (project.IdentityChangeState, error) {
	var hasCosts bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app.cash_cost_allocations WHERE tenant_id=$1 AND project_id=$2)`, tenantID, projectID).Scan(&hasCosts); err != nil {
		return project.IdentityChangeState{}, err
	}
	return project.IdentityChangeState{HasCommittedLinks: hasCosts}, nil
}

func (fixtureCashLinks) ChangeProjectCurrencyInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, project.CurrencyChangeInput) (project.CurrencyChangeResult, error) {
	return project.CurrencyChangeResult{}, nil
}

func require(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func cookie(raw string) *http.Cookie {
	return &http.Cookie{Name: identity.SessionCookieName, Value: raw, Path: "/", Secure: true, HttpOnly: true}
}

func (f *Scenario) company(t testing.TB, label string, tint color.NRGBA, taxID, timezone string) Company {
	t.Helper()
	ctx := context.Background()
	suffix := strings.ToLower(label) + "-" + uuid.NewString()
	currency, template := "ARS", "generic"
	if label == "B" {
		currency, template = "USD", "aluminum_carpentry"
	}
	reg, err := f.Companies.Register(ctx, tenant.Signup{Name: "Admin " + suffix, Email: "admin-" + suffix + "@example.test",
		Password: Password, CompanyName: "Company " + suffix, BaseCurrency: currency, IndustryTemplateCode: template, Timezone: timezone}, identity.RequestMeta{})
	require(t, err)
	p := reg.Session.Principal
	c := Company{ID: p.TenantID, Suffix: suffix, Users: map[string]User{"admin": {ID: p.UserID, Email: reg.User.Email, Name: reg.User.Name, Status: "active", Principal: p, Cookie: cookie(reg.Session.RawToken)}}}
	// DD-46: an administrator invites only with a verified email, which a fresh signup does not have.
	f.setAdminVerified(t, c.ID, p.UserID, true)
	for _, key := range []string{"operator", "invited", "disabled_password", "disabled_no_password"} {
		email := key + "-" + suffix + "@example.test"
		u, _, err := f.Users.Invite(ctx, p, email, authz.RoleOperator, identity.RequestMeta{})
		require(t, err)
		member := User{ID: u.ID, Email: email, Status: "invited", Principal: authz.Principal{TenantID: c.ID, UserID: u.ID, Role: authz.RoleOperator}}
		switch key {
		case "operator", "disabled_password":
			member.Name = key + " " + suffix
			session, err := f.Users.AcceptInvitation(ctx, f.Token(t, c.ID, email, "invitation"), member.Name, Password, identity.RequestMeta{})
			require(t, err)
			member.Principal, member.Cookie, member.Status = session.Principal, cookie(session.RawToken), "active"
		case "invited":
			require(t, f.Runner.InTenantTx(ctx, c.ID, func(ctx context.Context, tx db.Tx) error {
				session, err := f.Users.CreateSession(ctx, tx, member.Principal, identity.RequestMeta{})
				member.Cookie, member.Principal = cookie(session.RawToken), session.Principal
				return err
			}))
		}
		if key == "disabled_password" || key == "disabled_no_password" {
			_, err = f.Users.Deactivate(ctx, p, member.ID, identity.RequestMeta{})
			require(t, err)
			member.Status = "disabled"
			require(t, f.Runner.InTenantTx(ctx, c.ID, func(ctx context.Context, tx db.Tx) error {
				session, err := f.Users.CreateSession(ctx, tx, member.Principal, identity.RequestMeta{})
				if err != nil {
					return err
				}
				member.Cookie, member.Principal = cookie(session.RawToken), session.Principal
				var status string
				var unrevoked bool
				if err := tx.QueryRow(ctx, `SELECT u.status, s.revoked_at IS NULL FROM app.sessions s JOIN app.users u ON u.tenant_id=s.tenant_id AND u.id=s.user_id WHERE s.tenant_id=$1 AND s.id=$2`, c.ID, session.Principal.SessionID).Scan(&status, &unrevoked); err != nil {
					return err
				}
				if status != "disabled" || !unrevoked {
					return fmt.Errorf("%s: disabled session precondition: status=%s unrevoked=%t", key, status, unrevoked)
				}
				return nil
			}))
		}
		c.Users[key] = member
	}
	patch := tenant.Update{}
	for key, value := range map[string]string{"legal_name": "Legal " + suffix, "tax_id": taxID, "address": "Address " + suffix, "phone": "Phone " + suffix, "email": "contact-" + suffix + "@example.test"} {
		v := value
		patch[key] = &v
	}
	c.Details, err = f.Companies.Update(ctx, p, patch, identity.RequestMeta{})
	require(t, err)
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.SetNRGBA(0, 0, tint)
	var data bytes.Buffer
	require(t, png.Encode(&data, img))
	c.Logo = data.Bytes()
	c.Details, err = f.Companies.SetLogo(ctx, p, c.Logo, identity.RequestMeta{})
	require(t, err)
	logo, err := f.Companies.GetLogo(ctx, p, "")
	require(t, err)
	require(t, logo.Body.Close())
	c.ETag = logo.ETag
	require(t, f.Runner.InTenantTx(ctx, c.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT logo_object_key FROM app.tenants WHERE id=$1`, c.ID).Scan(&c.LogoKey)
	}))
	require(t, f.Users.RequestPasswordReset(ctx, c.Users["operator"].Email, identity.RequestMeta{}))
	c.Reset = f.Token(t, c.ID, c.Users["operator"].Email, "password_reset")
	c.Verification = f.Token(t, c.ID, c.Users["admin"].Email, "email_verification")
	// The scenario ends as a fresh signup does: unverified administrators with a pending verification
	// link, which the token-flow tests need. Tests that invite with the administrator call VerifyAdmin.
	// An unverified administrator with invited users is an artifact of this fixture: it cannot happen
	// in production, where only a verified administrator invites (DD-46, T-B1009 V9).
	f.setAdminVerified(t, c.ID, p.UserID, false)
	c.Invitation = f.Token(t, c.ID, c.Users["invited"].Email, "invitation")
	return c
}

// VerifyAdmin confirms the email of the administrator of c (DD-46): the tests that invite with that
// administrator need it, and the scenario does not leave it, so that the verification flows still have
// a user to verify.
func (f *Scenario) VerifyAdmin(t testing.TB, c Company) {
	t.Helper()
	f.setAdminVerified(t, c.ID, c.Users["admin"].ID, true)
}

func (f *Scenario) setAdminVerified(t testing.TB, tenantID, userID uuid.UUID, verified bool) {
	t.Helper()
	require(t, f.Runner.InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
		query := `UPDATE app.users SET email_verified_at=NULL WHERE tenant_id=$1 AND id=$2`
		if verified {
			query = `UPDATE app.users SET email_verified_at=now() WHERE tenant_id=$1 AND id=$2`
		}
		_, err := tx.Exec(ctx, query, tenantID, userID)
		return err
	}))
}

// Token reads the real transactional outbox as its own company, including reissued tokens.
func (f *Scenario) Token(t testing.TB, tenantID uuid.UUID, email, purpose string) string {
	t.Helper()
	var token string
	require(t, f.Runner.InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT payload->>'token' FROM app.outbox_messages WHERE tenant_id=$1 AND recipient=$2 AND template=$3 ORDER BY created_at DESC, id DESC LIMIT 1`, tenantID, email, purpose).Scan(&token)
	}))
	return token
}

// Storage is the in-memory implementation of the existing object storage port.
// Database writes, keys and HTTP streaming still use the real tenant service.
type Storage struct {
	mu      sync.Mutex
	objects map[string][]byte
}

// NewStorage is an empty in-memory store.
func NewStorage() *Storage { return &Storage{objects: map[string][]byte{}} }

// Keys are the keys of the objects the store holds, for the tests that count what the services left in it.
func (s *Storage) Keys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	keys := make([]string, 0, len(s.objects))
	for key := range s.objects {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// Object is the content stored at key.
func (s *Storage) Object(key string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.objects[key]
	return data, ok
}

func (s *Storage) Put(_ context.Context, key string, r io.Reader, _ int64, _ string) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = data
	return nil
}
func (s *Storage) Get(_ context.Context, key string) (io.ReadCloser, objectstore.ObjectInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.objects[key]
	if !ok {
		return nil, objectstore.ObjectInfo{}, objectstore.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(data)), objectstore.ObjectInfo{Size: int64(len(data))}, nil
}
func (s *Storage) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.objects, key)
	return nil
}

// Snapshot includes every persisted field, including audit, sessions, tokens and outbox.
// All reads are under InTenantTx(id); an owner/superuser never proves isolation.
func (f *Scenario) Snapshot(t testing.TB, id uuid.UUID) map[string]string {
	t.Helper()
	result := map[string]string{}
	require(t, f.Runner.InTenantTx(context.Background(), id, func(ctx context.Context, tx db.Tx) error {
		for _, table := range []string{"tenants", "users", "sessions", "user_tokens", "outbox_messages", "audit_log", "tenant_settings", "stages", "categories", "catalog_items", "parties", "party_roles", "party_phones", "project_counters", "projects", "project_stage_changes", "project_currency_changes", "project_notes", "project_attachments", "quote_counters", "quotes", "quote_commands", "quote_items", "quote_payment_terms", "quote_events", "quote_documents", "quote_links", "cash_books", "money_accounts", "cash_openings", "cash_movements", "cash_cost_allocations", "operations", "operation_voids", "operation_commands", "party_ledgers", "party_openings", "ledger_entries", "customer_receipts", "settlement_parts", "purchases", "employee_charges", "ledger_cost_allocations", "supplier_payments", "supplier_credit_applications", "payment_applications"} {
			col := "tenant_id"
			order := "id"
			if table == "tenants" {
				col = "id"
			}
			if table == "cash_books" {
				order = "tenant_id"
			}
			var value string
			if err := tx.QueryRow(ctx, fmt.Sprintf(`SELECT COALESCE(jsonb_agg(to_jsonb(r) ORDER BY %s), '[]'::jsonb)::text FROM app.%s r WHERE %s=$1`, order, table, col), id).Scan(&value); err != nil {
				return err
			}
			result[table] = value
		}
		return nil
	}))

	f.Storage.mu.Lock()
	objects := map[string][]byte{}
	for key, data := range f.Storage.objects {
		if strings.HasPrefix(key, "tenants/"+id.String()+"/") {
			objects[key] = data
		}
	}
	encoded, err := json.Marshal(objects)
	f.Storage.mu.Unlock()
	require(t, err)
	result["objects"] = string(encoded)
	return result
}
