package style

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

// channelDirectionDoc explains what channel-direction flags.
const channelDirectionDoc = "Flags a bidirectional channel parameter of a function declaration whose body only sends on it (or " +
	"closes it), or only receives from it (including range). A parameter used any other way, such as passed to " +
	"another function, is not flagged. A function whose signature is not its own to choose is skipped: a method " +
	"that implements a method of the same name of an interface declared in the package or a package it imports " +
	"directly (as name-no-get-prefix decides), and a function or method the package uses as a value rather than " +
	"calling it, such as one returned as a Handler func(out chan string), since a function type fixes its " +
	"parameters."

// channelUse is how a function body uses a channel parameter.
type channelUse struct {
	sends    int
	receives int
	escapes  int
}

func checkChannelDirection(pass *analysis.Pass) {
	interfaces := syntax.NewInterfaceScope(pass.Pkg)
	values := concurrencyFuncValues(pass)
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, decl := range file.Decls {
			fn, _ := decl.(*ast.FuncDecl)
			if fn == nil || fn.Body == nil {
				continue
			}
			object, _ := pass.TypesInfo.Defs[fn.Name].(*types.Func)
			if object == nil || values[object] || interfaces.Implements(object) {
				continue
			}
			for _, ident := range bidirectionalChannels(pass, fn.Type.Params) {
				reportDirection(pass, ident, channelDirectionUses(pass, ident, fn.Body))
			}
		}
	}
}

// funcValues returns the functions and methods of the package that are used
// as values rather than called, whose signature a function type then fixes.
func concurrencyFuncValues(pass *analysis.Pass) map[*types.Func]bool {
	called := map[*ast.Ident]bool{}
	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			if call, ok := node.(*ast.CallExpr); ok {
				switch fun := ast.Unparen(call.Fun).(type) {
				case *ast.Ident:
					called[fun] = true
				case *ast.SelectorExpr:
					called[fun.Sel] = true
				case *ast.IndexExpr:
					called[concurrencyCalleeIdent(fun.X)] = true
				case *ast.IndexListExpr:
					called[concurrencyCalleeIdent(fun.X)] = true
				}
			}
			return true
		})
	}
	values := map[*types.Func]bool{}
	for ident, object := range pass.TypesInfo.Uses {
		if fn, ok := object.(*types.Func); ok && fn.Pkg() == pass.Pkg && !called[ident] {
			values[fn.Origin()] = true
		}
	}
	return values
}

// calleeIdent returns the identifier naming a called function, if any.
func concurrencyCalleeIdent(fun ast.Expr) *ast.Ident {
	switch fun := ast.Unparen(fun).(type) {
	case *ast.Ident:
		return fun
	case *ast.SelectorExpr:
		return fun.Sel
	}
	return nil
}

func bidirectionalChannels(pass *analysis.Pass, fields *ast.FieldList) []*ast.Ident {
	var channels []*ast.Ident
	for _, field := range fields.List {
		if channel, ok := field.Type.(*ast.ChanType); ok && channel.Dir == ast.SEND|ast.RECV {
			for _, name := range field.Names {
				if pass.TypesInfo.Defs[name] != nil {
					channels = append(channels, name)
				}
			}
		}
	}
	return channels
}

func reportDirection(pass *analysis.Pass, ident *ast.Ident, use channelUse) {
	if use.escapes > 0 {
		return
	}
	switch {
	case use.sends > 0 && use.receives == 0:
		pass.Reportf(ident.Pos(), "%s is only sent on; declare it chan<-", ident.Name)
	case use.receives > 0 && use.sends == 0:
		pass.Reportf(ident.Pos(), "%s is only received from; declare it <-chan", ident.Name)
	}
}

// channelDirectionUses classifies every use of the parameter in the body by the node
// that contains it.
func channelDirectionUses(pass *analysis.Pass, ident *ast.Ident, body *ast.BlockStmt) channelUse {
	var channel channelUse
	object := pass.TypesInfo.Defs[ident]
	var stack []ast.Node
	ast.Inspect(body, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if found, ok := node.(*ast.Ident); ok && pass.TypesInfo.Uses[found] == object {
			classify(pass, found, stack[len(stack)-1], &channel)
		}
		stack = append(stack, node)
		return true
	})
	return channel
}

func classify(pass *analysis.Pass, ident *ast.Ident, parent ast.Node, use *channelUse) {
	switch parent := parent.(type) {
	case *ast.SendStmt:
		if parent.Chan == ident {
			use.sends++
			return
		}
	case *ast.UnaryExpr:
		if parent.Op == token.ARROW {
			use.receives++
			return
		}
	case *ast.RangeStmt:
		if parent.X == ident {
			use.receives++
			return
		}
	case *ast.CallExpr:
		if syntax.IsBuiltinCall(pass, parent, "close") {
			use.sends++
			return
		}
		if syntax.IsBuiltinCall(pass, parent, "len") || syntax.IsBuiltinCall(pass, parent, "cap") {
			return
		}
	}
	use.escapes++
}
