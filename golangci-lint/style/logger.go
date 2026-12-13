package style

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
	"github.com/temporalio/lintx/internal/testsyntax"
)

// The packages that make loggers.
const temporalLog = "go.temporal.io/server/common/log"

const temporalTestLog = "go.temporal.io/server/common/testing/testlogger"

const zapPackage = "go.uber.org/zap"

type testLoggerSettings struct {
	// Forbidden are the logger constructors tests must not use, written
	// "path.Name".
	Forbidden []string `json:"forbidden"`
	// Use is the test logger constructor tests use instead, written
	// "path.Name".
	Use string `json:"use"`
}

func testLoggerRule() syntax.Definition {
	info := rule.Info{
		ID: "test-logger", Family: "test", Class: rule.Style,
		Source:  testsyntax.ConventionSource,
		Summary: "tests use the test logger, never a no-op or standard logger",
	}
	doc := `In test code, flags every use of a "forbidden" logger constructor:
by default Temporal's log.NewNoopLogger, NewTestLogger, NewZapLogger and
NewCLILogger, zap's NewNop, NewExample, NewDevelopment and NewProduction,
zaptest.NewLogger, log.New, slog.New and slog.Default. The message names
the "use" constructor instead, Temporal's testlogger.NewTestLogger by
default, which fails the test on an unexpected error log.`
	defaults := testLoggerSettings{Use: temporalTestLog + ".NewTestLogger", Forbidden: []string{
		temporalLog + ".NewNoopLogger",
		temporalLog + ".NewTestLogger",
		temporalLog + ".NewZapLogger",
		temporalLog + ".NewCLILogger",
		zapPackage + ".NewNop",
		zapPackage + ".NewExample",
		zapPackage + ".NewDevelopment",
		zapPackage + ".NewProduction",
		zapPackage + "/zaptest.NewLogger",
		"log.New",
		"log/slog.New",
		"log/slog.Default",
	}}
	return syntax.SimpleRule(info, doc, defaults, func(config testLoggerSettings) testsyntax.Check {
		return func(pass *analysis.Pass) {
			for _, source := range testsyntax.SourceFiles(pass) {
				if !source.TestCode() {
					continue
				}
				testsyntax.ForEachUse(pass, source.File, config.Forbidden, func(ident *ast.Ident, name string) {
					pass.Reportf(ident.Pos(), "use %s instead of %s", config.Use, name)
				})
			}
		}
	})
}

type optOutCommentSettings struct {
	// OptOuts are the test logger options that tolerate error logs,
	// written "path.Name".
	OptOuts []string `json:"optOuts"`
}

func optOutCommentRule() syntax.Definition {
	info := rule.Info{
		ID: "error-log-opt-out-comment", Family: "error", Class: rule.Style,
		Source:  testsyntax.ConventionSource,
		Summary: "a test logger option that tolerates error logs needs a comment naming the expected log",
	}
	doc := `Flags every use of an "optOuts" option (Temporal's
testlogger.DontFailOnError by default) that has no comment on the same line
or the line above. Directive
comments (//go:, //lint:, //nolint) do not count. Whether the comment
names the right log, and whether the test triggers it, is left to review.`
	defaults := optOutCommentSettings{OptOuts: []string{temporalTestLog + ".DontFailOnError"}}
	return syntax.SimpleRule(info, doc, defaults, func(config optOutCommentSettings) testsyntax.Check {
		return func(pass *analysis.Pass) {
			for _, source := range testsyntax.SourceFiles(pass) {
				commented := commentLines(pass, source.File)
				testsyntax.ForEachUse(pass, source.File, config.OptOuts, func(ident *ast.Ident, name string) {
					line := pass.Fset.Position(ident.Pos()).Line
					if !commented[line] && !commented[line-1] {
						pass.Reportf(ident.Pos(), "explain which error log the test expects before using %s", name)
					}
				})
			}
		}
	})
}

// commentLines returns the lines covered by comments that are not
// directives.
func commentLines(pass *analysis.Pass, file *ast.File) map[int]bool {
	lines := map[int]bool{}
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if isDirective(comment.Text) {
				continue
			}
			for line := pass.Fset.Position(comment.Pos()).Line; line <= pass.Fset.Position(comment.End()).Line; line++ {
				lines[line] = true
			}
		}
	}
	return lines
}

func isDirective(text string) bool {
	for _, prefix := range []string{"//go:", "//lint:", "//nolint"} {
		if strings.HasPrefix(text, prefix) {
			return true
		}
	}
	return false
}
