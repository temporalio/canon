package rulesurvey

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

type finding struct {
	Repo    string `json:"repo"`
	Module  string `json:"module"`
	Rule    string `json:"rule"`
	Package string `json:"package"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
	Message string `json:"message"`
}

type failure struct {
	Repo    string `json:"repo"`
	Module  string `json:"module"`
	Kind    string `json:"kind"`
	Rule    string `json:"rule,omitempty"`
	Package string `json:"package,omitempty"`
	Error   string `json:"error"`
}

type packageCounts struct {
	Analyzed int `json:"packages_analyzed"`
	Failed   int `json:"packages_failed_to_load"`
}

type scanConfig struct {
	root, module, label, tags string
	redact                    []string
	patterns                  []string
}

func (c scanConfig) redactor() *strings.Replacer {
	pairs := []string{c.root + string(os.PathSeparator), "", c.root, "."}
	for _, name := range c.redact {
		if name != "" {
			pairs = append(pairs, name, c.label)
		}
	}
	return strings.NewReplacer(pairs...)
}

type analyzerPanic struct{ value any }

func (p analyzerPanic) Error() string { return fmt.Sprintf("panic: %v", p.value) }

func protectAnalyzers(analyzers []*analysis.Analyzer) func() {
	runs := make(map[*analysis.Analyzer]func(*analysis.Pass) (any, error))
	var protect func(*analysis.Analyzer)
	protect = func(a *analysis.Analyzer) {
		if _, seen := runs[a]; seen {
			return
		}
		run := a.Run
		runs[a] = run
		a.Run = func(pass *analysis.Pass) (result any, err error) {
			defer func() {
				if value := recover(); value != nil {
					err = analyzerPanic{value}
				}
			}()
			return run(pass)
		}
		for _, dependency := range a.Requires {
			protect(dependency)
		}
	}
	for _, a := range analyzers {
		protect(a)
	}
	return func() {
		for a, run := range runs {
			a.Run = run
		}
	}
}

func scanModule(ctx context.Context, c scanConfig, analyzers []*analysis.Analyzer, report func(finding) error, fail func(failure) error) (packageCounts, error) {
	redact := c.redactor()
	emitError := func(kind, rule, pkg, message string) error {
		return fail(failure{c.label, c.module, kind, rule, redact.Replace(pkg), redact.Replace(message)})
	}
	targets, counts, err := loadTargets(ctx, c, emitError)
	if err != nil || targets == nil {
		return counts, err
	}
	restore := protectAnalyzers(analyzers)
	defer restore()
	graph, err := checker.Analyze(analyzers, targets, &checker.Options{Sequential: true})
	if err != nil {
		return counts, fmt.Errorf("run checker: %w", err)
	}
	return counts, reportFindings(c, graph, redact, report, emitError)
}

func loadTargets(ctx context.Context, c scanConfig, emitError func(kind, rule, pkg, message string) error) ([]*packages.Package, packageCounts, error) {
	var counts packageCounts
	cfg := &packages.Config{
		Context: ctx, Dir: filepath.Join(c.root, c.module), Tests: true,
		Mode: packages.LoadAllSyntax | packages.NeedModule, BuildFlags: []string{"-p=6"},
	}
	if c.tags != "" {
		cfg.BuildFlags = append(cfg.BuildFlags, "-tags="+c.tags)
	}
	patterns := c.patterns
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		return nil, counts, emitError("load", "", "", err.Error())
	}
	if len(pkgs) == 0 {
		return nil, counts, emitError("load", "", "", "go list "+strings.Join(patterns, " ")+" matched no packages")
	}
	targets := make([]*packages.Package, 0, len(pkgs))
	for _, pkg := range pkgs {
		if syntheticTestMain(pkg, c.root) {
			continue
		}
		if !pkg.IllTyped && len(pkg.Errors) == 0 && pkg.Types != nil {
			targets = append(targets, pkg)
			continue
		}
		counts.Failed++
		if len(pkg.Errors) == 0 {
			if err := emitError("load", "", pkg.ID, "package or dependency could not be type-checked"); err != nil {
				return nil, counts, err
			}
		}
	}
	var loadErr error
	packages.Visit(pkgs, func(pkg *packages.Package) bool {
		for _, problem := range pkg.Errors {
			loadErr = errors.Join(loadErr, emitError("load", "", pkg.ID, problem.Error()))
		}
		return loadErr == nil
	}, nil)
	if loadErr != nil {
		return nil, counts, loadErr
	}
	counts.Analyzed = len(targets)
	return targets, counts, nil
}

func reportFindings(c scanConfig, graph *checker.Graph, redact *strings.Replacer, report func(finding) error, emitError func(kind, rule, pkg, message string) error) error {
	generated := make(map[string]bool)
	seen := make(map[finding]struct{})
	for action := range graph.All() {
		if action.Err != nil {
			if err := emitError(actionErrorKind(action), action.Analyzer.Name, action.Package.ID, action.Err.Error()); err != nil {
				return err
			}
		}
		if !action.IsRoot {
			continue
		}
		for _, d := range action.Diagnostics {
			position, file, keep := diagnosticPosition(c.root, action.Package.Fset, d.Pos)
			if !keep {
				continue
			}
			skip, err := generatedFile(c.root, file, generated)
			if err != nil {
				return err
			}
			if skip {
				continue
			}
			f := finding{c.label, c.module, action.Analyzer.Name, redact.Replace(action.Package.PkgPath), file, position.Line, position.Column, redact.Replace(d.Message)}
			if _, duplicate := seen[f]; duplicate {
				continue
			}
			seen[f] = struct{}{}
			if err := report(f); err != nil {
				return err
			}
		}
	}
	return nil
}

func actionErrorKind(action *checker.Action) string {
	for _, dep := range action.Deps {
		if dep.Err != nil {
			return "prerequisite"
		}
	}
	if _, ok := errors.AsType[analyzerPanic](action.Err); ok {
		return "panic"
	}
	return "analyzer"
}

func diagnosticPosition(root string, files *token.FileSet, pos token.Pos) (token.Position, string, bool) {
	position := files.PositionFor(pos, false)
	file, inside := repoFile(root, position.Filename)
	if inside || !position.IsValid() {
		return position, file, true
	}
	position = files.PositionFor(pos, true)
	file, inside = repoFile(root, position.Filename)
	return position, file, inside
}

func generatedFile(root, file string, cache map[string]bool) (bool, error) {
	if file == "" {
		return false, nil
	}
	if generated, ok := cache[file]; ok {
		return generated, nil
	}
	source, err := os.ReadFile(filepath.Join(root, file))
	if err != nil {
		return false, fmt.Errorf("read diagnostic source %s: %w", file, err)
	}
	generated := isGenerated(source)
	cache[file] = generated
	return generated, nil
}

func syntheticTestMain(pkg *packages.Package, root string) bool {
	if pkg.Name != "main" || !strings.HasSuffix(pkg.ID, ".test") {
		return false
	}
	for _, name := range pkg.GoFiles {
		if _, inside := repoFile(root, name); inside {
			return false
		}
	}
	return true
}

func repoFile(root, path string) (string, bool) {
	if !filepath.IsAbs(path) {
		return "", false
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(rel) || rel == "." {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

func isGenerated(source []byte) bool {
	file, _ := parser.ParseFile(token.NewFileSet(), "source.go", source, parser.PackageClauseOnly|parser.ParseComments)
	return file != nil && ast.IsGenerated(file)
}

func countGoLines(root string) (int, error) {
	count := 0
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			name := entry.Name()
			if path != root && (name == ".git" || name == "vendor" || name == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() || filepath.Ext(path) != ".go" {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !isGenerated(source) {
			count += bytes.Count(source, []byte{'\n'})
			if len(source) > 0 && source[len(source)-1] != '\n' {
				count++
			}
		}
		return nil
	})
	return count, err
}
