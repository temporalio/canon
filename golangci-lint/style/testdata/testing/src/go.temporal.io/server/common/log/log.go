package log

type Logger interface{}

func NewNoopLogger() Logger { return nil }
