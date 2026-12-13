package mirrors

import (
	"go/parser"
	"go/token"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/temporalio/canon/internal/rule"
)

// borrowedCatalog has a rule for each kind of mirror, and one rule that
// mirrors nothing.
func borrowedCatalog() []rule.Info {
	return []rule.Info{
		rule.Info{ID: "deprecated"}.Mirroring(rule.Mirror{Linter: "staticcheck", Check: "SA1019"}),
		rule.Info{ID: "naming"}.Mirroring(
			rule.Mirror{Linter: "staticcheck", Check: "ST1003"},
			rule.Mirror{Linter: "stylecheck", Check: "ST1003"},
		),
		rule.Info{ID: "assertion"}.Mirroring(rule.Mirror{Linter: rule.Revive, Check: "unchecked-type-assertion"}),
		rule.Info{ID: "exported"}.Mirroring(rule.Mirror{Linter: rule.Revive, Check: "exported"}),
		rule.Info{ID: "getter"}.Mirroring(rule.Mirror{Linter: "protogetter"}),
		{ID: "own"},
	}
}

// borrowedIn parses the source and returns its borrowed directives.
func borrowedIn(t *testing.T, source string) []suppression {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "f.go", source, parser.ParseComments)
	if err != nil {
		t.Fatalf("ParseFile() error = %v", err)
	}
	return borrowedDirectives(fset, file, borrowedCatalog(), positionIn(fset))
}

// span describes a borrowed range directive by its lines and rules.
type span struct {
	From, To int
	Rules    string
}

func spans(directives []suppression) []span {
	got := make([]span, 0, len(directives))
	for _, d := range directives {
		if d.Pos.File != "f.go" {
			got = append(got, span{Rules: "not borrowed from f.go"})
			continue
		}
		got = append(got, span{From: d.Pos.Line, To: d.EndLine, Rules: strings.Join(d.Rules, ",")})
	}
	return got
}

func (s *mirrorsSuite) TestBorrowedNolint() {
	t := s.T()
	got := borrowedIn(t, `package p

func f() {
	_ = 1 //nolint:protogetter // reason
	//nolint:staticcheck
	g(
		1,
	)
	_ = 2 // nolint
	_ = 3 //nolint:all
	_ = 4 //nolint:gocritic
	_ = 5 //nolint: Revive , protogetter // why
	_ = 6 // nolinty
	_ = 7 //nolint:gocritic,ALL
	_ = 8 /* nolint:stylecheck */
}

func g(int) {}
`)
	want := []span{
		{From: 4, To: 4, Rules: "getter"},
		{From: 5, To: 8, Rules: "deprecated,naming"},
		{From: 12, To: 12, Rules: "assertion,exported,getter"},
	}
	if diff := cmp.Diff(want, spans(got)); diff != "" {
		t.Errorf("BorrowedDirectives() mismatch (-want +got):\n%s", diff)
	}
}

func (s *mirrorsSuite) TestBorrowedNolintExtendsOnlyToANodeInTheSameColumn() {
	t := s.T()
	got := borrowedIn(t, `package p

func f() {
	//nolint:protogetter
		_ = g(
		1,
	)
	_ = g(
		1,
	) //nolint:protogetter
	_ = g(
		1,
	)
}

func g(int) int { return 0 }
`)
	want := []span{
		{From: 4, To: 4, Rules: "getter"},
		{From: 10, To: 10, Rules: "getter"},
	}
	if diff := cmp.Diff(want, spans(got)); diff != "" {
		t.Errorf("BorrowedDirectives() mismatch (-want +got):\n%s", diff)
	}
}

func (s *mirrorsSuite) TestBorrowedNolintDocCommentCoversTheDeclaration() {
	t := s.T()
	got := borrowedIn(t, `package p

// F does nothing.
//
//nolint:staticcheck // the reason
func F() {
	_ = 1
}
`)
	want := []span{{From: 3, To: 8, Rules: "deprecated,naming"}}
	if diff := cmp.Diff(want, spans(got)); diff != "" {
		t.Errorf("BorrowedDirectives() mismatch (-want +got):\n%s", diff)
	}
}

func (s *mirrorsSuite) TestBorrowedRevive() {
	t := s.T()
	got := borrowedIn(t, `package p

//revive:disable-next-line:unchecked-type-assertion
var a = 1
var b = 2 //revive:disable-line:exported
//revive:disable:unchecked-type-assertion,exported the reason
var c = 3
//revive:enable:exported
var d = 4
//revive:disable:unchecked-type-assertion
// revive:disable
var e = 5
//revive:enable

//revive:disable:exported
var f = 6
//revive:enable-line:exported
var g = 7
//revive:disable:cognitive-complexity
`)
	want := []span{
		{From: 4, To: 4, Rules: "assertion"},
		{From: 5, To: 5, Rules: "exported"},
		{From: 6, To: 8, Rules: "exported"},
		{From: 6, To: 13, Rules: "assertion"},
		{From: 11, To: 13, Rules: "exported"},
		{From: 15, To: 17, Rules: "exported"},
		{From: 17, To: math.MaxInt32, Rules: "exported"},
	}
	if diff := cmp.Diff(want, spans(got)); diff != "" {
		t.Errorf("BorrowedDirectives() mismatch (-want +got):\n%s", diff)
	}
}

