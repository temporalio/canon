package risk_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/risk"
)

func TestMapKeysSorted(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), ruletest.Analyzer(t, risk.NewAnalyzers, "", "map-keys-sorted"), "mapkeys")
}
