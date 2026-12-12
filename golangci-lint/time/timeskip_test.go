package time_test

import (
	"flag"
	"testing"

	"github.com/google/go-cmp/cmp"

	"go.temporal.io/testx/parallelsuite"

	linttime "github.com/temporalio/lintx/golangci-lint/time"
	"github.com/temporalio/lintx/internal/ruletest"
)

type repoConventionsTimeSuite struct {
	parallelsuite.Suite[*repoConventionsTimeSuite]
}

func TestRepoConventionsTime(t *testing.T) {
	parallelsuite.Run(t, &repoConventionsTimeSuite{})
}

func (s *repoConventionsTimeSuite) TestSourceRules() {
	t := s.T()
	ruletest.RunCasesOnce(t, linttime.NewAnalyzers,
		ruletest.Case{Rule: "time-domain-mixing", Patterns: []string{"timedomains"}},
		ruletest.Case{Rule: "time-domain-mixing", Patterns: []string{"timeinterfaces"}},
		ruletest.Case{Rule: "shard-addtasks-converted", Patterns: []string{"addtasks"}},
		ruletest.Case{Rule: "shard-addtasks-converted", Patterns: []string{"addtasksreq"}},
		ruletest.Case{Rule: "skipped-duration-once", Patterns: []string{"skippedonce"}},
		ruletest.Case{Rule: "historical-offset", Patterns: []string{"historical"}},
		ruletest.Case{Rule: "time-domain-mixing", Settings: `{"toPhysical": ["ToPhysical"]}`, Patterns: []string{"timeconverted"}},
	)
}

func (s *repoConventionsTimeSuite) TestTimeRuleFlags() {
	t := s.T()
	want := map[string][]string{
		"time_domain_mixing":       {"logicalTypes", "physicalTypes", "toLogical", "toPhysical"},
		"shard_addtasks_converted": {"addTasks", "convertedTasks", "immediateCategories", "logicalTypes", "offsets", "physicalTypes", "tasksField", "toLogical", "toPhysical"},
		"skipped_duration_once":    {"offsets", "toLogical", "toPhysical"},
		"historical_offset":        {"historicalFields", "offsets", "toLogical", "toPhysical"},
	}
	for _, analyzer := range linttime.Analyzers {
		names, ok := want[analyzer.Name]
		if !ok {
			continue
		}
		var got []string
		analyzer.Flags.VisitAll(func(f *flag.Flag) { got = append(got, f.Name) })
		if diff := cmp.Diff(names, got); diff != "" {
			t.Errorf("%s flags mismatch (-want +got):\n%s", analyzer.Name, diff)
		}
	}
}
