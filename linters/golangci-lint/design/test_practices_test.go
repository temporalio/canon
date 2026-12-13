package design_test

import (
	"path/filepath"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
)

// testConventionFailpointCases covers the rules about failpoints.
func testConventionFailpointCases() []ruletest.TaggedCase {
	failpoints := `{"failpoint": "example.com/failpoint"}`
	return []ruletest.TaggedCase{
		{
			Name: "with failpoints", ID: "failpoints-over-interfaces", Packages: []string{"project/seams", "project/faultinjection"},
			Settings: (failpoints),
		},
		{
			Name:     "failpoint package exempt",
			ID:       "failpoints-over-interfaces",
			Settings: (`{"failpoint": "project/failpointpkg"}`),
			Packages: []string{"project/failpointpkg"},
		},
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
	cases := testConventionFailpointCases()
	pkgs := ruletest.LoadTagged(t, filepath.Join(analysistest.TestData(), "testing"), "test_dep,integration", cases...)
	for _, c := range cases {
		if c.Name == "" {
			c.Settings = ""
		}
		s.Run(c.ID+" "+c.Name, func(s *testConventionsTestingSuite) {
			t := s.T()
			c.Run(t, design.NewAnalyzers, pkgs)
		})
	}
}

// TestInertByDefault checks that the rules about packages only a
// configuration can name check nothing without one, and that the rules
// scoped to packages check nothing outside them.
func (s *testConventionsTestingSuite) TestInertByDefault() {
	t := s.T()
	tests := []ruletest.TaggedCase{
		{ID: "failpoints-over-interfaces", Packages: []string{"project/seams"}},
	}
	pkgs := ruletest.LoadTagged(t, filepath.Join(analysistest.TestData(), "testing"), "test_dep,integration", tests...)
	for _, test := range tests {
		s.Run(test.ID, func(s *testConventionsTestingSuite) {
			test.CheckInert(s.T(), design.NewAnalyzers, pkgs)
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
		{id: "failpoints-over-interfaces", raw: `{"pattern": "("}`, flag: "failpoints_over_interfaces.pattern"},
	}
	for _, test := range tests {
		s.Run(test.id+" "+test.raw, func(s *testConventionsTestingSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, design.NewAnalyzers, test.raw, test.id)
			results := analysistest.Run(&testConventionsFailing{T: t}, filepath.Join(analysistest.TestData(), "testing"), analyzer, "project/duplicates")
			if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), test.flag) {
				t.Errorf("settings %s for %s: results %v, want an error naming %s", test.raw, test.id, results, test.flag)
			}
		})
	}
}
