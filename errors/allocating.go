package errors

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"sync"
)

// allocatingIndex learns, from the source of packages loaded without
// syntax, which of their functions always return a new allocation: every
// return statement of the body returns an &-expression or a call of new,
// as nexus.HandlerErrorf returns &HandlerError{...}. It parses each file
// once, the first time it is asked about one of its functions, and keeps
// only the answers.
type allocatingIndex struct {
	mu struct {
		sync.Mutex
		files map[string]map[declaration]bool
	}
}

// declaration names a function by its name and the line it is declared on.
type declaration struct {
	name string
	line int
}

func newAllocatingIndex() *allocatingIndex {
	index := &allocatingIndex{}
	index.mu.files = map[string]map[declaration]bool{}
	return index
}

// allocates reports whether the source of fn, declared in a package loaded
// without syntax, shows that it always returns a new allocation. A
// function whose file cannot be read or parsed, such as one in export data
// that names no file on disk, does not.
func (a *allocatingIndex) allocates(fset *token.FileSet, fn *types.Func) bool {
	position := fset.Position(fn.Pos())
	a.mu.Lock()
	found, ok := a.mu.files[position.Filename]
	a.mu.Unlock()
	if !ok {
		// Parse without the lock, so that other files are not kept
		// waiting; two passes may both parse a file, and keep either answer.
		found = allocatingFunctions(position.Filename)
		a.mu.Lock()
		a.mu.files[position.Filename] = found
		a.mu.Unlock()
	}
	return found[declaration{name: fn.Name(), line: position.Line}]
}

// allocatingFunctions parses a file and returns its functions whose every
// return statement returns one &-expression or call of new.
func allocatingFunctions(name string) map[declaration]bool {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	found := map[declaration]bool{}
	for _, decl := range file.Decls {
		fn, _ := decl.(*ast.FuncDecl)
		if fn != nil && fn.Body != nil && returnsAllocation(fn.Body) {
			found[declaration{name: fn.Name.Name, line: fset.Position(fn.Name.Pos()).Line}] = true
		}
	}
	return found
}

// returnsAllocation reports whether the body returns at least once, and
// every return statement outside function literals returns one
// &-expression or call of new.
func returnsAllocation(body *ast.BlockStmt) bool {
	returns, allocating := 0, true
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			returns++
			allocating = allocating && len(node.Results) == 1 && syntacticAllocation(node.Results[0])
		}
		return true
	})
	return returns > 0 && allocating
}

// syntacticAllocation reports whether the expression is an &-expression or
// a call of new, by its syntax alone.
func syntacticAllocation(expr ast.Expr) bool {
	if isAddressOf(expr) {
		return true
	}
	call, _ := ast.Unparen(expr).(*ast.CallExpr)
	if call == nil {
		return false
	}
	ident, _ := ast.Unparen(call.Fun).(*ast.Ident)
	return ident != nil && ident.Name == newBuiltin
}
