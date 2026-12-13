package risk

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/canon/internal/entrypoint"
	"github.com/temporalio/canon/internal/syntax"
)

func checkNotifyContext(pass *analysis.Pass, runName string) {
	if pass.Pkg.Name() != entrypoint.EntryPointName {
		return
	}
	mainDecl, ok := syntax.FindFunc(pass, entrypoint.EntryPointName)
	if !ok {
		return
	}
	runDecl, _ := syntax.FindFunc(pass, runName)
	bodies := syntax.FunctionBodies(pass.TypesInfo, syntax.Handwritten(pass.Files))
	flow := signalFlow{pass: pass, main: mainDecl.Body, bodies: bodies, effects: map[*ast.BlockStmt]signalEffects{}}
	if runDecl != nil {
		flow.run = pass.TypesInfo.Defs[runDecl.Name]
	}
	used := map[*ast.CallExpr]bool{}
	var registrations []*ast.CallExpr
	seen := map[*ast.BlockStmt]bool{}
	var visit func(*ast.BlockStmt)
	visit = func(body *ast.BlockStmt) {
		if body == nil || seen[body] {
			return
		}
		seen[body] = true
		maps.Copy(used, flow.summarize(body).used)
		ast.Inspect(body, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.CallExpr:
				if syntax.Called(signalNotify, pass, node) {
					registrations = append(registrations, node)
				}
				if fn, ok := ast.Unparen(node.Fun).(*ast.FuncLit); ok {
					visit(fn.Body)
				} else {
					visit(bodies[typeutil.Callee(pass.TypesInfo, node)])
				}
			}
			return true
		})
	}
	visit(mainDecl.Body)
	handled := callsNotifyContext(pass, mainDecl)
	if runDecl != nil {
		visit(runDecl.Body)
		handled = handled || callsNotifyContext(pass, runDecl)
	}
	for _, registration := range registrations {
		if !used[registration] {
			pass.Reportf(registration.Pos(), "use signal.NotifyContext so that termination cancels the context run receives")
		}
	}
	if !handled && len(used) == 0 && hasWorkToCancel(pass) {
		pass.Reportf(mainDecl.Name.Pos(), "handle termination with signal.NotifyContext in main or %s", runName)
	}
}

var signalNotify = syntax.Qualified{Package: entrypoint.SignalPath, Name: "Notify"}

type signalFlow struct {
	pass    *analysis.Pass
	main    *ast.BlockStmt
	run     types.Object
	bodies  map[types.Object]*ast.BlockStmt
	effects map[*ast.BlockStmt]signalEffects
}

type signalEffects struct {
	used     map[*ast.CallExpr]bool
	returned map[int]signalValue
}

type signalChannel struct {
	registrations []*ast.CallExpr
}

type signalContext struct {
	registrations []*ast.CallExpr
}

type signalValue struct {
	channel *signalChannel
	context *signalContext
	cancel  *signalContext
}

