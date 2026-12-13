package style

import (
	"go/ast"
	"go/token"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/setting"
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
			for _, word := range syntax.SplitWords(ident.Name) {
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

func checkCommentWhy(pass *analysis.Pass) {
	syntax.Statements(pass, func(file *ast.File, statement ast.Stmt) {
		if group := syntax.CommentAbove(pass, file, statement); group != nil && restates(group.Text(), statement) {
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
const objectStart = 2

const objectEnd = 3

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
		startsLine := strings.TrimSpace(before) == docsNone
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
		lower = strings.ReplaceAll(lower, idiom, docsNone)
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
			previous := docsNone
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

// ticketSettings describes what counts as a ticket link.
type ticketSettings struct {
	// Pattern is a regular expression a ticket URL must match in full.
	Pattern string `json:"pattern"`
	// compiled is Pattern, anchored and compiled when the analyzer first
	// runs.
	compiled *regexp.Regexp
}

// todoFormatDetail explains what the TODO rule flags.
const todoFormatDetail = "A comment line starting with the word TODO, in a line or block comment, must read exactly " +
	"\"TODO(<name>): <ticket URL>\": a parenthesized name of someone who knows about the work, a colon, one space " +
	"and a link to the work item's ticket, which must match the \"pattern\" setting in full (by default any https URL). " +
	"The conventions this merges ask for the name, for a ticket (a TODO without one is a CONSIDER), and " +
	"for commentary to start on the next line, so nothing may follow the link. Line comments that follow a TODO " +
	"line comment in the same comment group, up to an empty comment line or another TODO or CONSIDER, are its " +
	"commentary and must be indented by at least two spaces after the \"//\". A line is reported once, with " +
	"the first of these it gets wrong: the name, the link, the ticket, the commentary, the exact form."

// considerFormatDetail explains what the CONSIDER rule flags.
const considerFormatDetail = "A comment line starting with the word CONSIDER, in a line or block comment, must " +
	"continue with a parenthesized name, a colon, one space and a description: \"CONSIDER(<name>): " +
	"<description>\". Of the conventions this merges, one also accepts \"CONSIDER:\" without a name and the " +
	"other requires the name, so the name is required."

// commentLine is one line of a comment, without its comment markers.
type commentLine struct {
	text string
	pos  token.Pos
}

// The patterns the comment rules share.
// todoPattern matches a line starting with the word TODO.
var todoPattern = regexp.MustCompile(`^TODO\b`)

// todoNamePattern matches a TODO followed by a parenthesized name. One
// convention asks for "a parenthesized name of someone who knows about
// the issue": TODO (alex) has one as much as TODO(alex) does.
var todoNamePattern = regexp.MustCompile(`^TODO[ \t]*\([^)\s][^)]*\)`)

// todoFormPattern matches a TODO in its exact form and captures its
// link.
var todoFormPattern = regexp.MustCompile(`^TODO\([^()\s]+\): (\S*)$`)

// linkPattern matches an http or https link.
var linkPattern = regexp.MustCompile(`https?://\S+`)

// considerPattern matches a line starting with the word CONSIDER.
var considerPattern = regexp.MustCompile(`^CONSIDER\b`)

// considerFormPattern matches a CONSIDER that names an owner and has a
// description.
var considerFormPattern = regexp.MustCompile(`^CONSIDER\([^()\s]+\): \S`)

// forCommentLines runs check on every comment line in the package's
// non-generated files.
func forCommentLines(check func(*analysis.Pass, commentLine)) func(*analysis.Pass) {
	return func(pass *analysis.Pass) {
		for _, file := range syntax.Handwritten(pass.Files) {
			for _, group := range file.Comments {
				for _, comment := range group.List {
					for _, line := range linesOf(comment) {
						check(pass, line)
					}
				}
			}
		}
	}
}

func linesOf(comment *ast.Comment) []commentLine {
	text, isLine := strings.CutPrefix(comment.Text, "//")
	if isLine {
		return []commentLine{{text: strings.TrimSpace(text), pos: comment.Pos()}}
	}
	text = strings.TrimSuffix(strings.TrimPrefix(comment.Text, "/*"), "*/")
	lines := make([]commentLine, 0, strings.Count(text, "\n")+1)
	for line := range strings.Lines(text) {
		lines = append(lines, commentLine{text: strings.TrimSpace(line), pos: comment.Pos()})
	}
	return lines
}

func (l commentLine) isTodo() bool {
	return todoPattern.MatchString(l.text)
}

// todoOwnerPattern matches a TODO and the opening parenthesis of its
// owner, as in TODO(alex).
var todoOwnerPattern = regexp.MustCompile(`^TODO[ \t]*\(`)

// ownerEnd returns the index of the parenthesis that closes the owner of a
// line in the form TODO(<name>), counting nested parentheses so that a URL
// holding some, as https://example.com/a_(b) does, stays whole; or -1 when
// the line has no owner.
func (l commentLine) ownerEnd() int {
	open := todoOwnerPattern.FindStringIndex(l.text)
	if open == nil {
		return -1
	}
	depth := 0
	for index := open[1] - 1; index < len(l.text); index++ {
		switch l.text[index] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return index
			}
		}
	}
	return -1
}

// link returns a TODO line's first http or https link, and the rest of the
// line after it and the punctuation that closes its owner. A link in the
// owner, as in TODO(https://example.com/1): text, ends at the parenthesis
// that closes the owner, and the rest starts after it and its colon.
func (l commentLine) link() (link, rest string) {
	found := linkPattern.FindStringIndex(l.text)
	if found == nil {
		return "", ""
	}
	end := found[1]
	if closing := l.ownerEnd(); found[0] < closing && closing < end {
		return l.text[found[0]:closing], strings.TrimPrefix(l.text[closing+1:], ":")
	}
	return l.text[found[0]:end], l.text[end:]
}

// compile compiles the pattern, once, when the analyzer first runs.
func (t *ticketSettings) compile() error {
	compiled, err := regexp.Compile(`^(?:` + t.Pattern + `)$`)
	t.compiled = compiled
	if err != nil {
		return setting.Invalid("pattern", err)
	}
	return nil
}

// problem returns what is wrong with a TODO line, or "" when nothing is.
func (t *ticketSettings) problem(line commentLine) string {
	link, rest := line.link()
	form := todoFormPattern.FindStringSubmatch(line.text)
	switch {
	case !todoNamePattern.MatchString(line.text):
		return "TODO must name someone who knows about it: TODO(<name>)"
	case link == "":
		return "TODO has no ticket; link one or downgrade it to CONSIDER"
	case !t.compiled.MatchString(link):
		return "TODO must link a ticket, not " + link
	case strings.TrimSpace(rest) != "":
		return "TODO commentary starts on the next line"
	case form == nil || !t.compiled.MatchString(form[1]):
		return `write TODOs as "TODO(<name>): <ticket URL>"`
	}
	return ""
}

// check flags the malformed TODOs of a package, and the commentary that is
// not indented under a TODO line comment.
func (t *ticketSettings) check(pass *analysis.Pass) {
	forCommentLines(func(pass *analysis.Pass, line commentLine) {
		if !line.isTodo() {
			return
		}
		if problem := t.problem(line); problem != "" {
			pass.Reportf(line.pos, "%s", problem)
		}
	})(pass)
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, group := range file.Comments {
			for index, comment := range group.List {
				if lines := linesOf(comment); strings.HasPrefix(comment.Text, "//") && lines[0].isTodo() {
					checkTodoCommentary(pass, group.List[index+1:])
				}
			}
		}
	}
}

// checkTodoCommentary reports commentary lines after a TODO that are not
// indented. The commentary ends at an empty comment line or at the next TODO
// or CONSIDER.
func checkTodoCommentary(pass *analysis.Pass, following []*ast.Comment) {
	for _, next := range following {
		rest := strings.TrimPrefix(next.Text, "//")
		trimmed := strings.TrimSpace(rest)
		if trimmed == "" || todoPattern.MatchString(trimmed) || considerPattern.MatchString(trimmed) {
			return
		}
		if !strings.HasPrefix(rest, "  ") {
			pass.Reportf(next.Pos(), "indent TODO commentary by at least two spaces after //")
		}
	}
}

func checkConsider(pass *analysis.Pass, line commentLine) {
	if considerPattern.MatchString(line.text) && !considerFormPattern.MatchString(line.text) {
		pass.Reportf(line.pos, `write CONSIDERs as "CONSIDER(<name>): <description>"`)
	}
}
