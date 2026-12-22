package tests_test

import (
	"bytes"
	"encoding/base64"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/OpenPeeDeeP/depguard/v2"
	"github.com/goccy/go-yaml"
	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
)

type presetsSuite struct {
	parallelsuite.Suite[*presetsSuite]
}

func TestPresets(t *testing.T) {
	parallelsuite.Run(t, &presetsSuite{})
}

func (s *presetsSuite) TestFunctionalCoreDepguard() {
	data, err := os.ReadFile("../presets/functional-core.yaml")
	s.Require().NoError(err)
	rulePath, err := yaml.PathString("$.linters.golangci-lint.checks.depguard.settings.rules.functional-core")
	s.Require().NoError(err)
	var rule struct {
		ListMode string   `yaml:"list-mode"`
		Files    []string `yaml:"files"`
		Allow    []string `yaml:"allow"`
		Deny     []struct {
			Package string `yaml:"pkg"`
			Reason  string `yaml:"desc"`
		} `yaml:"deny"`
	}
	s.Require().NoError(rulePath.Read(bytes.NewReader(data), &rule))

	const root = "/work/internal/domain/service"
	for i, pattern := range rule.Files {
		rule.Files[i] = strings.ReplaceAll(pattern, "${base-path}", root)
	}
	deny := make(map[string]string, len(rule.Deny))
	for _, entry := range rule.Deny {
		deny[entry.Package] = entry.Reason
	}
	analyzer, err := depguard.NewAnalyzer(&depguard.LinterSettings{
		"functional-core": {ListMode: rule.ListMode, Files: rule.Files, Allow: rule.Allow, Deny: deny},
	})
	s.Require().NoError(err)

	for _, test := range []struct {
		file string
		want []string
	}{
		{file: "cmd/server/main.go"},
		{file: "internal/domain/order.go", want: []string{"net/http"}},
		{file: "orders/internal/domain/order.go", want: []string{"net/http"}},
		{file: "orders/internal/domain/order_test.go"},
	} {
		s.Run(test.file, func(s *presetsSuite) {
			fset := token.NewFileSet()
			const source = `package example
import (
	_ "net/http"
	_ "net/netip"
	_ "net/url"
)`
			file, err := parser.ParseFile(fset, path.Join(root, test.file), source, parser.ImportsOnly)
			s.Require().NoError(err)
			var rejected []string
			_, err = analyzer.Run(&analysis.Pass{
				Fset:  fset,
				Files: []*ast.File{file},
				Report: func(d analysis.Diagnostic) {
					for _, spec := range file.Imports {
						if spec.Pos() == d.Pos {
							rejected = append(rejected, strings.Trim(spec.Path.Value, `"`))
							return
						}
					}
					s.T().Errorf("unexpected diagnostic: %s", d.Message)
				},
			})
			s.Require().NoError(err)
			s.Require().Equal(test.want, rejected)
		})
	}
}

