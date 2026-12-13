package testsyntax

import (
	"go/ast"
	"go/build/constraint"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/syntax"
)

// The suffixes and tags that mark test code.
const testFileSuffix = "_test.go"

const testBuildTag = "test_dep"

// dot separates a package path from the names qualified by it.
const dot = "."

// SourceFile is one hand-written file of the package under analysis.
type SourceFile struct {
	File *ast.File
	Name string
	// testFile is true for a _test.go file.
	TestFile bool
	// tagged is true for a file that builds only with the test_dep tag.
	tagged bool
}

// testCode reports whether the file is a test or a test-only helper.
func (s SourceFile) TestCode() bool {
	return s.TestFile || s.tagged
}

// FunctionsIn returns the function and method declarations that have bodies
// in the files.
func FunctionsIn(sources []SourceFile) []*ast.FuncDecl {
	var functions []*ast.FuncDecl
	for _, source := range sources {
		for _, decl := range source.File.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
				functions = append(functions, fn)
			}
		}
	}
	return functions
}

// SourceFiles returns the package's files that are not generated.
func SourceFiles(pass *analysis.Pass) []SourceFile {
	sources := make([]SourceFile, 0, len(pass.Files))
	for _, file := range pass.Files {
		if ast.IsGenerated(file) {
			continue
		}
		name := pass.Fset.File(file.Pos()).Name()
		sources = append(sources, SourceFile{
			File:     file,
			Name:     name,
			TestFile: strings.HasSuffix(name, testFileSuffix),
			tagged:   RequiresTag(file, testBuildTag),
		})
	}
	return sources
}

// RequiresTag reports whether the file's //go:build constraint is false
// without tag, both when every other tag is set and when none is.
func RequiresTag(file *ast.File, tag string) bool {
	for _, group := range file.Comments {
		for _, comment := range group.List {
			expr, err := constraint.Parse(comment.Text)
			if err != nil {
				continue
			}
			withOthers := expr.Eval(func(other string) bool { return other != tag })
			withoutOthers := expr.Eval(func(string) bool { return false })
			return !withOthers && !withoutOthers
		}
	}
	return false
}

// ImportPath returns an import spec's path without quotes.
func ImportPath(spec *ast.ImportSpec) string {
	return strings.Trim(spec.Path.Value, "\"`")
}

// HasPathPrefix reports whether path is one of the prefixes or inside one.
func HasPathPrefix(path string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

// CalleeOf returns the function or method a call invokes, or nil for calls
// of builtins, conversions and function values.
func CalleeOf(info *types.Info, call *ast.CallExpr) *types.Func {
	fn, _ := typeutil.Callee(info, call).(*types.Func)
	return fn
}

// PackageOf returns the path of the package declaring obj, or "" for
// universe objects.
func PackageOf(obj types.Object) string {
	if obj == nil || obj.Pkg() == nil {
		return ""
	}
	return obj.Pkg().Path()
}

// Qualified names an object as "path.Name", where path is the import path
// of the package declaring it. Methods are named the same way, without
// their receiver type.
func Qualified(obj types.Object) string {
	if PackageOf(obj) == "" {
		return ""
	}
	return PackageOf(obj) + dot + obj.Name()
}

// TypeIs reports whether t is, points to, or aliases the named type written
// as "path.Name".
func TypeIs(t types.Type, name string) bool {
	named := syntax.NamedOf(t)
	return named != nil && Qualified(named.Obj()) == name
}

// ForEachUse calls report for every identifier under root that refers to
// one of the named objects.
func ForEachUse(pass *analysis.Pass, root ast.Node, names []string, report func(ident *ast.Ident, name string)) {
	wanted := map[string]bool{}
	for _, name := range names {
		wanted[name] = true
	}
	ast.Inspect(root, func(node ast.Node) bool {
		ident, ok := node.(*ast.Ident)
		if !ok {
			return true
		}
		if name := Qualified(pass.TypesInfo.Uses[ident]); wanted[name] {
			report(ident, name)
		}
		return true
	})
}

// ForEachCall calls visit for every call expression under root.
func ForEachCall(root ast.Node, visit func(call *ast.CallExpr)) {
	ast.Inspect(root, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			visit(call)
		}
		return true
	})
}

// EveryPackage is the default package scope of the rules that take one: all
// of them.
func EveryPackage() []rule.Glob {
	return []rule.Glob{"**"}
}

// InScope reports whether the package's path, relative to its module,
// matches one of the globs.
func InScope(pass *analysis.Pass, packages []rule.Glob) bool {
	module := ""
	if pass.Module != nil {
		module = pass.Module.Path
	}
	return rule.MatchAny(packages, rule.ImportPath(pass.Pkg.Path()).Within(module))
}
