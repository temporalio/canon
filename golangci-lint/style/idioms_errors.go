package style

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

func checkIndentErrorFlow(pass *analysis.Pass) {
	tails := tailIfs(pass)
	enclosing := enclosingFuncs(pass)
	results := resultOwners(pass)
	syntax.InspectSource(pass, func(node ast.Node) bool {
		check, ok := node.(*ast.IfStmt)
		final, tail := tails[check]
		if !ok || check.Else == nil && !tail {
			return true
		}
		cond, ok := ast.Unparen(check.Cond).(*ast.BinaryExpr)
		if ok && cond.Op == token.EQL && syntax.ComparesErrorWithNil(pass.TypesInfo, cond) && handledError(pass.TypesInfo, cond) &&
			!endsFlow(pass.TypesInfo, check.Body) && !reportsFailure(pass.TypesInfo, check.Body) &&
			!carriesError(pass.TypesInfo, cond, final) && !outerResult(pass.TypesInfo, cond, enclosing[check], results) &&
			!rejoiningChain(pass.TypesInfo, check) && !rejoiningElse(pass.TypesInfo, check, tail) {
			pass.Reportf(check.Pos(), "handle the error first with err != nil and keep the normal path unindented")
		}
		return true
	})
}

// enclosingFuncs maps each if statement to the signature of the innermost
// function declaration or literal it is in.
func enclosingFuncs(pass *analysis.Pass) map[*ast.IfStmt]*ast.FuncType {
	enclosing := map[*ast.IfStmt]*ast.FuncType{}
	var stack []*ast.FuncType
	var nodes []ast.Node
	syntax.InspectSource(pass, func(node ast.Node) bool {
		if node == nil {
			if _, ok := funcSignature(nodes[len(nodes)-1]); ok {
				stack = stack[:len(stack)-1]
			}
			nodes = nodes[:len(nodes)-1]
			return true
		}
		nodes = append(nodes, node)
		if signature, ok := funcSignature(node); ok {
			stack = append(stack, signature)
		}
		if check, ok := node.(*ast.IfStmt); ok {
			enclosing[check] = stack[len(stack)-1]
		}
		return true
	})
	return enclosing
}

// funcSignature returns the signature of a function declaration or literal.
func funcSignature(node ast.Node) (*ast.FuncType, bool) {
	switch node := node.(type) {
	case *ast.FuncDecl:
		return node.Type, true
	case *ast.FuncLit:
		return node.Type, true
	}
	return nil, false
}

// resultOwners maps each named result to the signature that declares it.
func resultOwners(pass *analysis.Pass) map[types.Object]*ast.FuncType {
	owners := map[types.Object]*ast.FuncType{}
	syntax.InspectSource(pass, func(node ast.Node) bool {
		if signature, ok := node.(*ast.FuncType); ok && signature.Results != nil {
			for _, field := range signature.Results.List {
				for _, name := range field.Names {
					owners[pass.TypesInfo.Defs[name]] = signature
				}
			}
		}
		return true
	})
	return owners
}

// outerResult reports whether the error a comparison with nil tests is a
// named result of a function enclosing the literal the comparison is in, as
// in a deferred hook that acts once the function has succeeded:
// defer func() { if retErr == nil { ... } }(). The hook observes the outcome
// the function has already returned; it has no error to handle, nothing to
// return early from, and no normal path of its own.
func outerResult(info *types.Info, cond *ast.BinaryExpr, enclosing *ast.FuncType, owners map[types.Object]*ast.FuncType) bool {
	operand := cond.X
	if syntax.IsNilExpr(info, cond.X) {
		operand = cond.Y
	}
	ident, ok := ast.Unparen(operand).(*ast.Ident)
	if !ok {
		return false
	}
	owner, named := owners[info.Uses[ident]]
	return named && owner != enclosing
}

