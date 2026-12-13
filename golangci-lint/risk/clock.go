package risk

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"time"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/syntax"
	"github.com/temporalio/canon/internal/testsyntax"
)

// The packages that provide clocks.
const quartzPackage = "github.com/coder/quartz"

const timeDuration = "time.Duration"

// The longest a unit test may wait.
const defaultMaxWait = 3 * time.Minute

type advanceMockClockSettings struct {
	// MockClocks are the mock clock types, written "path.Type".
	MockClocks []string `json:"mockClocks"`
	// Eventually names the polling assertions.
	Eventually []string `json:"eventually"`
	// Packages are the import paths those assertions come from.
	Packages []string `json:"packages"`
}

// advanceMockClockDoc explains how advanceMockClock is checked.
const advanceMockClockDoc = `In test code, a mock clock is available to a function when its body
contains an expression whose type is, or points to, one of the
"mockClocks" types (quartz.Mock by default). Every call in
that function of an "eventually" assertion (Eventually, EventuallyWithT)
from one of the "packages" (testify's require and assert) is flagged.`

func advanceMockClockRule() syntax.Definition {
	info := rule.Info{
		ID: "test-mock-clock-advance", Family: "test", Class: rule.Risk,
		Source:  testsyntax.ConventionSource,
		Summary: "advance an available quartz.Mock clock instead of using Eventually",
	}
	defaults := advanceMockClockSettings{
		MockClocks: []string{quartzPackage + ".Mock"},
		Eventually: []string{eventually, eventuallyWithT},
		Packages:   []string{testifyRequire, testifyAssert},
	}
	return syntax.SimpleRule(info, advanceMockClockDoc, defaults, func(config advanceMockClockSettings) testsyntax.Check {
		return func(pass *analysis.Pass) {
			for _, fn := range testsyntax.FunctionsIn(testCodeFiles(pass)) {
				if mentionsType(pass, fn.Body, config.MockClocks) {
					reportPolling(pass, fn, config)
				}
			}
		}
	})
}

// reportPolling flags the eventually assertions in a function that has a
// mock clock to advance.
func reportPolling(pass *analysis.Pass, fn *ast.FuncDecl, config advanceMockClockSettings) {
	testsyntax.ForEachCall(fn.Body, func(call *ast.CallExpr) {
		callee := testsyntax.CalleeOf(pass.TypesInfo, call)
		if callee != nil && slices.Contains(config.Eventually, callee.Name()) && slices.Contains(config.Packages, testsyntax.PackageOf(callee)) {
			pass.Reportf(call.Pos(), "advance the mock clock instead of polling with %s", callee.Name())
		}
	})
}

// mentionsType reports whether an expression under root has, or points to,
// one of the named types.
func mentionsType(pass *analysis.Pass, root ast.Node, names []string) bool {
	found := false
	ast.Inspect(root, func(node ast.Node) bool {
		if expr, ok := node.(ast.Expr); ok {
			typ := pass.TypesInfo.TypeOf(expr)
			found = found || slices.ContainsFunc(names, func(name string) bool { return typ != nil && testsyntax.TypeIs(typ, name) })
		}
		return !found
	})
	return found
}

// newTimer names the function, and the clock method, that makes a timer.
const newTimer = "NewTimer"

type maxWaitSettings struct {
	// Max is the longest wait a test may ask for.
	Max duration `json:"max"`
	// Functions name the calls whose duration arguments are waits.
	Functions []string `json:"functions"`
	// Virtual are the import paths of packages whose waits run on a clock
	// of their own, such as a Temporal workflow's, so the test does not
	// spend them.
	Virtual []string `json:"virtual"`
	// Clusters are the import paths of harnesses that run an in-process
	// cluster: a test file importing one is an integration test.
	Clusters []string `json:"clusters"`
	// Packages are the globs over module-relative package paths the rule
	// checks.
	Packages []rule.Glob `json:"packages"`
}

// integrationBuildTag marks integration tests, which the bound for unit
// tests does not cover.
const integrationBuildTag = "integration"

// synctestTest runs a function in a bubble whose clock is virtual.
const synctestTest = "testing/synctest.Test"

// maxWaitDoc explains how maxWait is checked.
const maxWaitDoc = `In the packages whose module-relative paths match the "packages" globs (all by
default), in test code other than integration tests, flags a constant time.Duration argument longer than
"max" (3m by default) passed to a call named in "functions" (Eventually,
EventuallyWithT, Never, WithTimeout, After, AfterFunc, NewTimer, NewTicker,
Sleep and Tick by default). Durations computed at run time are not checked.
A context timeout is not a wait when nothing waits on the context: every
use of the variable holding it reads its Deadline or Err, or passes it to a
call whose resulting context is, in turn, only read that way (up to three
levels), as tests of deadline arithmetic do. Waits that take no real time
are not flagged: calls of functions in the
"virtual" packages (go.temporal.io/sdk/workflow by default, whose Sleep and
NewTimer run on workflow time), and calls inside a synctest.Test bubble,
whose clock is virtual. The bound is for unit tests: integration tests, the
convention's cluster-level tier, are files that build only with the
integration tag or that import a "clusters" harness running an in-process
cluster (Temporal's tests/testcore by default).`

