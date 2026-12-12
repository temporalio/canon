package risk

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syncsyntax"
	"github.com/temporalio/lintx/internal/syntax"
)

// runsForever reports whether the body has a for loop with no condition.
func runsForever(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		if loop, ok := node.(*ast.ForStmt); ok && loop.Cond == nil {
			found = true
		}
		return !found
	})
	return found
}

// signalsCompletion reports whether the body calls a Done method, closes a
// channel, sends on one, or decrements a sync/atomic counter or a
// sync.WaitGroup (Add with a negative constant), which a waiter can poll.
func signalsCompletion(pass *analysis.Pass, body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.SendStmt:
			found = true
		case *ast.CallExpr:
			found = found || isDoneOrClose(pass, node) || decrementsCounter(pass, node)
		}
		return !found
	})
	return found
}

func isDoneOrClose(pass *analysis.Pass, call *ast.CallExpr) bool {
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		return fun.Sel.Name == "Done" && len(call.Args) == 0
	case *ast.Ident:
		_, builtin := pass.TypesInfo.Uses[fun].(*types.Builtin)
		return builtin && fun.Name == "close"
	}
	return false
}

func checkGoroutineWaited(pass *analysis.Pass) {
	bodies := syntax.FunctionBodies(pass.TypesInfo, pass.Files)
	handshakes := handshakeChannels(pass)
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(node ast.Node) bool {
			statement, ok := node.(*ast.GoStmt)
			if !ok {
				return true
			}
			body := syntax.GoroutineBody(pass.TypesInfo, bodies, statement)
			if body != nil && runsForever(body) && !signalsCompletion(pass, body) && !stopsOnHandshake(pass, body, handshakes) {
				pass.Reportf(statement.Pos(), "long-running goroutine never signals that it exited; nothing can wait for it")
			}
			return true
		})
	}
}

// decrementsCounter reports whether call is an Add function or method of
// sync/atomic, or WaitGroup.Add, whose last argument is a negative
// constant.
func decrementsCounter(pass *analysis.Pass, call *ast.CallExpr) bool {
	fn := syntax.CalleeFunc(pass, call)
	if fn == nil || fn.Pkg() == nil || !strings.HasPrefix(fn.Name(), "Add") || len(call.Args) == 0 {
		return false
	}
	if path := fn.Pkg().Path(); path != "sync/atomic" && path != "sync" {
		return false
	}
	value := pass.TypesInfo.Types[call.Args[len(call.Args)-1]].Value
	return value != nil && constant.Sign(value) < 0
}

// channelVar returns the variable or struct field a channel expression
// names, or nil.
func channelVar(pass *analysis.Pass, expr ast.Expr) *types.Var {
	var name *ast.Ident
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		name = expr
	case *ast.SelectorExpr:
		name = expr.Sel
	default:
		return nil
	}
	variable, _ := pass.TypesInfo.ObjectOf(name).(*types.Var)
	return variable
}

// isUnbufferedMake reports whether expr is a call of make for a channel
// with no buffer: no size argument, or a constant zero.
func isUnbufferedMake(pass *analysis.Pass, expr ast.Expr) (isMake, unbuffered bool) {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return false, false
	}
	builtin, ok := pass.TypesInfo.Uses[calledIdent(call)].(*types.Builtin)
	if !ok || builtin.Name() != "make" {
		return false, false
	}
	if _, ok := pass.TypesInfo.TypeOf(call).Underlying().(*types.Chan); !ok {
		return false, false
	}
	if len(call.Args) == 1 {
		return true, true
	}
	size := pass.TypesInfo.Types[call.Args[1]].Value
	return true, size != nil && constant.Sign(size) == 0
}

// handshakeChannels returns the channel variables and fields of the package
// that are made only unbuffered and that the package sends on. A send on
// such a channel completes only when a receiver takes the value: it is a
// rendezvous with the goroutine, not a fire-and-forget signal.
func handshakeChannels(pass *analysis.Pass) map[*types.Var]bool {
	made := map[*types.Var]bool{}
	buffered := map[*types.Var]bool{}
	sent := map[*types.Var]bool{}
	record := func(target, value ast.Expr) {
		isMake, unbuffered := isUnbufferedMake(pass, value)
		variable := channelVar(pass, target)
		if !isMake || variable == nil {
			return
		}
		made[variable] = true
		buffered[variable] = buffered[variable] || !unbuffered
	}
	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.AssignStmt:
				for index, lhs := range node.Lhs {
					if len(node.Lhs) == len(node.Rhs) {
						record(lhs, node.Rhs[index])
					}
				}
			case *ast.KeyValueExpr:
				record(node.Key, node.Value)
			case *ast.SendStmt:
				if variable := channelVar(pass, node.Chan); variable != nil {
					sent[variable] = true
				}
			}
			return true
		})
	}
	handshakes := map[*types.Var]bool{}
	for variable := range made {
		if sent[variable] && !buffered[variable] {
			handshakes[variable] = true
		}
	}
	return handshakes
}

