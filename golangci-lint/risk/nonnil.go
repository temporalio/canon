package risk

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/cfg"

	"github.com/temporalio/canon/internal/protosyntax"
	"github.com/temporalio/canon/internal/syntax"
)

// panicBuiltin is the built-in function that never returns.
const panicBuiltin = "panic"

// conditionalSuccessors is the number of successors of a block that ends
// in a condition: where it is true, and where it is false.
const conditionalSuccessors = 2

// nonNil is a set of facts known to hold: each key names a local variable
// or a field path rooted at one (see nilFlow.key) whose value is not nil.
// The set of a block no path has reached yet is unknown, the identity of
// the intersection that merges the paths into a block.
type nonNil struct {
	known bool
	keys  map[string]bool
}

func knownNonNil(keys map[string]bool) nonNil {
	return nonNil{known: true, keys: keys}
}

// meet returns the keys in both sets.
func (set nonNil) meet(other nonNil) nonNil {
	if !set.known {
		return other
	}
	return knownNonNil(intersect(set.keys, other.keys))
}

// with returns the set with the keys of extra added.
func (set nonNil) with(extra map[string]bool) nonNil {
	keys := maps.Clone(set.keys)
	if keys == nil {
		keys = map[string]bool{}
	}
	maps.Copy(keys, extra)
	return knownNonNil(keys)
}

func (set nonNil) equal(other nonNil) bool {
	return set.known == other.known && maps.Equal(set.keys, other.keys)
}

// forget removes key and the field paths extending it from the set.
func (set nonNil) forget(key string) {
	delete(set.keys, key)
	set.forgetFields(key)
}

// forgetFields removes the field paths extending key from the set; an
// empty key stands for every field path.
func (set nonNil) forgetFields(key string) {
	for known := range set.keys {
		if strings.HasPrefix(known, key+".") || key == "" && strings.Contains(known, ".") {
			delete(set.keys, known)
		}
	}
}

// nonNilFacts holds what nonNilSelections found.
type nonNilFacts struct {
	// receivers holds the field selections x.f whose operand x is not nil
	// where they are evaluated.
	receivers map[*ast.SelectorExpr]bool
	// values holds the field selections x.f whose own value is not nil
	// where they are evaluated.
	values map[*ast.SelectorExpr]bool
}

// nilFlow finds field selections whose operand, or whose own value, cannot
// be nil where they are evaluated.
type nilFlow struct {
	pass *analysis.Pass
	// tracked holds the local variables whose value only the function
	// declaring them changes, by assignment: no other function assigns
	// them and nothing takes their address.
	tracked map[*types.Var]bool
	// conditions holds the expressions whose truth chooses a path: the
	// conditions of if and for statements and the cases of switch
	// statements without a tag.
	conditions map[ast.Expr]bool
	// comms holds the communications of select clauses that assign what
	// they receive, which the control-flow graph lists before the select:
	// entering it evaluates their right side, but only the chosen clause
	// assigns.
	comms map[ast.Node]bool
	facts nonNilFacts
}

// nonNilSelections returns the field selections x.f, in the package's files
// that are not generated, whose operand x, or whose own value, is a tracked
// local variable or a field path rooted at one (v.a.b) that every path to
// the selection has dereferenced (x.g, *x), compared with nil on the side
// where it is not nil, or assigned &T{...} or new(T), with no assignment
// to it or a path it extends after. Only the function declaring the
// variable may assign it, and nothing may take its address. A call that
// may change a field path forgets it: one given the path's base, or a
// field path the path extends, as an argument or receiver (unless it is a
// message's getter), and any call of a function value.
func nonNilSelections(pass *analysis.Pass) nonNilFacts {
	flow := &nilFlow{
		pass:       pass,
		tracked:    map[*types.Var]bool{},
		conditions: map[ast.Expr]bool{},
		comms:      map[ast.Node]bool{},
		facts: nonNilFacts{
			receivers: map[*ast.SelectorExpr]bool{},
			values:    map[*ast.SelectorExpr]bool{},
		},
	}
	var bodies []*ast.BlockStmt
	declaredIn := map[*types.Var]ast.Node{}
	escapes := map[*types.Var]bool{}
	syntax.Visit(pass, func(node ast.Node, stack []ast.Node) {
		switch node := node.(type) {
		case *ast.BlockStmt:
			switch syntax.ParentOf(stack).(type) {
			case *ast.FuncDecl, *ast.FuncLit:
				bodies = append(bodies, node)
			}
		case *ast.Ident:
			flow.noteIdent(node, stack, declaredIn, escapes)
		case *ast.CommClause:
			flow.comms[node.Comm] = true
		case *ast.IfStmt:
			flow.conditions[node.Cond] = true
		case *ast.ForStmt:
			flow.conditions[node.Cond] = true
		case *ast.SwitchStmt:
			flow.noteCases(node)
		}
	})
	for v, fn := range declaredIn {
		if fn != nil && !escapes[v] {
			flow.tracked[v] = true
		}
	}
	for _, body := range bodies {
		flow.analyze(body)
	}
	return flow.facts
}

