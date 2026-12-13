package design

import (
	"fmt"
	"go/ast"
	"go/types"
	"regexp"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/setting"
	"github.com/temporalio/canon/internal/syntax"
	"github.com/temporalio/canon/internal/testsyntax"
)

type helperBuildTagSettings struct {
	// Pattern matches the base names, without ".go", of test helper files.
	Pattern string `json:"pattern"`
}

func helperBuildTagRule() syntax.Definition {
	info := rule.Info{
		ID: "test-helper-build-tag", Family: "test", Class: rule.Design,
		Source:  buildConventionSource,
		Summary: "a test helper file that isn't _test.go has //go:build test_dep",
	}
	doc := `Flags a test utility file that is not a _test.go file and whose build
constraint does not require the test_dep tag. A test utility file is one
whose base name matches "pattern" and none of whose package-level
declarations is referenced from another non-test file of the package: a
file named like a test helper that production code uses is production code.
By default the pattern matches names with an underscore-separated part
starting with "test", or equal to "harness", "fixture" or "fixtures", such
as testutil.go and cluster_test_harness.go, but not latest.go. A file
that declares func main of package main is a program, such as
find_altered_tests.go, not a test utility.`
	defaults := helperBuildTagSettings{Pattern: `(?i)(^|_)(test\w*|harness|fixtures?)(_|$)`}
	return syntax.CompiledRule(info, doc, defaults, func(config helperBuildTagSettings) (buildCheck, error) {
		pattern, err := regexp.Compile(config.Pattern)
		if err != nil {
			return nil, setting.Invalid("pattern", fmt.Errorf("helper file pattern: %w", err))
		}
		return func(pass *analysis.Pass) {
			sources := testsyntax.SourceFiles(pass)
			for _, source := range sources {
				if source.TestCode() || !pattern.MatchString(baseName(source.Name)) || usedByProduction(pass, source, sources) ||
					declaresMain(pass, source.File) {
					continue
				}
				pass.Reportf(source.File.Package, "test helper file %s.go needs //go:build %s", baseName(source.Name), testBuildTag)
			}
		}, nil
	})
}

// mainName names package main and its func main.
const buildMainName = "main"

// declaresMain reports whether the file declares func main of package
// main: it is a program, such as a tool named for the tests it finds, not
// a test utility.
func declaresMain(pass *analysis.Pass, file *ast.File) bool {
	return pass.Pkg.Name() == buildMainName && slices.ContainsFunc(file.Decls, func(decl ast.Decl) bool {
		fn, ok := decl.(*ast.FuncDecl)
		return ok && fn.Recv == nil && fn.Name.Name == buildMainName
	})
}

// usedByProduction reports whether another non-test file of the package
// refers to a package-level declaration of the file.
func usedByProduction(pass *analysis.Pass, helper testsyntax.SourceFile, sources []testsyntax.SourceFile) bool {
	declared := packageLevelObjects(pass, helper.File)
	for _, source := range sources {
		if source.TestCode() || source.File == helper.File {
			continue
		}
		if buildRefersTo(pass, source.File, declared) {
			return true
		}
	}
	return false
}

// packageLevelObjects returns the functions, methods, types, variables and
// constants a file declares at package level.
func packageLevelObjects(pass *analysis.Pass, file *ast.File) map[types.Object]bool {
	declared := map[types.Object]bool{}
	tokenFile := pass.Fset.File(file.Pos())
	for ident, object := range pass.TypesInfo.Defs {
		if object == nil || pass.Fset.File(ident.Pos()) != tokenFile {
			continue
		}
		if object.Parent() == pass.Pkg.Scope() || testsyntax.IsMethod(object) {
			declared[object] = true
		}
	}
	return declared
}

// refersTo reports whether the file uses any of the objects.
func buildRefersTo(pass *analysis.Pass, file *ast.File, objects map[types.Object]bool) bool {
	found := false
	ast.Inspect(file, func(node ast.Node) bool {
		if ident, ok := node.(*ast.Ident); ok && objects[pass.TypesInfo.Uses[ident]] {
			found = true
		}
		return !found
	})
	return found
}
