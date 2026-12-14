package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type typeMembersContiguousSuite struct {
	parallelsuite.Suite[*typeMembersContiguousSuite]
}

func TestTypeMembersContiguous(t *testing.T) {
	parallelsuite.Run(t, &typeMembersContiguousSuite{})
}

func (s *typeMembersContiguousSuite) TestMemberOrder() {
	testdata := filepath.Join(analysistest.TestData(), "type_members_contiguous")
	analyzer := ruletest.Analyzer(s.T(), style.NewAnalyzers, "", "type-members-contiguous")
	analysistest.Run(s.T(), testdata, analyzer, "placement")
}
