package risk

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/syntax"
)

// goroutineStopsDetail explains what idGoroutineStops flags.
const goroutineStopsDetail = "Flags go statements running a function literal or a function of the same package that has a for loop " +
	"with no condition that it cannot leave: no return, goto or labeled break, and no unlabeled break outside a " +
	"nested for, range, switch or select, ignoring nested function literals. Code Review Comments asks the same, " +
	"that a goroutine's exit condition be evident, and this one rule implements both: a loop that only a panic " +
	"or a labeled continue leaves has no evident way to stop, as Cheney has it, and is flagged."

// canLeave reports whether a loop body has a return, a goto, a labeled
// break, or a break that is not inside a nested loop, switch or select,
// outside nested function literals.
func canLeave(body *ast.BlockStmt) bool {
	found := false
	syntax.Walk(body, func(node ast.Node, parents []ast.Node) {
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
	syntax.Inspect(syntax.Handwritten(pass.Files), func(node ast.Node) {
		statement, ok := node.(*ast.GoStmt)
		if !ok {
			return
		}
		if body := syntax.GoroutineBody(pass.TypesInfo, bodies, statement); body != nil && loopsForever(body) {
			pass.Reportf(statement.Pos(), "goroutine loops forever with no way out; give it a stop condition")
		}
	})
}

// The packages of the network and HTTP functions.
const concurrencyNetPath = "net"

const concurrencyHttpPath = "net/http"

// The package holding the lock types, and the position of a channel's
// capacity among the arguments to make.
const syncPath = "sync"

const capacityArg = 1

// isDoneReceive reports whether a select clause's communication receives
// from a call like ctx.Done(), or from a local variable that holds only such
// calls, as in done := ctx.Done().
func isDoneReceive(pass *analysis.Pass, comm ast.Stmt) bool {
	unary, ok := receivedExpr(comm).(*ast.UnaryExpr)
	if !ok || unary.Op != token.ARROW {
		return false
	}
	return isDoneCall(pass, unary.X) || isDoneAlias(pass, unary.X)
}

// isDoneCall reports whether expr is a call like ctx.Done(): a method named
// Done with no arguments returning <-chan struct{}.
func isDoneCall(pass *analysis.Pass, expr ast.Expr) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "Done" {
		return false
	}
	channel, ok := pass.TypesInfo.TypeOf(call).(*types.Chan)
	if !ok || channel.Dir() != types.RecvOnly {
		return false
	}
	elem, ok := channel.Elem().Underlying().(*types.Struct)
	return ok && elem.NumFields() == 0
}

// isDoneAlias reports whether expr is a local variable to which its file
// assigns only calls like ctx.Done().
func isDoneAlias(pass *analysis.Pass, expr ast.Expr) bool {
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return false
	}
	variable, ok := pass.TypesInfo.Uses[ident].(*types.Var)
	if !ok || variable.Parent() == pass.Pkg.Scope() {
		return false
	}
	var values []ast.Expr
	for _, file := range pass.Files {
		if file.Pos() <= ident.Pos() && ident.Pos() < file.End() {
			values = channelMakes(pass, file)[variable]
		}
	}
	for _, value := range values {
		if !isDoneCall(pass, value) {
			return false
		}
	}
	return len(values) > 0
}

// timePath is the package of time.After, time.Tick, Timer and Ticker.
const concurrencyTimePath = "time"

// isTimerReceive reports whether a select clause's communication receives
// from a timer: a channel of time.Time, such as time.After, time.Tick, the C
// field of a time.Timer or time.Ticker, or the channel of an injected clock's
// timer. Such a clause fires on its own, so the select cannot block forever.
func isTimerReceive(pass *analysis.Pass, comm ast.Stmt) bool {
	_, channel, ok := receivedChan(pass, comm)
	return ok && syntax.HasNamedElementType(channel.Elem(), concurrencyTimePath, "Time")
}

