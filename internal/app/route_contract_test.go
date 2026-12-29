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
	"github.com/fdelillo/crm/internal/testsupport/contract"
	"github.com/go-chi/chi/v5"
)

// contractRouteProblems compares the declared operations with the routes the router implements.
// implemented holds "METHOD /api/v1/path" keys.
func contractRouteProblems(ops []contract.Operation, implemented map[string]bool) []string {
	var problems []string
	declared := map[string]bool{}
	for _, op := range ops {
		if op.Path == "/healthz" || op.Path == "/readyz" {
			continue
		}
		key := op.Method + " /api/v1" + op.Path
		declared[key] = true
		if !implemented[key] {
			problems = append(problems, "contract route not implemented: "+key)
		}
	}
	for key := range implemented {
		if !declared[key] {
			problems = append(problems, "implemented route outside contract: "+key)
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

// T-002-B203 (T-002-B801, T-003-B901, T-004-B605, DD-13): every declared operation has a route and every route is declared;
// no declared operation may be missing, whatever its contract.
func TestContractRouteProblems(t *testing.T) {
	ops := []contract.Operation{
		{Method: "GET", Path: "/me", ID: "getMe", Document: contract.Documents[0]},
		{Method: "GET", Path: "/stages", ID: "listStages", Document: contract.Documents[1]},
		{Method: "GET", Path: "/healthz", ID: "liveness", Document: contract.Documents[0]},
		{Method: "GET", Path: "/projects", ID: "listProjects", Document: contract.Documents[3]},
	}
	tests := []struct {
		name        string
		implemented map[string]bool
		want        []string
	}{
		{"every operation has its route", map[string]bool{"GET /api/v1/me": true, "GET /api/v1/stages": true, "GET /api/v1/projects": true}, nil},
		{"operation without route", map[string]bool{"GET /api/v1/me": true, "GET /api/v1/projects": true},
			[]string{"contract route not implemented: GET /api/v1/stages"}},
		{"an operation of 004 without route", map[string]bool{"GET /api/v1/me": true, "GET /api/v1/stages": true},
			[]string{"contract route not implemented: GET /api/v1/projects"}},
		{"implemented route outside the contract", map[string]bool{"GET /api/v1/me": true, "GET /api/v1/stages": true, "GET /api/v1/projects": true, "GET /api/v1/other": true},
			[]string{"implemented route outside contract: GET /api/v1/other"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := contractRouteProblems(ops, tt.implemented)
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
	api := app.BuildAPIRouter(nil, nil, nil, nil, nil, clock.Real{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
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
	api := app.BuildAPIRouter(nil, nil, nil, nil, nil, clock.Real{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := chi.Walk(api, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		name, ok := project.OperationName(method, route)
		switch {
		case strings.HasPrefix(route, "/api/v1/projects") && (!ok || name != declared[method+" "+route]):
			t.Errorf("%s %s is named %q, want the operationId %q", method, route, name, declared[method+" "+route])
		case !strings.HasPrefix(route, "/api/v1/projects") && ok:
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
