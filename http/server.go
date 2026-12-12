package http

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/syntax"
)

// testingPath is the import path of package testing.
const testingPath = "testing"

func serverType() syntax.Qualified { return syntax.Qualified{Package: netHTTPPath, Name: "Server"} }

func clientType() syntax.Qualified { return syntax.Qualified{Package: netHTTPPath, Name: "Client"} }

func checkServerTimeouts(pass *analysis.Pass, timeouts []string) {
	checkConstruction(pass, serverType(), timeouts, func(cursor inspector.Cursor) bool { return inTestHelper(pass, cursor) })
}

// checkConstruction flags composite literals of q that leave out a
// required field, and new(q), except those for which skip reports true.
func checkConstruction(pass *analysis.Pass, q syntax.Qualified, required []string, skip func(inspector.Cursor) bool) {
	in := inspector.New(httpFiles(pass))
	for cursor := range in.Root().Preorder((*ast.CompositeLit)(nil), (*ast.CallExpr)(nil)) {
		if skip(cursor) {
			continue
		}
		switch node := cursor.Node().(type) {
		case *ast.CompositeLit:
			if q.Named(pass.TypesInfo.TypeOf(node)) {
				reportMissingFields(pass, node, q, required)
			}
		case *ast.CallExpr:
			if isNewOf(pass, node, q) {
				pass.Reportf(node.Pos(), "build the http.%s with a composite literal that sets %s",
					q.Name, strings.Join(required, ", "))
			}
		}
	}
}

// testingTypes are the types of the handles only the testing package
// creates.
func testingTypes() []syntax.Qualified {
	return []syntax.Qualified{{Package: testingPath, Name: "T"}, {Package: testingPath, Name: "B"}, {Package: testingPath, Name: "F"}}
}

// isTestingHandle reports whether t is *testing.T, *testing.B, *testing.F
// or testing.TB.
func isTestingHandle(t types.Type) bool {
	if (syntax.Qualified{Package: testingPath, Name: "TB"}).Named(t) {
		return true
	}
	for _, q := range testingTypes() {
		if q.Pointer(t) {
			return true
		}
	}
	return false
}

// inTestHelper reports whether the node at cursor is inside a test helper:
// a function, or a function literal in one, with a parameter of type
// *testing.T, *testing.B, *testing.F or testing.TB, which only tests can call.
func inTestHelper(pass *analysis.Pass, cursor inspector.Cursor) bool {
	for enclosing := range cursor.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		var params *ast.FieldList
		switch fn := enclosing.Node().(type) {
		case *ast.FuncDecl:
			params = fn.Type.Params
		case *ast.FuncLit:
			params = fn.Type.Params
		}
		for _, field := range params.List {
			if isTestingHandle(pass.TypesInfo.TypeOf(field.Type)) {
				return true
			}
		}
	}
	return false
}

func reportMissingFields(pass *analysis.Pass, literal *ast.CompositeLit, q syntax.Qualified, required []string) {
	present := map[string]bool{}
	for _, element := range literal.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			// Positional elements set every field.
			return
		}
		if key, ok := pair.Key.(*ast.Ident); ok {
			present[key.Name] = true
		}
	}
	missing := make([]string, 0, len(required))
	for _, field := range required {
		if !present[field] {
			missing = append(missing, field)
		}
	}
	if len(missing) > 0 {
		pass.Reportf(literal.Pos(), "http.%s should set %s", q.Name, strings.Join(missing, ", "))
	}
}

// isNewOf reports whether call is new(q).
func isNewOf(pass *analysis.Pass, call *ast.CallExpr, q syntax.Qualified) bool {
	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	_, builtin := pass.TypesInfo.Uses[ident].(*types.Builtin)
	return builtin && ident.Name == "new" && q.Named(pass.TypesInfo.TypeOf(call.Args[0]))
}

func checkListenAndServe(pass *analysis.Pass) {
	reportUses(pass, "http.%s runs a server with no timeouts; configure an http.Server and call its method",
		"ListenAndServe", "ListenAndServeTLS")
}

func checkClientTimeout(pass *analysis.Pass) {
	reportUses(pass, "http.%s uses the default client, which has no timeout; use an http.Client with a Timeout",
		"Get", "Head", "Post", "PostForm", "DefaultClient")
	checkConstruction(pass, clientType(), []string{"Timeout"}, func(inspector.Cursor) bool { return false })
}

func checkDefaultMux(pass *analysis.Pass) {
	reportUses(pass, "http.%s uses DefaultServeMux; create your own http.ServeMux",
		"Handle", "HandleFunc", "DefaultServeMux")
}

