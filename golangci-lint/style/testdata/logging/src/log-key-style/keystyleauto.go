package keystyleauto

import (
	"log/slog"

	"go.uber.org/zap"
)

func a(sugar *zap.SugaredLogger, dynamic string) {
	slog.Info("m", "id", 1, "user_id", 2, "userName", 3) // want `log key "userName" is camel case but this package uses snake case`
	slog.Info("m", "Bad-Key", 1)                         // want `log key "Bad-Key" is not snake_case, camelCase or kebab-case`
	slog.Info("m", "", 1)                                // want `log key "" is not snake_case, camelCase or kebab-case`
	slog.Info("m", "a-b", 1)                             // want `log key "a-b" is kebab case but this package uses snake case`
	slog.Info("m", "a-", 1)                              // want `log key "a-" is not snake_case, camelCase or kebab-case`
	slog.Info("m", "a--b", 1)                            // want `log key "a--b" is not snake_case, camelCase or kebab-case`
	slog.Info("m", "a_b-c", 1)                           // want `log key "a_b-c" is not snake_case, camelCase or kebab-case`
	slog.Info("m", "a-bC", 1)                            // want `log key "a-bC" is not snake_case, camelCase or kebab-case`
	slog.Info("m", "a.b", 1)                             // want `log key "a.b" is not snake_case, camelCase or kebab-case`
	slog.Info("m", "a_b_c", 1)
	slog.Info("m", "a_B", 1)  // want `log key "a_B" is not snake_case, camelCase or kebab-case`
	slog.Info("m", "a_", 1)   // want `log key "a_" is not snake_case, camelCase or kebab-case`
	slog.Info("m", "a__b", 1) // want `log key "a__b" is not snake_case, camelCase or kebab-case`
	slog.Info("m", "1a", 1)   // want `log key "1a" is not snake_case, camelCase or kebab-case`
	sugar.Infow("m", "request_id", 1)
	slog.Info("m", "alpha_id", 1, "zone_id", 2)
	_ = zap.String("traceID", "x") // want `log key "traceID" is camel case but this package uses snake case`
	slog.Info("m", dynamic, 1)
	slog.Info("m", "dangling")
}
