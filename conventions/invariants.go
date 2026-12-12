package conventions

import (
	"github.com/temporalio/lintx/internal/rule"
	"go/ast"
	"go/build/constraint"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

func invariantRules() []goRule {
	return []goRule{
		{
			info: rule.Info{ID: "recoverable-error-returned", Source: conventionSource, Class: rule.Bug, Family: "errors", Summary: "a recoverable operational error is returned, never Fatal, DPanic or panic"},
			doc: "Flags a call whose name starts with Fatal, DPanic, Dpanic or Panic (any case), or the builtin panic, " +
				"in a branch of an if statement that runs when a recoverable error happened: its condition tests for context.Canceled, " +
				"context.DeadlineExceeded, a context's Err method, syscall.ENOSPC, os.ErrDeadlineExceeded or net.Error, or for a variable " +
				"the if's init assigns from one of them, as err := ctx.Err() does. The test's polarity decides the branch: a comparison with " +
				"nil holds the error when it is !=, a comparison with another value when it is ==, and any other test, such as errors.Is, " +
				"errors.As or the ok of a net.Error assertion, when it is true; ! inverts it, and a test on either side of && or || counts. " +
				"The body is checked when the condition holds such an error and the else branch when its negation does, so a guard such as " +
				"ctx.Err() == nil, which skips the branch on cancellation, does not make a crash in its body one for the context's error.",
			check: checkRecoverable,
		},
		{
			info: rule.Info{ID: "no-panic-with-logger", Source: conventionSource, Class: rule.Risk, Family: "errors", Summary: "no panic() in production code where a logger is available"},
			doc: "Flags the builtin panic, outside test files, files built only with the test_dep tag (the " +
				"convention's mark for test utilities, excluded from production builds) and test-support packages " +
				"(those whose non-test files import testing, gomock or testify), in a function with a parameter, or a receiver field, " +
				"whose named type ends in Logger and has a Fatal or DPanic method, the logger calls to use instead " +
				"of panic. A logger with neither, such as a Temporal " +
				"workflow's go.temporal.io/sdk/log.Logger (Debug, Info, Warn, Error), offers no replacement, so the " +
				"panic stays the way to stop and nothing is flagged. Re-panicking with the value " +
				"recover() returned propagates another panic rather than raising one, and is not flagged.",
			check: checkPanicWithLogger,
		},
	}
}

// isRecoverableMarker reports whether ident names an operational error.
func isRecoverableMarker(pass *analysis.Pass, ident *ast.Ident) bool {
	object := pass.TypesInfo.Uses[ident]
	if object == nil || object.Pkg() == nil {
		return false
	}
	switch qualified(object.Pkg().Path(), object.Name()) {
	case "context.Canceled", "context.DeadlineExceeded", "context.Err",
		"syscall.ENOSPC", "os.ErrDeadlineExceeded", "net.Error":
		return true
	}
	return false
}

func isCrash(call *ast.CallExpr) bool {
	name := strings.ToLower(syntax.CalleeName(call))
	for _, prefix := range []string{"fatal", "dpanic", builtinPanic} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func checkRecoverable(pass *analysis.Pass) {
	reported := map[token.Pos]bool{}
	report := func(branch ast.Node) {
		ast.Inspect(branch, func(inner ast.Node) bool {
			if call, ok := inner.(*ast.CallExpr); ok && isCrash(call) && !reported[call.Pos()] {
				reported[call.Pos()] = true
				pass.Reportf(call.Pos(), "recoverable operational error must be returned, not crash the process")
			}
			return true
		})
	}
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			stmt, ok := n.(*ast.IfStmt)
			if !ok {
				return true
			}
			marked := recoverableMarks(pass, stmt.Init)
			if holdsRecoverable(pass, stmt.Cond, true, marked) {
				report(stmt.Body)
			}
			if stmt.Else != nil && holdsRecoverable(pass, stmt.Cond, false, marked) {
				report(stmt.Else)
			}
			return true
		})
	}
}

// recoverableMarks returns a test for whether an expression mentions a
// recoverable error: one of isRecoverableMarker's names, or a variable an
// if's init assigns from an expression that mentions one, as err does in
// if err := ctx.Err(); err != nil.
func recoverableMarks(pass *analysis.Pass, init ast.Stmt) func(ast.Node) bool {
	marker := func(ident *ast.Ident) bool { return isRecoverableMarker(pass, ident) }
	assigned := map[types.Object]bool{}
	if assign, ok := init.(*ast.AssignStmt); ok && slices.ContainsFunc(assign.Rhs, func(value ast.Expr) bool { return mentions(value, marker) }) {
		for _, target := range assign.Lhs {
			if ident, ok := target.(*ast.Ident); ok && ident.Name != "_" {
				assigned[pass.TypesInfo.ObjectOf(ident)] = true
			}
		}
	}
	return func(node ast.Node) bool {
		return mentions(node, func(ident *ast.Ident) bool { return marker(ident) || assigned[pass.TypesInfo.Uses[ident]] })
	}
}

