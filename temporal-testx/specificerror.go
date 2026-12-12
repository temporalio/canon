package temporaltestx

import (
	"github.com/temporalio/lintx/internal/mirrors"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

var specificerrorInfo = rule.Info{
	ID: "specificerror", Source: "general Go testing conventions", Summary: "report tests that only assert the presence of an error",
	Class: rule.Risk, Family: "testing",
}

var (
	// assertionPackages declare the assertion functions and methods.
	assertionPackages = map[string]bool{
		"github.com/stretchr/testify/require": true,
		"github.com/stretchr/testify/assert":  true,
	}
	// weakAssertions pass for any rejection and are reported.
	weakAssertions = map[string]bool{"Error": true, "NotNil": true, "NotEmpty": true}
	// presenceAssertions check presence or size only; they do not count as identifying uses.
	presenceAssertions = map[string]bool{"NoError": true, "Nil": true, "Empty": true, "Len": true}
)

// Analyzers are the package's analyzers.
var Analyzers = mirrors.HonourAll([]*analysis.Analyzer{
	{
		// The specificerror analyzer reports rejection results asserted only for presence.
		Name: "specificerror",
		Doc:  syntax.Cite(specificerrorInfo.Summary, []rule.Info{specificerrorInfo}, specificerrorInfo.ID),
		Run:  run,
	},
}, []rule.Info{specificerrorInfo})

// assertion is a presence-only assertion call and the result it checks.
type assertion struct {
	call *ast.CallExpr
	name string
	arg  ast.Expr
	weak bool
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
				checkFunc(pass, fn.Body)
			}
		}
	}
	return nil, nil //nolint:nilnil // The analyzer reports diagnostics and has no result value.
}

// checkFunc reports weak assertions whose checked value has no identifying use,
// including in literal callbacks.
func checkFunc(pass *analysis.Pass, body *ast.BlockStmt) {
	flow := errorFlow{
		info:     pass.TypesInfo,
		initial:  make(valueSet),
		neutral:  make(map[ast.Expr]bool),
		receive:  make(map[*ast.AssignStmt]bool),
		checks:   make(map[*ast.CallExpr]errorCheck),
		observed: make(valueSet),
	}
	assertions := flow.collect(body)
	if len(flow.initial) > 0 {
		flow.scan(body, flow.initial)
	}
	for _, a := range assertions {
		if _, inline := ast.Unparen(a.arg).(*ast.CallExpr); inline || flow.unobserved(a.call) {
			pass.Reportf(a.call.Pos(), "%s only checks that a rejection occurred. Check the expected error with ErrorIs, ErrorAs, or EqualError", a.name)
		}
	}
}

// presenceAssertion returns call as an assertion from presenceAssertions or weakAssertions.
func presenceAssertion(info *types.Info, call *ast.CallExpr) (assertion, bool) {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || fn.Pkg() == nil || !assertionPackages[fn.Pkg().Path()] {
		return assertion{}, false
	}
	name := fn.Name()
	baseName := strings.TrimSuffix(name, "f")
	weak := weakAssertions[baseName]
	if !weak && !presenceAssertions[baseName] {
		return assertion{}, false
	}
	index := 1
	if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		if selection := info.Selections[selector]; selection != nil && selection.Kind() == types.MethodVal {
			index = 0
		}
	}
	if len(call.Args) <= index {
		return assertion{}, false
	}
	return assertion{call: call, name: name, arg: call.Args[index], weak: weak}, true
}
