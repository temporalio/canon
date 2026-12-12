package api

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

const blank = "_"

// binaryOperands is the number of parameters of a binary operation.
const binaryOperands = 2

// distinctParamsDetail explains what the distinct adjacent parameters rule
// flags.
const distinctParamsDetail = "Flags exported functions, exported methods of exported types, and exported methods of exported interfaces, with two adjacent parameters of identical type. " +
	"A concrete method is not flagged when its signature is dictated by an interface: a non-generic interface " +
	"declared at package level in the package, or exported by a package it imports directly, that has a method of the " +
	"same name and that the receiver type or a pointer to it implements. The interface's own declaration is checked " +
	"instead. " +
	"Interchangeable parameters, which callers may swap without changing what the function does, are not flagged: the " +
	"operands of an equality (a name with the word equal or equals: its first run of adjacent parameters of identical " +
	"type), " +
	"the two operands of a commutative binary operation, as Cheney's Max is (a name starting with the word Min, Max, " +
	"And, Or, Xor, Union, Intersect, Intersection, Add, Sum, Mul or Multiply, two parameters and one result of " +
	"identical type), and the two indexes of a swap (a name starting with Swap, two parameters of identical type, no " +
	"results). " +
	"Order-sensitive operations such as Less, Compare, Merge, Diff and Match are flagged: swapping their arguments is a silent bug."

// writeMethod is the name of io.Writer's method.
const writeMethod = "Write"

// isZeroConstant reports whether a constant is the zero value of its kind:
// false, "" or 0. A nil value is no constant.
func isZeroConstant(value constant.Value) bool {
	switch {
	case value == nil:
		return false
	case value.Kind() == constant.Bool:
		return !constant.BoolVal(value)
	case value.Kind() == constant.String:
		return constant.StringVal(value) == none
	}
	return constant.Sign(value) == 0
}

// parameter is one declared parameter.
type parameter struct {
	pos token.Pos
	typ types.Type
}

func flatten(pass *analysis.Pass, fields *ast.FieldList) []parameter {
	var params []parameter
	for _, field := range fields.List {
		typ := pass.TypesInfo.TypeOf(field.Type)
		if len(field.Names) == 0 {
			params = append(params, parameter{pos: field.Pos(), typ: typ})
		}
		for _, name := range field.Names {
			params = append(params, parameter{pos: name.Pos(), typ: typ})
		}
	}
	return params
}

// interfaceMethods indexes the package-level, non-generic interfaces a
// package can name, its own and its imports' exported ones, by the names of
// their methods.
func interfaceMethods(pkg *types.Package) map[string][]*types.Interface {
	index := map[string][]*types.Interface{}
	add := func(scope *types.Scope, exportedOnly bool) {
		for _, name := range scope.Names() {
			typeName, ok := scope.Lookup(name).(*types.TypeName)
			if !ok || exportedOnly && !typeName.Exported() {
				continue
			}
			named, ok := typeName.Type().(*types.Named)
			if !ok || named.TypeParams().Len() > 0 {
				continue
			}
			iface, ok := named.Underlying().(*types.Interface)
			if !ok {
				continue
			}
			for method := range iface.Methods() {
				index[method.Name()] = append(index[method.Name()], iface)
			}
		}
	}
	add(pkg.Scope(), false)
	for _, imported := range pkg.Imports() {
		add(imported.Scope(), true)
	}
	return index
}

// dictated reports whether a method's signature is dictated by an interface
// in the index that its receiver type, or a pointer to it, implements.
func dictated(pass *analysis.Pass, decl *ast.FuncDecl, index map[string][]*types.Interface) bool {
	receiver := syntax.Deref(syntax.SignatureOf(pass.TypesInfo.Defs[decl.Name]).Recv().Type())
	return slices.ContainsFunc(index[decl.Name.Name], func(iface *types.Interface) bool {
		return types.Implements(types.NewPointer(receiver), iface)
	})
}

// commutativeWords start the names of binary operations whose operands
// commute: min and max, the logical and, or and xor, the set union and
// intersection, and addition and multiplication.
func commutativeWords() []string {
	return []string{"min", "max", "and", "or", "xor", "union", "intersect", "intersection", "add", "sum", "mul", "multiply"}
}

// interchangeable reports whether the first run of adjacent parameters of
// identical type of a function are interchangeable: callers may swap them
// without changing what the function does. They are the operands of an
// equality (a function whose name has the word equal or equals, such as
// Equal, IsEqualItems or NotProtoEqual), the two operands of a commutative
// binary operation (a function whose name starts with one of the
// commutativeWords, such as Max or OrPredicates, with two parameters and
// one result, all of identical type), and the two indexes of
// a swap (a function whose name starts with the word swap, with two
// parameters of identical type and no results).
func interchangeable(name string, signature *types.Signature) bool {
	words := syntax.SplitWords(name)
	if slices.Contains(words, "equal") || slices.Contains(words, "equals") {
		return true
	}
	params, results := signature.Params(), signature.Results()
	if params.Len() != binaryOperands || !types.Identical(params.At(0).Type(), params.At(1).Type()) {
		return false
	}
	switch {
	case slices.Contains(commutativeWords(), words[0]):
		return results.Len() == 1 && types.Identical(results.At(0).Type(), params.At(0).Type())
	case words[0] == "swap":
		return results.Len() == 0
	}
	return false
}

// reportAdjacent reports the adjacent parameters of identical type in a
// parameter list, except the first run of them when they are
// interchangeable.
func reportAdjacent(pass *analysis.Pass, name string, signature *types.Signature, fields *ast.FieldList) {
	skip := interchangeable(name, signature)
	inRun := false
	params := flatten(pass, fields)
	for index := 1; index < len(params); index++ {
		if !types.Identical(params[index].typ, params[index-1].typ) {
			skip = skip && !inRun
			continue
		}
		inRun = true
		if !skip {
			pass.Reportf(params[index].pos, "adjacent parameters of %s have the same type %s; callers can swap them", name, params[index].typ)
		}
	}
}

func checkDistinctParams(pass *analysis.Pass) {
	files := syntax.Handwritten(pass.Files)
	index := interfaceMethods(pass.Pkg)
	for _, decl := range syntax.FuncDecls(files) {
		if !syntax.IsAPI(decl) || decl.Recv != nil && dictated(pass, decl, index) {
			continue
		}
		reportAdjacent(pass, decl.Name.Name, syntax.SignatureOf(pass.TypesInfo.Defs[decl.Name]), decl.Type.Params)
	}
	for _, iface := range exportedInterfaces(files) {
		for _, field := range iface.Methods.List {
			function, ok := field.Type.(*ast.FuncType)
			if ok && field.Names[0].IsExported() {
				reportAdjacent(pass, field.Names[0].Name, syntax.SignatureOf(pass.TypesInfo.Defs[field.Names[0]]), function.Params)
			}
		}
	}
}

// exportedInterfaces returns the interface types of the files' exported
// package-level type declarations.
func exportedInterfaces(files []*ast.File) []*ast.InterfaceType {
	var ifaces []*ast.InterfaceType
	for _, file := range files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok || !typeSpec.Name.IsExported() {
					continue
				}
				if iface, ok := typeSpec.Type.(*ast.InterfaceType); ok {
					ifaces = append(ifaces, iface)
				}
			}
		}
	}
	return ifaces
}
