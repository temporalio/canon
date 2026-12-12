package repoconventions

import (
	"github.com/temporalio/lintx/internal/ruletest"
	"testing"
)

func TestMetadata(t *testing.T) {
	ruletest.CheckMetadata(t, catalog(), Analyzers)
}
