package quote

import (
	"context"
	"errors"
	"expvar"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/quote/store"
	"github.com/google/uuid"
)

const linkKeyCheckPeriod = time.Hour

// ErrLinkKeyCheckIncomplete is what a pass returns when it could not read every company. Its text is fixed because the dispatcher logs the
// error of a task as it is.
var ErrLinkKeyCheckIncomplete = errors.New("quote: link key check incomplete")

// CompanyDirectory gives the id of every company, and sees nothing else of them. The tenant service satisfies it.
type CompanyDirectory interface {
	CompanyIDs(ctx context.Context) ([]uuid.UUID, error)
}

// activeLinks is what the last complete pass counted over every company; nil means unknown, and is published as null, never as a zero.
var activeLinks atomic.Pointer[map[string]int64]

func init() {
	// The versions are the ones of the configuration, plus the ones that are missing from it: a handful. They are public, as part of a link.
	expvar.Publish("quote_active_links_by_key_version", expvar.Func(func() any {
		if links := activeLinks.Load(); links != nil {
			return *links
		}
		return nil
	}))
}

// LinkKeyCheck is the hourly task that compares the keys of this process with the versions the open links were signed with. A version that is
// not configured closes its links with no error anywhere else (a public link that does not verify is a 404 like any other), so a deployment
// that lost a key, or retired one too soon, has to say so. Its gauge also tells when an old key can be retired: when nothing uses it.
//
// It reads each company with the role of that company and writes nothing.
// T-005-B602 (005/plan §12.3 D-3, ADR-039)
type LinkKeyCheck struct {
	s         *Service
	companies CompanyDirectory
}

// LinkKeyCheck builds the task. A directory that is missing is a bug of the startup.
func (s *Service) LinkKeyCheck(companies CompanyDirectory) *LinkKeyCheck {
	if companies == nil {
		panic("quote: link key check without a directory of companies")
	}
	return &LinkKeyCheck{s: s, companies: companies}
}

// Name is the name the dispatcher logs the task with.
func (*LinkKeyCheck) Name() string { return "quote_link_key_check" }

// Every is the period of the task: the dispatcher runs it at start and then once an hour.
func (*LinkKeyCheck) Every() time.Duration { return linkKeyCheckPeriod }

// Run does one pass and logs each version that is missing, with how many open links it closes.
func (c *LinkKeyCheck) Run(ctx context.Context) error {
	ids, err := c.companies.CompanyIDs(ctx)
	if err != nil {
		return c.unknown(ctx)
	}
	links := map[string]int64{}
	for _, version := range c.s.d.Links.versions {
		links[version] = 0
	}
	for _, id := range ids {
		var rows []store.CountActiveQuoteLinksRow
		if err := c.s.d.Runner.InTenantTx(ctx, id, func(ctx context.Context, tx db.Tx) error {
			var err error
			rows, err = store.New(tx).CountActiveQuoteLinks(ctx, id)
			return err
		}); err != nil {
			return c.unknown(ctx)
		}
		for _, row := range rows {
			links[row.KeyVersion] += row.Links
		}
	}
	activeLinks.Store(&links)
	for version, n := range links {
		if n > 0 && !c.s.d.Links.has(version) {
			c.s.d.Logger.LogAttrs(ctx, slog.LevelError, "open quote links signed with a key that is not configured", slog.String("event", "quote_link_keys_missing"),
				slog.String("key_version", version), slog.Int64("links", n))
		}
	}
	return nil
}

func (c *LinkKeyCheck) unknown(ctx context.Context) error {
	activeLinks.Store(nil)
	if ctx.Err() != nil {
		return context.Canceled
	}
	return ErrLinkKeyCheckIncomplete
}