// receivedChan returns the channel expression a select clause's
// communication receives from and its type, and reports whether it
// receives.
func receivedChan(pass *analysis.Pass, comm ast.Stmt) (ast.Expr, *types.Chan, bool) {
	unary, ok := receivedExpr(comm).(*ast.UnaryExpr)
	if !ok || unary.Op != token.ARROW {
		return nil, nil, false
	}
	channel, ok := pass.TypesInfo.TypeOf(unary.X).Underlying().(*types.Chan)
	return unary.X, channel, ok
}

// channelSendUses records the variables and struct fields the package sends
// values on and those it closes.
type channelSendUses struct {
	sent   map[types.Object]bool
	closed map[types.Object]bool
}

// usesOfChannels returns the variables and struct fields the package sends
// values on and closes with the built-in close.
func usesOfChannels(pass *analysis.Pass) channelSendUses {
	uses := channelSendUses{sent: map[types.Object]bool{}, closed: map[types.Object]bool{}}
	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.SendStmt:
				uses.sent[channelObject(pass, node.Chan)] = true
			case *ast.CallExpr:
				if builtin, ok := typeutil.Callee(pass.TypesInfo, node).(*types.Builtin); ok && builtin.Name() == "close" {
					uses.closed[channelObject(pass, node.Args[0])] = true
				}
			}
			return true
		})
	}
	return uses
}

// isSignalReceive reports whether a select clause's communication receives
// from a signal channel: a channel the package never sends a value on, so
// that it fires only when it is closed, the idiom for broadcasting
// cancellation. That is a channel of struct{}, such as ctx.Done(), a <-chan
// struct{} handed in by the caller, or a component's shutdown channel, or a
// variable or struct field of any element type that the package closes, such
// as a chan bool that a Stop method closes.
func isSignalReceive(pass *analysis.Pass, uses channelSendUses, comm ast.Stmt) bool {
	expr, channel, ok := receivedChan(pass, comm)
	if !ok {
		return false
	}
	object := channelObject(pass, expr)
	if uses.sent[object] {
		return false
	}
	elem, ok := channel.Elem().Underlying().(*types.Struct)
	return ok && elem.NumFields() == 0 || object != nil && uses.closed[object]
}

// receivedExpr returns the expression a select clause's communication
// receives from, or sends to, or nil for a default clause.
func receivedExpr(comm ast.Stmt) ast.Expr {
	switch comm := comm.(type) {
	case *ast.ExprStmt:
		return comm.X
	case *ast.AssignStmt:
		return comm.Rhs[0]
	}
	return nil
}

// commClauses returns the clauses of a select statement.
func commClauses(statement *ast.SelectStmt) []*ast.CommClause {
	var clauses []*ast.CommClause
	for _, child := range statement.Body.List {
		if clause, ok := child.(*ast.CommClause); ok {
			clauses = append(clauses, clause)
		}
	}
	return clauses
}

// selectEscapes reports whether a select has a default clause, a clause
// receiving from ctx.Done(), or a clause receiving from a timer, so it cannot
// block forever.
func selectEscapes(pass *analysis.Pass, statement *ast.SelectStmt) bool {
	for _, clause := range commClauses(statement) {
		if clause.Comm == nil || isDoneReceive(pass, clause.Comm) || isTimerReceive(pass, clause.Comm) {
			return true
		}
	}
	return false
}

// selectCancellable reports whether a select can stop waiting without
// its data channels: it escapes (see selectEscapes) or it receives from a
// signal channel.
func selectCancellable(pass *analysis.Pass, uses channelSendUses, statement *ast.SelectStmt) bool {
	if selectEscapes(pass, statement) {
		return true
	}
	for _, clause := range commClauses(statement) {
		if isSignalReceive(pass, uses, clause.Comm) {
			return true
		}
	}
	return false
}

