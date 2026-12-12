package testconventions_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/testconventions"
)

// loadTestdata loads every testdata package once, with the test_dep and
// integration tags so files that build only with them are included. Dependencies come from export
// data, which the build cache keeps between runs.
func loadTestdata(t *testing.T) []*packages.Package {
	t.Helper()
	dir, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	config := &packages.Config{
		Mode:  packages.LoadSyntax | packages.NeedModule,
		Dir:   dir,
		Tests: true,
		Env:   append(os.Environ(), "GOPATH="+dir, "GO111MODULE=off", "GOWORK=off", "GOFLAGS=-tags=test_dep,integration"),
	}
	pkgs, err := packages.Load(config, "project/...", "elsewhere/...")
	if err != nil {
		t.Fatal(err)
	}
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		for _, problem := range pkg.Errors {
			t.Errorf("loading %s: %v", pkg.ID, problem)
		}
	})
	return pkgs
}

// expectation is a diagnostic a test expects, keyed by file and line.
type expectation struct {
	location string
	pattern  *regexp.Regexp
}

// ruleCase runs one analyzer over some testdata packages. Diagnostics are
// expected where the packages' files have "// want" comments and where
// extra lists them as "file:line: message". A case without a name uses the
// default settings.
type ruleCase struct {
	name     string
	id       string
	settings string
	packages []string
	extra    []string
}

func (c ruleCase) roots(pkgs []*packages.Package) []*packages.Package {
	var roots []*packages.Package
	for _, pkg := range pkgs {
		if slices.Contains(c.packages, strings.TrimSuffix(pkg.PkgPath, "_test")) {
			roots = append(roots, pkg)
		}
	}
	return roots
}

func location(filename string, line int) string {
	_, file, _ := strings.Cut(filepath.ToSlash(filename), "/testdata/src/")
	return fmt.Sprintf("%s:%d", file, line)
}

func wants(t *testing.T, roots []*packages.Package, extra []string) []expectation {
	t.Helper()
	var expected []expectation
	seen := map[string]bool{}
	for _, pkg := range roots {
		for _, file := range pkg.Syntax {
			for _, group := range file.Comments {
				for _, comment := range group.List {
					position := pkg.Fset.Position(comment.Pos())
					text, ok := strings.CutPrefix(comment.Text, "// want ")
					if !ok || seen[position.String()] {
						continue
					}
					seen[position.String()] = true
					where := location(position.Filename, position.Line)
					expected = append(expected, parseWant(t, where, text)...)
				}
			}
		}
	}
	for _, line := range extra {
		where, message, _ := strings.Cut(line, ": ")
		expected = append(expected, expectation{location: where, pattern: regexp.MustCompile("^" + regexp.QuoteMeta(message) + "$")})
	}
	return expected
}

// parseWant turns the quoted patterns of one want comment into
// expectations.
func parseWant(t *testing.T, where, text string) []expectation {
	t.Helper()
	var expected []expectation
	for text = strings.TrimSpace(text); text != ""; text = strings.TrimSpace(text) {
		quoted, err := strconv.QuotedPrefix(text)
		if err != nil {
			t.Fatalf("%s: bad want comment %q", where, text)
		}
		text = text[len(quoted):]
		pattern, err := strconv.Unquote(quoted)
		if err != nil {
			t.Fatalf("%s: bad want pattern %q: %v", where, quoted, err)
		}
		expected = append(expected, expectation{location: where, pattern: regexp.MustCompile(pattern)})
	}
	return expected
}

