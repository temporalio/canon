package conventions

import (
	"github.com/temporalio/lintx/internal/rule"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

const (
	// semaphoreWeighted is the weighted semaphore of golang.org/x/sync.
	semaphoreWeighted = "golang.org/x/sync/semaphore.Weighted"
	lifecycleCtx      = "lifecycleCtx"
	// lifecycleCancel is the conventional name of the function that cancels
	// a component's lifecycleCtx.
	lifecycleCancel = "lifecycleCancel"
)

// poolSettings names the bounded goroutine pool. No pool is known until
// Package is set.
type poolSettings struct {
	// Package is the import path of the pool's package.
	Package string `json:"package"`
	// Type is the pool type's name.
	Type string `json:"type"`
	// Submit is the name of the method that starts work on the pool.
	Submit string `json:"submit"`
	// Constructor is the name of the function that creates a pool.
	Constructor string `json:"constructor"`
}

func defaultPool() *poolSettings {
	return &poolSettings{
		Type:        "Pool",
		Submit:      "Submit",
		Constructor: "NewPool",
	}
}

func (p *poolSettings) submitPath() string {
	return qualified(p.Package, p.Type, p.Submit)
}

func (p *poolSettings) constructorPath() string {
	return qualified(p.Package, p.Constructor)
}

func goroutineRules() []goRule {
	return []goRule{
		goroutineLifecycleCtxRule(),
		goroutineOwnerHasLifecycleRule(),
		lifecycleConstructorCtxRule(),
		noBareGoRule(),
		goroPoolArgumentsRule(),
	}
}

// goroutineLifecycleCtxRule describes the rule that a goroutine owned by a lifecycle component receives its lifecycleCtx.
func goroutineLifecycleCtxRule() goRule {
	ctxPool := defaultPool()
	return goRule{
		info: rule.Info{ID: "goroutine-lifecycle-ctx", Source: conventionSource, Class: rule.Risk, Family: "concurrency", Summary: "a goroutine owned by a lifecycle component receives its lifecycleCtx"},
		doc: "In a method whose receiver has a lifecycleCtx field, flags a go statement or pool Submit call " +
			"that mentions neither lifecycleCtx nor a variable the method derives from it, unless the function " +
			"it starts is declared in the package and its body uses lifecycleCtx or calls lifecycleCancel (it " +
			"reaches the context through the component, or is the shutdown itself), or it starts after an " +
			"earlier statement of an enclosing block called lifecycleCancel (shutdown work, after the " +
			"lifecycle ended). Settings: the pool's package, type and Submit method; with no package set, " +
			"only go statements start goroutines.",
		options: ctxPool,
		flags:   []string{"package", "type", "submit"},
		check:   func(pass *analysis.Pass) { checkGoroutineContext(pass, ctxPool) },
	}
}

// goroutineOwnerHasLifecycleRule describes the rule that a type that starts goroutines holds a lifecycleCtx.
func goroutineOwnerHasLifecycleRule() goRule {
	ownerPool := defaultPool()
	return goRule{
		info: rule.Info{ID: "goroutine-owner-has-lifecycle", Source: conventionSource, Class: rule.Risk, Family: "concurrency", Summary: "a type that starts goroutines holds a lifecycleCtx"},
		doc: "Flags a go statement or pool Submit call in a method whose receiver has no lifecycleCtx field " +
			"and is a component with a defined lifecycle, the convention's subject: its method set has a Start, " +
			"Stop, Close or Shutdown method, or it holds a context.Context. Not flagged: a goroutine the " +
			"function joins before it returns (it waits on a sync.WaitGroup after starting it, in the same " +
			"function rather than in a goroutine or callback of its own), which is part of the call, as a " +
			"request handler's fan-out is; and a goroutine given a component's lifecycle context under " +
			"another name, where the go statement or the function it starts (declared in the package) selects " +
			"a context.Context field of a struct, such as the component's tqCtx or its owner's, or where the go " +
			"statement mentions a context the method made with a context.With* function while storing its " +
			"cancel function in a field (`ctx, s.lifecycleCancel = context.WithCancel(ctx)`), or a variable " +
			"derived from one. Test suites, " +
			"types whose method set has T() *testing.T, are not components and are not flagged.",
		options: ownerPool,
		flags:   []string{"package", "type", "submit"},
		check:   func(pass *analysis.Pass) { checkGoroutineOwner(pass, ownerPool) },
	}
}

// lifecycleConstructorCtxRule describes the rule that a lifecycle component's constructor takes lifecycleCtx context.Context first.
func lifecycleConstructorCtxRule() goRule {
	return goRule{
		info:  rule.Info{ID: "lifecycle-constructor-ctx", Source: conventionSource, Class: rule.Design, Family: "context", Summary: "a lifecycle component's constructor takes lifecycleCtx context.Context first"},
		doc:   "Flags a New* function returning a struct with a lifecycleCtx field whose first parameter is not lifecycleCtx context.Context.",
		check: checkLifecycleConstructor,
	}
}

// noBareGoRule describes the rule that goroutines are not created without bound; use the bounded goroutine pool.
func noBareGoRule() goRule {
	return goRule{
		info: rule.Info{ID: "no-bare-go", Source: conventionSource, Class: rule.Risk, Family: "concurrency", Summary: "no unbounded goroutine creation; use the bounded goroutine pool"},
		doc: "Flags a go statement, outside test files and test-support packages (those whose non-test " +
			"files import testing, gomock or testify), inside the body of a for or range loop of the same " +
			"function: one goroutine per iteration is unbounded creation. Not flagged: a goroutine started " +
			"once, such as a component's run loop; a loop that runs a count fixed before it starts (`for " +
			"range n`, or `for i := 0; i < n; i++`, n an integer not len(...)), which starts a fixed set of " +
			"workers; a go statement after a golang.org/x/sync/semaphore.Weighted Acquire or TryAcquire " +
			"in the loop body, which bounds it; and a tracked worker, whose context the loop body derives " +
			"with a context.With* function and whose cancel function it stores in a map or slice element: " +
			"a managed set of long-lived goroutines, one per key of a target set, not one per work " +
			"item (as goro.KeyedSet runs).",
		check: checkBareGo,
	}
}

// goroPoolArgumentsRule describes the rule that a goroutine pool's constructor gets a bounded concurrency, a constant name and a metrics handler.
func goroPoolArgumentsRule() goRule {
	argsPool := defaultPool()
	return goRule{
		info: rule.Info{ID: "goroutine-pool-arguments", Source: conventionSource, Class: rule.Risk, Family: "concurrency", Summary: "a goroutine pool's constructor gets a bounded concurrency, a constant name and a metrics handler"},
		doc: "Flags a pool constructor call whose concurrency is a constant below 1, whose name is not a " +
			"constant, or whose metrics handler is nil. Settings: the pool's package and constructor; with no " +
			"package set, it checks nothing.",
		options: argsPool,
		flags:   []string{"package", "constructor"},
		check:   func(pass *analysis.Pass) { checkPoolArguments(pass, argsPool) },
	}
}

// goroutineStarts returns the go statements and pool Submit calls in fn.
func goroutineStarts(pass *analysis.Pass, fn *ast.FuncDecl, pool *poolSettings) []ast.Node {
	var starts []ast.Node
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.GoStmt:
			starts = append(starts, node)
		case *ast.CallExpr:
			if callee := calleeFunc(pass, node); callee != nil && pool.Package != "" && funcPath(callee) == pool.submitPath() {
				starts = append(starts, node)
			}
		}
		return true
	})
	return starts
}

