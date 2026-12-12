package concurrency

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/cfg"

	"github.com/temporalio/lintx/internal/syntax"
)

func checkConstructorGoroutine(pass *analysis.Pass) {
	bodies := syntax.FunctionBodies(pass.TypesInfo, pass.Files)
	channels, cancelFields := stopSignals(pass)
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, decl := range file.Decls {
			fn, _ := decl.(*ast.FuncDecl)
			if fn == nil || fn.Body == nil || !isConstructor(fn) {
				continue
			}
			declarations := syntax.LocalDeclarations(pass, fn.Body)
			cleanups := cleanupDeclarations(pass, fn.Body, declarations)
			contexts := constructorContexts(pass, fn.Body, cancelFields)
			syntax.InspectShallow(fn.Body, func(node ast.Node) bool {
				statement, ok := node.(*ast.GoStmt)
				if !ok || sharesDeclaration(mentionedDeclarations(pass, statement.Call, declarations), cleanups) {
					return true
				}
				body := syntax.GoroutineBody(pass.TypesInfo, bodies, statement)
				if body != nil && (awaitsClosedField(pass, body, channels) ||
					awaitsContextStop(pass, body, goroutineContexts(pass, statement.Call, contexts(statement)))) {
					return true
				}
				pass.Reportf(statement.Pos(), "%s starts a goroutine; let the caller start it", fn.Name.Name)
				return true
			})
		}
	}
}

// stopSignals returns the struct fields that a method of the package uses to
// stop something: channel fields it closes, as Stop closes p.stopCh, and
// cancel function fields it calls on its receiver, as InitiateShutdown calls
// pool.stopFn().
func stopSignals(pass *analysis.Pass) (channels, cancels map[*types.Var]bool) {
	channels, cancels = map[*types.Var]bool{}, map[*types.Var]bool{}
	for _, decl := range syntax.FuncDecls(pass.Files) {
		if decl.Recv == nil {
			continue
		}
		ast.Inspect(decl.Body, func(node ast.Node) bool {
			if call, ok := node.(*ast.CallExpr); ok && syntax.IsBuiltinCall(pass, call, "close") {
				channels[fieldOf(pass, call.Args[0])] = true
			}
			return true
		})
		fn, _ := pass.TypesInfo.Defs[decl.Name].(*types.Func)
		syntax.InspectShallow(decl.Body, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && fn != nil &&
				syntax.IdentObject(pass, ast.Unparen(sel.X)) == fn.Signature().Recv() {
				field := fieldOf(pass, sel)
				if field != nil && (isContextType(field.Type(), "CancelFunc") || isContextType(field.Type(), "CancelCauseFunc")) {
					cancels[field] = true
				}
			}
			return true
		})
	}
	delete(channels, nil)
	return channels, cancels
}

type contextTarget struct {
	object types.Object
	field  *types.Var
}

func contextTargetOf(pass *analysis.Pass, expr ast.Expr) contextTarget {
	if selector, ok := ast.Unparen(expr).(*ast.SelectorExpr); ok {
		return contextTarget{syntax.IdentObject(pass, ast.Unparen(selector.X)), fieldOf(pass, selector)}
	}
	return contextTarget{object: syntax.IdentObject(pass, ast.Unparen(expr))}
}

