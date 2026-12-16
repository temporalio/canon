package style

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/apisyntax"
	"github.com/temporalio/canon/internal/syntax"
)

// variadicDetail explains what the variadic parameters rule flags.
const variadicDetail = "Flags a function or method whose last parameter is a non-variadic slice (other than []byte) when every call of it passes a slice literal for it. " +
	"Only functions whose every call the package can see are checked: those of package main, unexported functions, and unexported methods whose name no interface the package can name has. " +
	"Calls in tests count: a package whose directory has test files of the same package is checked only in its test " +
	"variant, which sees their calls. A function that is also used as a value, not called, is not flagged: its calls " +
	"cannot all be seen. " +
	"Exported functions are not flagged: their callers in other packages, which may pass a slice they already hold, are not visible."

// sliceTail reports whether a declaration's last parameter is a slice other
// than []byte and not variadic.
func sliceTail(pass *analysis.Pass, decl *ast.FuncDecl) bool {
	signature := syntax.SignatureOf(pass.TypesInfo.Defs[decl.Name])
	params := signature.Params()
	if params.Len() == 0 || signature.Variadic() {
		return false
	}
	slice, ok := params.At(params.Len() - 1).Type().Underlying().(*types.Slice)
	return ok && !types.Identical(slice.Elem(), types.Typ[types.Byte])
}

// literalTails counts the calls of the function obj in the package, how
// many of them pass a composite literal as the last argument, and how many
// times the package refers to obj at all.
func literalTails(pass *analysis.Pass, obj types.Object) (int, int, int) {
	calls, literals, refs := 0, 0, 0
	syntax.Inspect(syntax.Handwritten(pass.Files), func(node ast.Node) {
		switch node := node.(type) {
		case *ast.Ident:
			if pass.TypesInfo.Uses[node] == obj {
				refs++
			}
		case *ast.CallExpr:
			if syntax.CalleeFunc(pass, node) != obj {
				return
			}
			calls++
			if _, ok := node.Args[len(node.Args)-1].(*ast.CompositeLit); ok {
				literals++
			}
		}
	})
	return calls, literals, refs
}

// callsVisible reports whether every call of a declared function is in its
// package: package main cannot be imported, an unexported function cannot
// be named elsewhere, and an unexported method cannot be either, unless an
// interface the package can name has a method of that name, through which
// it could be called.
func callsVisible(pass *analysis.Pass, decl *ast.FuncDecl, index map[string][]*types.Interface) bool {
	if pass.Pkg.Name() == apiMainPackage {
		return true
	}
	return !decl.Name.IsExported() && (decl.Recv == nil || len(index[decl.Name.Name]) == 0)
}

func checkVariadic(pass *analysis.Pass) {
	if testedElsewhere(pass) {
		return
	}
	index := apisyntax.InterfaceMethods(pass.Pkg)
	for _, decl := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		if !callsVisible(pass, decl, index) || !sliceTail(pass, decl) {
			continue
		}
		calls, literals, refs := literalTails(pass, pass.TypesInfo.Defs[decl.Name])
		if calls > 0 && calls == literals && calls == refs {
			pass.Reportf(decl.Name.Pos(), "every call of %s passes a slice literal; make the last parameter variadic", decl.Name.Name)
		}
	}
}

// testedElsewhere reports whether this pass sees a package without its test
// files while its directory has test files in the same package: the test
// variant of the package sees every call, so only it is checked.
func testedElsewhere(pass *analysis.Pass, inactiveFiles ...string) bool {
	for _, file := range pass.Files {
		if syntax.IsTest(pass.Fset, file) {
			return false
		}
	}
	dir := filepath.Dir(pass.Fset.Position(pass.Files[0].Pos()).Filename)
	// A directory that cannot be read lists nothing, and is not tested
	// elsewhere.
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if entry.IsDir() || !visibleGoFile(entry.Name()) || !strings.HasSuffix(entry.Name(), apiTestFileSuffix) {
			continue
		}
		name := filepath.Join(dir, entry.Name())
		if slices.Contains(inactiveFiles, name) {
			continue
		}
		clause, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.PackageClauseOnly)
		if err == nil && clause.Name.Name == pass.Pkg.Name() {
			return true
		}
	}
	return false
}

// visibleGoFile applies go/build's filename filter before build constraints.
func visibleGoFile(name string) bool {
	return strings.HasSuffix(name, ".go") && !strings.HasPrefix(name, "_") && !strings.HasPrefix(name, ".")
}
