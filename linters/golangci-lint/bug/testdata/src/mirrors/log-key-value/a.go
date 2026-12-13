package logkeys

import "log/slog"

func f() {
	slog.Info("m", "dangling")  // want `log key "dangling" has no value`
	slog.Info("m", "dangling2") //nolint:sloglint // the value is the message
}