// holdsRecoverable reports whether cond, when it evaluates to truth, may do
// so because a recoverable error happened. A comparison with nil holds the
// error when it is !=, a comparison with another value, such as
// err == context.Canceled, when it is ==, and any other test that mentions
// the error, such as errors.Is or an ok from a net.Error assertion, when it
// is true. ! inverts the truth wanted; && and || hold it when either
// operand does.
func holdsRecoverable(pass *analysis.Pass, cond ast.Expr, truth bool, marked func(ast.Node) bool) bool {
	switch expr := ast.Unparen(cond).(type) {
	case *ast.UnaryExpr:
		if expr.Op == token.NOT {
			return holdsRecoverable(pass, expr.X, !truth, marked)
		}
	case *ast.BinaryExpr:
		if expr.Op == token.LAND || expr.Op == token.LOR {
			return holdsRecoverable(pass, expr.X, truth, marked) || holdsRecoverable(pass, expr.Y, truth, marked)
		}
		if expr.Op == token.EQL || expr.Op == token.NEQ {
			withNil := isNilIdent(pass, expr.X) || isNilIdent(pass, expr.Y)
			return marked(expr) && (expr.Op == token.NEQ) == withNil == truth
		}
	}
	return marked(cond) && truth
}

// testBuildTag is the build tag the convention gives test utility files and
// test-only types "to exclude them from production builds".
const testBuildTag = "test_dep"

// requiresTag reports whether the file's //go:build constraint is false
// without tag, both when every other tag is set and when none is: the file
// is built only with tag.
func requiresTag(file *ast.File, tag string) bool {
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if expr, err := constraint.Parse(comment.Text); err == nil {
				return !expr.Eval(func(other string) bool { return other != tag }) &&
					!expr.Eval(func(string) bool { return false })
			}
		}
	}
	return false
}

// crashMethods are the logger methods the convention's invariant table uses in
// place of panic: Fatal for data corruption, DPanic for a bug that must not
// crash production.
func crashMethods() []string { return []string{"Fatal", "DPanic"} }

// isLogger reports whether t is a logger that can stand in for panic: its
// named type ends in Logger and has a Fatal or DPanic method. A logger with
// neither leaves panic as the convention's only way to stop on a broken
// invariant.
func isLogger(t types.Type) bool {
	named := syntax.NamedOf(t)
	if named == nil || !strings.HasSuffix(named.Obj().Name(), "Logger") {
		return false
	}
	return slices.ContainsFunc(crashMethods(), func(name string) bool {
		method, _, _ := types.LookupFieldOrMethod(named, true, nil, name)
		_, isMethod := method.(*types.Func)
		return isMethod
	})
}

func hasLogger(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	for _, param := range fn.Type.Params.List {
		if isLogger(pass.TypesInfo.TypeOf(param.Type)) {
			return true
		}
	}
	structType := structOf(receiverType(pass, fn))
	if structType == nil {
		return false
	}
	for field := range structType.Fields() {
		if isLogger(field.Type()) {
			return true
		}
	}
	return false
}

func checkPanicWithLogger(pass *analysis.Pass) {
	if isTestSupport(pass) {
		return
	}
	production := slices.DeleteFunc(syntax.Production(pass.Fset, pass.Files), func(file *ast.File) bool {
		return requiresTag(file, testBuildTag)
	})
	for _, fn := range syntax.FuncDecls(production) {
		if !hasLogger(pass, fn) {
			continue
		}
		recovered := recoveredValues(pass, fn.Body)
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || !isBuiltin(pass, call, builtinPanic) {
				return true
			}
			if len(call.Args) == 1 && (isRecoverCall(pass, call.Args[0]) || namesOneOf(pass, call.Args[0], recovered)) {
				return true
			}
			pass.Reportf(call.Pos(), "use the logger instead of panic")
			return true
		})
	}
}

// isBuiltin reports whether call calls the named builtin function.
func isBuiltin(pass *analysis.Pass, call *ast.CallExpr, name string) bool {
	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	builtin, ok := pass.TypesInfo.Uses[ident].(*types.Builtin)
	return ok && builtin.Name() == name
}

// isRecoverCall reports whether expr is a call of the builtin recover.
func isRecoverCall(pass *analysis.Pass, expr ast.Expr) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	return ok && isBuiltin(pass, call, "recover")
}

// namesOneOf reports whether expr is an identifier referring to one of
// objects.
func namesOneOf(pass *analysis.Pass, expr ast.Expr, objects map[types.Object]bool) bool {
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	return ok && objects[pass.TypesInfo.Uses[ident]]
}

// recoveredValues returns the variables body assigns the result of
// recover() to.
func recoveredValues(pass *analysis.Pass, body *ast.BlockStmt) map[types.Object]bool {
	recovered := map[types.Object]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != len(assign.Rhs) {
			return true
		}
		for i, rhs := range assign.Rhs {
			ident, ok := assign.Lhs[i].(*ast.Ident)
			if object := pass.TypesInfo.ObjectOf(ident); ok && object != nil && isRecoverCall(pass, rhs) {
				recovered[object] = true
			}
		}
		return true
	})
	return recovered
}
