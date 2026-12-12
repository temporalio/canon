package proto

import (
	"testing"

	"github.com/temporalio/lintx/internal/ruletest"
)

func TestAnalyzerCatalog(t *testing.T) {
	ruletest.CheckMetadata(t, "proto", catalog(), Analyzers)
	ruletest.CheckPackageDoc(t, Analyzers)
}

func TestMirroredSuppressions(t *testing.T) {
	ruletest.CheckMirrors(t, newAnalyzers, catalog())
}

var NewAnalyzers = newAnalyzers
