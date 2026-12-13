package design_test

import (
	"path/filepath"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
)

type kennedyLayeringSuite struct {
	parallelsuite.Suite[*kennedyLayeringSuite]
}

func TestKennedyLayering(t *testing.T) {
	parallelsuite.Run(t, &kennedyLayeringSuite{})
}

func (s *kennedyLayeringSuite) TestAnalyzers() {
	t := s.T()
	ruletest.RunCasesIn(t, filepath.Join(analysistest.TestData(), "layering"), design.NewAnalyzers,
		ruletest.Case{Rule: "import-layer-direction", Patterns: []string{
			"api/...", "app/...", "business/core", "business/data", "foundation/base", "foundation/web", "unlayered",
		}},
		ruletest.Case{Rule: "import-same-layer", Patterns: []string{"business/sdk/...", "business/domain/..."}},
		ruletest.Case{Rule: "log-foundation", Patterns: []string{"foundation/logger", "foundation/noisy"}},
		ruletest.Case{
			Rule:     "import-same-layer",
			Settings: `{"layers":[{"name":"svc","paths":["same/**"]}]}`,
			Patterns: []string{"same/..."},
		},
		ruletest.Case{
			Rule:     "log-foundation",
			Settings: `{"layers":[{"name":"top","paths":["top/**"]},{"name":"base","paths":["base/**"]}],"foundation":"base"}`,
			Patterns: []string{"base/...", "top/..."},
		},
	)
}

func (s *kennedyLayeringSuite) TestRejectedSettings() {
	tests := []struct {
		rule, settings, want string
	}{
		{"import-layer-direction", `{"layers": null}`, "flag import_layer_direction.layers: lists no layer"},
		{"import-layer-direction", `{"layers": [{"name": "x", "paths": ["a/["]}]}`, "flag import_layer_direction.layers: glob"},
		{"import-layer-direction", `{"layers": [{"paths": ["a/**"]}]}`, "flag import_layer_direction.layers: layer"},
		{"import-same-layer", `{"shared": ["a/["]}`, "flag import_same_layer.shared: glob"},
		{"log-foundation", `{"foundation": "base"}`, "flag log_foundation.foundation: names no layer"},
	}
	for _, test := range tests {
		s.Run(test.rule+" "+test.settings, func(s *kennedyLayeringSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, design.NewAnalyzers, test.settings, test.rule)
			results := analysistest.Run(&kennedyIgnoreErrors{T: t}, filepath.Join(analysistest.TestData(), "layering"), analyzer, "unlayered")
			if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), test.want) {
				t.Errorf("results %v, want an error containing %q", results, test.want)
			}
		})
	}
}

func (s *kennedyLayeringSuite) TestBadFlags() {
	for _, ruleID := range []string{
		"import-layer-direction",
		"import-same-layer",
		"log-foundation",
	} {
		s.Run(ruleID, func(s *kennedyLayeringSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, design.NewAnalyzers, `{"layers":[{"name":"foundation","paths":["src/**"],"unknown":1}]}`, ruleID)
			results := analysistest.Run(&kennedyIgnoreErrors{T: t}, filepath.Join(analysistest.TestData(), "layering"), analyzer, "unlayered")
			s.Require().NotEmpty(results)
			s.Require().ErrorContains(results[0].Err, "flag "+rule.AnalyzerName(ruleID)+".layers: not valid JSON")
			s.Require().ErrorContains(results[0].Err, `unknown field "unknown"`)
		})
	}
}

// kennedyIgnoreErrors is a testing.T that ignores the errors analysistest reports,
// so a test can check the error of an analyzer that fails.
type kennedyIgnoreErrors struct{ *testing.T }

func (*kennedyIgnoreErrors) Errorf(string, ...any) {}
