package correctness

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/temporalio/lintx/internal/rule"
	"golang.org/x/tools/go/analysis"
)

func controlSpecs() []spec {
	return []spec{
		deferInLoopSpec(),
		newSpec("atomic-functions", rule.Risk, "concurrency", "use atomic types instead of sync/atomic functions on raw fields",
			"Flags every call to a package-level function of sync/atomic, such as atomic.AddInt64. "+
				"Values that are accessed atomically should be atomic.Int64 and its relatives, which cannot "+
				"also be read or written directly.").
			checking(checkAtomicFunctions),
		newSpec("empty-select", rule.Bug, "concurrency", "no select {} or busy loops with an empty default in production code",
			"In files that are not tests, flags a select statement with no cases, and, as staticcheck's SA5004 "+
				"does, a select statement with an empty default case that is the whole body of a for loop. A "+
				"non-blocking select followed by other statements in the loop, such as a priority check before a "+
				"blocking select, does not spin and is not flagged.").
			checking(checkEmptySelect),
		newSpec("spin-loop", rule.Bug, "concurrency", "no for loop that spins without blocking",
			"Flags a for statement (not a range statement) whose body contains only continue statements and "+
				"calls to runtime.Gosched, and whose body either calls runtime.Gosched or is empty with a "+
				"condition that does no work: no condition, or one that calls nothing but built-ins, conversions "+
				"and sync/atomic loads. As in staticcheck's SA5002, an empty loop whose condition calls another "+
				"function, such as for drain() {}, does work on every iteration and is not flagged, and neither "+
				"is a condition that receives from a channel.").
			checking(checkSpinLoop),
	}
}

// deferInLoopSpec describes defer-in-loop.
func deferInLoopSpec() spec {
	return newSpec("defer-in-loop", rule.Bug, "idioms", "no defer inside a loop body",
		"Flags a defer statement whose innermost enclosing for or range loop is in the same function. "+
			"A defer inside a function literal that is itself inside a loop is not flagged, and neither is a "+
			"defer that releases what an iteration variable of the loop selects from outside it: the deferred "+
			"call mentions a variable the loop's own clause declares (a range key or value, or a variable "+
			"of the for statement's init), and every other variable it mentions, apart from those declared "+
			"in the defer itself, is declared outside the loop, as in for i := range managers { "+
			"managers[i].Start(); defer managers[i].Stop() }, where each element lives until the function "+
			"returns by design. A defer of something the iteration creates, such as f, _ := os.Open(name); "+
			"defer f.Close(), or of nothing the iteration selects, such as mu.Lock(); defer mu.Unlock(), "+
			"is still flagged.").
		mirroring(rule.Check(rule.Revive, "defer"), rule.Check("gocritic", "deferInLoop")).
		checking(checkDeferInLoop)
}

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
	visit(pass, func(node ast.Node, stack []ast.Node) {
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

func checkAtomicFunctions(pass *analysis.Pass) {
	visit(pass, func(node ast.Node, _ []ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return
		}
		fn := calledFunc(pass, call)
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
	body, ok := parentOf(stack).(*ast.BlockStmt)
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
	visit(pass, func(node ast.Node, _ []ast.Node) {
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
		yield = ok && funcPath(calledFunc(pass, call)) == "runtime.Gosched"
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
	fn := calledFunc(pass, call)
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == "sync/atomic" && strings.HasPrefix(fn.Name(), "Load")
}
