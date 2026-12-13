package logkeys

import (
	"context"
	"fmt"
	"log/slog"

	"go.uber.org/zap"
)

type request struct{ Path, Key string }

func a(ctx context.Context, logger *slog.Logger, sugar *zap.SugaredLogger, n int, args []any, r request) {
	key := fmt.Sprint(n)
	slog.Info("m", "user", 1)
	slog.Info("m", key, 1)     // want "log key key is not a constant string"
	slog.Info("m", "dangling") // want `log key "dangling" has no value`
	slog.InfoContext(ctx, "m", slog.String("k", "v"), "count", 2)
	logger.Error("m", slog.Int(key, 1))     // want "log key key is not a constant string"
	_ = logger.With("a", 1, key, 2)         // want "log key key is not a constant string"
	slog.Log(ctx, slog.LevelInfo, "m", "x") // want `log key "x" has no value`
	slog.Info("m", args...)
	sugar.Infow("m", "a", 1, zap.String(key, "v")) // want "log key key is not a constant string"
	_ = sugar.With(zap.Int("n", 1), "b")           // want `log key "b" has no value`
	sugar.Info("plain", key)
	_ = slog.Group("g", "x", 1)
	_ = zap.Skip()
	_ = zap.Named(1)
	_, _ = zap.Pair("k", "v")
	_ = sugar.Field(key)
	_ = slog.Default()
	f := func() {}
	f()
	slog.Info("m", r.Path, 1)          // want `log key r.Path is not a constant string`
	slog.Info("m", (fmt.Sprint(n)), 1) // want `log key \(fmt.Sprint\(n\)\) is not a constant string`
}

// A wrapper forwards the key its caller chose.
func newStringTag(key, value string) zap.Field {
	return zap.String((key), value)
}

func logWith(logger *slog.Logger, key string) func(int) {
	return func(value int) {
		logger.Info("m", key, value)
	}
}

var logLiteral = func(key string) { slog.Info("m", key, 1) }

// An adapter keeps the key of the attribute or field it converts.
func convert(attr slog.Attr, field zap.Field) (zap.Field, slog.Attr) {
	_ = zap.String(attr.Value.String(), "v") // want `log key attr.Value.String\(\) is not a constant string`
	slog.Info("m", attr.Value, 1)            // want `log key attr.Value is not a constant string`
	var r request
	slog.Info("m", r.Key, 1) // want `log key r.Key is not a constant string`
	return zap.String(attr.Key, "v"), slog.String(field.Key, "v")
}

var global = fmt.Sprint(1)

var logGlobal = func() { slog.Info("m", global, 1) } // want "log key global is not a constant string"

type tag interface {
	Key() string
	Value() any
}

type pair struct {
	Key   string
	Value any
}

// An adapter from another key-value type keeps the key of each pair.
func fill(tags []tag, pairs []pair, other tag, key func(int) string) []zap.Field {
	fields := make([]zap.Field, 0, len(tags))
	for _, t := range tags {
		fields = append(fields, zap.Any(t.Key(), t.Value()))
		slog.Info("m", t.Key(), t.Value())
		slog.Info("m", t.Key(), 1)                               // want `log key t.Key\(\) is not a constant string`
		fields = append(fields, zap.Any(t.Key(), other.Value())) // want `log key t.Key\(\) is not a constant string`
		slog.Info("m", t.Key())                                  // want `log key t.Key\(\) is not a constant string` `log key t.Key\(\) has no value`
		slog.Info("m", key(1), t.Value())                        // want `log key key\(1\) is not a constant string`
	}
	for _, p := range pairs {
		slog.Info("m", p.Key, p.Value)
		slog.Info("m", p.Key, p.Key) // want `log key p.Key is not a constant string`
	}
	return fields
}

func tupleLog() {
	slog.Log(logArgs())
}

func logArgs() (context.Context, slog.Level, string) {
	return context.Background(), slog.LevelInfo, "ready"
}
