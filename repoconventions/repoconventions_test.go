package repoconventions_test

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/repoconventions"
)

func (s *repoconventionsSuite) TestAnalyzers() {
	t := s.T()
	const source = "Temporal convention"
	rules := []rule.Info{
		{ID: "integration-tag-tests-only", Source: source, Summary: "the integration build tag is used only on test files"},
		{ID: "docker-tests-tagged", Source: source, Summary: "a test that needs Docker carries the integration build tag"},
		{ID: "signature-layout", Source: source, Summary: "a split signature has every parameter on one line or one parameter per line"},
		{ID: "time-domain-mixing", Source: source, Summary: "no arithmetic or comparison between logical and physical timestamps"},
		{ID: "shard-addtasks-converted", Source: source, Summary: "ShardContext.AddTasks needs an explicit logical-to-physical conversion"},
		{ID: "skipped-duration-once", Source: source, Summary: "subtract AccumulatedSkippedDuration exactly once per value"},
		{ID: "historical-offset", Source: source, Summary: "convert a historical timestamp with the offset recorded at that time"},
	}
	ruletest.CheckAnalyzers(t, rules, repoconventions.Analyzers, source)
}

func (s *repoconventionsSuite) TestSourceRules() {
	t := s.T()
	ruletest.RunCasesOnce(t, repoconventions.NewAnalyzers,
		ruletest.Case{Rule: "signature-layout", Patterns: []string{"signature"}},
		ruletest.Case{Rule: "time-domain-mixing", Patterns: []string{"timedomains"}},
		ruletest.Case{Rule: "time-domain-mixing", Patterns: []string{"timeinterfaces"}},
		ruletest.Case{Rule: "shard-addtasks-converted", Patterns: []string{"addtasks"}},
		ruletest.Case{Rule: "shard-addtasks-converted", Patterns: []string{"addtasksreq"}},
		ruletest.Case{Rule: "skipped-duration-once", Patterns: []string{"skippedonce"}},
		ruletest.Case{Rule: "historical-offset", Patterns: []string{"historical"}},
		ruletest.Case{Rule: "time-domain-mixing", Settings: `{"toPhysical": ["ToPhysical"]}`, Patterns: []string{"timeconverted"}},
	)
}

// directoryCase runs a build-tag rule over testdata packages, whose
// findings, some in files the build excludes, cannot all carry want
// comments.
type directoryCase struct {
	rule     string
	settings string
	packages []string
	want     []string
}

// findings runs the case's analyzer and returns its findings as
// "path/file.go:line: message" with the path below testdata/src. Like
// golangci-lint, it leaves out a package that has a test variant, and it
// fails when two passes report the same finding: one of them could come
// from the cache while the other is fresh.
func (c directoryCase) findings(t *testing.T) []string {
	t.Helper()
	loaded := ruletest.Load(t, ruletest.Environment(os.Environ()), analysistest.TestData(), c.packages...)
	tested := map[string]bool{}
	for _, pkg := range loaded {
		if pkg.ID != pkg.PkgPath && !strings.HasSuffix(pkg.PkgPath, "_test") && !strings.HasSuffix(pkg.PkgPath, ".test") {
			tested[pkg.PkgPath] = true
		}
	}
	roots := slices.DeleteFunc(slices.Clone(loaded), func(pkg *packages.Package) bool {
		return pkg.ID == pkg.PkgPath && tested[pkg.PkgPath] || strings.HasSuffix(pkg.PkgPath, ".test")
	})
	analyzer := ruletest.Analyzer(t, repoconventions.NewAnalyzers, c.settings, c.rule)
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, roots, &checker.Options{})
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(analysistest.TestData(), "src") + string(filepath.Separator)
	var found []string
	for _, action := range graph.Roots {
		if action.Err != nil {
			t.Fatalf("%s: %v", action, action.Err)
		}
		for _, diagnostic := range action.Diagnostics {
			position := action.Package.Fset.Position(diagnostic.Pos)
			found = append(found, fmt.Sprintf("%s:%d: %s", filepath.ToSlash(strings.TrimPrefix(position.Filename, src)), position.Line, ruletest.Message(diagnostic)))
		}
	}
	slices.Sort(found)
	for index := 1; index < len(found); index++ {
		if found[index] == found[index-1] {
			t.Errorf("two passes report %s", found[index])
		}
	}
	return slices.Compact(found)
}

