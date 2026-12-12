package concurrency

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/cfg"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/syntax"
)

// drain decides whether the function that starts a goroutine always
// receives what the goroutine sends, so the send cannot block forever.
type drain struct {
	pass    *analysis.Pass
	channel *types.Var
	start   *ast.GoStmt
	seen    map[*cfg.Block]bool
	// comms holds the communications of select clauses, which the
	// control-flow graph lists before the select although only the chosen
	// one happens.
	comms map[ast.Node]bool
}

// drained reports whether send, in the function literal of the go statement
// start, which body encloses, sends at most once on a channel that the
// function enclosing start always receives from before it returns or runs
// start again. The channel must be a local variable of body made by make,
// that body uses only in send and in receives, so nothing else sends on it;
// the send must not be in a loop or a nested function literal of the
// goroutine, nor may the goroutine have a goto that could repeat it.
func drained(pass *analysis.Pass, body *ast.BlockStmt, start *ast.GoStmt, literal *ast.FuncLit, send *ast.SendStmt) bool {
	channel, ok := localChannel(pass, body, send)
	if !ok || !runsOnce(literal.Body, send) {
		return false
	}
	flow := cfg.New(body, func(call *ast.CallExpr) bool {
		builtin, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Builtin)
		return !ok || builtin.Name() != "panic"
	})
	check := &drain{pass: pass, channel: channel, start: start, seen: map[*cfg.Block]bool{}, comms: map[ast.Node]bool{}}
	ast.Inspect(body, func(node ast.Node) bool {
		if clause, ok := node.(*ast.CommClause); ok {
			check.comms[clause.Comm] = true
		}
		return true
	})
	var holder *cfg.Block
	index := 0
	for _, block := range flow.Blocks {
		if at := slices.Index(block.Nodes, ast.Node(start)); at >= 0 {
			holder, index = block, at
		}
	}
	return check.from(holder, index+1)
}

// localChannel returns the variable send sends on when it is declared in
// body with a call to make as its value and every other use of it in the
// package is a receive.
func localChannel(pass *analysis.Pass, body *ast.BlockStmt, send *ast.SendStmt) (*types.Var, bool) {
	ident, ok := ast.Unparen(send.Chan).(*ast.Ident)
	if !ok {
		return nil, false
	}
	channel, ok := pass.TypesInfo.Uses[ident].(*types.Var)
	if !ok || channel.Pos() < body.Pos() || channel.Pos() >= body.End() {
		return nil, false
	}
	made, only := false, true
	var visit func(ast.Node) bool
	visit = func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			made = made || declaresMade(pass, node.Lhs, node.Rhs, channel)
		case *ast.ValueSpec:
			names := make([]ast.Expr, 0, len(node.Names))
			for _, name := range node.Names {
				names = append(names, name)
			}
			made = made || declaresMade(pass, names, node.Values, channel)
		case *ast.SendStmt:
			if isVar(pass, node.Chan, channel) {
				only = only && node == send
				ast.Inspect(node.Value, visit)
				return false
			}
		case *ast.UnaryExpr:
			if node.Op == token.ARROW && isVar(pass, node.X, channel) {
				return false
			}
		case *ast.Ident:
			only = only && pass.TypesInfo.Uses[node] != channel
		}
		return true
	}
	ast.Inspect(body, visit)
	return channel, made && only
}

// declaresMade reports whether the assignment or declaration of names to
// values gives channel a call to make as its value.
func declaresMade(pass *analysis.Pass, names, values []ast.Expr, channel *types.Var) bool {
	for index, name := range names {
		ident, ok := name.(*ast.Ident)
		if ok && pass.TypesInfo.Defs[ident] == channel && len(values) == len(names) {
			call, ok := values[index].(*ast.CallExpr)
			if !ok {
				return false
			}
			builtin, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Builtin)
			return ok && builtin.Name() == "make"
		}
	}
	return false
}

// isVar reports whether expr is an identifier, possibly parenthesized,
// naming v.
func isVar(pass *analysis.Pass, expr ast.Expr, v *types.Var) bool {
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	return ok && pass.TypesInfo.Uses[ident] == v
}

// runsOnce reports whether send runs at most once each time body runs: it
// is not in a loop or a function literal inside body, and body has no goto.
func runsOnce(body *ast.BlockStmt, send *ast.SendStmt) bool {
	found, jumps := false, false
	ast.Inspect(body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.FuncLit:
			return false
		}
		found = found || node == send
		return true
	})
	ast.Inspect(body, func(node ast.Node) bool {
		branch, ok := node.(*ast.BranchStmt)
		jumps = jumps || ok && branch.Tok == token.GOTO
		return true
	})
	return found && !jumps
}

// from reports whether every path from the node at index in block receives
// from the channel before it leaves the function or reaches the go
// statement again.
func (check *drain) from(block *cfg.Block, index int) bool {
	for _, node := range block.Nodes[index:] {
		if node == check.start {
			return false
		}
		if !check.comms[node] && check.receives(node) {
			return true
		}
	}
	if len(block.Succs) == 0 {
		// The block after the last clause of a select without a default
		// is never reached: the select waits for a clause instead.
		return block.Kind == cfg.KindSelectAfterCase
	}
	for _, next := range block.Succs {
		if !check.enter(next) {
			return false
		}
	}
	return true
}

// enter reports whether every path through block, entered from a
// predecessor, receives from the channel in time (see from). A block
// already entered is covered by the search that entered it.
func (check *drain) enter(block *cfg.Block) bool {
	if check.seen[block] {
		return true
	}
	check.seen[block] = true
	if clause, ok := block.Stmt.(*ast.CommClause); ok && block.Kind == cfg.KindSelectCaseBody && check.receives(clause.Comm) {
		return true
	}
	return check.from(block, 0)
}

// receives reports whether evaluating node always receives from the
// channel: not in a function literal, whose body runs at another time, nor
// on the right of && or ||, which may not be evaluated.
func (check *drain) receives(node ast.Node) bool {
	found := false
	syntax.InspectFunction(node, func(child ast.Node) bool {
		switch child := child.(type) {
		case *ast.BinaryExpr:
			if child.Op == token.LAND || child.Op == token.LOR {
				found = found || check.receives(child.X)
				return false
			}
		case *ast.UnaryExpr:
			found = found || child.Op == token.ARROW && isVar(check.pass, child.X, check.channel)
		}
		return !found
	})
	return found
}

// enclosingBody returns the body of the innermost function declaration or
// literal on stack.
func enclosingBody(stack []ast.Node) *ast.BlockStmt {
	for index := len(stack) - 1; ; index-- {
		switch fn := stack[index].(type) {
		case *ast.FuncDecl:
			return fn.Body
		case *ast.FuncLit:
			return fn.Body
		}
	}
}
