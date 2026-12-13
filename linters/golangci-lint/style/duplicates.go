package style

import (
	"bytes"
	"go/ast"
	"go/printer"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/syntax"
	"github.com/temporalio/canon/internal/testsyntax"
)

// defaultMinStatements is the fewest statements a duplicated helper needs
// to be flagged.
const defaultMinStatements = 2

type duplicatedHelpersSettings struct {
	// MinStatements is the fewest statements a helper needs before its
	// duplicates are flagged.
	MinStatements int `json:"minStatements"`
}

// duplicatedHelpersDoc explains how duplicatedHelpers is checked.
const duplicatedHelpersDoc = `Flags a top-level function in a _test.go file that has the same
signature and the same body, ignoring comments and formatting, as a
function in another _test.go file of the package. Test, Benchmark, Fuzz and
Example functions are not helpers, and helpers with fewer than
"minStatements" statements (2 by default) are ignored.`

func duplicatedHelpersRule() syntax.Definition {
	info := rule.Info{
		ID: "test-duplicate-helpers", Family: "test", Class: rule.Style,
		Source:  testsyntax.ConventionSource,
		Summary: "test helpers duplicated across a package's test files become a method on the relevant type",
	}
	return syntax.SimpleRule(info, duplicatedHelpersDoc, duplicatedHelpersSettings{MinStatements: defaultMinStatements}, func(config duplicatedHelpersSettings) testsyntax.Check {
		return func(pass *analysis.Pass) {
			reportDuplicatedHelpers(pass, config.MinStatements)
		}
	})
}

// helperOrigin is where a test helper was first seen.
type helperOrigin struct {
	name string
	file string
}

// reportDuplicatedHelpers flags each test helper whose signature and body
// repeat a helper in another test file of the package.
func reportDuplicatedHelpers(pass *analysis.Pass, minStatements int) {
	seen := map[string]helperOrigin{}
	for _, source := range testsyntax.SourceFiles(pass) {
		if !source.TestFile {
			continue
		}
		for _, decl := range source.File.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && isHelper(fn, minStatements) {
				checkHelper(pass, fn, source.Name, seen)
			}
		}
	}
}

// isHelper reports whether fn is a function, not a method or a test entry
// point, with at least minStatements statements.
func isHelper(fn *ast.FuncDecl, minStatements int) bool {
	return fn.Recv == nil && fn.Body != nil && len(fn.Body.List) >= minStatements && !testEntryPoint(fn.Name.Name)
}

// checkHelper records the helper the first time its signature and body are
// seen, and flags it when they were first seen in another file.
func checkHelper(pass *analysis.Pass, fn *ast.FuncDecl, file string, seen map[string]helperOrigin) {
	var body bytes.Buffer
	// Printing a syntax tree into a buffer cannot fail.
	_ = printer.Fprint(&body, pass.Fset, fn.Body)
	key := pass.TypesInfo.Defs[fn.Name].Type().String() + " " + strings.Join(strings.Fields(body.String()), " ")
	first, duplicate := seen[key]
	if !duplicate {
		seen[key] = helperOrigin{name: fn.Name.Name, file: file}
		return
	}
	if first.file != file {
		pass.Reportf(fn.Pos(), "%s duplicates %s in %s; make it a method on the type it helps test", fn.Name.Name, first.name, filepath.Base(first.file))
	}
}

// testEntryPoint reports whether name is a Test, Benchmark, Fuzz or Example
// function's name.
func testEntryPoint(name string) bool {
	for _, prefix := range []string{"Test", "Benchmark", "Fuzz", "Example"} {
		rest, ok := strings.CutPrefix(name, prefix)
		if !ok {
			continue
		}
		next, _ := utf8.DecodeRuneInString(rest)
		if rest == "" || !unicode.IsLower(next) {
			return true
		}
	}
	return false
}