func selectDone() *analysis.Analyzer {
	return syntax.NewAnalyzer(syntax.RuleInfo(catalog(), selectDoneID), `Flags a select statement with at least one clause and no default clause
that has no clause receiving from a cancellation signal or a timer. A
cancellation signal is a channel on which the package never sends a value,
so that it fires only when closed: a channel of struct{}, such as ctx.Done(),
a <-chan struct{} handed in by the caller, or a component's own shutdown or
stop channel, or a variable or struct field of any element type that the
package closes, such as a chan bool that a Stop method closes. A timer is a channel of time.Time: time.After,
time.Tick, the C field of a time.Timer or time.Ticker, or the channel of an
injected clock's timer, which bounds the wait. A select waiting only on
channels that carry values (a channel of another element type that the
package never closes), or on a channel the package sends on (a notification),
can block forever and is flagged.`, func(pass *analysis.Pass) (any, error) {
		uses := usesOfChannels(pass)
		for _, file := range syntax.Handwritten(pass.Files) {
			ast.Inspect(file, func(node ast.Node) bool {
				statement, ok := node.(*ast.SelectStmt)
				if ok && len(statement.Body.List) > 0 && !selectCancellable(pass, uses, statement) {
					pass.Reportf(statement.Pos(), "select can block forever: add a case for <-ctx.Done()")
				}
				return true
			})
		}
		return nil, nil
	})
}

// channelObject returns the variable or struct field that expr names, as
// declared rather than as instantiated, or nil when it names neither.
func channelObject(pass *analysis.Pass, expr ast.Expr) types.Object {
	var name *ast.Ident
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		name = expr
	case *ast.SelectorExpr:
		name = expr.Sel
	}
	if variable, ok := pass.TypesInfo.ObjectOf(name).(*types.Var); ok {
		return variable.Origin()
	}
	return nil
}

// channelMakes maps each variable or struct field that the file assigns a
// value to the values it assigns: in assignments, variable declarations and
// keyed struct literals.
func channelMakes(pass *analysis.Pass, file *ast.File) map[types.Object][]ast.Expr {
	makes := map[types.Object][]ast.Expr{}
	record := func(target, value ast.Expr) {
		if object := channelObject(pass, target); object != nil {
			makes[object] = append(makes[object], value)
		}
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			for i, target := range node.Lhs {
				if len(node.Rhs) == len(node.Lhs) {
					record(target, node.Rhs[i])
				}
			}
		case *ast.ValueSpec:
			for i, name := range node.Names {
				if i < len(node.Values) {
					record(name, node.Values[i])
				}
			}
		case *ast.KeyValueExpr:
			if key, ok := node.Key.(*ast.Ident); ok {
				record(key, node.Value)
			}
		}
		return true
	})
	return makes
}

// bufferedMake reports whether value is a call to make with a capacity that
// is not the constant zero.
func bufferedMake(pass *analysis.Pass, value ast.Expr) bool {
	call, ok := value.(*ast.CallExpr)
	if !ok || len(call.Args) <= capacityArg {
		return false
	}
	if builtin, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Builtin); !ok || builtin.Name() != "make" {
		return false
	}
	capacity := pass.TypesInfo.Types[call.Args[capacityArg]].Value
	return capacity == nil || constant.Sign(capacity) != 0
}

// bufferCapacity reports whether channel is a variable or struct field to which
// the package assigns only calls to make with a capacity that is not the
// constant zero, or variables and struct fields that hold only such calls.
func bufferCapacity(pass *analysis.Pass, makes map[types.Object][]ast.Expr, channel ast.Expr) bool {
	return holdsBuffered(pass, makes, channelObject(pass, channel), map[types.Object]bool{})
}

// holdsBuffered reports whether every value the package assigns to object
// is a buffered make or a variable or struct field that holds only buffered
// makes. Seen guards against assignments in a cycle, which hold nothing
// known.
func holdsBuffered(pass *analysis.Pass, makes map[types.Object][]ast.Expr, object types.Object, seen map[types.Object]bool) bool {
	if seen[object] {
		return false
	}
	seen[object] = true
	values := makes[object]
	for _, value := range values {
		if !bufferedMake(pass, value) && !holdsBuffered(pass, makes, channelObject(pass, value), seen) {
			return false
		}
	}
	return len(values) > 0
}