func (s *mirrorsSuite) TestBorrowedNone() {
	t := s.T()
	got := borrowedIn(t, "package p\n\n// An ordinary comment.\nvar a = 1\n")
	if len(got) != 0 {
		t.Errorf("BorrowedDirectives() = %+v, want none", got)
	}
}

func (s *mirrorsSuite) TestBorrowedDirectivesCover() {
	t := s.T()
	directive := borrowedIn(t, "package p\n\n//nolint:protogetter\nvar a = 1\n")[0]
	finding := func(line int, rule string) flagged {
		return flagged{RuleID: rule, Pos: location{File: "f.go", Line: line}}
	}
	tests := []struct {
		name    string
		finding flagged
		want    bool
	}{
		{name: "first line", finding: finding(3, "getter"), want: true},
		{name: "last line", finding: finding(4, "getter"), want: true},
		{name: "before", finding: finding(2, "getter")},
		{name: "after", finding: finding(5, "getter")},
		{name: "other rule", finding: finding(4, "own")},
	}
	for _, test := range tests {
		s.Run(test.name, func(s *mirrorsSuite) {
			t := s.T()
			if got := directive.covers(test.finding); got != test.want {
				t.Errorf("Covers(%v) = %v, want %v", test.finding, got, test.want)
			}
		})
	}
}

// FuzzBorrowedDirectives checks that no comment makes BorrowedDirectives
// fail, and that every directive it returns covers a rule.
func FuzzBorrowedDirectives(f *testing.F) {
	f.Add("//nolint:staticcheck // why")
	f.Add("//lint:ignore SA1019 why")
	f.Add("//revive:disable:exported")
	f.Fuzz(func(t *testing.T, comment string) {
		if strings.ContainsAny(comment, "\n\r") || !strings.HasPrefix(comment, "//") {
			t.Skip()
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "f.go", "package p\n\n"+comment+"\nvar a = 1\n", parser.ParseComments)
		if err != nil {
			t.Skip()
		}
		for _, d := range borrowedDirectives(fset, file, borrowedCatalog(), positionIn(fset)) {
			if len(d.Rules) == 0 {
				t.Errorf("BorrowedDirectives(%q) returned %+v", comment, d)
			}
		}
	})
}

func (s *mirrorsSuite) TestDirectiveCovers() {
	t := s.T()
	lines := suppression{Pos: location{File: "a.go", Line: 10}, EndLine: 11, Rules: []string{"x", "y"}}
	finding := func(path string, lineNumber int, rule string) flagged {
		return flagged{RuleID: rule, Pos: location{File: path, Line: lineNumber}}
	}
	tests := []struct {
		name      string
		directive suppression
		finding   flagged
		want      bool
	}{
		{name: "first line", directive: lines, finding: finding("a.go", 10, "x"), want: true},
		{name: "last line", directive: lines, finding: finding("a.go", 11, "y"), want: true},
		{name: "after the range", directive: lines, finding: finding("a.go", 12, "x")},
		{name: "line above", directive: lines, finding: finding("a.go", 9, "x")},
		{name: "other rule", directive: lines, finding: finding("a.go", 10, "z")},
		{name: "other file", directive: lines, finding: finding("b.go", 10, "x")},
	}
	for _, test := range tests {
		s.Run(test.name, func(s *mirrorsSuite) {
			t := s.T()
			if got := test.directive.covers(test.finding); got != test.want {
				t.Errorf("Covers(%v) = %v, want %v", test.finding, got, test.want)
			}
			if got := suppressed(test.finding, []suppression{test.directive}); got != test.want {
				t.Errorf("Suppressed(%v) = %v, want %v", test.finding, got, test.want)
			}
		})
	}
	if suppressed(finding("a.go", 10, "x"), nil) {
		t.Errorf("Suppressed() with no directives = true")
	}
}

// TestBorrowedNolintProperties checks that a nolint comment naming any set of
// linters covers exactly the rules mirroring one of them. It tries every
// non-empty set of the linters the catalog mirrors and one it does not, in
// both orders.
func (s *mirrorsSuite) TestBorrowedNolintProperties() {
	t := s.T()
	catalog := borrowedCatalog()
	linters := []string{"staticcheck", "stylecheck", rule.Revive, "protogetter", "gocritic"}
	for set := 1; set < 1<<len(linters); set++ {
		var named []string
		for index, linter := range linters {
			if set&(1<<index) != 0 {
				named = append(named, linter)
			}
		}
		var want []string
		for _, entry := range catalog {
			if slices.ContainsFunc(entry.Mirrors, func(m rule.Mirror) bool { return slices.Contains(named, m.Linter) }) {
				want = append(want, entry.ID)
			}
		}
		reversed := slices.Clone(named)
		slices.Reverse(reversed)
		for _, order := range [][]string{named, reversed} {
			source := "package p\n\nvar a = 1 //nolint:" + strings.Join(order, ",") + "\n"
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "f.go", source, parser.ParseComments)
			if err != nil {
				t.Fatalf("ParseFile() error = %v", err)
			}
			var got []string
			if directives := borrowedDirectives(fset, file, catalog, positionIn(fset)); len(directives) > 0 {
				got = directives[0].Rules
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("rules for //nolint:%s mismatch (-want +got):\n%s", strings.Join(order, ","), diff)
			}
		}
	}
}
