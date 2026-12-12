package risk

import (
	"go/ast"
	"go/types"
	"maps"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

const concurrencyInitName = "init"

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
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == concurrencyTestingPath && fn.Name() == "Cleanup"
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
	if fn.Recv == nil && name == concurrencyInitName {
		return true
	}
	return syntax.IsConstructorName(name) && fn.Type.Results != nil
}
