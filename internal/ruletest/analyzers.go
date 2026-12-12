package ruletest

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/internal/rule"
)

// docSeparator separates the parts of an analyzer's Doc.
const docSeparator = "\n\n"

// Build builds a fresh copy of a rule package's analyzers, whose flags a
// test may set without changing the package's Analyzers.
type Build func() []*analysis.Analyzer

// find returns the analyzer that implements ruleID.
func find(t Reporter, analyzers []*analysis.Analyzer, ruleID string) *analysis.Analyzer {
	t.Helper()
	for _, analyzer := range analyzers {
		if analyzer.Name == rule.AnalyzerName(ruleID) {
			return analyzer
		}
	}
	t.Fatalf("no analyzer for %s", ruleID)
	return nil
}

// jsonFlag is a flag that holds JSON.
type jsonFlag interface{ IsJSON() bool }

// flagValues returns the flag values that settings, a JSON object of a rule's
// settings, give the analyzer: a string, number or boolean as its text, a
// list of them joined with commas, as a configuration file's list is, and
// any other value, or any value of a flag that holds JSON, as JSON.
func flagValues(analyzer *analysis.Analyzer, settings string) (map[string]string, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(settings), &fields); err != nil {
		return nil, fmt.Errorf("settings %s: %w", settings, err)
	}
	flags := make(map[string]string, len(fields))
	for name, raw := range fields {
		f := analyzer.Flags.Lookup(name)
		if f == nil {
			return nil, fmt.Errorf("analyzer %s has no flag %q", analyzer.Name, name)
		}
		if j, ok := f.Value.(jsonFlag); ok && j.IsJSON() {
			flags[name] = string(raw)
			continue
		}
		text, err := flagText(raw)
		if err != nil {
			flags[name] = string(raw)
			continue
		}
		flags[name] = text
	}
	return flags, nil
}

// flagText returns the text of a scalar or of a list of scalars.
func flagText(raw json.RawMessage) (string, error) {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", err
	}
	scalar := func(v any) (string, error) {
		switch v := v.(type) {
		case string:
			return v, nil
		case float64, bool:
			return fmt.Sprint(v), nil
		}
		return "", fmt.Errorf("not a scalar: %v", v)
	}
	if list, ok := value.([]any); ok {
		parts := make([]string, 0, len(list))
		for _, element := range list {
			text, err := scalar(element)
			if err != nil {
				return "", err
			}
			parts = append(parts, text)
		}
		return strings.Join(parts, ","), nil
	}
	return scalar(value)
}

// Analyzer builds the analyzers, sets ruleID's flags from settings, a JSON
// object or "" for the defaults, and returns ruleID's analyzer.
func Analyzer(t Reporter, build Build, settings, ruleID string) *analysis.Analyzer {
	t.Helper()
	analyzer := find(t, build(), ruleID)
	if settings == "" {
		return analyzer
	}
	flags, err := flagValues(analyzer, settings)
	if err != nil {
		t.Fatalf("%v", err)
	}
	names := make([]string, 0, len(flags))
	for name := range flags {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		if err := analyzer.Flags.Set(name, flags[name]); err != nil {
			t.Fatalf("setting flag %s.%s: %v", analyzer.Name, name, err)
		}
	}
	return analyzer
}

// Case is one run of a rule's analyzer over testdata packages.
type Case struct {
	// Rule is the rule's ID.
	Rule string
	// Settings are the rule's settings, a JSON object, or "" for the
	// defaults.
	Settings string
	// Patterns name the testdata packages to analyze.
	Patterns []string
}

// RunCases runs each case's analyzer with analysistest over the testdata of
// the test's package, each in a parallel subtest named after the rule.
// analysistest also checks expected facts, at the cost of loading the
// testdata once per case.
func RunCases(t *testing.T, build Build, cases ...Case) {
	t.Helper()
	RunCasesIn(t, analysistest.TestData(), build, cases...)
}

// RunCasesIn runs the cases with the fixture GOPATH at dir.
func RunCasesIn(t *testing.T, dir string, build Build, cases ...Case) {
	t.Helper()
	for _, test := range cases {
		t.Run(test.Rule, func(t *testing.T) {
			t.Parallel()
			analysistest.Run(t, dir, Analyzer(t, build, test.Settings, test.Rule), test.Patterns...)
		})
	}
}

// RunCasesOnce is [RunCases] for analyzers whose testdata expects
// diagnostics but no facts. It loads the testdata of every case once, and
// the patterns must name packages, not wildcards.
func RunCasesOnce(t *testing.T, build Build, cases ...Case) {
	t.Helper()
	RunCasesOnceIn(t, analysistest.TestData(), build, cases...)
}

// RunCasesOnceIn runs the cases with the fixture GOPATH at dir, loading it once.
func RunCasesOnceIn(t *testing.T, dir string, build Build, cases ...Case) {
	t.Helper()
	paths := make([]string, 0, len(cases))
	for _, test := range cases {
		paths = append(paths, test.Patterns...)
	}
	loaded := Load(t, Environment(os.Environ()), dir, paths...)
	for _, test := range cases {
		t.Run(test.Rule, func(t *testing.T) {
			t.Parallel()
			Run(t, loaded, Analyzer(t, build, test.Settings, test.Rule), test.Patterns...)
		})
	}
}

// CheckMetadata checks that the analyzers match the package catalog in
// name and order. Each rule belongs to family and its documentation gives
// its summary, class and source.
func CheckMetadata(t Reporter, family string, rules []rule.Info, analyzers []*analysis.Analyzer) {
	t.Helper()
	if err := analysis.Validate(analyzers); err != nil {
		t.Errorf("analysis.Validate: %v", err)
	}
	if got, want := len(analyzers), len(rules); got != want {
		t.Fatalf("%d analyzers, want %d", got, want)
	}
	for index, entry := range rules {
		checkRuleMetadata(t, entry)
		if entry.Family != family {
			t.Errorf("rule %s family = %q, want %q", entry.ID, entry.Family, family)
		}
		analyzer := analyzers[index]
		if want := rule.AnalyzerName(entry.ID); analyzer.Name != want {
			t.Errorf("analyzer %d name = %q, want %q", index, analyzer.Name, want)
		}
		if !strings.HasPrefix(analyzer.Doc, entry.Summary+docSeparator) {
			t.Errorf("analyzer %s doc %q does not start with the summary", analyzer.Name, analyzer.Doc)
		}
		if entry.Source == "" || !strings.HasSuffix(analyzer.Doc, docSeparator+"Class: "+string(entry.Class)+".\nSource: "+entry.Source+".") {
			t.Errorf("analyzer %s doc lacks its class and source", analyzer.Name)
		}
	}
}

// Message returns the diagnostic text used by fixtures that check exact text.
func Message(diagnostic analysis.Diagnostic) string {
	if class, message, ok := strings.Cut(diagnostic.Message, "] "); ok && strings.HasPrefix(class, "[") && rule.Class(class[1:]).Valid() {
		return message
	}
	return diagnostic.Message
}

// checkRuleMetadata checks that a rule has a valid class and family.
func checkRuleMetadata(t Reporter, entry rule.Info) {
	t.Helper()
	if !entry.Class.Valid() {
		t.Errorf("rule %s has invalid class %q", entry.ID, entry.Class)
	}
	switch entry.Family {
	case "concurrency", "testing", "api", "errors", "idioms", "http", "layering",
		"proto", "docs", "context", "options", "time", "naming", "program",
		"logging", "security", "build":
	default:
		t.Errorf("rule %s has invalid family %q", entry.ID, entry.Family)
	}
}
