package dircycles

import (
	"github.com/temporalio/lintx/internal/ruletest"
	"testing"
)

func TestMetadata(t *testing.T) {
	ruletest.CheckRuleMetadata(t, dircyclesInfo)
}