// noteCases records the cases of a switch statement without a tag as
// conditions.
func (flow *nilFlow) noteCases(statement *ast.SwitchStmt) {
	if statement.Tag != nil {
		return
	}
	for _, clause := range statement.Body.List {
		if clause, ok := clause.(*ast.CaseClause); ok {
			for _, expr := range clause.List {
				flow.conditions[expr] = true
			}
		}
	}
}

// noteIdent records where a variable is declared, and marks it as
// escaping when ident takes its address or assigns it outside the function
// declaring it.
func (flow *nilFlow) noteIdent(ident *ast.Ident, stack []ast.Node, declaredIn map[*types.Var]ast.Node, escapes map[*types.Var]bool) {
	variable, ok := flow.pass.TypesInfo.ObjectOf(ident).(*types.Var)
	if !ok || variable.IsField() {
		return
	}
	fn := innermostFunc(stack)
	if flow.pass.TypesInfo.Defs[ident] == variable {
		declaredIn[variable] = fn
		return
	}
	elsewhere := fn != declaredIn[variable]
	switch parent := syntax.ParentOf(stack).(type) {
	case *ast.UnaryExpr:
		escapes[variable] = escapes[variable] || parent.Op == token.AND
	case *ast.AssignStmt:
		escapes[variable] = escapes[variable] || elsewhere && slices.Contains(parent.Lhs, ast.Expr(ident))
	case *ast.RangeStmt:
		escapes[variable] = escapes[variable] || elsewhere && (parent.Key == ident || parent.Value == ident)
	}
}

// innermostFunc returns the innermost function declaration or literal on
// the stack, or nil at package level.
func innermostFunc(stack []ast.Node) ast.Node {
	for index := len(stack) - 1; index >= 0; index-- {
		switch fn := stack[index].(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			return fn
		}
	}
	return nil
}

// analyze computes, for every block of the body's control-flow graph, the
// keys known not to be nil on entry, then records the selections each
// block evaluates on them. Function literals in the body are analyzed on
// their own, knowing nothing on entry.
func (flow *nilFlow) analyze(body *ast.BlockStmt) {
	graph := cfg.New(body, func(call *ast.CallExpr) bool { return !protosyntax.IsBuiltin(flow.pass, call.Fun, panicBuiltin) })
	entry := make([]nonNil, len(graph.Blocks))
	entry[0] = knownNonNil(nil)
	for changed := true; changed; {
		changed = false
		for _, block := range graph.Blocks {
			if !entry[block.Index].known {
				continue
			}
			facts := entry[block.Index]
			for _, node := range block.Nodes {
				facts = flow.transfer(facts, node)
			}
			for index, succ := range block.Succs {
				merged := entry[succ.Index].meet(facts.with(flow.branchFacts(block, index)))
				if !merged.equal(entry[succ.Index]) {
					entry[succ.Index] = merged
					changed = true
				}
			}
		}
	}
	for _, block := range graph.Blocks {
		facts := entry[block.Index]
		for _, node := range block.Nodes {
			flow.markSafe(node, facts.keys)
			facts = flow.transfer(facts, node)
		}
	}
}

// branchFacts returns the keys that taking the successor index of a block
// proves not nil: the block ends in a condition, and the successor is taken
// when it is true (index 0) or false.
func (flow *nilFlow) branchFacts(block *cfg.Block, index int) map[string]bool {
	if len(block.Succs) != conditionalSuccessors || len(block.Nodes) == 0 {
		return nil
	}
	cond, ok := block.Nodes[len(block.Nodes)-1].(ast.Expr)
	if !ok || !flow.conditions[cond] {
		return nil
	}
	return flow.whenIs(cond, index == 0)
}

