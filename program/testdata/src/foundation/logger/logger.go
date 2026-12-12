// Package logger is the Service repository's logging package, which wraps
// the standard library's.
package logger

import (
	"log"
	"log/slog"
)

// Logger logs.
type Logger struct{ handler slog.Handler }

// Fatal logs and ends the program.
func Fatal(message string) { log.Fatal(message) }
