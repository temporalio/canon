package risk

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/entrypoint"
	"github.com/temporalio/lintx/internal/syntax"
)

// The import paths the rules recognize.
const netHTTP = "net/http"

// callsNotifyContext reports whether any call inside node calls
// signal.NotifyContext.
func callsNotifyContext(pass *analysis.Pass, node ast.Node) bool {
	notifyContext := syntax.Qualified{Package: entrypoint.SignalPath, Name: "NotifyContext"}
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && syntax.Called(notifyContext, pass, call) {
			found = true
		}
		return !found
	})
	return found
}
