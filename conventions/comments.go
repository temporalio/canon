package conventions

import (
	"github.com/temporalio/lintx/internal/rule"
	"go/ast"
	"go/token"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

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

func commentRules() []goRule {
	tickets := &ticketSettings{Pattern: `https://\S+`}
	return []goRule{
		{
			info:     rule.Info{ID: "todo-format", Source: conventionSource, Class: rule.Style, Family: "docs", Summary: "a TODO reads TODO(<name>): <ticket URL>, with commentary indented on the lines after it"},
			doc:      todoFormatDetail,
			options:  tickets,
			validate: tickets.compile,
			check:    tickets.check,
		},
		{
			info:  rule.Info{ID: "consider-format", Source: conventionSource, Class: rule.Style, Family: "docs", Summary: "a CONSIDER reads CONSIDER(<name>): <description>"},
			doc:   considerFormatDetail,
			check: forCommentLines(checkConsider),
		},
	}
}

// commentLine is one line of a comment, without its comment markers.
type commentLine struct {
	text string
	pos  token.Pos
}

// The patterns the comment rules share.
var (
	// todoPattern matches a line starting with the word TODO.
	todoPattern = regexp.MustCompile(`^TODO\b`)
	// todoNamePattern matches a TODO followed by a parenthesized name. One
	// convention asks for "a parenthesized name of someone who knows about
	// the issue": TODO (alex) has one as much as TODO(alex) does.
	todoNamePattern = regexp.MustCompile(`^TODO[ \t]*\([^)\s][^)]*\)`)
	// todoFormPattern matches a TODO in its exact form and captures its
	// link.
	todoFormPattern = regexp.MustCompile(`^TODO\([^()\s]+\): (\S*)$`)
	// linkPattern matches an http or https link.
	linkPattern = regexp.MustCompile(`https?://\S+`)
	// considerPattern matches a line starting with the word CONSIDER.
	considerPattern = regexp.MustCompile(`^CONSIDER\b`)
	// considerFormPattern matches a CONSIDER that names an owner and has a
	// description.
	considerFormPattern = regexp.MustCompile(`^CONSIDER\([^()\s]+\): \S`)
)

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