// packageMakes maps each variable or struct field that the package assigns
// a value to the values it assigns (see channelMakes).
func packageMakes(pass *analysis.Pass) map[types.Object][]ast.Expr {
	makes := map[types.Object][]ast.Expr{}
	for _, file := range pass.Files {
		for object, values := range channelMakes(pass, file) {
			makes[object] = append(makes[object], values...)
		}
	}
	return makes
}

// escapingSends returns the send statements that are clauses of a select
// that cannot block forever.
func escapingSends(pass *analysis.Pass, uses channelSendUses, body ast.Node) map[*ast.SendStmt]bool {
	escaping := map[*ast.SendStmt]bool{}
	ast.Inspect(body, func(node ast.Node) bool {
		statement, ok := node.(*ast.SelectStmt)
		if !ok || !selectCancellable(pass, uses, statement) {
			return true
		}
		for _, clause := range commClauses(statement) {
			if send, ok := clause.Comm.(*ast.SendStmt); ok {
				escaping[send] = true
			}
		}
		return true
	})
	return escaping
}

func goroutineSend() *analysis.Analyzer {
	return syntax.NewAnalyzer(syntax.RuleInfo(catalog(), goroutineSendID), `Flags a send statement inside a go statement's function literal unless the
send is a clause of a select that cannot block forever (see
select-done), or the channel is a variable or struct field to which
the package (any of its files, tests included when they are part of it)
assigns only make(chan T, n) with n not the constant zero, or variables and
struct fields that themselves hold only such channels, as in respChan :=
make(chan T, 1) then request{respChan: respChan}, in assignments,
declarations or keyed struct literals. Channels made in another package, or
passed in as arguments, count as unbuffered. Not flagged either, because the
send cannot block forever: a send, run at most once (not in a loop or a
nested function literal of the goroutine, which has no goto), on a local
variable that the function starting the goroutine declares with make and
otherwise only receives from, when every path of that function from the go
statement receives from the channel before it returns, panics or reaches
the go statement again. A receive counts as a statement or expression that
always evaluates it, or a select case that receives from the channel and is
taken; one in a function literal or on the right of && or || does not.`, func(pass *analysis.Pass) (any, error) {
		uses := usesOfChannels(pass)
		makes := packageMakes(pass)
		inspector.New(syntax.Handwritten(pass.Files)).WithStack([]ast.Node{(*ast.GoStmt)(nil)},
			func(node ast.Node, push bool, stack []ast.Node) bool {
				if statement, ok := node.(*ast.GoStmt); ok && push {
					checkGoroutineSends(pass, uses, makes, statement, stack)
				}
				return true
			})
		return nil, nil
	})
}

// checkGoroutineSends reports the sends of the function literal that the go
// statement start runs that may block forever. Stack holds the nodes
// enclosing start.
func checkGoroutineSends(pass *analysis.Pass, uses channelSendUses, makes map[types.Object][]ast.Expr, start *ast.GoStmt, stack []ast.Node) {
	literal, ok := start.Call.Fun.(*ast.FuncLit)
	if !ok {
		return
	}
	escaping := escapingSends(pass, uses, literal.Body)
	ast.Inspect(literal.Body, func(node ast.Node) bool {
		send, ok := node.(*ast.SendStmt)
		if ok && !escaping[send] && !bufferCapacity(pass, makes, send.Chan) &&
			!drained(pass, enclosingBody(stack), start, literal, send) {
			pass.Reportf(send.Pos(), "goroutine sends on a channel that may be unbuffered without selecting on ctx.Done()")
		}
		return true
	})
}