// derivedFrom returns the variables fn assigns from expressions that
// mention lifecycleCtx or another such variable.
func derivedFrom(pass *analysis.Pass, fn *ast.FuncDecl) map[types.Object]bool {
	derived := map[types.Object]bool{}
	tainted := func(ident *ast.Ident) bool {
		return ident.Name == lifecycleCtx || derived[pass.TypesInfo.Uses[ident]]
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for _, rhs := range assign.Rhs {
			if !mentions(rhs, tainted) {
				continue
			}
			for _, lhs := range assign.Lhs {
				if ident, ok := lhs.(*ast.Ident); ok {
					derived[pass.TypesInfo.ObjectOf(ident)] = true
				}
			}
		}
		return true
	})
	return derived
}

func checkGoroutineContext(pass *analysis.Pass, pool *poolSettings) {
	files := syntax.Handwritten(pass.Files)
	bodies := syntax.FunctionBodies(pass.TypesInfo, files)
	for _, fn := range syntax.FuncDecls(files) {
		if !hasField(receiverType(pass, fn), lifecycleCtx) {
			continue
		}
		derived := derivedFrom(pass, fn)
		shutdown := startedAfterCancel(fn.Body)
		for _, start := range goroutineStarts(pass, fn, pool) {
			receives := mentions(start, func(ident *ast.Ident) bool {
				return ident.Name == lifecycleCtx || derived[pass.TypesInfo.Uses[ident]]
			})
			if !receives && !shutdown[start] && !usesLifecycle(startedBody(pass, bodies, start)) {
				pass.Reportf(start.Pos(), "goroutine does not receive the component's lifecycleCtx")
			}
		}
	}
}

