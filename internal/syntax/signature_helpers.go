package syntax

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const contextPath = "context"

// RunSettings configures the name of the run function.
type RunSettings struct {
	Function string `json:"function"`
}

// called reports whether the call calls the package-level function q names.
// ContextType returns context.Context.
func ContextType() Qualified { return Qualified{Package: contextPath, Name: "Context"} }

func Called(q Qualified, pass *analysis.Pass, call *ast.CallExpr) bool {
	return q.PackageLevel(typeutil.Callee(pass.TypesInfo, call))
}

// FindFunc returns the package-level function with the given name.
func FindFunc(pass *analysis.Pass, name string) (*ast.FuncDecl, bool) {
	for _, file := range Handwritten(pass.Files) {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == name {
				return fn, true
			}
		}
	}
	return nil, false
}

// FieldTypes expands a field list into one type per parameter or result.
func FieldTypes(pass *analysis.Pass, list *ast.FieldList) []types.Type {
	if list == nil {
		return nil
	}
	var expanded []types.Type
	for _, field := range list.List {
		count := max(len(field.Names), 1)
		for range count {
			expanded = append(expanded, pass.TypesInfo.TypeOf(field.Type))
		}
	}
	return expanded
}

func ErrorType() types.Type {
	return types.Universe.Lookup("error").Type()
}