// whenIs returns the keys cond proves not nil when it evaluates to
// outcome.
func (flow *nilFlow) whenIs(cond ast.Expr, outcome bool) map[string]bool {
	switch cond := ast.Unparen(cond).(type) {
	case *ast.UnaryExpr:
		if cond.Op == token.NOT {
			return flow.whenIs(cond.X, !outcome)
		}
	case *ast.BinaryExpr:
		if cond.Op == token.LAND || cond.Op == token.LOR {
			// a && b is true, and a || b false, only when both
			// operands are; otherwise either may have decided it.
			left, right := flow.whenIs(cond.X, outcome), flow.whenIs(cond.Y, outcome)
			if outcome == (cond.Op == token.LAND) {
				maps.Copy(left, right)
				return left
			}
			return intersect(left, right)
		}
		if (cond.Op == token.EQL || cond.Op == token.NEQ) && outcome == (cond.Op == token.NEQ) {
			return flow.comparedWithNil(cond)
		}
	}
	return map[string]bool{}
}

// intersect returns the keys in both sets.
func intersect(left, right map[string]bool) map[string]bool {
	both := map[string]bool{}
	for key := range left {
		if right[key] {
			both[key] = true
		}
	}
	return both
}

// comparedWithNil returns the key of what binary compares with nil, if
// any.
func (flow *nilFlow) comparedWithNil(binary *ast.BinaryExpr) map[string]bool {
	found := map[string]bool{}
	if key, ok := flow.key(binary.X); ok && syntax.IsNil(flow.pass, binary.Y) {
		found[key] = true
	}
	if key, ok := flow.key(binary.Y); ok && syntax.IsNil(flow.pass, binary.X) {
		found[key] = true
	}
	return found
}

// trackedVar returns the tracked variable expr names, or nil.
func (flow *nilFlow) trackedVar(expr ast.Expr) *types.Var {
	obj, _ := syntax.ObjectOf(flow.pass, expr)
	v, _ := obj.(*types.Var)
	if !flow.tracked[v] {
		return nil
	}
	return v
}

// key returns the name of expr as a fact: a tracked variable names itself,
// and a field selection whose operand has a name extends it with the
// field's (v.a.b). It reports false for any other expression.
func (flow *nilFlow) key(expr ast.Expr) (string, bool) {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		if v := flow.trackedVar(expr); v != nil {
			return fmt.Sprintf("%p", v), true
		}
	case *ast.SelectorExpr:
		if selection := flow.pass.TypesInfo.Selections[expr]; selection != nil && selection.Kind() == types.FieldVal {
			if base, ok := flow.key(expr.X); ok {
				return base + "." + expr.Sel.Name, true
			}
		}
	}
	return "", false
}

// markSafe records the field selections node evaluates whose operand, or
// whose own value, is known not to be nil: by facts, and, on the right of
// && and ||, by what the left operand dereferences or proves not nil when
// the right one is evaluated.
func (flow *nilFlow) markSafe(node ast.Node, facts map[string]bool) {
	ast.Inspect(node, func(child ast.Node) bool {
		switch child := child.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BinaryExpr:
			if child.Op == token.LAND || child.Op == token.LOR {
				flow.markSafe(child.X, facts)
				extra := flow.whenIs(child.X, child.Op == token.LAND)
				maps.Copy(extra, flow.dereferences(child.X))
				maps.Copy(extra, facts)
				flow.markSafe(child.Y, extra)
				return false
			}
		case *ast.SelectorExpr:
			if key, ok := flow.dereferenced(child); ok && facts[key] {
				flow.facts.receivers[child] = true
			}
			if key, ok := flow.key(child); ok && facts[key] {
				flow.facts.values[child] = true
			}
		}
		return true
	})
}

// dereferenced returns the key of what expr, a field selection or pointer
// indirection, dereferences, if it has one.
func (flow *nilFlow) dereferenced(expr ast.Expr) (string, bool) {
	switch expr := expr.(type) {
	case *ast.SelectorExpr:
		if selection := flow.pass.TypesInfo.Selections[expr]; selection != nil && selection.Kind() == types.FieldVal {
			return flow.key(expr.X)
		}
	case *ast.StarExpr:
		// A type *T names no variable, so this is an indirection.
		return flow.key(expr.X)
	}
	return "", false
}

