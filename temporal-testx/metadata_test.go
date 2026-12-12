package temporaltestx

import (
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
	"testing"
)

func TestMetadata(t *testing.T) {
	ruletest.CheckMetadata(t, []rule.Info{specificerrorInfo}, Analyzers)
}
