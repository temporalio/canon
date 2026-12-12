package clock

import (
	"log"      // want `foundation package imports logging package log; foundation packages must not log`
	"log/slog" // want `foundation package imports logging package log/slog; foundation packages must not log`
	"strings"

	"go.uber.org/zap/zapcore" // want `foundation package imports logging package go.uber.org/zap/zapcore; foundation packages must not log`
)

var (
	_ = log.Print
	_ = slog.Info
	_ = strings.ToLower
	_ = zapcore.Level(0)
)
