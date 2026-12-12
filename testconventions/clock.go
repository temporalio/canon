package testconventions

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"time"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// The packages that provide clocks.
const (
	quartzPackage = "github.com/coder/quartz"
	timeDuration  = "time.Duration"
)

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

func advanceMockClockRule() entry {
	info := rule.Info{
		ID: "advance-mock-clock", Class: rule.Risk, Family: "testing",
		Source:  conventionSource,
		Summary: "advance an available quartz.Mock clock instead of using Eventually",
	}
	defaults := advanceMockClockSettings{
		MockClocks: []string{quartzPackage + ".Mock"},
		Eventually: []string{eventually, eventuallyWithT},
		Packages:   []string{testifyRequire, testifyAssert},
	}
	return simpleRule(info, advanceMockClockDoc, defaults, func(config advanceMockClockSettings) check {
		return func(pass *analysis.Pass) {
			for _, fn := range functionsIn(testCodeFiles(pass)) {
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
	forEachCall(fn.Body, func(call *ast.CallExpr) {
		callee := calleeOf(pass.TypesInfo, call)
		if callee != nil && slices.Contains(config.Eventually, callee.Name()) && slices.Contains(config.Packages, packageOf(callee)) {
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
			found = found || slices.ContainsFunc(names, func(name string) bool { return typ != nil && typeIs(typ, name) })
		}
		return !found
	})
	return found
}

type clockInjectedSettings struct {
	// Functions are the time functions production code must not call,
	// written "path.Name".
	Functions []string `json:"functions"`
	// TestImports are the import path prefixes of packages only test code
	// imports: a file importing one is test code.
	TestImports []string `json:"testImports"`
	// Packages are the globs over module-relative package paths the rule
	// checks.
	Packages []rule.Glob `json:"packages"`
}

// clockInjectedDoc explains how clockInjected is checked.
const clockInjectedDoc = `Code takes time from a github.com/coder/quartz.Clock, so that tests
control it. A component that already takes or holds a time source,
yet calls the real clock or its timers, cannot be driven by the mock it was
built for. So, in the packages whose module-relative paths match the
"packages" globs (all by default), outside _test.go and test_dep files and
files importing a "testImports" package (testing and testify by default),
which are test code, flags a use (call or function value)
of the package functions the "functions" setting lists (by default
time.Now, Since, Until, After, Tick, NewTimer, NewTicker, AfterFunc and
Sleep) in a function that holds a clock: a method whose receiver's struct
has a field that is one, a function with a parameter that is one, or a
function that calls a method of one, as a function telling time with a
time source it built does. A clock tells time and makes timers: its method
set has Now() time.Time and NewTimer, as quartz.Clock and Temporal's
clock.TimeSource do (a type with only a Now method, such as a workflow's
mutable state, is not one). Not flagged:
functions with no clock, whose real time (most often a latency measured for
a metric) no test asked to control; methods with the same names, such as
time.Time.After; and arithmetic on a context's deadline, which the context
package set from the real clock: time.Until or time.Since of a Deadline()
result, and time.Now() passed to that result's Sub, directly or through a
variable used only that way.`

func clockInjectedRule() entry {
	info := rule.Info{
		ID: "clock-injected", Class: rule.Design, Family: "time",
		Source:  conventionSource,
		Summary: "production code takes time from an injected clock, such as a quartz.Clock",
	}
	doc := clockInjectedDoc
	names := []string{"Now", "Since", "Until", "After", "Tick", newTimer, "NewTicker", "AfterFunc", "Sleep"}
	functions := make([]string, 0, len(names))
	for _, name := range names {
		functions = append(functions, "time"+dot+name)
	}
	defaults := clockInjectedSettings{Functions: functions, TestImports: testOnlyImports(), Packages: everyPackage()}
	return simpleRule(info, doc, defaults, func(config clockInjectedSettings) check {
		return func(pass *analysis.Pass) {
			if !inScope(pass, config.Packages) {
				return
			}
			for _, source := range sourceFiles(pass) {
				if source.testCode() || importsAny(source.file, config.TestImports) {
					continue
				}
				for _, fn := range functionsIn([]sourceFile{source}) {
					if holdsClock(pass, fn) {
						reportRealClock(pass, fn, config.Functions)
					}
				}
			}
		}
	})
}

// reportRealClock flags the uses of the real clock in a function that holds
// a clock, other than arithmetic on a context's deadline.
func reportRealClock(pass *analysis.Pass, fn *ast.FuncDecl, functions []string) {
	exempt := deadlineArithmetic(pass, fn.Body)
	forEachUse(pass, fn.Body, functions, func(ident *ast.Ident, name string) {
		if !exempt[ident] && !isMethod(pass.TypesInfo.Uses[ident]) {
			pass.Reportf(ident.Pos(), "take time from the injected clock instead of %s", name)
		}
	})
}

// holdsClock reports whether a function takes or holds a clock: its
// receiver's struct has a clock field, a parameter is a clock, or its body
// calls a method of a clock.
func holdsClock(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	if fn.Recv != nil {
		if fields := structOf(receiverType(pass, fn)); fields != nil {
			for field := range fields.Fields() {
				if isClock(field.Type()) {
					return true
				}
			}
		}
	}
	for _, param := range fn.Type.Params.List {
		if isClock(pass.TypesInfo.TypeOf(param.Type)) {
			return true
		}
	}
	found := false
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			selector, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			found = isSelector && isMethod(pass.TypesInfo.Uses[selector.Sel]) && isClock(pass.TypesInfo.TypeOf(selector.X))
		}
		return !found
	})
	return found
}

// receiverType returns the type a method's receiver names, through a
// pointer.
func receiverType(pass *analysis.Pass, fn *ast.FuncDecl) types.Type {
	recv := pass.TypesInfo.TypeOf(fn.Recv.List[0].Type)
	if pointer, ok := recv.(*types.Pointer); ok {
		return pointer.Elem()
	}
	return recv
}

// structOf returns the struct a type has underneath, or nil.
func structOf(t types.Type) *types.Struct {
	fields, _ := t.Underlying().(*types.Struct)
	return fields
}

// isClock reports whether a value of type t, addressable, tells time and
// makes timers: it has the method Now() time.Time, optionally taking
// variadic arguments, as quartz.Clock's Now(tags ...string) does, and a
// NewTimer method.
func isClock(t types.Type) bool {
	now, _, _ := types.LookupFieldOrMethod(t, true, nil, "Now")
	method, ok := now.(*types.Func)
	timer, _, _ := types.LookupFieldOrMethod(t, true, nil, newTimer)
	if _, makesTimers := timer.(*types.Func); !ok || !makesTimers {
		return false
	}
	signature := method.Signature()
	params := signature.Params().Len()
	return (params == 0 || params == 1 && signature.Variadic()) &&
		signature.Results().Len() == 1 && typeIs(signature.Results().At(0).Type(), timeTime)
}

// newTimer names the function, and the clock method, that makes a timer.
const newTimer = "NewTimer"

// timeTime names the time.Time type.
const timeTime = "time.Time"

// deadlineArithmetic returns the identifiers of the time functions under
// body that compute with a context's deadline: time.Until(d) and
// time.Since(d), where d holds the first result of a Deadline() method, and
// time.Now() passed to d.Sub, directly, as a receiver of methods such as
// UTC, or through a variable used only that way.
func deadlineArithmetic(pass *analysis.Pass, body *ast.BlockStmt) map[*ast.Ident]bool {
	uses := &deadlineUses{
		pass:       pass,
		deadlines:  map[types.Object]bool{},
		nowVars:    map[types.Object]*ast.Ident{},
		subtracted: map[types.Object]int{},
		exempt:     map[*ast.Ident]bool{},
	}
	ast.Inspect(body, uses.noteAssign)
	forEachCall(body, uses.noteCall)
	for variable, now := range uses.nowVars {
		if count := uses.subtracted[variable]; count > 0 && count == usesOf(pass, body, variable) {
			uses.exempt[now] = true
		}
	}
	return uses.exempt
}

// deadlineUses gathers what a function does with a context's deadline.
type deadlineUses struct {
	pass *analysis.Pass
	// deadlines holds the variables assigned a Deadline() result.
	deadlines map[types.Object]bool
	// nowVars maps the variables assigned time.Now() to its identifier.
	nowVars map[types.Object]*ast.Ident
	// subtracted counts the times each variable is subtracted from a
	// deadline.
	subtracted map[types.Object]int
	// exempt holds the identifiers of the time functions that compute
	// with a deadline.
	exempt map[*ast.Ident]bool
}

// noteAssign records the variables an assignment gives a deadline or the
// current time.
func (u *deadlineUses) noteAssign(node ast.Node) bool {
	assign, ok := node.(*ast.AssignStmt)
	if !ok {
		return true
	}
	if call, ok := ast.Unparen(assign.Rhs[0]).(*ast.CallExpr); ok && isDeadlineCall(u.pass, call) {
		setIfObject(u.deadlines, objectOf(u.pass, assign.Lhs[0]), true)
	}
	for i, rhs := range assign.Rhs {
		if now, ok := nowCall(u.pass, rhs); ok {
			setIfObject(u.nowVars, objectOf(u.pass, assign.Lhs[i]), now)
		}
	}
	return true
}

// noteCall records a call that computes with a deadline.
func (u *deadlineUses) noteCall(call *ast.CallExpr) {
	callee := calleeOf(u.pass.TypesInfo, call)
	if callee == nil || len(call.Args) != 1 {
		return
	}
	switch name := qualified(callee); {
	case (name == "time.Until" || name == "time.Since") && u.deadlines[objectOf(u.pass, call.Args[0])]:
		u.exempt[calleeIdent(call)] = true
	case name == "time.Sub" && isMethod(callee) && u.onDeadline(call):
		if now, ok := nowCall(u.pass, call.Args[0]); ok {
			u.exempt[now] = true
		}
		u.subtracted[objectOf(u.pass, call.Args[0])]++
	}
}

// onDeadline reports whether a method call's receiver holds a deadline.
func (u *deadlineUses) onDeadline(call *ast.CallExpr) bool {
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	return ok && u.deadlines[objectOf(u.pass, selector.X)]
}

// deadlineResults is the number of results of Deadline(): the time, and
// whether there is one.
const deadlineResults = 2

// isDeadlineCall reports whether call invokes a method Deadline() (time.Time,
// bool), as context.Context's is.
func isDeadlineCall(pass *analysis.Pass, call *ast.CallExpr) bool {
	callee := calleeOf(pass.TypesInfo, call)
	if callee == nil || callee.Name() != "Deadline" || !isMethod(callee) {
		return false
	}
	results := callee.Signature().Results()
	return results.Len() == deadlineResults && typeIs(results.At(0).Type(), timeTime)
}

// nowCall returns the identifier naming time.Now in expr when expr is
// time.Now(), or a method called on it, such as time.Now().UTC().
func nowCall(pass *analysis.Pass, expr ast.Expr) (*ast.Ident, bool) {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	if callee := calleeOf(pass.TypesInfo, call); callee != nil && qualified(callee) == "time.Now" {
		return calleeIdent(call), true
	}
	if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		return nowCall(pass, selector.X)
	}
	return nil, false
}

