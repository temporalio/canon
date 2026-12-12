package cheney

import (
	"github.com/temporalio/lintx/internal/rule"
	"go/ast"
	"go/token"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// minRestatedWords is the fewest content words a comment needs before it can
// be said to restate the code.
const minRestatedWords = 2

// commentWhyDetail explains what idCommentWhy flags.
const commentWhyDetail = "Flags a comment on its own line directly above a statement, in the statement's column, when it has at " +
	"least two words other than common short words and every one of them, ignoring a plural s, is a word of an " +
	"identifier in the statement. " +
	"Identifiers inside a function literal of the statement, its parameters and results included, do not count: a " +
	"comment above a call that passes a callback, such as \"reject update from workflow\", " +
	"summarizes what the literal's body does, the how that Cheney asks of comments inside a function, rather than restating the line. " +
	"A comment with a number that is not a literal of the statement, such as \"page size > 1000 => max page size = " +
	"1000\" above code that reads the limit from configuration, states a value or a result the code does not " +
	"show, and is not flagged."

// apologyCommentsDetail explains what idApologyComments flags.
const apologyCommentsDetail = "Flags comments containing the words hack, hacky, hacks, kludge, kludgy, ugly, " +
	"horrible, terrible, gross or sorry, or the phrases \"don't touch\", \"do not touch\" or \"black magic\". " +
	"The phrases count only as an instruction that starts a sentence, after nothing, sentence punctuation, a dash " +
	"or \"please\", and not on a line that continues the sentence of the comment line before it. " +
	"Not flagged: the idiom \"better safe than sorry\"; \"we do not touch\" and other sentences whose subject does " +
	"not touch something, which describe what the code does; \"don't touch\" or \"do not touch\" followed by an " +
	"identifier of the file, which says what the code leaves alone; " +
	"and an apology word whose sentence has, before it, \"instead of\" or one of the words old, previous, former, " +
	"formerly, replaced, replaces, removed, without, avoid, avoids, avoided or avoiding, which describe code that " +
	"is gone or that the code here avoids, as in \"this works without ugly protowire code\"."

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

func commentRules() []entry {
	return []entry{
		{
			info:   rule.Info{ID: idCommentWhy, Source: source, Class: rule.Style, Family: "docs", Summary: "comments explain why, not what"},
			detail: commentWhyDetail,
			check:  checkCommentWhy,
		},
		{
			info:   rule.Info{ID: idApologyComments, Source: source, Class: rule.Style, Family: "docs", Summary: "don't comment bad code; rewrite it"},
			detail: apologyCommentsDetail,
			check:  checkApologyComments,
		},
		{
			info:   rule.Info{ID: idLongVarComment, Source: source, Class: rule.Style, Family: "naming", Summary: "a better name for a variable is hiding in its comment"},
			detail: longVarCommentDetail,
			check:  checkLongVarComment,
		},
	}
}

// stopWords are short words that carry no meaning of their own.
func stopWords() []string {
	return []string{"the", "a", "an", "to", "of", "and", "we", "it", "is", "this", "for", "in", "on", "with", "then", "if", "by", "from", "as", "be", "at", "or", "its"}
}

// contentWords returns the lower-cased words of a comment, without stop
// words.
func contentWords(text string) []string {
	var words []string
	for _, word := range strings.FieldsFunc(strings.ToLower(text), func(char rune) bool { return !unicode.IsLetter(char) }) {
		if !slices.Contains(stopWords(), word) {
			words = append(words, word)
		}
	}
	return words
}

// identifierWords returns the words of the identifiers under node, outside
// function literals: a literal's body is code of its own, which a comment
// above the statement summarizes rather than restates.
func identifierWords(node ast.Node) map[string]bool {
	words := map[string]bool{}
	ast.Inspect(node, func(child ast.Node) bool {
		if _, ok := child.(*ast.FuncLit); ok {
			return false
		}
		if ident, ok := child.(*ast.Ident); ok {
			for _, word := range splitWords(ident.Name) {
				words[word] = true
			}
		}
		return true
	})
	return words
}

// number matches a number written in a comment or a literal.
var number = regexp.MustCompile(`[0-9][0-9_]*(?:\.[0-9]+)?`)

// literalNumbers returns the numbers the literals under node write.
func literalNumbers(node ast.Node) map[string]bool {
	numbers := map[string]bool{}
	ast.Inspect(node, func(child ast.Node) bool {
		if literal, ok := child.(*ast.BasicLit); ok {
			for _, found := range number.FindAllString(literal.Value, -1) {
				numbers[found] = true
			}
		}
		return true
	})
	return numbers
}

// statesMore reports whether a comment has a number that no literal of the
// statement writes: a value or result the code does not show.
func statesMore(comment string, statement ast.Stmt) bool {
	literals := literalNumbers(statement)
	return slices.ContainsFunc(number.FindAllString(comment, -1), func(found string) bool { return !literals[found] })
}

// restates reports whether every content word of a comment names part of an
// identifier in the statement, and the comment has no number the statement
// does not write.
func restates(comment string, statement ast.Stmt) bool {
	words := contentWords(comment)
	if len(words) < minRestatedWords || statesMore(comment, statement) {
		return false
	}
	identifiers := identifierWords(statement)
	for _, word := range words {
		if !identifiers[word] && !identifiers[strings.TrimSuffix(word, "s")] {
			return false
		}
	}
	return true
}

// statements calls visit for every statement in a block, with the file it
// is in.
func statements(pass *analysis.Pass, visit func(file *ast.File, statement ast.Stmt)) {
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(node ast.Node) bool {
			if block, ok := node.(*ast.BlockStmt); ok {
				for _, statement := range block.List {
					visit(file, statement)
				}
			}
			return true
		})
	}
}

