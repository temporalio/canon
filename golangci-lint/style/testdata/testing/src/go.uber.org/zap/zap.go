package zap

type Logger struct{}

func NewNop() *Logger { return &Logger{} }
