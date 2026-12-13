package bug_test

import (
	"flag"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/bug"
)

type repoConventionsTimeSuite struct {
	parallelsuite.Suite[*repoConventionsTimeSuite]
}

func TestRepoConventionsTime(t *testing.T) {
	parallelsuite.Run(t, &repoConventionsTimeSuite{})
}

func (s *repoConventionsTimeSuite) TestSourceRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "time"), bug.NewAnalyzers,
		ruletest.Case{Rule: "time-domain-mixing", Patterns: []string{"timedomains"}},
		ruletest.Case{Rule: "time-domain-mixing", Patterns: []string{"timeinterfaces"}},
		ruletest.Case{Rule: "time-shard-addtasks", Patterns: []string{"addtasks"}},
		ruletest.Case{Rule: "time-shard-addtasks", Patterns: []string{"addtasksreq"}},
		ruletest.Case{Rule: "time-skipped-duration-once", Patterns: []string{"skippedonce"}},
		ruletest.Case{Rule: "time-historical-offset", Patterns: []string{"historical"}},
		ruletest.Case{Rule: "time-domain-mixing", Settings: `{"toPhysical": ["ToPhysical"]}`, Patterns: []string{"timeconverted"}},
	)
}

func (s *repoConventionsTimeSuite) TestTimeRuleFlags() {
	t := s.T()
	want := map[string][]string{
		"time_domain_mixing":         {"logicalTypes", "physicalTypes", "toLogical", "toPhysical"},
		"time_shard_addtasks":        {"addTasks", "convertedTasks", "immediateCategories", "logicalTypes", "offsets", "physicalTypes", "tasksField", "toLogical", "toPhysical"},
		"time_skipped_duration_once": {"offsets", "toLogical", "toPhysical"},
		"time_historical_offset":     {"historicalFields", "offsets", "toLogical", "toPhysical"},
	}
	for _, analyzer := range bug.Analyzers {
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
