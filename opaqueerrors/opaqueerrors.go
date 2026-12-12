// Package opaqueerrors reports replacement errors that may hide context cancellation.
package opaqueerrors

import (
	"github.com/temporalio/lintx/internal/mirrors"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

var opaqueerrorsInfo = rule.Info{
	ID: "opaqueerrors", Source: "general Go correctness and hygiene", Summary: "report replacement errors that may hide context cancellation",
	Class: rule.Bug, Family: "errors",
}

var wrapVerb = regexp.MustCompile(`%(\[[0-9]+\]|[0-9.+# *-])*w`)

// Analyzer checks errors from calls that receive a context or read its status.
var Analyzer = mirrors.HonourAll([]*analysis.Analyzer{{
	Name: "opaqueerrors",
	Doc:  syntax.Cite(opaqueerrorsInfo.Summary, []rule.Info{opaqueerrorsInfo}, opaqueerrorsInfo.ID),
	Run:  run,
}}, []rule.Info{opaqueerrorsInfo})[0]

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.PositionFor(file.Pos(), false).Filename, "_test.go") {
			continue
		}
		for node := range ast.Preorder(file) {
			if block, ok := node.(*ast.BlockStmt); ok {
				checkBlock(pass, block)
			}
		}
	}
	return nil, nil //nolint:nilnil // The analyzer reports diagnostics and has no result value.
}

func checkBlock(pass *analysis.Pass, block *ast.BlockStmt) {
	for i, stmt := range block.List {
		branch, ok := stmt.(*ast.IfStmt)
		if !ok {
			continue
		}
		source := branch.Init
		if source == nil && i > 0 {
			source = block.List[i-1]
		}
		if checksContextError(pass.TypesInfo, branch.Cond, source) {
			checkReturn(pass, branch.Body)
		}
	}
}

func checksContextError(info *types.Info, condition ast.Expr, source ast.Stmt) bool {
	test, ok := ast.Unparen(condition).(*ast.BinaryExpr)
	if !ok {
		return false
	}
	switch test.Op {
	case token.LOR:
		return checksContextError(info, test.X, source) || checksContextError(info, test.Y, source)
	case token.NEQ:
		errVar := nonNilError(info, test)
		if errVar != nil {
			call := assignedCall(info, source, errVar)
			return call != nil && usesContext(info, call)
		}
	}
	return false
}

func nonNilError(info *types.Info, test *ast.BinaryExpr) *types.Var {
	value, nilExpr := ast.Unparen(test.X), ast.Unparen(test.Y)
	if info.Types[value].IsNil() {
		value, nilExpr = nilExpr, value
	}
	id, ok := value.(*ast.Ident)
	if !ok || !info.Types[nilExpr].IsNil() {
		return nil
	}
	errVar, ok := info.ObjectOf(id).(*types.Var)
	if !ok || !types.Identical(errVar.Type(), types.Universe.Lookup("error").Type()) {
		return nil
	}
	return errVar
}

func assignedCall(info *types.Info, stmt ast.Stmt, target *types.Var) *ast.CallExpr {
	assign, ok := stmt.(*ast.AssignStmt)
	if !ok || len(assign.Rhs) != 1 {
		return nil
	}
	call, ok := ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
	if !ok {
		return nil
	}
	for _, lhs := range assign.Lhs {
		if id, ok := ast.Unparen(lhs).(*ast.Ident); ok && info.ObjectOf(id) == target {
			return call
		}
	}
	return nil
}

func usesContext(info *types.Info, call *ast.CallExpr) bool {
	for _, arg := range call.Args {
		if isContextVariable(info, arg) {
			return true
		}
	}
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	return ok && selector.Sel.Name == "Err" && isContextVariable(info, selector.X)
}

func isContextVariable(info *types.Info, expr ast.Expr) bool {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return false
	}
	variable, ok := info.ObjectOf(id).(*types.Var)
	if !ok {
		return false
	}
	named, ok := types.Unalias(variable.Type()).(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "context" && named.Obj().Name() == "Context"
}

func checkReturn(pass *analysis.Pass, block *ast.BlockStmt) {
	for _, stmt := range block.List {
		switch stmt := stmt.(type) {
		case *ast.ExprStmt:
			continue
		case *ast.ReturnStmt:
			for _, result := range stmt.Results {
				if call, ok := ast.Unparen(result).(*ast.CallExpr); ok && isReplacement(pass.TypesInfo, call) {
					pass.Reportf(call.Pos(), "replacement error may hide context cancellation")
				}
			}
		}
		// An earlier branch may already preserve cancellation.
		return
	}
}

func isReplacement(info *types.Info, call *ast.CallExpr) bool {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || fn.Pkg() == nil {
		return false
	}
	switch fn.Pkg().Path() + "." + fn.Name() {
	case "errors.New":
		return true
	case "fmt.Errorf":
		format := info.Types[call.Args[0]].Value
		return format != nil && !wrapVerb.MatchString(strings.ReplaceAll(constant.StringVal(format), "%%", ""))
	default:
		return false
	}
}
