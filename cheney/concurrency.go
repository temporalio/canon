package cheney

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// goroutineStopsDetail explains what idGoroutineStops flags.
const goroutineStopsDetail = "Flags go statements running a function literal or a function of the same package that has a for loop " +
	"with no condition that it cannot leave: no return, goto or labeled break, and no unlabeled break outside a " +
	"nested for, range, switch or select, ignoring nested function literals. Code Review Comments asks the same, " +
	"that a goroutine's exit condition be evident, and this one rule implements both: a loop that only a panic " +
	"or a labeled continue leaves has no evident way to stop, as Cheney has it, and is flagged."

// synchronousAPIDetail explains what idSynchronousAPI flags.
const synchronousAPIDetail = "Flags go statements that exported functions and exported methods of exported types run themselves, outside tests. " +
	"Cheney's rule is that a function that starts a goroutine must give its caller a way to stop it, so a method " +
	"of a type with a stop method, such as a Start paired with Stop, and a function whose first result has one, " +
	"are not flagged: a method whose name has the word stop, close, shutdown or cancel, such as Close, " +
	"InitiateShutdown, GracefulStop or Cancel. " +
	"Nor is a function that binds its goroutines to the test calling it: it has a parameter of a type with a " +
	"Cleanup(func()) method, a test handle such as testing.TB, and calls that parameter's Cleanup or Context " +
	"method, so the test ending stops them. " +
	"Not flagged: a goroutine the function waits for before it goes on, by a later Wait on a sync.WaitGroup or " +
	"errgroup.Group, or a later receive or range on a channel, that the go statement refers to (receives in " +
	"select cases do not count: another case may run); " +
	"a receive from the channel a method without arguments returns, such as <-done.Channel(), counts as a wait on " +
	"the value the method is called on, and a deferred close of a channel the go statement refers to, which tells " +
	"the goroutine to finish when the function returns, counts as a wait on that channel; " +
	"and go statements inside function literals the function does not call itself, such as one it returns or registers, which the function does not run."

// noSelfWaitDetail explains what idNoSelfWait flags.
const noSelfWaitDetail = "Flags a go statement immediately followed by a Wait on a sync.WaitGroup or errgroup.Group, or by a " +
	"receive from a channel, when the go statement refers to that group or channel and no earlier go statement of " +
	"the block does: the function waits for that one goroutine. " +
	"A wait on a group or channel the goroutine does not refer to, or that several goroutines started since the block last waited on it refer to, is not flagged."

func concurrencyRules() []entry {
	return []entry{
		{
			info: rule.Info{
				ID: idGoroutineStops, Class: rule.Risk, Family: "concurrency", Source: source + "; Go Code Review Comments",
				Summary: "never start a goroutine without knowing when it will stop",
			},
			detail: goroutineStopsDetail,
			check:  checkGoroutineStops,
		},
		{
			info:   rule.Info{ID: idSynchronousAPI, Source: source, Class: rule.Design, Family: "concurrency", Summary: "leave concurrency to the caller: exported functions are synchronous"},
			detail: synchronousAPIDetail,
			check:  checkSynchronousAPI,
		},
		{
			info:   rule.Info{ID: idNoSelfWait, Source: source, Class: rule.Style, Family: "concurrency", Summary: "if a function waits on its own goroutine, do the work directly"},
			detail: noSelfWaitDetail,
			check:  checkSelfWait,
		},
		{
			info:   rule.Info{ID: idNoNilChannel, Source: source, Class: rule.Bug, Family: "concurrency", Summary: "don't send to or receive from a nil channel"},
			detail: "Flags sends, receives and range loops on a local channel declared with var and no initializer that the function never assigns or takes the address of.",
			check:  checkNilChannel,
		},
		{
			info:   rule.Info{ID: idSenderCloses, Source: source, Class: rule.Bug, Family: "concurrency", Summary: "only the sender closes a channel"},
			detail: "Flags close of a bidirectional channel parameter in a function that receives from it and never sends on it.",
			check:  checkSenderCloses,
		},
	}
}

// canLeave reports whether a loop body has a return, a goto, a labeled
// break, or a break that is not inside a nested loop, switch or select,
// outside nested function literals.
func canLeave(body *ast.BlockStmt) bool {
	found := false
	walk(body, func(node ast.Node, parents []ast.Node) {
		switch node := node.(type) {
		case *ast.ReturnStmt:
			found = found || !inFuncLit(parents)
		case *ast.BranchStmt:
			found = found || leaves(node, parents)
		}
	})
	return found
}

