package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/golangci-lint/style"
	"github.com/temporalio/canon/internal/ruletest"
)

type filePlaceMethodSuite struct {
	parallelsuite.Suite[*filePlaceMethodSuite]
}

func TestFilePlaceMethod(t *testing.T) {
	parallelsuite.Run(t, &filePlaceMethodSuite{})
}

func (s *filePlaceMethodSuite) TestReceiverFile() {
	testdata := filepath.Join(analysistest.TestData(), "file_place_method")
	analyzer := ruletest.Analyzer(s.T(), style.NewAnalyzers, "", "file-place-method")
	analysistest.Run(s.T(), testdata, analyzer, "placement")
}
