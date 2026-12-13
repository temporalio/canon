package style

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
)

type cheneySuite struct {
	parallelsuite.Suite[*cheneySuite]
}

func TestCheneyTestedElsewhere(t *testing.T) {
	parallelsuite.Run(t, &cheneySuite{})
}

func (s *cheneySuite) TestTestedElsewhere() {
	tests := []struct {
		name  string
		files map[string]string
		want  bool
	}{
		{name: "no directory", want: false},
		{name: "internal tests", files: map[string]string{"a_test.go": "package a"}, want: true},
		{name: "external tests only", files: map[string]string{"a_test.go": "package a_test", "b.go": "package a"}, want: false},
		{name: "unparsable test", files: map[string]string{"a_test.go": "not go"}, want: false},
	}
	for _, test := range tests {
		s.Run(test.name, func(s *cheneySuite) {
			t := s.T()
			dir := filepath.Join(t.TempDir(), "missing")
			if test.files != nil {
				dir = filepath.Dir(dir)
			}
			for name, content := range test.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
					t.Fatalf("WriteFile(%s) error = %v", name, err)
				}
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, filepath.Join(dir, "a.go"), "package a", parser.PackageClauseOnly)
			if err != nil {
				t.Fatalf("ParseFile() error = %v", err)
			}
			pass := &analysis.Pass{Fset: fset, Files: []*ast.File{file}, Pkg: types.NewPackage("a", "a")}
			if got := testedElsewhere(pass); got != test.want {
				t.Errorf("testedElsewhere() = %v, want %v", got, test.want)
			}
		})
	}
}
