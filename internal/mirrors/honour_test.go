package mirrors

import (
	"go/ast"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/rule"
)

// calls returns an analyzer that reports each call of flagged.
func calls() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "calls",
		Doc:  "reports calls of flagged",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				ast.Inspect(file, func(node ast.Node) bool {
					if call, ok := node.(*ast.CallExpr); ok {
						if ident, ok := call.Fun.(*ast.Ident); ok && ident.Name == "flagged" {
							pass.Reportf(call.Pos(), "call of flagged")
						}
					}
					return true
				})
			}
			return nil, nil
		},
	}
}

type mirrorsSuite struct {
	parallelsuite.Suite[*mirrorsSuite]
}

func TestMirrors(t *testing.T) {
	parallelsuite.Run(t, &mirrorsSuite{})
}

func (s *mirrorsSuite) TestHonour() {
	t := s.T()
	entry := rule.Info{ID: "calls"}.Mirroring(rule.Check(rule.Revive, "defer"), rule.Check("gocritic", "deferInLoop"))
	analysistest.Run(t, analysistest.TestData(), honour(calls(), entry), "honour")
}

func (s *mirrorsSuite) TestHonourWithoutMirrors() {
	t := s.T()
	analysistest.Run(t, analysistest.TestData(), honour(calls(), rule.Info{ID: "calls"}), "unmirrored")
}

func (s *mirrorsSuite) TestHonourAll() {
	t := s.T()
	rules := []rule.Info{
		rule.Info{ID: "calls"}.Mirroring(rule.Check(rule.Revive, "defer"), rule.Check("gocritic", "deferInLoop")),
		{ID: "other"},
	}
	analysistest.Run(t, analysistest.TestData(), HonourAll([]*analysis.Analyzer{calls()}, rules)[0], "honour")
	defer func() {
		if recover() == nil {
			t.Errorf("HonourAll() with a mirroring rule that has no analyzer did not panic")
		}
	}()
	HonourAll(nil, rules)
}

func (s *mirrorsSuite) TestClassPrefix() {
	t := s.T()
	results := analysistest.Run(t, analysistest.TestData(), honour(calls(), rule.Info{ID: "calls", Class: "bug"}), "unmirrored")
	s.Require().NotEmpty(results)
	for _, result := range results {
		for _, diagnostic := range result.Diagnostics {
			s.Equal("[canon/bug] call of flagged", diagnostic.Message)
		}
	}
}
