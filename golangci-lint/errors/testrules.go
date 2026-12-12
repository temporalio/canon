package errors

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// fatalPrefix starts the names of package log's functions that exit.
const fatalPrefix = "Fatal"

const requirePath = "github.com/stretchr/testify/require"

func isMustName(name string) bool {
	rest, ok := strings.CutPrefix(name, "Must")
	if !ok {
		rest, ok = strings.CutPrefix(name, "must")
	}
	return ok && (rest == "" || strings.ToUpper(rest[:1]) == rest[:1] && rest[:1] != "_")
}

// isMustFunc reports whether fn follows the Must convention: it is named
// Must or MustX (mustX) and is not a chaining builder method, such as an
// Elasticsearch query's MustNot, or a predicate, such as mustBeFresh() bool,
// whose names only happen to start with Must.
func isMustFunc(fn *types.Func) bool {
	return isMustName(fn.Name()) && !isBuilder(fn.Signature()) && !isPredicate(fn.Signature())
}

// isPredicate reports whether the signature's only result is a bool: the
// function answers a question, where a Must function returns what it made.
func isPredicate(sig *types.Signature) bool {
	if sig.Results().Len() != 1 {
		return false
	}
	basic, ok := sig.Results().At(0).Type().Underlying().(*types.Basic)
	return ok && basic.Kind() == types.Bool
}

// isBuilder reports whether the signature is a method's that returns its
// receiver's type and nothing else, for chaining.
func isBuilder(sig *types.Signature) bool {
	return sig.Recv() != nil && sig.Results().Len() == 1 && types.Identical(sig.Recv().Type(), sig.Results().At(0).Type())
}

// testCodeImports are the packages only test code imports: the testing
// package, testify and gomock.
func testCodeImports() []string {
	return []string{testingPath, "github.com/stretchr/testify/", "go.uber.org/mock/", "github.com/golang/mock/"}
}

// isTestCode reports whether a file is test code: a _test.go file, or a
// file that imports a package only test code imports, such as the shared
// suite or test-environment code of a package of tests that is not named
// _test.go.
func isTestCode(pass *analysis.Pass, file *ast.File) bool {
	if syntax.IsTest(pass.Fset, file) {
		return true
	}
	return slices.ContainsFunc(file.Imports, func(spec *ast.ImportSpec) bool {
		path, err := strconv.Unquote(spec.Path.Value)
		return err == nil && slices.ContainsFunc(testCodeImports(), func(support string) bool {
			return path == support || strings.HasSuffix(support, "/") && strings.HasPrefix(path, support)
		})
	})
}

func checkMust(pass *analysis.Pass) {
	bodies := syntax.FunctionBodies(pass.TypesInfo, pass.Files)
	for _, file := range syntax.Handwritten(pass.Files) {
		test := isTestCode(pass, file)
		for _, decl := range file.Decls {
			fn, _ := decl.(*ast.FuncDecl)
			if fn == nil || fn.Body == nil {
				continue
			}
			// An empty body is a marker method, such as mustImplementResult,
			// which seals an interface and is never called.
			declared, _ := pass.TypesInfo.Defs[fn.Name].(*types.Func)
			must := declared != nil && isMustFunc(declared) && len(fn.Body.List) > 0
			if must && !stopsTestBody(pass, fn.Body) {
				pass.Reportf(fn.Name.Pos(), "%s is named Must but never stops the program or test on failure", fn.Name.Name)
			}
			if must || test || fn.Name.Name == "init" && fn.Recv == nil {
				continue
			}
			reportMustCalls(pass, bodies, fn.Body)
		}
	}
}

// stopsTestBody reports whether the body stops the program or the test somewhere: it
// panics, calls log.Fatal, log.Panic or os.Exit, stops the test with t.Fatal, FailNow or
// testify's require, or calls another Must function.
func stopsTestBody(pass *analysis.Pass, body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		call, _ := node.(*ast.CallExpr)
		if call == nil {
			return !found
		}
		fn := syntax.CalleeFunc(pass, call)
		found = syntax.IsBuiltinCall(pass, call, panicBuiltin) || stopsTest(pass, call) || fn != nil && (isMustFunc(fn) || exitsProgram(fn))
		return !found
	})
	return found
}

// exitsProgram reports whether fn is os.Exit or one of package log's Fatal
// and Panic functions and methods.
func exitsProgram(fn *types.Func) bool {
	if syntax.IsPackageFunc(fn, "os", "Exit") {
		return true
	}
	return fn.Pkg() != nil && fn.Pkg().Path() == "log" && (strings.HasPrefix(fn.Name(), fatalPrefix) || strings.HasPrefix(fn.Name(), "Panic"))
}