// inFuncLit reports whether any ancestor is a function literal.
func inFuncLit(parents []ast.Node) bool {
	return slices.ContainsFunc(parents, func(parent ast.Node) bool {
		_, ok := parent.(*ast.FuncLit)
		return ok
	})
}

// leaves reports whether a branch statement leaves the loop whose body is
// the root of parents.
func leaves(branch *ast.BranchStmt, parents []ast.Node) bool {
	if inFuncLit(parents) {
		return false
	}
	switch {
	case branch.Tok == token.GOTO, branch.Tok == token.BREAK && branch.Label != nil:
		return true
	case branch.Tok != token.BREAK:
		return false
	}
	return !slices.ContainsFunc(parents, func(parent ast.Node) bool {
		switch parent.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
			return true
		}
		return false
	})
}

// loopsForever reports whether a body has a for loop with no condition that
// it cannot leave.
func loopsForever(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		if loop, ok := node.(*ast.ForStmt); ok && loop.Cond == nil && !canLeave(loop.Body) {
			found = true
		}
		return !found
	})
	return found
}

func checkGoroutineStops(pass *analysis.Pass) {
	bodies := syntax.FunctionBodies(pass.TypesInfo, pass.Files)
	inspect(syntax.Handwritten(pass.Files), func(node ast.Node) {
		statement, ok := node.(*ast.GoStmt)
		if !ok {
			return
		}
		if body := syntax.GoroutineBody(pass.TypesInfo, bodies, statement); body != nil && loopsForever(body) {
			pass.Reportf(statement.Pos(), "goroutine loops forever with no way out; give it a stop condition")
		}
	})
}

// exprObject returns the variable or field an identifier or selector
// expression names, or nil.
func exprObject(pass *analysis.Pass, expr ast.Expr) types.Object {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return pass.TypesInfo.Uses[expr]
	case *ast.SelectorExpr:
		return pass.TypesInfo.Uses[expr.Sel]
	}
	return nil
}

// usedIn returns the objects the identifiers under node refer to.
func usedIn(pass *analysis.Pass, node ast.Node) map[types.Object]bool {
	used := map[types.Object]bool{}
	ast.Inspect(node, func(child ast.Node) bool {
		if ident, ok := child.(*ast.Ident); ok {
			used[pass.TypesInfo.Uses[ident]] = true
		}
		return true
	})
	return used
}

// referencedIn reports whether node refers to obj.
func referencedIn(pass *analysis.Pass, node ast.Node, obj types.Object) bool {
	return obj != nil && usedIn(pass, node)[obj]
}

// join is a point where a function waits: a Wait on a wait group or a
// receive from a channel, and the group or channel waited on.
type join struct {
	pos token.Pos
	obj types.Object
}

// calledLiterals returns the function literals in body that are called
// where they are written.
func calledLiterals(body *ast.BlockStmt) map[*ast.FuncLit]bool {
	called := map[*ast.FuncLit]bool{}
	ast.Inspect(body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			if literal, ok := ast.Unparen(call.Fun).(*ast.FuncLit); ok {
				called[literal] = true
			}
		}
		return true
	})
	return called
}

// channelOwner returns the variable or field a receive waits on: the
// channel itself, or the value whose method without arguments returns the
// channel, as done.Channel() or ctx.Done() do.
func channelOwner(pass *analysis.Pass, expr ast.Expr) types.Object {
	if call, ok := ast.Unparen(expr).(*ast.CallExpr); ok && len(call.Args) == 0 {
		if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
			return exprObject(pass, selector.X)
		}
	}
	return exprObject(pass, expr)
}

// joinAt returns the join a node is, if it is one: a receive, a range over
// a channel, or a Wait on a wait group.
func joinAt(pass *analysis.Pass, node ast.Node) (join, bool) {
	switch node := node.(type) {
	case *ast.UnaryExpr:
		return join{pos: node.Pos(), obj: channelOwner(pass, node.X)}, node.Op == token.ARROW
	case *ast.RangeStmt:
		return join{pos: node.Pos(), obj: exprObject(pass, node.X)}, isChannel(pass.TypesInfo.TypeOf(node.X))
	case *ast.CallExpr:
		if selector, ok := ast.Unparen(node.Fun).(*ast.SelectorExpr); ok && isGroupWait(pass, node) {
			return join{pos: node.Pos(), obj: exprObject(pass, selector.X)}, true
		}
	}
	return join{}, false
}