func checkCommentWhy(pass *analysis.Pass) {
	statements(pass, func(file *ast.File, statement ast.Stmt) {
		if group := commentAbove(pass, file, statement); group != nil && restates(group.Text(), statement) {
			pass.Reportf(group.Pos(), "comment restates the code; say why instead")
		}
	})
}

// apologies are the words that apologize for code.
func apologies() []string {
	return []string{"hack", "hacky", "hacks", "kludge", "kludgy", "ugly", "horrible", "terrible", "gross", "sorry"}
}

// apologyIdioms are phrases that use an apology word without apologizing.
func apologyIdioms() []string {
	return []string{"safe than sorry"}
}

// replacedMarkers are words that, before an apology word in the same
// sentence, show it describes code that is gone or that the code here
// avoids, not the code here.
func replacedMarkers() []string {
	return []string{"old", "previous", "former", "formerly", "replaced", "replaces", "removed", "without", "avoid", "avoids", "avoided", "avoiding"}
}

// sentenceEnd splits a comment into sentences.
var sentenceEnd = regexp.MustCompile(`[.;!?](\s|$)`)

// dontTouch matches a warning not to touch something, with the word that
// follows it.
var dontTouch = regexp.MustCompile(`(?i)\b(?:don't|do not) touch\b\W*(\w*)`)

// objectStart and objectEnd index, in a submatch index of dontTouch, the
// bounds of the word that follows the phrase.
const (
	objectStart = 2
	objectEnd   = 3
)

// imperativeLead matches the end of the text before a sentence that starts
// a new instruction: nothing, sentence punctuation, a dash, or "please".
var imperativeLead = regexp.MustCompile(`(?i)(?:^|[.:;!?(\-]|\bplease)\s*$`)

// sentenceOver matches text that ends a sentence, or no text at all.
var sentenceOver = regexp.MustCompile(`(?:^|[.:;!?])\s*$`)

// commentText returns a comment's text without its markers.
func commentText(comment string) string {
	text := strings.TrimPrefix(comment, "//")
	if text == comment {
		text = strings.TrimSuffix(strings.TrimPrefix(text, "/*"), "*/")
	}
	return text
}