// startedBody returns the body of the function a goroutine start runs, when
// it is declared in the package, or nil.
func startedBody(pass *analysis.Pass, bodies map[types.Object]*ast.BlockStmt, start ast.Node) *ast.BlockStmt {
	if stmt, ok := start.(*ast.GoStmt); ok {
		return syntax.GoroutineBody(pass.TypesInfo, bodies, stmt)
	}
	// A pool Submit call: the function submitted is its argument.
	call, _ := start.(*ast.CallExpr)
	return syntax.GoroutineBody(pass.TypesInfo, bodies, &ast.GoStmt{Call: &ast.CallExpr{Fun: call.Args[0]}})
}

// usesLifecycle reports whether body uses lifecycleCtx or calls
// lifecycleCancel.
func usesLifecycle(body *ast.BlockStmt) bool {
	return body != nil && mentions(body, func(ident *ast.Ident) bool {
		return ident.Name == lifecycleCtx || ident.Name == lifecycleCancel
	})
}

// isCancelCall reports whether stmt is a call of lifecycleCancel.
func isCancelCall(stmt ast.Stmt) bool {
	expr, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := expr.X.(*ast.CallExpr)
	return ok && syntax.CalleeName(call) == lifecycleCancel
}

// startedAfterCancel returns the goroutine starts in body that follow a
// lifecycleCancel() call made by an earlier statement of an enclosing block
// of the same function: they run after the lifecycle has ended.
func startedAfterCancel(body *ast.BlockStmt) map[ast.Node]bool {
	after := map[ast.Node]bool{}
	var visit func(node ast.Node, cancelled bool)
	visitList := func(list []ast.Stmt, cancelled bool) {
		for _, stmt := range list {
			visit(stmt, cancelled)
			cancelled = cancelled || isCancelCall(stmt)
		}
	}
	visit = func(node ast.Node, cancelled bool) {
		ast.Inspect(node, func(n ast.Node) bool {
			switch typed := n.(type) {
			case *ast.BlockStmt:
				visitList(typed.List, cancelled)
				return false
			case *ast.CaseClause:
				visitList(typed.Body, cancelled)
				return false
			case *ast.CommClause:
				visitList(typed.Body, cancelled)
				return false
			case *ast.FuncLit:
				visit(typed.Body, false)
				return false
			case *ast.GoStmt:
				after[typed] = cancelled
			}
			return true
		})
	}
	visit(body, false)
	return after
}

func checkGoroutineOwner(pass *analysis.Pass, pool *poolSettings) {
	files := syntax.Handwritten(pass.Files)
	bodies := syntax.FunctionBodies(pass.TypesInfo, files)
	for _, fn := range syntax.FuncDecls(files) {
		receiver := receiverType(pass, fn)
		if receiver == nil || hasField(receiver, lifecycleCtx) || isTestSuite(receiver) || !hasLifecycle(receiver) {
			continue
		}
		cancellable := deriveFrom(pass, fn.Body, cancelledByComponent(pass, fn.Body))
		// Storing the cancel function in a field derives the receiver from
		// the context, but the receiver is not the context.
		if receiverName(fn) != "" {
			delete(cancellable, pass.TypesInfo.Defs[fn.Recv.List[0].Names[0]])
		}
		for _, start := range goroutineStarts(pass, fn, pool) {
			if joinedBeforeReturn(pass, fn.Body, start) || mentionsStoredContext(pass, start) ||
				mentions(start, func(ident *ast.Ident) bool { return cancellable[pass.TypesInfo.ObjectOf(ident)] }) {
				continue
			}
			if body := startedBody(pass, bodies, start); body != nil && mentionsStoredContext(pass, body) {
				continue
			}
			pass.Reportf(start.Pos(), "%s starts a goroutine but has no lifecycleCtx field", syntax.NamedOf(receiver).Obj().Name())
		}
	}
}

