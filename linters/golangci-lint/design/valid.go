package design

import (
	"go/ast"
	"go/types"
	"reflect"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/canon/internal/httpsyntax"
	"github.com/temporalio/canon/internal/syntax"
)

const validName = "Valid"

func checkValidMethod(pass *analysis.Pass) {
	files := httpsyntax.HttpFiles(pass)
	decoded := jsonTargets(pass, files, decodeJSON)
	encoded := jsonTargets(pass, files, encodeJSON)
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			if spec, ok := n.(*ast.TypeSpec); ok {
				checkValidType(pass, spec, decoded, encoded)
			}
			return true
		})
	}
}

type jsonOperation int

const (
	decodeJSON jsonOperation = iota
	encodeJSON
)

// jsonTargets returns named types passed to JSON decoders or encoders,
// including concrete arguments for type parameters used by local generic
// helpers. Imported generic decoders are inferred from *http.Request arguments.
func jsonTargets(pass *analysis.Pass, files []*ast.File, operation jsonOperation) map[types.Object]bool {
	type parameterUse struct {
		param       *types.TypeParam
		addressable bool
	}
	type genericCall struct {
		params *types.TypeParamList
		args   *types.TypeList
	}
	targets := map[types.Object]bool{}
	used := map[parameterUse]bool{}
	recordNamed := func(t types.Type, _ bool) {
		if named, ok := t.(*types.Named); ok {
			targets[named.Obj()] = true
		}
	}
	record := func(t types.Type, addressable bool) {
		walkJSONType(t, operation, addressable, func(t types.Type, addressable bool) {
			recordNamed(t, addressable)
			if param, ok := t.(*types.TypeParam); ok {
				used[parameterUse{param, addressable}] = true
			}
		})
	}
	var genericCalls []genericCall
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			callee, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
			if !ok {
				return true
			}
			if i, ok := operation.targetArgument(callee); ok {
				record(argType(pass, call, i), false)
			}
			instance := pass.TypesInfo.Instances[funcName(call.Fun)]
			if instance.TypeArgs.Len() == 0 {
				return true
			}
			if callee.Pkg() == pass.Pkg {
				genericCalls = append(genericCalls, genericCall{callee.Origin().Signature().TypeParams(), instance.TypeArgs})
			} else if operation == decodeJSON && takesRequest(pass, call) {
				for t := range instance.TypeArgs.Types() {
					walkJSONType(t, operation, true, recordNamed)
				}
			}
			return true
		})
	}
	for previous := -1; previous != len(used); {
		previous = len(used)
		for _, call := range genericCalls {
			for i := range min(call.args.Len(), call.params.Len()) {
				for _, addressable := range []bool{false, true} {
					if used[parameterUse{call.params.At(i), addressable}] {
						record(call.args.At(i), addressable)
					}
				}
			}
		}
	}
	return targets
}

func (operation jsonOperation) targetArgument(callee *types.Func) (int, bool) {
	if callee.Pkg() == nil || callee.Pkg().Path() != httpsyntax.JsonPath {
		return 0, false
	}
	if operation == decodeJSON {
		switch callee.Name() {
		case "Unmarshal":
			return 1, true
		case "Decode":
			return 0, true
		}
	} else {
		switch callee.Name() {
		case "Marshal", "MarshalIndent", "Encode":
			return 0, true
		}
	}
	return 0, false
}

func walkJSONType(t types.Type, operation jsonOperation, addressable bool, visit func(types.Type, bool)) {
	var seen, seenAddressable typeutil.Map
	var walk func(types.Type, bool)
	walk = func(t types.Type, addressable bool) {
		if t == nil {
			return
		}
		t = types.Unalias(t)
		visited := &seen
		if addressable {
			visited = &seenAddressable
		}
		if visited.At(t) != nil {
			return
		}
		visited.Set(t, true)
		visit(t, addressable)
		underlying := t.Underlying()
		if _, pointer := underlying.(*types.Pointer); !pointer && operation.hasCustomCodec(t, addressable) {
			return
		}
		switch shape := underlying.(type) {
		case *types.Pointer:
			walk(shape.Elem(), true)
		case *types.Slice:
			walk(shape.Elem(), true)
		case *types.Array:
			walk(shape.Elem(), addressable)
		case *types.Map:
			walk(shape.Elem(), operation == decodeJSON)
		case *types.Struct:
			for _, field := range selectedJSONFields(t, addressable) {
				walk(field.typ, field.addressable)
			}
		}
	}
	walk(t, addressable)
}