func (c ruleCase) run(t *testing.T, pkgs []*packages.Package) {
	t.Helper()
	roots := c.roots(pkgs)
	if len(roots) == 0 {
		t.Fatalf("no testdata packages match %v", c.packages)
	}
	graph, err := checker.Analyze([]*analysis.Analyzer{ruletest.Analyzer(t, testconventions.NewAnalyzers, c.settings, c.id)}, roots, &checker.Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, action := range graph.Roots {
		if action.Err != nil {
			t.Fatalf("%s: %v", action, action.Err)
		}
		for _, diagnostic := range action.Diagnostics {
			position := action.Package.Fset.Position(diagnostic.Pos)
			where := location(position.Filename, position.Line)
			if !slices.Contains(got[where], ruletest.Message(diagnostic)) {
				got[where] = append(got[where], ruletest.Message(diagnostic))
			}
		}
	}
	expected := wants(t, roots, c.extra)
	for _, want := range expected {
		if !slices.ContainsFunc(got[want.location], want.pattern.MatchString) {
			t.Errorf("%s: no diagnostic matching %q; got %q", want.location, want.pattern, got[want.location])
		}
	}
	for where, messages := range got {
		for _, message := range messages {
			matched := slices.ContainsFunc(expected, func(want expectation) bool {
				return want.location == where && want.pattern.MatchString(message)
			})
			if !matched {
				t.Errorf("%s: unexpected diagnostic %q", where, message)
			}
		}
	}
}

// assertionCases cover the rules about assertions, sleeping, clocks and
// loggers.
func assertionCases() []ruleCase {
	optOut := "explain which error log the test expects before using example.com/testkit.DontFailOnError"
	return []ruleCase{
		{id: "testify-assertions-only", packages: []string{"project/assertionlib", "project/tagged/assertionlib"}, extra: []string{
			"project/tagged/assertionlib/helper_util.go:5: assert with testify/require or testify/assert, not gotest.tools/v3/assert",
		}},
		{id: "require-in-setup", packages: []string{"project/requiresetup"}},
		{
			name: "with a configured clock", id: "advance-mock-clock", packages: []string{"project/mockclock"},
			settings: (`{"mockClocks": ["github.com/coder/quartz.Mock", "example.com/testkit.Clock"]}`),
		},
		{id: "clock-injected", packages: []string{"project/clockinjected", "elsewhere/clockinjected", "project/tagged/clockinjected"}, extra: []string{
			"project/tagged/clockinjected/now.go:14: take time from the injected clock instead of time.Now",
		}},
		{
			name: "with a configured logger", id: "test-logger", packages: []string{"project/testlogger"},
			settings: (`{"use": "example.com/testkit.NewTestLogger"}`),
		},
		{name: "with a configured option", id: "error-log-opt-out-comment", packages: []string{"project/optout"}, settings: (`{"optOuts": ["example.com/testkit.DontFailOnError"]}`), extra: []string{
			"project/optout/optout_test.go:10: " + optOut,
			"project/optout/optout_test.go:23: " + optOut,
			"project/optout/optout_test.go:26: " + optOut,
			"project/optout/optout_test.go:29: " + optOut,
		}},
	}
}

// failpointCases cover the rules about failpoints and build tags.
func failpointCases() []ruleCase {
	failpoints := `{"failpoint": "example.com/failpoint"}`
	return []ruleCase{
		{
			name: "with failpoints", id: "failpoints-over-interfaces", packages: []string{"project/seams", "project/faultinjection"},
			settings: (failpoints),
		},
		{
			name:     "failpoint package exempt",
			id:       "failpoints-over-interfaces",
			settings: (`{"failpoint": "project/failpointpkg"}`),
			packages: []string{"project/failpointpkg"},
		},
		{
			name: "with failpoints", id: "failpoint-key-enum", packages: []string{"project/failpointkey"},
			settings: (`{"failpoint": "example.com/failpoint", "key": "example.com/failpoint/keys.Key"}`),
		},
		{
			name: "with failpoints", id: "failpoint-handle-released", packages: []string{"project/failpointhandle"},
			settings: (`{"failpoint": "example.com/failpoint", "block": ["Hold", "HoldEach"], "wait": ["Wait", "Done"], "disable": ["Disable"]}`),
		},
		{
			name: "with failpoints", id: "failpoint-wait-context", packages: []string{"project/failpointwait"},
			settings: (failpoints),
		},
		{id: "test-helper-build-tag", packages: []string{"project/helpertag", "project/helpertagmain", "project/tagged/helpertag"}},
	}
}

// structureCases cover the rules about helpers, waits and doc.go files.
func structureCases() []ruleCase {
	return []ruleCase{
		{id: "duplicated-test-helpers", packages: []string{"project/duplicates"}},
		{id: "test-max-wait", packages: []string{"project/maxwait"}},
		{id: "doc-go", packages: []string{
			"project/docgo/missing",
			"project/docgo/nocomment",
			"project/docgo/good",
			"project/docgo/testsonly",
			"project/docgo/generated",
			"project/docgo/single",
			"project/docgo/singlebare",
			"project/docgo/twocommented",
		}},
	}
}

type testconventionsSuite struct {
	parallelsuite.Suite[*testconventionsSuite]
}

func TestTestconventionsExternal(t *testing.T) {
	parallelsuite.Run(t, &testconventionsSuite{})
}

func (s *testconventionsSuite) TestRules() {
	t := s.T()
	pkgs := loadTestdata(t)
	cases := slices.Concat(assertionCases(), failpointCases(), structureCases())
	for _, c := range cases {
		if c.name == "" {
			c.settings = ""
		}
		s.Run(c.id+" "+c.name, func(s *testconventionsSuite) {
			t := s.T()
			c.run(t, pkgs)
		})
	}
}

// TestInertByDefault checks that the rules about packages only a
// configuration can name check nothing without one, and that the rules
// scoped to packages check nothing outside them.
func (s *testconventionsSuite) TestInertByDefault() {
	t := s.T()
	pkgs := loadTestdata(t)
	tests := []struct {
		id       string
		packages []string
		settings string
	}{
		{id: "failpoints-over-interfaces", packages: []string{"project/seams"}},
		{id: "failpoint-key-enum", packages: []string{"project/failpointkey"}},
		{id: "failpoint-handle-released", packages: []string{"project/failpointhandle"}},
		{id: "failpoint-wait-context", packages: []string{"project/failpointwait"}},
		{id: "clock-injected", packages: []string{"project/clockinjected"}, settings: `{"packages": ["project/maxwait"]}`},
		{id: "test-max-wait", packages: []string{"project/maxwait"}, settings: `{"packages": ["project/docgo/**"]}`},
		{id: "doc-go", packages: []string{"project/docgo/missing"}, settings: `{"packages": ["project/maxwait"]}`},
	}
	for _, test := range tests {
		s.Run(test.id, func(s *testconventionsSuite) {
			t := s.T()
			c := ruleCase{id: test.id, settings: test.settings, packages: test.packages}
			graph, err := checker.Analyze([]*analysis.Analyzer{ruletest.Analyzer(t, testconventions.NewAnalyzers, c.settings, c.id)}, c.roots(pkgs), &checker.Options{})
			if err != nil {
				t.Fatal(err)
			}
			for _, action := range graph.Roots {
				if len(action.Diagnostics) != 0 {
					t.Errorf("%s with default settings reported %d diagnostics in %s, want none", test.id, len(action.Diagnostics), action.Package)
				}
			}
		})
	}
}
