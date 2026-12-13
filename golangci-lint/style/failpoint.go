package style

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/syntax"
	"github.com/temporalio/canon/internal/testsyntax"
)

type failpointKeySettings struct {
	// Failpoint is the failpoint package's import path.
	Failpoint string `json:"failpoint"`
	// Key is the failpoint key type, written "path.Type".
	Key string `json:"key"`
}

func failpointKeyRule() syntax.Definition {
	info := rule.Info{
		ID: "failpoint-key-enum", Family: "failpoint", Class: rule.Style,
		Source:  testsyntax.ConventionSource,
		Summary: "failpoint keys are constants of the failpoint key enum",
	}
	doc := `Flags a constant argument of the "key" type, written path.Type, passed
to a function or method of the "failpoint" package unless it names a
constant declared in the key type's own package. Literals, conversions
such as Key(3) and constants declared elsewhere are flagged; variables are
not. Until both settings are set, it checks nothing.`
	return syntax.SimpleRule(info, doc, failpointKeySettings{}, func(config failpointKeySettings) testsyntax.Check {
		keyPackage := config.Key[:max(strings.LastIndex(config.Key, testsyntax.Dot), 0)]
		return func(pass *analysis.Pass) {
			if config.Failpoint == "" || config.Key == "" {
				return
			}
			for _, source := range testsyntax.SourceFiles(pass) {
				testsyntax.ForEachCall(source.File, func(call *ast.CallExpr) {
					if testsyntax.CalleePackage(pass.TypesInfo, call) != config.Failpoint {
						return
					}
					for _, arg := range call.Args {
						value := pass.TypesInfo.Types[arg]
						if value.Value != nil && testsyntax.TypeIs(value.Type, config.Key) && !enumConstant(pass.TypesInfo, arg, keyPackage) {
							pass.Reportf(arg.Pos(), "name the failpoint key with a constant of the %s enum", config.Key)
						}
					}
				})
			}
		}
	})
}

// enumConstant reports whether expr names a constant declared in the
// package with the given import path.
func enumConstant(info *types.Info, expr ast.Expr, path string) bool {
	var ident *ast.Ident
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		ident = expr
	case *ast.SelectorExpr:
		ident = expr.Sel
	default:
		return false
	}
	constant, ok := info.Uses[ident].(*types.Const)
	return ok && testsyntax.PackageOf(constant) == path
}