// rejoiningChain reports whether an if statement heads an else-if chain
// with a branch for a non-nil error that does not end in return, break,
// continue, goto, panic or a call that never returns, counting a missing
// final else as such a branch. Such a chain sorts an outcome into three or
// more peer cases that all rejoin, as in
// if err == nil { ok() } else if timedOut(err) { timeout() } else { failed() },
// which Effective Go says is idiomatically written as a switch: the error
// branches cannot become early returns, so handling the error first would
// only nest them inside an err != nil block. Code Review Comments' advice is
// about one error branch and one normal path.
func rejoiningChain(info *types.Info, check *ast.IfStmt) bool {
	next, ok := check.Else.(*ast.IfStmt)
	if !ok {
		return false
	}
	for {
		if !endsFlow(info, next.Body) {
			return true
		}
		switch tail := next.Else.(type) {
		case *ast.IfStmt:
			next = tail
		case *ast.BlockStmt:
			return !endsFlow(info, tail)
		default:
			return true
		}
	}
}

// rejoiningElse reports whether an `if err == nil { ... } else { ... }`
// that is not the last statement of a function or loop body has an else
// block that does not end the flow, as in
// if err == nil { outcome = ok } else { outcome = failed }; emit(outcome).
// Both branches rejoin at the code after the if, so the error branch cannot
// return early: handling the error first would either skip that code or
// repeat it, and swapping the branches leaves the normal path just as
// indented. Code Review Comments' fix, an error branch that returns, does
// not apply.
func rejoiningElse(info *types.Info, check *ast.IfStmt, tail bool) bool {
	block, ok := check.Else.(*ast.BlockStmt)
	return ok && !tail && !endsFlow(info, block)
}

// handledError reports whether the error a comparison with nil tests is one
// the code is handling: a variable or the result of a call. A field or
// element, such as a table test's expected error, is data the code branches
// on, not an error to handle first.
func handledError(info *types.Info, cond *ast.BinaryExpr) bool {
	operand := cond.X
	if syntax.IsNilExpr(info, cond.X) {
		operand = cond.Y
	}
	switch ast.Unparen(operand).(type) {
	case *ast.Ident, *ast.CallExpr:
		return true
	}
	return false
}

// carriesError reports whether the final return after the if uses the
// error variable the condition compares with nil inside a result, as in
// return newResult(value, err), rather than as a result of its own. The
// error is then data that both paths put into one value, not an error to
// handle first: handling it first would repeat the whole return.
func carriesError(info *types.Info, cond *ast.BinaryExpr, final *ast.ReturnStmt) bool {
	operand, ok := ast.Unparen(cond.X).(*ast.Ident)
	if syntax.IsNilExpr(info, cond.X) {
		operand, ok = ast.Unparen(cond.Y).(*ast.Ident)
	}
	if !ok || final == nil {
		return false
	}
	errorVar := info.Uses[operand]
	return slices.ContainsFunc(final.Results, func(result ast.Expr) bool {
		ident, whole := ast.Unparen(result).(*ast.Ident)
		return !(whole && info.Uses[ident] == errorVar) && syntax.Uses(info, result, errorVar)
	})
}

// tailIfs returns the if statements after which the normal path could end
// with a return or continue: the last statement of a function body (or the
// one before a final return, which is mapped to that return) and the last
// statement of a loop body. Inverting such an `if err == nil` to handle the
// error first and return or continue leaves the rest of the block unchanged.
// Elsewhere, code after the if runs either way, so the block is an optional
// step, not the normal path.
func tailIfs(pass *analysis.Pass) map[*ast.IfStmt]*ast.ReturnStmt {
	tails := map[*ast.IfStmt]*ast.ReturnStmt{}
	mark := func(block *ast.BlockStmt, function bool) {
		list := block.List
		var final *ast.ReturnStmt
		if function && len(list) > 1 {
			if ret, ok := list[len(list)-1].(*ast.ReturnStmt); ok {
				list, final = list[:len(list)-1], ret
			}
		}
		if len(list) == 0 {
			return
		}
		if check, ok := list[len(list)-1].(*ast.IfStmt); ok {
			tails[check] = final
		}
	}
	syntax.InspectSource(pass, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncDecl:
			if node.Body != nil {
				mark(node.Body, true)
			}
		case *ast.FuncLit:
			mark(node.Body, true)
		case *ast.ForStmt:
			mark(node.Body, false)
		case *ast.RangeStmt:
			mark(node.Body, false)
		}
		return true
	})
	return tails
}