// lifecycleMethods are the methods that start or end a component's
// lifecycle, as Temporal's Start and Stop and io.Closer's Close do.
func lifecycleMethods() []string { return []string{"Start", "Stop", "Close", "Shutdown"} }

// hasLifecycle reports whether t, a method's receiver, is a component with a
// defined lifecycle, the convention's subject: its method set has a Start, Stop,
// Close or Shutdown method, or it holds a context.Context. A utility whose
// goroutine starts on demand and ends by itself has none to give it.
func hasLifecycle(t types.Type) bool {
	named := syntax.NamedOf(t)
	methods := types.NewMethodSet(types.NewPointer(named))
	if slices.ContainsFunc(lifecycleMethods(), func(name string) bool { return methods.Lookup(named.Obj().Pkg(), name) != nil }) {
		return true
	}
	structType := structOf(named)
	if structType == nil {
		return false
	}
	for field := range structType.Fields() {
		if isContext(field.Type()) {
			return true
		}
	}
	return false
}

// mentionsStoredContext reports whether node selects a context.Context field
// of a struct, such as a component's tqCtx or its owner's: a goroutine given
// a component's lifecycle context under another name is cancelled with it.
func mentionsStoredContext(pass *analysis.Pass, node ast.Node) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if selector, ok := n.(*ast.SelectorExpr); ok && isFieldSelection(pass, selector) && isContext(pass.TypesInfo.TypeOf(selector)) {
			found = true
		}
		return !found
	})
	return found
}

// cancelledByComponent returns the contexts body makes with a context.With*
// function while storing their cancel function in a field, as in
// `ctx, s.lifecycleCancel = context.WithCancel(ctx)`: the component's
// lifecycle context, held through its cancel function rather than in a
// lifecycleCtx field.
func cancelledByComponent(pass *analysis.Pass, body *ast.BlockStmt) map[types.Object]bool {
	const pair = 2
	contexts := map[types.Object]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != pair || len(assign.Rhs) != 1 {
			return true
		}
		call, isCall := assign.Rhs[0].(*ast.CallExpr)
		cancel, isSelector := assign.Lhs[1].(*ast.SelectorExpr)
		if !isCall || !isSelector || !isFieldSelection(pass, cancel) || !isContextConstructor(pass, call) {
			return true
		}
		if object := pass.TypesInfo.ObjectOf(rootIdent(assign.Lhs[0])); object != nil {
			contexts[object] = true
		}
		return true
	})
	return contexts
}

// isContextConstructor reports whether call calls one of the context
// package's With functions, such as WithCancel or WithTimeout.
func isContextConstructor(pass *analysis.Pass, call *ast.CallExpr) bool {
	callee := calleeFunc(pass, call)
	return callee != nil && callee.Pkg() != nil && callee.Pkg().Path() == contextPackage && strings.HasPrefix(callee.Name(), "With")
}

// joinedBeforeReturn reports whether the function waits, after start and in
// the same function (not in a goroutine or callback of its own), on a
// sync.WaitGroup: the goroutine is part of the call, joined before it
// returns, as a request handler's fan-out is, not work of the component's
// lifecycle.
func joinedBeforeReturn(pass *analysis.Pass, body *ast.BlockStmt, start ast.Node) bool {
	scope := innermostLiteral(body, start.Pos())
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || call.Pos() < start.End() {
			return !found
		}
		callee := calleeFunc(pass, call)
		found = found || callee != nil && funcPath(callee) == "sync.WaitGroup.Wait" && innermostLiteral(body, call.Pos()) == scope
		return !found
	})
	return found
}

// innermostLiteral returns the innermost function literal in body that
// contains pos, or nil when pos is in body's own function.
func innermostLiteral(body *ast.BlockStmt, pos token.Pos) *ast.FuncLit {
	var innermost *ast.FuncLit
	ast.Inspect(body, func(n ast.Node) bool {
		literal, ok := n.(*ast.FuncLit)
		if ok && literal.Pos() <= pos && pos < literal.End() {
			innermost = literal
		}
		return true
	})
	return innermost
}

