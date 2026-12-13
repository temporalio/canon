package zap

import "go.uber.org/zap/zapcore"

type Field = zapcore.Field

func String(key, value string) Field { return Field{Key: key} }

func Any(key string, value any) Field { return Field{Key: key} }

func Int(key string, value int) Field { return Field{Key: key} }

func Skip() Field { return Field{} }

func Named(name int) Field { return Field{} }

func Pair(key string, value string) (Field, Field) { return Field{}, Field{} }

type SugaredLogger struct{}

func NewNop() *SugaredLogger { return &SugaredLogger{} }

func (s *SugaredLogger) Infow(msg string, keysAndValues ...any) {}

func (s *SugaredLogger) Errorw(msg string, keysAndValues ...any) {}

func (s *SugaredLogger) Info(args ...any) {}

func (s *SugaredLogger) With(args ...any) *SugaredLogger { return s }

func (s *SugaredLogger) Field(key string) Field { return Field{} }
