package risk

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/syntax"
	"github.com/temporalio/canon/internal/testsyntax"
)

type failpointWaitContextSettings struct {
	// Failpoint is the failpoint package's import path.
	Failpoint string `json:"failpoint"`
}

func failpointWaitContextRule() syntax.Definition {
	info := rule.Info{
		ID: "failpoint-wait-context", Family: "failpoint", Class: rule.Risk,
		Source:  testsyntax.ConventionSource,
		Summary: "a failpoint's Wait gets t.Context()",
	}
	doc := `Flags a call of a Wait method of a type in the "failpoint" package
whose first argument is not a call of the Context method of a type in the
testing package, such as t.Context() or s.T().Context(). With no
"failpoint" package set, it checks nothing.`
	return syntax.SimpleRule(info, doc, failpointWaitContextSettings{}, func(config failpointWaitContextSettings) testsyntax.Check {
		return func(pass *analysis.Pass) {
			if config.Failpoint == "" {
				return
			}
			for _, source := range testsyntax.SourceFiles(pass) {
				testsyntax.ForEachCall(source.File, func(call *ast.CallExpr) {
					callee := testsyntax.CalleeOf(pass.TypesInfo, call)
					if callee == nil || callee.Name() != "Wait" || !strings.HasPrefix(testsyntax.Qualified(callee), config.Failpoint+testsyntax.Dot) || len(call.Args) == 0 {
						return
					}
					if !testContext(pass.TypesInfo, call.Args[0]) {
						pass.Reportf(call.Args[0].Pos(), "pass t.Context() so the wait ends with the test")
					}
				})
			}
		}
	})
}

func testContext(info *types.Info, arg ast.Expr) bool {
	call, ok := ast.Unparen(arg).(*ast.CallExpr)
	if !ok {
		return false
	}
	callee := testsyntax.CalleeOf(info, call)
	return callee != nil && callee.Name() == "Context" && strings.HasPrefix(testsyntax.Qualified(callee), testingPackage+testsyntax.Dot)
}
