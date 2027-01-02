package quote

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/fdelillo/crm/internal/platform/ratelimit"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	xrate "golang.org/x/time/rate"
)

type manualClock struct {
	mu sync.Mutex
	at time.Time
}

func (c *manualClock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.at }

func (c *manualClock) advance(d time.Duration) { c.mu.Lock(); defer c.mu.Unlock(); c.at = c.at.Add(d) }

// publicDownloads is the public route over a database that only counts how many times it is asked, and has no link.
type publicDownloads struct {
	t              *testing.T
	h              http.Handler
	links          *PublicLinks
	clk            *manualClock
	perIP, perLink *ratelimit.Limiter
	queries        int
}

func newPublicDownloads(t *testing.T) *publicDownloads {
	p := &publicDownloads{t: t, links: testLinks(t, LinkKey{"1", testKey('a')}), clk: &manualClock{at: time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)}}
	// The quotas of production (internal/app/api.go).
	p.perIP = ratelimit.NewLimiter(xrate.Every(3*time.Second), 20, p.clk, time.Hour)
	p.perLink = ratelimit.NewLimiter(xrate.Every(6*time.Second), 10, p.clk, time.Hour)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	service := &Service{d: Deps{Links: p.links, Logger: logger, Runner: runnerFunc(func(context.Context, func(context.Context, db.Tx) error) error {
		p.queries++
		return ErrNotFound
	})}}
	r := chi.NewRouter()
	r.Use(httpx.ClientIP(nil, logger))
	RegisterPublicRoutes(r, service, p.perIP, p.perLink, logger)
	p.h = r
	return p
}

func (p *publicDownloads) path(tenantID, linkID uuid.UUID) string {
	p.t.Helper()
	address, ok := p.links.url("1", tenantID, linkID)
	if !ok {
		p.t.Fatal("no key")
	}
	return strings.TrimPrefix(address, "https://crm.example.test")
}

func (p *publicDownloads) get(ip, path string, want int) http.Header {
	p.t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	req.RemoteAddr = ip + ":1234"
	rec := httptest.NewRecorder()
	p.h.ServeHTTP(rec, req)
	if rec.Code != want || rec.Header().Get("X-Robots-Tag") != "noindex, nofollow, noarchive" {
		p.t.Fatalf("%d with %v, want %d: %s", rec.Code, rec.Header(), want, rec.Body.String())
	}
	return rec.Header()
}

// T-005-B601 (005/US-3.7, FR-014, DD-7, INV-15, plan §10): an address of the network that spent its quota gets a 429 with Retry-After and
// the database is not asked, not even for a right link. The quota comes back at its pace.
func TestPublicQuotaOfAnAddressAsksNothingOfTheDatabase(t *testing.T) {
	p := newPublicDownloads(t)
	tenantID := uuid.New()
	for range 20 { // a link each, so none spends its own quota
		p.get("192.0.2.1", p.path(tenantID, uuid.New()), 404)
	}
	if p.queries != 20 || p.perLink.Keys() != 20 {
		t.Fatalf("%d questions to the database and %d quotas of links, want 20 of each", p.queries, p.perLink.Keys())
	}
	if got := p.get("192.0.2.1", p.path(tenantID, uuid.New()), 429).Get("Retry-After"); got != "3" {
		t.Errorf("Retry-After = %q, want 3", got)
	}
	if p.queries != 20 || p.perLink.Keys() != 20 {
		t.Errorf("past the quota: %d questions to the database, %d quotas of links", p.queries, p.perLink.Keys())
	}
	p.get("192.0.2.2", p.path(tenantID, uuid.New()), 404) // another address has its own
	p.clk.advance(3 * time.Second)
	p.get("192.0.2.1", p.path(tenantID, uuid.New()), 404)
	p.get("192.0.2.1", p.path(tenantID, uuid.New()), 429)
}

// T-005-B601 (005/US-3.7, FR-014, INV-15): a right link has its own quota whatever address asks for it.
func TestPublicQuotaOfALinkIsSharedByEveryAddress(t *testing.T) {
	p := newPublicDownloads(t)
	path := p.path(uuid.New(), uuid.New())
	for i := range 10 {
		p.get(fmt.Sprintf("192.0.2.%d", i+1), path, 404)
	}
	if got := p.get("192.0.2.99", path, 429).Get("Retry-After"); got != "6" {
		t.Errorf("Retry-After = %q, want 6", got)
	}
	if p.queries != 10 || p.perLink.Keys() != 1 {
		t.Errorf("%d questions to the database, %d quotas of links", p.queries, p.perLink.Keys())
	}
}

// T-005-B601, T-005-B602 (005/plan §10, INV-15): what somebody makes up never opens a quota of a link nor asks the database, so the memory of the quotas
// grows only with the addresses (an IPv6 network of /64 is one) and with what the server signed, and both go away when nobody uses them.
func TestPublicQuotasHaveABoundedMemory(t *testing.T) {
	p := newPublicDownloads(t)
	right := p.path(uuid.New(), uuid.New())
	for i := range 200 {
		parts := strings.Split(right, "/")
		parts[5] = uuid.NewString() // another company, with the signature of a right link
		p.get(fmt.Sprintf("198.51.100.%d", i+1), strings.Join(parts, "/"), 404)
	}
	if p.queries != 0 || p.perLink.Keys() != 0 || p.perIP.Keys() != 200 {
		t.Fatalf("made-up links: %d questions to the database, %d quotas of links, %d of addresses", p.queries, p.perLink.Keys(), p.perIP.Keys())
	}
	if got := publicQuotaKeys.String(); got != `{"ip": 200, "link": 0}` {
		t.Errorf("gauge = %s", got)
	}
	for i := range 20 {
		p.get(fmt.Sprintf("[2001:db8:1:2::%x]", i+1), strings.Replace(right, "/pdf", "A/pdf", 1), 404)
	}
	if got := p.perIP.Keys(); got != 201 {
		t.Errorf("%d quotas after twenty addresses of one /64, want 201", got)
	}
	p.clk.advance(2 * time.Hour)
	p.get("192.0.2.1", right, 404)
	if p.perIP.Keys() != 1 || p.perLink.Keys() != 1 {
		t.Errorf("after two hours: %d quotas of addresses, %d of links, want one of each", p.perIP.Keys(), p.perLink.Keys())
	}
}
