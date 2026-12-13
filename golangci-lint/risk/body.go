package risk

import (
	"go/ast"
	"go/types"
	"iter"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/temporalio/canon/internal/httpsyntax"
	"github.com/temporalio/canon/internal/syntax"
)

const bodyName = "Body"

// decodesForTrailingCheck is how many Decode calls show a check for
// trailing data: the value, then io.EOF.
const decodesForTrailingCheck = 2

func requestPointerType() syntax.Qualified {
	return syntax.Qualified{Package: netHTTPPath, Name: "Request"}
}

func maxBytesReader() syntax.Qualified {
	return syntax.Qualified{Package: netHTTPPath, Name: "MaxBytesReader"}
}

// isRequestBody reports whether expr is the Body of an *http.Request.
func isRequestBody(pass *analysis.Pass, expr ast.Expr) bool {
	selector, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	return ok && selector.Sel.Name == bodyName && requestPointerType().Pointer(pass.TypesInfo.TypeOf(selector.X))
}

// bodyDecoder is a json.NewDecoder call reading a request body, and the
// variable that holds the decoder, if any.
type bodyDecoder struct {
	call     *ast.CallExpr
	variable types.Object
	held     bool
}

// isBodySource reports whether expr is a request body, a call of
// http.MaxBytesReader, or a variable assigned from either.
func isBodySource(pass *analysis.Pass, expr ast.Expr, variables map[types.Object]bool) bool {
	switch source := ast.Unparen(expr).(type) {
	case *ast.CallExpr:
		return syntax.Called(maxBytesReader(), pass, source)
	case *ast.Ident:
		return variables[pass.TypesInfo.ObjectOf(source)]
	}
	return isRequestBody(pass, expr)
}

// bodyVariables returns the variables assigned a request body or a call
// of http.MaxBytesReader.
func bodyVariables(pass *analysis.Pass, files []*ast.File) map[types.Object]bool {
	variables := map[types.Object]bool{}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			for target, value := range pairs(n) {
				if ident, ok := target.(*ast.Ident); ok && isBodySource(pass, value, map[types.Object]bool{}) {
					variables[pass.TypesInfo.ObjectOf(ident)] = true
				}
			}
			return true
		})
	}
	return variables
}

// pairs yields each target and value of an assignment or variable
// declaration that has as many values as targets.
func pairs(n ast.Node) iter.Seq2[ast.Expr, ast.Expr] {
	return func(yield func(ast.Expr, ast.Expr) bool) {
		var targets, values []ast.Expr
		switch node := n.(type) {
		case *ast.AssignStmt:
			targets, values = node.Lhs, node.Rhs
		case *ast.ValueSpec:
			for _, name := range node.Names {
				targets = append(targets, name)
			}
			values = node.Values
		}
		if len(targets) != len(values) {
			return
		}
		for i, target := range targets {
			if !yield(target, values[i]) {
				return
			}
		}
	}
}

func requestDecoders(pass *analysis.Pass, files []*ast.File) []bodyDecoder {
	variables := bodyVariables(pass, files)
	newDecoder := syntax.Qualified{Package: encodingJSON, Name: "NewDecoder"}
	var decoders []bodyDecoder
	in := inspector.New(files)
	for cursor := range in.Root().Preorder((*ast.CallExpr)(nil)) {
		switch call := cursor.Node().(type) {
		case *ast.CallExpr:
			if !syntax.Called(newDecoder, pass, call) || !isBodySource(pass, call.Args[0], variables) {
				continue
			}
			decoder := bodyDecoder{call: call}
			decoder.variable, decoder.held = holder(pass, cursor)
			decoders = append(decoders, decoder)
		}
	}
	return decoders
}

// holder returns the variable a value is assigned to, when the value at
// the cursor is the right-hand side of an assignment or declaration.
func holder(pass *analysis.Pass, cursor inspector.Cursor) (types.Object, bool) {
	for target, value := range pairs(cursor.Parent().Node()) {
		if ident, ok := target.(*ast.Ident); ok && value == cursor.Node() {
			return pass.TypesInfo.ObjectOf(ident), true
		}
	}
	return nil, false
}

func checkUnknownFields(pass *analysis.Pass) {
	files := httpsyntax.HttpFiles(pass)
	for _, decoder := range requestDecoders(pass, files) {
		switch {
		case !decoder.held:
			pass.Reportf(decoder.call.Pos(),
				"assign the request body decoder to a variable and call DisallowUnknownFields on it")
		case methodCalls(pass, files, decoder.variable)["DisallowUnknownFields"] == 0:
			pass.Reportf(decoder.call.Pos(), "call DisallowUnknownFields on the request body decoder")
		}
	}
}

func checkTrailingData(pass *analysis.Pass) {
	files := httpsyntax.HttpFiles(pass)
	for _, decoder := range requestDecoders(pass, files) {
		if !decoder.held {
			pass.Reportf(decoder.call.Pos(),
				"assign the request body decoder to a variable and decode again to check for trailing data")
			continue
		}
		counts := methodCalls(pass, files, decoder.variable)
		if counts["Decode"] < decodesForTrailingCheck && counts["More"] == 0 {
			pass.Reportf(decoder.call.Pos(),
				"check that the request body holds a single JSON value: a second Decode should return io.EOF")
		}
	}
}
