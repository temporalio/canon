//go:build analyzer_inventory

package tests_test

// The analyzer inventory generates its imports at runtime. These imports
// keep its dependencies in the module when go mod tidy runs.
import (
	_ "fillmore-labs.com/errortype/analyzer"
	_ "github.com/temporalio/canon/linters/golangci-lint/bug"
	_ "go.temporal.io/sdk/contrib/tools/workflowcheck/analyzer"
	_ "go.uber.org/nilaway"
	_ "golang.org/x/tools/go/analysis"
)
