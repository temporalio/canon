package bug

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/errorsyntax"
	"github.com/temporalio/lintx/internal/syntax"
)

// isRecoverableMarker reports whether ident names an operational error.
func isRecoverableMarker(pass *analysis.Pass, ident *ast.Ident) bool {
	object := pass.TypesInfo.Uses[ident]
	if object == nil || object.Pkg() == nil {
		return false
	}
	switch syntax.JoinNames(object.Pkg().Path(), object.Name()) {
	case "context.Canceled", "context.DeadlineExceeded", "context.Err",
		"syscall.ENOSPC", "os.ErrDeadlineExceeded", "net.Error":
		return true
	}
	return false
}

func isCrash(call *ast.CallExpr) bool {
	name := strings.ToLower(syntax.CalleeName(call))
	for _, prefix := range []string{"fatal", "dpanic", errorsyntax.BuiltinPanic} {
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
	if assign, ok := init.(*ast.AssignStmt); ok && slices.ContainsFunc(assign.Rhs, func(value ast.Expr) bool { return syntax.Mentions(value, marker) }) {
		for _, target := range assign.Lhs {
			if ident, ok := target.(*ast.Ident); ok && ident.Name != "_" {
				assigned[pass.TypesInfo.ObjectOf(ident)] = true
			}
		}
	}
	return func(node ast.Node) bool {
		return syntax.Mentions(node, func(ident *ast.Ident) bool { return marker(ident) || assigned[pass.TypesInfo.Uses[ident]] })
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
			withNil := syntax.IsNilIdent(pass, expr.X) || syntax.IsNilIdent(pass, expr.Y)
			return marked(expr) && (expr.Op == token.NEQ) == withNil == truth
		}
	}
	return marked(cond) && truth
}
