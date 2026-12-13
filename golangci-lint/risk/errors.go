package risk

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/httpsyntax"
	"github.com/temporalio/lintx/internal/syntax"
)

// internalServerError is the HTTP status code of a server error.
const internalServerError = 500

const writeHeaderName = "WriteHeader"

// errorMessageArg and errorStatusArg are the positions of the message
// and the status code among http.Error's arguments.
const errorMessageArg = 1

const errorStatusArg = 2

// serverErrorWriters records the functions that write a 500 response, in
// source order, and the calls in each that write it.
type serverErrorWriters struct {
	calls map[*ast.FuncDecl][]*ast.CallExpr
	order []*ast.FuncDecl
}

func (w *serverErrorWriters) add(fn *ast.FuncDecl, call *ast.CallExpr) {
	if len(w.calls[fn]) == 0 {
		w.order = append(w.order, fn)
	}
	w.calls[fn] = append(w.calls[fn], call)
}

// report flags every call that writes a 500 response when more than one
// function writes one, except in the central helper: the only one of those
// functions that takes an http.ResponseWriter and an error, as Edwards'
// serverError(w, r, err) does. The helper's own writes are what the others
// should call.
func (w *serverErrorWriters) report(pass *analysis.Pass) {
	if len(w.order) <= 1 {
		return
	}
	var helpers []*ast.FuncDecl
	for _, fn := range w.order {
		if isErrorHelper(pass, fn) {
			helpers = append(helpers, fn)
		}
	}
	for _, fn := range w.order {
		if len(helpers) == 1 && helpers[0] == fn {
			continue
		}
		for _, call := range w.calls[fn] {
			pass.Reportf(call.Pos(), "server errors are written from %d functions; send them through one helper "+
				"that logs the details", len(w.order))
		}
	}
}

func checkErrorHelper(pass *analysis.Pass) {
	writers := &serverErrorWriters{calls: map[*ast.FuncDecl][]*ast.CallExpr{}}
	for _, file := range httpsyntax.HttpFiles(pass) {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok {
				inspectErrorResponses(pass, fn, writers)
			}
		}
	}
	writers.report(pass)
}

// inspectErrorResponses flags http.Error calls in fn that send an error
// value to the client, and records the calls that write a 500 response.
func inspectErrorResponses(pass *analysis.Pass, fn *ast.FuncDecl, writers *serverErrorWriters) {
	httpError := syntax.Qualified{Package: netHTTPPath, Name: errorName}
	ast.Inspect(fn, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if len(call.Args) > errorMessageArg && syntax.Called(httpError, pass, call) && exposesError(pass, call.Args[errorMessageArg]) {
			pass.Reportf(call.Args[errorMessageArg].Pos(),
				"do not send error details to the client; log them in the server error helper")
		}
		if writesServerError(pass, call) {
			writers.add(fn, call)
		}
		return true
	})
}

// exposesError reports whether the expression contains a value of a type
// that implements error.
func exposesError(pass *analysis.Pass, message ast.Expr) bool {
	found := false
	ast.Inspect(message, func(n ast.Node) bool {
		if expr, ok := n.(ast.Expr); ok {
			value, ok := pass.TypesInfo.Types[expr]
			found = found || ok && value.IsValue() && types.AssignableTo(value.Type, syntax.ErrorType())
		}
		return !found
	})
	return found
}

// writesServerError reports whether call is http.Error or WriteHeader with
// the status 500.
func writesServerError(pass *analysis.Pass, call *ast.CallExpr) bool {
	callee := typeutil.Callee(pass.TypesInfo, call)
	var status ast.Expr
	switch {
	case len(call.Args) > errorStatusArg && (syntax.Qualified{Package: netHTTPPath, Name: errorName}).PackageLevel(callee):
		status = call.Args[errorStatusArg]
	case (syntax.Qualified{Package: netHTTPPath, Name: writeHeaderName}).Is(callee):
		status = call.Args[0]
	default:
		return false
	}
	value := pass.TypesInfo.Types[status].Value
	return value != nil && constant.Compare(value, token.EQL, constant.MakeInt64(internalServerError))
}

// isErrorHelper reports whether a function has the shape of a server error
// helper: it takes an http.ResponseWriter and an error.
func isErrorHelper(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	writer, err := false, false
	for _, field := range fn.Type.Params.List {
		typ := pass.TypesInfo.TypeOf(field.Type)
		writer = writer || (syntax.Qualified{Package: netHTTPPath, Name: "ResponseWriter"}).Named(typ)
		err = err || types.Identical(typ, syntax.ErrorType())
	}
	return writer && err
}
