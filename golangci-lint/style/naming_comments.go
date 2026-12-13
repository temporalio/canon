package style

import (
	"go/ast"
	"go/token"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// longVarCommentDetail explains what idLongVarComment flags.
const longVarCommentDetail = "Flags var declarations and := assignments whose comment is one line holding one noun phrase of at most " +
	"six words that completes the variable's name, as Cheney's (after Kate Gregory) \"// registry of SQL drivers\" " +
	"does for var registry: " +
	"an optional article, a head made only of words of the name, of or for, and a qualifier with a word the name lacks. The qualifier belongs in the name (sqlDrivers), and the comment then goes. " +
	"The comment must also say everything the name says: a name with a word the comment lacks, comparing stems " +
	"(batching and batcher, users and user) and letting two adjacent words of the name match one word of the " +
	"comment (call and back for callback), " +
	"such as callBackRangeStartTime under \"start time for callback request\", says something the comment does not, so no better name is hiding in it. " +
	"A comment that says anything else, such as why the variable exists, how it is used or what its value means, describes its contents as Cheney asks and is not flagged, however long it is. " +
	"Exported package-level variables are not flagged: their doc comments document API, which Cheney asks of every exported name."

// namePhrase matches a comment that is one noun phrase qualifying a head
// noun with "of" or "for", as "registry of SQL drivers" does: an optional
// article, the head, the preposition and the qualifier, with nothing after
// it but a full stop.
var namePhrase = regexp.MustCompile(`^(?i:(?:a|an|the)\s+)?([A-Za-z][A-Za-z ]*?)\s+(?:of|for)\s+([A-Za-z0-9][A-Za-z0-9 ]*?)\.?$`)

// The groups of namePhrase: the head noun and the qualifier.
const headGroup = 1

const qualifierGroup = 2

// maxNamePhraseWords is the most words a comment can have and still be a
// name rather than an explanation.
const maxNamePhraseWords = 6

// hiddenName returns the qualifier of a one-line comment that completes a
// variable's name: the comment is a noun phrase whose head is made of the
// name's words and whose qualifier adds a word the name lacks, as
// "registry of SQL drivers" does for registry. It returns none when the
// comment is anything else.
func hiddenName(group *ast.CommentGroup, name string) string {
	if len(group.List) != 1 {
		return namingNone
	}
	text := strings.TrimSpace(group.Text())
	match := namePhrase.FindStringSubmatch(text)
	if match == nil || len(strings.Fields(text)) > maxNamePhraseWords {
		return namingNone
	}
	nameWords := syntax.SplitWords(name)
	if !describesName(nameWords, text) {
		return namingNone
	}
	for _, word := range strings.Fields(strings.ToLower(match[headGroup])) {
		if !slices.Contains(nameWords, word) {
			return namingNone
		}
	}
	for _, word := range strings.Fields(strings.ToLower(match[qualifierGroup])) {
		if !slices.Contains(nameWords, word) && !slices.Contains(nameWords, strings.TrimSuffix(word, "s")) {
			return match[qualifierGroup]
		}
	}
	return namingNone
}

// describesName reports whether a comment says everything the name says:
// every word of the name, or of two adjacent words joined (call and back for
// callback), is a word of the comment, comparing stems. A name with a word
// the comment lacks, such as callBackRangeStartTime for "start time for
// callback request", says something the comment does not, so the comment is
// no better name for it.
func describesName(nameWords []string, comment string) bool {
	stems := map[string]bool{}
	for _, word := range strings.FieldsFunc(strings.ToLower(comment), func(char rune) bool { return !unicode.IsLetter(char) }) {
		stems[stem(word)] = true
	}
	for index, word := range nameWords {
		joinedNext := index+1 < len(nameWords) && stems[stem(word+nameWords[index+1])]
		joinedPrevious := index > 0 && stems[stem(nameWords[index-1]+word)]
		if !stems[stem(word)] && !joinedNext && !joinedPrevious {
			return false
		}
	}
	return true
}

// stemSuffixes are the endings stem removes.
func stemSuffixes() []string {
	return []string{"ing", "er", "ed", "s"}
}

// minStem is the fewest letters stem leaves.
const minStem = 3

// stem removes inflections from a word, as long as at least minStem letters
// remain, so that batching and batcher, or users and user, compare equal.
func stem(word string) string {
	for {
		index := slices.IndexFunc(stemSuffixes(), func(suffix string) bool {
			return strings.HasSuffix(word, suffix) && len(word)-len(suffix) >= minStem
		})
		if index < 0 {
			return word
		}
		word = strings.TrimSuffix(word, stemSuffixes()[index])
	}
}

// reportHiddenName reports the first of names whose comment completes it:
// the better name is hiding in the comment.
func reportHiddenName(pass *analysis.Pass, group *ast.CommentGroup, names []*ast.Ident) {
	for _, name := range names {
		if qualifier := hiddenName(group, name.Name); qualifier != namingNone {
			pass.Reportf(name.Pos(), "the comment says what %s holds; put %q in its name and drop the comment", name.Name, qualifier)
			return
		}
	}
}

// unexportedNames returns the names of a package-level var spec that need
// a better name if their comment is long: the unexported ones. An exported
// variable's doc comment starts with its name by convention and documents
// API, as every exported name should be documented.
func unexportedNames(names []*ast.Ident) []*ast.Ident {
	return slices.DeleteFunc(slices.Clone(names), func(name *ast.Ident) bool { return name.IsExported() })
}

func checkLongVarComment(pass *analysis.Pass) {
	syntax.Inspect(syntax.Handwritten(pass.Files), func(node ast.Node) {
		gen, ok := node.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			return
		}
		for _, spec := range gen.Specs {
			switch valueSpec := spec.(type) {
			case *ast.ValueSpec:
				doc := valueSpec.Doc
				if doc == nil && len(gen.Specs) == 1 {
					doc = gen.Doc
				}
				if doc != nil {
					reportHiddenName(pass, doc, unexportedNames(valueSpec.Names))
				}
			}
		}
	})
	syntax.Statements(pass, func(file *ast.File, statement ast.Stmt) {
		assign, ok := statement.(*ast.AssignStmt)
		if !ok || assign.Tok != token.DEFINE {
			return
		}
		group := syntax.CommentAbove(pass, file, statement)
		if group == nil {
			return
		}
		names := make([]*ast.Ident, 0, len(assign.Lhs))
		for _, lhs := range assign.Lhs {
			if ident, ok := lhs.(*ast.Ident); ok {
				names = append(names, ident)
			}
		}
		reportHiddenName(pass, group, names)
	})
}
