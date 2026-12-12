package docs

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	return syntax.BuildAnalyzers(definitions())
}

// catalog describes the package's rules.
func catalog() []rule.Info {
	return syntax.RuleInfos(definitions())
}

func definitions() []syntax.Definition {
	return []syntax.Definition{
		{
			Info:    rule.Info{ID: idCommentWhy, Source: cheneySource, Class: rule.Style, Family: "docs", Summary: "comments explain why, not what"},
			Details: commentWhyDetail,
			Check:   checkCommentWhy,
		},
		{
			Info:    rule.Info{ID: "consider-format", Source: conventionSource, Class: rule.Style, Family: "docs", Summary: "a CONSIDER reads CONSIDER(<name>): <description>"},
			Details: considerFormatDetail,
			Check:   forCommentLines(checkConsider),
		},
		{
			Info: rule.Info{ID: idDocSentence, Source: sourceReview, Class: rule.Style, Family: "docs", Summary: "doc comments are full sentences that begin with the name being documented"}.
				Mirroring(rule.Check(rule.Revive, "exported"), rule.Whole("golint")),
			Details: docSentenceHow,
			Check:   checkDocSentences,
		},
		docGoRule(),
		{Info: rule.Info{ID: markerCommentsID, Source: hygieneSource, Class: rule.Style, Family: "docs", Summary: "no XXX, HACK or BUG markers in comments"}.Mirroring(rule.Whole("godox")), Build: markerComments},
		{
			Info:    rule.Info{ID: idApologyComments, Source: cheneySource, Class: rule.Style, Family: "docs", Summary: "don't comment bad code; rewrite it"},
			Details: apologyCommentsDetail,
			Check:   checkApologyComments,
		},
		syntax.Configured(func() syntax.ConfiguredRule {
			tickets := &ticketSettings{Pattern: `https://\S+`}
			return syntax.ConfiguredRule{
				Info:     rule.Info{ID: "todo-format", Source: conventionSource, Class: rule.Style, Family: "docs", Summary: "a TODO reads TODO(<name>): <ticket URL>, with commentary indented on the lines after it"},
				Details:  todoFormatDetail,
				Options:  tickets,
				Validate: tickets.compile,
				Check:    tickets.check,
			}
		}),
	}
}
