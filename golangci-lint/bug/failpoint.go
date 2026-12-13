package bug

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
	"github.com/temporalio/lintx/internal/testsyntax"
)

type failpointHandleSettings struct {
	// Failpoint is the failpoint package's import path.
	Failpoint string `json:"failpoint"`
	// Block names the functions that inject a blocking failpoint.
	Block []string `json:"block"`
	// Wait names the handle methods that wait for the failpoint.
	Wait []string `json:"wait"`
	// Disable names the handle methods that disable the failpoint.
	Disable []string `json:"disable"`
}

func failpointHandleRule() syntax.Definition {
	info := rule.Info{
		ID: "failpoint-handle-released", Family: "failpoint", Class: rule.Bug,
		Source:  testsyntax.ConventionSource,
		Summary: "every blocking failpoint's handle is waited on and disabled",
	}
	doc := `Flags a call of a "block" function of the "failpoint" package whose
handle, the last result, is discarded, and a handle assigned to a variable
on which the enclosing function never calls a "wait" method or a "disable"
method. The settings name the package's functions and methods. Handles
stored in fields are not checked. With no "failpoint" package set, it
checks nothing.`
	defaults := failpointHandleSettings{}
	return syntax.SimpleRule(info, doc, defaults, func(config failpointHandleSettings) testsyntax.Check {
		return func(pass *analysis.Pass) {
			for _, source := range testsyntax.SourceFiles(pass) {
				for _, decl := range source.File.Decls {
					if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
						config.checkHandles(pass, fn.Body)
					}
				}
			}
		}
	})
}

func (s failpointHandleSettings) blocks(info *types.Info, expr ast.Expr) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return false
	}
	callee := testsyntax.CalleeOf(info, call)
	return callee != nil && s.Failpoint != "" && testsyntax.PackageOf(callee) == s.Failpoint && slices.Contains(s.Block, callee.Name())
}

func (s failpointHandleSettings) checkHandles(pass *analysis.Pass, body *ast.BlockStmt) {
	ast.Inspect(body, func(node ast.Node) bool {
		switch statement := node.(type) {
		case *ast.ExprStmt:
			if s.blocks(pass.TypesInfo, statement.X) {
				pass.Reportf(statement.Pos(), "keep the failpoint handle so the test can wait on it and disable it")
			}
		case *ast.AssignStmt:
			if len(statement.Rhs) == 1 && s.blocks(pass.TypesInfo, statement.Rhs[0]) {
				s.checkHandle(pass, body, statement.Lhs[len(statement.Lhs)-1])
			}
		}
		return true
	})
}

func (s failpointHandleSettings) checkHandle(pass *analysis.Pass, body *ast.BlockStmt, handle ast.Expr) {
	ident, ok := handle.(*ast.Ident)
	if !ok {
		return
	}
	object := pass.TypesInfo.ObjectOf(ident)
	if object == nil {
		pass.Reportf(ident.Pos(), "keep the failpoint handle so the test can wait on it and disable it")
		return
	}
	if !callsMethod(pass.TypesInfo, body, object, s.Wait) {
		pass.Reportf(ident.Pos(), "the test never waits on failpoint handle %s", ident.Name)
	}
	if !callsMethod(pass.TypesInfo, body, object, s.Disable) {
		pass.Reportf(ident.Pos(), "the test never disables failpoint handle %s", ident.Name)
	}
}

// callsMethod reports whether code under root calls one of the named
// methods on the variable object.
func callsMethod(info *types.Info, root ast.Node, object types.Object, names []string) bool {
	found := false
	testsyntax.ForEachCall(root, func(call *ast.CallExpr) {
		selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || !slices.Contains(names, selector.Sel.Name) {
			return
		}
		receiver, ok := ast.Unparen(selector.X).(*ast.Ident)
		found = found || ok && info.ObjectOf(receiver) == object
	})
	return found
}
