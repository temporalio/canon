package keystyle

import "log/slog"

func f() {
	slog.Info("m", "user_id", 1, "userName", 2) // want `log key "userName" is camel case but this package uses snake case`
	slog.Info("m", "user_id", 1, "userName", 2) //nolint:sloglint // a field another service reads
}