// reportUses flags every reference to the named package-level net/http
// objects, formatting the message with the object's name.
func reportUses(pass *analysis.Pass, format string, names ...string) {
	for _, file := range httpFiles(pass) {
		ast.Inspect(file, func(n ast.Node) bool {
			selector, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			obj := pass.TypesInfo.Uses[selector.Sel]
			for _, name := range names {
				if (syntax.Qualified{Package: netHTTPPath, Name: name}).PackageLevel(obj) {
					pass.Reportf(selector.Pos(), format, name)
				}
			}
			return true
		})
	}
}

const newServerName = "NewServer"

// handlerParams is the number of parameters a handler takes: the
// response writer and the request.
const handlerParams = 2

func handlerType() syntax.Qualified { return syntax.Qualified{Package: netHTTP, Name: "Handler"} }

func handlerFuncType() syntax.Qualified {
	return syntax.Qualified{Package: netHTTP, Name: "HandlerFunc"}
}

func requestType() syntax.Qualified { return syntax.Qualified{Package: netHTTP, Name: requestSuffix} }

func responseWriterType() syntax.Qualified {
	return syntax.Qualified{Package: netHTTP, Name: "ResponseWriter"}
}

// returnsHandler reports whether the only result is an http.Handler.
func returnsHandler(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	results := syntax.FieldTypes(pass, fn.Type.Results)
	return len(results) == 1 && handlerType().Named(results[0])
}

func checkNewServer(pass *analysis.Pass) {
	for _, file := range httpFiles(pass) {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Name.Name != newServerName || !usesHTTP(pass, fn) {
				continue
			}
			if !returnsHandler(pass, fn) {
				pass.Reportf(fn.Name.Pos(), "NewServer should return an http.Handler")
			}
			reportGlobalReads(pass, fn)
		}
	}
}

// usesHTTP reports whether the function's signature or body refers to
// anything from net/http: a NewServer that does not is a constructor of
// some other kind of server, not Ryer's HTTP service constructor.
func usesHTTP(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	found := false
	ast.Inspect(fn, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok {
			obj := pass.TypesInfo.Uses[ident]
			found = found || obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == netHTTP
		}
		return !found
	})
	return found
}

// reportGlobalReads flags each package-level variable the function reads,
// of its own package or another, once. Variables of type error are
// sentinel values to compare with, not dependencies.
func reportGlobalReads(pass *analysis.Pass, fn *ast.FuncDecl) {
	reported := map[types.Object]bool{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		ident, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		variable, ok := pass.TypesInfo.Uses[ident].(*types.Var)
		if !ok || reported[variable] || !packageLevel(variable) || types.Identical(variable.Type(), syntax.ErrorType()) {
			return true
		}
		reported[variable] = true
		name := variable.Name()
		if variable.Pkg() != pass.Pkg {
			name = variable.Pkg().Name() + "." + name
		}
		pass.Reportf(ident.Pos(), "NewServer should take %s as an argument instead of reading a package-level variable", name)
		return true
	})
}

// packageLevel reports whether the variable is declared at package level.
func packageLevel(variable *types.Var) bool {
	return variable.Pkg() != nil && variable.Parent() == variable.Pkg().Scope()
}

// routeTable is the number of route registrations that make a route table
// worth gathering in one file.
const routeTable = 2

// checkRoutesFile flags route registrations outside the routes file. A
// package that registers a single route has its whole API surface in one
// place already, so there is nothing to gather.
func checkRoutesFile(pass *analysis.Pass, routes string) {
	files := httpFiles(pass)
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
	newServeMux := syntax.Qualified{Package: netHTTP, Name: "NewServeMux"}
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
	return (syntax.Qualified{Package: netHTTP, Name: "Handle"}).Is(callee) ||
		(syntax.Qualified{Package: netHTTP, Name: "HandleFunc"}).Is(callee)
}

// isHandlerSignature reports whether the signature is a handler's: the
// parameters are exactly (http.ResponseWriter, *http.Request) and there
// are no results. A function with results, such as a helper that parses
// the request and writes a failure itself, is not a handler.
func isHandlerSignature(pass *analysis.Pass, signature *ast.FuncType) bool {
	params := syntax.FieldTypes(pass, signature.Params)
	return signature.Results.NumFields() == 0 && len(params) == handlerParams &&
		responseWriterType().Named(params[0]) &&
		requestType().Pointer(params[1])
}

func isHandlerish(t types.Type) bool {
	return handlerType().Named(t) || handlerFuncType().Named(t)
}

// checkMiddlewareShape flags unexported functions that take and return a
// handler without being func(http.Handler) http.Handler. Exported
// functions and methods are a package's API for wrapping handlers, where
// the standard library's own form, as in http.TimeoutHandler and
// http.StripPrefix, takes options beside the handler. A function that
// takes middleware values, such as Chain(h, mws...), applies middleware
// rather than being one.
func checkMiddlewareShape(pass *analysis.Pass) {
	for _, file := range httpFiles(pass) {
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
				handlerType().Named(params[0]) && handlerType().Named(results[0])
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
