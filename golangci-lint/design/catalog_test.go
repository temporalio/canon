package design

import (
	"testing"

	"github.com/temporalio/canon/internal/ruletest"
)

func TestAnalyzerCatalog(t *testing.T) {
	ruletest.CheckMetadata(t, "design", catalog(), Analyzers)
	ruletest.CheckPackageDoc(t, Analyzers)
}

func TestMirroredSuppressions(t *testing.T) {
	ruletest.CheckMirrors(t, newAnalyzers, catalog())
}

var NewAnalyzers = newAnalyzers
