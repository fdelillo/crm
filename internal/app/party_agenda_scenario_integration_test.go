//go:build integration

package app_test

import (
	"io"
	"log/slog"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/outbox"
	"github.com/fdelillo/crm/internal/platform/password"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/tenant"
	"github.com/fdelillo/crm/internal/testsupport/apitest"
	"github.com/fdelillo/crm/internal/testsupport/contract"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
)

// agendaSummaries decodes the items of a GET /parties answer.
func agendaSummaries(t *testing.T, raw []byte) []summaryBody {
	t.Helper()
	return decodeInto[struct{ Items []summaryBody }](t, raw).Items
}

// agendaView is what the scenario compares of a listed party: its name, roles and archived flag.
type agendaView struct {
	Name     string
	Roles    []string
	Archived bool
}

func agendaViews(items []summaryBody) []agendaView {
	out := make([]agendaView, len(items))
	for i, it := range items {
		out[i] = agendaView{it.Name, it.Roles, it.Archived}
	}
	slices.SortFunc(out, func(a, b agendaView) int {
		switch {
		case a.Name < b.Name:
			return -1
		case a.Name > b.Name:
			return 1
		}
		return 0
	})
	return out
}

// newAgendaAPI builds the real services and the router with every party route, logging to logger, and returns a factory
// of sessions (each with its own cookie jar and every exchange validated against the contracts) and the runner of the
// database.
func newAgendaAPI(t *testing.T, logger *slog.Logger) (newClient func() configurationClient, runner db.TxRunner) {
	t.Helper()
	c := clock.Real{}
	runner = db.NewTxRunner(pgtest.AppPool(t), db.WithLogger(logger))
	hasher := password.NewHasher(2)
	recorder := audit.NewRecorder()
	users := identity.NewService(runner, outbox.NewEnqueuer(c), c, 24*time.Hour, 7*24*time.Hour,
		identity.WithAuthentication(hasher, recorder, []byte("0123456789abcdef0123456789abcdef"), logger))
	companies := tenant.NewService(runner, users, settings.NewTemplateSeeder(c), hasher, recorder, logger)
	configuration := settings.NewService(runner, recorder, project.Usage{}, c, logger)
	parties := party.NewService(runner, recorder, party.NoLedgers{}, project.Usage{}, c, logger)
	root := app.NewRootHandler(app.RootDeps{API: app.BuildAPIRouter(users, companies, configuration, parties, nil, nil, c, logger, nil, nil),
		Liveness: app.LivenessHandler(), Readiness: app.ReadinessPlaceholder(), SPA: app.SPAUnavailableHandler()},
		app.NewCommonMiddleware(logger, false, nil))
	return func() configurationClient {
		s := apitest.NewServer(t, root)
		contract.Default(t).Wrap(t, s.Client)
		return configurationClient{t: t, s: s}
	}, runner
}

