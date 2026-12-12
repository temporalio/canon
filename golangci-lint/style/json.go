package style

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/httpsyntax"
	"github.com/temporalio/lintx/internal/syntax"
)

// The encoding/json functions handlers should reach only through helpers.
func jsonFunctions() []syntax.Qualified {
	return []syntax.Qualified{
		{Package: httpsyntax.JsonPath, Name: "NewDecoder"},
		{Package: httpsyntax.JsonPath, Name: "NewEncoder"},
		{Package: httpsyntax.JsonPath, Name: "Marshal"},
		{Package: httpsyntax.JsonPath, Name: "MarshalIndent"},
		{Package: httpsyntax.JsonPath, Name: "Unmarshal"},
	}
}

// inlineJSON is a call of an encoding/json function in a handler.
type inlineJSON struct {
	pos  token.Pos
	name string
}

// checkJSONHelpers reports the JSON calls in the package's handlers when
// there are several. A single one is the package's only place that encodes
// or decodes in a handler already, so a shared helper would have nothing to
// share.
func checkJSONHelpers(pass *analysis.Pass) {
	seen := map[token.Pos]bool{}
	var calls []inlineJSON
	for _, file := range httpsyntax.HttpFiles(pass) {
		ast.Inspect(file, func(n ast.Node) bool {
			switch fn := n.(type) {
			case *ast.FuncDecl:
				calls = collectInlineJSON(pass, fn.Type, fn.Body, seen, calls)
			case *ast.FuncLit:
				calls = collectInlineJSON(pass, fn.Type, fn.Body, seen, calls)
			}
			return true
		})
	}
	if len(calls) < minSharedJSON {
		return
	}
	for _, call := range calls {
		pass.Reportf(call.pos, "encode and decode JSON through shared helpers instead of calling json.%s in a handler", call.name)
	}
}

// minSharedJSON is the number of JSON calls in handlers from which a shared
// helper has callers to share it.
const minSharedJSON = 2

func collectInlineJSON(pass *analysis.Pass, signature *ast.FuncType, body *ast.BlockStmt, seen map[token.Pos]bool, calls []inlineJSON) []inlineJSON {
	if body == nil || !isHandlerSignature(pass, signature) {
		return calls
	}
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || seen[call.Pos()] {
			return true
		}
		for _, function := range jsonFunctions() {
			if syntax.Called(function, pass, call) {
				seen[call.Pos()] = true
				calls = append(calls, inlineJSON{pos: call.Pos(), name: function.Name})
			}
		}
		return true
	})
	return calls
}
