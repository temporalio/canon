package style

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syncsyntax"
	"github.com/temporalio/canon/internal/syntax"
)

// noSelfWaitDetail explains what idNoSelfWait flags.
const noSelfWaitDetail = "Flags a go statement immediately followed by a Wait on a sync.WaitGroup or errgroup.Group, or by a " +
	"receive from a channel, when the go statement refers to that group or channel and no earlier go statement of " +
	"the block does: the function waits for that one goroutine. " +
	"A wait on a group or channel the goroutine does not refer to, or that several goroutines started since the block last waited on it refer to, is not flagged."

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
	point, ok := syncsyntax.JoinAt(pass, expr)
	return point.Obj, ok && point.Obj != nil
}

// selfWait reports whether the statement after the go statement at index
// waits on a group or channel that goroutine refers to, and that no earlier
// goroutine of the block, started since the block last waited on it, refers
// to: a wait for that one goroutine.
func selfWait(pass *analysis.Pass, block *ast.BlockStmt, index int) bool {
	obj, ok := waited(pass, block.List[index+1])
	if !ok || !syntax.ReferencedIn(pass, block.List[index], obj) {
		return false
	}
	for earlier := index - 1; earlier >= 0; earlier-- {
		if previous, ok := waited(pass, block.List[earlier]); ok && previous == obj {
			return true
		}
		if _, ok := block.List[earlier].(*ast.GoStmt); ok && syntax.ReferencedIn(pass, block.List[earlier], obj) {
			return false
		}
	}
	return true
}

func checkSelfWait(pass *analysis.Pass) {
	syntax.Inspect(syntax.Production(pass.Fset, pass.Files), func(node ast.Node) {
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
