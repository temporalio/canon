package bug

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syncsyntax"
	"github.com/temporalio/canon/internal/syntax"
)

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
			if obj := pass.TypesInfo.Defs[name]; syncsyntax.IsChannel(obj.Type()) {
				channels[obj] = true
			}
		}
		return true
	})
	return channels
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

// channelOperations records how a function uses channels.
type channelOperations struct {
	assigned   map[types.Object]bool
	sent       map[types.Object]bool
	received   map[types.Object]bool
	operations map[types.Object][]ast.Node
	closed     map[types.Object][]ast.Node
}

func usesOf(pass *analysis.Pass, body *ast.BlockStmt) channelOperations {
	uses := channelOperations{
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

func (cu channelOperations) recordUnary(pass *analysis.Pass, unary *ast.UnaryExpr) {
	if unary.Op == token.AND {
		cu.assign(pass, unary.X)
	} else if unary.Op == token.ARROW {
		cu.receive(pass, unary.X, unary)
	}
}

func (cu channelOperations) assign(pass *analysis.Pass, expr ast.Expr) {
	if obj, ok := identObject(pass, expr); ok {
		cu.assigned[obj] = true
	}
}

func (cu channelOperations) send(pass *analysis.Pass, send *ast.SendStmt) {
	if obj, ok := identObject(pass, send.Chan); ok {
		cu.sent[obj] = true
		cu.operations[obj] = append(cu.operations[obj], send)
	}
}

func (cu channelOperations) receive(pass *analysis.Pass, expr ast.Expr, node ast.Node) {
	if obj, ok := identObject(pass, expr); ok {
		cu.received[obj] = true
		cu.operations[obj] = append(cu.operations[obj], node)
	}
}

func (cu channelOperations) recordClose(pass *analysis.Pass, call *ast.CallExpr) {
	ident, ok := call.Fun.(*ast.Ident)
	if _, builtin := pass.TypesInfo.Uses[ident].(*types.Builtin); !ok || !builtin || ident.Name != syncsyntax.CloseName {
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
