package style_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type namingGooglestyleSuite struct {
	parallelsuite.Suite[*namingGooglestyleSuite]
}

func TestNamingGooglestyleRules(t *testing.T) {
	parallelsuite.Run(t, &namingGooglestyleSuite{})
}

// TestAnalyzers runs the Google style rules over the testdata packages under
// directories named after each rule. One load covers them all: a router
// analyzer runs the rule named by each testdata package’s directory.
func (s *namingGooglestyleSuite) TestAnalyzers() {
	t := s.T()
	byName := map[string]*analysis.Analyzer{}
	var facts []analysis.Fact
	var patterns []string
	for _, id := range []string{
		"name-no-get-prefix",
	} {
		a := ruletest.Analyzer(t, style.NewAnalyzers, "", id)
		byName[a.Name] = a
		facts = append(facts, a.FactTypes...)
		patterns = append(patterns, id+"/...")
	}
	router := &analysis.Analyzer{
		Name: "router",
		Doc:  "runs the rule each testdata package exercises",
		// The rules' facts, so that a rule's facts flow from a testdata
		// package to the testdata packages that import it.
		FactTypes: facts,
		Run: func(pass *analysis.Pass) (any, error) {
			path := strings.TrimSuffix(strings.TrimSuffix(pass.Pkg.Path(), ".test"), "_test")
			directory, _, _ := strings.Cut(path, "/")
			analyzer, ok := byName[rule.AnalyzerName(directory)]
			if !ok {
				return nil, nil // a package the testdata packages import
			}
			return analyzer.Run(pass)
		},
	}
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "naming"), router, patterns...)
}

const genericID = "package-generic-name"

func (s *namingGooglestyleSuite) TestGenericName() {
	t := s.T()
	ruletest.RunCasesIn(t, filepath.Join(analysistest.TestData(), "naming"), style.NewAnalyzers,
		ruletest.Case{Rule: genericID, Settings: `{"exemptPaths": ["generic/models"]}`, Patterns: []string{"generic/types", "generic/models", "generic/okay"}},
		ruletest.Case{Rule: genericID, Settings: `{"names": ["models"]}`, Patterns: []string{"generic/okay", "package-name-form/fine"}},
	)
}

func (s *namingGooglestyleSuite) TestFlags() {
	t := s.T()
	analyzer := ruletest.Analyzer(t, style.NewAnalyzers, "", genericID)
	want := map[string]string{
		"names":       "util,utils,common,helper,helpers,misc,base,types,interfaces,models",
		"exemptPaths": "",
	}
	for name, value := range want {
		if f := analyzer.Flags.Lookup(name); f == nil || f.DefValue != value {
			t.Errorf("flag %s.%s = %v, want default %q", analyzer.Name, name, f, value)
		}
	}
}

// TestMalformedExemptPath checks that a malformed exempt path glob fails
// the analyzer with an error naming the flag, rather than exempting nothing,
// and that a well-formed one does not.
func (s *namingGooglestyleSuite) TestMalformedExemptPath() {
	t := s.T()
	for value, want := range map[string]string{
		"generic/[models": `flag package_generic_name.exemptPaths: glob "generic/[models": segment "[models" is malformed`,
		"generic/models":  "",
	} {
		analyzer := ruletest.Analyzer(t, style.NewAnalyzers, "", genericID)
		if err := analyzer.Flags.Set("exemptPaths", value); err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "x.go", "package x", 0)
		if err != nil {
			t.Fatal(err)
		}
		pass := &analysis.Pass{Fset: fset, Files: []*ast.File{file}, Pkg: types.NewPackage("x", "x")}
		_, err = analyzer.Run(pass)
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != want {
			t.Errorf("exemptPaths %q: error = %q, want %q", value, got, want)
		}
	}
}