func (flow signalFlow) summarize(body *ast.BlockStmt) signalEffects {
	if body == nil {
		return signalEffects{}
	}
	if effects, done := flow.effects[body]; done {
		return effects
	}
	flow.effects[body] = signalEffects{}
	pass := flow.pass
	effects := signalEffects{used: map[*ast.CallExpr]bool{}}
	bindings := map[types.Object]signalValue{}
	lastWrites := signalWrites(pass, body)
	var run types.Object
	if body == flow.main {
		run = flow.run
	}
	markUse := func(node ast.Node, bindings map[types.Object]signalValue) {
		flow.markUse(node, bindings, effects.used, run)
	}
	conditionalReturn := false
	for _, statement := range body.List {
		switch node := statement.(type) {
		case *ast.AssignStmt:
			markUse(node, bindings)
			values := flow.values(node.Rhs, len(node.Lhs), bindings)
			for i, lhs := range node.Lhs {
				if object := signalObject(pass, lhs); object != nil {
					bindings[object] = values[i]
				}
			}
		case *ast.DeclStmt:
			markUse(node, bindings)
			if decl, ok := node.Decl.(*ast.GenDecl); ok && decl.Tok == token.VAR {
				for _, spec := range decl.Specs {
					spec := spec.(*ast.ValueSpec)
					values := flow.values(spec.Values, len(spec.Names), bindings)
					for i, name := range spec.Names {
						bindings[signalObject(pass, name)] = values[i]
					}
				}
			}
		case *ast.ExprStmt:
			markUse(node, bindings)
			if call, ok := ast.Unparen(node.X).(*ast.CallExpr); ok && syntax.Called(signalNotify, pass, call) {
				if channel := signalBinding(pass, call.Args[0], bindings).channel; channel != nil {
					channel.registrations = append(channel.registrations, call)
				}
			}
		case *ast.GoStmt:
			markUse(node, bindings)
			if fn, ok := ast.Unparen(node.Call.Fun).(*ast.FuncLit); ok {
				captures := maps.Clone(bindings)
				for object, position := range lastWrites {
					if position >= node.Pos() {
						delete(captures, object)
					}
				}
				if !linkSignalCancellation(pass, fn.Body, captures) {
					markUse(fn.Body, captures)
				}
			}
		case *ast.ReturnStmt:
			markUse(node, bindings)
			if !conditionalReturn {
				effects.returned = flow.returnValues(node.Results, bindings)
			}
		default:
			for object := range signalWrites(pass, statement) {
				delete(bindings, object)
			}
			markUse(statement, bindings)
			ast.Inspect(statement, func(n ast.Node) bool {
				if _, literal := n.(*ast.FuncLit); literal {
					return false
				}
				if _, returns := n.(*ast.ReturnStmt); returns {
					conditionalReturn = true
				}
				return true
			})
		}
	}
	flow.effects[body] = effects
	return effects
}

func (flow signalFlow) values(rhs []ast.Expr, count int, bindings map[types.Object]signalValue) []signalValue {
	values := make([]signalValue, count)
	if len(rhs) == 1 {
		if call, ok := ast.Unparen(rhs[0]).(*ast.CallExpr); ok {
			if count == 2 && (syntax.Called(syntax.Qualified{Package: entrypoint.ContextPath, Name: "WithCancel"}, flow.pass, call) ||
				syntax.Called(syntax.Qualified{Package: entrypoint.ContextPath, Name: "WithCancelCause"}, flow.pass, call)) {
				ctx := &signalContext{}
				return []signalValue{{context: ctx}, {cancel: ctx}}
			}
			for index, value := range flow.callReturns(call) {
				if index < count {
					values[index] = value
				}
			}
			if count != 1 || values[0].context != nil {
				return values
			}
		}
	}
	if len(rhs) == count {
		for i, expr := range rhs {
			values[i] = signalBinding(flow.pass, expr, bindings)
		}
	}
	return values
}

func (flow signalFlow) returnValues(results []ast.Expr, bindings map[types.Object]signalValue) map[int]signalValue {
	if len(results) == 1 {
		if call, ok := ast.Unparen(results[0]).(*ast.CallExpr); ok {
			return flow.callReturns(call)
		}
	}
	returned := map[int]signalValue{}
	for i, result := range results {
		if ctx := bindings[signalObject(flow.pass, result)].context; ctx != nil && len(ctx.registrations) > 0 {
			returned[i] = signalValue{context: ctx}
		}
	}
	return returned
}

func (flow signalFlow) callReturns(call *ast.CallExpr) map[int]signalValue {
	return flow.summarize(flow.bodies[typeutil.Callee(flow.pass.TypesInfo, call)]).returned
}

func signalBinding(pass *analysis.Pass, expr ast.Expr, bindings map[types.Object]signalValue) signalValue {
	object := signalObject(pass, expr)
	binding := bindings[object]
	if binding.channel == nil {
		if t := pass.TypesInfo.TypeOf(expr); t != nil {
			if _, channel := t.Underlying().(*types.Chan); channel {
				binding.channel = &signalChannel{}
				if object != nil {
					bindings[object] = binding
				}
			}
		}
	}
	return binding
}

