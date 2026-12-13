package design

import (
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

func blackBoxTests() *analysis.Analyzer {
	return syntax.NewAnalyzer(syntax.RuleInfo(catalog(), blackBoxTestsID), `Flags the package clause of a _test.go file in the package under test (not
an external _test package) that declares no methods and refers to no
unexported identifier, field or method of the package declared outside its
test files: such a file tests only the exported API and belongs in the
external test package. Not flagged either is a file that other test files
of the package under test tie to it: one that a file which must stay
refers to (moving it would hide its declarations from that file), or one
that refers to an unexported identifier, field or method declared in such
a file (which an external package cannot see), applied until nothing
changes. Files tied only to each other are flagged together, as they can
move together. A package made only of test files has no package under
test, so its files are not flagged.`, func(pass *analysis.Pass) (any, error) {
		if !hasNonTestFiles(pass) {
			return nil, nil
		}
		var internal []*ast.File
		for _, file := range syntax.Tests(pass.Fset, pass.Files) {
			if !strings.HasSuffix(file.Name.Name, testTail) {
				internal = append(internal, file)
			}
		}
		staying := stayingTests(pass, internal)
		for _, file := range internal {
			if !staying[file] {
				pass.Reportf(file.Name.Pos(), "test file uses only the exported API; use package %s_test", file.Name.Name)
			}
		}
		return nil, nil
	})
}

// stayingTests returns the test files, of those in the package under test,
// that must stay in it: those that need its internals, and those tied to
// one that stays, because the staying file refers to something they
// declare or they refer to something unexported it declares.
func stayingTests(pass *analysis.Pass, files []*ast.File) map[*ast.File]bool {
	refers, needs := testReferences(pass, files)
	staying := map[*ast.File]bool{}
	for _, file := range files {
		staying[file] = whiteBox(pass, file)
	}
	for changed := true; changed; {
		changed = false
		for _, file := range files {
			if staying[file] {
				continue
			}
			for _, other := range files {
				if staying[other] && (refers[other][file] || needs[file][other]) {
					staying[file], changed = true, true
					break
				}
			}
		}
	}
	return staying
}

// testReferences returns, for test files a and b, whether a refers to
// something b declares (refers[a][b]), and whether that includes something
// unexported (needs[a][b]).
func testReferences(pass *analysis.Pass, files []*ast.File) (refers, needs map[*ast.File]map[*ast.File]bool) {
	byFile := map[*token.File]*ast.File{}
	for _, file := range files {
		byFile[pass.Fset.File(file.Pos())] = file
	}
	refers, needs = map[*ast.File]map[*ast.File]bool{}, map[*ast.File]map[*ast.File]bool{}
	for _, file := range files {
		refers[file], needs[file] = map[*ast.File]bool{}, map[*ast.File]bool{}
		ast.Inspect(file, func(node ast.Node) bool {
			ident, ok := node.(*ast.Ident)
			if !ok {
				return true
			}
			object := pass.TypesInfo.Uses[ident]
			if object == nil {
				return true
			}
			declaring, ok := byFile[pass.Fset.File(object.Pos())]
			if ok && declaring != file {
				refers[file][declaring] = true
				needs[file][declaring] = needs[file][declaring] || !object.Exported()
			}
			return true
		})
	}
	return refers, needs
}

// hasNonTestFiles reports whether the package has a file that is not a
// _test.go file, generated or not: a package under test.
func hasNonTestFiles(pass *analysis.Pass) bool {
	for _, file := range pass.Files {
		if !strings.HasSuffix(fileName(pass, file), testSuffix) {
			return true
		}
	}
	return false
}

// whiteBox reports whether a test file needs to be in the package under
// test.
func whiteBox(pass *analysis.Pass, file *ast.File) bool {
	for _, declaration := range file.Decls {
		if function, ok := declaration.(*ast.FuncDecl); ok && function.Recv != nil {
			return true
		}
	}
	internal := false
	ast.Inspect(file, func(node ast.Node) bool {
		ident, ok := node.(*ast.Ident)
		if !ok {
			return true
		}
		object := pass.TypesInfo.Uses[ident]
		internal = internal || object != nil && object.Pkg() == pass.Pkg && !object.Exported() &&
			!strings.HasSuffix(pass.Fset.Position(object.Pos()).Filename, testSuffix)
		return true
	})
	return internal
}
