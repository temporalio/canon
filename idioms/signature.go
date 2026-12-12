package idioms

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// signatureLayout checks how split parameter lists are laid out.
func signatureLayout() *analysis.Analyzer {
	return syntax.SourceAnalyzer(syntax.RuleInfo(catalog(), idSignatureLayout),
		"a split signature has every parameter on one line or one parameter per line\n\n"+
			"Checks the parameter lists of function declarations and function literals that "+
			"do not fit on one line, for layouts that group some parameters on a line and "+
			"others on the next. Flags a list whose first parameter "+
			"starts on the line of the opening parenthesis while a later one starts below it; "+
			"one where a parameter, with a type of its own, starts on the line where the "+
			"previous one ends (a int, b string); and one where a parameter's names and type "+
			"do not all sit on one line (a,\\n b int). Not flagged: names that share a type on "+
			"a line of their own (from, to time.Time), which is one parameter's line, and a "+
			"list whose every parameter is named _, as in a mock's function literal, which "+
			"nobody reads.",
		func(pass *analysis.Pass, file *ast.File) {
			ast.Inspect(file, func(node ast.Node) bool {
				var params *ast.FieldList
				switch function := node.(type) {
				case *ast.FuncDecl:
					params = function.Type.Params
				case *ast.FuncLit:
					params = function.Type.Params
				default:
					return true
				}
				if !allBlank(params.List) && badLayout(pass.Fset, params) {
					pass.Reportf(params.Opening, "put all parameters on one line or one parameter per line")
				}
				return true
			})
		})
}

// badLayout reports whether a parameter list, which has parameters, is
// split across lines without one parameter per line.
func badLayout(fset *token.FileSet, params *ast.FieldList) bool {
	fields := params.List
	line := func(pos token.Pos) int { return fset.Position(pos).Line }
	if line(fields[0].Pos()) == line(fields[len(fields)-1].End()) {
		return false
	}
	for index, field := range fields {
		if index > 0 && line(field.Pos()) == line(fields[index-1].End()) {
			return true
		}
		if index > 0 && line(fields[0].Pos()) == line(params.Opening) {
			return true
		}
		if line(field.Pos()) != line(field.Type.Pos()) {
			return true
		}
	}
	return false
}

// allBlank reports whether every parameter is named _, as is trivially so
// of an empty list.
func allBlank(fields []*ast.Field) bool {
	for _, field := range fields {
		if len(field.Names) == 0 {
			return false
		}
		for _, name := range field.Names {
			if name.Name != "_" {
				return false
			}
		}
	}
	return true
}
