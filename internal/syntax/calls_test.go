package syntax_test

import (
	"go/ast"
	"go/parser"
	"testing"

	"go.temporal.io/testx/parallelsuite"

	"github.com/temporalio/canon/internal/syntax"
)

type syntaxSuite struct {
	parallelsuite.Suite[*syntaxSuite]
}

func TestSyntax(t *testing.T) {
	parallelsuite.Run(t, &syntaxSuite{})
}

func (s *syntaxSuite) TestCalleeName() {
	tests := map[string]string{
		"f()":           "f",
		"x.m()":         "m",
		"(f)()":         "f",
		"a.b.c()":       "c",
		"func() {}()":   "",
		"fs[0]()":       "",
		"(x.Method)(1)": "Method",
	}
	for source, want := range tests {
		s.Run(source, func(s *syntaxSuite) {
			t := s.T()
			expression, err := parser.ParseExpr(source)
			if err != nil {
				t.Fatalf("parsing %s: %v", source, err)
			}
			call, ok := expression.(*ast.CallExpr)
			if !ok {
				t.Fatalf("%s is not a call", source)
			}
			if got := syntax.CalleeName(call); got != want {
				t.Errorf("CalleeName(%s) = %q, want %q", source, got, want)
			}
		})
	}
}
