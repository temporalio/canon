package keystylesnake

import "log/slog"

func a() {
	slog.Info("m", "userName", 1, "user_id", 2) // want `log key "userName" is camel case but this package uses snake case`
}