func (s *repoconventionsSuite) TestBuildTagRules() {
	const integration = "only test files may use the integration build tag"
	tests := []directoryCase{
		{rule: "integration-tag-tests-only", packages: []string{"buildtags"}, want: []string{
			"buildtags/afterblock.go:5: " + integration,
			"buildtags/integ.go:3: " + integration,
			"buildtags/neg.go:3: " + integration,
			"buildtags/oldmulti.go:4: " + integration,
			"buildtags/oldsingle.go:3: " + integration,
		}},
		{rule: "integration-tag-tests-only", settings: `{"tag": "linux"}`, packages: []string{"buildtags"}, want: []string{
			"buildtags/integ.go:3: only test files may use the linux build tag",
			"buildtags/oldmulti.go:4: only test files may use the linux build tag",
			"buildtags/other.go:3: only test files may use the linux build tag",
		}},
		{rule: "docker-tests-tagged", packages: []string{"buildtags"}, want: []string{
			"buildtags/a_test.go:1: this test imports github.com/testcontainers/testcontainers-go, so it needs Docker and must build only with //go:build integration",
			"buildtags/c_test.go:3: this test imports github.com/docker/docker/client, so it needs Docker and must build only with //go:build integration",
			"buildtags/e_test.go:3: this test imports github.com/testcontainers/testcontainers-go, so it needs Docker and must build only with //go:build integration",
			"buildtags/oldlinux_test.go:3: this test imports github.com/testcontainers/testcontainers-go, so it needs Docker and must build only with //go:build integration",
			"buildtags/oldor_test.go:3: this test imports github.com/testcontainers/testcontainers-go, so it needs Docker and must build only with //go:build integration",
			"buildtags/x_test.go:1: this test imports github.com/testcontainers/testcontainers-go, so it needs Docker and must build only with //go:build integration",
		}},
		{rule: "docker-tests-tagged", settings: `{"imports": ["strings"]}`, packages: []string{"buildtags"}, want: []string{
			"buildtags/d_test.go:1: this test imports strings, so it needs Docker and must build only with //go:build integration",
		}},
	}
	for _, test := range tests {
		s.Run(test.rule+" "+test.settings, func(s *repoconventionsSuite) {
			t := s.T()
			if diff := cmp.Diff(test.want, test.findings(t)); diff != "" {
				t.Errorf("findings mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func (s *repoconventionsSuite) TestTimeRuleFlags() {
	t := s.T()
	want := map[string][]string{
		"time_domain_mixing":       {"logicalTypes", "physicalTypes", "toLogical", "toPhysical"},
		"shard_addtasks_converted": {"addTasks", "convertedTasks", "immediateCategories", "logicalTypes", "offsets", "physicalTypes", "tasksField", "toLogical", "toPhysical"},
		"skipped_duration_once":    {"offsets", "toLogical", "toPhysical"},
		"historical_offset":        {"historicalFields", "offsets", "toLogical", "toPhysical"},
	}
	for _, analyzer := range repoconventions.Analyzers {
		names, ok := want[analyzer.Name]
		if !ok {
			continue
		}
		var got []string
		analyzer.Flags.VisitAll(func(f *flag.Flag) { got = append(got, f.Name) })
		if diff := cmp.Diff(names, got); diff != "" {
			t.Errorf("%s flags mismatch (-want +got):\n%s", analyzer.Name, diff)
		}
	}
}
