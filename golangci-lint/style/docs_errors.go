package style

import (
	"go/ast"
	"go/token"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// midSentenceCapital matches a capitalized word that follows a lower-case
// word in the same sentence, as Nexus does in "failed to load Nexus data".
var midSentenceCapital = regexp.MustCompile(`\b[a-z][A-Za-z0-9]*[ \t]+([A-Z][a-z]+)\b`)

// properNouns returns the capitalized words that the package's comments and
// string literals capitalize in the middle of a sentence, where only a
// proper noun is capitalized.
func properNouns(pass *analysis.Pass) map[string]bool {
	nouns := map[string]bool{}
	add := func(text string) {
		for _, match := range midSentenceCapital.FindAllStringSubmatch(text, -1) {
			nouns[match[1]] = true
		}
	}
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, group := range file.Comments {
			add(group.Text())
		}
		ast.Inspect(file, func(node ast.Node) bool {
			if literal, ok := node.(*ast.BasicLit); ok && literal.Kind == token.STRING {
				add(literal.Value)
			}
			return true
		})
	}
	return nouns
}

// capitalizedWord reports whether word is an ordinary word with a capital
// first letter. A word with another upper-case letter or a digit after the
// first, such as GitHub, SearchPrecision or HTTP, is taken for a proper noun,
// an identifier or an initialism, which Code Review Comments allows an error
// string to start with, as staticcheck's ST1005 does.
func capitalizedWord(word string) bool {
	initial, size := utf8.DecodeRuneInString(word)
	rest := word[size:]
	return unicode.IsUpper(initial) && strings.ContainsFunc(rest, unicode.IsLower) &&
		!strings.ContainsFunc(rest, func(r rune) bool { return unicode.IsUpper(r) || unicode.IsDigit(r) })
}
