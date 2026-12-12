package conventions

import (
	"github.com/temporalio/lintx/internal/rule"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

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

func validationRules() []goRule {
	return []goRule{
		validatedConstructorErrorRule(),
		constructorRejectsMalformedRule(),
		validateMethodRule(),
		constructorCallsValidateRule(),
		protoConversionErrorRule(),
		criticalPrivateFieldsRule(),
	}
}

// validatedConstructorErrorRule describes the rule that a constructor of a type with invariants returns (T, error).
func validatedConstructorErrorRule() goRule {
	return goRule{
		info:  rule.Info{ID: "validated-constructor-error", Source: conventionSource, Class: rule.Design, Family: "api", Summary: "a constructor of a type with invariants returns (T, error)"},
		doc:   "Flags a New... constructor of a type with a Validate() error method whose last result is not error.",
		check: checkValidatedReturnsError,
	}
}

// constructorRejectsMalformedRule describes the rule that a constructor's non-nil error means the value is unusable.
func constructorRejectsMalformedRule() goRule {
	return goRule{
		info: rule.Info{ID: "constructor-rejects-malformed", Source: conventionSource, Class: rule.Design, Family: "api", Summary: "a constructor's non-nil error means the value is unusable"},
		doc: "In a constructor whose last result is error, flags a return of a non-nil, non-empty value " +
			"together with an error that is not the literal nil.",
		check: checkRejectsMalformed,
	}
}

// validateMethodRule describes the rule that a type validated at construction exposes Validate() error.
func validateMethodRule() goRule {
	return goRule{
		info: rule.Info{ID: "validate-method", Source: conventionSource, Class: rule.Design, Family: "api", Summary: "a type validated at construction exposes Validate() error"},
		doc: "Flags a constructor that returns an error built by errors.New or by fmt.Errorf without %w, " +
			"which marks it as validating, when its type has no Validate() error method and has a field " +
			"code outside the package can set (an exported field, its own or promoted from an embedded " +
			"struct): Validate is exposed so that such a value can be checked again after it changes, and a value " +
			"whose fields are all private changes only through its own methods. Returns inside " +
			"`if p == nil` for a parameter p (a missing argument, not a malformed value) or inside " +
			"`if err != nil` (a failure, not a validation) do not count.",
		check: checkValidateExposed,
	}
}

// constructorCallsValidateRule describes the rule that the constructor calls Validate() or shares its code.
func constructorCallsValidateRule() goRule {
	return goRule{
		info: rule.Info{ID: "constructor-calls-validate", Source: conventionSource, Class: rule.Design, Family: "api", Summary: "the constructor calls Validate() or shares its code"},
		doc: "Flags a constructor returning an error, for a type with a Validate method, that calls neither " +
			"Validate nor any function Validate calls.",
		check: checkConstructorValidates,
	}
}

// protoConversionErrorRule describes the rule that converting from proto to POGO returns an error.
func protoConversionErrorRule() goRule {
	return goRule{
		info: rule.Info{ID: "proto-conversion-error", Source: conventionSource, Class: rule.Design, Family: "proto", Summary: "converting from proto to POGO returns an error"},
		doc: "Flags a function or method converting a proto message, whose first result is a non-proto " +
			"struct of this package and whose last result is not error. The message converted is the first " +
			"parameter after a context.Context, or the receiver of a method without parameters, and the " +
			"function must read it (a field or method of it) and return its data: its first result mentions " +
			"the message or a variable assigned, declared or ranged over from it (or assigned a field from " +
			"it). A method that applies a message to its receiver and returns a report it counts up, such " +
			"as merge statistics, converts nothing. Nor does one wrapping the message: the composite " +
			"literals it returns hold the message itself, or hold its data only as messages (a task " +
			"carrying its persisted info, a calculator keeping a message's rules), since a POGO holds a " +
			"message's data as Go values; literals nested in literals count by their own elements. " +
			"A function that only stores or passes the " +
			"message whole converts nothing, nor does one taking the message after another argument, such " +
			"as a log tag's key or the state it summarizes. Protobuf's well-known types (packages under " +
			"google.golang.org/protobuf/types/known) are values with Go equivalents, not messages with a " +
			"POGO, and a function returning (T, bool) is a lookup, not a conversion. A proto message " +
			"declares ProtoReflect itself: a component embedding one is not a message.",
		check: checkConversionError,
	}
}

// criticalPrivateFieldsRule describes the rule that a critical type has private fields with accessors that keep it valid.
func criticalPrivateFieldsRule() goRule {
	critical := &criticalSettings{}
	return goRule{
		info: rule.Info{ID: "critical-private-fields", Source: conventionSource, Class: rule.Design, Family: "api", Summary: "a critical type has private fields with accessors that keep it valid"},
		doc: "Flags exported fields of critical types: those named in the types setting, and, when the marker " +
			"setting is set, those whose doc comment has a line reading the marker. With neither set, it checks " +
			"nothing.",
		options: critical,
		check:   func(pass *analysis.Pass) { checkCriticalFields(pass, critical) },
	}
}

func hasValidate(typeName *types.TypeName) bool {
	selection := types.NewMethodSet(types.NewPointer(typeName.Type())).Lookup(nil, validateMethod)
	if selection == nil {
		return false
	}
	signature, _ := selection.Type().(*types.Signature)
	return signature.Params().Len() == 0 && signature.Results().Len() == 1 && isErrorType(signature.Results().At(0).Type())
}

// constructor is a New... function whose first result is a struct type of
// the package being analyzed.
type constructor struct {
	fn       *ast.FuncDecl
	typeName *types.TypeName
	results  []types.Type
}

func (c constructor) returnsError() bool {
	return len(c.results) > 1 && isErrorType(c.results[len(c.results)-1])
}

func constructors(pass *analysis.Pass) []constructor {
	var found []constructor
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		returned := results(pass, fn)
		if fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, newPrefix) || len(returned) == 0 {
			continue
		}
		named := syntax.NamedOf(returned[0])
		if named != nil && named.Obj().Pkg() == pass.Pkg && structOf(named) != nil {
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

// returns calls visit for each return statement of fn, not of nested
// function literals.
func returns(fn *ast.FuncDecl, visit func(*ast.ReturnStmt)) {
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			visit(node)
		}
		return true
	})
}

