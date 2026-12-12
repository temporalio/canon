package keystylecamel

import "log/slog"

func a() {
	slog.Info("m", "user_id", 1, "userName", 2) // want `log key "user_id" is snake case but this package uses camel case`
}
