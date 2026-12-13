package design

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/canon/internal/syncsyntax"
	"github.com/temporalio/canon/internal/syntax"
)

// synchronousAPIDetail explains what idSynchronousAPI flags.
const synchronousAPIDetail = "Flags go statements that exported functions and exported methods of exported types run themselves, outside tests. " +
	"Cheney's rule is that a function that starts a goroutine must give its caller a way to stop it, so a method " +
	"of a type with a stop method, such as a Start paired with Stop, and a function whose first result has one, " +
	"are not flagged: a method whose name has the word stop, close, shutdown or cancel, such as Close, " +
	"InitiateShutdown, GracefulStop or Cancel. " +
	"Nor is a function that binds its goroutines to the test calling it: it has a parameter of a type with a " +
	"Cleanup(func()) method, a test handle such as testing.TB, and calls that parameter's Cleanup or Context " +
	"method, so the test ending stops them. " +
	"Not flagged: a goroutine the function waits for before it goes on, by a later Wait on a sync.WaitGroup or " +
	"errgroup.Group, or a later receive or range on a channel, that the go statement refers to (receives in " +
	"select cases do not count: another case may run); " +
	"a receive from the channel a method without arguments returns, such as <-done.Channel(), counts as a wait on " +
	"the value the method is called on, and a deferred close of a channel the go statement refers to, which tells " +
	"the goroutine to finish when the function returns, counts as a wait on that channel; " +
	"and go statements inside function literals the function does not call itself, such as one it returns or registers, which the function does not run."

// calledLiterals returns the function literals in body that are called
// where they are written.
func calledLiterals(body *ast.BlockStmt) map[*ast.FuncLit]bool {
	called := map[*ast.FuncLit]bool{}
	ast.Inspect(body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			if literal, ok := ast.Unparen(call.Fun).(*ast.FuncLit); ok {
				called[literal] = true
			}
		}
		return true
	})
	return called
}

// ownCode returns the go statements a function body runs itself and the
// joins it waits at. It does not look inside goroutines, inside function
// literals the body does not call, or at the receives of select cases,
// which may not be the case that runs.
func ownCode(pass *analysis.Pass, body *ast.BlockStmt) ([]*ast.GoStmt, []syncsyntax.Join) {
	called := calledLiterals(body)
	var goroutines []*ast.GoStmt
	var joins []syncsyntax.Join
	var visit func(node ast.Node) bool
	visit = func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.GoStmt:
			goroutines = append(goroutines, node)
			return false
		case *ast.FuncLit:
			return called[node]
		case *ast.CommClause:
			for _, statement := range node.Body {
				ast.Inspect(statement, visit)
			}
			return false
		case *ast.DeferStmt:
			if channel, ok := closedChannel(pass, node.Call); ok {
				// The deferred close tells the goroutine to finish when
				// the function returns, after every go statement.
				joins = append(joins, syncsyntax.Join{Pos: body.Rbrace, Obj: channel})
			}
		}
		if point, ok := syncsyntax.JoinAt(pass, node); ok {
			joins = append(joins, point)
		}
		return true
	}
	ast.Inspect(body, visit)
	return goroutines, joins
}

// joined reports whether a function waits, after a go statement, on a
// group or channel the goroutine refers to.
func joined(pass *analysis.Pass, statement *ast.GoStmt, joins []syncsyntax.Join) bool {
	return slices.ContainsFunc(joins, func(point syncsyntax.Join) bool {
		return point.Pos > statement.End() && syntax.ReferencedIn(pass, statement, point.Obj)
	})
}

// closedChannel returns the channel a call of the builtin close closes,
// and whether the call is one.
func closedChannel(pass *analysis.Pass, call *ast.CallExpr) (types.Object, bool) {
	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)
	builtin, isBuiltin := pass.TypesInfo.Uses[ident].(*types.Builtin)
	if !ok || !isBuiltin || builtin.Name() != syncsyntax.CloseName {
		return nil, false
	}
	return syntax.ExprObject(pass, call.Args[0]), true
}

// stoppingWords are the words that name the methods by which a caller
// explicitly stops what a value runs, such as Stop, Close, Shutdown,
// InitiateShutdown, GracefulStop and Cancel.
func stoppingWords() []string {
	return []string{"stop", syncsyntax.CloseName, "shutdown", "cancel"}
}

// isStopMethod reports whether a method's name has a stop word.
func isStopMethod(name string) bool {
	return slices.ContainsFunc(syntax.SplitWords(name), func(word string) bool { return slices.Contains(stoppingWords(), word) })
}

// stoppable reports whether a function gives its caller a way to stop the
// goroutines it starts: it is a method of a type, or a function returning
// a value first, that has a method whose name has a stop word.
func stoppable(pass *analysis.Pass, decl *ast.FuncDecl) bool {
	signature := syntax.SignatureOf(pass.TypesInfo.Defs[decl.Name])
	var owner types.Type
	switch {
	case signature.Recv() != nil:
		owner = signature.Recv().Type()
	case signature.Results().Len() > 0:
		owner = signature.Results().At(0).Type()
	default:
		return false
	}
	return slices.ContainsFunc(typeutil.IntuitiveMethodSet(owner, nil), func(selection *types.Selection) bool {
		return isStopMethod(selection.Obj().Name())
	})
}

// cleanupMethod is the method of a test handle that runs a function when
// the test ends, and contextMethod the one whose context ends with it.
const cleanupMethod = "Cleanup"

const contextMethod = "Context"

// testBound reports whether a function binds its goroutines to the test
// that calls it: it has a parameter whose type has a Cleanup(func())
// method, a test handle such as testing.TB, and calls that parameter's
// Cleanup or Context method. The test ending stops the goroutines.
func testBound(pass *analysis.Pass, decl *ast.FuncDecl) bool {
	handles := map[types.Object]bool{}
	for _, field := range decl.Type.Params.List {
		for _, name := range field.Names {
			if variable := pass.TypesInfo.Defs[name]; hasCleanup(variable.Type()) {
				handles[variable] = true
			}
		}
	}
	found := false
	ast.Inspect(decl.Body, func(node ast.Node) bool {
		if sel, ok := node.(*ast.SelectorExpr); ok && (sel.Sel.Name == cleanupMethod || sel.Sel.Name == contextMethod) {
			ident, isIdent := sel.X.(*ast.Ident)
			found = found || isIdent && handles[pass.TypesInfo.Uses[ident]]
		}
		return !found
	})
	return found
}

// hasCleanup reports whether a type has a method Cleanup(func()).
func hasCleanup(typ types.Type) bool {
	obj, _, _ := types.LookupFieldOrMethod(typ, true, nil, cleanupMethod)
	method, ok := obj.(*types.Func)
	if !ok || method.Signature().Params().Len() != 1 {
		return false
	}
	callback, ok := method.Signature().Params().At(0).Type().Underlying().(*types.Signature)
	return ok && callback.Params().Len() == 0 && callback.Results().Len() == 0
}

func checkSynchronousAPI(pass *analysis.Pass) {
	for _, decl := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		if !syntax.IsAPI(decl) || stoppable(pass, decl) || testBound(pass, decl) {
			continue
		}
		goroutines, joins := ownCode(pass, decl.Body)
		for _, statement := range goroutines {
			if !joined(pass, statement, joins) {
				pass.Reportf(statement.Pos(), "exported %s starts a goroutine; leave concurrency to the caller", decl.Name.Name)
			}
		}
	}
}
