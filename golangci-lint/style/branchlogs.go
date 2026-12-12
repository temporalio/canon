package style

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

// errorBranchLogDetail explains the second half of handle-errors-once:
// Kennedy's reading of the same advice.
const errorBranchLogDetail = "Kennedy gives the same advice, and the rule also flags what his reading does: in the " +
	"body of an \"if err != nil\" statement, where err has type error, each logging call that passes err when " +
	"the same body also returns err after the call, at any depth outside function literals. A return after a " +
	"statement of the body that assigns err a new error, one that does not refer to err, returns that error, " +
	"not the logged one, and does not count; an assignment that wraps err does. Here a logging call is a call " +
	"of a function or method whose name starts with Print, Log, Debug, Info, Warn, Error, Fatal, Panic or " +
	"DPanic and that belongs to a logging package (log, log/slog, zap, logrus, zerolog, go-kit/log, Temporal's " +
	"server log) or to a type whose name contains \"logger\"."

// branchLogPrefixes are the prefixes of the names of logging functions.
func branchLogPrefixes() []string {
	return []string{"Print", "Log", "Debug", "Info", "Warn", errorsyntax.ErrorMethod, "Fatal", "Panic", "DPanic"}
}

// loggingPackages lists the logging packages whose functions log.
func loggingPackages() []string {
	return []string{
		"log", "log/slog", "go.uber.org/zap", "github.com/sirupsen/logrus", "github.com/rs/zerolog",
		"github.com/go-kit/log", "go.temporal.io/server/common/log",
	}
}

// isBranchLog reports whether fn logs: it is named like a logging function
// and belongs to a logging package, or is a method of a type whose name
// contains "logger". The name is the type's own, not its package path's.
func isBranchLog(fn *types.Func) bool {
	if fn == nil || !slices.ContainsFunc(branchLogPrefixes(), func(prefix string) bool { return strings.HasPrefix(fn.Name(), prefix) }) {
		return false
	}
	if fn.Pkg() != nil && slices.ContainsFunc(loggingPackages(), func(prefix string) bool {
		return fn.Pkg().Path() == prefix || strings.HasPrefix(fn.Pkg().Path(), prefix+"/")
	}) {
		return true
	}
	recv := fn.Signature().Recv()
	if recv == nil {
		return false
	}
	named := syntax.NamedOf(recv.Type())
	return named != nil && strings.Contains(strings.ToLower(named.Obj().Name()), "logger")
}

// refersTo reports whether node refers to obj, without descending into
// function literals.
func errorsRefersTo(pass *analysis.Pass, node ast.Node, obj types.Object) bool {
	found := false
	ast.Inspect(node, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.Ident:
			found = found || pass.TypesInfo.Uses[node] == obj
		}
		return !found
	})
	return found
}

// branchCheckedError returns the error variable an if statement checks with
// "err != nil", or nil.
func branchCheckedError(pass *analysis.Pass, stmt *ast.IfStmt) types.Object {
	binary, ok := stmt.Cond.(*ast.BinaryExpr)
	if !ok || binary.Op != token.NEQ || !pass.TypesInfo.Types[binary.Y].IsNil() {
		return nil
	}
	ident, ok := binary.X.(*ast.Ident)
	if !ok || !types.Identical(pass.TypesInfo.TypeOf(ident), types.Universe.Lookup("error").Type()) {
		return nil
	}
	return pass.TypesInfo.Uses[ident]
}

// branchLogs returns the logging calls in body that log err when body also
// returns err after the call, still holding the logged error, without
// descending into function literals.
func branchLogs(pass *analysis.Pass, body *ast.BlockStmt, err types.Object) []*ast.CallExpr {
	var logs []*ast.CallExpr
	var returns []token.Pos
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if errorsRefersTo(pass, node, err) {
				returns = append(returns, node.Pos())
			}
		case *ast.CallExpr:
			if isBranchLog(syntax.CalleeFunc(pass, node)) && slices.ContainsFunc(node.Args, func(arg ast.Expr) bool { return errorsRefersTo(pass, arg, err) }) {
				logs = append(logs, node)
			}
		}
		return true
	})
	replacements := replacedIn(pass, body, err)
	return slices.DeleteFunc(logs, func(call *ast.CallExpr) bool {
		return !slices.ContainsFunc(returns, func(at token.Pos) bool {
			return at > call.End() && !slices.ContainsFunc(replacements, func(replaced token.Pos) bool {
				return replaced > call.End() && replaced < at
			})
		})
	})
}

// replacedIn returns the positions of the statements of body, not nested
// in other statements, that assign err a new error: an assignment whose
// value for err does not refer to err, such as one result of another call.
func replacedIn(pass *analysis.Pass, body *ast.BlockStmt, err types.Object) []token.Pos {
	var positions []token.Pos
	for _, statement := range body.List {
		assign, ok := statement.(*ast.AssignStmt)
		if !ok {
			continue
		}
		for index, lhs := range assign.Lhs {
			ident, isIdent := lhs.(*ast.Ident)
			if isIdent && pass.TypesInfo.ObjectOf(ident) == err && (len(assign.Rhs) != len(assign.Lhs) || !errorsRefersTo(pass, assign.Rhs[index], err)) {
				positions = append(positions, assign.Pos())
			}
		}
	}
	return positions
}

// reportBranchLogs flags, in the error branches of a file, the calls that
// log an error the branch also returns, unless already reported.
func reportBranchLogs(pass *analysis.Pass, file *ast.File, reported map[token.Pos]bool) {
	ast.Inspect(file, func(node ast.Node) bool {
		stmt, ok := node.(*ast.IfStmt)
		if !ok {
			return true
		}
		if err := branchCheckedError(pass, stmt); err != nil {
			for _, call := range branchLogs(pass, stmt.Body, err) {
				if !reported[call.Pos()] {
					reported[call.Pos()] = true
					pass.Reportf(call.Pos(), "error %s is logged and returned; handle it once", err.Name())
				}
			}
		}
		return true
	})
}
