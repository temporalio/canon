package kennedy

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/mirrors"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// The rule IDs.
const (
	semanticsID         = "consistent-semantics"
	layerDirectionID    = "layer-direction"
	sameLayerID         = "no-same-layer-imports"
	foundationLoggingID = "foundation-no-logging"
	onlyMainExitsID     = "only-main-exits"
)

const (
	source     = "Bill Kennedy, Ardan Labs (Ultimate Go, Service)"
	testSuffix = "_test.go"
)

// catalog describes the package's rules.
func catalog() []rule.Info {
	return []rule.Info{
		{ID: semanticsID, Class: rule.Design, Family: "api", Source: source, Summary: "each type uses value semantics or pointer semantics, never both"},
		{ID: layerDirectionID, Class: rule.Design, Family: "layering", Source: source, Summary: "imports go down the layers api, app, business, foundation, never up"},
		{ID: sameLayerID, Class: rule.Design, Family: "layering", Source: source, Summary: "packages in the same layer do not import each other"},
		{ID: foundationLoggingID, Class: rule.Design, Family: "layering", Source: source, Summary: "foundation packages do not log"},
		rule.Info{ID: onlyMainExitsID, Class: rule.Risk, Family: "program", Source: source, Summary: "only func main shuts the program down"}.Mirroring(rule.Check(rule.Revive, "deep-exit")),
	}
}

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	return syntax.WithFiles(mirrors.HonourAll(buildAnalyzers(), catalog()))
}

// buildAnalyzers builds the package's analyzers.
func buildAnalyzers() []*analysis.Analyzer {
	return []*analysis.Analyzer{
		newSemantics(),
		newLayerDirection(),
		newSameLayer(),
		newFoundationLogging(),
		newOnlyMainExits(),
	}
}

// defaultLogging lists the logging packages the rules recognize: the
// common logging libraries, and the Service repository's own
// foundation/logger, by its module-relative path.
func defaultLogging() []string {
	return []string{
		"log",
		"log/slog",
		"go.uber.org/zap",
		"github.com/sirupsen/logrus",
		"github.com/rs/zerolog",
		"github.com/go-kit/log",
		"foundation/logger",
	}
}

func matchesPackage(path string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

func importPath(spec *ast.ImportSpec) string {
	return strings.Trim(spec.Path.Value, "`\"")
}

func relativePackage(pass *analysis.Pass, path string) string {
	return rule.ImportPath(path).Within(syntax.ModulePath(pass))
}

// callee returns the function or method a call statically calls, or nil.
func callee(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	fn, _ := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	return fn
}
