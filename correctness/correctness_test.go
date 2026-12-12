package correctness_test

import (
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/correctness"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
)

// rules are the package's rules, in the order of its analyzers.
var rules = []string{
	"defer-in-loop", "atomic-functions", "empty-select", "spin-loop",
	"strconv-error", "unchecked-close", "error-string-concat",
	"float-equality",
	"proto-equality", "proto-copy", "proto-getter", "testify-proto-equal",
	"log-key-value", "log-key-style",
}

type correctnessSuite struct {
	parallelsuite.Suite[*correctnessSuite]
}

func TestCorrectness(t *testing.T) {
	parallelsuite.Run(t, &correctnessSuite{})
}

// TestRules runs every rule over the testdata package named after it, and
// the log key style rule over one package per configured style. The
// testdata is loaded once for all of them.
func (s *correctnessSuite) TestRules() {
	t := s.T()
	cases := make([]ruletest.Case, 0, len(rules)+3)
	for _, entry := range rules {
		cases = append(cases, ruletest.Case{Rule: entry, Patterns: []string{entry}})
	}
	for _, style := range []string{"snake", "camel", "kebab"} {
		cases = append(cases, ruletest.Case{Rule: "log-key-style", Settings: `{"style": "` + style + `"}`, Patterns: []string{"log-key-style-" + style}})
	}
	ruletest.RunCasesOnce(t, correctness.NewAnalyzers, cases...)
}

func (s *correctnessSuite) TestAnalyzers() {
	t := s.T()
	if err := analysis.Validate(correctness.Analyzers); err != nil {
		t.Errorf("analysis.Validate: %v", err)
	}
	if got, want := len(correctness.Analyzers), len(rules); got != want {
		t.Fatalf("%d analyzers, want %d", got, want)
	}
	for index, analyzer := range correctness.Analyzers {
		if got, want := analyzer.Name, rule.AnalyzerName(rules[index]); got != want {
			t.Errorf("analyzer %d name = %q, want %q", index, got, want)
		}
		summary, _, ok := strings.Cut(analyzer.Doc, ".\n\n")
		if !ok || summary == "" || !strings.HasSuffix(analyzer.Doc, "\nSource: general Go correctness and hygiene.") {
			t.Errorf("analyzer %s doc %q lacks a summary or the source", analyzer.Name, analyzer.Doc)
		}
	}
}

// ignoreErrors is a testing.T that ignores the errors analysistest reports,
// so a test can check the error of an analyzer that fails.
type ignoreErrors struct{ *testing.T }

func (*ignoreErrors) Errorf(string, ...any) {}

func (s *correctnessSuite) TestBadStyle() {
	for name, style := range map[string]string{"unknown style": "pascal", "empty style": ""} {
		s.Run(name, func(s *correctnessSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, correctness.NewAnalyzers, `{"style": "`+style+`"}`, "log-key-style")
			results := analysistest.Run(&ignoreErrors{T: t}, analysistest.TestData(), analyzer, "log-key-style-snake")
			if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "flag log_key_style.style: ") {
				t.Errorf("results %v, want an error naming the flag", results)
			}
		})
	}
}
