package risk

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/optionsyntax"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// ensureDefaultsFirstRule describes the rule that ensureDefaults() is called at the start of the constructor.
func ensureDefaultsFirstRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "option-defaults-first", Family: "option", Source: optionsyntax.ConventionSource, Class: rule.Risk, Summary: "ensureDefaults() is called at the start of the constructor"},
		Details: "In a New* function taking an Options parameter whose type the package declares (another " +
			"package's Options, such as an SDK's, cannot have this package's private ensureDefaults) that has an " +
			"ensureDefaults method (a missing one is options-ensure-defaults' finding), flags the parameter when " +
			"the first statement " +
			"using it, after an optional `if opts == nil { opts = ... }`, is not opts.ensureDefaults(). A " +
			"constructor whose first use passes the parameter, unchanged, to another New* function of the " +
			"package taking the same Options type delegates: that constructor is checked instead.",
		Check: checkEnsureDefaultsFirst,
	}
}

// isNilReset reports whether stmt is `if p == nil { p = ... }`.
func isNilReset(pass *analysis.Pass, stmt ast.Stmt, param types.Object) bool {
	ifStmt, ok := stmt.(*ast.IfStmt)
	if !ok || ifStmt.Init != nil || ifStmt.Else != nil {
		return false
	}
	binary, ok := ifStmt.Cond.(*ast.BinaryExpr)
	if !ok || binary.Op != token.EQL || !syntax.IsNilIdent(pass, binary.Y) {
		return false
	}
	ident, ok := binary.X.(*ast.Ident)
	return ok && pass.TypesInfo.Uses[ident] == param
}

// isEnsureDefaultsCall reports whether stmt is `p.ensureDefaults()`.
func isEnsureDefaultsCall(pass *analysis.Pass, stmt ast.Stmt, param types.Object) bool {
	expr, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := expr.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != optionsyntax.EnsureDefaults {
		return false
	}
	owner, ok := selector.X.(*ast.Ident)
	return ok && pass.TypesInfo.Uses[owner] == param
}

func checkEnsureDefaultsFirst(pass *analysis.Pass) {
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		if !strings.HasPrefix(fn.Name.Name, optionsyntax.NewPrefix) {
			continue
		}
		for _, param := range optionsyntax.OptionsParams(pass, fn) {
			object := pass.TypesInfo.Defs[param]
			if hasEnsureDefaults(object.Type()) && !ensuresFirst(pass, fn.Body.List, object) {
				pass.Reportf(param.Pos(), "call %s.ensureDefaults() before using %s", param.Name, param.Name)
			}
		}
	}
}

// hasEnsureDefaults reports whether the pointer method set of the Options
// type t has an ensureDefaults method. Without one there is nothing to call:
// the missing method is options-ensure-defaults' finding.
func hasEnsureDefaults(t types.Type) bool {
	named := syntax.NamedOf(t)
	object, _, _ := types.LookupFieldOrMethod(types.NewPointer(named), true, named.Obj().Pkg(), optionsyntax.EnsureDefaults)
	_, isMethod := object.(*types.Func)
	return isMethod
}

func ensuresFirst(pass *analysis.Pass, stmts []ast.Stmt, param types.Object) bool {
	uses := func(ident *ast.Ident) bool { return pass.TypesInfo.Uses[ident] == param }
	for _, stmt := range stmts {
		if !syntax.Mentions(stmt, uses) || isNilReset(pass, stmt, param) {
			continue
		}
		return isEnsureDefaultsCall(pass, stmt, param) || delegates(pass, stmt, param)
	}
	return false
}

// delegates reports whether stmt passes param, as a whole argument, to a
// New* function of the package that takes param's type, and uses param in
// no other way: that constructor calls ensureDefaults.
func delegates(pass *analysis.Pass, stmt ast.Stmt, param types.Object) bool {
	passed, other := false, false
	ast.Inspect(stmt, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CallExpr:
			callee := syntax.CallObject(pass, node)
			for _, arg := range node.Args {
				ident, ok := ast.Unparen(arg).(*ast.Ident)
				if !ok || pass.TypesInfo.Uses[ident] != param {
					continue
				}
				if callee != nil && callee.Pkg() == pass.Pkg && strings.HasPrefix(callee.Name(), optionsyntax.NewPrefix) &&
					callee.Signature().Recv() == nil && optionsyntax.TakesType(callee.Signature(), param.Type()) {
					passed = true
				} else {
					other = true
				}
			}
		case *ast.SelectorExpr:
			if ident, ok := node.X.(*ast.Ident); ok && pass.TypesInfo.Uses[ident] == param {
				other = true
			}
		}
		return true
	})
	return passed && !other
}
