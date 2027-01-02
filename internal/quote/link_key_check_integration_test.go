//go:build integration

package quote_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"expvar"
	"maps"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/google/uuid"
)

type companyIDs struct {
	ids []uuid.UUID
	err error
}

func (c companyIDs) CompanyIDs(context.Context) ([]uuid.UUID, error) { return c.ids, c.err }

// activeLinks is the gauge of the open links by version, nil when it is not known.
func activeLinks(t *testing.T) map[string]int64 {
	t.Helper()
	var out map[string]int64
	if err := json.Unmarshal([]byte(expvar.Get("quote_active_links_by_key_version").String()), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// T-005-B601, T-005-B602 (005/plan §12.3 D-3, ADR-039, INV-15): a process with no key for links that are open, by a wrong deployment or a rotation that
// dropped one too soon, says so with the version and how many they are, and nothing of them. A rotation that keeps the old key has nothing to
// say, and its gauge tells when the old key can go: when no open link uses it. What cannot be counted is unknown, never zero.
func TestLinkKeyCheck(t *testing.T) {
	links := func(versions ...string) *quote.PublicLinks {
		t.Helper()
		keys := make([]quote.LinkKey, len(versions))
		for i, v := range versions {
			keys[i] = quote.LinkKey{Version: v, Key: bytes.Repeat([]byte(v[:1]), 32)}
		}
		out, err := quote.NewPublicLinks("https://crm.example.test", keys)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	using := func(e *env, l *quote.PublicLinks) *env { return e.with(func(d *quote.Deps) { d.Links = l }) }
	check := func(e *env, companies quote.CompanyDirectory) (string, error) {
		before := e.logs.String()
		err := e.svc.LinkKeyCheck(companies).Run(context.Background())
		return strings.TrimPrefix(e.logs.String(), before), err
	}
	first := using(newEnv(t), links("one"))
	second := first.sibling()
	_, q := first.draftWithLines()
	first.send(q.ID)
	_, other := second.draftWithLines()
	second.send(other.ID)
	companies := companyIDs{ids: []uuid.UUID{first.co.ID, second.co.ID}}

	if log, err := check(first, companies); err != nil || log != "" || !maps.Equal(activeLinks(t), map[string]int64{"one": 2}) {
		t.Fatalf("with its key: %v, %q, %v", err, log, activeLinks(t))
	}
	rotated := using(first, links("two", "one"))
	if log, err := check(rotated, companies); err != nil || log != "" || !maps.Equal(activeLinks(t), map[string]int64{"one": 2, "two": 0}) {
		t.Errorf("rotated: %v, %q, %v", err, log, activeLinks(t))
	}
	wrong := using(first, links("two"))
	log, err := check(wrong, companies)
	if err != nil || strings.Count(log, "event=quote_link_keys_missing key_version=one links=2") != 1 || strings.Count(log, "\n") != 1 || strings.Contains(log, first.co.ID.String()) {
		t.Errorf("without the key: %v, %s", err, log)
	}
	if err := wrong.shareError(q.ID); err == nil {
		t.Error("a link with no key was shared")
	}

	first.revokeLink(q.ID, "Error")
	second.cancel(other.ID, "Error")
	if log, err := check(wrong, companies); err != nil || log != "" || !maps.Equal(activeLinks(t), map[string]int64{"two": 0, "one": 0}) && !maps.Equal(activeLinks(t), map[string]int64{"two": 0}) {
		t.Errorf("with every link closed: %v, %q, %v", err, log, activeLinks(t))
	}

	if _, err := check(first, companyIDs{err: errInjected}); !errors.Is(err, quote.ErrLinkKeyCheckIncomplete) || errors.Is(err, errInjected) || activeLinks(t) != nil {
		t.Errorf("with no directory: %v, %v", err, activeLinks(t))
	}
	down := first.with(func(d *quote.Deps) {
		d.Runner = &countedRunner{TxRunner: d.Runner, down: func(int) error { return db.ErrUnavailable }}
	})
	if _, err := check(down, companies); !errors.Is(err, quote.ErrLinkKeyCheckIncomplete) || activeLinks(t) != nil {
		t.Errorf("with no database: %v, %v", err, activeLinks(t))
	}
}

func (e *env) shareError(id uuid.UUID) error {
	_, err := e.svc.Share(context.Background(), e.co.Operator, id)
	return err
}
