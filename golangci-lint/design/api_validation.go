package design

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/apisyntax"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

const validateMethod = "Validate"

// criticalSettings lists the types whose fields must be private.
type criticalSettings struct {
	// Types are the names of critical types, in addition to types whose doc
	// comment has a line reading Marker.
	Types []string `json:"types"`
	// Marker, when set, is a line of a type's doc comment that marks the
	// type critical.
	Marker string `json:"marker"`
}

// validatedConstructorErrorRule describes the rule that a constructor of a type with invariants returns (T, error).
func validatedConstructorErrorRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info:    rule.Info{ID: "constructor-validation-error", Family: "constructor", Source: apisyntax.ConventionSource, Class: rule.Design, Summary: "a constructor of a type with invariants returns (T, error)"},
		Details: "Flags a New... constructor of a type with a Validate() error method whose last result is not error.",
		Check:   checkValidatedReturnsError,
	}
}

// constructorRejectsMalformedRule describes the rule that a constructor's non-nil error means the value is unusable.
func constructorRejectsMalformedRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "constructor-rejects-malformed", Family: "constructor", Source: apisyntax.ConventionSource, Class: rule.Design, Summary: "a constructor's non-nil error means the value is unusable"},
		Details: "In a constructor whose last result is error, flags a return of a non-nil, non-empty value " +
			"together with an error that is not the literal nil.",
		Check: checkRejectsMalformed,
	}
}

// validateMethodRule describes the rule that a type validated at construction exposes Validate() error.
func validateMethodRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "constructor-validate-method", Family: "constructor", Source: apisyntax.ConventionSource, Class: rule.Design, Summary: "a type validated at construction exposes Validate() error"},
		Details: "Flags a constructor that returns an error built by errors.New or by fmt.Errorf without %w, " +
			"which marks it as validating, when its type has no Validate() error method and has a field " +
			"code outside the package can set (an exported field, its own or promoted from an embedded " +
			"struct): Validate is exposed so that such a value can be checked again after it changes, and a value " +
			"whose fields are all private changes only through its own methods. Returns inside " +
			"`if p == nil` for a parameter p (a missing argument, not a malformed value) or inside " +
			"`if err != nil` (a failure, not a validation) do not count.",
		Check: checkValidateExposed,
	}
}

// constructorCallsValidateRule describes the rule that the constructor calls Validate() or shares its code.
func constructorCallsValidateRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "constructor-calls-validate", Family: "constructor", Source: apisyntax.ConventionSource, Class: rule.Design, Summary: "the constructor calls Validate() or shares its code"},
		Details: "Flags a constructor returning an error, for a type with a Validate method, that calls neither " +
			"Validate nor any function Validate calls.",
		Check: checkConstructorValidates,
	}
}

// criticalPrivateFieldsRule describes the rule that a critical type has private fields with accessors that keep it valid.
func criticalPrivateFieldsRule() syntax.ConfiguredRule {
	critical := &criticalSettings{}
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "struct-critical-fields", Family: "struct", Source: apisyntax.ConventionSource, Class: rule.Design, Summary: "a critical type has private fields with accessors that keep it valid"},
		Details: "Flags exported fields of critical types: those named in the types setting, and, when the marker " +
			"setting is set, those whose doc comment has a line reading the marker. With neither set, it checks " +
			"nothing.",
		Options: critical,
		Check:   func(pass *analysis.Pass) { checkCriticalFields(pass, critical) },
	}
}

func hasValidate(typeName *types.TypeName) bool {
	selection := types.NewMethodSet(types.NewPointer(typeName.Type())).Lookup(nil, validateMethod)
	if selection == nil {
		return false
	}
	signature, _ := selection.Type().(*types.Signature)
	return signature.Params().Len() == 0 && signature.Results().Len() == 1 && syntax.IsErrorType(signature.Results().At(0).Type())
}

// constructor is a New... function whose first result is a struct type of
// the package being analyzed.
type constructor struct {
	fn       *ast.FuncDecl
	typeName *types.TypeName
	results  []types.Type
}