func (operation jsonOperation) hasCustomCodec(t types.Type, addressable bool) bool {
	names := []string{"MarshalJSON", "MarshalText"}
	if operation == decodeJSON {
		names = []string{"UnmarshalJSON", "UnmarshalText"}
	}
	return slices.ContainsFunc(names, func(name string) bool {
		obj, _, _ := types.LookupFieldOrMethod(t, addressable, nil, name)
		method, ok := obj.(*types.Func)
		if !ok {
			return false
		}
		sig := method.Signature()
		errType := types.Universe.Lookup("error").Type()
		bytesType := types.NewSlice(types.Typ[types.Byte])
		if operation == decodeJSON {
			return sig.Params().Len() == 1 && types.Identical(sig.Params().At(0).Type(), bytesType) &&
				sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), errType)
		}
		return sig.Params().Len() == 0 && sig.Results().Len() == 2 &&
			types.Identical(sig.Results().At(0).Type(), bytesType) && types.Identical(sig.Results().At(1).Type(), errType)
	})
}

type jsonField struct {
	typ         types.Type
	addressable bool
	depth       int
	tagged      bool
	ambiguous   bool
}

// selectedJSONFields resolves names breadth-first. At the shallowest depth,
// explicit JSON names take precedence and ties at the same priority are ignored.
func selectedJSONFields(t types.Type, addressable bool) map[string]jsonField {
	type fieldScope struct {
		addressable bool
		repeated    bool
	}
	selected := map[string]jsonField{}
	seen := map[types.Type]bool{}
	current := map[types.Type]fieldScope{t: {addressable: addressable}}
	for depth := 0; len(current) > 0; depth++ {
		next := map[types.Type]fieldScope{}
		for typ, scope := range current {
			if seen[typ] {
				continue
			}
			seen[typ] = true
			structure := typ.Underlying().(*types.Struct)
			for i := range structure.NumFields() {
				field := structure.Field(i)
				fieldType := types.Unalias(field.Type())
				pointer, indirect := fieldType.(*types.Pointer)
				if indirect {
					fieldType = types.Unalias(pointer.Elem())
				}
				_, isStruct := fieldType.Underlying().(*types.Struct)
				if !field.Exported() && !(field.Embedded() && isStruct) {
					continue
				}
				tag := reflect.StructTag(structure.Tag(i)).Get("json")
				if tag == "-" {
					continue
				}
				name, _, _ := strings.Cut(tag, ",")
				tagged := validJSONFieldName(name)
				if !tagged && field.Embedded() && isStruct {
					existing, repeated := next[fieldType]
					next[fieldType] = fieldScope{scope.addressable || indirect || existing.addressable, repeated}
					continue
				}
				if !tagged {
					name = field.Name()
				}
				existing, exists := selected[name]
				switch {
				case !exists || existing.depth == depth && tagged && !existing.tagged:
					selected[name] = jsonField{field.Type(), scope.addressable, depth, tagged, scope.repeated}
				case existing.depth == depth && tagged == existing.tagged:
					existing.ambiguous = true
					selected[name] = existing
				}
			}
		}
		current = next
	}
	for name, field := range selected {
		if field.ambiguous {
			delete(selected, name)
		}
	}
	return selected
}

func validJSONFieldName(name string) bool {
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("!#$%&()*+-./:;<=>?@[]^_{|}~ ", r) {
			return false
		}
	}
	return name != ""
}

// argType returns the type of the call's argument at index i, reading it
// from the tuple when a single multi-valued call supplies all the
// arguments, as in json.Unmarshal(pair()). It returns nil when there is no
// such argument.
func argType(pass *analysis.Pass, call *ast.CallExpr, i int) types.Type {
	if len(call.Args) == 1 {
		if tuple, ok := pass.TypesInfo.TypeOf(call.Args[0]).(*types.Tuple); ok {
			if i < tuple.Len() {
				return tuple.At(i).Type()
			}
			return nil
		}
	}
	if i < len(call.Args) {
		return pass.TypesInfo.TypeOf(call.Args[i])
	}
	return nil
}

