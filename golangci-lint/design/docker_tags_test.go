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

	"github.com/temporalio/lintx/golangci-lint/design"
	"github.com/temporalio/lintx/internal/ruletest"
)

type repoConventionsTestingSuite struct {
	parallelsuite.Suite[*repoConventionsTestingSuite]
}

func TestRepoConventionsTesting(t *testing.T) {
	parallelsuite.Run(t, &repoConventionsTestingSuite{})
}

// repoDirectoryCase runs a build-tag rule over testdata packages, whose
// findings, some in files the build excludes, cannot all carry want
// comments.
type testingRepoDirectoryCase struct {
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
func (c testingRepoDirectoryCase) findings(t *testing.T) []string {
	t.Helper()
	loaded := ruletest.Load(t, ruletest.Environment(os.Environ()), filepath.Join(analysistest.TestData(), "testing"), c.packages...)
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
	src := filepath.Join(filepath.Join(analysistest.TestData(), "testing"), "src") + string(filepath.Separator)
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

func (s *repoConventionsTestingSuite) TestBuildTagRules() {
	tests := []testingRepoDirectoryCase{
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
		s.Run(test.rule+" "+test.settings, func(s *repoConventionsTestingSuite) {
			t := s.T()
			if diff := cmp.Diff(test.want, test.findings(t)); diff != "" {
				t.Errorf("findings mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