// warnsNotToTouch reports whether a comment line tells the reader not to
// touch something other than a named identifier of the file: an imperative
// "don't touch" or "do not touch" that starts a sentence. A sentence whose
// subject does not touch something, such as "in async mode we do not touch
// the routing config", describes what the code does. previous is the line
// before in the same comment group, whose sentence a line may continue.
func warnsNotToTouch(text, previous string, identifiers map[string]bool) bool {
	for _, match := range dontTouch.FindAllStringSubmatchIndex(text, -1) {
		before := text[:match[0]]
		startsLine := strings.TrimSpace(before) == none
		if !imperativeLead.MatchString(before) || startsLine && !sentenceOver.MatchString(previous) {
			continue
		}
		if !identifiers[text[match[objectStart]:match[objectEnd]]] {
			return true
		}
	}
	return false
}

// apologizes reports whether a comment apologizes for the code: a warning
// not to touch it, or an apology word. An apology word after "instead of"
// or a word such as old in its sentence describes code that is gone.
func apologizes(text string) bool {
	lower := strings.ToLower(text)
	if strings.Contains(lower, "black magic") {
		return true
	}
	for _, idiom := range apologyIdioms() {
		lower = strings.ReplaceAll(lower, idiom, none)
	}
	for _, sentence := range sentenceEnd.Split(lower, -1) {
		words := strings.FieldsFunc(sentence, func(char rune) bool { return !unicode.IsLetter(char) })
		for index, word := range words {
			if slices.Contains(apologies(), word) && !describesReplaced(words[:index]) {
				return true
			}
		}
	}
	return false
}

// describesReplaced reports whether the words before an apology word mark
// it as describing replaced or avoided code.
func describesReplaced(before []string) bool {
	for index, word := range before {
		if slices.Contains(replacedMarkers(), word) || word == "instead" && index+1 < len(before) && before[index+1] == "of" {
			return true
		}
	}
	return false
}

// fileIdentifiers returns the names of the identifiers in a file.
func fileIdentifiers(file *ast.File) map[string]bool {
	names := map[string]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		if ident, ok := node.(*ast.Ident); ok {
			names[ident.Name] = true
		}
		return true
	})
	return names
}

func checkApologyComments(pass *analysis.Pass) {
	for _, file := range syntax.Handwritten(pass.Files) {
		identifiers := fileIdentifiers(file)
		for _, group := range file.Comments {
			previous := none
			for _, comment := range group.List {
				text := commentText(comment.Text)
				if warnsNotToTouch(text, previous, identifiers) || apologizes(text) {
					pass.Reportf(comment.Pos(), "comment apologizes for the code; rewrite the code instead")
				}
				previous = text
			}
		}
	}
}

// namePhrase matches a comment that is one noun phrase qualifying a head
// noun with "of" or "for", as "registry of SQL drivers" does: an optional
// article, the head, the preposition and the qualifier, with nothing after
// it but a full stop.
var namePhrase = regexp.MustCompile(`^(?i:(?:a|an|the)\s+)?([A-Za-z][A-Za-z ]*?)\s+(?:of|for)\s+([A-Za-z0-9][A-Za-z0-9 ]*?)\.?$`)

// The groups of namePhrase: the head noun and the qualifier.
const (
	headGroup      = 1
	qualifierGroup = 2
)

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
		return none
	}
	text := strings.TrimSpace(group.Text())
	match := namePhrase.FindStringSubmatch(text)
	if match == nil || len(strings.Fields(text)) > maxNamePhraseWords {
		return none
	}
	nameWords := splitWords(name)
	if !describesName(nameWords, text) {
		return none
	}
	for _, word := range strings.Fields(strings.ToLower(match[headGroup])) {
		if !slices.Contains(nameWords, word) {
			return none
		}
	}
	for _, word := range strings.Fields(strings.ToLower(match[qualifierGroup])) {
		if !slices.Contains(nameWords, word) && !slices.Contains(nameWords, strings.TrimSuffix(word, "s")) {
			return match[qualifierGroup]
		}
	}
	return none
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
		if qualifier := hiddenName(group, name.Name); qualifier != none {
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
	inspect(syntax.Handwritten(pass.Files), func(node ast.Node) {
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
	statements(pass, func(file *ast.File, statement ast.Stmt) {
		assign, ok := statement.(*ast.AssignStmt)
		if !ok || assign.Tok != token.DEFINE {
			return
		}
		group := commentAbove(pass, file, statement)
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
