package conventions_test

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"

	"github.com/temporalio/lintx/conventions"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
)

// analyzerFor returns a fresh analyzer for ruleID with its flags set from
// settings, a JSON object of the rule's settings, or "" for the defaults.
func analyzerFor(t *testing.T, settings, ruleID string) *analysis.Analyzer {
	t.Helper()
	return ruletest.Analyzer(t, conventions.NewAnalyzers, settings, ruleID)
}

type conventionsSuite struct {
	parallelsuite.Suite[*conventionsSuite]
}

func TestConventionsExternal(t *testing.T) {
	parallelsuite.Run(t, &conventionsSuite{})
}

func (s *conventionsSuite) TestAnalyzers() {
	t := s.T()
	cases := analyzerCases(t)
	covered := map[string]bool{}
	patterns := make([]string, 0, len(cases))
	for _, test := range cases {
		covered[rule.AnalyzerName(test.Rule)] = true
		patterns = append(patterns, test.Packages...)
	}
	loaded := loadTestdata(t, patterns...)
	for _, analyzer := range conventions.Analyzers {
		if !covered[analyzer.Name] {
			t.Errorf("analyzer %s has no test", analyzer.Name)
		}
	}
	for _, test := range cases {
		s.Run(strings.Join(append([]string{test.Rule}, test.Packages...), " "), func(s *conventionsSuite) {
			t := s.T()
			pkgs := selectPackages(loaded, test.Packages...)
			if len(pkgs) == 0 {
				t.Fatalf("no testdata packages %v", test.Packages)
			}
			expect(t, analyzerFor(t, string(test.Settings[test.Rule]), test.Rule), pkgs)
		})
	}
}

// analyzerCase is one entry of testdata/analyzers.json: a rule, the testdata
// packages that exercise it, and the rule settings to use instead of the
// defaults.
type analyzerCase struct {
	Rule     string                     `json:"rule"`
	Packages []string                   `json:"packages"`
	Settings map[string]json.RawMessage `json:"settings"`
}

func analyzerCases(t *testing.T) []analyzerCase {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "analyzers.json"))
	if err != nil {
		t.Fatalf("reading the analyzer cases: %v", err)
	}
	var cases []analyzerCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("decoding the analyzer cases: %v", err)
	}
	return cases
}

func (s *conventionsSuite) TestSettingsErrors() {
	t := s.T()
	tests := []struct {
		rule string
		raw  string
		want string
	}{
		{rule: "todo-format", raw: `{"pattern": "["}`, want: "flag todo_format.pattern: error parsing regexp: missing closing ]"},
		{rule: "field-accessors-only", raw: `{"types": [{"bogus": 1}]}`, want: "flag field_accessors_only.types: "},
		{rule: "field-accessors-only", raw: `{"types": "not a list"}`, want: "flag field_accessors_only.types: "},
	}
	loaded := loadTestdata(t, "project/plainpkg")
	for _, test := range tests {
		s.Run(test.rule+" "+test.raw, func(s *conventionsSuite) {
			t := s.T()
			analyzer := analyzerFor(t, test.raw, test.rule)
			graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, selectPackages(loaded, "project/plainpkg"), &checker.Options{Sequential: true})
			if err != nil {
				t.Fatalf("analyzing: %v", err)
			}
			for _, action := range graph.Roots {
				if action.Err == nil || !strings.Contains(action.Err.Error(), test.want) {
					t.Errorf("%s: error = %v, want one containing %q", action, action.Err, test.want)
				}
			}
		})
	}
}

func (s *conventionsSuite) TestSettingsApply() {
	t := s.T()
	loaded := loadTestdata(t, "project/plainpkg")
	analyzer := analyzerFor(t, `{"pattern": "https://example.com/[0-9]+"}`, "todo-format")
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, selectPackages(loaded, "project/plainpkg"), &checker.Options{Sequential: true})
	if err != nil {
		t.Fatalf("analyzing: %v", err)
	}
	for _, action := range graph.Roots {
		if action.Err != nil {
			t.Errorf("%s: error = %v, want nil", action, action.Err)
		}
	}
}

func (s *conventionsSuite) TestAnalyzerDocs() {
	t := s.T()
	rules := make([]rule.Info, 0, len(conventions.Analyzers))
	for _, analyzer := range conventions.Analyzers {
		summary, _, _ := strings.Cut(analyzer.Doc, "\n\n")
		rules = append(rules, rule.Info{
			ID:      strings.ReplaceAll(analyzer.Name, "_", "-"),
			Source:  "Temporal convention",
			Summary: summary,
		})
		if !strings.Contains(strings.TrimPrefix(analyzer.Doc, summary+"\n\n"), "\nSource: ") {
			t.Errorf("analyzer %s has no detailed doc", analyzer.Name)
		}
	}
	if got, want := len(rules), 44; got != want {
		t.Errorf("%d analyzers, want %d", got, want)
	}
	ruletest.CheckAnalyzers(t, rules, conventions.Analyzers, "Temporal convention")
}

// TestInertByDefault checks that the rules about packages, types and paths
// that only a configuration can name check nothing without one.
func (s *conventionsSuite) TestInertByDefault() {
	t := s.T()
	tests := []struct {
		rule     string
		packages []string
	}{
		{rule: "import-boundary", packages: []string{"project/api/thing", "project/customapi/inner"}},
		{rule: "goroutine-pool-arguments", packages: []string{"project/poolargs"}},
		{rule: "critical-private-fields", packages: []string{"project/critical"}},
		{rule: "field-accessors-only", packages: []string{"project/booking"}},
	}
	var patterns []string
	for _, test := range tests {
		patterns = append(patterns, test.packages...)
	}
	loaded := loadTestdata(t, patterns...)
	for _, test := range tests {
		s.Run(test.rule, func(s *conventionsSuite) {
			t := s.T()
			analyzer := analyzerFor(t, "", test.rule)
			if got := diagnostics(t, analyzer, selectPackages(loaded, test.packages...)); len(got) != 0 {
				t.Errorf("%s with default settings reported %q, want nothing", test.rule, got)
			}
		})
	}
}

func (s *conventionsSuite) TestPoolRuleFlags() {
	t := s.T()
	want := map[string][]string{
		"goroutine_lifecycle_ctx":       {"package", "submit", "type"},
		"goroutine_owner_has_lifecycle": {"package", "submit", "type"},
		"goroutine_pool_arguments":      {"constructor", "package"},
	}
	for _, analyzer := range conventions.Analyzers {
		names, ok := want[analyzer.Name]
		if !ok {
			continue
		}
		var got []string
		analyzer.Flags.VisitAll(func(f *flag.Flag) { got = append(got, f.Name) })
		if !slices.Equal(names, got) {
			t.Errorf("%s flags = %v, want %v", analyzer.Name, got, names)
		}
	}
}
