package syntax_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/temporalio/canon/internal/syntax"
	"go.temporal.io/testx/parallelsuite"
)

type cheneySuite struct {
	parallelsuite.Suite[*cheneySuite]
}

func TestCheneySplitWords(t *testing.T) {
	parallelsuite.Run(t, &cheneySuite{})
}

func (s *cheneySuite) TestSplitWords() {
	t := s.T()
	tests := map[string][]string{
		"":                 nil,
		"x":                {"x"},
		"parseHTTPRequest": {"parse", "http", "request"},
		"ID":               {"id"},
		"userID":           {"user", "id"},
		"snake_case_name":  {"snake", "case", "name"},
		"v2Name":           {"v", "name"},
		"_leading":         {"leading"},
		"trailing_":        {"trailing"},
		"HTTPServer":       {"http", "server"},
	}
	for name, want := range tests {
		if diff := cmp.Diff(want, syntax.SplitWords(name)); diff != "" {
			t.Errorf("splitWords(%q) mismatch (-want +got):\n%s", name, diff)
		}
	}
}
