package testlogger

import (
	"testing"

	"example.com/testkit"
	"go.temporal.io/server/common/log"
	"go.uber.org/zap"
)

func TestLogger(t *testing.T) {
	_ = log.NewNoopLogger() // want "use example.com/testkit.NewTestLogger instead of go.temporal.io/server/common/log.NewNoopLogger"
	_ = zap.NewNop()        // want "instead of go.uber.org/zap.NewNop"
	_ = testkit.NewTestLogger(t)
	_ = Logger()
}