// isTestSuite reports whether t is a test suite: its method set, through a
// pointer, has T() *testing.T, as a testify suite's does.
func isTestSuite(t types.Type) bool {
	// t is a method's receiver, so always a named type or a pointer to one.
	selection := types.NewMethodSet(types.NewPointer(syntax.NamedOf(t))).Lookup(nil, "T")
	if selection == nil {
		return false
	}
	signature, _ := selection.Type().(*types.Signature)
	if signature.Params().Len() != 0 || signature.Results().Len() != 1 {
		return false
	}
	result := syntax.NamedOf(signature.Results().At(0).Type())
	return result != nil && result.Obj().Pkg() != nil && result.Obj().Pkg().Path() == "testing" && result.Obj().Name() == "T"
}

func checkLifecycleConstructor(pass *analysis.Pass) {
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		if fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "New") {
			continue
		}
		returned := results(pass, fn)
		if len(returned) == 0 || !hasField(returned[0], lifecycleCtx) {
			continue
		}
		if !takesLifecycleContext(pass, fn) {
			pass.Reportf(fn.Name.Pos(), "%s must take lifecycleCtx context.Context as its first parameter", fn.Name.Name)
		}
	}
}

func takesLifecycleContext(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	params := fn.Type.Params.List
	if len(params) == 0 || len(params[0].Names) == 0 || params[0].Names[0].Name != lifecycleCtx {
		return false
	}
	return isContext(pass.TypesInfo.TypeOf(params[0].Type))
}

func checkBareGo(pass *analysis.Pass) {
	if isTestSupport(pass) {
		return
	}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		reportLoopGo(pass, file)
	}
}

// startsWorkers reports whether a loop runs a count of times fixed before
// it starts, not once per work item: `for range n` or `for i := 0; i < n;
// i++` where n is not len(...). Its go statements start a fixed set of
// workers, which is what a bounded pool is.
func startsWorkers(pass *analysis.Pass, loop ast.Stmt) bool {
	var bound ast.Expr
	switch typed := loop.(type) {
	case *ast.RangeStmt:
		bound = typed.X
	case *ast.ForStmt:
		cond, ok := typed.Cond.(*ast.BinaryExpr)
		if !ok || cond.Op != token.LSS && cond.Op != token.LEQ {
			return false
		}
		bound = cond.Y
	}
	basic, ok := pass.TypesInfo.TypeOf(bound).Underlying().(*types.Basic)
	if !ok || basic.Info()&types.IsInteger == 0 {
		return false
	}
	call, isCall := ast.Unparen(bound).(*ast.CallExpr)
	return !isCall || !isBuiltin(pass, call, "len")
}

// semaphoreAcquires returns the positions of the calls in body, not in
// function literals declared in it, that acquire a
// golang.org/x/sync/semaphore.Weighted.
func semaphoreAcquires(pass *analysis.Pass, body *ast.BlockStmt) []token.Pos {
	var acquires []token.Pos
	ast.Inspect(body, func(n ast.Node) bool {
		switch typed := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			callee := calleeFunc(pass, typed)
			if callee != nil && slices.Contains([]string{semaphoreWeighted + ".Acquire", semaphoreWeighted + ".TryAcquire"}, funcPath(callee)) {
				acquires = append(acquires, typed.Pos())
			}
		}
		return true
	})
	return acquires
}

// reportLoopGo reports the go statements under node, which is outside any
// loop of its function, that run once per iteration of a loop of their own
// function.
func reportLoopGo(pass *analysis.Pass, node ast.Node) {
	ast.Inspect(node, func(n ast.Node) bool {
		switch typed := n.(type) {
		case *ast.FuncLit:
			reportLoopGo(pass, typed.Body)
			return false
		case *ast.ForStmt:
			reportLoopBody(pass, typed, typed.Body)
			return false
		case *ast.RangeStmt:
			reportLoopBody(pass, typed, typed.Body)
			return false
		}
		return true
	})
}

