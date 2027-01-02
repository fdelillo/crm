package app_test

import (
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/testsupport/contract"
	"github.com/go-chi/chi/v5"
)

// pendingOperations are the operations of the 005 contract whose phase has not been delivered: the router does not register them
// yet, and each one leaves this list in the change that delivers it (with its phase of 005/tasks.md).
// T-005-B103 (005/DD-12): the approval and its void are registered with their guard; the rest arrive with their phases.
// T-005-B204: the replacement of a draft (phase 2) is registered. T-005-B302: so are the copy, the discard and the cancellation (phase 3).
// T-005-B404: so is the preview (phase 4). T-005-B502, T-005-B506: so are the emission, its PDF, its link and its channels (phase 5), and
// with them the whole contract of 005.
var pendingOperations = map[string]string{
	"POST /api/v1/parties/{partyId}/ledgers/{role}/statement-query": "5",
	"GET /api/v1/customer-receipts/{receiptId}/document":            "5",
	"GET /api/v1/purchases/{purchaseId}/payments":                   "2",
	"POST /api/v1/cash-purchases":                                   "2",
	"POST /api/v1/supplier-payments":                                "2",
	"POST /api/v1/supplier-payments/suggestion-query":               "2",
	"POST /api/v1/supplier-credit-applications":                     "2",
	"POST /api/v1/supplier-credit-applications/suggestion-query":    "2",
	"POST /api/v1/employee-charges":                                 "3",
	"POST /api/v1/employee-payments":                                "3",
	"POST /api/v1/employee-direct-payments":                         "3",
	"POST /api/v1/partner-contributions":                            "3",
	"POST /api/v1/partner-withdrawals":                              "3",
	"GET /api/v1/ledger-operations/{operationId}/applications":      "2",
}

// contractRouteProblems compares the declared operations with the routes the router implements.
// implemented holds "METHOD /api/v1/path" keys; pending holds the declared operations that are expected to be missing.
func contractRouteProblems(ops []contract.Operation, implemented map[string]bool, pending map[string]string) []string {
	var problems []string
	declared := map[string]bool{}
	for _, op := range ops {
		if op.Path == "/healthz" || op.Path == "/readyz" {
			continue
		}
		key := op.Method + " /api/v1" + op.Path
		declared[key] = true
		_, isPending := pending[key]
		switch {
		case isPending && implemented[key]:
			problems = append(problems, "pending operation is already implemented, remove it from pendingOperations: "+key)
		case !implemented[key] && !isPending:
			problems = append(problems, "contract route not implemented: "+key)
		}
	}
	for key := range implemented {
		if !declared[key] {
			problems = append(problems, "implemented route outside contract: "+key)
		}
	}
	for key := range pending {
		if !declared[key] {
			problems = append(problems, "pending operation outside contract: "+key)
		}
	}
	slices.Sort(problems)
	return problems
}

// T-002-B203 (DD-13), T-002-B801: the contract of 002 declares 20 operations, all of them implemented.
func TestSecondContractDeclaresItsOperations(t *testing.T) {
	declared := 0
	for _, op := range contract.Default(t).Operations() {
		if op.Document == contract.Documents[1] {
			declared++
		}
	}
	if declared != 20 {
		t.Errorf("the 002 contract declares %d operations, want 20", declared)
	}
}

// T-002-B203 (T-002-B801, T-003-B901, T-004-B605, T-005-B103, DD-13): every declared operation has a route and every route is
// declared; no declared operation may be missing unless it is pending in pendingOperations, which only holds operations of the
// contract.
func TestContractRouteProblems(t *testing.T) {
	ops := []contract.Operation{
		{Method: "GET", Path: "/me", ID: "getMe", Document: contract.Documents[0]},
		{Method: "GET", Path: "/stages", ID: "listStages", Document: contract.Documents[1]},
		{Method: "GET", Path: "/healthz", ID: "liveness", Document: contract.Documents[0]},
		{Method: "GET", Path: "/projects", ID: "listProjects", Document: contract.Documents[3]},
	}
	pending := map[string]string{"GET /api/v1/later": "9"}
	ops = append(ops, contract.Operation{Method: "GET", Path: "/later", ID: "later", Document: contract.Documents[4]})
	tests := []struct {
		name        string
		implemented map[string]bool
		want        []string
	}{
		{"every operation has its route", map[string]bool{"GET /api/v1/me": true, "GET /api/v1/stages": true, "GET /api/v1/projects": true}, nil},
		{"a pending operation that is registered must leave the list", map[string]bool{"GET /api/v1/me": true, "GET /api/v1/stages": true, "GET /api/v1/projects": true, "GET /api/v1/later": true},
			[]string{"pending operation is already implemented, remove it from pendingOperations: GET /api/v1/later"}},
		{"operation without route", map[string]bool{"GET /api/v1/me": true, "GET /api/v1/projects": true},
			[]string{"contract route not implemented: GET /api/v1/stages"}},
		{"an operation of 004 without route", map[string]bool{"GET /api/v1/me": true, "GET /api/v1/stages": true},
			[]string{"contract route not implemented: GET /api/v1/projects"}},
		{"implemented route outside the contract", map[string]bool{"GET /api/v1/me": true, "GET /api/v1/stages": true, "GET /api/v1/projects": true, "GET /api/v1/other": true},
			[]string{"implemented route outside contract: GET /api/v1/other"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := contractRouteProblems(ops, tt.implemented, pending)
			if len(got) != len(tt.want) {
				t.Fatalf("problems=%q, want %d containing %q", got, len(tt.want), tt.want)
			}
			for i, want := range tt.want {
				if !strings.Contains(got[i], want) {
					t.Errorf("problem %d=%q, want it to contain %q", i, got[i], want)
				}
			}
		})
	}
}