// ownCode returns the go statements a function body runs itself and the
// joins it waits at. It does not look inside goroutines, inside function
// literals the body does not call, or at the receives of select cases,
// which may not be the case that runs.
func ownCode(pass *analysis.Pass, body *ast.BlockStmt) ([]*ast.GoStmt, []join) {
	called := calledLiterals(body)
	var goroutines []*ast.GoStmt
	var joins []join
	var visit func(node ast.Node) bool
	visit = func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.GoStmt:
			goroutines = append(goroutines, node)
			return false
		case *ast.FuncLit:
			return called[node]
		case *ast.CommClause:
			for _, statement := range node.Body {
				ast.Inspect(statement, visit)
			}
			return false
		case *ast.DeferStmt:
			if channel, ok := closedChannel(pass, node.Call); ok {
				// The deferred close tells the goroutine to finish when
				// the function returns, after every go statement.
				joins = append(joins, join{pos: body.Rbrace, obj: channel})
			}
		}
		if point, ok := joinAt(pass, node); ok {
			joins = append(joins, point)
		}
		return true
	}
	ast.Inspect(body, visit)
	return goroutines, joins
}

// joined reports whether a function waits, after a go statement, on a
// group or channel the goroutine refers to.
func joined(pass *analysis.Pass, statement *ast.GoStmt, joins []join) bool {
	return slices.ContainsFunc(joins, func(point join) bool {
		return point.pos > statement.End() && referencedIn(pass, statement, point.obj)
	})
}

// closedChannel returns the channel a call of the builtin close closes,
// and whether the call is one.
func closedChannel(pass *analysis.Pass, call *ast.CallExpr) (types.Object, bool) {
	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)
	builtin, isBuiltin := pass.TypesInfo.Uses[ident].(*types.Builtin)
	if !ok || !isBuiltin || builtin.Name() != closeName {
		return nil, false
	}
	return exprObject(pass, call.Args[0]), true
}

// closeName is the name of the builtin close, and a word of the names of
// stop methods such as Close.
const closeName = "close"

// stoppingWords are the words that name the methods by which a caller
// explicitly stops what a value runs, such as Stop, Close, Shutdown,
// InitiateShutdown, GracefulStop and Cancel.
func stoppingWords() []string {
	return []string{"stop", closeName, "shutdown", "cancel"}
}

// isStopMethod reports whether a method's name has a stop word.
func isStopMethod(name string) bool {
	return slices.ContainsFunc(splitWords(name), func(word string) bool { return slices.Contains(stoppingWords(), word) })
}

// stoppable reports whether a function gives its caller a way to stop the
// goroutines it starts: it is a method of a type, or a function returning
// a value first, that has a method whose name has a stop word.
func stoppable(pass *analysis.Pass, decl *ast.FuncDecl) bool {
	signature := signatureOf(pass.TypesInfo.Defs[decl.Name])
	var owner types.Type
	switch {
	case signature.Recv() != nil:
		owner = signature.Recv().Type()
	case signature.Results().Len() > 0:
		owner = signature.Results().At(0).Type()
	default:
		return false
	}
	return slices.ContainsFunc(typeutil.IntuitiveMethodSet(owner, nil), func(selection *types.Selection) bool {
		return isStopMethod(selection.Obj().Name())
	})
}

// cleanupMethod is the method of a test handle that runs a function when
// the test ends, and contextMethod the one whose context ends with it.
const (
	cleanupMethod = "Cleanup"
	contextMethod = "Context"
)

