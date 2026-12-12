package testing

import (
	"fmt"
	"go/ast"
	"regexp"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
	"github.com/temporalio/lintx/internal/testsyntax"
)

// The testify packages.
const testifyAssert = "github.com/stretchr/testify/assert"

const testifyRequire = "github.com/stretchr/testify/require"

// The testify assertions that poll until a condition holds.
const eventually = "Eventually"

const eventuallyWithT = "EventuallyWithT"

type assertionLibrarySettings struct {
	// Forbidden lists the import path prefixes of assertion libraries other
	// than testify.
	Forbidden []string `json:"forbidden"`
}

func assertionLibraryRule() syntax.Definition {
	info := rule.Info{
		ID: "testify-assertions-only", Class: rule.Style, Family: "testing",
		Source:  conventionSource,
		Summary: "assertions use testify/require and testify/assert only",
	}
	doc := `In test files and test_dep files, flags imports of other assertion
libraries. Plain testing package checks are allowed. The "forbidden"
setting lists import path prefixes.`
	defaults := assertionLibrarySettings{Forbidden: []string{
		"gotest.tools",
		"github.com/onsi/gomega",
		"github.com/matryer/is",
		"gopkg.in/check.v1",
		"github.com/smartystreets/goconvey",
		"github.com/smarty/assertions",
		"github.com/frankban/quicktest",
		"github.com/alecthomas/assert",
		"github.com/go-playground/assert",
		"github.com/franela/goblin",
	}}
	return syntax.SimpleRule(info, doc, defaults, func(config assertionLibrarySettings) check {
		return func(pass *analysis.Pass) {
			for _, source := range testsyntax.SourceFiles(pass) {
				if !source.TestCode() {
					continue
				}
				for _, spec := range source.File.Imports {
					if path := testsyntax.ImportPath(spec); testsyntax.HasPathPrefix(path, config.Forbidden) {
						pass.Reportf(spec.Pos(), "assert with testify/require or testify/assert, not %s", path)
					}
				}
			}
		}
	})
}

type requireInSetupSettings struct {
	// Assert is the import path of testify's assert package.
	Assert string `json:"assert"`
	// Setup matches the names of setup functions and methods.
	Setup string `json:"setup"`
}

// requireInSetupDoc explains how requireInSetup is checked.
const requireInSetupDoc = `In test code, flags calls into testify's assert package (functions
and *assert.Assertions methods) inside functions and methods whose name
matches the "setup" regular expression, which by default matches the suite
setup hooks and functions named setup*, newTest* and createTest*. Calls in
a function literal that the setup function does not call on the spot, such
as a mock's callback, run later as part of the test rather than as setup
checks, and are not flagged.`

func requireInSetupRule() syntax.Definition {
	info := rule.Info{
		ID: "require-in-setup", Class: rule.Risk, Family: "testing",
		Source:  conventionSource,
		Summary: "use require for preconditions and setup checks",
	}
	defaults := requireInSetupSettings{
		Assert: testifyAssert,
		Setup:  `^(SetupSuite|SetupTest|SetupSubTest|BeforeTest|[sS]etup|newTest|createTest)`,
	}
	return syntax.CompiledRule(info, requireInSetupDoc, defaults, func(config requireInSetupSettings) (check, error) {
		setup, err := regexp.Compile(config.Setup)
		if err != nil {
			return nil, setting.Invalid("setup", fmt.Errorf("setup pattern: %w", err))
		}
		return func(pass *analysis.Pass) {
			for _, fn := range testsyntax.FunctionsIn(testCodeFiles(pass)) {
				if setup.MatchString(fn.Name.Name) {
					reportAssertCalls(pass, fn, config.Assert)
				}
			}
		}, nil
	})
}

// reportAssertCalls flags the calls into the assert package that a setup
// function makes while it runs: function literals it only creates, such as
// callbacks handed to mocks, run later and are skipped.
func reportAssertCalls(pass *analysis.Pass, fn *ast.FuncDecl, assertPackage string) {
	invoked := map[*ast.FuncLit]bool{}
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncLit:
			return invoked[node]
		case *ast.CallExpr:
			if literal, ok := ast.Unparen(node.Fun).(*ast.FuncLit); ok {
				invoked[literal] = true
			}
			if calleePackage(pass.TypesInfo, node) == assertPackage {
				pass.Reportf(node.Pos(), "use require, not assert, in %s: a failed setup check must stop the test", fn.Name.Name)
			}
		}
		return true
	})
}
