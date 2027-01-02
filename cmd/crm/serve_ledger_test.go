package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
)

type ledgerLinkCoverage struct{ project.NoCommercialLinks }

func (ledgerLinkCoverage) CoveredLinkSources() []project.LinkSource {
	return []project.LinkSource{project.LinkSourceLedger}
}

// T-007-B104: serve must install the real ledger balance provider into Party before starting HTTP services.
func TestServeWiresLedgerRoleBalances(t *testing.T) {
	runServe := serveFunction(t)
	found := false
	ast.Inspect(runServe.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || selector.Sel.Name != "SetRoleBalances" || len(call.Args) != 1 {
			return true
		}
		receiver, receiverOK := selector.X.(*ast.Ident)
		argument, argumentOK := call.Args[0].(*ast.Ident)
		found = receiverOK && argumentOK && receiver.Name == "parties" && argument.Name == "ledgerService"
		return !found
	})
	if !found {
		t.Fatal("runServe must call parties.SetRoleBalances(ledgerService); otherwise role removal can ignore live ledger balances")
	}
}

// T-007-B204: removing ledgerService from runServe's composition must fail this wiring test.
func TestServeWiresLedgerProjectLinks(t *testing.T) {
	runServe := serveFunction(t)
	found := false
	ast.Inspect(runServe.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		name, ok := call.Fun.(*ast.Ident)
		if !ok || name.Name != "composeProjectLinks" || len(call.Args) != 3 {
			return true
		}
		last, ok := call.Args[2].(*ast.Ident)
		found = ok && last.Name == "ledgerService"
		return !found
	})
	if !found {
		t.Fatal("runServe must pass ledgerService as the ledger project-link provider; otherwise purchase costs won't block project identity changes")
	}
}

func serveFunction(t *testing.T) *ast.FuncDecl {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "serve.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, declaration := range file.Decls {
		if function, ok := declaration.(*ast.FuncDecl); ok && function.Name.Name == "runServe" {
			return function
		}
	}
	t.Fatal("runServe was not found")
	return nil
}

// T-007-B204: serve's real project-link composition must keep ledger cost links covered.
func TestServeComposesLedgerProjectLinks(t *testing.T) {
	links := composeProjectLinks(quote.NewProjectLinks(audit.NewRecorder(), clock.Real{}), cash.NewProjectLinks(), ledgerLinkCoverage{})
	covered := map[project.LinkSource]bool{}
	for _, source := range links.CoveredLinkSources() {
		covered[source] = true
	}
	if !covered[project.LinkSourceLedger] {
		t.Fatal("serve project-link composition does not cover ledger; project identity changes could ignore purchase costs")
	}
	if !covered[project.LinkSourceQuotes] || !covered[project.LinkSourceCash] {
		t.Fatalf("serve project-link composition lost quote or cash coverage: %v", covered)
	}
}
