package ruletest

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/setting"
)

// funcsRule is the rule ID of the analyzer build makes.
const funcsRule = "test-funcs"

// funcsSettings are the settings of funcsRule's analyzer.
type funcsSettings struct {
	Limit   int               `json:"limit"`
	Names   []string          `json:"names"`
	Pattern string            `json:"pattern"`
	Pairs   map[string]string `json:"pairs"`
}

// build builds one analyzer for funcsRule, with flags.
func build() []*analysis.Analyzer {
	analyzer := reporting(funcsRule, "func %s")
	setting.Plain(analyzer, funcsSettings{Limit: 1})
	return []*analysis.Analyzer{analyzer}
}

type ruletestSuite struct {
	parallelsuite.Suite[*ruletestSuite]
}

func TestRuletest(t *testing.T) {
	parallelsuite.Run(t, &ruletestSuite{})
}

func (s *ruletestSuite) TestRunCases() {
	t := s.T()
	RunCases(t, build,
		Case{Rule: funcsRule, Patterns: []string{"sample"}},
		Case{Rule: funcsRule, Settings: `{}`, Patterns: []string{"sample"}},
	)
}

func (s *ruletestSuite) TestRunCasesOnce() {
	t := s.T()
	RunCasesOnce(t, build,
		Case{Rule: funcsRule, Patterns: []string{"sample"}},
		Case{Rule: funcsRule, Settings: `{"limit": 3}`, Patterns: []string{"sample"}},
	)
}

func (s *ruletestSuite) TestFlags() {
	t := s.T()
	analyzer := build()[0]
	got, err := flagValues(analyzer, `{"limit": 3, "names": ["a", "b"], "pattern": "x,y", "pairs": {"a": "b"}}`)
	if err != nil {
		t.Fatalf("flagValues() error = %v", err)
	}
	want := map[string]string{"limit": "3", "names": "a,b", "pattern": "x,y", "pairs": `{"a": "b"}`}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("flagValues() mismatch (-want +got):\n%s", diff)
	}
	if _, err := flagValues(analyzer, `{"unknown": 1}`); err == nil {
		t.Errorf("flagValues() of an unknown flag: no error")
	}
	if _, err := flagValues(analyzer, `[]`); err == nil {
		t.Errorf("flagValues() of a list: no error")
	}
}

func (s *ruletestSuite) TestAnalyzerFailures() {
	t := s.T()
	missing := record(func(r Reporter) { Analyzer(r, build, "", "test-absent") })
	if !missing.fatal || len(contains(missing.errors, "no analyzer for test-absent")) > 0 {
		t.Errorf("finding an absent rule: fatal %v, errors %q", missing.fatal, missing.errors)
	}
	broken := record(func(r Reporter) { Analyzer(r, build, `{"unknown": 1}`, funcsRule) })
	if !broken.fatal || len(contains(broken.errors, `has no flag "unknown"`)) > 0 {
		t.Errorf("building with bad settings: fatal %v, errors %q", broken.fatal, broken.errors)
	}
}

// rules returns two rules with analyzers that match them.
func rules() ([]rule.Info, []*analysis.Analyzer) {
	infos := []rule.Info{
		{ID: "test-a", Source: "Test Author, a book", Summary: "first", Class: rule.Bug, Family: "test"},
		{ID: "test-b", Source: "Test Author, a talk", Summary: "second", Class: rule.Bug, Family: "test"},
	}
	run := func(*analysis.Pass) (any, error) { return nil, nil }
	analyzers := []*analysis.Analyzer{
		{Name: "test_a", Doc: "first\n\nmore\n\nClass: bug.\nSource: Test Author, a book.", Run: run},
		{Name: "test_b", Doc: "second\n\nmore\n\nClass: bug.\nSource: Test Author, a talk.", Run: run},
	}
	return infos, analyzers
}

func (s *ruletestSuite) TestCheckMetadata() {
	t := s.T()
	infos, analyzers := rules()
	CheckMetadata(t, "bug", infos, analyzers)
	wrong := record(func(r Reporter) { CheckMetadata(r, "risk", infos, analyzers) })
	if missing := contains(wrong.errors, `rule test-a class = "bug", want "risk"`); len(missing) > 0 {
		t.Errorf("errors %q lack %q", wrong.errors, missing)
	}
	infos[0].Family = ""
	CheckMetadata(t, "bug", infos, analyzers)
	infos[0].Family = "other"
	badFamily := record(func(r Reporter) { CheckMetadata(r, "bug", infos, analyzers) })
	if missing := contains(badFamily.errors, `rule test-a does not start with its family "other"`); len(missing) > 0 {
		t.Errorf("errors %q lack %q", badFamily.errors, missing)
	}
	infos[0].Family = "test"
	analyzers[1] = &analysis.Analyzer{Name: "test_c", Doc: "unrelated", Run: analyzers[0].Run}
	mismatched := record(func(r Reporter) { CheckMetadata(r, "bug", infos, analyzers) })
	if missing := contains(mismatched.errors,
		`analyzer 1 name = "test_c", want "test_b"`,
		`analyzer test_c doc "unrelated" does not start with the summary`,
		`analyzer test_c doc lacks its class and source`,
	); len(missing) > 0 {
		t.Errorf("errors %q lack %q", mismatched.errors, missing)
	}
	short := record(func(r Reporter) { CheckMetadata(r, "bug", infos, analyzers[:1]) })
	if !short.fatal {
		t.Errorf("more rules than analyzers: errors %q, want a fatal failure", short.errors)
	}
	invalid := record(func(r Reporter) {
		CheckMetadata(r, "bug", infos[:1], []*analysis.Analyzer{{Name: "test-a", Doc: "first\nSource: Test Author, a book."}})
	})
	if len(invalid.errors) == 0 {
		t.Errorf("an invalid analyzer: no errors")
	}
}
