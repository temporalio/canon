package design

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/optionsyntax"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// requiredParamsPositionalRule describes the rule that required parameters are positional, never fields of an Options struct.
func requiredParamsPositionalRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "option-required-params", Family: "option", Source: optionsyntax.ConventionSource, Class: rule.Design, Summary: "required parameters are positional, never fields of an Options struct"},
		Details: "Flags `if opts.F == nil|\"\"|0` in a function taking a *Options parameter when the branch " +
			"itself, at its top level, returns a non-nil error or panics: F is required, so it belongs in the " +
			"signature. A branch that fills F in and fails only in a nested statement, such as a switch's " +
			"default case, defaults F rather than requiring it.",
		Check: checkRequiredPositional,
	}
}

// optionsEnsureDefaultsRule describes the rule that every Options struct has a private ensureDefaults().
func optionsEnsureDefaultsRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "options-ensure-defaults", Family: "options", Source: optionsyntax.ConventionSource, Class: rule.Design, Summary: "every Options struct has a private ensureDefaults()"},
		Details: "Flags a struct ending in Options, that a constructor of the package takes or a function " +
			"Default<Name> returns (as for options-file), whose pointer method set has no ensureDefaults " +
			"method, when two functions of the package give one of its fields that can be nil (its own or " +
			"promoted from an embedded struct) the same default: each, in the branch of an if statement taken " +
			"when the field, or a variable or struct field assigned straight from it, is nil, assigns it the " +
			"same expression. ensureDefaults is the one predictably named place that sets nil fields to their " +
			"defaults; a default written out in two constructors is the duplication it removes. " +
			"Not flagged: a default set in one function, which ensureDefaults would only move; defaults that " +
			"differ between functions, such as a host that depends on the backend, which one ensureDefaults " +
			"could not hold; structs embedding fx.In (dig.In), which are dependency bundles; and the targets " +
			"of functional options (the package declares a function type, or an interface method, taking a " +
			"pointer to the struct), whose defaults are set where they are built.",
		Check: checkEnsureDefaultsExists,
	}
}

// isZeroValue reports whether expr is nil, "" or 0.
func isZeroValue(pass *analysis.Pass, expr ast.Expr) bool {
	if syntax.IsNilIdent(pass, expr) {
		return true
	}
	value := pass.TypesInfo.Types[expr].Value
	return value != nil && (value.ExactString() == `""` || value.ExactString() == "0")
}

// requiredField returns the field name when cond is `param.F == zero`.
func requiredField(pass *analysis.Pass, cond ast.Expr, param types.Object) (string, bool) {
	binary, ok := cond.(*ast.BinaryExpr)
	if !ok || binary.Op != token.EQL || !isZeroValue(pass, binary.Y) {
		return "", false
	}
	selector, ok := binary.X.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	owner, ok := selector.X.(*ast.Ident)
	if !ok || pass.TypesInfo.Uses[owner] != param {
		return "", false
	}
	return selector.Sel.Name, true
}

// rejects reports whether one of block's own statements, not one nested in
// another statement, returns a non-nil last result or panics.
func rejects(pass *analysis.Pass, block *ast.BlockStmt) bool {
	for _, stmt := range block.List {
		switch node := stmt.(type) {
		case *ast.ReturnStmt:
			if len(node.Results) > 0 && !syntax.IsNilIdent(pass, node.Results[len(node.Results)-1]) {
				return true
			}
		case *ast.ExprStmt:
			if call, ok := node.X.(*ast.CallExpr); ok && syntax.CalleeName(call) == builtinPanic {
				return true
			}
		}
	}
	return false
}

func checkRequiredPositional(pass *analysis.Pass) {
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		for _, param := range optionsyntax.OptionsParams(pass, fn) {
			object := pass.TypesInfo.Defs[param]
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				stmt, ok := n.(*ast.IfStmt)
				if !ok {
					return true
				}
				if field, ok := requiredField(pass, stmt.Cond, object); ok && rejects(pass, stmt.Body) {
					pass.Reportf(stmt.Pos(), "%s.%s is required; make it a constructor parameter", param.Name, field)
				}
				return true
			})
		}
	}
}

func checkEnsureDefaultsExists(pass *analysis.Pass) {
	var duplicated map[*types.Var][]string
	for _, options := range optionsyntax.OptionsTypes(pass) {
		methods := types.NewMethodSet(types.NewPointer(options.Named))
		if optionsyntax.IsFunctionalOptionsTarget(pass, options.Named) || methods.Lookup(pass.Pkg, optionsyntax.EnsureDefaults) != nil {
			continue
		}
		if duplicated == nil {
			duplicated = duplicatedDefaults(pass)
		}
		for _, field := range nilableFields(options.Named) {
			if functions := duplicated[field]; functions != nil {
				pass.Reportf(options.Spec.Name.Pos(), "%s needs a private ensureDefaults method: %s and %s both default %s",
					options.Spec.Name.Name, functions[0], functions[1], field.Name())
				break
			}
		}
	}
}