func (s *presetsSuite) TestDefinitions() {
	const presetsDir = "../presets"
	paths, err := fs.Glob(os.DirFS(presetsDir), "*.yaml")
	s.NoError(err)
	layers := map[string][]string{
		"default-go.yaml":      nil,
		"default.yaml":         {"./default-go.yaml"},
		"functional-core.yaml": nil,
		"strict.yaml":          {"./default.yaml"},
	}
	classSelections := map[string]map[string][]string{
		"default-go.yaml": {
			"canon/bug":    {"benchmark_loop", "error_strconv", "error_string_concat", "testify_proto_equal"},
			"canon/design": {"main_calls_run", "time_clock_injected"},
			"canon/risk":   {"atomic_functions", "context_db", "goroutine_send", "goroutine_waited", "test_paths", "test_require_setup"},
			"canon/style":  {"channel_direction", "doc_comment_sentence", "format_quote_verb", "options_field_doc", "signature_layout", "test_compare_cmp"},
		},
		"default.yaml": {
			"canon/bug": {"time_domain_mixing", "time_historical_offset", "time_skipped_duration_once"},
		},
		"functional-core.yaml": {
			"canon/design": {"core_imports", "core_no_concurrency", "core_no_context"},
		},
		"strict.yaml": {
			"canon/risk":  {"map_keys_sorted"},
			"canon/style": {"file_name_catch_all", "file_order", "file_place_helper", "file_place_method", "file_place_type", "nolint_reason", "test_table_inline"},
		},
	}
	optInSelections := map[string]map[string][]string{
		"functional-core.yaml": {
			"canon/design": {"core_no_concurrency", "core_no_context"},
		},
	}
	for presetPath := range layers {
		s.Require().Contains(paths, presetPath)
	}

	var mu sync.Mutex
	names := make(map[string]string)
	for _, presetPath := range paths {
		s.Run(filepath.Base(presetPath), func(s *presetsSuite) {
			data, err := os.ReadFile(filepath.Join(presetsDir, presetPath))
			s.NoError(err)
			var preset struct {
				Name       string        `yaml:"name"`
				Extends    []string      `yaml:"extends"`
				Sources    yaml.MapSlice `yaml:"sources"`
				Formatters yaml.MapSlice `yaml:"formatters"`
				Linters    yaml.MapSlice `yaml:"linters"`
			}
			s.Require().NoError(yaml.UnmarshalWithOptions(data, &preset, yaml.UseOrderedMap()))

			s.NotEmpty(strings.TrimSpace(preset.Name), "missing preset name")
			mu.Lock()
			previous, exists := names[preset.Name]
			if !exists {
				names[preset.Name] = presetPath
			}
			mu.Unlock()
			s.False(exists, "preset name %q also used by %s", preset.Name, previous)
			if extends, layered := layers[presetPath]; layered {
				s.Equal(extends, preset.Extends)
			}

			for _, target := range preset.Extends {
				info, err := os.Stat(filepath.Join(presetsDir, filepath.Dir(presetPath), target))
				s.NoError(err, "extends target %q", target)
				s.True(info.Mode().IsRegular(), "extends target %q is not a regular file", target)
			}

			s.requireSortedKeys("sources", preset.Sources)
			s.requireSortedKeys("formatters", preset.Formatters)
			s.requireSortedKeys("linters", preset.Linters)
			formatters, _ := preset.Formatters.ToMap()["golangci-lint"].(yaml.MapSlice)
			s.requireSortedKeys("formatters.golangci-lint", formatters)
			golangci, _ := preset.Linters.ToMap()["golangci-lint"].(yaml.MapSlice)
			checks, _ := golangci.ToMap()["checks"].(yaml.MapSlice)
			s.requireSortedKeys("linters.golangci-lint.checks", checks)
			sources := preset.Sources.ToMap()
			if presetPath == "default-go.yaml" {
				s.requireDefaultGoRemaps(sources, checks.ToMap())
			}
			selected := make(map[string][]string)
			var offers map[string][]string
			expected, trackSelections := classSelections[presetPath]
			for _, check := range checks {
				key := check.Key.(string)
				alias, relative, custom := strings.Cut(key, "/")
				if !custom || check.Value == false {
					continue
				}
				if remap, ok := sources[alias].(yaml.MapSlice); ok {
					s.requireSourceRemap(key, remap, check.Value)
					continue
				}
				source, ok := sources[alias].(string)
				s.Require().True(ok && source != "", "missing source %q for %s", alias, key)
				s.requirePackageAnalyzers(key, source, relative, check.Value)
				if trackSelections && alias == "canon" {
					mapping, ok := check.Value.(yaml.MapSlice)
					s.Require().True(ok, "%s must list analyzer selections", key)
					analyzers, ok := mapping.ToMap()["analyzers"].(yaml.MapSlice)
					s.Require().True(ok, "%s must define an analyzers mapping", key)
					selected[key] = make([]string, 0, len(analyzers))
					for _, analyzer := range analyzers {
						name := analyzer.Key.(string)
						selected[key] = append(selected[key], name)
						if analyzer.Value == "opt-in" {
							if offers == nil {
								offers = make(map[string][]string)
							}
							offers[key] = append(offers[key], name)
							continue
						}
						s.Require().True(enabledWithoutSettings(analyzer.Value), "%s must enable %s with default settings, optionally excluding files", key, name)
					}
				}
			}
			if trackSelections {
				s.Require().Equal(expected, selected, "preset class selections")
				s.Require().Equal(optInSelections[presetPath], offers, "preset opt-in offers")
			}
		})
	}
}

func (s *presetsSuite) requireDefaultGoRemaps(sources, checks map[any]any) {
	s.T().Helper()
	checked := make(map[string]bool)
	for name := range checks {
		key := name.(string)
		alias, subpath, hasSlash := strings.Cut(key, "/")
		if _, remapped := sources[alias].(yaml.MapSlice); !remapped {
			continue
		}
		s.Require().True(hasSlash && subpath != "" && path.Clean(subpath) == subpath &&
			!path.IsAbs(subpath) && subpath != ".." && !strings.HasPrefix(subpath, "../"),
			"%q must select an analyzer package with %s/. or %s/<subpath>", key, alias, alias)
		s.Require().NotEqual("golangci", subpath,
			"%q selects the golangci-lint plugin wrapper, which exports BuildAnalyzers. Use %s/. for the module root or select a subpackage that exports Analyzer or Analyzers.", key, alias)
		checked[alias] = true
	}
	for alias, source := range sources {
		if _, remapped := source.(yaml.MapSlice); remapped {
			s.Require().Contains(checked, alias, "source remap %q needs a check that selects an analyzer package", alias)
		}
	}

	for _, entry := range []struct {
		alias     string
		selection any
		module    string
		from      string
	}{
		{
			alias:     "failpointlint",
			selection: true,
			module:    "go.temporal.io/testx/failpointlint",
			from:      "github.com/temporalio/temporal/common/testx/failpointlint@v0.0.0-20261218214335-c9c5a290e021#h1:pA1BEKrZuXKYMIYw1q0qYZklvL/0bXPtEvz12ssmeuE=",
		},
		{
			alias: "parallelsuitelint",
			selection: yaml.MapSlice{
				{Key: "requires-module", Value: "go.temporal.io/testx"},
				{Key: "state", Value: "opt-in"},
			},
			module: "go.temporal.io/testx/parallelsuitelint",
			from:   "github.com/temporalio/temporal/common/testx/parallelsuitelint@v0.0.0-20261218214335-c9c5a290e021#h1:Aqz1BKtHdawIZFiFqkYXWqS9XfD9B2X6gCvrHNWbJfY=",
		},
	} {
		key := entry.alias + "/."
		want := yaml.MapSlice{
			{Key: "analyzers", Value: yaml.MapSlice{{Key: entry.alias, Value: entry.selection}}},
		}
		s.Require().Equal(want, checks[key], "%s preset selection", key)
		remap, ok := sources[entry.alias].(yaml.MapSlice)
		s.Require().True(ok, "%s needs a source remap", key)
		s.Require().Equal(map[any]any{"module": entry.module, "from": entry.from}, remap.ToMap(), "%s source pin", key)
	}
}

