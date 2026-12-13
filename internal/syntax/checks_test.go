package syntax_test

import (
	"go/ast"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/syntax"
	"golang.org/x/tools/go/analysis"
)

func (s *syntaxSuite) TestReporting() {
	t := s.T()
	var checked []string
	run := syntax.Reporting(func(pass string) { checked = append(checked, pass) })
	result, err := run("first")
	if result != nil || err != nil {
		t.Errorf("Reporting(check)(first) = %v, %v; want nil, nil", result, err)
	}
	if len(checked) != 1 || checked[0] != "first" {
		t.Errorf("the check saw %q, want [first]", checked)
	}
}

func (s *syntaxSuite) TestAnalyzerDoc() {
	t := s.T()
	got := syntax.AnalyzerDoc(rule.Info{Summary: "no init functions", Class: rule.Design, Source: "Peter Bourgon"}, "Flags every init.")
	if want := "no init functions\n\nFlags every init.\n\nClass: design.\nSource: Peter Bourgon."; got != want {
		t.Errorf("AnalyzerDoc() = %q, want %q", got, want)
	}
}

func (s *syntaxSuite) TestCite() {
	t := s.T()
	catalog := []rule.Info{
		{ID: "no-init", Class: rule.Design, Source: "Peter Bourgon"},
		{ID: "flags-in-main", Class: rule.Risk, Source: "Google Go Style Guide"},
	}
	tests := []struct {
		id, doc, want string
	}{
		{id: "flags-in-main", doc: "only main parses flags", want: "only main parses flags\n\nClass: risk.\nSource: Google Go Style Guide."},
		{id: "no-init", doc: "no init", want: "no init\n\nClass: design.\nSource: Peter Bourgon."},
		{id: "unrelated", doc: "not in the catalog", want: "not in the catalog"},
	}
	for _, test := range tests {
		if got := syntax.Cite(test.doc, catalog, test.id); got != test.want {
			t.Errorf("Cite(%q) = %q, want %q", test.id, got, test.want)
		}
	}
}

func (s *syntaxSuite) TestWithFiles() {
	t := s.T()
	ran := 0
	analyzers := syntax.WithFiles([]*analysis.Analyzer{{
		Name: "counting",
		Run:  func(*analysis.Pass) (any, error) { ran++; return "result", nil },
	}})
	if result, err := analyzers[0].Run(&analysis.Pass{}); result != nil || err != nil || ran != 0 {
		t.Errorf("Run(no files) = %v, %v and ran %d times, want nil, nil and no run", result, err, ran)
	}
	if result, err := analyzers[0].Run(&analysis.Pass{Files: []*ast.File{{}}}); result != "result" || err != nil || ran != 1 {
		t.Errorf("Run(a file) = %v, %v and ran %d times, want the analyzer's result", result, err, ran)
	}
}

func (s *syntaxSuite) TestModulePath() {
	t := s.T()
	if got := syntax.ModulePath(&analysis.Pass{}); got != "" {
		t.Errorf("ModulePath(no module) = %q, want empty", got)
	}
	if got := syntax.ModulePath(&analysis.Pass{Module: &analysis.Module{Path: "example.com/m"}}); got != "example.com/m" {
		t.Errorf("ModulePath() = %q, want example.com/m", got)
	}
}