func maxWaitRule() syntax.Definition {
	info := rule.Info{
		ID: "test-max-wait", Family: "test", Class: rule.Risk,
		Source:  testsyntax.ConventionSource,
		Summary: "every unit test finishes within a bound, 3 minutes by default",
	}
	defaults := maxWaitSettings{
		Max: duration(defaultMaxWait),
		Functions: []string{
			eventually, eventuallyWithT, "Never", "WithTimeout",
			"After", "AfterFunc", newTimer, "NewTicker", "Sleep", "Tick",
		},
		Virtual:  []string{"go.temporal.io/sdk/workflow"},
		Clusters: []string{"go.temporal.io/server/tests/testcore"},
		Packages: testsyntax.EveryPackage(),
	}
	return syntax.SimpleRule(info, maxWaitDoc, defaults, func(config maxWaitSettings) testsyntax.Check {
		return func(pass *analysis.Pass) {
			if !testsyntax.InScope(pass, config.Packages) {
				return
			}
			for _, source := range testCodeFiles(pass) {
				if !testsyntax.RequiresTag(source.File, integrationBuildTag) && !testsyntax.ImportsAny(source.File, config.Clusters) {
					reportFileWaits(pass, source.File, config)
				}
			}
		}
	})
}

// reportFileWaits flags the long waits a test file asks for, skipping
// waits on virtual clocks.
func reportFileWaits(pass *analysis.Pass, file *ast.File, config maxWaitSettings) {
	contexts := contextTargets(pass, file)
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		var callee types.Object
		if fn := testsyntax.CalleeOf(pass.TypesInfo, call); fn != nil {
			callee = fn
		}
		if testsyntax.Qualified(callee) == synctestTest {
			return false
		}
		if slices.Contains(config.Functions, syntax.CalleeName(call)) && !slices.Contains(config.Virtual, testsyntax.PackageOf(callee)) &&
			!onlyReadsDeadline(pass, file, contexts, contexts[call], deadlineDepth) {
			reportLongWaits(pass, call, time.Duration(config.Max))
		}
		return true
	})
}

// contextTargets maps each call in the file that is assigned to variables,
// and whose first result is a context.Context, to the variable holding
// that context.
func contextTargets(pass *analysis.Pass, file *ast.File) map[*ast.CallExpr]types.Object {
	targets := map[*ast.CallExpr]types.Object{}
	ast.Inspect(file, func(node ast.Node) bool {
		assign, ok := node.(*ast.AssignStmt)
		if !ok || len(assign.Rhs) != 1 {
			return true
		}
		call, isCall := assign.Rhs[0].(*ast.CallExpr)
		ident, isIdent := assign.Lhs[0].(*ast.Ident)
		if isCall && isIdent {
			if obj := pass.TypesInfo.ObjectOf(ident); obj != nil && testsyntax.TypeIs(obj.Type(), contextType) {
				targets[call] = obj
			}
		}
		return true
	})
	return targets
}

// contextType is context.Context.
const contextType = "context.Context"

// deadlineDepth is how many contexts derived from one another
// onlyReadsDeadline follows.
const deadlineDepth = 3

// contextReads are the context methods that read it without waiting.
func contextReads() []string { return []string{"Deadline", "Err"} }

// onlyReadsDeadline reports whether the context held by obj is never
// waited on: every use reads its Deadline or Err, or passes it to a call
// that derives a context which, in turn, is only read. A test of deadline
// arithmetic builds such a context with a long timeout and never spends
// it.
func onlyReadsDeadline(pass *analysis.Pass, file *ast.File, contexts map[*ast.CallExpr]types.Object, obj types.Object, depth int) bool {
	if obj == nil || depth == 0 {
		return false
	}
	only, used := true, false
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.SelectorExpr:
			if isUse(pass, node.X, obj) {
				used = true
				only = only && slices.Contains(contextReads(), node.Sel.Name)
				return false
			}
		case *ast.CallExpr:
			if slices.ContainsFunc(node.Args, func(arg ast.Expr) bool { return isUse(pass, arg, obj) }) {
				used = true
				only = only && onlyReadsDeadline(pass, file, contexts, contexts[node], depth-1)
				return false
			}
		case *ast.Ident:
			only = only && pass.TypesInfo.Uses[node] != obj
		}
		return only
	})
	return only && used
}

// isUse reports whether expr is an identifier that uses obj.
func isUse(pass *analysis.Pass, expr ast.Expr, obj types.Object) bool {
	ident, ok := expr.(*ast.Ident)
	return ok && pass.TypesInfo.Uses[ident] == obj
}

// reportLongWaits flags the constant durations longer than limit passed to
// a waiting call.
func reportLongWaits(pass *analysis.Pass, call *ast.CallExpr, limit time.Duration) {
	for _, arg := range call.Args {
		value := pass.TypesInfo.Types[arg]
		if value.Value == nil || !testsyntax.TypeIs(value.Type, timeDuration) {
			continue
		}
		if wait, _ := constant.Int64Val(value.Value); time.Duration(wait) > limit {
			pass.Reportf(arg.Pos(), "waits %v, longer than the %v a unit test may take", time.Duration(wait), limit)
		}
	}
}
