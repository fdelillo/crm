//go:build integration

package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/party"
)

// sweepKind is a kind of party of the sweep: the roles it has and the reference pay of its employee role, if any.
type sweepKind struct {
	name  string
	tag   string // the name of its parties: it must not contain a role, an operator must find nothing of them in a body
	roles []party.Role
	pay   bool
}

// The six kinds of plan 8.4. Their order is the order of every row of expected statuses below.
var sweepKinds = []sweepKind{
	{tag: "Barrido Alfa", name: "employee", roles: []party.Role{party.RoleEmployee}},
	{tag: "Barrido Bravo", name: "partner", roles: []party.Role{party.RolePartner}},
	{tag: "Barrido Charlie", name: "supplier", roles: []party.Role{party.RoleSupplier}},
	{tag: "Barrido Delta", name: "customer and employee", roles: []party.Role{party.RoleCustomer, party.RoleEmployee}, pay: true},
	{tag: "Barrido Eco", name: "customer and supplier", roles: []party.Role{party.RoleCustomer, party.RoleSupplier}},
	{tag: "Barrido Foxtrot", name: "customer", roles: []party.Role{party.RoleCustomer}},
}

// sweepWorld is a company of the scenario with its parties and the requests of the sweep.
type sweepWorld struct {
	t     *testing.T
	a     *partiesAPI
	who   string
	phone int
	// leaked collects what an operator must never receive: roles it cannot see and the reference pay.
	checkBody func(what string, rec *httptest.ResponseRecorder)
}

func newSweepWorld(t *testing.T, who string) *sweepWorld {
	w := &sweepWorld{t: t, a: newPartiesAPI(t), who: who}
	w.checkBody = func(what string, rec *httptest.ResponseRecorder) {
		t.Helper()
		if who != "operator" {
			return
		}
		body := strings.ToLower(rec.Body.String())
		for _, forbidden := range []string{"employee", "partner", "reference_pay", "250000000"} {
			if strings.Contains(body, forbidden) {
				t.Fatalf("%s: an operator received %q: %s", what, forbidden, rec.Body.String())
			}
		}
	}
	return w
}

// newParty creates a party of the kind, as the administrator through the service, with a phone of its own.
func (w *sweepWorld) newParty(k sweepKind) party.Party {
	w.t.Helper()
	w.phone++
	in := party.NewParty{Name: k.tag, Phones: []party.PhoneInput{{Number: fmt.Sprintf("11 4567-%04d", w.phone)}}, Roles: k.roles}
	if k.pay {
		in.EmployeeReferencePay = &party.ReferencePay{Amount: party.Money{AmountCents: 250000000, Currency: "ARS"}, Period: party.PeriodDay}
	}
	got, err := w.a.f.Parties.Create(context.Background(), w.a.f.A.Users["admin"].Principal, in, party.RequestMeta{})
	if err != nil {
		w.t.Fatalf("create %s: %v", k.name, err)
	}
	return got
}

// call sends the request as the user of the world and checks the status, the code of a problem and what an operator may not see.
func (w *sweepWorld) call(what, method, path, body string, want int) *httptest.ResponseRecorder {
	w.t.Helper()
	var rec *httptest.ResponseRecorder
	if body == "" {
		rec = w.a.do(w.who, method, path, "", "", want)
	} else {
		rec = w.a.json(w.who, method, path, body, want)
	}
	if code := map[int]string{403: "forbidden", 404: "not_found", 409: "invalid_state"}[want]; code != "" && problemCode(w.t, rec) != code {
		w.t.Fatalf("%s: code=%s, want %s", what, problemCode(w.t, rec), code)
	}
	w.checkBody(what, rec)
	return rec
}

// archiveAsAdmin archives a party of the world through the service, whoever the user of the world is.
func (w *sweepWorld) archiveAsAdmin(p party.Party) {
	w.t.Helper()
	if _, err := w.a.f.Parties.Archive(context.Background(), w.a.f.A.Users["admin"].Principal, p.ID, party.RequestMeta{}); err != nil {
		w.t.Fatalf("archive %s: %v", p.ID, err)
	}
}

func rolesOf(p partyBody) []string {
	out := make([]string, len(p.Roles))
	for i, r := range p.Roles {
		out[i] = r.Role
	}
	return out
}

