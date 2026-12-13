package syntax_test

import (
	"go/ast"
	"go/importer"
	"go/token"
	"go/types"

	"github.com/google/go-cmp/cmp"

	"github.com/temporalio/canon/internal/syntax"
)

// checked is a parsed and type-checked package.
type checked struct {
	fset  *token.FileSet
	files []*ast.File
	info  *types.Info
	pkg   *types.Package
}

// check parses and type-checks one file that imports nothing.
func check(t reporter, source string) checked {
	t.Helper()
	fset := token.NewFileSet()
	file := parse(t, fset, "p.go", source)
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := (&types.Config{Importer: importer.Default()}).Check("example.com/p", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatalf("type-checking: %v", err)
	}
	return checked{fset: fset, files: []*ast.File{file}, info: info, pkg: pkg}
}

// goroutines is a package whose function run starts goroutines in each way
// GoroutineBody distinguishes.
const goroutines = `package p

type T struct{}

func (T) m() { println("m") }

func f() { println("f") }

func g[X any]() { println("g") }

func h[X, Y any]() { println("h") }

func run(v func()) {
	go func() { println("literal") }()
	go f()
	go (f)()
	go T{}.m()
	go g[int]()
	go h[int, int]()
	go v()
	go func() func() { return f }()()
}
`

// printed returns the first literal in body, which names the function, or
// "" when body is nil.
func printed(body *ast.BlockStmt) string {
	value := ""
	if body == nil {
		return value
	}
	ast.Inspect(body, func(node ast.Node) bool {
		if literal, ok := node.(*ast.BasicLit); ok {
			value = literal.Value
		}
		return value == ""
	})
	return value
}

func (s *syntaxSuite) TestGoroutineBody() {
	t := s.T()
	pkg := check(t, goroutines)
	bodies := syntax.FunctionBodies(pkg.info, pkg.files)
	var got []string
	ast.Inspect(pkg.files[0], func(node ast.Node) bool {
		if statement, ok := node.(*ast.GoStmt); ok {
			got = append(got, printed(syntax.GoroutineBody(pkg.info, bodies, statement)))
		}
		return true
	})
	want := []string{`"literal"`, `"f"`, `"f"`, `"m"`, `"g"`, `"h"`, "", ""}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("GoroutineBody() mismatch (-want +got):\n%s", diff)
	}
	if len(bodies) != len(syntax.FuncDecls(pkg.files)) {
		t.Errorf("FunctionBodies() has %d bodies, want one per declaration", len(bodies))
	}
}
