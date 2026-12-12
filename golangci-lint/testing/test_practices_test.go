package testing_test

import (
	"slices"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	linttesting "github.com/temporalio/lintx/golangci-lint/testing"
	"github.com/temporalio/lintx/internal/ruletest"
)

// testConventionAssertionCases covers the rules about assertions, mock clocks
// and loggers.
func testConventionAssertionCases() []ruletest.TaggedCase {
	optOut := "explain which error log the test expects before using example.com/testkit.DontFailOnError"
	return []ruletest.TaggedCase{
		{ID: "testify-assertions-only", Packages: []string{"project/assertionlib", "project/tagged/assertionlib"}, Extra: []string{
			"project/tagged/assertionlib/helper_util.go:5: assert with testify/require or testify/assert, not gotest.tools/v3/assert",
		}},
		{ID: "require-in-setup", Packages: []string{"project/requiresetup"}},
		{
			Name: "with a configured clock", ID: "advance-mock-clock", Packages: []string{"project/mockclock"},
			Settings: (`{"mockClocks": ["github.com/coder/quartz.Mock", "example.com/testkit.Clock"]}`),
		},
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
		{
			Name: "with failpoints", ID: "failpoint-key-enum", Packages: []string{"project/failpointkey"},
			Settings: (`{"failpoint": "example.com/failpoint", "key": "example.com/failpoint/keys.Key"}`),
		},
		{
			Name: "with failpoints", ID: "failpoint-handle-released", Packages: []string{"project/failpointhandle"},
			Settings: (`{"failpoint": "example.com/failpoint", "block": ["Hold", "HoldEach"], "wait": ["Wait", "Done"], "disable": ["Disable"]}`),
		},
		{
			Name: "with failpoints", ID: "failpoint-wait-context", Packages: []string{"project/failpointwait"},
			Settings: (failpoints),
		},
	}
}

// testConventionStructureCases covers the rules about helpers and waits.
func testConventionStructureCases() []ruletest.TaggedCase {
	return []ruletest.TaggedCase{
		{ID: "duplicated-test-helpers", Packages: []string{"project/duplicates"}},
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
	pkgs := ruletest.LoadTagged(t, "test_dep,integration", cases...)
	for _, c := range cases {
		if c.Name == "" {
			c.Settings = ""
		}
		s.Run(c.ID+" "+c.Name, func(s *testConventionsTestingSuite) {
			t := s.T()
			c.Run(t, linttesting.NewAnalyzers, pkgs)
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
		{ID: "failpoint-key-enum", Packages: []string{"project/failpointkey"}},
		{ID: "failpoint-handle-released", Packages: []string{"project/failpointhandle"}},
		{ID: "failpoint-wait-context", Packages: []string{"project/failpointwait"}},
		{ID: "test-max-wait", Packages: []string{"project/maxwait"}, Settings: `{"packages": ["project/docgo/**"]}`},
	}
	pkgs := ruletest.LoadTagged(t, "test_dep,integration", tests...)
	for _, test := range tests {
		s.Run(test.ID, func(s *testConventionsTestingSuite) {
			test.CheckInert(s.T(), linttesting.NewAnalyzers, pkgs)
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
		{id: "require-in-setup", raw: `{"setup": "("}`, flag: "require_in_setup.setup"},
		{id: "failpoints-over-interfaces", raw: `{"pattern": "("}`, flag: "failpoints_over_interfaces.pattern"},
		{id: "test-max-wait", raw: `{"max": "soon"}`, flag: "test_max_wait.max"},
		{id: "duplicated-test-helpers", raw: `{"minStatements": "two"}`, flag: "duplicated_test_helpers.minStatements"},
	}
	for _, test := range tests {
		s.Run(test.id+" "+test.raw, func(s *testConventionsTestingSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, linttesting.NewAnalyzers, test.raw, test.id)
			results := analysistest.Run(&testConventionsFailing{T: t}, analysistest.TestData(), analyzer, "project/duplicates")
			if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), test.flag) {
				t.Errorf("settings %s for %s: results %v, want an error naming %s", test.raw, test.id, results, test.flag)
			}
		})
	}
}
