package app_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/testsupport/contract"
)

// pendingOperations are the operations of the 004 contract whose phase has not been delivered: the router does not register
// them, and this list says so one by one (never a placeholder that answers a success). Delivering one removes its line; a
// route registered while it is still here is a problem, so the list cannot go stale. The value is the phase of 004.
var pendingOperations = map[string]string{
	"PATCH /api/v1/projects/{projectId}":                                  "2",
	"PUT /api/v1/projects/{projectId}/stage":                              "2",
	"GET /api/v1/projects/{projectId}/stage-history":                      "2",
	"GET /api/v1/projects/{projectId}/currency-history":                   "2",
	"PUT /api/v1/projects/{projectId}/archive":                            "5",
	"DELETE /api/v1/projects/{projectId}/archive":                         "5",
	"GET /api/v1/projects/{projectId}/notes":                              "3",
	"POST /api/v1/projects/{projectId}/notes":                             "3",
	"GET /api/v1/projects/{projectId}/attachments":                        "4",
	"POST /api/v1/projects/{projectId}/attachments":                       "4",
	"DELETE /api/v1/projects/{projectId}/attachments/{attachmentId}":      "4",
	"GET /api/v1/projects/{projectId}/attachments/{attachmentId}/content": "4",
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
	for key := range pending {
		if !declared[key] {
			problems = append(problems, "pending operation outside contract: "+key)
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

// T-002-B203 (T-002-B801, T-003-B901, DD-13): every declared operation has a route and every route is declared.
func TestContractRouteProblems(t *testing.T) {
	ops := []contract.Operation{
		{Method: "GET", Path: "/me", ID: "getMe", Document: contract.Documents[0]},
		{Method: "GET", Path: "/stages", ID: "listStages", Document: contract.Documents[1]},
		{Method: "GET", Path: "/healthz", ID: "liveness", Document: contract.Documents[0]},
	}
	pending := map[string]string{"GET /api/v1/later": "9"}
	ops = append(ops, contract.Operation{Method: "GET", Path: "/later", ID: "later", Document: contract.Documents[3]})
	tests := []struct {
		name        string
		implemented map[string]bool
		want        []string
	}{
		{"every operation has its route", map[string]bool{"GET /api/v1/me": true, "GET /api/v1/stages": true}, nil},
		{"a pending operation may be missing", map[string]bool{"GET /api/v1/me": true, "GET /api/v1/stages": true}, nil},
		{"a pending operation that is registered must leave the list", map[string]bool{"GET /api/v1/me": true, "GET /api/v1/stages": true, "GET /api/v1/later": true},
			[]string{"pending operation is already implemented, remove it from pendingOperations: GET /api/v1/later"}},
		{"operation without route", map[string]bool{"GET /api/v1/me": true},
			[]string{"contract route not implemented: GET /api/v1/stages"}},
		{"implemented route outside the contract", map[string]bool{"GET /api/v1/me": true, "GET /api/v1/stages": true, "GET /api/v1/other": true},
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

// T-004-B104 (004/DD-13): the contract declares 28 operations; the router has 16 of them (3 operational and the 13 financial ones,
// those with an unavailable provider) and the other 12 are on the explicit list.
func TestFourthContractOperationsAreRegisteredOrPending(t *testing.T) {
	declared := 0
	for _, op := range contract.Default(t).Operations() {
		if op.Document == contract.Documents[3] {
			declared++
		}
	}
	if declared != 28 || len(pendingOperations) != 12 {
		t.Errorf("004 declares %d operations with %d pending, want 28 with 12", declared, len(pendingOperations))
	}
}
