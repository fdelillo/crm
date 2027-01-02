package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// T-007-B104: serve must install the real ledger balance provider into Party before starting HTTP services.
func TestServeWiresLedgerRoleBalances(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "serve.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var runServe *ast.FuncDecl
	for _, declaration := range file.Decls {
		if function, ok := declaration.(*ast.FuncDecl); ok && function.Name.Name == "runServe" {
			runServe = function
			break
		}
	}
	if runServe == nil {
		t.Fatal("runServe was not found")
	}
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
