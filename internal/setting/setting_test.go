package setting_test

import (
	"errors"
	"flag"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/setting"
)

type layer struct {
	Name  string   `json:"name"`
	Paths []string `json:"paths"`
}

type glob string

type settings struct {
	Name     string   `json:"name"`
	Names    []string `json:"names"`
	Globs    []glob   `json:"globs"`
	Layers   []layer  `json:"layers"`
	internal string
	Skipped  string `json:"-"`
}

func defaults() settings {
	return settings{
		Name: "run", Names: []string{"a", "b"},
		Layers:   []layer{{Name: "app", Paths: []string{"app/**"}}},
		internal: "kept, as it has no flag",
	}
}

func newAnalyzer() *analysis.Analyzer {
	return &analysis.Analyzer{Name: "rule", Doc: "rule"}
}

type settingSuite struct {
	parallelsuite.Suite[*settingSuite]
}

func TestSetting(t *testing.T) {
	parallelsuite.Run(t, &settingSuite{})
}

func (suite *settingSuite) TestDefaults() {
	t := suite.T()
	a := newAnalyzer()
	s := setting.Plain(a, defaults())
	got, err := s.Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if diff := cmp.Diff(defaults(), got, cmp.AllowUnexported(settings{})); diff != "" {
		t.Errorf("Get() mismatch (-want +got):\n%s", diff)
	}
	texts, usages := map[string]string{}, map[string]string{}
	a.Flags.VisitAll(func(f *flag.Flag) { texts[f.Name], usages[f.Name] = f.DefValue, f.Usage })
	want := map[string]string{"name": "run", "names": "a,b", "globs": "", "layers": `[{"name":"app","paths":["app/**"]}]`}
	if diff := cmp.Diff(want, texts); diff != "" {
		t.Errorf("flag defaults mismatch (-want +got):\n%s", diff)
	}
	wantUsages := map[string]string{"name": "text", "names": "comma-separated list", "globs": "comma-separated list", "layers": "JSON"}
	if diff := cmp.Diff(wantUsages, usages); diff != "" {
		t.Errorf("flag usages mismatch (-want +got):\n%s", diff)
	}
}