// stopsOnHandshake reports whether the goroutine body has a select case
// that receives from a handshake channel and does nothing but return. The
// stopper's send on that channel completes only once the goroutine has
// taken the value and is returning, so the send itself waits for the
// goroutine to exit.
func stopsOnHandshake(pass *analysis.Pass, body *ast.BlockStmt, handshakes map[*types.Var]bool) bool {
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		clause, ok := node.(*ast.CommClause)
		if found || !ok || len(clause.Body) != 1 {
			return !found
		}
		_, returns := clause.Body[0].(*ast.ReturnStmt)
		statement, isExpr := clause.Comm.(*ast.ExprStmt)
		if !returns || !isExpr {
			return true
		}
		receive, ok := ast.Unparen(statement.X).(*ast.UnaryExpr)
		found = ok && handshakes[channelVar(pass, receive.X)]
		return !found
	})
	return found
}

// semaphoreWeighted is the weighted semaphore of golang.org/x/sync.
const semaphoreWeighted = "golang.org/x/sync/semaphore.Weighted"

const lifecycleCtx = "lifecycleCtx"

// lifecycleCancel is the conventional name of the function that cancels
// a component's lifecycleCtx.
const lifecycleCancel = "lifecycleCancel"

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
	return syntax.JoinNames(p.Package, p.Type, p.Submit)
}

func (p *poolSettings) constructorPath() string {
	return syntax.JoinNames(p.Package, p.Constructor)
}

// goroutineLifecycleCtxRule describes the rule that a goroutine owned by a lifecycle component receives its lifecycleCtx.
func goroutineLifecycleCtxRule() syntax.ConfiguredRule {
	ctxPool := defaultPool()
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "goroutine-lifecycle-ctx", Family: "goroutine", Source: syncsyntax.ConventionSource, Class: rule.Risk, Summary: "a goroutine owned by a lifecycle component receives its lifecycleCtx"},
		Details: "In a method whose receiver has a lifecycleCtx field, flags a go statement or pool Submit call " +
			"that mentions neither lifecycleCtx nor a variable the method derives from it, unless the function " +
			"it starts is declared in the package and its body uses lifecycleCtx or calls lifecycleCancel (it " +
			"reaches the context through the component, or is the shutdown itself), or it starts after an " +
			"earlier statement of an enclosing block called lifecycleCancel (shutdown work, after the " +
			"lifecycle ended). Settings: the pool's package, type and Submit method; with no package set, " +
			"only go statements start goroutines.",
		Options: ctxPool,
		Flags:   []string{"package", "type", "submit"},
		Check:   func(pass *analysis.Pass) { checkGoroutineContext(pass, ctxPool) },
	}
}

// goroutineOwnerHasLifecycleRule describes the rule that a type that starts goroutines holds a lifecycleCtx.
func goroutineOwnerHasLifecycleRule() syntax.ConfiguredRule {
	ownerPool := defaultPool()
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "goroutine-owner-has-lifecycle", Family: "goroutine", Source: syncsyntax.ConventionSource, Class: rule.Risk, Summary: "a type that starts goroutines holds a lifecycleCtx"},
		Details: "Flags a go statement or pool Submit call in a method whose receiver has no lifecycleCtx field " +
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
		Options: ownerPool,
		Flags:   []string{"package", "type", "submit"},
		Check:   func(pass *analysis.Pass) { checkGoroutineOwner(pass, ownerPool) },
	}
}

// noBareGoRule describes the rule that goroutines are not created without bound; use the bounded goroutine pool.
func noBareGoRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "goroutine-bare", Family: "goroutine", Source: syncsyntax.ConventionSource, Class: rule.Risk, Summary: "no unbounded goroutine creation; use the bounded goroutine pool"},
		Details: "Flags a go statement, outside test files and test-support packages (those whose non-test " +
			"files import testing, gomock or testify), inside the body of a for or range loop of the same " +
			"function: one goroutine per iteration is unbounded creation. Not flagged: a goroutine started " +
			"once, such as a component's run loop; a loop that runs a count fixed before it starts (`for " +
			"range n`, or `for i := 0; i < n; i++`, n an integer not len(...)), which starts a fixed set of " +
			"workers; a go statement after a golang.org/x/sync/semaphore.Weighted Acquire or TryAcquire " +
			"in the loop body, which bounds it; and a tracked worker, whose context the loop body derives " +
			"with a context.With* function and whose cancel function it stores in a map or slice element: " +
			"a managed set of long-lived goroutines, one per key of a target set, not one per work " +
			"item (as goro.KeyedSet runs).",
		Check: checkBareGo,
	}
}