// requireSourceRemap checks the source pin and package selection. Onelint
// fetches remapped sources and validates their analyzer exports.
func (s *presetsSuite) requireSourceRemap(key string, remap yaml.MapSlice, value any) {
	s.T().Helper()
	source := remap.ToMap()
	s.Require().Len(source, 2, "%s source remap", key)
	module, ok := source["module"].(string)
	s.Require().True(ok && module != "", "%s needs a declared module path", key)
	from, ok := source["from"].(string)
	s.Require().True(ok, "%s needs a fetch pin", key)
	fetchPath, pin, ok := strings.Cut(from, "@")
	s.Require().True(ok && fetchPath != "", "%s needs a fetch module path", key)
	s.Require().NotEqual(module, fetchPath, "%s must remap the fetch path", key)
	version, hash, ok := strings.Cut(pin, "#h1:")
	s.Require().True(ok && strings.HasPrefix(version, "v"), "%s needs a version and module hash", key)
	digest, err := base64.StdEncoding.DecodeString(hash)
	s.Require().NoError(err, "%s module hash", key)
	s.Require().Len(digest, 32, "%s module hash", key)
	if selection, ok := value.(yaml.MapSlice); ok {
		analyzers, ok := selection.ToMap()["analyzers"].(yaml.MapSlice)
		s.Require().True(ok, "%s must define an analyzers mapping", key)
		s.Require().NotEmpty(analyzers, "%s must list analyzer selections", key)
		s.requireSortedKeys(key+".analyzers", analyzers)
		return
	}
	s.Require().Contains([]any{true, "opt-in"}, value, "%s package selection", key)
}

func (s *presetsSuite) requireSortedKeys(section string, mapping yaml.MapSlice) {
	s.T().Helper()
	keys := make([]string, 0, len(mapping))
	for _, item := range mapping {
		key, ok := item.Key.(string)
		s.Require().True(ok, "%s has a non-string key %v", section, item.Key)
		keys = append(keys, key)
	}
	s.Require().IsIncreasing(keys, "%s keys must be alphabetical", section)
}

func (s *presetsSuite) requirePackageAnalyzers(key, source, relative string, value any) {
	s.T().Helper()
	inventory, err := discoveredAnalyzers()
	s.Require().NoError(err)
	module, pin, _ := strings.Cut(source, "@")
	// The pin carries the module hash after the version.
	pin, _, _ = strings.Cut(pin, "#")
	if module == canonModulePath {
		relative = path.Join("linters", "golangci-lint", relative)
	} else {
		version := inventory.Versions[module]
		s.Require().NotEmpty(version, "%s has no enumerated version for %s", key, module)
		s.Require().Equal(version, pin, "%s must use the enumerated version of %s", key, module)
	}
	pkg := path.Join(module, relative)
	check, mapping := value.(yaml.MapSlice)
	if !mapping || check.ToMap()["analyzers"] == nil {
		// The shorthand puts the value on the package key: true, false, opt-in,
		// or an object of settings. It is for a package that exports one analyzer.
		if text, isText := value.(string); isText {
			s.Require().Equal("opt-in", text, "%s: the only string value is opt-in", key)
		}
		s.Require().Len(inventory.ByPackage[pkg], 1, "%s uses the single-analyzer shorthand, but %s does not export exactly one analyzer", key, pkg)
		return
	}
	analyzers, ok := check.ToMap()["analyzers"].(yaml.MapSlice)
	s.Require().True(ok, "%s must define an analyzers mapping", key)
	s.requireSortedKeys(key+".analyzers", analyzers)
	for _, entry := range analyzers {
		if entry.Value == false {
			continue
		}
		name := entry.Key.(string)
		exported := false
		for _, analyzer := range inventory.ByPackage[pkg] {
			if analyzer.Name == name {
				exported = true
				break
			}
		}
		s.Require().True(exported, "%s does not export analyzer %q", pkg, name)
	}
}

// enabledWithoutSettings reports whether an analyzer entry is true or a
// mapping whose only key is exclude, so a preset may leave files out of a rule.
func enabledWithoutSettings(value any) bool {
	if value == true {
		return true
	}
	mapping, ok := value.(yaml.MapSlice)
	return ok && len(mapping) == 1 && mapping[0].Key == "exclude"
}