func isEmptyValue(pass *analysis.Pass, expr ast.Expr) bool {
	value := ast.Unparen(expr)
	if address, ok := value.(*ast.UnaryExpr); ok && address.Op == token.AND {
		value = ast.Unparen(address.X)
	}
	literal, ok := value.(*ast.CompositeLit)
	return isNilIdent(pass, expr) || (ok && len(literal.Elts) == 0)
}

func checkRejectsMalformed(pass *analysis.Pass) {
	for _, ctor := range constructors(pass) {
		if !ctor.returnsError() {
			continue
		}
		returns(ctor.fn, func(stmt *ast.ReturnStmt) {
			if len(stmt.Results) != len(ctor.results) {
				return
			}
			last := stmt.Results[len(stmt.Results)-1]
			if !isNilIdent(pass, last) && !isEmptyValue(pass, stmt.Results[0]) {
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
	callee := calleeFunc(pass, call)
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
		if !ctor.returnsError() || hasValidate(ctor.typeName) || !hasExportedField(structOf(ctor.typeName.Type())) {
			continue
		}
		validates := false
		guarded := guardReturns(pass, ctor.fn)
		returns(ctor.fn, func(stmt *ast.ReturnStmt) {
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
		if embedded := structOf(field.Type()); field.Embedded() && embedded != nil && hasExportedField(embedded) {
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
	if !ok || !isNilIdent(pass, binary.Y) {
		return false
	}
	// Only == and != compare with nil.
	if binary.Op == token.EQL {
		return namesOneOf(pass, binary.X, params)
	}
	return isErrorType(pass.TypesInfo.TypeOf(binary.X))
}

// calls returns the functions and methods called in node.
func calls(pass *analysis.Pass, node ast.Node) []*types.Func {
	var called []*types.Func
	ast.Inspect(node, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if callee := calleeFunc(pass, call); callee != nil {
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
		if fn.Name.Name == validateMethod && syntax.NamedOf(receiverType(pass, fn)) != nil && syntax.NamedOf(receiverType(pass, fn)).Obj() == typeName {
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

// isProtoMessage reports whether t is a proto message: a named type that
// declares ProtoReflect itself, as generated code does. A struct that only
// embeds a message, such as a state machine wrapping its persisted info,
// promotes ProtoReflect but is a Go type of its own.
func isProtoMessage(t types.Type) bool {
	named := syntax.NamedOf(t)
	if named == nil {
		return false
	}
	selection := types.NewMethodSet(types.NewPointer(named)).Lookup(nil, "ProtoReflect")
	return selection != nil && len(selection.Index()) == 1
}

// isPOGO reports whether t is a struct of this package that is not a
// proto message.
func isPOGO(pass *analysis.Pass, t types.Type) bool {
	named := syntax.NamedOf(t)
	return named != nil && named.Obj().Pkg() == pass.Pkg && structOf(named) != nil && !isProtoMessage(named)
}

func checkConversionError(pass *analysis.Pass) {
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		returned := results(pass, fn)
		if len(returned) == 0 || isLookup(returned) || !isPOGO(pass, returned[0]) || !convertsProto(pass, fn) {
			continue
		}
		if !isErrorType(returned[len(returned)-1]) {
			pass.Reportf(fn.Name.Pos(), "%s converts a proto message; it must return an error too", fn.Name.Name)
		}
	}
}

// convertsProto reports whether fn reads a proto message as the value it
// converts (see convertedInput): its first parameter after a
// context.Context, or the receiver of a method without parameters. A
// function taking the message after another argument, such as a log tag's
// key, a task's ID or the data it summarizes, does something else with it.
// Reading a well-known type such as a Timestamp or Duration is not
// converting a proto to a POGO either (see isDomainMessage), nor is
// wrapping the message (see keepsMessage).
func convertsProto(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	input := convertedInput(pass, fn)
	return input != nil && isDomainMessage(input.Type()) &&
		readsValue(pass, fn.Body, input, func(*ast.SelectorExpr) bool { return true }) &&
		returnsDerived(pass, fn, input) && !keepsMessage(pass, fn, input)
}

// keepsMessage reports whether fn wraps input rather than converting it:
// the composite literals in the first results of its return statements
// hold input itself, or hold data of input only as messages (other than
// well-known types), not as Go values. A task carrying the persisted info
// it was built from, a component whose state is the message, or a
// calculator holding a message's rules keeps the proto; a POGO holds the
// message's data as Go values. Only the leaves are compared: an element
// that is itself a literal is checked through its own elements.
func keepsMessage(pass *analysis.Pass, fn *ast.FuncDecl, input types.Object) bool {
	derived := derivedObjects(pass, fn.Body, input)
	var whole, kept, converted bool
	returns(fn, func(stmt *ast.ReturnStmt) {
		if len(stmt.Results) == 0 {
			return
		}
		ast.Inspect(stmt.Results[0], func(n ast.Node) bool {
			literal, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			for _, element := range literal.Elts {
				if pair, ok := element.(*ast.KeyValueExpr); ok {
					element = pair.Value
				}
				switch holding(pass, element, input, derived) {
				case holdsInput:
					whole = true
				case holdsMessage:
					kept = true
				case holdsGoValue:
					converted = true
				}
			}
			return true
		})
	})
	return whole || kept && !converted
}

// What a literal's element holds of the value a function converts.
const (
	holdsNothing = iota
	holdsInput
	holdsMessage
	holdsGoValue
)

// holding says what element holds of input: nothing (it mentions no
// variable derived from input, or is a literal whose own elements count),
// input itself, a message derived from it, or a Go value derived from it.
func holding(pass *analysis.Pass, element ast.Expr, input types.Object, derived map[types.Object]bool) int {
	if _, nested := ast.Unparen(sameValue(element)).(*ast.CompositeLit); nested ||
		!mentions(element, func(ident *ast.Ident) bool { return derived[pass.TypesInfo.ObjectOf(ident)] }) {
		return holdsNothing
	}
	if ident, ok := ast.Unparen(element).(*ast.Ident); ok && pass.TypesInfo.ObjectOf(ident) == input {
		return holdsInput
	}
	if containsMessage(pass.TypesInfo.TypeOf(element), isDomainMessage) {
		return holdsMessage
	}
	return holdsGoValue
}

// returnsDerived reports whether the first value fn returns carries data of
// input: a return statement's first result mentions input or a variable
// derived from it, or, for a bare return, the first named result is so
// derived. A method that applies a message to its receiver and returns a
// report it counts up, such as merge statistics, converts nothing: its
// result holds none of the message's data.
func returnsDerived(pass *analysis.Pass, fn *ast.FuncDecl, input types.Object) bool {
	derived := derivedObjects(pass, fn.Body, input)
	carries := func(expr ast.Expr) bool {
		return mentions(expr, func(ident *ast.Ident) bool { return derived[pass.TypesInfo.ObjectOf(ident)] })
	}
	found := false
	returns(fn, func(stmt *ast.ReturnStmt) {
		switch {
		case len(stmt.Results) > 0:
			found = found || carries(stmt.Results[0])
		case len(fn.Type.Results.List[0].Names) > 0:
			found = found || carries(fn.Type.Results.List[0].Names[0])
		}
	})
	return found
}

// derivedObjects returns input and the variables body derives from it: those
// assigned, declared or ranged over from an expression mentioning input or
// another derived variable, and the variables whose fields or elements such
// an expression is assigned to. Incrementing a counter derives nothing.
func derivedObjects(pass *analysis.Pass, body *ast.BlockStmt, input types.Object) map[types.Object]bool {
	return deriveFrom(pass, body, map[types.Object]bool{input: true})
}

// deriveFrom returns seeds and the variables body derives from them, as
// derivedObjects does for one value.
func deriveFrom(pass *analysis.Pass, body *ast.BlockStmt, seeds map[types.Object]bool) map[types.Object]bool {
	d := derivation{pass: pass, derived: seeds}
	for d.changed = true; d.changed; {
		d.changed = false
		ast.Inspect(body, d.visit)
	}
	return d.derived
}

// derivation tracks the variables derived from a value.
type derivation struct {
	pass    *analysis.Pass
	derived map[types.Object]bool
	// changed reports whether the last pass derived another variable.
	changed bool
}

func (d *derivation) visit(n ast.Node) bool {
	switch node := n.(type) {
	case *ast.AssignStmt:
		d.flow(node.Rhs, node.Lhs...)
	case *ast.ValueSpec:
		targets := make([]ast.Expr, 0, len(node.Names))
		for _, name := range node.Names {
			targets = append(targets, name)
		}
		d.flow(node.Values, targets...)
	case *ast.RangeStmt:
		d.flow([]ast.Expr{node.X}, node.Key, node.Value)
	case *ast.TypeSwitchStmt:
		// In switch t := x.(type), each clause declares its own t.
		if assign, ok := node.Assign.(*ast.AssignStmt); ok && d.carries(assign.Rhs) {
			for _, clause := range node.Body.List {
				d.mark(d.pass.TypesInfo.Implicits[clause])
			}
		}
	}
	return true
}

// carries reports whether one of exprs mentions a derived variable.
func (d *derivation) carries(exprs []ast.Expr) bool {
	return slices.ContainsFunc(exprs, func(expr ast.Expr) bool {
		return mentions(expr, func(ident *ast.Ident) bool { return d.derived[d.pass.TypesInfo.ObjectOf(ident)] })
	})
}

// mark records object, when there is one, as derived.
func (d *derivation) mark(object types.Object) {
	if object != nil && !d.derived[object] {
		d.derived[object], d.changed = true, true
	}
}

// flow marks the variables the targets write into as derived when one of
// sources mentions a derived variable.
func (d *derivation) flow(sources []ast.Expr, targets ...ast.Expr) {
	if !d.carries(sources) {
		return
	}
	for _, target := range targets {
		d.mark(d.pass.TypesInfo.ObjectOf(rootIdent(target)))
	}
}

// rootIdent returns the variable an assignment target writes into: x for x,
// x.f, x[i] or *x, or nil for another target, such as a call's result.
func rootIdent(expr ast.Expr) *ast.Ident {
	switch node := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return node
	case *ast.SelectorExpr:
		return rootIdent(node.X)
	case *ast.IndexExpr:
		return rootIdent(node.X)
	case *ast.StarExpr:
		return rootIdent(node.X)
	}
	return nil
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