// syncCall returns the receiver expression and the name of a function or
// method from package sync that the statement calls or defers. It reports
// false when the statement is no such call.
func syncCall(pass *analysis.Pass, statement ast.Stmt) (string, string, bool) {
	var expr ast.Expr
	switch statement := statement.(type) {
	case *ast.ExprStmt:
		expr = statement.X
	case *ast.DeferStmt:
		expr = statement.Call
	}
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return "", "", false
	}
	callee, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || callee.Pkg() == nil || callee.Pkg().Path() != syncPath {
		return "", "", false
	}
	function := types.ExprString(ast.Unparen(call.Fun))
	return strings.TrimSuffix(function, "."+callee.Name()), callee.Name(), true
}

// lockedReceiver returns the receiver of a statement that calls Lock or
// RLock on a sync.Mutex or sync.RWMutex, and reports whether it does.
func lockedReceiver(pass *analysis.Pass, statement ast.Stmt) (string, bool) {
	receiver, method, ok := syncCall(pass, statement)
	return receiver, ok && acquiresLock(method)
}

// unlockedReceiver returns the receiver of a statement that calls Unlock or
// RUnlock, and reports whether it does.
func unlockedReceiver(pass *analysis.Pass, statement ast.Stmt) (string, bool) {
	receiver, method, ok := syncCall(pass, statement)
	return receiver, ok && strings.HasSuffix(method, "Unlock")
}

// acquiresLock reports whether a sync method acquires a lock.
func acquiresLock(method string) bool {
	return method == "Lock" || method == "RLock"
}

// blockingPackages lists packages whose functions are treated as blocking.
func blockingPackages() []string {
	return []string{concurrencyNetPath, concurrencyHttpPath, "os/exec", "database/sql"}
}

// blocking describes why node blocks, or returns the empty string.
func blocking(pass *analysis.Pass, node ast.Node) string {
	switch node := node.(type) {
	case *ast.SendStmt:
		return "channel send"
	case *ast.UnaryExpr:
		if node.Op == token.ARROW {
			return "channel receive"
		}
	case *ast.CallExpr:
		return blockingCall(pass, node)
	}
	return ""
}

func blockingCall(pass *analysis.Pass, call *ast.CallExpr) string {
	callee, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || callee.Pkg() == nil {
		return ""
	}
	name := callee.FullName()
	if name == "time.Sleep" || name == "(*sync.WaitGroup).Wait" {
		return name
	}
	for _, blockingPackage := range blockingPackages() {
		if callee.Pkg().Path() == blockingPackage {
			return name
		}
	}
	if cancellable(callee.Signature()) {
		return "call taking a context: " + callee.Name()
	}
	return ""
}

// cancellable reports whether a signature takes a context.Context first and
// returns an error last: the shape of a call that waits until its work is
// done or the context is cancelled, and reports the cancellation as its
// error. A function that takes a context but cannot return an error, such
// as one deriving a context or reading a value from it, does not wait on it.
func cancellable(signature *types.Signature) bool {
	params, results := signature.Params(), signature.Results()
	return params.Len() > 0 && syntax.HasNamedElementType(params.At(0).Type(), concurrencyContextPath, "Context") &&
		results.Len() > 0 && types.Identical(results.At(results.Len()-1).Type(), types.Universe.Lookup("error").Type())
}

func lockBlocking() *analysis.Analyzer {
	return syntax.NewAnalyzer(syntax.RuleInfo(catalog(), lockBlockingID), `Flags blocking operations in the statements of a block that follow a Lock
or RLock call on a sync.Mutex or sync.RWMutex, up to the matching Unlock or
RUnlock on the same receiver (or the end of the block when the unlock is
deferred): channel sends and receives, selects that can block, time.Sleep,
sync.WaitGroup.Wait, calls into net, net/http, os/exec and database/sql, and
calls whose first parameter is a context.Context and whose last result is an
error. Calls taking a context that return no error, such as context.WithCancel
or a function deriving a context, do not wait on it and are not flagged.
Function literals and go statements in the region are not entered.`, func(pass *analysis.Pass) (any, error) {
		for _, file := range syntax.Handwritten(pass.Files) {
			ast.Inspect(file, func(node ast.Node) bool {
				if block, ok := node.(*ast.BlockStmt); ok {
					checkLockedRegions(pass, block.List)
				}
				return true
			})
		}
		return nil, nil
	})
}