// testBound reports whether a function binds its goroutines to the test
// that calls it: it has a parameter whose type has a Cleanup(func())
// method, a test handle such as testing.TB, and calls that parameter's
// Cleanup or Context method. The test ending stops the goroutines.
func testBound(pass *analysis.Pass, decl *ast.FuncDecl) bool {
	handles := map[types.Object]bool{}
	for _, field := range decl.Type.Params.List {
		for _, name := range field.Names {
			if variable := pass.TypesInfo.Defs[name]; hasCleanup(variable.Type()) {
				handles[variable] = true
			}
		}
	}
	found := false
	ast.Inspect(decl.Body, func(node ast.Node) bool {
		if sel, ok := node.(*ast.SelectorExpr); ok && (sel.Sel.Name == cleanupMethod || sel.Sel.Name == contextMethod) {
			ident, isIdent := sel.X.(*ast.Ident)
			found = found || isIdent && handles[pass.TypesInfo.Uses[ident]]
		}
		return !found
	})
	return found
}

// hasCleanup reports whether a type has a method Cleanup(func()).
func hasCleanup(typ types.Type) bool {
	obj, _, _ := types.LookupFieldOrMethod(typ, true, nil, cleanupMethod)
	method, ok := obj.(*types.Func)
	if !ok || method.Signature().Params().Len() != 1 {
		return false
	}
	callback, ok := method.Signature().Params().At(0).Type().Underlying().(*types.Signature)
	return ok && callback.Params().Len() == 0 && callback.Results().Len() == 0
}

func checkSynchronousAPI(pass *analysis.Pass) {
	for _, decl := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		if !isAPI(decl) || stoppable(pass, decl) || testBound(pass, decl) {
			continue
		}
		goroutines, joins := ownCode(pass, decl.Body)
		for _, statement := range goroutines {
			if !joined(pass, statement, joins) {
				pass.Reportf(statement.Pos(), "exported %s starts a goroutine; leave concurrency to the caller", decl.Name.Name)
			}
		}
	}
}

// waitTypes are the types whose Wait method waits for goroutines.
func waitTypes() []string {
	return []string{"sync.WaitGroup", "golang.org/x/sync/errgroup.Group"}
}

// isGroupWait reports whether a call is the Wait method of a wait group.
func isGroupWait(pass *analysis.Pass, call *ast.CallExpr) bool {
	fn := callee(pass, call)
	if fn == nil || fn.Name() != "Wait" || fn.Signature().Recv() == nil {
		return false
	}
	return slices.Contains(waitTypes(), types.TypeString(deref(fn.Signature().Recv().Type()), nil))
}

// waited returns what a statement waits on, the channel it receives from
// or the wait group it waits for, and whether it is such a statement and
// names one.
func waited(pass *analysis.Pass, statement ast.Stmt) (types.Object, bool) {
	var expr ast.Expr
	switch statement := statement.(type) {
	case *ast.ExprStmt:
		expr = statement.X
	case *ast.AssignStmt:
		if len(statement.Rhs) != 1 {
			return nil, false
		}
		expr = statement.Rhs[0]
	default:
		return nil, false
	}
	point, ok := joinAt(pass, expr)
	return point.obj, ok && point.obj != nil
}

// selfWait reports whether the statement after the go statement at index
// waits on a group or channel that goroutine refers to, and that no earlier
// goroutine of the block, started since the block last waited on it, refers
// to: a wait for that one goroutine.
func selfWait(pass *analysis.Pass, block *ast.BlockStmt, index int) bool {
	obj, ok := waited(pass, block.List[index+1])
	if !ok || !referencedIn(pass, block.List[index], obj) {
		return false
	}
	for earlier := index - 1; earlier >= 0; earlier-- {
		if previous, ok := waited(pass, block.List[earlier]); ok && previous == obj {
			return true
		}
		if _, ok := block.List[earlier].(*ast.GoStmt); ok && referencedIn(pass, block.List[earlier], obj) {
			return false
		}
	}
	return true
}

func checkSelfWait(pass *analysis.Pass) {
	inspect(syntax.Production(pass.Fset, pass.Files), func(node ast.Node) {
		block, ok := node.(*ast.BlockStmt)
		if !ok {
			return
		}
		for index := 0; index+1 < len(block.List); index++ {
			if _, ok := block.List[index].(*ast.GoStmt); ok && selfWait(pass, block, index) {
				pass.Reportf(block.List[index].Pos(), "goroutine is waited on immediately; do the work directly")
			}
		}
	})
}

// uninitializedChannels returns the local channels a body declares with var
// and no initializer.
func uninitializedChannels(pass *analysis.Pass, body *ast.BlockStmt) map[types.Object]bool {
	channels := map[types.Object]bool{}
	ast.Inspect(body, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok || len(spec.Values) > 0 {
			return true
		}
		for _, name := range spec.Names {
			if obj := pass.TypesInfo.Defs[name]; isChannel(obj.Type()) {
				channels[obj] = true
			}
		}
		return true
	})
	return channels
}