// takesRequest reports whether an argument of the call is an *http.Request.
func takesRequest(pass *analysis.Pass, call *ast.CallExpr) bool {
	for _, arg := range call.Args {
		if httpsyntax.RequestType().Pointer(pass.TypesInfo.TypeOf(arg)) {
			return true
		}
	}
	return false
}

// funcName returns the identifier naming the called function, through
// explicit instantiation and package or receiver selection.
func funcName(fun ast.Expr) *ast.Ident {
	switch fun := ast.Unparen(fun).(type) {
	case *ast.IndexExpr:
		return funcName(fun.X)
	case *ast.IndexListExpr:
		return funcName(fun.X)
	case *ast.SelectorExpr:
		return fun.Sel
	case *ast.Ident:
		return fun
	}
	return nil
}

// hasJSONTag reports whether the struct has a field with a json tag.
func hasJSONTag(structType *types.Struct) bool {
	for i := range structType.NumFields() {
		if _, ok := reflect.StructTag(structType.Tag(i)).Lookup("json"); ok {
			return true
		}
	}
	return false
}

func checkValidType(pass *analysis.Pass, spec *ast.TypeSpec, decoded, encoded map[types.Object]bool) {
	typeName := pass.TypesInfo.Defs[spec.Name]
	obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(typeName.Type()), true, pass.Pkg, validName)
	if method, ok := obj.(*types.Func); ok {
		if !isValidSignature(method.Signature()) && !requiredElsewhere(pass, typeName.Type()) {
			pass.Reportf(spec.Name.Pos(), "%s.Valid should be Valid(ctx context.Context) map[string]string", spec.Name.Name)
		}
		return
	}
	structType, isStruct := typeName.Type().Underlying().(*types.Struct)
	if isStruct && strings.HasSuffix(spec.Name.Name, httpsyntax.RequestSuffix) && (decoded[typeName] || hasJSONTag(structType) && !encoded[typeName]) {
		pass.Reportf(spec.Name.Pos(), "%s should validate itself with Valid(ctx context.Context) map[string]string",
			spec.Name.Name)
	}
}

// requiredElsewhere reports whether the type, or a pointer to it,
// implements an interface declared in another package that has a method
// named Valid, such as the Claims interface of a JWT library whose Valid
// returns an error. The type's Valid then keeps the signature that package
// requires, which its author cannot change. Generic types and interfaces
// are not compared: implementing needs an instantiation.
func requiredElsewhere(pass *analysis.Pass, t types.Type) bool {
	if generic(t) {
		return false
	}
	pointer := types.NewPointer(t)
	seen := map[*types.Package]bool{}
	var visit func(pkg *types.Package) bool
	visit = func(pkg *types.Package) bool {
		if seen[pkg] {
			return false
		}
		seen[pkg] = true
		scope := pkg.Scope()
		for _, name := range scope.Names() {
			obj, ok := scope.Lookup(name).(*types.TypeName)
			if !ok || obj.IsAlias() || !obj.Exported() || generic(obj.Type()) {
				continue
			}
			iface, ok := obj.Type().Underlying().(*types.Interface)
			if !ok || iface.Empty() || !hasMethod(iface, validName) {
				continue
			}
			if types.Implements(t, iface) || types.Implements(pointer, iface) {
				return true
			}
		}
		return slices.ContainsFunc(pkg.Imports(), visit)
	}
	return slices.ContainsFunc(pass.Pkg.Imports(), visit)
}

// generic reports whether t is a named type with type parameters.
func generic(t types.Type) bool {
	named, ok := t.(*types.Named)
	return ok && named.TypeParams().Len() > 0
}

// hasMethod reports whether the interface has a method with the name.
func hasMethod(iface *types.Interface, name string) bool {
	for method := range iface.Methods() {
		if method.Name() == name {
			return true
		}
	}
	return false
}

func isValidSignature(signature *types.Signature) bool {
	if signature.Params().Len() != 1 || signature.Results().Len() != 1 {
		return false
	}
	problems := types.NewMap(types.Typ[types.String], types.Typ[types.String])
	return syntax.ContextType().Named(signature.Params().At(0).Type()) &&
		types.Identical(signature.Results().At(0).Type(), problems)
}