// setIfObject sets m[object] to value unless object is nil.
func setIfObject[V any](m map[types.Object]V, object types.Object, value V) {
	if object != nil {
		m[object] = value
	}
}

// calleeIdent returns the identifier naming the function a call of a named
// function, such as time.Now() or, dot-imported, Now(), invokes.
func calleeIdent(call *ast.CallExpr) *ast.Ident {
	if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		return selector.Sel
	}
	ident, _ := ast.Unparen(call.Fun).(*ast.Ident)
	return ident
}

// objectOf returns the variable an identifier refers to or defines, or nil.
func objectOf(pass *analysis.Pass, expr ast.Expr) types.Object {
	if ident, ok := ast.Unparen(expr).(*ast.Ident); ok {
		return pass.TypesInfo.ObjectOf(ident)
	}
	return nil
}

// usesOf counts the identifiers under root that refer to object.
func usesOf(pass *analysis.Pass, root ast.Node, object types.Object) int {
	count := 0
	ast.Inspect(root, func(node ast.Node) bool {
		if ident, ok := node.(*ast.Ident); ok && pass.TypesInfo.Uses[ident] == object {
			count++
		}
		return true
	})
	return count
}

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

func maxWaitRule() entry {
	info := rule.Info{
		ID: "test-max-wait", Class: rule.Risk, Family: "testing",
		Source:  conventionSource,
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
		Packages: everyPackage(),
	}
	return simpleRule(info, maxWaitDoc, defaults, func(config maxWaitSettings) check {
		return func(pass *analysis.Pass) {
			if !inScope(pass, config.Packages) {
				return
			}
			for _, source := range testCodeFiles(pass) {
				if !requiresTag(source.file, integrationBuildTag) && !importsAny(source.file, config.Clusters) {
					reportFileWaits(pass, source.file, config)
				}
			}
		}
	})
}

// importsAny reports whether file imports one of the packages, or a
// package inside one.
func importsAny(file *ast.File, packages []string) bool {
	return slices.ContainsFunc(file.Imports, func(spec *ast.ImportSpec) bool {
		return hasPathPrefix(importPath(spec), packages)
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
		if fn := calleeOf(pass.TypesInfo, call); fn != nil {
			callee = fn
		}
		if qualified(callee) == synctestTest {
			return false
		}
		if slices.Contains(config.Functions, syntax.CalleeName(call)) && !slices.Contains(config.Virtual, packageOf(callee)) &&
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
			if obj := pass.TypesInfo.ObjectOf(ident); obj != nil && typeIs(obj.Type(), contextType) {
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
		if value.Value == nil || !typeIs(value.Type, timeDuration) {
			continue
		}
		if wait, _ := constant.Int64Val(value.Value); time.Duration(wait) > limit {
			pass.Reportf(arg.Pos(), "waits %v, longer than the %v a unit test may take", time.Duration(wait), limit)
		}
	}
}
