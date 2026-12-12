package opaqueerrors

import (
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
	"golang.org/x/tools/go/analysis"
	"testing"
)

func TestMetadata(t *testing.T) {
	ruletest.CheckMetadata(t, []rule.Info{opaqueerrorsInfo}, []*analysis.Analyzer{Analyzer})
}
