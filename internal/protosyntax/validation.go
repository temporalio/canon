package protosyntax

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

// isProtoMessage reports whether t is a proto message: a named type that
// declares ProtoReflect itself, as generated code does. A struct that only
// embeds a message, such as a state machine wrapping its persisted info,
// promotes ProtoReflect but is a Go type of its own.
func IsProtoMessage(t types.Type) bool {
	named := syntax.NamedOf(t)
	if named == nil {
		return false
	}
	selection := types.NewMethodSet(types.NewPointer(named)).Lookup(nil, "ProtoReflect")
	return selection != nil && len(selection.Index()) == 1
}

// isPOGO reports whether t is a struct of this package that is not a
// proto message.
func IsPOGO(pass *analysis.Pass, t types.Type) bool {
	named := syntax.NamedOf(t)
	return named != nil && named.Obj().Pkg() == pass.Pkg && syntax.StructOf(named) != nil && !IsProtoMessage(named)
}

// convertsProto reports whether fn reads a proto message as the value it
// converts (see convertedInput): its first parameter after a
// context.Context, or the receiver of a method without parameters. A
// function taking the message after another argument, such as a log tag's
// key, a task's ID or the data it summarizes, does something else with it.
// Reading a well-known type such as a Timestamp or Duration is not
// converting a proto to a POGO either (see isDomainMessage), nor is
// wrapping the message (see keepsMessage).
func ConvertsProto(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	input := ConvertedInput(pass, fn)
	return input != nil && IsDomainMessage(input.Type()) &&
		ReadsValue(pass, fn.Body, input, func(*ast.SelectorExpr) bool { return true }) &&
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
	syntax.Returns(fn, func(stmt *ast.ReturnStmt) {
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
	if _, nested := ast.Unparen(SameValue(element)).(*ast.CompositeLit); nested ||
		!syntax.Mentions(element, func(ident *ast.Ident) bool { return derived[pass.TypesInfo.ObjectOf(ident)] }) {
		return holdsNothing
	}
	if ident, ok := ast.Unparen(element).(*ast.Ident); ok && pass.TypesInfo.ObjectOf(ident) == input {
		return holdsInput
	}
	if ContainsMessage(pass.TypesInfo.TypeOf(element), IsDomainMessage) {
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
		return syntax.Mentions(expr, func(ident *ast.Ident) bool { return derived[pass.TypesInfo.ObjectOf(ident)] })
	}
	found := false
	syntax.Returns(fn, func(stmt *ast.ReturnStmt) {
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
	return syntax.DeriveFrom(pass, body, map[types.Object]bool{input: true})
}
