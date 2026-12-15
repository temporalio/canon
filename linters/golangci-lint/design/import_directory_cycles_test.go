package design

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/txtar"

	"github.com/temporalio/canon/internal/ruletest"
)

type directoryCyclesSuite struct {
	parallelsuite.Suite[*directoryCyclesSuite]
}

func TestDirCycles(t *testing.T) {
	parallelsuite.Run(t, &directoryCyclesSuite{})
}

func (s *directoryCyclesSuite) TestCheckFindsSiblingCyclesFromSubdirectory() {
	want := []Finding{
		{From: "hidden/a", To: "hidden/b", Importer: "hidden/a/worker", Imported: "hidden/b/_support/client"},
		{From: "hidden/b", To: "hidden/a", Importer: "hidden/b/server", Imported: "hidden/a/_support/model"},
		{From: "internal/a", To: "internal/b", Importer: "internal/a/worker", Imported: "internal/b/client"},
		{From: "internal/b", To: "internal/a", Importer: "internal/b/server", Imported: "internal/a/model"},
		{From: "internal/c", To: "internal/d", Importer: "internal/c/worker", Imported: "internal/d/api"},
		{From: "internal/d", To: "internal/e", Importer: "internal/d/worker", Imported: "internal/e/api"},
		{From: "internal/e", To: "internal/c", Importer: "internal/e/worker", Imported: "internal/c/api"},
	}
	for _, test := range []struct {
		name, flags string
	}{
		{name: "default module file"},
		{name: "alternate module file", flags: "-modfile=../../../alternate.mod"},
	} {
		s.Run(test.name, func(s *directoryCyclesSuite) {
			root := s.T().TempDir()
			writeCycleFixture(s.T(), root)

			env := append(os.Environ(), "GOWORK=off", "GOFLAGS="+test.flags)
			got, err := layeringCheck(filepath.Join(root, "internal", "a", "worker"), env)
			s.NoError(err)
			s.Equal(want, got)
		})
	}
}

func TestDirCyclesReportsAtImports(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	root := t.TempDir()
	writeCycleFixture(t, root)
	pkgs := ruletest.LoadModule(t, root)
	analyzer := ruletest.Analyzer(t, newAnalyzers, "", "import-directory-cycles")
	want := []string{
		"hidden/a/worker/worker.go:3:10",
		"hidden/b/server/server.go:3:10",
		"internal/a/worker/worker.go:4:4",
		"internal/b/server/server.go:3:10",
		"internal/c/worker/worker.go:3:10",
		"internal/d/worker/worker.go:3:10",
		"internal/e/worker/worker.go:3:10",
	}
	for range 2 {
		graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, pkgs, &checker.Options{})
		require.NoError(t, err)

		locations := map[string]bool{}
		for _, action := range graph.Roots {
			require.NoError(t, action.Err)
			reported := map[string]bool{}
			for _, diagnostic := range action.Diagnostics {
				position := action.Package.Fset.Position(diagnostic.Pos)
				relative, err := filepath.Rel(root, position.Filename)
				require.NoError(t, err)
				position.Filename = filepath.ToSlash(relative)
				location := position.String()
				require.NotContains(t, reported, location)
				require.Contains(t, diagnostic.Message, "[canon/design] directory cycle: ")
				reported[location] = true
				locations[location] = true
			}
		}
		require.ElementsMatch(t, want, slices.Collect(maps.Keys(locations)))
	}
}

func TestDirCyclesUsesWorkspaceBuildFlags(t *testing.T) {
	workspace := t.TempDir()
	root := filepath.Join(workspace, "member")
	writeCycleFixture(t, root)
	goWork := filepath.Join(workspace, "go.work")
	require.NoError(t, os.WriteFile(goWork, []byte("go 1.27.3\nuse ./member\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(workspace, "overlay.json"), []byte(`{"Replace":{}}`), 0o644))
	t.Chdir(workspace)
	t.Setenv("GOWORK", goWork)
	t.Setenv("GOFLAGS", "-overlay=overlay.json")

	index, err := loadDirCycleIndex(root, "example.com/architecture")
	require.NoError(t, err)
	require.Contains(t, index.imports, "example.com/architecture/internal/a/worker")
}

func writeCycleFixture(t *testing.T, root string) {
	t.Helper()
	fixture, err := txtar.ParseFile("testdata/layering/cycles.txt")
	require.NoError(t, err)
	for _, file := range fixture.Files {
		name := filepath.Join(root, filepath.FromSlash(file.Name))
		require.NoError(t, os.MkdirAll(filepath.Dir(name), 0o755))
		require.NoError(t, os.WriteFile(name, file.Data, 0o644))
	}
}