// Expected statuses, one per kind of sweepKinds, written here and not derived from the permission functions of the service:
// plan 8.4, "Resultado por rol de usuario" and "Operación". 404 is a party the user does not see, 403 a role it may not give or retire,
// 409 the only role.
var (
	operatorRead   = []int{404, 404, 200, 200, 200, 200}
	operatorGive   = []int{404, 404, 200, 200, 200, 200}
	operatorForbid = []int{403, 403, 403, 403, 403, 403}
	operatorRemove = []int{404, 404, 204, 204, 204, 409} // customer: the supplier-only party has no customer role to remove
	adminOK        = []int{200, 200, 200, 200, 200, 200}
	// Archive and restore need to retire every active role (403 if some role is not retirable, hidden ones included).
	operatorArchive = []int{404, 404, 403, 403, 403, 200}
	// Administrator removing each role: 409 when that role is the only one the kind has, 204 otherwise (also when it has not got it).
	adminRemove = map[party.Role][]int{
		party.RoleCustomer: {204, 204, 204, 204, 204, 409},
		party.RoleSupplier: {204, 204, 409, 204, 204, 204},
		party.RoleEmployee: {409, 204, 204, 204, 204, 204},
		party.RolePartner:  {204, 409, 204, 204, 204, 204},
	}
)

func (w *sweepWorld) paths(p party.Party) (self string, role func(party.Role) string) {
	self = "/api/v1/parties/" + p.ID.String()
	return self, func(r party.Role) string { return self + "/roles/" + string(r) }
}

// T-003-B603 (003/INV-6, DD-5, DD-10, plan 8.4): sweep of visibility and permissions. For each of the six kinds of party and each
// existing operation that reads or writes a party (archive and restore included), the status the plan gives for an operator and for an administrator; an operator
// never receives employee or partner in roles nor a reference pay in any JSON.
// T-003-B703: archiveParty and restoreParty join the sweep.
// Mutations: canSee true for employee; canRetire(operator, supplier) true; archive deciding only on the visible roles; the permission of PUT decided by the body.
func TestPartyVisibilityAndPermissionSweepOperations(t *testing.T) {
	for _, who := range []string{"operator", "admin"} {
		t.Run(who, func(t *testing.T) {
			w := newSweepWorld(t, who)
			read, give, patch := operatorRead, operatorGive, operatorRead
			archive := operatorArchive
			forbid := operatorForbid
			remove := map[party.Role][]int{party.RoleCustomer: operatorRemove, party.RoleSupplier: forbid, party.RoleEmployee: forbid, party.RolePartner: forbid}
			assignWant := map[party.Role][]int{party.RoleCustomer: give, party.RoleSupplier: give, party.RoleEmployee: forbid, party.RolePartner: forbid}
			if who == "admin" {
				read, patch, remove, archive = adminOK, adminOK, adminRemove, adminOK
				assignWant = map[party.Role][]int{party.RoleCustomer: adminOK, party.RoleSupplier: adminOK, party.RoleEmployee: adminOK, party.RolePartner: adminOK}
			}
			for i, k := range sweepKinds {
				t.Run(k.name, func(t *testing.T) {
					t.Run("getParty", func(t *testing.T) {
						p := w.newParty(k)
						self, _ := w.paths(p)
						w.call("getParty", "GET", self, "", read[i])
					})
					t.Run("updateParty", func(t *testing.T) {
						p := w.newParty(k)
						self, _ := w.paths(p)
						w.call("updateParty", "PATCH", self, `{"notes":"nota del barrido"}`, patch[i])
					})
					t.Run("archiveParty", func(t *testing.T) {
						p := w.newParty(k)
						self, _ := w.paths(p)
						w.call("archiveParty", "POST", self+"/archive", "", archive[i])
					})
					t.Run("restoreParty of an active party", func(t *testing.T) {
						p := w.newParty(k)
						self, _ := w.paths(p)
						w.call("restoreParty", "POST", self+"/restore", "", archive[i])
					})
					t.Run("restoreParty of an archived party", func(t *testing.T) {
						p := w.newParty(k)
						w.archiveAsAdmin(p)
						self, _ := w.paths(p)
						w.call("restoreParty", "POST", self+"/restore", "", archive[i])
					})
					for _, role := range []party.Role{party.RoleCustomer, party.RoleSupplier, party.RoleEmployee, party.RolePartner} {
						t.Run("assignPartyRole "+string(role), func(t *testing.T) {
							p := w.newParty(k)
							_, rolePath := w.paths(p)
							w.call("assignPartyRole", "PUT", rolePath(role), `{}`, assignWant[role][i])
						})
						t.Run("removePartyRole "+string(role), func(t *testing.T) {
							p := w.newParty(k)
							_, rolePath := w.paths(p)
							w.call("removePartyRole", "DELETE", rolePath(role), "", remove[role][i])
						})
					}
				})
			}
		})
	}
}