func (c constructor) returnsError() bool {
	return len(c.results) > 1 && syntax.IsErrorType(c.results[len(c.results)-1])
}

func constructors(pass *analysis.Pass) []constructor {
	var found []constructor
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		returned := syntax.Results(pass, fn)
		if fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, newPrefix) || len(returned) == 0 {
			continue
		}
		named := syntax.NamedOf(returned[0])
		if named != nil && named.Obj().Pkg() == pass.Pkg && syntax.StructOf(named) != nil {
			found = append(found, constructor{fn: fn, typeName: named.Obj(), results: returned})
		}
	}
	return found
}

func checkValidatedReturnsError(pass *analysis.Pass) {
	for _, ctor := range constructors(pass) {
		if hasValidate(ctor.typeName) && !ctor.returnsError() {
			pass.Reportf(ctor.fn.Name.Pos(), "%s builds a validated type; return (%s, error)", ctor.fn.Name.Name, ctor.typeName.Name())
		}
	}
}

func isEmptyValue(pass *analysis.Pass, expr ast.Expr) bool {
	value := ast.Unparen(expr)
	if address, ok := value.(*ast.UnaryExpr); ok && address.Op == token.AND {
		value = ast.Unparen(address.X)
	}
	literal, ok := value.(*ast.CompositeLit)
	return syntax.IsNilIdent(pass, expr) || (ok && len(literal.Elts) == 0)
}

func checkRejectsMalformed(pass *analysis.Pass) {
	for _, ctor := range constructors(pass) {
		if !ctor.returnsError() {
			continue
		}
		syntax.Returns(ctor.fn, func(stmt *ast.ReturnStmt) {
			if len(stmt.Results) != len(ctor.results) {
				return
			}
			last := stmt.Results[len(stmt.Results)-1]
			if !syntax.IsNilIdent(pass, last) && !isEmptyValue(pass, stmt.Results[0]) {
				pass.Reportf(stmt.Pos(), "return nil or an empty value with an error, so a malformed value can't be used")
			}
		})
	}
}

// isValidationError reports whether expr is errors.New(...) or
// fmt.Errorf(...) whose format has no %w.
func isValidationError(pass *analysis.Pass, expr ast.Expr) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return false
	}
	callee := syntax.CallObject(pass, call)
	if callee == nil {
		return false
	}
	switch callee.FullName() {
	case "errors.New":
		return true
	case "fmt.Errorf":
		format := pass.TypesInfo.Types[call.Args[0]].Value
		return format != nil && !strings.Contains(constant.StringVal(format), "%w")
	}
	return false
}

func checkValidateExposed(pass *analysis.Pass) {
	for _, ctor := range constructors(pass) {
		if !ctor.returnsError() || hasValidate(ctor.typeName) || !hasExportedField(syntax.StructOf(ctor.typeName.Type())) {
			continue
		}
		validates := false
		guarded := guardReturns(pass, ctor.fn)
		syntax.Returns(ctor.fn, func(stmt *ast.ReturnStmt) {
			validates = validates || (!guarded[stmt] && len(stmt.Results) > 0 && isValidationError(pass, stmt.Results[len(stmt.Results)-1]))
		})
		if validates {
			pass.Reportf(ctor.fn.Name.Pos(), "%s validates %s; expose the same check as %s.Validate() error",
				ctor.fn.Name.Name, ctor.typeName.Name(), ctor.typeName.Name())
		}
	}
}

// hasExportedField reports whether code outside the package can set a field
// of the struct: one of its own fields, or one promoted from a struct it
// embeds, is exported. The decision exposes Validate "so that it can be
// re-checked if mutated"; a value whose fields are all private changes only
// through its package's methods, which keep it well-formed as the decision
// asks of critical types, and has nothing for a caller to re-check.
func hasExportedField(structType *types.Struct) bool {
	for field := range structType.Fields() {
		if field.Exported() {
			return true
		}
		if embedded := syntax.StructOf(field.Type()); field.Embedded() && embedded != nil && hasExportedField(embedded) {
			return true
		}
	}
	return false
}

