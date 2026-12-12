package concurrency

import (
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

func checkAtomicFunctions(pass *analysis.Pass) {
	syntax.Visit(pass, func(node ast.Node, _ []ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return
		}
		fn := syntax.CalleeFunc(pass, call)
		if fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == "sync/atomic" && fn.Signature().Recv() == nil {
			pass.Reportf(call.Pos(), "atomic.%s on a plain value lets other code access it non-atomically; use an atomic type such as atomic.Int64", fn.Name())
		}
	})
}

func checkEmptySelect(pass *analysis.Pass) {
	visitProduction(pass, func(node ast.Node, stack []ast.Node) {
		selectStmt, ok := node.(*ast.SelectStmt)
		if !ok {
			return
		}
		if len(selectStmt.Body.List) == 0 {
			pass.Reportf(selectStmt.Pos(), "select {} blocks forever; wait on a context or channel that ends")
			return
		}
		if isWholeLoopBody(stack) && hasEmptyDefault(selectStmt) {
			pass.Reportf(selectStmt.Pos(), "select with an empty default inside a loop busy-waits; block on a channel instead")
		}
	})
}

// isWholeLoopBody reports whether the statement the stack encloses is the
// only statement of the body of a for statement. The stack must be inside a
// function.
func isWholeLoopBody(stack []ast.Node) bool {
	const loopDepth = 2
	body, ok := syntax.ParentOf(stack).(*ast.BlockStmt)
	if !ok || len(body.List) != 1 {
		return false
	}
	_, ok = stack[len(stack)-loopDepth].(*ast.ForStmt)
	return ok
}

func hasEmptyDefault(selectStmt *ast.SelectStmt) bool {
	for _, clause := range selectStmt.Body.List {
		comm, ok := clause.(*ast.CommClause)
		if ok && comm.Comm == nil && len(comm.Body) == 0 {
			return true
		}
	}
	return false
}

func checkSpinLoop(pass *analysis.Pass) {
	syntax.Visit(pass, func(node ast.Node, _ []ast.Node) {
		loop, ok := node.(*ast.ForStmt)
		if !ok {
			return
		}
		yields := false
		for _, stmt := range loop.Body.List {
			spin, yield := spinStatement(pass, stmt)
			if !spin {
				return
			}
			yields = yields || yield
		}
		if yields || loop.Cond == nil || !doesWork(pass, loop.Cond) {
			pass.Reportf(loop.Pos(), "loop spins without blocking; wait on a channel, timer or condition variable")
		}
	})
}

// spinStatement reports whether stmt is a statement a spinning loop may
// consist of, and whether it is a call to runtime.Gosched.
func spinStatement(pass *analysis.Pass, stmt ast.Stmt) (spin, yield bool) {
	switch stmt := stmt.(type) {
	case *ast.BranchStmt:
		return stmt.Label == nil && stmt.Tok == token.CONTINUE, false
	case *ast.ExprStmt:
		call, ok := stmt.X.(*ast.CallExpr)
		yield = ok && syntax.QualifiedFuncPath(syntax.CalleeFunc(pass, call)) == "runtime.Gosched"
		return yield, yield
	}
	return false, false
}

// doesWork reports whether evaluating a loop condition does work or blocks:
// it receives from a channel or calls a function other than a built-in, a
// conversion or a sync/atomic load.
func doesWork(pass *analysis.Pass, cond ast.Expr) bool {
	work := false
	ast.Inspect(cond, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.UnaryExpr:
			work = work || node.Op == token.ARROW
		case *ast.CallExpr:
			work = work || !isPureCall(pass, node)
		}
		return !work
	})
	return work
}

// isPureCall reports whether call only reads: it is a conversion, a call
// of a built-in or a sync/atomic load.
func isPureCall(pass *analysis.Pass, call *ast.CallExpr) bool {
	fun := pass.TypesInfo.Types[call.Fun]
	if fun.IsType() || fun.IsBuiltin() {
		return true
	}
	fn := syntax.CalleeFunc(pass, call)
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == "sync/atomic" && strings.HasPrefix(fn.Name(), "Load")
}
