package require

import "time"

type TestingT interface {
	Errorf(format string, args ...any)
	FailNow()
}

type Assertions struct{}

func New(t TestingT) *Assertions { return &Assertions{} }

func NoError(t TestingT, err error, msgs ...any) {}

func Error(t TestingT, err error, msgs ...any) {}

func ErrorIs(t TestingT, err, target error, msgs ...any) {}

func Panics(t TestingT, f func(), msgs ...any) {}

func Zero() {}

func Eventually(t TestingT, condition func() bool, waitFor, tick time.Duration, msgs ...any) {}

func EventuallyWithT(t TestingT, condition func(c *CollectT), waitFor, tick time.Duration, msgs ...any) {
}

func Never(t TestingT, condition func() bool, waitFor, tick time.Duration, msgs ...any) {}

type CollectT struct{}

func (a *Assertions) NoError(err error, msgs ...any) {}

func (a *Assertions) Error(err error, msgs ...any) {}

func (a *Assertions) Eventually(condition func() bool, waitFor, tick time.Duration, msgs ...any) {}

func (c *CollectT) Errorf(format string, args ...any) {}

func (c *CollectT) FailNow() {}

func Less(t TestingT, e1, e2 any, msgs ...any) {}

func Empty(t TestingT, object any, msgs ...any) {}

func NotNil(t TestingT, object any, msgs ...any) {}