func checkLockedRegions(pass *analysis.Pass, statements []ast.Stmt) {
	for i, statement := range statements {
		receiver, locked := lockedReceiver(pass, statement)
		if !locked {
			continue
		}
		for _, later := range statements[i+1:] {
			if laterReceiver, unlocked := unlockedReceiver(pass, later); unlocked && laterReceiver == receiver {
				if _, deferred := later.(*ast.DeferStmt); !deferred {
					break
				}
				continue
			}
			reportBlocking(pass, later, receiver)
		}
	}
}

func reportBlocking(pass *analysis.Pass, statement ast.Stmt, receiver string) {
	syntax.InspectFunction(statement, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.GoStmt:
			return false
		case *ast.SelectStmt:
			if !selectEscapes(pass, node) {
				pass.Reportf(node.Pos(), "select while holding %s", receiver)
			}
			for _, clause := range commClauses(node) {
				for _, inner := range clause.Body {
					reportBlocking(pass, inner, receiver)
				}
			}
			return false
		}
		if reason := blocking(pass, node); reason != "" {
			pass.Reportf(node.Pos(), "%s while holding %s", reason, receiver)
		}
		return true
	})
}

func lockOrder() *analysis.Analyzer {
	return syntax.NewAnalyzer(syntax.RuleInfo(catalog(), lockOrderID), `Flags a function declaration that calls Lock or RLock on a sync.Mutex or
sync.RWMutex while it holds a lock on another receiver expression, unless its
doc comment contains the words "lock order". A lock is held from its Lock or
RLock statement to a later Unlock or RUnlock statement on the same receiver
in the same block, or to the end of the block when the unlock is deferred or
missing. Locks taken one after another, each released before the next is
taken, have no order and are not flagged. A lock taken or released inside an
if, for, switch or select body is followed into the statements after it
unless the body ends in a return, branch or panic. Function literals are
checked on their own, holding nothing at their start.`, func(pass *analysis.Pass) (any, error) {
		for _, file := range syntax.Handwritten(pass.Files) {
			for _, declaration := range file.Decls {
				function, ok := declaration.(*ast.FuncDecl)
				if !ok || function.Body == nil || strings.Contains(strings.ToLower(function.Doc.Text()), "lock order") {
					continue
				}
				if locks := nestedLocks(pass, function.Body); len(locks) > 1 {
					pass.Reportf(function.Name.Pos(), "%s takes locks %s without documenting the lock order", function.Name.Name, strings.Join(locks, ", "))
				}
			}
		}
		return nil, nil
	})
}

// nestedLocks returns the distinct receivers that a body, or a function
// literal in it, locks while holding another lock, or holds while locking
// another, in the order they are first involved.
func nestedLocks(pass *analysis.Pass, body *ast.BlockStmt) []string {
	walk := &lockWalk{pass: pass, seen: map[string]bool{}}
	walk.function(body)
	ast.Inspect(body, func(node ast.Node) bool {
		if literal, ok := node.(*ast.FuncLit); ok {
			walk.function(literal.Body)
		}
		return true
	})
	return walk.involved
}

// lockWalk follows the locks held through a function body.
type lockWalk struct {
	pass     *analysis.Pass
	involved []string
	seen     map[string]bool
}

// function walks a function body, which starts holding no locks.
func (w *lockWalk) function(body *ast.BlockStmt) {
	var held []string
	for _, statement := range body.List {
		held = w.statement(statement, held)
	}
}