func (suite *settingSuite) TestSetFlags() {
	t := suite.T()
	a := newAnalyzer()
	s := setting.Plain(a, defaults())
	for name, value := range map[string]string{
		"name": "main", "names": "", "globs": " x/** , y,", "layers": `[{"name": "core", "paths": ["core"]}]`,
	} {
		if err := a.Flags.Set(name, value); err != nil {
			t.Fatalf("Set(%s) error = %v", name, err)
		}
	}
	got, err := s.Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	want := settings{
		Name: "main", Names: []string{}, Globs: []glob{"x/**", "y"},
		Layers:   []layer{{Name: "core", Paths: []string{"core"}}},
		internal: "kept, as it has no flag",
	}
	if diff := cmp.Diff(want, got, cmp.AllowUnexported(settings{})); diff != "" {
		t.Errorf("Get() mismatch (-want +got):\n%s", diff)
	}
	if err := a.Flags.Set("name", "other"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get(); got.Name != "other" {
		t.Errorf("after setting name again, Name = %q, want other", got.Name)
	}
}

func (suite *settingSuite) TestInvalidJSON() {
	for name, value := range map[string]string{
		"unknown field": `[{"name": "a", "other": 1}]`,
		"two values":    `[] []`,
		"yaml list":     "[map[name:app]]",
	} {
		suite.Run(name, func(suite *settingSuite) {
			t := suite.T()
			a := newAnalyzer()
			s := setting.Plain(a, defaults())
			if err := a.Flags.Set("layers", value); err != nil {
				t.Fatal(err)
			}
			_, err := s.Get()
			if err == nil || !strings.HasPrefix(err.Error(), "flag rule.layers: not valid JSON") {
				t.Errorf("Get() error = %v, want an error naming flag rule.layers", err)
			}
			if !strings.HasSuffix(err.Error(), `; the value must be a string holding JSON, such as rule.layers: '[{"name":"app","paths":["app/**"]}]'`) {
				t.Errorf("Get() error = %v, want it to show the default as JSON", err)
			}
		})
	}
}

func (suite *settingSuite) TestTrailingJSON() {
	for _, test := range []struct {
		name, flag, value string
	}{
		{"closing bracket", "layers", `[{"name":"core","paths":["core/**"]}]]`},
		{"closing brace", "weights", `{"a":1}}`},
		{"trailing text", "layers", `[{"name":"core","paths":["core/**"]}] x`},
		{"second object", "weights", `{"a":1}{"a":2}`},
	} {
		suite.Run(test.name, func(suite *settingSuite) {
			a := newAnalyzer()
			s := setting.Plain(a, struct {
				Layers  []layer        `json:"layers"`
				Weights map[string]int `json:"weights"`
			}{})
			suite.Require().NoError(a.Flags.Set(test.flag, test.value))
			_, err := s.Get()
			suite.Require().ErrorContains(err, "flag rule."+test.flag+": not valid JSON: text after the value")
		})
	}
}

func (suite *settingSuite) TestSeveralBadFlags() {
	t := suite.T()
	type twoLists struct {
		B []layer `json:"b"`
		A []layer `json:"a"`
	}
	for range 20 {
		a := newAnalyzer()
		s := setting.Plain(a, twoLists{})
		for _, name := range []string{"b", "a"} {
			if err := a.Flags.Set(name, "x"); err != nil {
				t.Fatal(err)
			}
		}
		_, err := s.Get()
		if err == nil || !strings.HasPrefix(err.Error(), "flag rule.a: ") || !strings.Contains(err.Error(), "\nflag rule.b: ") {
			t.Fatalf("Get() error = %v, want rule.a then rule.b", err)
		}
	}
}

func (suite *settingSuite) TestBindOnly() {
	t := suite.T()
	a := newAnalyzer()
	s := setting.BindOnly(a, defaults(), func(v settings) string { return v.Name + "/" + strings.Join(v.Names, ",") }, "name")
	var names []string
	a.Flags.VisitAll(func(f *flag.Flag) { names = append(names, f.Name) })
	if diff := cmp.Diff([]string{"name"}, names); diff != "" {
		t.Errorf("flags mismatch (-want +got):\n%s", diff)
	}
	if err := a.Flags.Set("name", "x"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Get(); err != nil || got != "x/a,b" {
		t.Errorf("Get() = %q, %v; want the prepared x/a,b", got, err)
	}
	defer func() {
		if recover() == nil {
			t.Errorf("BindOnly with an unknown field did not panic")
		}
	}()
	setting.BindOnly(newAnalyzer(), defaults(), func(v settings) settings { return v }, "absent")
}

func (suite *settingSuite) TestRun() {
	t := suite.T()
	a := newAnalyzer()
	s := setting.Plain(a, defaults())
	var seen string
	run := setting.Run(s, func(_ *analysis.Pass, v settings) { seen = v.Name })
	if _, err := run(nil); err != nil || seen != "run" {
		t.Errorf("run() = %v, saw Name %q, want no error and run", err, seen)
	}
	if err := a.Flags.Set("layers", "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(nil); err == nil {
		t.Errorf("run() with an invalid flag: no error")
	}
}

func (suite *settingSuite) TestBadDefaults() {
	for name, defaults := range map[string]any{
		"not a struct": 1,
		"comma in list": struct {
			Names []string `json:"names"`
		}{Names: []string{"a,b"}},
		"unmarshallable": struct {
			F func() `json:"f"`
		}{},
	} {
		suite.Run(name, func(suite *settingSuite) {
			t := suite.T()
			defer func() {
				if recover() == nil {
					t.Errorf("Plain() with defaults %v did not panic", defaults)
				}
			}()
			setting.Plain(newAnalyzer(), defaults)
		})
	}
}

func (suite *settingSuite) TestValidated() {
	t := suite.T()
	check := func(v settings) error {
		switch v.Name {
		case "bad":
			return setting.Invalid("name", errors.New("is bad"))
		case "worse":
			return errors.New("all wrong")
		}
		return nil
	}
	for value, want := range map[string]string{
		"good":  "",
		"bad":   "flag rule.name: is bad",
		"worse": "settings of rule: all wrong",
	} {
		a := newAnalyzer()
		s := setting.Validated(a, defaults(), check)
		if err := a.Flags.Set("name", value); err != nil {
			t.Fatal(err)
		}
		_, err := s.Get()
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != want {
			t.Errorf("Get() with name %q error = %q, want %q", value, got, want)
		}
	}
}
