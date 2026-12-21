package tests_test

import (
	"fmt"
	"go/token"
	"maps"
	"path"
	"slices"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
)

// Update this total deliberately when adding or removing a rule.
const expectedAnalyzerCount = 194

type analyzerExportsSuite struct {
	parallelsuite.Suite[*analyzerExportsSuite]
}

func TestAnalyzerExports(t *testing.T) {
	parallelsuite.Run(t, &analyzerExportsSuite{})
}

func (s *analyzerExportsSuite) TestNonEmptyPackages() {
	inventory, err := discoveredAnalyzers()
	s.Require().NoError(err)
	for _, pkg := range slices.Sorted(maps.Keys(inventory.ByPackage)) {
		s.Require().NotEmpty(inventory.ByPackage[pkg], "%s exports no analyzers", pkg)
	}
}

func (s *analyzerExportsSuite) TestUniqueNames() {
	inventory, err := discoveredAnalyzers()
	s.Require().NoError(err)
	packagesByName := make(map[string]string)
	for _, pkg := range slices.Sorted(maps.Keys(inventory.ByPackage)) {
		for _, a := range inventory.ByPackage[pkg] {
			previous, exists := packagesByName[a.Name]
			s.Require().False(exists, "analyzer %q exported by both %s and %s", a.Name, previous, pkg)
			packagesByName[a.Name] = pkg
		}
	}
}

func (s *analyzerExportsSuite) TestValidNames() {
	inventory, err := discoveredAnalyzers()
	s.Require().NoError(err)
	for _, pkg := range slices.Sorted(maps.Keys(inventory.ByPackage)) {
		for _, a := range inventory.ByPackage[pkg] {
			s.Require().True(token.IsIdentifier(a.Name), "%s exports analyzer %q with an invalid name", pkg, a.Name)
		}
	}
}

func (s *analyzerExportsSuite) TestTotalCount() {
	inventory, err := discoveredAnalyzers()
	s.Require().NoError(err)
	var counts strings.Builder
	total := 0
	for _, pkg := range slices.Sorted(maps.Keys(inventory.ByPackage)) {
		count := len(inventory.ByPackage[pkg])
		fmt.Fprintf(&counts, "\n%s: %d", pkg, count)
		total += count
	}
	s.Require().Equal(expectedAnalyzerCount, total, "analyzer counts by package:%s", counts.String())
}

func (s *analyzerExportsSuite) TestClassPackages() {
	inventory, err := discoveredAnalyzers()
	s.Require().NoError(err)
	prefix := canonModulePath + "/linters/golangci-lint/"
	counts := make(map[string]int)
	for pkg, analyzers := range inventory.ByPackage {
		if strings.HasPrefix(pkg, prefix) {
			counts[path.Base(pkg)] = len(analyzers)
		}
	}
	s.Require().Equal(map[string]int{"bug": 38, "risk": 39, "design": 50, "style": 64}, counts)
}