// statements walks a list of statements holding held, and returns the
// locks held after it.
func (w *lockWalk) statements(list []ast.Stmt, held []string) []string {
	for _, statement := range list {
		held = w.statement(statement, held)
	}
	return held
}

// statement walks one statement holding held, and returns the locks held
// after it.
func (w *lockWalk) statement(statement ast.Stmt, held []string) []string {
	if _, ok := statement.(*ast.ExprStmt); ok {
		if receiver, locked := lockedReceiver(w.pass, statement); locked {
			return w.lock(held, receiver)
		}
		if receiver, unlocked := unlockedReceiver(w.pass, statement); unlocked {
			return slices.DeleteFunc(slices.Clone(held), func(each string) bool { return each == receiver })
		}
	}
	bodies, exhaustive := branches(statement)
	var after []string
	reached := !exhaustive
	if reached {
		after = held
	}
	for _, body := range bodies {
		out := w.statements(body, held)
		if !terminates(body) {
			after = union(after, out)
			reached = true
		}
	}
	if !reached {
		return held
	}
	return after
}

// lock records receiver as nested with the locks already held, and returns
// the locks held after locking it.
func (w *lockWalk) lock(held []string, receiver string) []string {
	if slices.Contains(held, receiver) {
		return held
	}
	if len(held) > 0 {
		for _, each := range append(slices.Clone(held), receiver) {
			if !w.seen[each] {
				w.seen[each] = true
				w.involved = append(w.involved, each)
			}
		}
	}
	return append(slices.Clone(held), receiver)
}

// branches returns the statement lists nested directly in a statement, and
// whether control always passes through one of them.
func branches(statement ast.Stmt) ([][]ast.Stmt, bool) {
	switch statement := statement.(type) {
	case *ast.BlockStmt:
		return [][]ast.Stmt{statement.List}, true
	case *ast.LabeledStmt:
		return [][]ast.Stmt{{statement.Stmt}}, true
	case *ast.IfStmt:
		if statement.Else == nil {
			return [][]ast.Stmt{statement.Body.List}, false
		}
		return [][]ast.Stmt{statement.Body.List, {statement.Else}}, true
	case *ast.ForStmt:
		return [][]ast.Stmt{statement.Body.List}, false
	case *ast.RangeStmt:
		return [][]ast.Stmt{statement.Body.List}, false
	case *ast.SwitchStmt:
		return clauseBodies(statement.Body), false
	case *ast.TypeSwitchStmt:
		return clauseBodies(statement.Body), false
	case *ast.SelectStmt:
		return clauseBodies(statement.Body), false
	}
	return nil, false
}

// clauseBodies returns the bodies of the case clauses of a switch or
// select.
func clauseBodies(body *ast.BlockStmt) [][]ast.Stmt {
	var bodies [][]ast.Stmt
	for _, clause := range body.List {
		switch clause := clause.(type) {
		case *ast.CaseClause:
			bodies = append(bodies, clause.Body)
		case *ast.CommClause:
			bodies = append(bodies, clause.Body)
		}
	}
	return bodies
}

// terminates reports whether a statement list ends in a return, a branch
// statement or a call to panic, so control never reaches the statement
// after the one holding it.
func terminates(list []ast.Stmt) bool {
	if len(list) == 0 {
		return false
	}
	switch last := list[len(list)-1].(type) {
	case *ast.ReturnStmt, *ast.BranchStmt:
		return true
	case *ast.ExprStmt:
		call, ok := last.X.(*ast.CallExpr)
		if !ok {
			return false
		}
		name, ok := call.Fun.(*ast.Ident)
		return ok && name.Name == "panic"
	}
	return false
}

// union returns the receivers in a followed by those in b that a lacks.
func union(a, b []string) []string {
	result := slices.Clone(a)
	for _, each := range b {
		if !slices.Contains(result, each) {
			result = append(result, each)
		}
	}
	return result
}
