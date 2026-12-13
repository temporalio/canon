package errorsyntax

import (
	"go/ast"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

func IsMustName(name string) bool {
	rest, ok := strings.CutPrefix(name, "Must")
	if !ok {
		rest, ok = strings.CutPrefix(name, "must")
	}
	return ok && (rest == "" || strings.ToUpper(rest[:1]) == rest[:1] && rest[:1] != "_")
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
func IsTestCode(pass *analysis.Pass, file *ast.File) bool {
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
