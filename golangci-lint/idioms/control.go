package idioms

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// innermostLoop returns the innermost for or range statement enclosing the
// stack within the same function, or nil. The stack must be inside a
// function.
func innermostLoop(stack []ast.Node) ast.Node {
	for index := len(stack) - 1; ; index-- {
		switch stack[index].(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			return stack[index]
		case *ast.FuncLit, *ast.FuncDecl:
			return nil
		}
	}
}

func checkDeferInLoop(pass *analysis.Pass) {
	syntax.Visit(pass, func(node ast.Node, stack []ast.Node) {
		deferStmt, ok := node.(*ast.DeferStmt)
		if !ok {
			return
		}
		if loop := innermostLoop(stack); loop != nil && !releasesSelected(pass, loop, deferStmt) {
			pass.Reportf(node.Pos(), "defer inside a loop runs only when the function returns; move the loop body into a function")
		}
	})
}

// iterationVariables returns the variables a loop's own clause declares:
// the key and value of a range statement, or those the init statement of a
// for statement declares.
func iterationVariables(pass *analysis.Pass, loop ast.Node) []types.Object {
	var declared []ast.Expr
	switch loop := loop.(type) {
	case *ast.RangeStmt:
		declared = []ast.Expr{loop.Key, loop.Value}
	case *ast.ForStmt:
		if init, ok := loop.Init.(*ast.AssignStmt); ok {
			declared = init.Lhs
		}
	}
	var objs []types.Object
	for _, expr := range declared {
		if ident, ok := expr.(*ast.Ident); ok && pass.TypesInfo.Defs[ident] != nil {
			objs = append(objs, pass.TypesInfo.Defs[ident])
		}
	}
	return objs
}

// releasesSelected reports whether the deferred call mentions an iteration
// variable of loop and no variable declared in the loop's body other than
// within the defer itself: it releases something the iteration selects from
// outside the loop, which lives until the function returns by design.
func releasesSelected(pass *analysis.Pass, loop ast.Node, deferStmt *ast.DeferStmt) bool {
	iteration := iterationVariables(pass, loop)
	selects, created := false, false
	ast.Inspect(deferStmt.Call, func(node ast.Node) bool {
		ident, ok := node.(*ast.Ident)
		if !ok {
			return true
		}
		variable, ok := pass.TypesInfo.Uses[ident].(*types.Var)
		if !ok || variable.IsField() {
			return true
		}
		selects = selects || slices.Contains(iteration, types.Object(variable))
		inLoop := variable.Pos() >= loop.Pos() && variable.Pos() < loop.End()
		inDefer := variable.Pos() >= deferStmt.Pos() && variable.Pos() < deferStmt.End()
		created = created || inLoop && !inDefer && !slices.Contains(iteration, types.Object(variable))
		return true
	})
	return selects && !created
}