// guardReturns returns the return statements of fn inside the body of an
// if statement whose condition is `p == nil` for a parameter p, or
// `err != nil` for an error err: they reject a missing argument or pass on a
// failure, rather than validate a value.
func guardReturns(pass *analysis.Pass, fn *ast.FuncDecl) map[*ast.ReturnStmt]bool {
	params := map[types.Object]bool{}
	for _, field := range fn.Type.Params.List {
		for _, name := range field.Names {
			params[pass.TypesInfo.Defs[name]] = true
		}
	}
	guarded := map[*ast.ReturnStmt]bool{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		stmt, ok := n.(*ast.IfStmt)
		if !ok || !isGuard(pass, stmt.Cond, params) {
			return true
		}
		ast.Inspect(stmt.Body, func(inner ast.Node) bool {
			if ret, ok := inner.(*ast.ReturnStmt); ok {
				guarded[ret] = true
			}
			return true
		})
		return true
	})
	return guarded
}

// isGuard reports whether cond is `p == nil` for one of params or
// `e != nil` for an expression e of type error.
func isGuard(pass *analysis.Pass, cond ast.Expr, params map[types.Object]bool) bool {
	binary, ok := ast.Unparen(cond).(*ast.BinaryExpr)
	if !ok || !syntax.IsNilIdent(pass, binary.Y) {
		return false
	}
	// Only == and != compare with nil.
	if binary.Op == token.EQL {
		return syntax.NamesOneOf(pass, binary.X, params)
	}
	return syntax.IsErrorType(pass.TypesInfo.TypeOf(binary.X))
}

// calls returns the functions and methods called in node.
func calls(pass *analysis.Pass, node ast.Node) []*types.Func {
	var called []*types.Func
	ast.Inspect(node, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if callee := syntax.CallObject(pass, call); callee != nil {
				called = append(called, callee)
			}
		}
		return true
	})
	return called
}

// validateBody returns the Validate method declared for typeName.
func validateBody(pass *analysis.Pass, typeName *types.TypeName) *ast.FuncDecl {
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		if fn.Name.Name == validateMethod && syntax.NamedOf(syntax.ReceiverType(pass, fn)) != nil && syntax.NamedOf(syntax.ReceiverType(pass, fn)).Obj() == typeName {
			return fn
		}
	}
	return nil
}

func checkConstructorValidates(pass *analysis.Pass) {
	for _, ctor := range constructors(pass) {
		validate := validateBody(pass, ctor.typeName)
		if !ctor.returnsError() || validate == nil {
			continue
		}
		validateObject := pass.TypesInfo.Defs[validate.Name]
		shared := calls(pass, validate.Body)
		ok := slices.ContainsFunc(calls(pass, ctor.fn.Body), func(callee *types.Func) bool {
			return types.Object(callee) == validateObject || slices.Contains(shared, callee)
		})
		if !ok {
			pass.Reportf(ctor.fn.Name.Pos(), "%s must call %s.Validate() or share its checks", ctor.fn.Name.Name, ctor.typeName.Name())
		}
	}
}

func isCritical(spec *ast.TypeSpec, doc *ast.CommentGroup, critical *criticalSettings) bool {
	if slices.Contains(critical.Types, spec.Name.Name) {
		return true
	}
	for _, group := range []*ast.CommentGroup{doc, spec.Doc} {
		if critical.Marker != "" && group != nil && slices.Contains(strings.Split(group.Text(), newline), critical.Marker) {
			return true
		}
	}
	return false
}

func checkCriticalFields(pass *analysis.Pass, critical *criticalSettings) {
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok || !isCritical(typeSpec, gen.Doc, critical) {
					continue
				}
				reportExportedFields(pass, typeSpec)
			}
		}
	}
}

func reportExportedFields(pass *analysis.Pass, spec *ast.TypeSpec) {
	structType, ok := spec.Type.(*ast.StructType)
	if !ok {
		return
	}
	for _, field := range structType.Fields.List {
		for _, name := range field.Names {
			if name.IsExported() {
				pass.Reportf(name.Pos(), "%s is critical; make %s private and add an accessor that keeps it valid",
					spec.Name.Name, name.Name)
			}
		}
	}
}