// T-003-B603 (003/INV-6, DD-5, DD-9): the list, the search and the possible duplicates, in the same sweep: each user lists exactly
// the parties it sees, with only the roles it sees; an operator finds the hidden ones neither by name nor by phone, and the possible
// duplicates only count them (the hidden match, in hidden_match_count).
func TestPartyVisibilityAndPermissionSweepListsAndDuplicates(t *testing.T) {
	visible := map[string]map[string][]string{ // user -> kind -> roles it sees
		"operator": {"supplier": {"supplier"}, "customer and employee": {"customer"}, "customer and supplier": {"customer", "supplier"}, "customer": {"customer"}},
		"admin": {"employee": {"employee"}, "partner": {"partner"}, "supplier": {"supplier"}, "customer and employee": {"customer", "employee"},
			"customer and supplier": {"customer", "supplier"}, "customer": {"customer"}},
	}
	for _, who := range []string{"operator", "admin"} {
		t.Run(who, func(t *testing.T) {
			w := newSweepWorld(t, who)
			created := map[string]party.Party{}
			for _, k := range sweepKinds {
				created[k.name] = w.newParty(k)
			}
			listed := func(query string) map[string]summaryBody {
				rec := w.call("listParties "+query, "GET", "/api/v1/parties"+query, "", 200)
				var out struct{ Items []summaryBody }
				if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
					t.Fatal(err)
				}
				byID := map[string]summaryBody{}
				for _, it := range out.Items {
					byID[it.ID] = it
				}
				return byID
			}
			rolesInOrder := func(roles []string) []string {
				order := []string{"customer", "supplier", "employee", "partner"}
				slices.SortFunc(roles, func(a, b string) int { return slices.Index(order, a) - slices.Index(order, b) })
				return roles
			}
			all := listed("")
			if len(all) != len(visible[who]) {
				t.Fatalf("lists %d parties, want %d: %+v", len(all), len(visible[who]), all)
			}
			for _, k := range sweepKinds {
				p := created[k.name]
				wantRoles, sees := visible[who][k.name]
				for _, query := range []string{"", "?q=" + strings.ReplaceAll(k.tag, " ", "%20"), "?q=" + fmt.Sprintf("4567-%04d", phoneOf(t, p))} {
					got, found := listed(query)[p.ID.String()]
					if found != sees {
						t.Fatalf("%s listed with %q: found=%v, want %v", k.name, query, found, sees)
					}
					if found && !slices.Equal(got.Roles, rolesInOrder(slices.Clone(wantRoles))) {
						t.Fatalf("%s listed with roles %v, want %v", k.name, got.Roles, wantRoles)
					}
				}
				// The same phone, as a probe of possible duplicates.
				rec := w.call("findPossibleDuplicates", "POST", "/api/v1/parties/possible-duplicates",
					fmt.Sprintf(`{"phones":["11 4567-%04d"]}`, phoneOf(t, p)), 200)
				var dup duplicatesBody
				if err := json.Unmarshal(rec.Body.Bytes(), &dup); err != nil {
					t.Fatal(err)
				}
				wantMatches, wantHidden := 1, 0
				if !sees {
					wantMatches, wantHidden = 0, 1
				}
				if len(dup.Matches) != wantMatches || dup.HiddenMatchCount != wantHidden {
					t.Fatalf("%s duplicates: %d matches and %d hidden, want %d and %d", k.name, len(dup.Matches), dup.HiddenMatchCount, wantMatches, wantHidden)
				}
				if sees && !slices.Equal(dup.Matches[0].Party.Roles, rolesInOrder(slices.Clone(wantRoles))) {
					t.Fatalf("%s duplicates with roles %v, want %v", k.name, dup.Matches[0].Party.Roles, wantRoles)
				}
			}
			// The ficha: the operator gets only its roles and no pay; the administrator the employee pay of the party that has it.
			self := "/api/v1/parties/" + created["customer and employee"].ID.String()
			got := decodeParty(t, w.call("getParty", "GET", self, "", 200))
			if who == "operator" {
				if !slices.Equal(rolesOf(got), []string{"customer"}) {
					t.Fatalf("operator sees roles %v", rolesOf(got))
				}
				return
			}
			if !slices.Equal(rolesOf(got), []string{"customer", "employee"}) ||
				!strings.Contains(string(got.Roles[1].ReferencePay), `"amount_cents":250000000`) || !strings.Contains(string(got.Roles[1].ReferencePay), `"period":"day"`) {
				t.Fatalf("administrator sees %+v", got.Roles)
			}
		})
	}
}

// phoneOf is the sequence number of the phone of a party the world created, read back from the party.
func phoneOf(t *testing.T, p party.Party) int {
	t.Helper()
	var n int
	if _, err := fmt.Sscanf(p.Phones[0].Number, "11 4567-%d", &n); err != nil {
		t.Fatalf("phone %q: %v", p.Phones[0].Number, err)
	}
	return n
}