// reportLoopBody reports the go statements of a loop's body, unless the
// loop starts a fixed set of workers.
func reportLoopBody(pass *analysis.Pass, loop ast.Stmt, body *ast.BlockStmt) {
	if startsWorkers(pass, loop) {
		reportLoopGo(pass, body)
		return
	}
	reportGoInLoop(pass, body)
}

// reportGoInLoop reports the go statements of a loop body, not those of
// function literals declared in it, whose bodies start outside any loop, nor
// those after a semaphore acquisition in the body, which bounds them.
func reportGoInLoop(pass *analysis.Pass, body *ast.BlockStmt) {
	acquires := semaphoreAcquires(pass, body)
	ast.Inspect(body, func(n ast.Node) bool {
		switch typed := n.(type) {
		case *ast.FuncLit:
			reportLoopGo(pass, typed.Body)
			return false
		case *ast.GoStmt:
			if slices.ContainsFunc(acquires, func(pos token.Pos) bool { return pos < typed.Pos() }) ||
				isTrackedWorker(pass, body, typed) {
				return true
			}
			pass.Reportf(typed.Pos(), "go statement in a loop starts unbounded goroutines; submit the work to a bounded goroutine pool")
		}
		return true
	})
}

// isTrackedWorker reports whether the go statement starts a worker whose
// lifecycle the code tracks one by one: the loop body derives a context with
// a cancel function (context.WithCancel and the like), keeps the cancel
// function in a map or slice element for later, and passes the
// context to the goroutine. Such goroutines are a managed set, reconciled
// against a target such as a set of keys, not one per work item.
func isTrackedWorker(pass *analysis.Pass, body *ast.BlockStmt, goStmt *ast.GoStmt) bool {
	// derived is the number of results of a context.With* function that
	// returns a cancel function: the context and the function.
	const derived = 2
	contexts := map[types.Object]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != derived || len(assign.Rhs) != 1 {
			return true
		}
		call, isCall := ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
		ctx, ctxIsIdent := assign.Lhs[0].(*ast.Ident)
		cancel, cancelIsIdent := assign.Lhs[1].(*ast.Ident)
		if !isCall || !ctxIsIdent || !cancelIsIdent {
			return true
		}
		if !isContextConstructor(pass, call) {
			return true
		}
		if storesForLater(pass, body, pass.TypesInfo.ObjectOf(cancel)) {
			contexts[pass.TypesInfo.ObjectOf(ctx)] = true
		}
		return true
	})
	return slices.ContainsFunc(goStmt.Call.Args, func(arg ast.Expr) bool { return namesOneOf(pass, arg, contexts) })
}

// storesForLater reports whether a statement of body assigns value to an
// element of a map or slice, where each iteration's value outlives the
// iteration. A field holds only the last one.
func storesForLater(pass *analysis.Pass, body *ast.BlockStmt, value types.Object) bool {
	return slices.ContainsFunc(body.List, func(stmt ast.Stmt) bool {
		assign, ok := stmt.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != len(assign.Rhs) {
			return false
		}
		for i, rhs := range assign.Rhs {
			if _, isElement := assign.Lhs[i].(*ast.IndexExpr); isElement && namesOneOf(pass, rhs, map[types.Object]bool{value: true}) {
				return true
			}
		}
		return false
	})
}

func checkPoolArguments(pass *analysis.Pass, pool *poolSettings) {
	if pool.Package == "" {
		return
	}
	const (
		concurrencyArg = iota
		nameArg
		metricsArg
		argumentCount
	)
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) < argumentCount {
				return true
			}
			if callee := calleeFunc(pass, call); callee == nil || funcPath(callee) != pool.constructorPath() {
				return true
			}
			if value := pass.TypesInfo.Types[call.Args[concurrencyArg]].Value; value != nil && constant.Sign(value) < 1 {
				pass.Reportf(call.Args[concurrencyArg].Pos(), "pool concurrency must be at least 1")
			}
			if pass.TypesInfo.Types[call.Args[nameArg]].Value == nil {
				pass.Reportf(call.Args[nameArg].Pos(), "pool name must be a constant")
			}
			if isNilIdent(pass, call.Args[metricsArg]) {
				pass.Reportf(call.Args[metricsArg].Pos(), "pool needs a metrics handler, not nil")
			}
			return true
		})
	}
}
