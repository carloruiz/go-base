// Package txlint provides a linter that detects accidental use of outer DB
// variables inside WithTx callbacks.
package txlint

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var Analyzer = &analysis.Analyzer{
	Name:     "txlint",
	Doc:      "checks for accidental use of outer DB inside WithTx callbacks",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func run(pass *analysis.Pass) (interface{}, error) {
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	// Find all CallExpr nodes
	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
	}

	inspect.Preorder(nodeFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)

		// Check if this is a call to a method named WithTx
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "WithTx" {
			return
		}

		// Get the receiver variable
		receiverIdent, ok := sel.X.(*ast.Ident)
		if !ok {
			return
		}

		// The callback should be the last argument (typically second: ctx, fn)
		if len(call.Args) < 2 {
			return
		}

		lastArg := call.Args[len(call.Args)-1]
		funcLit, ok := lastArg.(*ast.FuncLit)
		if !ok {
			return
		}

		// Walk the function literal and check for uses of the receiver
		ast.Inspect(funcLit.Body, func(n ast.Node) bool {
			ident, ok := n.(*ast.Ident)
			if !ok {
				return true
			}

			// Check if this identifier refers to the same object as the receiver
			if ident.Name == receiverIdent.Name {
				obj := pass.TypesInfo.Uses[ident]
				receiverObj := pass.TypesInfo.Uses[receiverIdent]
				if obj != nil && receiverObj != nil && obj == receiverObj {
					pass.Reportf(ident.Pos(), "use of outer %q inside WithTx callback; use the tx parameter instead", ident.Name)
				}
			}
			return true
		})
	})

	return nil, nil
}
