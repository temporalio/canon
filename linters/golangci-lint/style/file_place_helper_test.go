package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type filePlaceHelperSuite struct {
	parallelsuite.Suite[*filePlaceHelperSuite]
}

func TestFilePlaceHelper(t *testing.T) {
	parallelsuite.Run(t, &filePlaceHelperSuite{})
}

func (s *filePlaceHelperSuite) TestSingleFileUsers() {
	testdata := filepath.Join(analysistest.TestData(), "file_place_helper")
	fixture := ruletest.TaggedCase{ID: "file-place-helper", Packages: []string{"placement", "command", "alternate"}}
	packages := ruletest.LoadTagged(s.T(), testdata, "", fixture)
	fixture.Run(s.T(), style.NewAnalyzers, packages)
}
