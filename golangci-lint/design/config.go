package design

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/httpsyntax"
	"github.com/temporalio/lintx/internal/syntax"
)

func checkGlobalDependencies(pass *analysis.Pass, immutable []string) {
	for _, file := range httpsyntax.HttpFiles(pass) {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				switch values := spec.(type) {
				case *ast.ValueSpec:
					reportDependencies(pass, values, immutable)
				}
			}
		}
	}
}

func reportDependencies(pass *analysis.Pass, values *ast.ValueSpec, immutable []string) {
	for index, name := range values.Names {
		t := pass.TypesInfo.TypeOf(name)
		if name.Name == blankName || types.AssignableTo(t, syntax.ErrorType()) || !isDependencyType(t) ||
			initializedImmutably(pass, values, index, immutable) || initializedWithData(pass, values, index) ||
			initializedStateless(pass, values, index) {
			continue
		}
		pass.Reportf(name.Pos(), "%s is a package-level dependency; put it on the application struct and inject it",
			name.Name)
	}
}

// initializedImmutably reports whether the spec initializes its index'th
// name with a direct call to one of the immutable initializers, named
// "importpath.Func".
func initializedImmutably(pass *analysis.Pass, values *ast.ValueSpec, index int, immutable []string) bool {
	if index >= len(values.Values) {
		return false
	}
	call, ok := values.Values[index].(*ast.CallExpr)
	if !ok {
		return false
	}
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Signature().Recv() != nil {
		return false
	}
	return slices.Contains(immutable, fn.Pkg().Path()+"."+fn.Name())
}

// initializedWithData reports whether the spec initializes its index'th
// name with a composite literal built only of literals and constants, such
// as []Sorter{SortByDoc{}}: a value fixed when the program is compiled,
// which holds no resource and nothing configured at startup.
func initializedWithData(pass *analysis.Pass, values *ast.ValueSpec, index int) bool {
	if index >= len(values.Values) {
		return false
	}
	_, isLiteral := ast.Unparen(values.Values[index]).(*ast.CompositeLit)
	return isLiteral && isData(pass, values.Values[index])
}

// initializedStateless reports whether the spec initializes its index'th
// name with a value whose static type is a zero-size struct or a pointer to
// one, such as a null object var Noop Handler = &noopHandler{}: it holds no
// state, no resource and nothing configured, so there is nothing to inject.
func initializedStateless(pass *analysis.Pass, values *ast.ValueSpec, index int) bool {
	if index >= len(values.Values) {
		return false
	}
	typ := pass.TypesInfo.TypeOf(values.Values[index])
	if pointer, ok := typ.Underlying().(*types.Pointer); ok {
		typ = pointer.Elem()
	}
	_, isStruct := typ.Underlying().(*types.Struct)
	return isStruct && pass.TypesSizes.Sizeof(typ) == 0
}

// isData reports whether expr is a constant, nil, or a composite literal,
// or its address, whose elements are all data.
func isData(pass *analysis.Pass, expr ast.Expr) bool {
	expr = ast.Unparen(expr)
	if value := pass.TypesInfo.Types[expr]; value.Value != nil || value.IsNil() {
		return true
	}
	switch expr := expr.(type) {
	case *ast.CompositeLit:
		return !slices.ContainsFunc(expr.Elts, func(element ast.Expr) bool {
			if pair, ok := element.(*ast.KeyValueExpr); ok {
				element = pair.Value
			}
			return !isData(pass, element)
		})
	case *ast.UnaryExpr:
		return expr.Op == token.AND && isData(pass, expr.X)
	}
	return false
}

// protoMessage is the type a protocol buffer message's ProtoReflect method
// returns.
func protoMessage() syntax.Qualified {
	return syntax.Qualified{Package: "google.golang.org/protobuf/reflect/protoreflect", Name: "Message"}
}

// isProtoMessage reports whether t has the method ProtoReflect()
// protoreflect.Message, as a pointer to every generated protocol buffer
// message and the proto.Message interface do: a message is data, as a struct
// is, however it is held.
func isProtoMessage(t types.Type) bool {
	method, _, _ := types.LookupFieldOrMethod(t, true, nil, "ProtoReflect")
	fn, ok := method.(*types.Func)
	if !ok {
		return false
	}
	signature := fn.Signature()
	return signature.Params().Len() == 0 && signature.Results().Len() == 1 && protoMessage().Named(signature.Results().At(0).Type())
}

// isDependencyType reports whether a value of type t can be a dependency:
// a pointer, interface, channel or function, or a map or slice of
// such values. A map or slice of plain values, such as a lookup table, is
// data, as a struct is. A reflect.Type describes a type; it is metadata, not
// a dependency.
func isDependencyType(t types.Type) bool {
	if (syntax.Qualified{Package: "reflect", Name: "Type"}).Named(t) || isProtoMessage(t) {
		return false
	}
	switch t := t.Underlying().(type) {
	case *types.Pointer, *types.Interface, *types.Chan, *types.Signature:
		return true
	case *types.Map:
		return isDependencyType(t.Elem())
	case *types.Slice:
		return isDependencyType(t.Elem())
	}
	return false
}
