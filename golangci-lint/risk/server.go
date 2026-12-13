package risk

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/temporalio/canon/internal/httpsyntax"
	"github.com/temporalio/canon/internal/syntax"
)

// testingPath is the import path of package testing.
const httpTestingPath = "testing"

func serverType() syntax.Qualified { return syntax.Qualified{Package: netHTTPPath, Name: "Server"} }

func clientType() syntax.Qualified { return syntax.Qualified{Package: netHTTPPath, Name: "Client"} }

func checkServerTimeouts(pass *analysis.Pass, timeouts []string) {
	checkConstruction(pass, serverType(), timeouts, func(cursor inspector.Cursor) bool { return inTestHelper(pass, cursor) })
}

// checkConstruction flags composite literals of q that leave out a
// required field, and new(q), except those for which skip reports true.
func checkConstruction(pass *analysis.Pass, q syntax.Qualified, required []string, skip func(inspector.Cursor) bool) {
	in := inspector.New(httpsyntax.HttpFiles(pass))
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
	return []syntax.Qualified{{Package: httpTestingPath, Name: "T"}, {Package: httpTestingPath, Name: "B"}, {Package: httpTestingPath, Name: "F"}}
}

// isTestingHandle reports whether t is *testing.T, *testing.B, *testing.F
// or testing.TB.
func isTestingHandle(t types.Type) bool {
	if (syntax.Qualified{Package: httpTestingPath, Name: "TB"}).Named(t) {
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
	for _, file := range httpsyntax.HttpFiles(pass) {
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
