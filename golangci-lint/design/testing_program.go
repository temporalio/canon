package design

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

// checkTestThroughRun decides from the pass's own files. A pass of package
// main without compiled tests is the package alone, which golangci-lint and
// go vet analyze only when the package has no test files in package main:
// when it has some, they analyze the package with those tests instead. Tests
// in an external package main_test cannot call run, since package main
// cannot be imported, so they leave the program untested through run. Test
// files the build excludes, such as integration tests behind a build tag,
// are in pass.IgnoredFiles and count when they are in package main and
// mention run.
func checkTestThroughRun(pass *analysis.Pass, runName string) {
	if pass.Pkg.Name() != testingMainName {
		return
	}
	runDecl, ok := syntax.FindFunc(pass, runName)
	if !ok {
		return
	}
	if mentionsInIgnoredTests(pass.IgnoredFiles, runName) {
		return
	}
	tests := syntax.Tests(pass.Fset, pass.Files)
	if len(tests) == 0 {
		pass.Reportf(runDecl.Name.Pos(), "no test in package main drives the program through %s", runName)
		return
	}
	run := pass.TypesInfo.Defs[runDecl.Name]
	for _, file := range tests {
		if testingRefersTo(pass, file, run) {
			return
		}
	}
	pass.Reportf(tests[0].Package, "no test calls %s; drive the program through it end to end", runName)
}

// mentionsInIgnoredTests reports whether one of the files the build
// excludes is a test file in package main that mentions name. Such a file
// has no type information, so any identifier spelled name counts.
func mentionsInIgnoredTests(ignored []string, name string) bool {
	for _, filename := range ignored {
		if !strings.HasSuffix(filename, "_test.go") {
			continue
		}
		// The file is in the pass and so in the driver's cache key; one
		// that cannot be read or parsed tells nothing.
		source, err := os.ReadFile(filename)
		if err != nil {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), filename, source, parser.SkipObjectResolution)
		if err != nil || file.Name.Name != testingMainName {
			continue
		}
		found := false
		ast.Inspect(file, func(n ast.Node) bool {
			ident, ok := n.(*ast.Ident)
			found = found || ok && ident.Name == name && ident != file.Name
			return !found
		})
		if found {
			return true
		}
	}
	return false
}

func testingRefersTo(pass *analysis.Pass, node ast.Node, obj types.Object) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok && pass.TypesInfo.Uses[ident] == obj {
			found = true
		}
		return !found
	})
	return found
}