// reportMustCalls reports the calls of Must functions in the body. A Must
// function this package declares whose body never stops the program or the
// test is misnamed, and is reported where it is declared: its callers are
// not, since calling it anywhere is safe.
func reportMustCalls(pass *analysis.Pass, bodies map[types.Object]*ast.BlockStmt, body *ast.BlockStmt) {
	ast.Inspect(body, func(node ast.Node) bool {
		call, _ := node.(*ast.CallExpr)
		if call == nil {
			return true
		}
		fn := syntax.CalleeFunc(pass, call)
		if fn == nil || !isMustFunc(fn) {
			return true
		}
		if declared, ok := bodies[fn.Origin()]; (!ok || stopsTestBody(pass, declared)) && !inputFreeCall(pass, body, call, fn) {
			pass.Reportf(call.Pos(), "call %s only at package initialization or in tests", fn.Name())
		}
		return true
	})
}

// inputFreeCall reports whether the call takes no input: its arguments,
// and a method's receiver, are built from constants alone (see inputFree).
// Such a call fails, if it ever does, on every run, the first one
// included, as a programmer error that testing finds; it cannot fail on
// "things like user input", for which the Google guide prefers normal
// error handling to a Must function.
func inputFreeCall(pass *analysis.Pass, body *ast.BlockStmt, call *ast.CallExpr, fn *types.Func) bool {
	seen := map[types.Object]bool{}
	if selector, ok := call.Fun.(*ast.SelectorExpr); ok && fn.Signature().Recv() != nil && !inputFree(pass, body, selector.X, seen) {
		return false
	}
	return !slices.ContainsFunc(call.Args, func(arg ast.Expr) bool { return !inputFree(pass, body, arg, seen) })
}

// inputFree reports whether the expression is built from constants alone:
// a constant, nil or a function; a composite literal, or its address, whose
// elements are; a conversion, or a call of a constructor, a function or
// method whose name starts with New or new, whose arguments, and receiver
// for a method, are; or a local variable of the body that the
// body assigns at least once, only such values, one value per variable,
// and whose address it never takes. A parameter, a package-level variable
// and anything else may hold input.
func inputFree(pass *analysis.Pass, body *ast.BlockStmt, expr ast.Expr, seen map[types.Object]bool) bool {
	expr = ast.Unparen(expr)
	if value := pass.TypesInfo.Types[expr]; value.Value != nil || value.IsNil() {
		return true
	}
	free := func(inner ast.Expr) bool { return inputFree(pass, body, inner, seen) }
	switch expr := expr.(type) {
	case *ast.UnaryExpr:
		return expr.Op == token.AND && free(expr.X)
	case *ast.CompositeLit:
		return !slices.ContainsFunc(expr.Elts, func(element ast.Expr) bool {
			if keyed, ok := element.(*ast.KeyValueExpr); ok {
				element = keyed.Value
			}
			return !free(element)
		})
	case *ast.CallExpr:
		// A constructor builds its value from its arguments; another
		// function, such as os.Getenv, may read input of its own.
		fn := syntax.CalleeFunc(pass, expr)
		if fn == nil && !pass.TypesInfo.Types[expr.Fun].IsType() || fn != nil && !syntax.IsConstructorName(fn.Name()) {
			return false
		}
		if selector, ok := expr.Fun.(*ast.SelectorExpr); ok && fn != nil && fn.Signature().Recv() != nil && !free(selector.X) {
			return false
		}
		return !slices.ContainsFunc(expr.Args, func(arg ast.Expr) bool { return !free(arg) })
	case *ast.Ident:
		object := pass.TypesInfo.Uses[expr]
		return isPlainFunction(object) || localInputFree(pass, body, object, seen)
	case *ast.SelectorExpr:
		return isPlainFunction(pass.TypesInfo.Uses[expr.Sel])
	}
	return false
}

// isPlainFunction reports whether the object is a function that is not a
// method: a method value binds its receiver, which may hold input.
func isPlainFunction(object types.Object) bool {
	fn, ok := object.(*types.Func)
	return ok && fn.Signature().Recv() == nil
}

// localInputFree reports whether the object is a local variable of the body
// that inputFree accepts.
func localInputFree(pass *analysis.Pass, body *ast.BlockStmt, object types.Object, seen map[types.Object]bool) bool {
	variable, _ := object.(*types.Var)
	if variable == nil || variable.Parent() == variable.Pkg().Scope() || seen[variable] {
		return false
	}
	seen[variable] = true
	values := syntax.AssignedValues(pass, body, variable)
	return len(values) > 0 && !syntax.AddressTaken(pass, body, variable) && !slices.ContainsFunc(values, func(value ast.Expr) bool {
		return value == nil || !inputFree(pass, body, value, seen)
	})
}

func stopsTest(pass *analysis.Pass, call *ast.CallExpr) bool {
	if isFatal(syntax.TestingMethodCall(pass, call)) {
		return true
	}
	fn := syntax.CalleeFunc(pass, call)
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == requirePath
}