func constructorContexts(pass *analysis.Pass, body *ast.BlockStmt, cancelFields map[*types.Var]bool) func(*ast.GoStmt) map[contextTarget]bool {
	empty := func(*ast.GoStmt) map[contextTarget]bool { return nil }
	if len(cancelFields) == 0 {
		return empty
	}
	writes := contextWrites(pass, body)
	pairs := map[types.Object]types.Object{}
	instances := map[types.Object]*ast.CompositeLit{}
	stores := map[contextTarget]ast.Expr{}
	for _, stmt := range body.List {
		switch stmt := stmt.(type) {
		case *ast.AssignStmt:
			recordConstructorValues(pass, stmt.Lhs, stmt.Rhs, writes, pairs, instances, stores)
		case *ast.DeclStmt:
			if decl, ok := stmt.Decl.(*ast.GenDecl); ok && decl.Tok == token.VAR {
				for _, spec := range decl.Specs {
					value := spec.(*ast.ValueSpec)
					var names []ast.Expr
					for _, name := range value.Names {
						names = append(names, name)
					}
					recordConstructorValues(pass, names, value.Values, writes, pairs, instances, stores)
				}
			}
		}
	}
	if len(pairs) == 0 {
		return empty
	}
	jumps := false
	syntax.InspectShallow(body, func(node ast.Node) bool {
		if branch, ok := node.(*ast.BranchStmt); ok && branch.Tok == token.GOTO {
			jumps = true
		}
		return !jumps
	})
	if jumps {
		return empty
	}
	escapes := constructorInstanceEscapes(pass, body)
	graph := cfg.New(body, func(*ast.CallExpr) bool { return true })
	return func(statement *ast.GoStmt) map[contextTarget]bool {
		var contexts map[contextTarget]bool
		for _, ret := range returnsAfter(graph, statement) {
			result := map[contextTarget]bool{}
			for _, expr := range ret.Results {
				instance := syntax.IdentObject(pass, ast.Unparen(expr))
				literal := constructorLiteral(expr)
				if instance != nil {
					literal = instances[instance]
				}
				if instance != nil && (escapes[instance] || writes[contextTarget{object: instance}] != 0) {
					continue
				}
				fields := returnedFields(pass, instance, literal, ret.Pos(), writes, stores)
				stored := map[types.Object]bool{}
				for field, value := range fields {
					if cancelFields[field] {
						stored[syntax.IdentObject(pass, ast.Unparen(value))] = true
					}
				}
				for ctx, cancel := range pairs {
					if ctx.Pos() >= statement.Pos() || !stored[cancel] {
						continue
					}
					result[contextTarget{object: ctx}] = true
					for field, value := range fields {
						if instance != nil && value.Pos() < statement.Pos() && syntax.IdentObject(pass, ast.Unparen(value)) == ctx {
							result[contextTarget{instance, field}] = true
						}
					}
				}
			}
			if contexts == nil {
				contexts = result
			} else {
				maps.DeleteFunc(contexts, func(target contextTarget, _ bool) bool { return !result[target] })
			}
		}
		return contexts
	}
}

func constructorInstanceEscapes(pass *analysis.Pass, body *ast.BlockStmt) map[types.Object]bool {
	escapes := map[types.Object]bool{}
	ast.PreorderStack(body, nil, func(node ast.Node, stack []ast.Node) bool {
		ident, ok := node.(*ast.Ident)
		if !ok {
			return true
		}
		variable, _ := pass.TypesInfo.Uses[ident].(*types.Var)
		if variable == nil {
			return true
		}
		for len(stack) > 0 {
			if _, ok := stack[len(stack)-1].(*ast.ParenExpr); !ok {
				break
			}
			stack = stack[:len(stack)-1]
		}
		switch parent := stack[len(stack)-1].(type) {
		case *ast.ReturnStmt:
			if !slices.ContainsFunc(stack, func(node ast.Node) bool {
				_, nested := node.(*ast.FuncLit)
				return nested
			}) {
				return true
			}
		case *ast.SelectorExpr:
			if selection := pass.TypesInfo.Selections[parent]; selection != nil && selection.Kind() == types.FieldVal {
				return true
			}
			if len(stack) >= 3 {
				call, _ := stack[len(stack)-2].(*ast.CallExpr)
				goStmt, _ := stack[len(stack)-3].(*ast.GoStmt)
				if goStmt != nil && goStmt.Call == call && ast.Unparen(call.Fun) == parent {
					return true
				}
			}
		}
		escapes[variable] = true
		return true
	})
	return escapes
}

func contextWrites(pass *analysis.Pass, body *ast.BlockStmt) map[contextTarget]int {
	writes := map[contextTarget]int{}
	record := func(expr ast.Expr) {
		if ident := syntax.IdentOf(expr); ident != nil && pass.TypesInfo.Defs[ident] != nil {
			return
		}
		if target := contextTargetOf(pass, expr); target.object != nil {
			writes[target]++
		}
	}
	syntax.ModifiedTargets(body, record)
	ast.Inspect(body, func(node ast.Node) bool {
		if loop, ok := node.(*ast.RangeStmt); ok && loop.Tok == token.ASSIGN {
			record(loop.Key)
			record(loop.Value)
		}
		return true
	})
	return writes
}

func recordConstructorValues(pass *analysis.Pass, targets, values []ast.Expr, writes map[contextTarget]int, pairs map[types.Object]types.Object, instances map[types.Object]*ast.CompositeLit, stores map[contextTarget]ast.Expr) {
	if len(targets) == 2 && len(values) == 1 {
		ctx, cancel := pass.TypesInfo.Defs[syntax.IdentOf(targets[0])], pass.TypesInfo.Defs[syntax.IdentOf(targets[1])]
		call, _ := ast.Unparen(values[0]).(*ast.CallExpr)
		if ctx != nil && cancel != nil && writes[contextTarget{object: ctx}] == 0 && writes[contextTarget{object: cancel}] == 0 &&
			isContextType(ctx.Type(), "Context") && contextPair(pass, call) {
			pairs[ctx] = cancel
		}
	}
	if len(targets) != len(values) {
		return
	}
	for i, expr := range targets {
		target := contextTargetOf(pass, expr)
		if target.object == nil {
			continue
		}
		if target.field != nil && writes[target] == 1 {
			stores[target] = values[i]
		}
		if target.field == nil && pass.TypesInfo.Defs[syntax.IdentOf(expr)] != nil && writes[target] == 0 {
			if literal := constructorLiteral(values[i]); literal != nil {
				instances[target.object] = literal
			}
		}
	}
}