func (flow signalFlow) markUse(node ast.Node, bindings map[types.Object]signalValue, used map[*ast.CallExpr]bool, run types.Object) {
	pass := flow.pass
	mark := func(expr ast.Expr) {
		value := bindings[signalObject(pass, expr)]
		if call, ok := ast.Unparen(expr).(*ast.CallExpr); ok {
			value = flow.callReturns(call)[0]
		}
		if ctx := value.context; ctx != nil {
			for _, registration := range ctx.registrations {
				used[registration] = true
			}
		}
	}
	ast.Inspect(node, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if entrypoint.IsConversion(pass, node) {
				break
			}
			callee := typeutil.Callee(pass.TypesInfo, node)
			if run != nil && callee != run {
				break
			}
			if callee != nil && callee.Pkg() != nil && callee.Pkg().Path() == entrypoint.ContextPath {
				break
			}
			t := pass.TypesInfo.TypeOf(node.Fun)
			if t == nil {
				break
			}
			sig, ok := t.Underlying().(*types.Signature)
			if !ok {
				break
			}
			for i, arg := range node.Args {
				if i < sig.Params().Len() && syntax.ContextType().Named(sig.Params().At(i).Type()) {
					mark(arg)
				}
			}
		case *ast.UnaryExpr:
			if call, ok := ast.Unparen(node.X).(*ast.CallExpr); ok && node.Op == token.ARROW {
				if method, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && method.Sel.Name == "Done" {
					mark(method.X)
				}
			}
		}
		return true
	})
}

func signalWrites(pass *analysis.Pass, node ast.Node) map[types.Object]token.Pos {
	writes := map[types.Object]token.Pos{}
	ast.Inspect(node, func(n ast.Node) bool {
		var targets []ast.Expr
		switch node := n.(type) {
		case *ast.AssignStmt:
			targets = node.Lhs
		case *ast.RangeStmt:
			targets = []ast.Expr{node.Key, node.Value}
		case *ast.UnaryExpr:
			if node.Op == token.AND {
				targets = []ast.Expr{node.X}
			}
		}
		for _, target := range targets {
			if object := signalObject(pass, target); object != nil {
				writes[object] = max(writes[object], target.Pos())
			}
		}
		return true
	})
	return writes
}

func linkSignalCancellation(pass *analysis.Pass, body *ast.BlockStmt, captures map[types.Object]signalValue) bool {
	registered := map[types.Object]*signalChannel{}
	for object, value := range captures {
		if value.channel != nil && len(value.channel.registrations) > 0 {
			registered[object] = value.channel
		}
	}
	linked := false
	for object, value := range captures {
		if value.cancel != nil {
			if channel := cancelsOnSignal(pass, body.List, object, registered); channel != nil {
				value.cancel.registrations = append(value.cancel.registrations, channel.registrations...)
				linked = true
			}
		}
	}
	return linked
}

func cancelsOnSignal(pass *analysis.Pass, statements []ast.Stmt, cancel types.Object, registered map[types.Object]*signalChannel) *signalChannel {
	cancels := func(statement ast.Stmt) bool {
		expression, _ := statement.(*ast.ExprStmt)
		if expression == nil {
			return false
		}
		call, _ := ast.Unparen(expression.X).(*ast.CallExpr)
		return call != nil && signalObject(pass, call.Fun) == cancel
	}
	receives := func(statement ast.Stmt) *signalChannel {
		var expr ast.Expr
		switch node := statement.(type) {
		case *ast.ExprStmt:
			expr = node.X
		case *ast.AssignStmt:
			if len(node.Rhs) == 1 {
				expr = node.Rhs[0]
			}
		}
		if recv, ok := ast.Unparen(expr).(*ast.UnaryExpr); ok && recv.Op == token.ARROW {
			return registered[signalObject(pass, recv.X)]
		}
		return nil
	}
	for i, statement := range statements {
		if notify := receives(statement); notify != nil && i+1 < len(statements) && cancels(statements[i+1]) {
			return notify
		}
		if selectStmt, ok := statement.(*ast.SelectStmt); ok {
			if slices.ContainsFunc(selectStmt.Body.List, func(branch ast.Stmt) bool {
				return branch.(*ast.CommClause).Comm == nil
			}) {
				continue
			}
			for _, branch := range selectStmt.Body.List {
				clause := branch.(*ast.CommClause)
				if notify := receives(clause.Comm); notify != nil && slices.ContainsFunc(clause.Body, cancels) {
					return notify
				}
			}
		}
	}
	return nil
}

func signalObject(pass *analysis.Pass, expr ast.Expr) types.Object {
	ident, _ := ast.Unparen(expr).(*ast.Ident)
	return pass.TypesInfo.ObjectOf(ident)
}