func isChannel(typ types.Type) bool {
	_, ok := typ.Underlying().(*types.Chan)
	return ok
}

// identObject returns the object an identifier expression refers to, and
// whether the expression is an identifier that refers to one.
func identObject(pass *analysis.Pass, expr ast.Expr) (types.Object, bool) {
	ident, ok := expr.(*ast.Ident)
	if !ok {
		return nil, false
	}
	obj := pass.TypesInfo.Uses[ident]
	return obj, obj != nil
}

// channelUses records how a function uses channels.
type channelUses struct {
	assigned   map[types.Object]bool
	sent       map[types.Object]bool
	received   map[types.Object]bool
	operations map[types.Object][]ast.Node
	closed     map[types.Object][]ast.Node
}

func usesOf(pass *analysis.Pass, body *ast.BlockStmt) channelUses {
	uses := channelUses{
		assigned:   map[types.Object]bool{},
		sent:       map[types.Object]bool{},
		received:   map[types.Object]bool{},
		operations: map[types.Object][]ast.Node{},
		closed:     map[types.Object][]ast.Node{},
	}
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			for _, lhs := range node.Lhs {
				uses.assign(pass, lhs)
			}
		case *ast.UnaryExpr:
			uses.recordUnary(pass, node)
		case *ast.SendStmt:
			uses.send(pass, node)
		case *ast.RangeStmt:
			uses.receive(pass, node.X, node)
		case *ast.CallExpr:
			uses.recordClose(pass, node)
		}
		return true
	})
	return uses
}

func (cu channelUses) recordUnary(pass *analysis.Pass, unary *ast.UnaryExpr) {
	if unary.Op == token.AND {
		cu.assign(pass, unary.X)
	} else if unary.Op == token.ARROW {
		cu.receive(pass, unary.X, unary)
	}
}

func (cu channelUses) assign(pass *analysis.Pass, expr ast.Expr) {
	if obj, ok := identObject(pass, expr); ok {
		cu.assigned[obj] = true
	}
}

func (cu channelUses) send(pass *analysis.Pass, send *ast.SendStmt) {
	if obj, ok := identObject(pass, send.Chan); ok {
		cu.sent[obj] = true
		cu.operations[obj] = append(cu.operations[obj], send)
	}
}

func (cu channelUses) receive(pass *analysis.Pass, expr ast.Expr, node ast.Node) {
	if obj, ok := identObject(pass, expr); ok {
		cu.received[obj] = true
		cu.operations[obj] = append(cu.operations[obj], node)
	}
}

func (cu channelUses) recordClose(pass *analysis.Pass, call *ast.CallExpr) {
	ident, ok := call.Fun.(*ast.Ident)
	if _, builtin := pass.TypesInfo.Uses[ident].(*types.Builtin); !ok || !builtin || ident.Name != closeName {
		return
	}
	if obj, found := identObject(pass, call.Args[0]); found {
		cu.closed[obj] = append(cu.closed[obj], call)
	}
}

func checkNilChannel(pass *analysis.Pass) {
	for _, decl := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		channels := uninitializedChannels(pass, decl.Body)
		uses := usesOf(pass, decl.Body)
		for channel := range channels {
			if uses.assigned[channel] {
				continue
			}
			for _, node := range uses.operations[channel] {
				pass.Reportf(node.Pos(), "%s is a nil channel; using it blocks forever", channel.Name())
			}
		}
	}
}

func checkSenderCloses(pass *analysis.Pass) {
	for _, decl := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		uses := usesOf(pass, decl.Body)
		for _, field := range decl.Type.Params.List {
			channel, ok := pass.TypesInfo.TypeOf(field.Type).(*types.Chan)
			if !ok || channel.Dir() != types.SendRecv {
				continue
			}
			for _, name := range field.Names {
				param := pass.TypesInfo.Defs[name]
				if uses.sent[param] || !uses.received[param] {
					continue
				}
				for _, call := range uses.closed[param] {
					pass.Reportf(call.Pos(), "%s is received from here; only its sender should close it", name.Name)
				}
			}
		}
	}
}
