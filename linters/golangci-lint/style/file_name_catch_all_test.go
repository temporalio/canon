package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type fileNameCatchAllSuite struct {
	parallelsuite.Suite[*fileNameCatchAllSuite]
}

func TestFileNameCatchAll(t *testing.T) {
	parallelsuite.Run(t, &fileNameCatchAllSuite{})
}

func (s *fileNameCatchAllSuite) TestDefaultNames() {
	s.checkNames("", "placement", "common")
}

func (s *fileNameCatchAllSuite) TestCustomNamesReplaceDefaults() {
	s.checkNames(`{"names": ["scratch"]}`, "custom")
}

func (s *fileNameCatchAllSuite) checkNames(settings string, packages ...string) {
	testdata := filepath.Join(analysistest.TestData(), "file_name_catch_all")
	analyzer := ruletest.Analyzer(s.T(), style.NewAnalyzers, settings, "file-name-catch-all")
	analysistest.Run(s.T(), testdata, analyzer, packages...)
}
