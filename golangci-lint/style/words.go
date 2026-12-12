package style

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// comments returns the file's comments, without their markers, skipping
// directives such as //go:build, which have no space after the slashes.
func comments(file *ast.File) []syntax.Text {
	var texts []syntax.Text
	for _, group := range file.Comments {
		for _, comment := range group.List {
			body, line := strings.CutPrefix(comment.Text, docsLineComment)
			if line && !strings.HasPrefix(body, " ") && body != "" {
				continue
			}
			if !line {
				body = strings.TrimSuffix(strings.TrimPrefix(comment.Text, "/*"), "*/")
			}
			texts = append(texts, syntax.Text{Pos: comment.Pos(), Value: body})
		}
	}
	return texts
}

func markerComments() *analysis.Analyzer {
	markers := map[string]bool{"XXX": true, "HACK": true, "BUG": true}
	return syntax.NewAnalyzer(syntax.RuleInfo(catalog(), markerCommentsID), `Flags comment lines that start with the upper-case marker words XXX, HACK
or BUG, alone or followed by a colon or a parenthesized name, as go/doc and
godox read markers. A marker word later in a line is prose, such as a
placeholder in "XXX is unique", and is not flagged. Use TODO with a ticket,
CONSIDER, or FIXME instead.`, func(pass *analysis.Pass) (any, error) {
		for _, file := range syntax.Handwritten(pass.Files) {
			for _, comment := range comments(file) {
				for line := range strings.SplitSeq(comment.Value, newline) {
					words := strings.Fields(line)
					if len(words) == 0 {
						continue
					}
					word, _, _ := strings.Cut(words[0], "(")
					word, _, _ = strings.Cut(word, colon)
					if markers[word] {
						pass.Reportf(comment.Pos, "%s marker in comment", word)
					}
				}
			}
		}
		return nil, nil
	})
}

// lineComment starts a line comment.
const docsLineComment = "//"

// colon separates a marker from the rest of its comment.
const colon = ":"
