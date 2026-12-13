package design

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/contextsyntax"
	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/syntax"
)

const lifecycleCtx = "lifecycleCtx"

// lifecycleConstructorCtxRule describes the rule that a lifecycle component's constructor takes lifecycleCtx context.Context first.
func lifecycleConstructorCtxRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info:    rule.Info{ID: "constructor-lifecycle-ctx", Family: "constructor", Source: contextsyntax.ConventionSource, Class: rule.Design, Summary: "a lifecycle component's constructor takes lifecycleCtx context.Context first"},
		Details: "Flags a New* function returning a struct with a lifecycleCtx field whose first parameter is not lifecycleCtx context.Context.",
		Check:   checkLifecycleConstructor,
	}
}

func checkLifecycleConstructor(pass *analysis.Pass) {
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		if fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "New") {
			continue
		}
		returned := syntax.Results(pass, fn)
		if len(returned) == 0 || !syntax.HasField(returned[0], lifecycleCtx) {
			continue
		}
		if !takesLifecycleContext(pass, fn) {
			pass.Reportf(fn.Name.Pos(), "%s must take lifecycleCtx context.Context as its first parameter", fn.Name.Name)
		}
	}
}

func takesLifecycleContext(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	params := fn.Type.Params.List
	if len(params) == 0 || len(params[0].Names) == 0 || params[0].Names[0].Name != lifecycleCtx {
		return false
	}
	return syntax.IsContext(pass.TypesInfo.TypeOf(params[0].Type))
}