// T-003-B901 (003/SC-001, FR-001 to FR-009, INV-6, R-9, DD-9): the party agenda is operated only through the API.
// A company registered with the generic template, an invited operator who loads a customer with one request (name,
// phone, role) and finds it at once, a duplicate that warns but does not block, a supplier loaded and edited by the
// operator, employees and partners that only the administrator sees, roles, the permissions of P-1 and archive and
// restore. Every request and response is validated against the contracts.
func TestPartyAgendaThroughTheAPI(t *testing.T) {
	newClient, runner := newAgendaAPI(t, slog.New(slog.NewTextHandler(io.Discard, nil)))
	admin, operator := newClient(), newClient()

	// Registration with the generic template (the administrator confirms the email so that it can invite, DD-46) and
	// an operator invited through the flow of 001.
	email := uuid.NewString() + "@example.com"
	signup := decodeInto[map[string]any](t, admin.do("POST", "/api/v1/auth/signup",
		`{"name":"Ana","email":"`+email+`","password":"valid-password","company_name":"Herrería Sur","base_currency":"ARS","industry_template_code":"generic"}`, 201))
	tenantID := uuid.MustParse(signup["tenant"].(map[string]any)["id"].(string))
	admin.do("POST", "/api/v1/auth/email-verification/confirm",
		`{"token":"`+outboxToken(t, runner, tenantID, email, "email_verification")+`"}`, 204)
	operatorEmail := uuid.NewString() + "@example.com"
	admin.do("POST", "/api/v1/users/invitations", `{"email":"`+operatorEmail+`","role":"operator"}`, 201)
	operator.do("POST", "/api/v1/auth/invitations/accept",
		`{"token":"`+invitationHTTPToken(t, runner, tenantID, operatorEmail)+`","name":"Beto","password":"valid-password"}`, 201)

	// SC-001: one request with only the name, the phone and the role.
	juan := decodeInto[partyBody](t, operator.do("POST", "/api/v1/parties",
		`{"name":"Juan Pérez","phones":[{"number":"11 4567-8901"}],"roles":["customer"]}`, 201))
	if len(juan.Phones) != 1 || juan.Phones[0].Number != "11 4567-8901" || juan.Phones[0].WhatsAppNumber == nil || *juan.Phones[0].WhatsAppNumber != "5491145678901" {
		t.Fatalf("phones of the new customer: %+v", juan.Phones)
	}

	// Incremental search: without accents, with accents and by the tail of the phone.
	for _, q := range []string{"perez", "P%C3%89REZ", "8901"} {
		got := agendaSummaries(t, operator.do("GET", "/api/v1/parties?q="+q, "", 200))
		if len(got) != 1 || got[0].ID != juan.ID {
			t.Fatalf("search %q: %+v", q, got)
		}
	}

	// Possible duplicates: the phone as it is dialed with the prefix finds the customer by its phone alone.
	dup := decodeInto[duplicatesBody](t, operator.do("POST", "/api/v1/parties/possible-duplicates", `{"phones":["011 15 4567-8901"]}`, 200))
	if len(dup.Matches) != 1 || dup.Matches[0].Party.ID != juan.ID || !reflect.DeepEqual(dup.Matches[0].MatchedOn, []string{"phone"}) || dup.HiddenMatchCount != 0 {
		t.Fatalf("possible duplicates: %+v", dup)
	}

	// The warning does not block the load: the same phone written another way is created.
	jperez := decodeInto[partyBody](t, operator.do("POST", "/api/v1/parties",
		`{"name":"J. Perez","phones":[{"number":"011 15 4567-8901"}],"roles":["customer"]}`, 201))

	// P-1: the operator loads a supplier and edits its phone.
	vidrieria := decodeInto[partyBody](t, operator.do("POST", "/api/v1/parties",
		`{"name":"Vidriería Norte","phones":[{"number":"11 4000-1111"}],"roles":["supplier"]}`, 201))
	operator.do("PATCH", "/api/v1/parties/"+vidrieria.ID, `{"phones":[{"number":"11 4000-2222"}]}`, 200)

	// The administrator loads an employee with a reference pay (2.500.000 ARS per day) and a partner who is also an employee;
	// both carry a phone because every party needs a phone or an email (003/P-2, INV-2).
	admin.do("POST", "/api/v1/parties",
		`{"name":"Carlos Gómez","phones":[{"number":"11 4222-3333"}],"roles":["employee"],"employee_reference_pay":{"amount":{"amount_cents":250000000,"currency":"ARS"},"period":"day"}}`, 201)
	admin.do("POST", "/api/v1/parties", `{"name":"Ana Ruiz","phones":[{"number":"11 4333-4444"}],"roles":["partner","employee"]}`, 201)

	// The operator sees customers and suppliers, with no employee or partner, and cannot read Carlos.
	carlos := ""
	for _, it := range agendaSummaries(t, admin.do("GET", "/api/v1/parties", "", 200)) {
		if it.Name == "Carlos Gómez" {
			carlos = it.ID
		}
	}
	if carlos == "" {
		t.Fatal("the administrator does not see Carlos")
	}
	wantOperator := []agendaView{
		{"J. Perez", []string{"customer"}, false},
		{"Juan Pérez", []string{"customer"}, false},
		{"Vidriería Norte", []string{"supplier"}, false}}
	if got := agendaViews(agendaSummaries(t, operator.do("GET", "/api/v1/parties", "", 200))); !reflect.DeepEqual(got, wantOperator) {
		t.Fatalf("operator list: %+v\nwant %+v", got, wantOperator)
	}
	if got := problemCodeOf(t, operator.do("GET", "/api/v1/parties/"+carlos, "", 404)); got != "not_found" {
		t.Fatalf("operator reads Carlos: code=%s", got)
	}

	// Roles: the operator adds customer to the supplier.
	roles := decodeInto[partyBody](t, operator.do("PUT", "/api/v1/parties/"+vidrieria.ID+"/roles/customer", `{}`, 200)).Roles
	if len(roles) != 2 || roles[0].Role != "customer" || roles[1].Role != "supplier" {
		t.Fatalf("roles of the supplier: %+v", roles)
	}

	// P-1: the operator cannot remove the supplier role nor archive a party that has it.
	for _, w := range []struct{ method, path string }{
		{"DELETE", "/api/v1/parties/" + vidrieria.ID + "/roles/supplier"},
		{"POST", "/api/v1/parties/" + vidrieria.ID + "/archive"},
	} {
		if got := problemCodeOf(t, operator.do(w.method, w.path, "", 403)); got != "forbidden" {
			t.Fatalf("operator %s %s: code=%s", w.method, w.path, got)
		}
	}

	// The administrator removes the supplier role; the last role cannot be removed (INV-1).
	admin.do("DELETE", "/api/v1/parties/"+vidrieria.ID+"/roles/supplier", "", 204)
	if got := problemCodeOf(t, admin.do("DELETE", "/api/v1/parties/"+vidrieria.ID+"/roles/customer", "", 409)); got != "invalid_state" {
		t.Fatalf("removing the last role: code=%s", got)
	}

	// Archive and restore: J. Perez is a customer, so the operator may archive it.
	operator.do("POST", "/api/v1/parties/"+jperez.ID+"/archive", "", 200)
	if got := agendaViews(agendaSummaries(t, operator.do("GET", "/api/v1/parties", "", 200))); slices.ContainsFunc(got, func(v agendaView) bool { return v.Name == "J. Perez" }) {
		t.Fatalf("the archived party is listed: %+v", got)
	}
	wantWithArchived := []agendaView{
		{"J. Perez", []string{"customer"}, true},
		{"Juan Pérez", []string{"customer"}, false},
		{"Vidriería Norte", []string{"customer"}, false}}
	if got := agendaViews(agendaSummaries(t, operator.do("GET", "/api/v1/parties?include_archived=true", "", 200))); !reflect.DeepEqual(got, wantWithArchived) {
		t.Fatalf("list with archived: %+v\nwant %+v", got, wantWithArchived)
	}
	operator.do("POST", "/api/v1/parties/"+jperez.ID+"/restore", "", 200)
	if got := agendaViews(agendaSummaries(t, operator.do("GET", "/api/v1/parties", "", 200))); !slices.ContainsFunc(got, func(v agendaView) bool { return v.Name == "J. Perez" && !v.Archived }) {
		t.Fatalf("the restored party is not listed: %+v", got)
	}
}
