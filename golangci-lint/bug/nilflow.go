package bug

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/cfg"

	"github.com/temporalio/canon/internal/errorsyntax"
	"github.com/temporalio/canon/internal/syntax"
)

type nilState uint8

const (
	unreached nilState = iota
	nonNil
	possiblyNil
)

func (f *nilFacts) nonNilAtReturn(scope ast.Node, body *ast.BlockStmt, ret *ast.ReturnStmt, variable *types.Var) bool {
	if syntax.AddressTaken(f.pass, scope, variable) {
		return false
	}
	conditions := map[ast.Expr]bool{}
	unsafeWrite := false
	ast.Inspect(scope, func(node ast.Node) bool {
		if unsafeWrite {
			return false
		}
		switch node := node.(type) {
		case *ast.FuncLit:
			if node.Body.Pos() > body.Pos() || node.Body.End() < body.End() {
				unsafeWrite = len(syntax.AssignedValues(f.pass, node.Body, variable)) > 0
			}
		case *ast.IfStmt:
			conditions[node.Cond] = true
		case *ast.RangeStmt:
			unsafeWrite = syntax.IdentObject(f.pass, node.Key) == variable || syntax.IdentObject(f.pass, node.Value) == variable
		case *ast.CommClause:
			if assign, ok := node.Comm.(*ast.AssignStmt); ok {
				unsafeWrite = len(syntax.StoredIn(f.pass, assign.Lhs, assign.Rhs, variable)) > 0
			}
		}
		return !unsafeWrite
	})
	if unsafeWrite {
		return false
	}
	graph := cfg.New(body, func(call *ast.CallExpr) bool {
		fn := syntax.CalleeFunc(f.pass, call)
		return !syntax.IsBuiltinCall(f.pass, call, errorsyntax.PanicBuiltin) && !isFatal(syntax.TestingMethodCall(f.pass, call)) &&
			(fn == nil || !exitsProgram(fn))
	})
	assigned := map[ast.Node]nilState{}
	var returnBlock *cfg.Block
	for _, block := range graph.Blocks {
		for _, node := range block.Nodes {
			var values []ast.Expr
			switch node := node.(type) {
			case *ast.ReturnStmt:
				if node == ret {
					returnBlock = block
				}
			case *ast.AssignStmt:
				values = syntax.StoredIn(f.pass, node.Lhs, node.Rhs, variable)
			case *ast.ValueSpec:
				values = syntax.StoredIn(f.pass, node.Names, node.Values, variable)
			}
			if len(values) > 0 {
				value := values[len(values)-1]
				assigned[node] = possiblyNil
				if value != nil && f.neverNil(value) {
					assigned[node] = nonNil
				}
			}
		}
	}
	if returnBlock == nil {
		return false
	}

	entry := make([]nilState, len(graph.Blocks))
	entry[0] = possiblyNil
	for changed := true; changed; {
		changed = false
		for _, block := range graph.Blocks {
			state := entry[block.Index]
			if state == unreached {
				continue
			}
			for _, node := range block.Nodes {
				if next := assigned[node]; next != unreached {
					state = next
				}
			}
			for i, succ := range block.Succs {
				next := state
				if len(block.Succs) == 2 && len(block.Nodes) > 0 {
					cond, _ := block.Nodes[len(block.Nodes)-1].(ast.Expr)
					if conditions[cond] && nonNilOnBranch(f.pass, cond, variable, i == 0) {
						next = nonNil
					}
				}
				if next > entry[succ.Index] {
					entry[succ.Index] = next
					changed = true
				}
			}
		}
	}

	state := entry[returnBlock.Index]
	for _, node := range returnBlock.Nodes {
		if node == ret {
			return state == nonNil
		}
		if next := assigned[node]; next != unreached {
			state = next
		}
	}
	return false
}

func nonNilOnBranch(pass *analysis.Pass, cond ast.Expr, variable *types.Var, truth bool) bool {
	if unary, ok := ast.Unparen(cond).(*ast.UnaryExpr); ok && unary.Op == token.NOT {
		return nonNilOnBranch(pass, unary.X, variable, !truth)
	}
	if truth {
		return errorsComparesNil(pass, cond, token.NEQ, variable)
	}
	return errorsComparesNil(pass, cond, token.EQL, variable)
}
