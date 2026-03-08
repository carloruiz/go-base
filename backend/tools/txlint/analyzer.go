// Package txlint provides a linter that detects accidental use of
// d.queries inside database.WithTx callbacks.
package txlint

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var Analyzer = &analysis.Analyzer{
	Name:     "txlint",
	Doc:      "checks for accidental use of d.queries inside WithTx callbacks",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func run(pass *analysis.Pass) (interface{}, error) {
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
	}

	inspect.Preorder(nodeFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)

		if !isWithTxCall(call) {
			return
		}

		// The callback is the last argument
		lastArg := call.Args[len(call.Args)-1]
		funcLit, ok := lastArg.(*ast.FuncLit)
		if !ok {
			return
		}

		// Walk the callback body looking for selector expressions
		// accessing ".queries" on any receiver, except for the
		// allowed pattern: d.queries.WithTx(tx)
		ast.Inspect(funcLit.Body, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if sel.Sel.Name != "queries" {
				return true
			}

			// Allow d.queries.WithTx(...) — the initialization pattern
			if isWithTxReceiver(sel, funcLit.Body) {
				return true
			}

			pass.Reportf(sel.Pos(), "use of .queries inside WithTx callback; use queriesTx instead")
			return true
		})
	})

	return nil, nil
}

// isWithTxReceiver checks if the .queries selector is the receiver of a
// .WithTx() call, i.e. the pattern d.queries.WithTx(tx).
func isWithTxReceiver(sel *ast.SelectorExpr, body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}
		callExpr, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		outerSel, ok := callExpr.Fun.(*ast.SelectorExpr)
		if !ok || outerSel.Sel.Name != "WithTx" {
			return true
		}
		if outerSel.X == sel {
			found = true
		}
		return true
	})
	return found
}

// isWithTxCall checks if the call is to a function/method named WithTx.
func isWithTxCall(call *ast.CallExpr) bool {
	if len(call.Args) < 2 {
		return false
	}

	switch fn := call.Fun.(type) {
	case *ast.SelectorExpr:
		// database.WithTx(...) or obj.WithTx(...)
		return fn.Sel.Name == "WithTx"
	case *ast.Ident:
		// WithTx(...) direct call
		return fn.Name == "WithTx"
	}

	return false
}
