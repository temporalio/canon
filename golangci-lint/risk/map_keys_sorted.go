package risk

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/canon/internal/syntax"
)

func checkMapKeysSorted(pass *analysis.Pass) {
	keys := syntax.Qualified{Package: "maps", Name: "Keys"}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		sorted := make(map[*ast.Ident]bool)
		for node := range ast.Preorder(file) {
			switch node := node.(type) {
			case *ast.CallExpr:
				// Preorder visits the sort before the argument's identifier.
				if name := sortedSequenceCallee(pass, node); name != nil {
					sorted[name] = true
				}
			case *ast.Ident:
				if keys.PackageLevel(pass.TypesInfo.Uses[node]) && !sorted[node] {
					pass.Reportf(node.Pos(), "maps.Keys iterates in unspecified order; pass it directly to slices.Sorted, slices.SortedFunc or slices.SortedStableFunc")
				}
			}
		}
	}
}

func sortedSequenceCallee(pass *analysis.Pass, call *ast.CallExpr) *ast.Ident {
	if len(call.Args) == 0 {
		return nil
	}
	sequence, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if !ok {
		return nil
	}
	sort := typeutil.StaticCallee(pass.TypesInfo, call)
	if sort == nil || sort.Pkg() == nil || sort.Pkg().Path() != "slices" {
		return nil
	}
	switch sort.Name() {
	case "Sorted", "SortedFunc", "SortedStableFunc":
		return mapKeysCalleeIdent(sequence.Fun)
	}
	return nil
}

func mapKeysCalleeIdent(fun ast.Expr) *ast.Ident {
	switch fun := ast.Unparen(fun).(type) {
	case *ast.Ident:
		return fun
	case *ast.SelectorExpr:
		return fun.Sel
	case *ast.IndexExpr:
		return mapKeysCalleeIdent(fun.X)
	case *ast.IndexListExpr:
		return mapKeysCalleeIdent(fun.X)
	}
	return nil
}
