package cheney

import (
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/mirrors"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

const source = "Dave Cheney"

// The rule IDs.
const (
	idTypeInName      = "no-type-in-name"
	idConsistentNames = "consistent-parameter-names"
	idEarlyReturn     = "return-early"
	idCommentWhy      = "comment-why-not-what"
	idApologyComments = "rewrite-not-apologize"
	idLongVarComment  = "name-not-comment"
	idDistinctParams  = "distinct-adjacent-parameters"
	idNoNilArgs       = "no-nil-arguments"
	idVariadic        = "variadic-parameters"
	idNarrowParams    = "narrow-parameters"
	idHandleOnce      = "handle-errors-once"
	idWrapErrors      = "wrap-errors"
	idNoErrorText     = "no-error-text-inspection"
	idNoSentinels     = "no-exported-sentinel-errors"
	idAssertBehaviour = "assert-error-behaviour"
	idGoroutineStops  = "goroutine-exit"
	idSynchronousAPI  = "synchronous-api"
	idNoSelfWait      = "no-self-wait"
	idNoNilChannel    = "no-nil-channel"
	idSenderCloses    = "sender-closes"
	idUsefulZeroValue = "useful-zero-value"
)

// wrapSettings configures the wrap errors rule, as wrapcheck's settings of
// the same names do.
type wrapSettings struct {
	// IgnoreSigs lists substrings of function signatures, as
	// types.Func.String prints them, whose errors may be returned as they
	// are: functions that construct or wrap errors. Setting it replaces the
	// defaults.
	IgnoreSigs []string `json:"ignoreSigs"`
	// ExtraIgnoreSigs lists more such substrings, kept with IgnoreSigs.
	ExtraIgnoreSigs []string `json:"extraIgnoreSigs"`
}

// defaultIgnoreSigs are wrapcheck's default ignored signatures: the
// functions that construct or wrap errors.
func defaultIgnoreSigs() []string {
	return []string{".Errorf(", "errors.New(", "errors.Unwrap(", "errors.Join(", ".Wrap(", ".Wrapf(", ".WithMessage(", ".WithMessagef(", ".WithStack("}
}

type entry struct {
	info   rule.Info
	detail string
	check  func(pass *analysis.Pass)
	// configure, in place of check, binds the rule's settings to the
	// analyzer's flags and sets its Run.
	configure func(analyzer *analysis.Analyzer)
}

func rules() []entry {
	return slices.Concat(namingRules(), commentRules(), apiRules(), errorHandlingRules(), errorAPIRules(), concurrencyRules())
}

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	return syntax.WithFiles(mirrors.HonourAll(buildAnalyzers(), ruleInfos()))
}

// ruleInfos describes the package's rules.
func ruleInfos() []rule.Info {
	all := rules()
	infos := make([]rule.Info, 0, len(all))
	for _, r := range all {
		infos = append(infos, r.info)
	}
	return infos
}

// buildAnalyzers builds the package's analyzers.
func buildAnalyzers() []*analysis.Analyzer {
	all := rules()
	analyzers := make([]*analysis.Analyzer, 0, len(all))
	for _, r := range all {
		analyzer := &analysis.Analyzer{
			Name: rule.AnalyzerName(r.info.ID),
			Doc:  syntax.AnalyzerDoc(r.info, r.detail),
		}
		if r.configure != nil {
			r.configure(analyzer)
		} else {
			analyzer.Run = syntax.Reporting(r.check)
		}
		analyzers = append(analyzers, analyzer)
	}
	return analyzers
}
