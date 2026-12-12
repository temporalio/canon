package testconventions

import (
	"fmt"
	"github.com/temporalio/lintx/internal/mirrors"
	"time"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

// The sources the rules come from: Temporal's own conventions, written
// down in documents that are not public.
const (
	// conventionSource cites them.
	conventionSource = "Temporal convention"
)

// check inspects one package.
type check func(pass *analysis.Pass)

// entry is one analyzer-backed rule.
type entry struct {
	info rule.Info
	// configure binds the rule's settings to the analyzer's flags and sets
	// its Run.
	configure func(analyzer *analysis.Analyzer)
	doc       string
}

// compiledRule makes a rule whose settings, read from the analyzer's flags
// over defaults, are turned into a check by prepare, which may reject them.
func compiledRule[S any](info rule.Info, doc string, defaults S, prepare func(S) (check, error)) entry {
	return entry{
		info: info,
		doc:  doc,
		configure: func(analyzer *analysis.Analyzer) {
			settings := setting.BindChecked(analyzer, defaults, prepare)
			analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, run check) { run(pass) })
		},
	}
}

// simpleRule makes a rule whose settings cannot be rejected once read.
func simpleRule[S any](info rule.Info, doc string, defaults S, prepare func(S) check) entry {
	return compiledRule(info, doc, defaults, func(configured S) (check, error) {
		return prepare(configured), nil
	})
}

func definitions() []entry {
	return []entry{
		assertionLibraryRule(),
		requireInSetupRule(),
		advanceMockClockRule(),
		clockInjectedRule(),
		testLoggerRule(),
		optOutCommentRule(),
		failpointsOverInterfacesRule(),
		failpointKeyRule(),
		failpointHandleRule(),
		failpointWaitContextRule(),
		helperBuildTagRule(),
		duplicatedHelpersRule(),
		maxWaitRule(),
		docGoRule(),
	}
}

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	return syntax.WithFiles(mirrors.HonourAll(buildAnalyzers(), ruleInfos()))
}

// buildAnalyzers builds the package's analyzers.
func buildAnalyzers() []*analysis.Analyzer {
	rules := definitions()
	analyzers := make([]*analysis.Analyzer, 0, len(rules))
	for _, definition := range rules {
		analyzer := &analysis.Analyzer{
			Name: rule.AnalyzerName(definition.info.ID),
			Doc:  syntax.AnalyzerDoc(definition.info, definition.doc),
		}
		definition.configure(analyzer)
		analyzers = append(analyzers, analyzer)
	}
	return analyzers
}

// duration is a time.Duration written in settings as a string such as "3m".
type duration time.Duration

// MarshalText formats the duration as a string such as "3m0s".
func (d duration) MarshalText() ([]byte, error) {
	return []byte(time.Duration(d).String()), nil
}

// UnmarshalText decodes a duration string such as "3m".
func (d *duration) UnmarshalText(data []byte) error {
	text := string(data)
	parsed, err := time.ParseDuration(text)
	if err != nil {
		return fmt.Errorf("parsing duration %q: %w", text, err)
	}
	*d = duration(parsed)
	return nil
}

func ruleInfos() []rule.Info {
	all := definitions()
	infos := make([]rule.Info, 0, len(all))
	for _, entry := range all {
		infos = append(infos, entry.info)
	}
	return infos
}
