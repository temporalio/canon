package style_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

const structureComplexityID = "func-weighted-length"

type structureSuite struct {
	parallelsuite.Suite[*structureSuite]
}

func TestStructure(t *testing.T) {
	parallelsuite.Run(t, &structureSuite{})
}

func (s *structureSuite) TestComplexity() {
	t := s.T()
	ruletest.RunCasesIn(t, filepath.Join(analysistest.TestData(), "idioms"), style.NewAnalyzers, ruletest.Case{Rule: structureComplexityID, Settings: `{"budget": 5}`, Patterns: []string{"complexity"}})
}

func (s *structureSuite) TestBadFlag() {
	t := s.T()
	analyzer := ruletest.Analyzer(t, style.NewAnalyzers, `{"budget": "large"}`, structureComplexityID)
	results := analysistest.Run(&structureIgnoreErrors{T: t}, filepath.Join(analysistest.TestData(), "idioms"), analyzer, "complexity")
	if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "flag func_weighted_length.budget") {
		t.Errorf("results %v, want an error naming the flag", results)
	}
}

// structureIgnoreErrors is a testing.T that ignores the errors analysistest reports,
// so a test can check the error of an analyzer that fails.
type structureIgnoreErrors struct{ *testing.T }

func (*structureIgnoreErrors) Errorf(string, ...any) {}

func (s *structureSuite) TestComplexityUnreadableFile() {
	t := s.T()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "x.go", "package x\n\nfunc f() { _ = 1 }\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	pass := &analysis.Pass{
		Fset:     fset,
		Files:    []*ast.File{file},
		ReadFile: func(string) ([]byte, error) { return nil, errors.New("gone") },
		Report:   func(analysis.Diagnostic) {},
	}
	_, err = ruletest.Analyzer(t, style.NewAnalyzers, "", structureComplexityID).Run(pass)
	if err == nil || !strings.Contains(err.Error(), "reading x.go: gone") {
		t.Errorf("Run() error = %v, want one about reading x.go", err)
	}
}