// endsFlow reports whether a block ends in a terminating statement or in a
// call to a function or method that never returns.
func endsFlow(info *types.Info, block *ast.BlockStmt) bool {
	if terminating(info, block) != "" {
		return true
	}
	if len(block.List) == 0 {
		return false
	}
	statement, ok := block.List[len(block.List)-1].(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := statement.X.(*ast.CallExpr)
	return ok && syntax.NeverReturns(syntax.CalledFunc(info, call))
}

// The names the failure-handling checks recognize.
const idiomsErrorfName = "Errorf"

const testingPackage = "testing"

const rapidPackage = "pgregory.net/rapid"

// reportsFailure reports whether every statement of a non-empty block is a
// call that marks a test failed: the Error, Errorf and Fail methods of the
// testing and pgregory.net/rapid packages. Such a block is the error
// handling of a test that expects an error, not an indented normal path.
func reportsFailure(info *types.Info, block *ast.BlockStmt) bool {
	failures := []string{idiomsErrorName, idiomsErrorfName, "Fail"}
	for _, statement := range block.List {
		expression, ok := statement.(*ast.ExprStmt)
		if !ok {
			return false
		}
		call, ok := expression.X.(*ast.CallExpr)
		if !ok {
			return false
		}
		function := syntax.CalledFunc(info, call)
		if !syntax.IsFunc(function, testingPackage, failures...) && !syntax.IsFunc(function, rapidPackage, failures...) {
			return false
		}
	}
	return len(block.List) > 0
}

// indentErrorFlowHow explains what indent-error-flow flags.
const indentErrorFlowHow = "Flags `if err == nil { ... }`, an error variable or call result compared with nil using ==, whose block " +
	"does not end in return, break, continue, goto or panic, or in a call that never returns: the Fatal, Fatalf, " +
	"FailNow, Skip, Skipf and SkipNow methods of the testing and pgregory.net/rapid packages, os.Exit, " +
	"runtime.Goexit, the log package's Fatal and Panic functions and methods, and any method named Fatal, " +
	"Fatalf, Fatalln or Fatalw, resolved through type information. Only an if that has an else, or that ends a " +
	"function body (possibly before a final return) or a loop body, is flagged: there the error can be handled " +
	"first with a return or continue; elsewhere the code after the if runs either way, so the block is an " +
	"optional step, not the normal path. Nor is an if before a final return that uses the error variable inside " +
	"a result, as in return newResult(value, err): the error is data both paths put into one value, and " +
	"handling it first would repeat the whole return. Nor is a function literal's comparison of a named result of a " +
	"function enclosing it, as in a deferred hook `defer func() { if retErr == nil { ... } }()`: the hook observes " +
	"an outcome already returned and has no error to handle. Nor is the head of an else-if chain in which a branch " +
	"for a non-nil error (or a missing final else) does not end the flow, as in `if err == nil { a() } else if " +
	"timedOut(err) { b() } else { c() }`: that is a multi-way classification whose branches rejoin, idiomatically " +
	"a switch, and its error branches cannot become early returns. A chain whose error branches all end the flow " +
	"is flagged. Nor, for the same reason, is an if with an else block that does not end the flow when code follows " +
	"the if in its block, as in `if err == nil { outcome = ok } else { outcome = failed }; emit(outcome)`: both " +
	"branches rejoin, so the error branch cannot return early. A field or element compared with nil, such as a table test's expected " +
	"error, is not an error being handled and is not flagged. A block made only of calls to the testing and " +
	"rapid Error, Errorf and Fail methods is not flagged: in a test that expects an error, it is the error " +
	"handling, not an indented normal path."
