package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type filePlaceTypeSuite struct {
	parallelsuite.Suite[*filePlaceTypeSuite]
}

func TestFilePlaceType(t *testing.T) {
	parallelsuite.Run(t, &filePlaceTypeSuite{})
}

func (s *filePlaceTypeSuite) TestTypeFiles() {
	testdata := filepath.Join(analysistest.TestData(), "file_place_type")
	analyzer := ruletest.Analyzer(s.T(), style.NewAnalyzers, "", "file-place-type")
	analysistest.Run(s.T(), testdata, analyzer, "placement")
}
