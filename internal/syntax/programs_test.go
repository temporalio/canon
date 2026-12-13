package syntax_test

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/google/go-cmp/cmp"

	"github.com/temporalio/canon/internal/syntax"
)

// withLibraries imports the libraries it holds, and everything else with
// the importer it wraps.
type withLibraries struct {
	types.Importer
	libraries map[string]*types.Package
}

// Import returns the package at path.
func (w withLibraries) Import(path string) (*types.Package, error) {
	if pkg, ok := w.libraries[path]; ok {
		return pkg, nil
	}
	return w.Importer.Import(path)
}

// fakeOS stands in for package os, with a field named Args beside the
// variable.
const fakeOS = `package os

type Process struct{ Args []string }

var Args []string
`

func (s *syntaxSuite) TestCommandLine() {
	t := s.T()
	fset := token.NewFileSet()
	osPackage, err := (&types.Config{}).Check("os", fset, []*ast.File{parse(t, fset, "os.go", fakeOS)}, nil)
	if err != nil {
		t.Fatalf("type-checking os: %v", err)
	}
	file := parse(t, fset, "p.go", `package p

import "os"

var Args []string

func uses(process os.Process, local []string) {
	_ = os.Args
	_ = (os.Args)
	_ = os.Args[0]
	_ = (os.Args)[1:]
	_ = os.Args[:]
	_ = Args
	_ = Args[0]
	_ = Args[1:]
	_ = local
	_ = process.Args
	_ = process.Args[0]
	_ = process.Args[1:]
}
`)
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
	imports := withLibraries{libraries: map[string]*types.Package{"os": osPackage}}
	if _, err := (&types.Config{Importer: imports}).Check("example.com/p", fset, []*ast.File{file}, info); err != nil {
		t.Fatalf("type-checking: %v", err)
	}
	want := []bool{true, true, true, true, true, false, false, false, false, false, false, false}
	var got []bool
	ast.Inspect(file, func(node ast.Node) bool {
		if assign, ok := node.(*ast.AssignStmt); ok {
			got = append(got, syntax.CommandLine(info, assign.Rhs[0]))
		}
		return true
	})
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("CommandLine() (-got +want):\n%s", diff)
	}
}

func (s *syntaxSuite) TestStandardLibrary() {
	t := s.T()
	tests := []struct {
		path string
		want bool
	}{
		{path: "fmt", want: true},
		{path: "net/http", want: true},
		{path: "a/b.c/d", want: true},
		{path: "example.com", want: false},
		{path: "example.com/app", want: false},
		{path: "go.temporal.io/server/cmd", want: false},
	}
	for _, test := range tests {
		if got := syntax.StandardLibrary(test.path); got != test.want {
			t.Errorf("StandardLibrary(%q) = %v, want %v", test.path, got, test.want)
		}
	}
}