// transfer returns the keys known not to be nil after node, given those
// known before it: node adds those it dereferences unconditionally, then
// removes the field paths its calls may change, then removes those it
// assigns, with the paths extending them, then adds those it assigns
// &T{...} or new(T).
func (flow *nilFlow) transfer(facts nonNil, node ast.Node) nonNil {
	evaluated := node
	if assign, ok := node.(*ast.AssignStmt); ok && flow.comms[node] {
		evaluated = assign.Rhs[0]
	}
	after := facts.with(flow.dereferences(evaluated))
	for key, itself := range flow.changedByCalls(evaluated) {
		if itself {
			after.forget(key)
		} else {
			after.forgetFields(key)
		}
	}
	for key, fresh := range flow.assigned(node) {
		after.forget(key)
		if fresh {
			after.keys[key] = true
		}
	}
	return after
}

// changedByCalls returns the keys whose fields the calls node makes may
// change, each mapped to whether the call may change the key itself: a
// call given &p may assign p. A call of a function value may change any
// field, which the empty key stands for. Built-in functions, conversions
// and messages' getters change nothing.
func (flow *nilFlow) changedByCalls(node ast.Node) map[string]bool {
	changed := map[string]bool{}
	ast.Inspect(node, func(child ast.Node) bool {
		call, ok := child.(*ast.CallExpr)
		if _, literal := child.(*ast.FuncLit); literal {
			return false
		}
		if !ok || flow.changesNothing(call) {
			return true
		}
		fn := syntax.CalleeFunc(flow.pass, call)
		if fn == nil {
			changed[""] = false
		}
		operands := slices.Clone(call.Args)
		if selector, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr); isSelector && flow.pass.TypesInfo.Selections[selector] != nil {
			operands = append(operands, selector.X)
		}
		for _, operand := range operands {
			address, taken := ast.Unparen(operand).(*ast.UnaryExpr)
			if taken && address.Op == token.AND {
				operand = address.X
			}
			if key, named := flow.key(operand); named {
				changed[key] = changed[key] || taken && address.Op == token.AND
			}
		}
		return true
	})
	return changed
}

// changesNothing reports whether call is a conversion, a call of a built-in
// function, or a call of a message's getter.
func (flow *nilFlow) changesNothing(call *ast.CallExpr) bool {
	fun := flow.pass.TypesInfo.Types[call.Fun]
	if fun.IsType() || fun.IsBuiltin() {
		return true
	}
	fn := syntax.CalleeFunc(flow.pass, call)
	return fn != nil && isMessageGetter(fn)
}

// dereferences returns the keys that evaluating node always dereferences:
// not in a function literal, whose body does not run here, nor on the
// right of && or ||, which may not be evaluated.
func (flow *nilFlow) dereferences(node ast.Node) map[string]bool {
	gained := map[string]bool{}
	ast.Inspect(node, func(child ast.Node) bool {
		switch child := child.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BinaryExpr:
			if child.Op == token.LAND || child.Op == token.LOR {
				maps.Copy(gained, flow.dereferences(child.X))
				return false
			}
		case ast.Expr:
			if key, ok := flow.dereferenced(child); ok {
				gained[key] = true
			}
		}
		return true
	})
	return gained
}

// assigned returns the keys node assigns, each mapped to whether its new
// value is &T{...} or new(T). A lone identifier is the key or value of a
// range statement or the variable a select case receives into.
func (flow *nilFlow) assigned(node ast.Node) map[string]bool {
	assigned := map[string]bool{}
	note := func(targets, values []ast.Expr) {
		for index, target := range targets {
			if key, ok := flow.key(target); ok {
				assigned[key] = len(values) == len(targets) && flow.isFresh(values[index])
			}
		}
	}
	switch node := node.(type) {
	case *ast.AssignStmt:
		note(node.Lhs, node.Rhs)
	case *ast.ValueSpec:
		targets := make([]ast.Expr, 0, len(node.Names))
		for _, name := range node.Names {
			targets = append(targets, name)
		}
		note(targets, node.Values)
	case *ast.Ident:
		note([]ast.Expr{node}, nil)
	}
	return assigned
}

// isFresh reports whether expr is &T{...} or new(T), a pointer to a new
// variable.
func (flow *nilFlow) isFresh(expr ast.Expr) bool {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.UnaryExpr:
		_, literal := ast.Unparen(expr.X).(*ast.CompositeLit)
		return expr.Op == token.AND && literal
	case *ast.CallExpr:
		return protosyntax.IsBuiltin(flow.pass, expr.Fun, "new")
	}
	return false
}
