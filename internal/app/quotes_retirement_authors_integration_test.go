//go:build integration

package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/quote/pdf"
	"github.com/google/uuid"
)

// withQuoteAuthors is the same API over the same company, with quotes that read their authors from another provider.
func withQuoteAuthors(a *projectsAPI, authors quote.Authors) *projectsAPI {
	f := a.f
	quotes := quote.NewService(quote.Deps{Runner: f.Runner, Audit: audit.NewRecorder(), Clock: f.Clock, Logger: f.Logger, Projects: f.Projects, Defaults: f.Settings,
		Authors: authors, Customers: f.Parties, Company: f.Companies, Renderer: pdf.New(), Storage: f.Storage, Links: f.Links, Ledger: quote.UnavailableApprovalLedger{}, ProjectApprovals: quote.UnavailableProjectApprovals{}})
	root := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, quotes, f.Clock, f.Logger, nil, nil),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()},
		app.NewCommonMiddleware(f.Logger, true, nil))
	return &projectsAPI{&stagesAPI{t: a.t, f: f, h: root}}
}

type unavailableAuthors struct{}

func (unavailableAuthors) AuthorNamesInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) (map[uuid.UUID]string, error) {
	return nil, fmt.Errorf("test: authors: %w", db.ErrUnavailable)
}

// absentAuthor asks the real provider of identity also for a user that does not exist: its answer for a missing author.
type absentAuthor struct{ quote.Authors }

func (m absentAuthor) AuthorNamesInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	return m.Authors.AuthorNamesInTx(ctx, tx, tenantID, append(slices.Clone(ids), uuid.New()))
}

func renameUserAs(t *testing.T, a *projectsAPI, userID uuid.UUID, name string) {
	t.Helper()
	err := a.f.Runner.InTenantTx(context.Background(), a.f.A.ID, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE app.users SET name = $2 WHERE id = $1`, userID, name)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// T-005-B305 AU-02, AU-03, AU-05 (005/US-1.9, FR-012, FR-017, contract 0.2.0): through the router of production and the authors of identity,
// the sheet, the list and the replay of the command give the author with the name of now, and the actor carries its id and its
// name only: no email, role nor status.
func TestQuotesHTTPRetirementAuthorIsReadNow(t *testing.T) {
	a := newProjectsAPI(t)
	q := createQuoteAs(t, a.f, a.f.A, "Propuesta")
	path, body := "/api/v1/quotes/"+q.ID.String(), retireBody(uuid.NewString(), 1, "El cliente eligió otra")
	first := decodeQuoteResult(t, a.json("operator", "POST", path+"/discard", body, 200).Body.Bytes())
	author := a.f.A.Users["operator"]
	renameUserAs(t, a, author.ID, "Olga Nueva")

	type retiredQuote struct {
		LastRetirement struct {
			Actor map[string]any `json:"actor"`
		} `json:"last_retirement"`
	}
	var replay struct {
		Quote retiredQuote `json:"quote"`
	}
	raw := a.json("operator", "POST", path+"/discard", body, 200).Body.Bytes()
	if err := json.Unmarshal(raw, &replay); err != nil {
		t.Fatal(err)
	}
	if again := decodeQuoteResult(t, raw); again.Receipt != first.Receipt {
		t.Fatalf("receipt of the replay = %+v, want %+v", again.Receipt, first.Receipt)
	}
	var sheet retiredQuote
	if err := json.Unmarshal(a.do("admin", "GET", path, "", "", 200).Body.Bytes(), &sheet); err != nil {
		t.Fatal(err)
	}
	listRaw := a.do("admin", "GET", "/api/v1/projects/"+q.ProjectID.String()+"/quotes", "", "", 200).Body.String()
	var list struct {
		Items []retiredQuote `json:"items"`
	}
	if err := json.Unmarshal([]byte(listRaw), &list); err != nil || len(list.Items) != 1 {
		t.Fatalf("list = %s, %v", listRaw, err)
	}
	for name, got := range map[string]retiredQuote{"replay": replay.Quote, "sheet": sheet, "list": list.Items[0]} {
		if actor := got.LastRetirement.Actor; len(actor) != 2 || actor["id"] != author.ID.String() || actor["name"] != "Olga Nueva" {
			t.Errorf("%s: actor = %v, want only the id and the new name", name, actor)
		}
	}
	if strings.Contains(listRaw, author.Email) {
		t.Error("the list carries the email of the author")
	}
}

// T-005-B305 AU-04 (005/plan §8.1, INV-1): when the authors cannot be read, the sheet, the list and the command are a 503; when the author
// of an event is missing, they are a 500 and never the 404 of a quote that exists. A draft of the same project, with no history, is
// still read, and nothing is written.
func TestQuotesHTTPRetirementWithoutItsAuthor(t *testing.T) {
	a := newProjectsAPI(t)
	retired := createQuoteAs(t, a.f, a.f.A, "Descartada")
	a.json("operator", "POST", "/api/v1/quotes/"+retired.ID.String()+"/discard", retireBody(uuid.NewString(), 1, "x"), 200)
	draft := createQuoteAs(t, a.f, a.f.A, "Borrador")
	for name, tc := range map[string]struct {
		authors quote.Authors
		status  int
		code    string
	}{
		"provider down":  {unavailableAuthors{}, 503, "service_unavailable"},
		"author missing": {absentAuthor{a.f.Users}, 500, "internal"},
	} {
		t.Run(name, func(t *testing.T) {
			b := withQuoteAuthors(a, tc.authors)
			before := a.f.Snapshot(t, a.f.A.ID)
			if got := problemCode(t, b.do("admin", "GET", "/api/v1/quotes/"+retired.ID.String(), "", "", tc.status)); got != tc.code {
				t.Errorf("sheet: code = %s, want %s", got, tc.code)
			}
			if got := problemCode(t, b.do("admin", "GET", "/api/v1/projects/"+retired.ProjectID.String()+"/quotes", "", "", tc.status)); got != tc.code {
				t.Errorf("list: code = %s, want %s", got, tc.code)
			}
			if got := problemCode(t, b.json("admin", "POST", "/api/v1/quotes/"+draft.ID.String()+"/cancel", retireBody(uuid.NewString(), 1, "x"), tc.status)); got != tc.code {
				t.Errorf("cancel: code = %s, want %s", got, tc.code)
			}
			b.do("admin", "GET", "/api/v1/quotes/"+draft.ID.String(), "", "", 200)
			assertUnchanged(t, a.f, a.f.A.ID, before)
		})
	}
}
