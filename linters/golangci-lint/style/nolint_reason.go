package style

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

const nolintReasonDoc = `Explain why a //nolint directive is safe in at least three words.
Give the reason after a second // or in the older reason="..." form.
Reasons that begin with "existing usage" or "legacy" need a concrete
explanation. For a TODO or FIXME, use TODO(name): https://... to name
an owner and link to an issue. The nolintlint check in canon/default
reports missing explanations.
Test files are checked. Generated files are exempt.`

// Match the quoted form first, since it can contain // in a URL.
var nolintExplanationPattern = regexp.MustCompile(
	`^//\s*nolint(?::\s*[\w-]+(?:\s*,\s*[\w-]+)*)?` +
		`(?:(?:\s*//\s*|\s+)reason="((?:[^"\\]|\\.)*)"\s*(?://.*)?|\s*//(.*))$`,
)

func checkNolintReason(pass *analysis.Pass) {
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, group := range file.Comments {
			for _, comment := range group.List {
				if problem := nolintReasonProblem(nolintExplanation(comment.Text)); problem != "" {
					pass.Reportf(comment.Pos(), "%s", problem)
				}
			}
		}
	}
}

func nolintExplanation(comment string) string {
	match := nolintExplanationPattern.FindStringSubmatch(comment)
	if match == nil {
		return ""
	}
	if match[1] != "" {
		return strings.TrimSpace(match[1])
	}
	return strings.TrimSpace(match[2])
}

func nolintReasonProblem(reason string) string {
	lower := strings.ToLower(reason)
	switch {
	case reason == "":
		return ""
	case strings.HasPrefix(reason, "TODO"), strings.HasPrefix(reason, "FIXME"):
		if form := todoFormPattern.FindStringSubmatch(reason); form != nil && form[1] != "" && linkPattern.FindString(form[1]) == form[1] {
			return ""
		}
		return "a TODO reason needs a tracker link: TODO(name): https://...; otherwise say why the suppression is needed"
	case strings.HasPrefix(lower, "existing usage"), strings.HasPrefix(lower, "legacy"):
		return "explain why the suppression is safe instead of citing existing usage or legacy code"
	case nolintReasonWordCount(reason) < 3:
		return "nolint reason needs at least three words"
	default:
		return ""
	}
}

func nolintReasonWordCount(reason string) int {
	words := 0
	for word := range strings.FieldsSeq(reason) {
		if strings.ContainsFunc(word, unicode.IsLetter) {
			words++
		}
	}
	return words
}
