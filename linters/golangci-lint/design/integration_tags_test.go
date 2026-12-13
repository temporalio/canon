package design_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
)

type repoConventionsBuildSuite struct {
	parallelsuite.Suite[*repoConventionsBuildSuite]
}

func TestRepoConventionsBuild(t *testing.T) {
	parallelsuite.Run(t, &repoConventionsBuildSuite{})
}

// repoDirectoryCase runs a build-tag rule over testdata packages, whose
// findings, some in files the build excludes, cannot all carry want
// comments.
type buildRepoDirectoryCase struct {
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
func (c buildRepoDirectoryCase) findings(t *testing.T) []string {
	t.Helper()
	loaded := ruletest.Load(t, ruletest.Environment(os.Environ()), filepath.Join(analysistest.TestData(), "build"), c.packages...)
	tested := map[string]bool{}
	for _, pkg := range loaded {
		if pkg.ID != pkg.PkgPath && !strings.HasSuffix(pkg.PkgPath, "_test") && !strings.HasSuffix(pkg.PkgPath, ".test") {
			tested[pkg.PkgPath] = true
		}
	}
	roots := slices.DeleteFunc(slices.Clone(loaded), func(pkg *packages.Package) bool {
		return pkg.ID == pkg.PkgPath && tested[pkg.PkgPath] || strings.HasSuffix(pkg.PkgPath, ".test")
	})
	analyzer := ruletest.Analyzer(t, design.NewAnalyzers, c.settings, c.rule)
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, roots, &checker.Options{})
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(filepath.Join(analysistest.TestData(), "build"), "src") + string(filepath.Separator)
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

func (s *repoConventionsBuildSuite) TestBuildTagRules() {
	const integration = "only test files may use the integration build tag"
	tests := []buildRepoDirectoryCase{
		{rule: "build-integration-tests", packages: []string{"buildtags"}, want: []string{
			"buildtags/afterblock.go:5: " + integration,
			"buildtags/integ.go:3: " + integration,
			"buildtags/neg.go:3: " + integration,
			"buildtags/oldmulti.go:4: " + integration,
			"buildtags/oldsingle.go:3: " + integration,
		}},
		{rule: "build-integration-tests", settings: `{"tag": "linux"}`, packages: []string{"buildtags"}, want: []string{
			"buildtags/integ.go:3: only test files may use the linux build tag",
			"buildtags/oldmulti.go:4: only test files may use the linux build tag",
			"buildtags/other.go:3: only test files may use the linux build tag",
		}},
	}
	for _, test := range tests {
		s.Run(test.rule+" "+test.settings, func(s *repoConventionsBuildSuite) {
			t := s.T()
			if diff := cmp.Diff(test.want, test.findings(t)); diff != "" {
				t.Errorf("findings mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
