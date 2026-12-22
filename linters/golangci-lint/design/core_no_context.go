package design

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/contextsyntax"
	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/setting"
	"github.com/temporalio/canon/internal/syntax"
)

const coreNoContextID = "core-no-context"

func coreNoContextRule() syntax.Definition {
	info := rule.Info{
		ID:      coreNoContextID,
		Family:  "core",
		Source:  "Functional core, imperative shell",
		Class:   rule.Design,
		Summary: "core packages take no context; return effects for the shell to perform",
	}
	return syntax.Definition{Info: info, Build: func() *analysis.Analyzer {
		analyzer := syntax.NewAnalyzer(info, "Checks uses of objects from context in production code in packages matching core-dirs (default internal/domain).", nil)
		settings := setting.PlainFlags(analyzer, defaultCoreDirs(), nil)
		analyzer.Run = setting.Run(settings, checkCoreNoContext)
		return analyzer
	}}
}

func checkCoreNoContext(pass *analysis.Pass, settings coreDirs) {
	pkg := pass.Pkg.Path()
	if module := syntax.ModulePath(pass); module == "" || !settings.isCore(rule.ImportPath(pkg).Within(module)) {
		return
	}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		for node := range ast.Preorder(file) {
			id, ok := node.(*ast.Ident)
			if !ok {
				continue
			}
			obj := pass.TypesInfo.Uses[id]
			if obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == contextsyntax.StdContextPath {
				pass.Reportf(id.Pos(), "core package %s uses context.%s; a core function that needs cancellation does I/O, so return an effect for the shell to perform instead (core_no_context)", pkg, obj.Name())
			}
		}
	}
}
