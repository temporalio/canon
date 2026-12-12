package quartz

import "time"

type Clock interface {
	Now(tags ...string) time.Time
	NewTimer(d time.Duration, tags ...string) *Timer
}

type Timer struct{}

type Mock struct{}

func NewMock(t any) *Mock { return &Mock{} }

func (m *Mock) Now(tags ...string) time.Time { return time.Time{} }

func (m *Mock) NewTimer(d time.Duration, tags ...string) *Timer { return &Timer{} }

func (m *Mock) Advance(d time.Duration) {}