// goroPoolArgumentsRule describes the rule that a goroutine pool's constructor gets a bounded concurrency, a constant name and a metrics handler.
func goroPoolArgumentsRule() syntax.ConfiguredRule {
	argsPool := defaultPool()
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "goroutine-pool-arguments", Family: "goroutine", Source: syncsyntax.ConventionSource, Class: rule.Risk, Summary: "a goroutine pool's constructor gets a bounded concurrency, a constant name and a metrics handler"},
		Details: "Flags a pool constructor call whose concurrency is a constant below 1, whose name is not a " +
			"constant, or whose metrics handler is nil. Settings: the pool's package and constructor; with no " +
			"package set, it checks nothing.",
		Options: argsPool,
		Flags:   []string{"package", "constructor"},
		Check:   func(pass *analysis.Pass) { checkPoolArguments(pass, argsPool) },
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
			if callee := syntax.CallObject(pass, node); callee != nil && pool.Package != "" && syntax.FunctionPath(callee) == pool.submitPath() {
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
			if !syntax.Mentions(rhs, tainted) {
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
		if !syntax.HasField(syntax.ReceiverType(pass, fn), lifecycleCtx) {
			continue
		}
		derived := derivedFrom(pass, fn)
		shutdown := startedAfterCancel(fn.Body)
		for _, start := range goroutineStarts(pass, fn, pool) {
			receives := syntax.Mentions(start, func(ident *ast.Ident) bool {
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
	return body != nil && syntax.Mentions(body, func(ident *ast.Ident) bool {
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
		receiver := syntax.ReceiverType(pass, fn)
		if receiver == nil || syntax.HasField(receiver, lifecycleCtx) || syntax.IsTestSuite(receiver) || !hasLifecycle(receiver) {
			continue
		}
		cancellable := syntax.DeriveFrom(pass, fn.Body, cancelledByComponent(pass, fn.Body))
		// Storing the cancel function in a field derives the receiver from
		// the context, but the receiver is not the context.
		if syntax.ReceiverName(fn) != "" {
			delete(cancellable, pass.TypesInfo.Defs[fn.Recv.List[0].Names[0]])
		}
		for _, start := range goroutineStarts(pass, fn, pool) {
			if joinedBeforeReturn(pass, fn.Body, start) || mentionsStoredContext(pass, start) ||
				syntax.Mentions(start, func(ident *ast.Ident) bool { return cancellable[pass.TypesInfo.ObjectOf(ident)] }) {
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
	structType := syntax.StructOf(named)
	if structType == nil {
		return false
	}
	for field := range structType.Fields() {
		if syntax.IsContext(field.Type()) {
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
		if selector, ok := n.(*ast.SelectorExpr); ok && syntax.IsFieldSelection(pass, selector) && syntax.IsContext(pass.TypesInfo.TypeOf(selector)) {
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
		if !isCall || !isSelector || !syntax.IsFieldSelection(pass, cancel) || !isContextConstructor(pass, call) {
			return true
		}
		if object := pass.TypesInfo.ObjectOf(syntax.RootIdent(assign.Lhs[0])); object != nil {
			contexts[object] = true
		}
		return true
	})
	return contexts
}

// isContextConstructor reports whether call calls one of the context
// package's With functions, such as WithCancel or WithTimeout.
func isContextConstructor(pass *analysis.Pass, call *ast.CallExpr) bool {
	callee := syntax.CallObject(pass, call)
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
		callee := syntax.CallObject(pass, call)
		found = found || callee != nil && syntax.FunctionPath(callee) == "sync.WaitGroup.Wait" && innermostLiteral(body, call.Pos()) == scope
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

func checkBareGo(pass *analysis.Pass) {
	if syntax.IsTestSupport(pass) {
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
	return !isCall || !syntax.IsBuiltin(pass, call, "len")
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
			callee := syntax.CallObject(pass, typed)
			if callee != nil && slices.Contains([]string{semaphoreWeighted + ".Acquire", semaphoreWeighted + ".TryAcquire"}, syntax.FunctionPath(callee)) {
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
	return slices.ContainsFunc(goStmt.Call.Args, func(arg ast.Expr) bool { return syntax.NamesOneOf(pass, arg, contexts) })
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
			if _, isElement := assign.Lhs[i].(*ast.IndexExpr); isElement && syntax.NamesOneOf(pass, rhs, map[types.Object]bool{value: true}) {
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
			if callee := syntax.CallObject(pass, call); callee == nil || syntax.FunctionPath(callee) != pool.constructorPath() {
				return true
			}
			if value := pass.TypesInfo.Types[call.Args[concurrencyArg]].Value; value != nil && constant.Sign(value) < 1 {
				pass.Reportf(call.Args[concurrencyArg].Pos(), "pool concurrency must be at least 1")
			}
			if pass.TypesInfo.Types[call.Args[nameArg]].Value == nil {
				pass.Reportf(call.Args[nameArg].Pos(), "pool name must be a constant")
			}
			if syntax.IsNilIdent(pass, call.Args[metricsArg]) {
				pass.Reportf(call.Args[metricsArg].Pos(), "pool needs a metrics handler, not nil")
			}
			return true
		})
	}
}
