package style

import (
	"go/ast"
	"go/constant"
	"go/token"
	"strings"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

// The defaults of the repeated string literal rule, which are goconst's:
// how many times a string literal may not appear, and how many runes long
// it must be.
const defaultMinimumRepeats = 3

const defaultMinimumLength = 3

// repeatedSettings configures the repeated string literal rule.
type repeatedSettings struct {
	// Minimum is the number of occurrences that is reported.
	Minimum int `json:"minimum"`
	// MinimumLength is the length, in runes, of the shortest string that
	// is reported.
	MinimumLength int `json:"minimumLength"`
}

// testifyPath starts the import paths of testify's packages.
const testifyPath = "github.com/stretchr/testify/"

// supportsTests reports whether a file that is not a _test.go file is test
// code all the same: it imports testing or one of testify's packages, as a
// test suite or test helper does.
func idiomsSupportsTests(file *ast.File) bool {
	for _, spec := range file.Imports {
		path := strings.Trim(spec.Path.Value, "\"`")
		if path == idiomsTestingPath || strings.HasPrefix(path, testifyPath) {
			return true
		}
	}
	return false
}

func repeatedStrings() *analysis.Analyzer {
	analyzer := syntax.NewAnalyzer(syntax.RuleInfo(catalog(), repeatedStringsID), `Flags a string literal at least the configured minimum length long (3
runes by default) whose value appears in the package's non-test,
non-generated files at least the configured minimum number of times (3 by
default), reporting its first occurrence. As in goconst, shorter strings,
such as "/" or "\n", are separators and punctuation rather than shared
values, and only the literals goconst counts are counted: those that are
themselves a right-hand side of an assignment (x := "s" or x = "s"), an
operand of == or !=, a case of a switch, a returned value, a call argument,
or an element, key or value of a composite literal. A literal in a var or
const declaration (var x = "s"), in a larger expression ("s" + x, ("s")), in
an import path or in a struct tag is not counted. Files that import testing
or testify, which are test suites and helpers, are not counted either.
Settings: "minimum" and "minimumLength".`, nil)
	settings := setting.PlainFlags(analyzer, repeatedSettings{Minimum: defaultMinimumRepeats, MinimumLength: defaultMinimumLength}, nil)
	analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, settings repeatedSettings) {
		occurrences := map[string][]*ast.BasicLit{}
		var order []string
		for _, literal := range goconstStrings(pass) {
			value := constant.StringVal(pass.TypesInfo.Types[literal].Value)
			if utf8.RuneCountInString(value) < settings.MinimumLength {
				continue
			}
			if occurrences[value] == nil {
				order = append(order, value)
			}
			occurrences[value] = append(occurrences[value], literal)
		}
		for _, value := range order {
			if found := occurrences[value]; len(found) >= settings.Minimum {
				pass.Reportf(found[0].Pos(), "string %q appears %d times; declare a constant", value, len(found))
			}
		}
	})
	return analyzer
}

// goconstStrings returns the string literals goconst counts in the package's
// production files that import neither testing nor testify: those that are
// directly an assignment's right-hand side, an operand of == or !=, a case,
// a returned value, a call argument, or an element, key or value of a
// composite literal.
func goconstStrings(pass *analysis.Pass) []*ast.BasicLit {
	var found []*ast.BasicLit
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		if idiomsSupportsTests(file) {
			continue
		}
		ast.Inspect(file, func(node ast.Node) bool {
			for _, expr := range counted(node) {
				if literal, ok := expr.(*ast.BasicLit); ok && literal.Kind == token.STRING {
					found = append(found, literal)
				}
			}
			return true
		})
	}
	return found
}

// counted returns the child expressions of node in which goconst counts a
// string literal.
func counted(node ast.Node) []ast.Expr {
	switch node := node.(type) {
	case *ast.AssignStmt:
		return node.Rhs
	case *ast.BinaryExpr:
		if node.Op == token.EQL || node.Op == token.NEQ {
			return []ast.Expr{node.X, node.Y}
		}
	case *ast.CaseClause:
		return node.List
	case *ast.ReturnStmt:
		return node.Results
	case *ast.CallExpr:
		return node.Args
	case *ast.CompositeLit:
		var exprs []ast.Expr
		for _, element := range node.Elts {
			if pair, ok := element.(*ast.KeyValueExpr); ok {
				exprs = append(exprs, pair.Key, pair.Value)
				continue
			}
			exprs = append(exprs, element)
		}
		return exprs
	}
	return nil
}
