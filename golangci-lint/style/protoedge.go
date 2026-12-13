package style

import (
	"go/ast"
	"go/types"
	"path"
	"path/filepath"
	"regexp"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/protosyntax"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// versionPattern matches a version directory name such as v1.
var versionPattern = regexp.MustCompile(`^v[0-9]+$`)

// convertLocationRule describes the rule that proto-to-POGO conversion functions live in <component>/v1/convert.go.
func convertLocationRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "proto-convert-location", Family: "proto", Source: protosyntax.ConventionSource, Class: rule.Style, Summary: "proto-to-POGO conversion functions live in <component>/v1/convert.go"},
		Details: "Flags a function converting between a proto message and a data type of this package, in " +
			"either direction, that is not in convert.go of a package whose last path element is v<N>, when " +
			"the message is the component's own: its package is <component>/v<N> and the data type's package, " +
			"with any trailing v<N> removed, is named <component> (such as types and api/types/v1). A " +
			"conversion to or from another component's messages has no <component>/v1 to move to. A " +
			"data type is a non-proto struct holding no sync or sync/atomic value, context.Context or " +
			"channel, directly or in a struct it holds by value: a component guarding state with a mutex is " +
			"built or reported on, not converted. The value converted is the first parameter after a " +
			"context.Context, or the receiver of a method without parameters; a function whose first " +
			"parameter is something else, such as a log tag's key or a handler's context, converts nothing. " +
			"A conversion from a proto reads the message (a field or method of it) and returns a data type " +
			"first, holding data of the message (its first result mentions the message or a variable assigned " +
			"from it); one that stores the message whole, or applies it to its receiver and returns a count, " +
			"converts nothing, nor does one wrapping it (see proto-conversion-error). A conversion to a " +
			"proto returns the " +
			"message first, builds it with a composite literal and reads a field of the data type that is " +
			"not itself a message; an RPC call returning a response, or an accessor building a message from " +
			"a message the receiver holds, converts nothing. Protobuf's well-known types (packages under " +
			"google.golang.org/protobuf/types/known) have Go equivalents, not POGOs, and are not converted " +
			"messages; a function returning (T, bool) is a lookup. A struct embedding a message is not one.",
		Check: checkConvertLocation,
	}
}

// isConversion reports whether fn converts between a proto message and a
// data type of this package, in either direction. The value converted is
// the one convertedInput returns, and the function must read it: one that
// stores a message whole, or makes an RPC with it, converts nothing. A
// function returning (T, bool) looks up whether there is a T; it converts
// nothing either. A
// conversion to a proto must also build the message with a composite
// literal, copying a field of the data type that is not itself a message
// into it; an accessor building a message from a message the receiver holds
// restructures protos rather than converting a data type.
func isConversion(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	returned := syntax.Results(pass, fn)
	if len(returned) == 0 || protosyntax.IsLookup(returned) {
		return false
	}
	if isPlainData(pass, returned[0]) {
		return protosyntax.ConvertsProto(pass, fn) && sameComponent(returned[0], protosyntax.ConvertedInput(pass, fn).Type())
	}
	input := protosyntax.ConvertedInput(pass, fn)
	return input != nil && protosyntax.IsDomainMessage(returned[0]) && isPlainData(pass, input.Type()) &&
		sameComponent(input.Type(), returned[0]) && protosyntax.Builds(pass, fn.Body, returned[0]) &&
		protosyntax.ReadsValue(pass, fn.Body, input, func(selector *ast.SelectorExpr) bool {
			return syntax.IsFieldSelection(pass, selector) && !protosyntax.ContainsProto(pass.TypesInfo.TypeOf(selector))
		})
}

// sameComponent reports whether the proto message is one of the component's
// own: its package is <component>/v<N>, for the component whose data type
// data is, the package declaring it with any /v<N> removed, as types and
// api/types/v1 are. That is the pairing the
// codebase organization decision places in <component>/v1/convert.go,
// "conversion functions to/from the core types". A conversion between a
// data type and another component's messages, such as a history type built
// from a persistence record, has no <component>/v1 to move to.
func sameComponent(data, message types.Type) bool {
	messagePath := syntax.NamedOf(message).Obj().Pkg().Path()
	if !versionPattern.MatchString(path.Base(messagePath)) {
		return false
	}
	return path.Base(path.Dir(messagePath)) == componentOf(syntax.NamedOf(data).Obj().Pkg().Path())
}

// componentOf returns the name of the component a package belongs to: its
// last path element, or the one before a trailing v<N>.
func componentOf(packagePath string) string {
	if versionPattern.MatchString(path.Base(packagePath)) {
		packagePath = path.Dir(packagePath)
	}
	return path.Base(packagePath)
}

// isPlainData reports whether t is a data type of this package, a POGO in
// the decision's sense: a struct that is not a proto message and holds no
// synchronization or lifecycle state (a sync or sync/atomic value, a
// context.Context or a channel), directly or in a struct it holds by value.
// A component guarding mutable state with a mutex is not one: building it
// from a message, or reporting its state as one, is construction or an
// accessor, not a conversion between two representations of the same data.
func isPlainData(pass *analysis.Pass, t types.Type) bool {
	return protosyntax.IsPOGO(pass, t) && !holdsSyncState(syntax.StructOf(t))
}

func holdsSyncState(structType *types.Struct) bool {
	for field := range structType.Fields() {
		t := field.Type()
		if named := syntax.NamedOf(t); named != nil && named.Obj().Pkg() != nil &&
			slices.Contains([]string{syncPackage, "sync/atomic"}, named.Obj().Pkg().Path()) {
			return true
		}
		if _, isChan := t.Underlying().(*types.Chan); isChan || syntax.IsContext(t) {
			return true
		}
		if held, ok := t.Underlying().(*types.Struct); ok && holdsSyncState(held) {
			return true
		}
	}
	return false
}

func checkConvertLocation(pass *analysis.Pass) {
	inVersion := versionPattern.MatchString(path.Base(pass.Pkg.Path()))
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		if inVersion && filepath.Base(syntax.FileName(pass, file)) == protosyntax.ConvertFile {
			continue
		}
		for _, fn := range syntax.FuncDecls([]*ast.File{file}) {
			if isConversion(pass, fn) {
				pass.Reportf(fn.Name.Pos(), "move conversion %s to <component>/v1/convert.go", fn.Name.Name)
			}
		}
	}
}
