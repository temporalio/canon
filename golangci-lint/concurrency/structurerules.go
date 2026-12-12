package concurrency

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

const initName = "init"

// noConstructorGoroutineDoc explains what no-constructor-goroutine flags.
const noConstructorGoroutineDoc = "Flags go statements directly in the body of init or of a constructor: a function or method whose name " +
	"starts with New or new and that returns a result. A New function that returns nothing constructs nothing and " +
	"is not flagged. Function literals in the body are not followed, since they may run later. Nor is a goroutine " +
	"that waits for a stop signal a method of the package gives, so its end is evident: the function literal or " +
	"the package's function or method that the go statement runs receives from a struct field (as in <-p.stopCh, a " +
	"select case included) that a method closes with close(p.stopCh). It may also exit after receiving from Done " +
	"on a context derived in the constructor by a context.WithCancel, WithDeadline or WithTimeout call or its " +
	"cause variant. The constructor must store the associated cancel function on the returned instance in a " +
	"field a method calls, as in Stop calling s.stopFn(). The goroutine may receive the context as an argument, " +
	"capture it or read it from the returned instance. The check follows direct constructor stores and returns, " +
	"and examines the receive and exit path in the goroutine's own body, assuming calls there return. " +
	"Nor is a goroutine whose lifetime a " +
	"test cleanup bounds: the go statement uses a local variable declared in the same statement as one that the " +
	"argument of a testing Cleanup call in the body uses, such as a done channel the cleanup waits on, or the " +
	"context whose cancel function the cleanup calls, so the goroutine's end is evident, as the Google guide's " +
	"goroutine lifetimes section asks."

// channelDirectionDoc explains what channel-direction flags.
const channelDirectionDoc = "Flags a bidirectional channel parameter of a function declaration whose body only sends on it (or " +
	"closes it), or only receives from it (including range). A parameter used any other way, such as passed to " +
	"another function, is not flagged. A function whose signature is not its own to choose is skipped: a method " +
	"that implements a method of the same name of an interface declared in the package or a package it imports " +
	"directly (as no-get-prefix decides), and a function or method the package uses as a value rather than " +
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
	values := funcValues(pass)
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
func funcValues(pass *analysis.Pass) map[*types.Func]bool {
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
					called[calleeIdent(fun.X)] = true
				case *ast.IndexListExpr:
					called[calleeIdent(fun.X)] = true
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
func calleeIdent(fun ast.Expr) *ast.Ident {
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

// cleanupDeclarations returns the declarations of the local variables that
// the arguments of the body's calls to the testing package's Cleanup use.
func cleanupDeclarations(pass *analysis.Pass, body *ast.BlockStmt, declarations map[types.Object]ast.Node) map[ast.Node]bool {
	found := map[ast.Node]bool{}
	syntax.InspectShallow(body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok && isTestingCleanup(syntax.CalleeFunc(pass, call)) {
			for _, arg := range call.Args {
				maps.Copy(found, mentionedDeclarations(pass, arg, declarations))
			}
		}
		return true
	})
	return found
}

// isTestingCleanup reports whether fn is the Cleanup method of the testing
// package's T, B, F or TB.
func isTestingCleanup(fn *types.Func) bool {
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == testingPath && fn.Name() == "Cleanup"
}

// mentionedDeclarations returns the declarations of the local variables the
// node uses, function literals included.
func mentionedDeclarations(pass *analysis.Pass, node ast.Node, declarations map[types.Object]ast.Node) map[ast.Node]bool {
	found := map[ast.Node]bool{}
	ast.Inspect(node, func(inner ast.Node) bool {
		if ident, ok := inner.(*ast.Ident); ok {
			if declaration, local := declarations[pass.TypesInfo.Uses[ident]]; local {
				found[declaration] = true
			}
		}
		return true
	})
	return found
}

// sharesDeclaration reports whether the goroutine uses a variable declared
// with one that a test cleanup uses, such as a done channel the cleanup
// waits on or the cancel function of the goroutine's context: the cleanup
// then bounds the goroutine's lifetime by the test's.
func sharesDeclaration(goroutine, cleanups map[ast.Node]bool) bool {
	for declaration := range goroutine {
		if cleanups[declaration] {
			return true
		}
	}
	return false
}

func isConstructor(fn *ast.FuncDecl) bool {
	name := fn.Name.Name
	if fn.Recv == nil && name == initName {
		return true
	}
	return syntax.IsConstructorName(name) && fn.Type.Results != nil
}
