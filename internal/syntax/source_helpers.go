package syntax

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

// Statements calls visit for every statement in a block, with the file it
// is in.
func Statements(pass *analysis.Pass, visit func(file *ast.File, statement ast.Stmt)) {
	for _, file := range Handwritten(pass.Files) {
		ast.Inspect(file, func(node ast.Node) bool {
			if block, ok := node.(*ast.BlockStmt); ok {
				for _, statement := range block.List {
					visit(file, statement)
				}
			}
			return true
		})
	}
}

// ExprObject returns the variable or field an identifier or selector
// expression names, or nil.
func ExprObject(pass *analysis.Pass, expr ast.Expr) types.Object {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return pass.TypesInfo.Uses[expr]
	case *ast.SelectorExpr:
		return pass.TypesInfo.Uses[expr.Sel]
	}
	return nil
}

// UsedIn returns the objects the identifiers under node refer to.
func UsedIn(pass *analysis.Pass, node ast.Node) map[types.Object]bool {
	used := map[types.Object]bool{}
	ast.Inspect(node, func(child ast.Node) bool {
		if ident, ok := child.(*ast.Ident); ok {
			used[pass.TypesInfo.Uses[ident]] = true
		}
		return true
	})
	return used
}

// ReferencedIn reports whether node refers to obj.
func ReferencedIn(pass *analysis.Pass, node ast.Node, obj types.Object) bool {
	return obj != nil && UsedIn(pass, node)[obj]
}

const pathSeparator = "/"

// panicName is the name of the builtin panic, and of the log level whose
// calls panic.
const panicName = "panic"

// none is the empty string, returned when there is no answer.
const none = ""

// Inspect calls visit for every node in the files.
func Inspect(files []*ast.File, visit func(node ast.Node)) {
	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			visit(node)
			return true
		})
	}
}

// CallsPanic reports whether a call is a call of the builtin panic.
func CallsPanic(pass *analysis.Pass, call *ast.CallExpr) bool {
	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)
	_, builtin := pass.TypesInfo.Uses[ident].(*types.Builtin)
	return ok && builtin && ident.Name == panicName
}

// Deref removes one level of pointer.
func Deref(typ types.Type) types.Type {
	if pointer, ok := typ.(*types.Pointer); ok {
		return pointer.Elem()
	}
	return typ
}

// ErrorInterface returns the error interface.
func ErrorInterface() *types.Interface {
	var iface *types.Interface
	switch underlying := ErrorType().Underlying().(type) {
	case *types.Interface:
		iface = underlying
	}
	return iface
}

// SignatureOf returns the signature of a function object.
func SignatureOf(obj types.Object) *types.Signature {
	var signature *types.Signature
	switch typ := obj.Type().(type) {
	case *types.Signature:
		signature = typ
	}
	return signature
}

// ImplementsBuiltinError reports whether typ implements error.
func ImplementsBuiltinError(typ types.Type) bool {
	return typ != nil && types.Implements(typ, ErrorInterface())
}

// IsAPI reports whether a declaration is an exported function, or an
// exported method of an exported type.
func IsAPI(decl *ast.FuncDecl) bool {
	if !decl.Name.IsExported() {
		return false
	}
	if decl.Recv == nil {
		return true
	}
	receiver := decl.Recv.List[0].Type
	if star, ok := receiver.(*ast.StarExpr); ok {
		receiver = star.X
	}
	switch generic := receiver.(type) {
	case *ast.IndexExpr:
		receiver = generic.X
	case *ast.IndexListExpr:
		receiver = generic.X
	}
	ident, ok := receiver.(*ast.Ident)
	return ok && ident.IsExported()
}

// SplitWords splits an identifier into lower-cased words at case changes,
// digits and underscores: "parseHTTPRequest2" gives parse, http, request.
func SplitWords(name string) []string {
	var words []string
	runes := []rune(name)
	start := -1
	for index, char := range runes {
		if !unicode.IsLetter(char) {
			if start >= 0 {
				words = append(words, strings.ToLower(string(runes[start:index])))
			}
			start = -1
			continue
		}
		if start >= 0 && unicode.IsUpper(char) && WordBreak(runes, index) {
			words = append(words, strings.ToLower(string(runes[start:index])))
			start = index
		}
		if start < 0 {
			start = index
		}
	}
	if start >= 0 {
		words = append(words, strings.ToLower(string(runes[start:])))
	}
	return words
}

// WordBreak reports whether an upper-case letter at index starts a new word:
// it follows a lower-case letter, or it is followed by one and follows an
// upper-case letter.
func WordBreak(runes []rune, index int) bool {
	if unicode.IsLower(runes[index-1]) {
		return true
	}
	return index+1 < len(runes) && unicode.IsLower(runes[index+1])
}

// Line returns the line of a position.
func Line(pass *analysis.Pass, pos token.Pos) int {
	return pass.Fset.Position(pos).Line
}

// Walk calls visit for every node under node, with the node's ancestors,
// nearest last.
func Walk(node ast.Node, visit func(child ast.Node, parents []ast.Node)) {
	var stack []ast.Node
	ast.Inspect(node, func(child ast.Node) bool {
		if child == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		visit(child, stack)
		stack = append(stack, child)
		return true
	})
}

// CommentAbove returns the comment group that ends on the line above a node
// and starts in the same column, or nil.
func CommentAbove(pass *analysis.Pass, file *ast.File, node ast.Node) *ast.CommentGroup {
	position := pass.Fset.Position(node.Pos())
	for _, group := range file.Comments {
		start := pass.Fset.Position(group.Pos())
		if Line(pass, group.End()) == position.Line-1 && start.Column == position.Column {
			return group
		}
	}
	return nil
}

// DeclaredInModule reports whether a type is declared in the analyzed
// package or, when the module is known, in the analyzed module. Every named
// non-interface type has a package; only predeclared interfaces do not.
func DeclaredInModule(pass *analysis.Pass, name *types.TypeName) bool {
	return InModule(pass, name.Pkg().Path())
}

// InModule reports whether the package path is the analyzed package or,
// when the module is known, a package of the analyzed module.
func InModule(pass *analysis.Pass, path string) bool {
	if path == pass.Pkg.Path() {
		return true
	}
	module := ModulePath(pass)
	return module != none && (path == module || strings.HasPrefix(path, module+pathSeparator))
}
