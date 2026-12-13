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

// errorHandlingRules are the rules about what code does with an error it
// receives.
// handleOnceDetail explains what idHandleOnce flags.
const handleOnceDetail = "Flags a log call in a block when an error variable passed to it is also returned by a later return " +
	"statement of the same block, unless a statement in between assigns the variable a new error: a value that " +
	"does not refer to the variable, or one result of a call assigned with others, as in _, err = " +
	"client.Respond(...). " +
	"An assignment that wraps the variable, such as err = fmt.Errorf(\"...: %w\", err), keeps the logged error and is still flagged."

// wrapErrorsDetail explains what idWrapErrors flags.
func wrapErrorsDetail() string {
	return "Flags, in non-test files, returning an error variable unchanged from the body of an \"if err != nil\" " +
		"when err was assigned, in the if's init or the statement just before it, from a call to a function declared " +
		"outside the analyzed module: the standard library or another module. " +
		"A call of an interface method counts where the method is declared, so a method io.Reader declares is outside even through a local interface that embeds it. " +
		"Without a known module (GOPATH mode), every package but the analyzed one is outside. Calls in the same module " +
		"are not flagged: wrapping is for errors crossing in from code the module does not own. " +
		"Calls whose signature, as types.Func.String prints it, contains one of the ignoreSigs substrings are not " +
		"flagged either; the defaults are wrapcheck's, the functions that construct or wrap errors (" + strings.Join(defaultIgnoreSigs(), " ") + "). " +
		"Setting ignoreSigs replaces the defaults; extraIgnoreSigs adds to them. " +
		"A return after a statement of the body that does not return (a call of panic, os.Exit or runtime.Goexit, or a log call at the fatal or panic level) never runs and is not flagged."
}

// errorVars returns the error variables referenced anywhere under node.
func errorVars(pass *analysis.Pass, node ast.Node) []types.Object {
	var found []types.Object
	ast.Inspect(node, func(child ast.Node) bool {
		if ident, ok := child.(*ast.Ident); ok {
			if variable, ok := pass.TypesInfo.Uses[ident].(*types.Var); ok && syntax.ImplementsBuiltinError(variable.Type()) {
				found = append(found, variable)
			}
		}
		return true
	})
	return found
}

func checkHandleOnce(pass *analysis.Pass) {
	files := syntax.Handwritten(pass.Files)
	reported := map[token.Pos]bool{}
	syntax.Inspect(files, func(node ast.Node) {
		block, ok := node.(*ast.BlockStmt)
		if !ok {
			return
		}
		for index, statement := range block.List {
			expression, ok := statement.(*ast.ExprStmt)
			if !ok {
				continue
			}
			call, ok := expression.X.(*ast.CallExpr)
			if !ok || syntax.LogLevel(syntax.CalleeFunc(pass, call)) == errorsNone {
				continue
			}
			if logged := loggedAndReturned(pass, block.List[index+1:], errorVars(pass, call)); logged != nil {
				reported[call.Pos()] = true
				pass.Reportf(call.Pos(), "error %s is logged and returned; handle it once", logged.Name())
			}
		}
	})
	for _, file := range files {
		reportBranchLogs(pass, file, reported)
	}
}

// loggedAndReturned returns the first of the logged error variables that a
// return statement among the statements after the log call returns while
// it still holds the logged error, or nil.
func loggedAndReturned(pass *analysis.Pass, after []ast.Stmt, logged []types.Object) types.Object {
	for index, statement := range after {
		result, ok := statement.(*ast.ReturnStmt)
		if !ok {
			continue
		}
		returned := errorVars(pass, result)
		for _, obj := range logged {
			if slices.Contains(returned, obj) && !replaced(pass, after[:index], obj) {
				return obj
			}
		}
	}
	return nil
}

// replaced reports whether the statements assign obj a new error: an
// assignment whose value for obj does not refer to obj, such as the error
// of another call, rather than one that wraps it. A call whose several
// results are assigned at once produces its own error.
func replaced(pass *analysis.Pass, statements []ast.Stmt, obj types.Object) bool {
	found := false
	for _, statement := range statements {
		ast.Inspect(statement, func(node ast.Node) bool {
			assign, ok := node.(*ast.AssignStmt)
			if !ok {
				return !found
			}
			for index, lhs := range assign.Lhs {
				ident, isIdent := lhs.(*ast.Ident)
				if !isIdent || pass.TypesInfo.ObjectOf(ident) != obj {
					continue
				}
				found = found || len(assign.Rhs) != len(assign.Lhs) || !syntax.ReferencedIn(pass, assign.Rhs[index], obj)
			}
			return !found
		})
	}
	return found
}