func constructorLiteral(expr ast.Expr) *ast.CompositeLit {
	expr = ast.Unparen(expr)
	if address, ok := expr.(*ast.UnaryExpr); ok && address.Op == token.AND {
		expr = ast.Unparen(address.X)
	}
	literal, _ := expr.(*ast.CompositeLit)
	return literal
}

// returnedFields maps each struct field to the value the constructor stores
// in it by a keyed struct literal or by assignment to the returned instance.
func returnedFields(pass *analysis.Pass, instance types.Object, literal *ast.CompositeLit, before token.Pos, writes map[contextTarget]int, stores map[contextTarget]ast.Expr) map[*types.Var]ast.Expr {
	fields := map[*types.Var]ast.Expr{}
	if literal != nil {
		for _, element := range literal.Elts {
			if keyed, ok := element.(*ast.KeyValueExpr); ok {
				field, _ := pass.TypesInfo.Uses[syntax.IdentOf(keyed.Key)].(*types.Var)
				if field != nil && field.IsField() && writes[contextTarget{instance, field}] == 0 {
					fields[field] = keyed.Value
				}
			}
		}
	}
	if instance != nil {
		for target, value := range stores {
			if target.object == instance && value.Pos() < before {
				fields[target.field] = value
			}
		}
	}
	return fields
}

func returnsAfter(graph *cfg.CFG, statement *ast.GoStmt) []*ast.ReturnStmt {
	var returns []*ast.ReturnStmt
	seen := map[*cfg.Block]bool{}
	var visit func(*cfg.Block)
	visit = func(block *cfg.Block) {
		if seen[block] {
			return
		}
		seen[block] = true
		if ret := block.Return(); ret != nil {
			returns = append(returns, ret)
		}
		for _, next := range block.Succs {
			visit(next)
		}
	}
	for _, block := range graph.Blocks {
		if block.Live && slices.Contains(block.Nodes, ast.Node(statement)) {
			visit(block)
			break
		}
	}
	return returns
}

func contextPair(pass *analysis.Pass, call *ast.CallExpr) bool {
	if call == nil {
		return false
	}
	fn := syntax.CalleeFunc(pass, call)
	for _, name := range []string{"WithCancel", "WithCancelCause", "WithTimeout", "WithTimeoutCause", "WithDeadline", "WithDeadlineCause"} {
		if syntax.IsPackageFunc(fn, "context", name) {
			return true
		}
	}
	return false
}

func isContextType(t types.Type, name string) bool {
	named := syntax.NamedOf(t)
	return named != nil && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "context" && named.Obj().Name() == name
}

func goroutineContexts(pass *analysis.Pass, call *ast.CallExpr, contexts map[contextTarget]bool) map[contextTarget]bool {
	if len(contexts) == 0 {
		return nil
	}
	sig := syntax.Signature(pass.TypesInfo.TypeOf(call.Fun))
	if sig == nil {
		return contexts
	}
	mapped := maps.Clone(contexts)
	for i, arg := range call.Args {
		if i < sig.Params().Len() {
			mapContextTarget(pass, arg, sig.Params().At(i), contexts, mapped)
		}
	}
	if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		if selection := pass.TypesInfo.Selections[selector]; selection != nil && selection.Kind() == types.MethodVal {
			if fn := syntax.CalleeFunc(pass, call); fn != nil {
				mapContextTarget(pass, selector.X, fn.Signature().Recv(), contexts, mapped)
			}
		}
	}
	return mapped
}

func mapContextTarget(pass *analysis.Pass, arg ast.Expr, param *types.Var, contexts, mapped map[contextTarget]bool) {
	actual := contextTargetOf(pass, arg)
	if contexts[actual] {
		mapped[contextTarget{object: param}] = true
	}
	if actual.field == nil && actual.object != nil {
		for target := range contexts {
			if target.object == actual.object && target.field != nil {
				mapped[contextTarget{param, target.field}] = true
			}
		}
	}
}