// nilableFields returns the fields of the struct t refers to, its own and
// those promoted from embedded structs, that can be nil: the fields
// ensureDefaults sets to defaults.
func nilableFields(t types.Type) []*types.Var {
	var found []*types.Var
	for field := range syntax.StructOf(t).Fields() {
		switch field.Type().Underlying().(type) {
		case *types.Pointer, *types.Interface, *types.Signature, *types.Map, *types.Slice, *types.Chan:
			found = append(found, field)
		case *types.Struct:
			if field.Embedded() {
				found = append(found, nilableFields(field.Type())...)
			}
		}
	}
	return found
}

// fieldDefault is a default given to a struct field: the field, and the
// expression assigned when it is nil.
type fieldDefault struct {
	field *types.Var
	value string
}

// duplicatedDefaults returns, for each struct field that two functions of
// the package's hand-written production files give the same default, the
// names of two such functions, in source order.
func duplicatedDefaults(pass *analysis.Pass) map[*types.Var][]string {
	carried := carriedFields(pass)
	sites := map[fieldDefault][]*ast.FuncDecl{}
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if stmt, ok := n.(*ast.IfStmt); ok {
				for _, found := range defaultsIn(pass, stmt, carried) {
					if functions := sites[found]; !slices.Contains(functions, fn) {
						sites[found] = append(functions, fn)
					}
				}
			}
			return true
		})
	}
	duplicated := map[*types.Var][]string{}
	for found, functions := range sites {
		if len(functions) > 1 && duplicated[found.field] == nil {
			duplicated[found.field] = []string{functions[0].Name.Name, functions[1].Name.Name}
		}
	}
	return duplicated
}

// defaultsIn returns the defaults an if statement gives struct fields: its
// condition compares the field, or a variable or struct field carried
// from it, with nil, and the branch taken when it is nil assigns to what
// was compared.
func defaultsIn(pass *analysis.Pass, stmt *ast.IfStmt, carried map[types.Object]*types.Var) []fieldDefault {
	binary, ok := ast.Unparen(stmt.Cond).(*ast.BinaryExpr)
	if !ok {
		return nil
	}
	object := nilCompared(pass, binary)
	field := carried[object]
	var whenNil ast.Node = stmt.Body
	if binary.Op == token.NEQ {
		whenNil = stmt.Else
	}
	if field == nil || whenNil == nil {
		return nil
	}
	var found []fieldDefault
	ast.Inspect(whenNil, func(n ast.Node) bool {
		if assign, ok := n.(*ast.AssignStmt); ok && len(assign.Lhs) == len(assign.Rhs) {
			for i, lhs := range assign.Lhs {
				if optionsObjectOf(pass, lhs) == object {
					found = append(found, fieldDefault{field: field, value: types.ExprString(assign.Rhs[i])})
				}
			}
		}
		return true
	})
	return found
}

// carriedFields maps every struct field the package's hand-written
// production files use, and every variable or struct field assigned
// straight from one, such as a constructor's copy of an option, to the
// field.
func carriedFields(pass *analysis.Pass) map[types.Object]*types.Var {
	carried := map[types.Object]*types.Var{}
	note := func(target types.Object, value ast.Expr) {
		if field, ok := optionsObjectOf(pass, value).(*types.Var); ok && field.IsField() && target != nil {
			carried[field], carried[target] = field, field
		}
	}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				if field, ok := pass.TypesInfo.Uses[n.Sel].(*types.Var); ok && field.IsField() {
					carried[field] = field
				}
			case *ast.KeyValueExpr:
				// A struct literal's key names the field it sets; a map
				// literal's key is a value.
				if key, ok := n.Key.(*ast.Ident); ok {
					note(pass.TypesInfo.Uses[key], n.Value)
				}
			case *ast.AssignStmt:
				if len(n.Lhs) == len(n.Rhs) {
					for i, lhs := range n.Lhs {
						note(optionsObjectOf(pass, lhs), n.Rhs[i])
					}
				}
			}
			return true
		})
	}
	return carried
}

// nilCompared returns the variable or field that `x == nil` or `x != nil`
// compares with nil, or nil.
func nilCompared(pass *analysis.Pass, binary *ast.BinaryExpr) types.Object {
	if binary.Op != token.EQL && binary.Op != token.NEQ || !syntax.IsNilIdent(pass, binary.Y) {
		return nil
	}
	return optionsObjectOf(pass, binary.X)
}

// objectOf returns the variable an identifier or a selector's name refers
// to, or nil.
func optionsObjectOf(pass *analysis.Pass, expr ast.Expr) types.Object {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return pass.TypesInfo.ObjectOf(expr)
	case *ast.SelectorExpr:
		return pass.TypesInfo.ObjectOf(expr.Sel)
	}
	return nil
}
