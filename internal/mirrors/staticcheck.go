package mirrors

import (
	"go/ast"
	"go/token"
	"math"
	"path"
	"slices"
	"strings"

	"github.com/temporalio/canon/internal/rule"
)

// staticcheckPrefix starts every staticcheck directive.
const staticcheckPrefix = "//lint:"

func staticcheckDirectives(fset *token.FileSet, file *ast.File, catalog []rule.Info, position func(token.Pos) location) []suppression {
	if !slices.ContainsFunc(file.Comments, hasStaticcheckDirective) ||
		len(mirroring(catalog, func(m rule.Mirror) bool { return m.Linter == rule.Staticcheck }).rules) == 0 {
		return nil
	}
	var directives []suppression
	for node, groups := range ast.NewCommentMap(fset, file, file.Comments) {
		for _, group := range groups {
			for _, comment := range group.List {
				directive, ok := staticcheckDirective(comment.Text, catalog, position(node.Pos()))
				if ok {
					directives = append(directives, directive)
				}
			}
		}
	}
	return directives
}

func hasStaticcheckDirective(group *ast.CommentGroup) bool {
	return slices.ContainsFunc(group.List, func(comment *ast.Comment) bool {
		return strings.HasPrefix(comment.Text, staticcheckPrefix)
	})
}

// staticcheckArguments is how many arguments staticcheck requires of an
// ignore directive: the checks and at least one word of reason.
const staticcheckArguments = 2

// staticcheckDirective parses a comment the way staticcheck does. The
// position is that of the node the comment belongs to.
func staticcheckDirective(comment string, catalog []rule.Info, pos location) (suppression, bool) {
	rest, ok := strings.CutPrefix(comment, staticcheckPrefix)
	if !ok {
		return suppression{}, false
	}
	fields := strings.Split(rest, " ")
	command, arguments := fields[0], fields[1:]
	if (command != "ignore" && command != "file-ignore") || len(arguments) < staticcheckArguments {
		return suppression{}, false
	}
	checks := strings.Split(strings.ToLower(arguments[0]), listSeparator)
	rules := mirroring(catalog, func(m rule.Mirror) bool {
		return m.Linter == rule.Staticcheck && slices.ContainsFunc(checks, func(check string) bool {
			// A malformed pattern matches nothing, as in staticcheck.
			matched, _ := path.Match(check, strings.ToLower(m.Check))
			return matched
		})
	})
	if command == "file-ignore" {
		pos.Line = 1
		return borrowed(pos, math.MaxInt32, rules), true
	}
	return borrowed(pos, pos.Line, rules), true
}
