package risk_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/risk"
)

// testConventionAssertionCases covers the rules about assertions, mock clocks
// and loggers.
func testConventionAssertionCases() []ruletest.TaggedCase {
	return []ruletest.TaggedCase{
		{ID: "test-require-setup", Packages: []string{"project/requiresetup"}},
		{
			Name: "with a configured clock", ID: "test-mock-clock-advance", Packages: []string{"project/mockclock"},
			Settings: (`{"mockClocks": ["github.com/coder/quartz.Mock", "example.com/testkit.Clock"]}`),
		},
	}
}

// testConventionFailpointCases covers the rules about failpoints.
func testConventionFailpointCases() []ruletest.TaggedCase {
	failpoints := `{"failpoint": "example.com/failpoint"}`
	return []ruletest.TaggedCase{
		{
			Name: "with failpoints", ID: "failpoint-wait-context", Packages: []string{"project/failpointwait"},
			Settings: (failpoints),
		},
	}
}

// testConventionStructureCases covers the rules about helpers and waits.
func testConventionStructureCases() []ruletest.TaggedCase {
	return []ruletest.TaggedCase{
		{ID: "test-max-wait", Packages: []string{"project/maxwait"}},
	}
}

type testConventionsTestingSuite struct {
	parallelsuite.Suite[*testConventionsTestingSuite]
}

func TestTestConventionsTesting(t *testing.T) {
	parallelsuite.Run(t, &testConventionsTestingSuite{})
}

func (s *testConventionsTestingSuite) TestRules() {
	t := s.T()
	cases := slices.Concat(testConventionAssertionCases(), testConventionFailpointCases(), testConventionStructureCases())
	pkgs := ruletest.LoadTagged(t, filepath.Join(analysistest.TestData(), "testing"), "test_dep,integration", cases...)
	for _, c := range cases {
		if c.Name == "" {
			c.Settings = ""
		}
		s.Run(c.ID+" "+c.Name, func(s *testConventionsTestingSuite) {
			t := s.T()
			c.Run(t, risk.NewAnalyzers, pkgs)
		})
	}
}

// TestInertByDefault checks that the rules about packages only a
// configuration can name check nothing without one, and that the rules
// scoped to packages check nothing outside them.
func (s *testConventionsTestingSuite) TestInertByDefault() {
	t := s.T()
	tests := []ruletest.TaggedCase{
		{ID: "failpoint-wait-context", Packages: []string{"project/failpointwait"}},
		{ID: "test-max-wait", Packages: []string{"project/maxwait"}, Settings: `{"packages": ["project/docgo/**"]}`},
	}
	pkgs := ruletest.LoadTagged(t, filepath.Join(analysistest.TestData(), "testing"), "test_dep,integration", tests...)
	for _, test := range tests {
		s.Run(test.ID, func(s *testConventionsTestingSuite) {
			test.CheckInert(s.T(), risk.NewAnalyzers, pkgs)
		})
	}
}

// testConventionsFailing is an analysistest.Testing that ignores the errors analysistest
// reports, so a test can check the error of an analyzer that fails.
type testConventionsFailing struct{ *testing.T }

func (*testConventionsFailing) Errorf(string, ...any) {}

func (s *testConventionsTestingSuite) TestBadSettingsAreRejected() {
	tests := []struct {
		id   string
		raw  string
		flag string
	}{
		{id: "test-require-setup", raw: `{"setup": "("}`, flag: "test_require_setup.setup"},
		{id: "test-max-wait", raw: `{"max": "soon"}`, flag: "test_max_wait.max"},
	}
	for _, test := range tests {
		s.Run(test.id+" "+test.raw, func(s *testConventionsTestingSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, risk.NewAnalyzers, test.raw, test.id)
			results := analysistest.Run(&testConventionsFailing{T: t}, filepath.Join(analysistest.TestData(), "testing"), analyzer, "project/duplicates")
			if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), test.flag) {
				t.Errorf("settings %s for %s: results %v, want an error naming %s", test.raw, test.id, results, test.flag)
			}
		})
	}
}
