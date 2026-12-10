//go:build integration

package app_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
)

// createProjectAs creates a project of the company through the service, with the administrator as the actor.
func createProjectAs(t *testing.T, f *e2e.Scenario, c e2e.Company, customerID uuid.UUID, name string) project.Project {
	t.Helper()
	got, err := f.Projects.Create(context.Background(), c.Users["admin"].Principal,
		project.NewProject{RequestID: uuid.New(), Name: name, CustomerID: customerID, Currency: "ARS"}, project.RequestMeta{})
	if err != nil {
		t.Fatalf("create project %q: %v", name, err)
	}
	return got
}

// projectsAPI is the HTTP router with the real services of 001 to 004; every exchange is checked against the contracts and
// against Cache-Control: no-store (do).
type projectsAPI struct{ *stagesAPI }

func newProjectsAPI(t *testing.T) *projectsAPI {
	t.Helper()
	f := e2e.New(t, pgtest.AppPool(t))
	root := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Clock, f.Logger),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()},
		app.NewCommonMiddleware(f.Logger, true, nil))
	return &projectsAPI{&stagesAPI{t: t, f: f, h: root}}
}

type projectResultBody struct {
	Project struct {
		ID       string `json:"id"`
		Number   string `json:"number"`
		Name     string `json:"name"`
		Currency string `json:"currency"`
		Origin   string `json:"origin"`
		Revision int64  `json:"revision"`
		Closed   bool   `json:"closed"`
		Address  *string
		Customer struct {
			ID         string `json:"id"`
			Name       string `json:"name"`
			RoleActive bool   `json:"role_active"`
		} `json:"customer"`
		Stage struct {
			Name   string `json:"name"`
			Type   string `json:"type"`
			Active bool   `json:"active"`
		} `json:"stage"`
		Capabilities map[string]bool `json:"capabilities"`
	} `json:"project"`
	Warnings []string `json:"warnings"`
}

func projectBody(customer, name string) string {
	return `{"request_id":"` + uuid.NewString() + `","name":"` + name + `","customer_id":"` + customer + `","currency":"ARS"}`
}

