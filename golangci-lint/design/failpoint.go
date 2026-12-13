package design

import (
	"fmt"
	"go/ast"
	"regexp"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/setting"
	"github.com/temporalio/canon/internal/syntax"
	"github.com/temporalio/canon/internal/testsyntax"
)

type failpointsOverInterfacesSettings struct {
	// Pattern matches the names of fault-injection interfaces.
	Pattern string `json:"pattern"`
	// Failpoint is the failpoint package's import path, which is exempt, as
	// are packages whose name matches Pattern.
	Failpoint string `json:"failpoint"`
}

func failpointsOverInterfacesRule() syntax.Definition {
	info := rule.Info{
		ID: "failpoints-over-interfaces", Family: "failpoints", Class: rule.Design,
		Source:  testsyntax.ConventionSource,
		Summary: "inject faults with failpoints, not ad-hoc test-only interfaces",
	}
	doc := `Flags interface types whose name says they inject faults: by default,
names containing fault (but not as part of default) or chaos, or inject
next to fail, failure, err or error, ignoring case (FaultInjector,
ChaosMonkey, ErrorInjector). Names that merely mention failures
(FailureConverter), defaults (DefaultProvider) or injection of something
else (hookInjector) are not flagged. Interfaces in the failpoint package and
in any package whose name matches the pattern (such as faultinjection) are
not flagged: they are a fault-injection facility, not an ad-hoc seam.
Interfaces that exist to inject faults should be failpoints instead. With no
"failpoint" package set there are no failpoints to use, and it checks
nothing.`
	defaults := failpointsOverInterfacesSettings{
		Pattern: `(?i)((^|[^e]|[^d]e)fault|chaos|(fail(ure)?|err(or)?)_?inject|inject\w*?(fail(ure)?|err(or)?))`,
	}
	return syntax.CompiledRule(info, doc, defaults, func(config failpointsOverInterfacesSettings) (testsyntax.Check, error) {
		pattern, err := regexp.Compile(config.Pattern)
		if err != nil {
			return nil, setting.Invalid("pattern", fmt.Errorf("interface name pattern: %w", err))
		}
		return func(pass *analysis.Pass) {
			if config.Failpoint == "" || pass.Pkg.Path() == config.Failpoint || pattern.MatchString(pass.Pkg.Name()) {
				return
			}
			for _, source := range testsyntax.SourceFiles(pass) {
				reportFaultInterfaces(pass, source.File, pattern)
			}
		}, nil
	})
}

// reportFaultInterfaces flags the interfaces in file whose names match
// pattern.
func reportFaultInterfaces(pass *analysis.Pass, file *ast.File, pattern *regexp.Regexp) {
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.TypeSpec)
		if !ok {
			return true
		}
		if _, isInterface := spec.Type.(*ast.InterfaceType); isInterface && pattern.MatchString(spec.Name.Name) {
			pass.Reportf(spec.Pos(), "inject faults with a failpoint instead of interface %s", spec.Name.Name)
		}
		return true
	})
}
