package idioms

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// earlyReturnDetail explains what the return early rule flags.
const earlyReturnDetail = "Flags an if with an else block that ends in return, break, continue, goto or panic when " +
	"the if block does not, unless the if is the else if of a chain: its else is the default of a dispatch, and " +
	"inverting one condition of the chain does not give a guard clause. " +
	"Also flags an if without else or init whose only statement is another such if, when the inner if's block ends in " +
	"return, break, continue, goto or panic, so that combining the conditions gives a guard clause, or when the " +
	"outer if is the last statement of a function's or a loop's body, so that a return or continue gives one. " +
	"Cheney's remedy for nesting is the guard clause; a nested if in the middle of a body that neither exits nor could exit early has none, and is not flagged."

// exits reports whether a block ends in return, break, continue, goto or a
// call to panic.
func exits(pass *analysis.Pass, body *ast.BlockStmt) bool {
	if len(body.List) == 0 {
		return false
	}
	switch last := body.List[len(body.List)-1].(type) {
	case *ast.ReturnStmt, *ast.BranchStmt:
		return true
	case *ast.ExprStmt:
		call, ok := last.X.(*ast.CallExpr)
		return ok && syntax.CallsPanic(pass, call)
	}
	return false
}

// loneIf reports whether an if statement has no init and no else.
func loneIf(statement *ast.IfStmt) bool {
	return statement.Init == nil && statement.Else == nil
}

func checkEarlyReturn(pass *analysis.Pass) {
	for _, file := range syntax.Handwritten(pass.Files) {
		syntax.Walk(file, func(node ast.Node, parents []ast.Node) {
			statement, ok := node.(*ast.IfStmt)
			if !ok {
				return
			}
			parent := parents[len(parents)-1]
			if elseBlock, ok := statement.Else.(*ast.BlockStmt); ok && exits(pass, elseBlock) && !exits(pass, statement.Body) && !isElseIf(statement, parent) {
				pass.Reportf(statement.Pos(), "the else branch exits; invert the condition and return early")
			}
			if !loneIf(statement) || len(statement.Body.List) != 1 {
				return
			}
			if inner, ok := statement.Body.List[0].(*ast.IfStmt); ok && loneIf(inner) && (exits(pass, inner.Body) || endsBody(statement, parents)) {
				pass.Reportf(inner.Pos(), "nested if; use a guard clause or combine the conditions")
			}
		})
	}
}

// isElseIf reports whether an if statement is the else if of its parent.
func isElseIf(statement *ast.IfStmt, parent ast.Node) bool {
	outer, ok := parent.(*ast.IfStmt)
	return ok && outer.Else == statement
}

// endsBody reports whether a statement is the last of a function's or a
// loop's body, where a return or continue can leave early.
func endsBody(statement ast.Stmt, parents []ast.Node) bool {
	block, ok := parents[len(parents)-1].(*ast.BlockStmt)
	if !ok || block.List[len(block.List)-1] != statement {
		return false
	}
	switch owner := parents[:len(parents)-1]; owner[len(owner)-1].(type) {
	case *ast.FuncDecl, *ast.FuncLit, *ast.ForStmt, *ast.RangeStmt:
		return true
	}
	return false
}