// errNotNil returns the error variable an "x != nil" condition tests, and
// whether the condition is such a test.
func errNotNil(pass *analysis.Pass, expr ast.Expr) (types.Object, bool) {
	binary, ok := expr.(*ast.BinaryExpr)
	if !ok || binary.Op != token.NEQ || !pass.TypesInfo.Types[binary.Y].IsNil() {
		return nil, false
	}
	ident, ok := binary.X.(*ast.Ident)
	if !ok {
		return nil, false
	}
	obj := pass.TypesInfo.Uses[ident]
	return obj, obj != nil
}

// ignoredSig reports whether a function's signature contains one of the
// ignored substrings.
func ignoredSig(fn *types.Func, ignored []string) bool {
	signature := fn.String()
	return slices.ContainsFunc(ignored, func(sig string) bool { return strings.Contains(signature, sig) })
}

// foreignSource returns the function declared outside the module whose
// result an assignment stores in obj, and whether there is one.
func foreignSource(pass *analysis.Pass, statement ast.Stmt, obj types.Object, ignored []string) (*types.Func, bool) {
	assign, ok := statement.(*ast.AssignStmt)
	if !ok || len(assign.Rhs) != 1 {
		return nil, false
	}
	call, ok := assign.Rhs[0].(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	assigned := slices.ContainsFunc(assign.Lhs, func(lhs ast.Expr) bool {
		ident, ok := lhs.(*ast.Ident)
		return ok && pass.TypesInfo.ObjectOf(ident) == obj
	})
	fn := syntax.CalleeFunc(pass, call)
	if !assigned || fn == nil || fn.Pkg() == nil || syntax.InModule(pass, fn.Pkg().Path()) || ignoredSig(fn, ignored) {
		return nil, false
	}
	return fn, true
}

func checkWrapErrors(pass *analysis.Pass, ignored []string) {
	syntax.Inspect(syntax.Production(pass.Fset, pass.Files), func(node ast.Node) {
		block, ok := node.(*ast.BlockStmt)
		if !ok {
			return
		}
		for index, statement := range block.List {
			check, ok := statement.(*ast.IfStmt)
			if !ok {
				continue
			}
			variable, isCheck := errNotNil(pass, check.Cond)
			source := check.Init
			if source == nil && index > 0 {
				source = block.List[index-1]
			}
			if !isCheck || source == nil {
				continue
			}
			if fn, ok := foreignSource(pass, source, variable, ignored); ok {
				reportBareReturns(pass, check.Body, variable, fn)
			}
		}
	})
}

func reportBareReturns(pass *analysis.Pass, body *ast.BlockStmt, obj types.Object, fn *types.Func) {
	for _, statement := range body.List {
		if neverReturns(pass, statement) {
			// The statements after it never run, so no error is returned.
			return
		}
		result, ok := statement.(*ast.ReturnStmt)
		if !ok {
			continue
		}
		for _, value := range result.Results {
			if ident, ok := value.(*ast.Ident); ok && pass.TypesInfo.Uses[ident] == obj {
				pass.Reportf(value.Pos(), "error from %s.%s returned without context; wrap it", fn.Pkg().Name(), fn.Name())
			}
		}
	}
}

// endingLevels are the log levels whose calls do not return: they exit or
// panic.
func endingLevels() []string {
	return []string{"fatal", panicName}
}

// neverReturns reports whether a statement is a call that does not return:
// panic, os.Exit, runtime.Goexit, or a log call at the fatal or panic
// level.
func neverReturns(pass *analysis.Pass, statement ast.Stmt) bool {
	expression, ok := statement.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := expression.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	return syntax.CallsPanic(pass, call) || errorsyntax.IsFunction(pass, call, "os", "Exit") || errorsyntax.IsFunction(pass, call, "runtime", "Goexit") ||
		slices.Contains(endingLevels(), syntax.LogLevel(syntax.CalleeFunc(pass, call)))
}
