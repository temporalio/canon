package style

import (
	"go/ast"
	"go/types"
	"path/filepath"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/httpsyntax"
	"github.com/temporalio/lintx/internal/syntax"
)

// handlerParams is the number of parameters a handler takes: the
// response writer and the request.
const handlerParams = 2

func handlerFuncType() syntax.Qualified {
	return syntax.Qualified{Package: httpsyntax.NetHTTP, Name: "HandlerFunc"}
}

func responseWriterType() syntax.Qualified {
	return syntax.Qualified{Package: httpsyntax.NetHTTP, Name: "ResponseWriter"}
}

// routeTable is the number of route registrations that make a route table
// worth gathering in one file.
const routeTable = 2

// checkRoutesFile flags route registrations outside the routes file. A
// package that registers a single route has its whole API surface in one
// place already, so there is nothing to gather.
func checkRoutesFile(pass *analysis.Pass, routes string) {
	files := httpsyntax.HttpFiles(pass)
	unserved := unservedMuxes(pass, files)
	var outside []*ast.CallExpr
	registrations := 0
	for _, file := range files {
		inRoutes := filepath.Base(pass.Fset.Position(file.Package).Filename) == routes
		ast.Inspect(file, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && registersRoute(pass, call) && !onMux(pass, call, unserved) {
				registrations++
				if !inRoutes {
					outside = append(outside, call)
				}
			}
			return true
		})
	}
	if registrations < routeTable {
		return
	}
	for _, call := range outside {
		pass.Reportf(call.Pos(), "register routes in %s", routes)
	}
}

// onMux reports whether the call is a method call on one of the muxes.
func onMux(pass *analysis.Pass, call *ast.CallExpr, muxes map[types.Object]bool) bool {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	receiver, ok := selector.X.(*ast.Ident)
	return ok && muxes[pass.TypesInfo.Uses[receiver]]
}

// unservedMuxes returns the variables assigned http.NewServeMux() that are
// only ever used to call their own methods: never passed, stored, returned
// or assigned, so nothing serves them. Such a mux is an in-process
// dispatcher, not the route table of a service.
func unservedMuxes(pass *analysis.Pass, files []*ast.File) map[types.Object]bool {
	newServeMux := syntax.Qualified{Package: httpsyntax.NetHTTP, Name: "NewServeMux"}
	muxes := map[types.Object]bool{}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			assign, ok := n.(*ast.AssignStmt)
			if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
				return true
			}
			call, isCall := assign.Rhs[0].(*ast.CallExpr)
			ident, isIdent := assign.Lhs[0].(*ast.Ident)
			if isCall && isIdent && syntax.Called(newServeMux, pass, call) {
				muxes[pass.TypesInfo.ObjectOf(ident)] = true
			}
			return true
		})
	}
	in := inspector.New(files)
	for cursor := range in.Root().Preorder((*ast.Ident)(nil)) {
		ident, _ := cursor.Node().(*ast.Ident)
		obj := pass.TypesInfo.Uses[ident]
		if muxes[obj] && cursor.ParentEdgeKind() != edge.SelectorExpr_X {
			delete(muxes, obj)
		}
	}
	return muxes
}

// registersRoute reports whether call is http.Handle, http.HandleFunc, or
// the ServeMux method of either name.
func registersRoute(pass *analysis.Pass, call *ast.CallExpr) bool {
	callee := typeutil.Callee(pass.TypesInfo, call)
	return (syntax.Qualified{Package: httpsyntax.NetHTTP, Name: "Handle"}).Is(callee) ||
		(syntax.Qualified{Package: httpsyntax.NetHTTP, Name: "HandleFunc"}).Is(callee)
}

// isHandlerSignature reports whether the signature is a handler's: the
// parameters are exactly (http.ResponseWriter, *http.Request) and there
// are no results. A function with results, such as a helper that parses
// the request and writes a failure itself, is not a handler.
func isHandlerSignature(pass *analysis.Pass, signature *ast.FuncType) bool {
	params := syntax.FieldTypes(pass, signature.Params)
	return signature.Results.NumFields() == 0 && len(params) == handlerParams &&
		responseWriterType().Named(params[0]) &&
		httpsyntax.RequestType().Pointer(params[1])
}

func isHandlerish(t types.Type) bool {
	return httpsyntax.HandlerType().Named(t) || handlerFuncType().Named(t)
}

// checkMiddlewareShape flags unexported functions that take and return a
// handler without being func(http.Handler) http.Handler. Exported
// functions and methods are a package's API for wrapping handlers, where
// the standard library's own form, as in http.TimeoutHandler and
// http.StripPrefix, takes options beside the handler. A function that
// takes middleware values, such as Chain(h, mws...), applies middleware
// rather than being one.
func checkMiddlewareShape(pass *analysis.Pass) {
	for _, file := range httpsyntax.HttpFiles(pass) {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Name.IsExported() {
				continue
			}
			signature := pass.TypesInfo.Defs[fn.Name].Type().(*types.Signature)
			params, results := tupleTypes(signature.Params()), tupleTypes(signature.Results())
			if !anyType(params, isHandlerish) || !anyType(results, isHandlerish) || anyType(params, holdsMiddleware) {
				continue
			}
			exact := len(params) == 1 && len(results) == 1 &&
				httpsyntax.HandlerType().Named(params[0]) && httpsyntax.HandlerType().Named(results[0])
			if !exact {
				pass.Reportf(fn.Name.Pos(), "middleware should be func(http.Handler) http.Handler; "+
					"take other dependencies in an outer function that returns the middleware")
			}
		}
	}
}

// tupleTypes returns the types of the tuple's variables.
func tupleTypes(tuple *types.Tuple) []types.Type {
	list := make([]types.Type, 0, tuple.Len())
	for v := range tuple.Variables() {
		list = append(list, v.Type())
	}
	return list
}

// holdsMiddleware reports whether t is a middleware function type, a
// function from a handler to a handler, or a slice of one, as a variadic
// parameter is.
func holdsMiddleware(t types.Type) bool {
	if slice, ok := t.Underlying().(*types.Slice); ok {
		t = slice.Elem()
	}
	signature, ok := t.Underlying().(*types.Signature)
	return ok && signature.Params().Len() == 1 && signature.Results().Len() == 1 &&
		isHandlerish(signature.Params().At(0).Type()) && isHandlerish(signature.Results().At(0).Type())
}

func anyType(list []types.Type, match func(types.Type) bool) bool {
	for _, t := range list {
		if match(t) {
			return true
		}
	}
	return false
}