// fieldOf returns the struct field a selector expression selects, or nil.
func fieldOf(pass *analysis.Pass, expr ast.Expr) *types.Var {
	selector, _ := ast.Unparen(expr).(*ast.SelectorExpr)
	if selector == nil {
		return nil
	}
	field, _ := pass.TypesInfo.Uses[selector.Sel].(*types.Var)
	return field
}

func awaitsClosedField(pass *analysis.Pass, body *ast.BlockStmt, channels map[*types.Var]bool) bool {
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		if receive, ok := node.(*ast.UnaryExpr); ok && receive.Op == token.ARROW && channels[fieldOf(pass, receive.X)] {
			found = true
		}
		return !found
	})
	return found
}

// awaitsContextStop checks that a receive from the context's Done channel
// leads out of the goroutine. Merely evaluating Done, or leaving a select
// case and continuing to loop, does not make cancellation stop the goroutine.
// The check is local to this body and assumes calls return.
func awaitsContextStop(pass *analysis.Pass, body *ast.BlockStmt, contexts map[contextTarget]bool) bool {
	if len(contexts) == 0 {
		return false
	}
	writes := contextWrites(pass, body)
	cancellation := func(receive *ast.UnaryExpr) bool {
		call, _ := ast.Unparen(receive.X).(*ast.CallExpr)
		if call == nil || !isContextDone(syntax.CalleeFunc(pass, call)) {
			return false
		}
		selector, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if selector == nil {
			return false
		}
		target := contextTargetOf(pass, selector.X)
		return contexts[target] && writes[target] == 0 && writes[contextTarget{object: target.object}] == 0
	}
	comms := map[ast.Node]bool{}
	syntax.InspectShallow(body, func(node ast.Node) bool {
		if clause, ok := node.(*ast.CommClause); ok && clause.Comm != nil {
			comms[clause.Comm] = true
		}
		return true
	})
	graph := cfg.New(body, func(*ast.CallExpr) bool { return true })
	seen := map[*cfg.Block]bool{}
	var findsExit func(*cfg.Block) bool
	findsExit = func(block *cfg.Block) bool {
		if seen[block] {
			return false
		}
		seen[block] = true
		if block.Kind == cfg.KindSelectCaseBody {
			clause := block.Stmt.(*ast.CommClause)
			if receivesCancellation(clause.Comm, cancellation) && exitsAfterStop(block, 0, comms, cancellation) {
				return true
			}
		}
		for i, node := range block.Nodes {
			if comms[node] {
				continue
			}
			if otherChannelWait(node, cancellation) {
				return false
			}
			if receivesCancellation(node, cancellation) && exitsAfterStop(block, i+1, comms, cancellation) {
				return true
			}
		}
		return slices.ContainsFunc(block.Succs, findsExit)
	}
	return findsExit(graph.Blocks[0])
}

func receivesCancellation(node ast.Node, cancellation func(*ast.UnaryExpr) bool) bool {
	var values []ast.Expr
	switch node := node.(type) {
	case *ast.ExprStmt:
		values = []ast.Expr{node.X}
	case *ast.AssignStmt:
		values = node.Rhs
	case *ast.ValueSpec:
		values = node.Values
	case *ast.ReturnStmt:
		values = node.Results
	}
	if len(values) != 1 {
		return false
	}
	receive, _ := ast.Unparen(values[0]).(*ast.UnaryExpr)
	return receive != nil && receive.Op == token.ARROW && cancellation(receive)
}

func otherChannelWait(node ast.Node, cancellation func(*ast.UnaryExpr) bool) bool {
	if _, sends := node.(*ast.SendStmt); sends {
		return true
	}
	found := false
	syntax.InspectShallow(node, func(node ast.Node) bool {
		if receive, ok := node.(*ast.UnaryExpr); ok && receive.Op == token.ARROW && !cancellation(receive) {
			found = true
		}
		return !found
	})
	return found
}

func exitsAfterStop(block *cfg.Block, start int, comms map[ast.Node]bool, cancellation func(*ast.UnaryExpr) bool) bool {
	checked := map[*cfg.Block]bool{}
	var exits func(*cfg.Block, int) bool
	exits = func(block *cfg.Block, start int) bool {
		if result, ok := checked[block]; ok {
			return result
		}
		checked[block] = false
		for _, node := range block.Nodes[start:] {
			if comms[node] || otherChannelWait(node, cancellation) {
				return false
			}
		}
		for _, next := range block.Succs {
			if !exits(next, 0) {
				return false
			}
		}
		checked[block] = block.Return() != nil || len(block.Succs) != 0
		return checked[block]
	}
	return exits(block, start)
}

// isContextDone reports whether fn is context.Context's Done method.
func isContextDone(fn *types.Func) bool {
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == "context" && fn.Name() == "Done"
}
