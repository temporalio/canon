package risk

import (
	"go/ast"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/syntax"
)

// servers are the net and net/http functions and methods that listen or
// serve until stopped.
func servers() []syntax.Qualified {
	return []syntax.Qualified{
		{Package: "net", Name: "Listen"},
		{Package: "net", Name: "ListenPacket"},
		{Package: netHTTP, Name: "ListenAndServe"},
		{Package: netHTTP, Name: "ListenAndServeTLS"},
		{Package: netHTTP, Name: "Serve"},
		{Package: netHTTP, Name: "ServeTLS"},
	}
}

// hasWorkToCancel reports whether the program has work that termination
// should cancel: a value of type context.Context, or a call that listens or
// serves. A program with neither, such as a code generator that runs to
// completion, has nothing for signal.NotifyContext to cancel, and the
// default handling of SIGINT already ends it.
func hasWorkToCancel(pass *analysis.Pass) bool {
	found := false
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		if found {
			break
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if expr, ok := n.(ast.Expr); ok {
				found = syntax.ContextType().Named(pass.TypesInfo.TypeOf(expr))
			}
			if call, ok := n.(*ast.CallExpr); ok && !found {
				callee := typeutil.Callee(pass.TypesInfo, call)
				found = slices.ContainsFunc(servers(), func(server syntax.Qualified) bool { return server.Is(callee) })
			}
			return !found
		})
	}
	return found
}
