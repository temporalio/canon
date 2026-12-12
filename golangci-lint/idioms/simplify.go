package idioms

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

func gotoStatements() *analysis.Analyzer {
	return syntax.NewAnalyzer(syntax.RuleInfo(catalog(), gotoID), "Flags every goto statement.", func(pass *analysis.Pass) (any, error) {
		for _, file := range syntax.Handwritten(pass.Files) {
			ast.Inspect(file, func(node ast.Node) bool {
				if branch, ok := node.(*ast.BranchStmt); ok && branch.Tok == token.GOTO {
					pass.Reportf(branch.Pos(), "goto")
				}
				return true
			})
		}
		return nil, nil
	})
}