// T-004-B104, T-004-B601, T-004-B605 (004/DD-1, DD-13): the contract of 004 declares 28 operations, 15 operational and 13
// financial; contractRouteProblems (TestIsolationRouteCoverage) requires a route for each, the financial ones with their
// unavailable provider. With the core closed there is no list of pending operations any more.
func TestFourthContractDeclaresItsOperations(t *testing.T) {
	declared := 0
	for _, op := range contract.Default(t).Operations() {
		if op.Document == contract.Documents[3] {
			declared++
		}
	}
	if declared != 28 {
		t.Errorf("the 004 contract declares %d operations, want 28", declared)
	}
}

// T-006-B103: the 21 routes of 006 are registered in the HTTP router.
func TestSixthContractRoutesAreRegistered(t *testing.T) {
	declared := map[string]bool{}
	for _, op := range contract.Default(t).Operations() {
		if op.Document == contract.Documents[4] {
			declared[op.Method+" /api/v1"+op.Path] = true
		}
	}
	api := app.BuildAPIRouter(nil, nil, nil, nil, nil, nil, clock.Real{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil)
	seen := map[string]bool{}
	if err := chi.Walk(api, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		key := method + " " + route
		if strings.HasPrefix(route, "/api/v1/money-account") || strings.HasPrefix(route, "/api/v1/cash-") || strings.HasPrefix(route, "/api/v1/operations/") {
			seen[key] = true
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(declared) != 21 {
		t.Fatalf("contract declares %d operations, want 21", len(declared))
	}
	for key := range declared {
		if !seen[key] {
			t.Errorf("006 contract route is not registered: %s", key)
		}
	}
	for key := range seen {
		if !declared[key] {
			t.Errorf("006 route is outside contract: %s", key)
		}
	}
}

// T-004-B602 (004/plan §12.1, DD-13): every route of projects carries, as the label of its counters, the operationId the contract
// gives to its method and path; a route of another module has none.
func TestProjectRoutesAreNamedAfterTheirOperation(t *testing.T) {
	declared := map[string]string{}
	for _, op := range contract.Default(t).Operations() {
		declared[op.Method+" /api/v1"+op.Path] = op.ID
	}
	named := 0
	api := app.BuildAPIRouter(nil, nil, nil, nil, nil, nil, clock.Real{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil)
	if err := chi.Walk(api, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		name, ok := project.OperationName(method, route)
		ownRoute := strings.HasPrefix(route, "/api/v1/projects") && !strings.HasSuffix(route, "/quotes") // the quotes of a project are 005's
		switch {
		case ownRoute && (!ok || name != declared[method+" "+route]):
			t.Errorf("%s %s is named %q, want the operationId %q", method, route, name, declared[method+" "+route])
		case !ownRoute && ok:
			t.Errorf("%s %s of another module is named %q", method, route, name)
		case ok:
			named++
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if named != 28 {
		t.Errorf("%d routes of projects are named, want 28", named)
	}
}

// T-005-B602 (005/plan §12.1, INV-16): every route of quotes carries, as the label of its counters, the operationId the contract of 005 gives
// to its method and path, the public download included; a route of another module has none.
func TestQuoteRoutesAreNamedAfterTheirOperation(t *testing.T) {
	declared := map[string]string{}
	for _, op := range contract.Default(t).Operations() {
		if op.Document == contract.Documents[5] {
			declared[op.Method+" /api/v1"+op.Path] = op.ID
		}
	}
	api := app.BuildAPIRouter(nil, nil, nil, nil, nil, nil, clock.Real{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil)
	if err := chi.Walk(api, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		name, _ := quote.OperationName(method, route)
		if want := declared[method+" "+route]; name != want {
			t.Errorf("%s %s is named %q, want %q", method, route, name, want)
		}
		delete(declared, method+" "+route)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(declared) != 0 {
		t.Errorf("operations with no route: %v", declared)
	}
}

// T-005-B103 (005/DD-12): the contract of 005 declares 15 operations; the router registers the five of phase 1 (list, creation,
// sheet, approval and its void), the replacement of a draft of phase 2 (T-005-B204) and the copy, the discard and the cancellation of
// phase 3 (T-005-B302), the preview of phase 4 (T-005-B403) and the five of phase 5 (T-005-B501, T-005-B505). None is pending.
func TestFifthContractOperationsAreRegisteredOrPending(t *testing.T) {
	declared := 0
	pending := 0
	for _, op := range contract.Default(t).Operations() {
		if op.Document == contract.Documents[5] {
			declared++
			if _, ok := pendingOperations[op.Method+" /api/v1"+op.Path]; ok {
				pending++
			}
		}
	}
	if declared != 15 || pending != 0 {
		t.Errorf("005 declares %d operations with %d pending, want 15 with none", declared, pending)
	}
}