// T-004-B103 (004/US-1.1, US-1.4, FR-001, FR-007, FR-013, SC-003): the creation is a 201 that the sheet reads back, the same
// request again is the same 201, and the list shows it with its customer and stage.
func TestProjectsHTTPCreateReadAndReplay(t *testing.T) {
	a := newProjectsAPI(t)
	customer := createPartyAs(t, a.f, a.f.A, "Ana Gómez", "11 4567-8901")
	body := `{"request_id":"` + uuid.NewString() + `","name":"  Casa Pérez  ","customer_id":"` + customer.ID.String() +
		`","currency":"USD","address":"Calle 1","estimated_delivery_date":"2026-12-31","description":null}`
	rec := a.json("operator", "POST", "/api/v1/projects", body, 201)
	var created projectResultBody
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	p := created.Project
	if p.Number != "P-0001" || p.Name != "Casa Pérez" || p.Currency != "USD" || p.Origin != "normal" || p.Revision != 1 || p.Closed ||
		p.Customer.Name != "Ana Gómez" || !p.Customer.RoleActive || p.Stage.Type != "open" || !p.Stage.Active || len(created.Warnings) != 0 {
		t.Fatalf("created = %+v", created)
	}
	for name, on := range p.Capabilities {
		if on {
			t.Errorf("capability %s is true with no provider installed", name)
		}
	}
	var read projectResultBody
	if err := json.Unmarshal(a.do("admin", "GET", "/api/v1/projects/"+p.ID, "", "", 200).Body.Bytes(), &read); err != nil || read.Project.ID != p.ID || read.Project.Name != "Casa Pérez" {
		t.Fatalf("read = %+v, %v", read, err)
	}
	before := a.f.Snapshot(t, a.f.A.ID)
	again := a.json("operator", "POST", "/api/v1/projects", body, 201)
	var replay projectResultBody
	if err := json.Unmarshal(again.Body.Bytes(), &replay); err != nil || replay.Project.ID != p.ID || replay.Project.Number != "P-0001" {
		t.Fatalf("replay = %+v, %v", replay, err)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	// The same request id with another body, or by another user, is a conflict and writes nothing.
	other := strings.Replace(body, "Casa Pérez", "Otra obra", 1)
	if got := problemCode(t, a.json("operator", "POST", "/api/v1/projects", other, 409)); got != "invalid_state" {
		t.Fatalf("code = %s", got)
	}
	if got := problemCode(t, a.json("admin", "POST", "/api/v1/projects", body, 409)); got != "invalid_state" {
		t.Fatalf("code = %s", got)
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
	var list struct {
		Items   []projectResultBody `json:"-"`
		HasMore bool                `json:"has_more"`
		Raw     []json.RawMessage   `json:"items"`
	}
	if err := json.Unmarshal(a.do("operator", "GET", "/api/v1/projects?q=P-0001&status=open", "", "", 200).Body.Bytes(), &list); err != nil || len(list.Raw) != 1 || list.HasMore {
		t.Fatalf("list = %d items, more=%v, %v", len(list.Raw), list.HasMore, err)
	}
}

// T-004-B103 (004/FR-001, FR-014, INV-3, FR-013): every way a creation can be refused has its status and code.
func TestProjectsHTTPCreateErrors(t *testing.T) {
	a := newProjectsAPI(t)
	customer := createPartyAs(t, a.f, a.f.A, "Ana Gómez", "11 4567-8901")
	archived := createPartyAs(t, a.f, a.f.A, "Archivada", "11 4567-8902")
	supplier := createPartyAs(t, a.f, a.f.A, "Proveedor", "11 4567-8903", party.RoleSupplier)
	foreign := createPartyAs(t, a.f, a.f.B, "Ajena", "11 4567-8904")
	if _, err := a.f.Parties.Archive(context.Background(), a.f.A.Users["admin"].Principal, archived.ID, party.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	id, rid := customer.ID.String(), uuid.NewString()
	for _, tc := range []struct {
		name, body string
		status     int
		code       string
	}{
		{"unknown member", `{"request_id":"` + rid + `","name":"x","customer_id":"` + id + `","currency":"ARS","extra":1}`, 400, "malformed_request"},
		{"null in a required member", `{"request_id":"` + rid + `","name":null,"customer_id":"` + id + `","currency":"ARS"}`, 400, "malformed_request"},
		{"wrong type", `{"request_id":"` + rid + `","name":5,"customer_id":"` + id + `","currency":"ARS"}`, 400, "malformed_request"},
		{"not an object", `[]`, 400, "malformed_request"},
		{"repeated customer_id", `{"request_id":"` + rid + `","name":"x","customer_id":"` + id + `","customer_id":"` + uuid.NewString() + `","currency":"ARS"}`, 400, "malformed_request"},
		{"repeated request_id", `{"request_id":"` + rid + `","request_id":"` + uuid.NewString() + `","name":"x","customer_id":"` + id + `","currency":"ARS"}`, 400, "malformed_request"},
		{"absent members", `{}`, 422, "validation_failed:currency/required"},
		{"empty name", `{"request_id":"` + rid + `","name":"   ","customer_id":"` + id + `","currency":"ARS"}`, 422, "validation_failed:name/required"},
		{"unknown currency", `{"request_id":"` + rid + `","name":"x","customer_id":"` + id + `","currency":"EUR"}`, 422, "validation_failed:currency/invalid_value"},
		{"bad date", `{"request_id":"` + rid + `","name":"x","customer_id":"` + id + `","currency":"ARS","estimated_delivery_date":"31/12/2026"}`, 422, "validation_failed:estimated_delivery_date/invalid_format"},
		{"customer is not a uuid", `{"request_id":"` + rid + `","name":"x","customer_id":"nope","currency":"ARS"}`, 422, "validation_failed:customer_id/invalid_format"},
		{"customer of another company", projectBody(foreign.ID.String(), "x"), 404, "not_found"},
		{"party that is not a customer", projectBody(supplier.ID.String(), "x"), 404, "not_found"},
		{"unknown customer", projectBody(uuid.NewString(), "x"), 404, "not_found"},
		{"archived customer", projectBody(archived.ID.String(), "x"), 409, "invalid_state"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := a.f.Snapshot(t, a.f.A.ID)
			got := problemCode(t, a.json("admin", "POST", "/api/v1/projects", tc.body, tc.status))
			if got != tc.code {
				t.Fatalf("code = %s, want %s", got, tc.code)
			}
			assertUnchanged(t, a.f, a.f.A.ID, before)
		})
	}
}

// T-004-B103 (004/FR-007, DD-7): the parameters of the list are validated like the contract says, and a repeated one is
// refused; a valid id of another company is an empty list.
func TestProjectsHTTPListParameters(t *testing.T) {
	a := newProjectsAPI(t)
	for _, query := range []string{"limit=0", "limit=101", "limit=x", "offset=-1", "offset=1000001", "q=" + strings.Repeat("a", 121),
		"customer_id=nope", "stage_id=nope", "status=other", "archived=other", "overdue=yes", "overdue=1", "limit=1&limit=2"} {
		if got := problemCode(t, a.do("admin", "GET", "/api/v1/projects?"+query, "", "", 400)); got != "malformed_request" {
			t.Errorf("%s: code = %s", query, got)
		}
	}
	for _, query := range []string{"", "limit=100&offset=1000000", "q=" + strings.Repeat("a", 120), "customer_id=" + uuid.NewString(),
		"stage_id=" + uuid.NewString(), "status=closed&archived=only&overdue=true", "overdue=false"} {
		var body struct {
			Items   []json.RawMessage `json:"items"`
			HasMore bool              `json:"has_more"`
		}
		if err := json.Unmarshal(a.do("admin", "GET", "/api/v1/projects?"+query, "", "", 200).Body.Bytes(), &body); err != nil || len(body.Items) != 0 || body.HasMore {
			t.Errorf("%s: %v items=%d", query, err, len(body.Items))
		}
	}
}

// T-004-B103 (004/FR-012, DD-30, DD-17 de 001): body limit, media type, cross-origin and method rules of the creation.
func TestProjectsHTTPTransportRules(t *testing.T) {
	a := newProjectsAPI(t)
	customer := createPartyAs(t, a.f, a.f.A, "Ana Gómez", "11 4567-8901")
	body := projectBody(customer.ID.String(), "Casa")
	before := a.f.Snapshot(t, a.f.A.ID)
	oversize := `{"request_id":"` + uuid.NewString() + `","name":"` + strings.Repeat("x", 64*1024) + `"}`
	if got := problemCode(t, a.json("admin", "POST", "/api/v1/projects", oversize, 413)); got != "payload_too_large" {
		t.Fatalf("code = %s", got)
	}
	for _, ct := range []string{"", "text/plain"} {
		if got := problemCode(t, a.do("admin", "POST", "/api/v1/projects", ct, body, 415)); got != "unsupported_media_type" {
			t.Fatalf("code = %s", got)
		}
	}
	req := httptest.NewRequest("POST", "/api/v1/projects", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	req.AddCookie(a.f.A.Users["admin"].Cookie)
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	if rec.Code != 403 || problemCode(t, rec) != "forbidden" {
		t.Fatalf("cross-origin: %d %s", rec.Code, rec.Body.String())
	}
	if got := problemCode(t, a.do("admin", "PUT", "/api/v1/projects", "application/json", body, 405)); got != "method_not_allowed" {
		t.Fatalf("code = %s", got)
	}
	a.do("", "POST", "/api/v1/projects", "application/json", body, 401)
	a.do("", "GET", "/api/v1/projects", "", "", 401)
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-004-B105 (004/US-2.1, FR-012, INV-8): every financial route has a real 409 with no provider, after the permission and
// the membership of the project; nothing is written and no body carries an amount.
func TestProjectsHTTPFinancialRoutesAreUnavailable(t *testing.T) {
	a := newProjectsAPI(t)
	customer := createPartyAs(t, a.f, a.f.A, "Ana Gómez", "11 4567-8901")
	own := createProjectAs(t, a.f, a.f.A, customer.ID, "Casa")
	id, adj := own.ID.String(), uuid.NewString()
	before := a.f.Snapshot(t, a.f.A.ID)
	for _, tc := range []struct {
		method, path string
		operator     int
	}{
		{"POST", "/api/v1/projects/ongoing", 403},
		{"GET", "/api/v1/projects/" + id + "/finance", 409},
		{"GET", "/api/v1/projects/" + id + "/receipts", 409},
		{"GET", "/api/v1/projects/" + id + "/adjustments", 409},
		{"POST", "/api/v1/projects/" + id + "/adjustments", 403},
		{"POST", "/api/v1/projects/" + id + "/adjustments/" + adj + "/void", 403},
		{"GET", "/api/v1/projects/" + id + "/payment-schedule/history", 409},
		{"GET", "/api/v1/projects/" + id + "/payment-schedule", 409},
		{"PUT", "/api/v1/projects/" + id + "/payment-schedule", 409},
		{"DELETE", "/api/v1/projects/" + id + "/payment-schedule", 409},
		{"POST", "/api/v1/projects/" + id + "/opening/void", 403},
		{"GET", "/api/v1/projects/" + id + "/costs", 403},
		{"POST", "/api/v1/projects/" + id + "/margin-query", 403},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			a.do("", tc.method, tc.path, "", "", 401)
			if got := problemCode(t, a.do("admin", tc.method, tc.path, "application/json", `{}`, 409)); got != "invalid_state" {
				t.Fatalf("admin code = %s", got)
			}
			rec := a.do("operator", tc.method, tc.path, "application/json", `{}`, tc.operator)
			if tc.operator == 403 && problemCode(t, rec) != "forbidden" {
				t.Fatalf("operator code = %s", problemCode(t, rec))
			}
			if strings.Contains(tc.path, id) {
				foreign := strings.Replace(tc.path, id, uuid.NewString(), 1)
				if got := problemCode(t, a.do("admin", tc.method, foreign, "application/json", `{}`, 404)); got != "not_found" {
					t.Fatalf("absent project code = %s", got)
				}
			}
		})
	}
	assertUnchanged(t, a.f, a.f.A.ID, before)
}

// T-004-B104 (004/DD-13): the operations of later phases are not registered: no placeholder answers for them.
func TestProjectsHTTPPendingOperationsAreNotRegistered(t *testing.T) {
	a := newProjectsAPI(t)
	customer := createPartyAs(t, a.f, a.f.A, "Ana Gómez", "11 4567-8901")
	id := createProjectAs(t, a.f, a.f.A, customer.ID, "Casa").ID.String()
	for key := range pendingOperations {
		parts := strings.SplitN(key, " ", 2)
		path := strings.NewReplacer("{projectId}", id, "{attachmentId}", uuid.NewString()).Replace(parts[1])
		req := httptest.NewRequest(parts[0], path, nil)
		req.AddCookie(a.f.A.Users["admin"].Cookie)
		rec := httptest.NewRecorder()
		a.h.ServeHTTP(rec, req)
		if rec.Code != 404 && rec.Code != 405 {
			t.Errorf("%s answers %d, want 404 or 405 while it is pending", key, rec.Code)
		}
	}
}

type installedProvider struct{ project.UnavailableFinance }

func (installedProvider) Available() bool { return true }

// installedLinks stands for a commercial-links guard of the installed modules: with a ledger present "no links" is not a fact.
type installedLinks struct{ project.NoCommercialLinks }

// T-004-B105 (004/FR-012, INV-8): a provider that is installed is not an unavailable one. Until its operations exist the
// route fails closed with an operational error: never the 409 of "not installed", never a success with an amount of zero.
func TestProjectsHTTPInstalledProviderIsNeverReportedUnavailableNorZero(t *testing.T) {
	f := e2e.New(t, pgtest.AppPool(t))
	svc := project.NewService(project.Deps{Runner: f.Runner, Audit: audit.NewRecorder(), Clock: f.Clock, Logger: f.Logger, Pipeline: f.Settings,
		Customers: f.Parties, Locations: f.Companies, Finance: installedProvider{}, Costs: installedProvider{}, Links: installedLinks{}, Storage: f.Storage})
	root := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, svc, f.Clock, f.Logger),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()},
		app.NewCommonMiddleware(f.Logger, true, nil))
	a := &projectsAPI{&stagesAPI{t: t, f: f, h: root}}
	customer := createPartyAs(t, f, f.A, "Ana Gómez", "11 4567-8901")
	own := createProjectAs(t, f, f.A, customer.ID, "Casa")
	for _, path := range []string{"/finance", "/receipts", "/adjustments", "/payment-schedule", "/costs"} {
		rec := a.do("admin", "GET", "/api/v1/projects/"+own.ID.String()+path, "", "", 500)
		if got := problemCode(t, rec); got != "internal" || strings.Contains(rec.Body.String(), "amount") {
			t.Errorf("%s: code %s body %s, want the operational error and no amount", path, got, rec.Body.String())
		}
	}
}
