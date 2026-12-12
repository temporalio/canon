package syncsyntax

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// join is a point where a function waits: a Wait on a wait group or a
// receive from a channel, and the group or channel waited on.
type Join struct {
	Pos token.Pos
	Obj types.Object
}

// channelOwner returns the variable or field a receive waits on: the
// channel itself, or the value whose method without arguments returns the
// channel, as done.Channel() or ctx.Done() do.
func channelOwner(pass *analysis.Pass, expr ast.Expr) types.Object {
	if call, ok := ast.Unparen(expr).(*ast.CallExpr); ok && len(call.Args) == 0 {
		if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
			return syntax.ExprObject(pass, selector.X)
		}
	}
	return syntax.ExprObject(pass, expr)
}

// joinAt returns the join a node is, if it is one: a receive, a range over
// a channel, or a Wait on a wait group.
func JoinAt(pass *analysis.Pass, node ast.Node) (Join, bool) {
	switch node := node.(type) {
	case *ast.UnaryExpr:
		return Join{Pos: node.Pos(), Obj: channelOwner(pass, node.X)}, node.Op == token.ARROW
	case *ast.RangeStmt:
		return Join{Pos: node.Pos(), Obj: syntax.ExprObject(pass, node.X)}, IsChannel(pass.TypesInfo.TypeOf(node.X))
	case *ast.CallExpr:
		if selector, ok := ast.Unparen(node.Fun).(*ast.SelectorExpr); ok && isGroupWait(pass, node) {
			return Join{Pos: node.Pos(), Obj: syntax.ExprObject(pass, selector.X)}, true
		}
	}
	return Join{}, false
}

// closeName is the name of the builtin close, and a word of the names of
// stop methods such as Close.
const CloseName = "close"

// waitTypes are the types whose Wait method waits for goroutines.
func waitTypes() []string {
	return []string{"sync.WaitGroup", "golang.org/x/sync/errgroup.Group"}
}

// isGroupWait reports whether a call is the Wait method of a wait group.
func isGroupWait(pass *analysis.Pass, call *ast.CallExpr) bool {
	fn := syntax.CalleeFunc(pass, call)
	if fn == nil || fn.Name() != "Wait" || fn.Signature().Recv() == nil {
		return false
	}
	return slices.Contains(waitTypes(), types.TypeString(syntax.Deref(fn.Signature().Recv().Type()), nil))
}

func IsChannel(typ types.Type) bool {
	_, ok := typ.Underlying().(*types.Chan)
	return ok
}
