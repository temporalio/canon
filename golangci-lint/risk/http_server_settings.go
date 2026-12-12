package risk

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// The rule IDs.
const serverTimeoutsID = "server-timeouts"

const listenAndServeID = "no-listen-and-serve"

const clientTimeoutID = "client-timeout"

const defaultMuxID = "no-default-mux"

const unknownFieldsID = "disallow-unknown-fields"

const trailingDataID = "trailing-json"

const errorHelperID = "server-error-helper"

const letsGoFurther = `Alex Edwards, "Let's Go Further"`

// The import paths the rules recognize.
const netHTTPPath = "net/http"

const encodingJSON = "encoding/json"

// errorName is the name of http.Error.
const errorName = "Error"

// defaultTimeouts are the http.Server fields server-timeouts requires.
func defaultTimeouts() []string {
	return []string{"ReadTimeout", "ReadHeaderTimeout", "WriteTimeout", "IdleTimeout"}
}

// timeoutSettings configures server-timeouts.
type timeoutSettings struct {
	Fields []string `json:"fields"`
}

// methodCalls counts the calls of each method on the variable obj.
func methodCalls(pass *analysis.Pass, files []*ast.File, obj types.Object) map[string]int {
	counts := map[string]int{}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if receiver, ok := selector.X.(*ast.Ident); ok && pass.TypesInfo.ObjectOf(receiver) == obj {
				counts[selector.Sel.Name]++
			}
			return true
		})
	}
	return counts
}
