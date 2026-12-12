package style

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// unexportedDefaultDoc explains what package-unexported-default flags.
const unexportedDefaultDoc = "Flags exported package-level names (other than methods) in non-test files of package main, which no " +
	"package can import, and exported functions that are not Test, Benchmark, Fuzz or Example functions in " +
	"_test.go files of package main or of an external test package (package x_test). An in-package test file of " +
	"any other package, such as export_test.go, may export names for its external test package and is not checked."

func checkUnexportedDefault(pass *analysis.Pass) {
	// An in-package test file of a library may export names for the external
	// test package, as export_test.go files do. Nothing imports package main
	// or an external test package.
	if pass.Pkg.Name() != mainPackageName && !strings.HasSuffix(pass.Pkg.Name(), apiTestSuffix) {
		return
	}
	for _, file := range syntax.Handwritten(pass.Files) {
		test := syntax.IsTest(pass.Fset, file)
		for _, name := range topLevelNames(file) {
			if !ast.IsExported(name.Name) || test && (isTestEntry(name.Name) || !isFuncName(pass, name)) {
				continue
			}
			pass.Reportf(name.Pos(), "nothing outside the package uses %s; unexport it", name.Name)
		}
	}
}

func isFuncName(pass *analysis.Pass, ident *ast.Ident) bool {
	_, ok := pass.TypesInfo.Defs[ident].(*types.Func)
	return ok
}
