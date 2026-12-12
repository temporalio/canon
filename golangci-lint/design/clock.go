package design

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
	"github.com/temporalio/lintx/internal/testsyntax"
)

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

func clockInjectedRule() syntax.Definition {
	info := rule.Info{
		ID: "time-clock-injected", Family: "time", Class: rule.Design,
		Source:  timeConventionSource,
		Summary: "production code takes time from an injected clock, such as a quartz.Clock",
	}
	doc := clockInjectedDoc
	names := []string{"Now", "Since", "Until", "After", "Tick", newTimer, "NewTicker", "AfterFunc", "Sleep"}
	functions := make([]string, 0, len(names))
	for _, name := range names {
		functions = append(functions, "time"+dot+name)
	}
	defaults := clockInjectedSettings{Functions: functions, TestImports: testOnlyImports(), Packages: testsyntax.EveryPackage()}
	return syntax.SimpleRule(info, doc, defaults, func(config clockInjectedSettings) timeCheck {
		return func(pass *analysis.Pass) {
			if !testsyntax.InScope(pass, config.Packages) {
				return
			}
			for _, source := range testsyntax.SourceFiles(pass) {
				if source.TestCode() || testsyntax.ImportsAny(source.File, config.TestImports) {
					continue
				}
				for _, fn := range testsyntax.FunctionsIn([]testsyntax.SourceFile{source}) {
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
	testsyntax.ForEachUse(pass, fn.Body, functions, func(ident *ast.Ident, name string) {
		if !exempt[ident] && !testsyntax.IsMethod(pass.TypesInfo.Uses[ident]) {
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
			found = isSelector && testsyntax.IsMethod(pass.TypesInfo.Uses[selector.Sel]) && isClock(pass.TypesInfo.TypeOf(selector.X))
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
		signature.Results().Len() == 1 && testsyntax.TypeIs(signature.Results().At(0).Type(), timeTime)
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
	testsyntax.ForEachCall(body, uses.noteCall)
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
		setIfObject(u.deadlines, timeObjectOf(u.pass, assign.Lhs[0]), true)
	}
	for i, rhs := range assign.Rhs {
		if now, ok := nowCall(u.pass, rhs); ok {
			setIfObject(u.nowVars, timeObjectOf(u.pass, assign.Lhs[i]), now)
		}
	}
	return true
}

// noteCall records a call that computes with a deadline.
func (u *deadlineUses) noteCall(call *ast.CallExpr) {
	callee := testsyntax.CalleeOf(u.pass.TypesInfo, call)
	if callee == nil || len(call.Args) != 1 {
		return
	}
	switch name := testsyntax.Qualified(callee); {
	case (name == "time.Until" || name == "time.Since") && u.deadlines[timeObjectOf(u.pass, call.Args[0])]:
		u.exempt[calleeIdent(call)] = true
	case name == "time.Sub" && testsyntax.IsMethod(callee) && u.onDeadline(call):
		if now, ok := nowCall(u.pass, call.Args[0]); ok {
			u.exempt[now] = true
		}
		u.subtracted[timeObjectOf(u.pass, call.Args[0])]++
	}
}

// onDeadline reports whether a method call's receiver holds a deadline.
func (u *deadlineUses) onDeadline(call *ast.CallExpr) bool {
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	return ok && u.deadlines[timeObjectOf(u.pass, selector.X)]
}

// deadlineResults is the number of results of Deadline(): the time, and
// whether there is one.
const deadlineResults = 2

// isDeadlineCall reports whether call invokes a method Deadline() (time.Time,
// bool), as context.Context's is.
func isDeadlineCall(pass *analysis.Pass, call *ast.CallExpr) bool {
	callee := testsyntax.CalleeOf(pass.TypesInfo, call)
	if callee == nil || callee.Name() != "Deadline" || !testsyntax.IsMethod(callee) {
		return false
	}
	results := callee.Signature().Results()
	return results.Len() == deadlineResults && testsyntax.TypeIs(results.At(0).Type(), timeTime)
}

// nowCall returns the identifier naming time.Now in expr when expr is
// time.Now(), or a method called on it, such as time.Now().UTC().
func nowCall(pass *analysis.Pass, expr ast.Expr) (*ast.Ident, bool) {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	if callee := testsyntax.CalleeOf(pass.TypesInfo, call); callee != nil && testsyntax.Qualified(callee) == "time.Now" {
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
func timeObjectOf(pass *analysis.Pass, expr ast.Expr) types.Object {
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
