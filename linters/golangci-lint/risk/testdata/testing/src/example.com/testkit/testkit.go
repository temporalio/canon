package testkit

import "github.com/coder/quartz"

type TestLogger struct{}

type LoggerOption func(*TestLogger)

func NewTestLogger(t any, opts ...LoggerOption) *TestLogger { return &TestLogger{} }

func DontFailOnError(t *TestLogger) {}

type Clock struct {
	*quartz.Mock
}

func NewClock(t any) Clock { return Clock{Mock: quartz.NewMock(t)} }
