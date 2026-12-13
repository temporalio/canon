package testlogger

import "go.temporal.io/server/common/log"

func Logger() log.Logger { return log.NewNoopLogger() }
