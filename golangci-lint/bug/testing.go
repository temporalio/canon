package bug

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/modernize"

	"github.com/temporalio/lintx/internal/syntax"
)

// The packages tests and their helpers come from.
const testingPackagePath = "testing"

// fileTestFunctions is testFunctions for one file.
func fileTestFunctions(pass *analysis.Pass, file *ast.File, prefix, typeName string) []*ast.FuncDecl {
	var functions []*ast.FuncDecl
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if ok && strings.HasPrefix(function.Name.Name, prefix) && function.Recv == nil && takesTesting(pass, function.Type, typeName) {
			functions = append(functions, function)
		}
	}
	return functions
}

// takesTesting reports whether a function's only parameter is a pointer to
// the testing type typeName.
func takesTesting(pass *analysis.Pass, function *ast.FuncType, typeName string) bool {
	params := function.Params.List
	return len(params) == 1 && len(params[0].Names) <= 1 && syntax.HasNamedElementType(pass.TypesInfo.TypeOf(params[0].Type), testingPackagePath, typeName)
}

// testingParam returns the object of a test function's only parameter, or
// nil when the parameter is unnamed.
func testingParam(pass *analysis.Pass, function *ast.FuncType) types.Object {
	names := function.Params.List[0].Names
	if len(names) == 0 {
		return nil
	}
	return pass.TypesInfo.Defs[names[0]]
}

// calls returns the calls in node, not entering function literals other
// than node itself.
func calls(node ast.Node) []*ast.CallExpr {
	var found []*ast.CallExpr
	syntax.InspectFunction(node, func(child ast.Node) bool {
		if call, ok := child.(*ast.CallExpr); ok {
			found = append(found, call)
		}
		return true
	})
	return found
}

// methodCalls returns the calls in node of the method named method on the
// variable object.
func methodCalls(pass *analysis.Pass, node ast.Node, object types.Object, method string) []*ast.CallExpr {
	var found []*ast.CallExpr
	for _, call := range calls(node) {
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || selector.Sel.Name != method {
			continue
		}
		if ident, ok := selector.X.(*ast.Ident); ok && pass.TypesInfo.Uses[ident] == object {
			found = append(found, call)
		}
	}
	return found
}

func benchmarkLoop() *analysis.Analyzer {
	analyzer := wrap(benchmarkLoopID, `In files compiled at Go 1.24 or later, delegates to the bloop analyzer
from golang.org/x/tools, which flags benchmark loops over b.N that b.Loop()
replaces. In older files, flags a benchmark whose top-level loop over b.N
follows other statements with no b.ResetTimer() call before the loop.`, modernize.BLoopAnalyzer)
	analyzer.Run = func(pass *analysis.Pass) (any, error) {
		for _, file := range syntax.Tests(pass.Fset, pass.Files) {
			if atLeastGo124(pass, file) {
				continue
			}
			for _, function := range fileTestFunctions(pass, file, "Benchmark", "B") {
				checkBenchmarkTimer(pass, function)
			}
		}
		return modernize.BLoopAnalyzer.Run(pass)
	}
	return analyzer
}

func checkBenchmarkTimer(pass *analysis.Pass, function *ast.FuncDecl) {
	b := testingParam(pass, function.Type)
	if b == nil {
		return
	}
	reset := false
	for i, statement := range function.Body.List {
		if len(methodCalls(pass, statement, b, "ResetTimer")) > 0 {
			reset = true
		}
		loop, ok := statement.(*ast.ForStmt)
		if ok && i > 0 && !reset && usesN(pass, loop, b) {
			pass.Reportf(loop.Pos(), "benchmark loop follows setup without b.ResetTimer()")
		}
	}
}

// usesN reports whether a loop's condition refers to b.N.
func usesN(pass *analysis.Pass, loop *ast.ForStmt, b types.Object) bool {
	if loop.Cond == nil {
		return false
	}
	found := false
	ast.Inspect(loop.Cond, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if ok && selector.Sel.Name == "N" {
			ident, isIdent := selector.X.(*ast.Ident)
			found = found || isIdent && pass.TypesInfo.Uses[ident] == b
		}
		return true
	})
	return found
}
