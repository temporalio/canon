package style_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

// testConventionAssertionCases covers the rules about assertions, mock clocks
// and loggers.
func testConventionAssertionCases() []ruletest.TaggedCase {
	optOut := "explain which error log the test expects before using example.com/testkit.DontFailOnError"
	return []ruletest.TaggedCase{
		{ID: "testify-assertions-only", Packages: []string{"project/assertionlib", "project/tagged/assertionlib"}, Extra: []string{
			"project/tagged/assertionlib/helper_util.go:5: assert with testify/require or testify/assert, not gotest.tools/v3/assert",
		}},
		{
			Name: "with a configured logger", ID: "test-logger", Packages: []string{"project/testlogger"},
			Settings: (`{"use": "example.com/testkit.NewTestLogger"}`),
		},
		{Name: "with a configured option", ID: "error-log-opt-out-comment", Packages: []string{"project/optout"}, Settings: (`{"optOuts": ["example.com/testkit.DontFailOnError"]}`), Extra: []string{
			"project/optout/optout_test.go:10: " + optOut,
			"project/optout/optout_test.go:23: " + optOut,
			"project/optout/optout_test.go:26: " + optOut,
			"project/optout/optout_test.go:29: " + optOut,
		}},
	}
}

// testConventionFailpointCases covers the rules about failpoints.
func testConventionFailpointCases() []ruletest.TaggedCase {
	return []ruletest.TaggedCase{
		{
			Name: "with failpoints", ID: "failpoint-key-enum", Packages: []string{"project/failpointkey"},
			Settings: (`{"failpoint": "example.com/failpoint", "key": "example.com/failpoint/keys.Key"}`),
		},
	}
}

// testConventionStructureCases covers the rules about helpers and waits.
func testConventionStructureCases() []ruletest.TaggedCase {
	return []ruletest.TaggedCase{
		{ID: "test-duplicate-helpers", Packages: []string{"project/duplicates"}},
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
			c.Run(t, style.NewAnalyzers, pkgs)
		})
	}
}

// TestInertByDefault checks that the rules about packages only a
// configuration can name check nothing without one, and that the rules
// scoped to packages check nothing outside them.
func (s *testConventionsTestingSuite) TestInertByDefault() {
	t := s.T()
	tests := []ruletest.TaggedCase{
		{ID: "failpoint-key-enum", Packages: []string{"project/failpointkey"}},
	}
	pkgs := ruletest.LoadTagged(t, filepath.Join(analysistest.TestData(), "testing"), "test_dep,integration", tests...)
	for _, test := range tests {
		s.Run(test.ID, func(s *testConventionsTestingSuite) {
			test.CheckInert(s.T(), style.NewAnalyzers, pkgs)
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
		{id: "test-duplicate-helpers", raw: `{"minStatements": "two"}`, flag: "test_duplicate_helpers.minStatements"},
	}
	for _, test := range tests {
		s.Run(test.id+" "+test.raw, func(s *testConventionsTestingSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, style.NewAnalyzers, test.raw, test.id)
			results := analysistest.Run(&testConventionsFailing{T: t}, filepath.Join(analysistest.TestData(), "testing"), analyzer, "project/duplicates")
			if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), test.flag) {
				t.Errorf("settings %s for %s: results %v, want an error naming %s", test.raw, test.id, results, test.flag)
			}
		})
	}
}
