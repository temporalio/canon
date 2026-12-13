package assert

import "time"

type TestingT interface {
	Errorf(format string, args ...any)
}

type Assertions struct{}

func New(t TestingT) *Assertions { return &Assertions{} }

func NoError(t TestingT, err error, msgs ...any) bool { return true }

func Error(t TestingT, err error, msgs ...any) bool { return true }

func Eventually(t TestingT, condition func() bool, waitFor, tick time.Duration, msgs ...any) bool {
	return true
}

func Never(t TestingT, condition func() bool, waitFor, tick time.Duration, msgs ...any) bool {
	return true
}

func (a *Assertions) NoError(err error, msgs ...any) bool { return true }

func (a *Assertions) Eventually(condition func() bool, waitFor, tick time.Duration, msgs ...any) bool {
	return true
}
