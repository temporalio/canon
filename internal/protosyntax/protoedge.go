package protosyntax

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

const ConvertFile = "convert.go"

// containsProto reports whether t is, or is built from, a proto message.
func ContainsProto(t types.Type) bool {
	return ContainsMessage(t, IsProtoMessage)
}

// containsMessage reports whether t is, or is a slice, array, map or channel
// built from, a type that is matches.
func ContainsMessage(t types.Type, is func(types.Type) bool) bool {
	switch typed := types.Unalias(t).(type) {
	case *types.Slice:
		return ContainsMessage(typed.Elem(), is)
	case *types.Array:
		return ContainsMessage(typed.Elem(), is)
	case *types.Map:
		return ContainsMessage(typed.Key(), is) || ContainsMessage(typed.Elem(), is)
	case *types.Chan:
		return ContainsMessage(typed.Elem(), is)
	}
	return is(t)
}

// convertedInput returns the value a function would convert: its first
// parameter after a context.Context, as in FromProto(ctx, p) or
// ToProto(r), or, for a method without parameters, its receiver, as in
// r.ToProto(). A function whose first parameter is something else, such as
// a log tag's key or a handler's context, converts nothing. It returns nil
// when that value is unnamed or absent.
func ConvertedInput(pass *analysis.Pass, fn *ast.FuncDecl) types.Object {
	var params []*ast.Ident
	for _, field := range fn.Type.Params.List {
		params = append(params, field.Names...)
	}
	if len(fn.Type.Params.List) == 0 {
		if syntax.ReceiverName(fn) == "" {
			return nil
		}
		return pass.TypesInfo.Defs[fn.Recv.List[0].Names[0]]
	}
	// Unnamed parameters are never read: the loop finds none.
	for _, name := range params {
		if object := pass.TypesInfo.Defs[name]; object != nil && !syntax.IsContext(object.Type()) {
			return object
		}
	}
	return nil
}

// readsValue reports whether body selects, with a selector accept allows, a
// field or method of the variable value.
func ReadsValue(pass *analysis.Pass, body *ast.BlockStmt, value types.Object, accept func(*ast.SelectorExpr) bool) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if selector, ok := n.(*ast.SelectorExpr); ok && accept(selector) {
			owner, ok := ast.Unparen(selector.X).(*ast.Ident)
			found = ok && pass.TypesInfo.Uses[owner] == value
		}
		return !found
	})
	return found
}

// isLookup reports whether results end in a bool, as a function reporting
// whether there is a value does.
func IsLookup(returned []types.Type) bool {
	const pair = 2
	return len(returned) >= pair && types.Identical(returned[len(returned)-1], types.Typ[types.Bool])
}

// wellKnownPrefix starts the paths of the packages declaring protobuf's
// well-known types.
const wellKnownPrefix = "google.golang.org/protobuf/types/known/"

// isDomainMessage reports whether t is a proto message other than one of
// protobuf's well-known types (Timestamp, Duration, FieldMask, wrappers and
// the like). Those encode values whose Go equivalents the protobuf library
// provides (AsTime, AsDuration); they have no POGO of their own to convert
// to.
func IsDomainMessage(t types.Type) bool {
	return IsProtoMessage(t) && !strings.HasPrefix(syntax.NamedOf(t).Obj().Pkg().Path(), wellKnownPrefix)
}

// builds reports whether body has a composite literal of type t, or of the
// type t points to.
func Builds(pass *analysis.Pass, body *ast.BlockStmt, t types.Type) bool {
	target := syntax.NamedOf(t)
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if literal, ok := n.(*ast.CompositeLit); ok && syntax.NamedOf(pass.TypesInfo.TypeOf(literal)) == target {
			found = true
		}
		return !found
	})
	return found
}
