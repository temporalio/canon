package concurrency

import (
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

func checkSynchronous(pass *analysis.Pass) {
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, decl := range file.Decls {
			function, ok := decl.(*ast.FuncDecl)
			if !ok || function.Body == nil || !returnsChannel(pass.TypesInfo, function.Type) || !startsGoroutine(function.Body) ||
				asyncAdapter(pass, function) {
				continue
			}
			pass.Reportf(function.Name.Pos(), "%s returns a channel and starts a goroutine; prefer a synchronous function and let the caller add concurrency", function.Name.Name)
		}
	}
}

// asyncAdapter reports whether the function only runs a synchronous function
// in a goroutine for its caller, which can call that function itself: its
// body is ch := make(chan T, n) with a constant n of at least 1, go func() {
// ch <- f(...) }() with a statically called f, and return ch, and f is
// exported if the function is. The goroutine ends when f returns, since its
// one send fits in the buffer, and a caller that wants no concurrency calls
// f, so the adapter is the caller-side go statement Code Review Comments
// recommends, written once.
func asyncAdapter(pass *analysis.Pass, function *ast.FuncDecl) bool {
	statements := function.Body.List
	if len(statements) != adapterStatements {
		return false
	}
	made, _ := statements[0].(*ast.AssignStmt)
	started, _ := statements[1].(*ast.GoStmt)
	returned, _ := statements[len(statements)-1].(*ast.ReturnStmt)
	if made == nil || started == nil || returned == nil || len(made.Lhs) != 1 || len(returned.Results) != 1 {
		return false
	}
	channel := pass.TypesInfo.Defs[identOf(made.Lhs[0])]
	literal, _ := started.Call.Fun.(*ast.FuncLit)
	if channel == nil || !bufferedChannel(pass, made.Rhs[0]) || literal == nil || len(literal.Body.List) != 1 ||
		pass.TypesInfo.Uses[identOf(returned.Results[0])] != channel {
		return false
	}
	send, _ := literal.Body.List[0].(*ast.SendStmt)
	if send == nil || pass.TypesInfo.Uses[identOf(send.Chan)] != channel {
		return false
	}
	call, _ := send.Value.(*ast.CallExpr)
	if call == nil {
		return false
	}
	callee := syntax.CalledFunc(pass.TypesInfo, call)
	return callee != nil && (callee.Exported() || !function.Name.IsExported())
}

// adapterStatements is the length of an adapter's body: make, go, return.
const adapterStatements = 3

// sizedMakeArgs is the number of arguments of make(chan T, n).
const sizedMakeArgs = 2

// bufferedChannel reports whether expr is make(chan T, n) with a constant n of at
// least 1.
func bufferedChannel(pass *analysis.Pass, expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != sizedMakeArgs {
		return false
	}
	size, exact := constant.Int64Val(constant.ToInt(pass.TypesInfo.Types[call.Args[1]].Value))
	return exact && size >= 1
}

func returnsChannel(info *types.Info, signature *ast.FuncType) bool {
	if signature.Results == nil {
		return false
	}
	for _, field := range signature.Results.List {
		if _, ok := info.TypeOf(field.Type).Underlying().(*types.Chan); ok {
			return true
		}
	}
	return false
}

func startsGoroutine(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		_, isGo := node.(*ast.GoStmt)
		found = found || isGo
		return true
	})
	return found
}
