package design

import (
	"go/ast"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/entrypoint"
	"github.com/temporalio/canon/internal/syntax"
)

// The process globals only main may touch.
func processGlobals() []syntax.Qualified {
	return []syntax.Qualified{
		{Package: osPath, Name: "Args"},
		{Package: osPath, Name: "Getenv"},
		{Package: osPath, Name: "Stdin"},
		{Package: osPath, Name: "Stdout"},
		{Package: osPath, Name: "Stderr"},
	}
}

func checkNoOSGlobals(pass *analysis.Pass) {
	for _, file := range syntax.Handwritten(pass.Files) {
		isTest := syntax.IsTest(pass.Fset, file)
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && (isMainFunc(pass, fn) || isTest && isTestEntry(fn)) {
				continue
			}
			reportProcessGlobals(pass, decl)
		}
	}
}

func isMainFunc(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	return pass.Pkg.Name() == entrypoint.EntryPointName && fn.Recv == nil && fn.Name.Name == entrypoint.EntryPointName
}

// isTestEntry reports whether fn is an entry point that go test calls:
// TestMain, or a Test, Benchmark, Fuzz or Example function. go test owns
// the process's main, so there is nothing to inject from; such a function
// is where a test, like main, meets its environment.
func isTestEntry(fn *ast.FuncDecl) bool {
	if fn.Recv != nil {
		return false
	}
	for _, prefix := range []string{"Test", "Benchmark", "Fuzz", "Example"} {
		if rest, ok := strings.CutPrefix(fn.Name.Name, prefix); ok {
			first, _ := utf8.DecodeRuneInString(rest)
			return rest == "" || !unicode.IsLower(first)
		}
	}
	return false
}

func reportProcessGlobals(pass *analysis.Pass, decl ast.Decl) {
	ast.Inspect(decl, func(n ast.Node) bool {
		selector, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		obj := pass.TypesInfo.Uses[selector.Sel]
		for _, global := range processGlobals() {
			if global.PackageLevel(obj) {
				pass.Reportf(selector.Pos(), "only main may use os.%s; pass it in as run does", global.Name)
			}
		}
		return true
	})
}
