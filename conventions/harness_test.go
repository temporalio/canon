package conventions_test

import (
	"fmt"
	"github.com/temporalio/lintx/internal/ruletest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

// loadTestdata loads GOPATH-style packages from testdata/src, with their
// tests, in one go.
func loadTestdata(t *testing.T, patterns ...string) []*packages.Package {
	t.Helper()
	gopath, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatalf("finding testdata: %v", err)
	}
	config := &packages.Config{
		Mode:  packages.LoadAllSyntax,
		Tests: true,
		Dir:   gopath,
		Env:   append(os.Environ(), "GOPATH="+gopath, "GO111MODULE=off", "GOWORK=off", "GOFLAGS="),
		// Testdata files built only for tests carry the README's test_dep tag.
		BuildFlags: []string{"-tags=test_dep"},
	}
	pkgs, err := packages.Load(config, patterns...)
	if err != nil {
		t.Fatalf("loading testdata: %v", err)
	}
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		for _, problem := range pkg.Errors {
			t.Errorf("loading %s: %v", pkg.PkgPath, problem)
		}
	})
	return pkgs
}

// selectPackages returns the loaded packages, including test variants,
// whose path is one of the patterns.
func selectPackages(pkgs []*packages.Package, patterns ...string) []*packages.Package {
	var selected []*packages.Package
	for _, pkg := range pkgs {
		path := strings.TrimSuffix(pkg.PkgPath, "_test")
		if pkg.Name != "main" && slices.Contains(patterns, path) {
			selected = append(selected, pkg)
		}
	}
	return selected
}

// expectation is one `// want "regexp"` pattern.
type expectation struct {
	where   string
	pattern *regexp.Regexp
}

func wants(t *testing.T, pkgs []*packages.Package) []expectation {
	t.Helper()
	var found []expectation
	seen := map[string]bool{}
	for _, pkg := range pkgs {
		for _, file := range pkg.Syntax {
			name := pkg.Fset.Position(file.Pos()).Filename
			if seen[name] {
				continue
			}
			seen[name] = true
			for _, group := range file.Comments {
				for _, comment := range group.List {
					// A want comment may also follow other text in a line
					// comment, after "// want".
					rest, ok := strings.CutPrefix(comment.Text, "// want ")
					if !ok && strings.HasPrefix(comment.Text, "//") {
						_, rest, ok = strings.Cut(comment.Text, " // want ")
					}
					if !ok {
						continue
					}
					where := location(pkg.Fset.Position(comment.Pos()).Filename, pkg.Fset.Position(comment.Pos()).Line)
					for _, pattern := range parseWant(t, where, rest) {
						found = append(found, expectation{where: where, pattern: pattern})
					}
				}
			}
		}
	}
	return found
}

func location(file string, line int) string {
	return filepath.Base(filepath.Dir(file)) + "/" + filepath.Base(file) + ":" + strconv.Itoa(line)
}

func parseWant(t *testing.T, where, text string) []*regexp.Regexp {
	t.Helper()
	var patterns []*regexp.Regexp
	for text = strings.TrimSpace(text); text != ""; text = strings.TrimSpace(text) {
		quoted, err := strconv.QuotedPrefix(text)
		if err != nil {
			t.Fatalf("%s: malformed want: %q", where, text)
		}
		unquoted, err := strconv.Unquote(quoted)
		if err != nil {
			t.Fatalf("%s: malformed want: %q", where, quoted)
		}
		patterns = append(patterns, regexp.MustCompile(unquoted))
		text = text[len(quoted):]
	}
	return patterns
}

// diagnostics runs the analyzer over the packages and returns
// "location: message" for each distinct diagnostic.
func diagnostics(t *testing.T, analyzer *analysis.Analyzer, pkgs []*packages.Package) []string {
	t.Helper()
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, pkgs, &checker.Options{Sequential: true})
	if err != nil {
		t.Fatalf("analyzing: %v", err)
	}
	var found []string
	for _, action := range graph.Roots {
		if action.Err != nil {
			t.Fatalf("%s: %v", action, action.Err)
		}
		for _, diagnostic := range action.Diagnostics {
			position := action.Package.Fset.Position(diagnostic.Pos)
			found = append(found, location(position.Filename, position.Line)+": "+ruletest.Message(diagnostic))
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// expect checks that every diagnostic matches a distinct expectation on its
// line, and that every expectation is matched.
func expect(t *testing.T, analyzer *analysis.Analyzer, pkgs []*packages.Package) {
	t.Helper()
	remaining := wants(t, pkgs)
	for _, got := range diagnostics(t, analyzer, pkgs) {
		where, message, _ := strings.Cut(got, ": ")
		index := slices.IndexFunc(remaining, func(want expectation) bool {
			return want.where == where && want.pattern.MatchString(message)
		})
		if index < 0 {
			t.Errorf("unexpected diagnostic %s", got)
			continue
		}
		remaining = slices.Delete(remaining, index, index+1)
	}
	for _, want := range remaining {
		t.Errorf("%s: no diagnostic matches %s", want.where, fmt.Sprintf("%q", want.pattern))
	}
}
