package clockinjected

import (
	"context"
	"time"

	"github.com/coder/quartz"
)

// Elapsed takes a clock, so its real-clock calls are flagged.
func Elapsed(clock quartz.Clock, start time.Time) time.Duration {
	_ = time.Now()      // want "take time from the injected clock instead of time.Now"
	since := time.Since // want "instead of time.Since"
	_ = since
	timer := time.NewTimer(time.Second) // want "instead of time.NewTimer"
	_ = timer
	_ = start.After(clock.Now())
	after := start.After
	_ = after
	return clock.Now().Sub(start)
}

// unusedClock takes a clock it does not use.
func unusedClock(_ quartz.Clock) time.Time {
	return time.Now() // want "instead of time.Now"
}

// component holds a clock in a field.
type component struct {
	clock quartz.Clock
}

func (c *component) wait() {
	<-time.After(time.Second) // want "instead of time.After"
}

// valueComponent holds a clock and has value receivers.
type valueComponent struct {
	clock quartz.Clock
}

func (c valueComponent) now() time.Time {
	return time.Now() // want "instead of time.Now"
}

// source is a time source of its own, as Temporal's clock.TimeSource is.
type source struct{}

func (source) Now() time.Time { return time.Time{} }

func (source) NewTimer(d time.Duration) (<-chan time.Time, func() bool) { return nil, nil }

// builds tells time with a time source it makes.
func builds() time.Time {
	_ = source{}.Now()
	return time.Now() // want "instead of time.Now"
}

// passes makes a time source only to hand it on, as a pool's: its own
// latency is not the clock's business.
func passes(use func(source)) time.Duration {
	start := time.Now()
	use(source{})
	return time.Since(start)
}

// taggedSource has quartz's Now(tags ...string).
type taggedSource struct{}

func (taggedSource) Now(tags ...string) time.Time { return time.Time{} }

func (taggedSource) NewTimer(d time.Duration, tags ...string) {}

// state tells time but makes no timers, as a workflow's mutable state
// does: it is not a clock.
type state struct{}

func (*state) Now() time.Time { return time.Time{} }

func withState(s *state) time.Time {
	_ = s.Now()
	return time.Now()
}

// timers makes timers but does not tell time.
type timers struct{}

func (timers) NewTimer(d time.Duration) {}

func withTimers(t timers) time.Time {
	return time.Now()
}

func withTagged(s taggedSource) time.Time {
	return time.Now() // want "instead of time.Now"
}

// Types whose Now is not a clock's.
type (
	stamper  struct{}
	counter  struct{}
	nowField struct {
		Now func() time.Time
	}
)

func (stamper) Now(zone string) time.Time { return time.Time{} }

func (stamper) NewTimer() {}

func (counter) Now() int { return 0 }

func (counter) NewTimer() {}

func (nowField) NewTimer() {}

func (counter) Pair() (time.Time, time.Time) { return time.Time{}, time.Time{} }

// noClock has values with a Now that is not a clock's: not flagged.
func noClock(s stamper, c counter, f nowField) time.Time {
	return time.Now()
}

// latency has no clock: a latency for a metric is not flagged.
func latency(record func(time.Duration)) {
	start := time.Now()
	record(time.Since(start))
}

// plain's receiver holds no clock.
type plain struct{ name string }

func (p plain) at() time.Time { return time.Now() }

// named's receiver is not a struct.
type named int

func (n named) at() time.Time { return time.Now() }

// remaining does arithmetic on a context's deadline, which the context
// package set from the real clock: not flagged.
func (c *component) remaining(ctx context.Context) time.Duration {
	deadline, ok := ctx.Deadline()
	if !ok {
		return 0
	}
	callTime := time.Now().UTC()
	logged := deadline.Sub(callTime)
	direct := (deadline.Sub)(time.Now())
	_ = time.Since(deadline)
	record := func(time.Duration) {}
	record(logged)
	_ = time.Duration(1)
	start := time.Now() // want "instead of time.Now"
	_ = start
	return time.Until(deadline) + logged + direct
}

// reused uses its time for more than the deadline.
func (c *component) reused(ctx context.Context) time.Time {
	deadline, _ := ctx.Deadline()
	now := time.Now() // want "instead of time.Now"
	_ = deadline.Sub(now)
	return now
}

func (c *component) until(t time.Time) time.Duration {
	return time.Until(t) // want "instead of time.Until"
}

func (c *component) sub(t time.Time) time.Duration {
	return t.Sub(time.Now()) // want "instead of time.Now"
}

// fake has a Deadline that is not a context's.
type fake struct{}

func (fake) Deadline() time.Time { return time.Time{} }

// Deadline is a function, not a context's method.
func Deadline() (time.Time, bool) { return time.Time{}, false }

func (c *component) other(f fake, g func() time.Time) time.Duration {
	d := f.Deadline()
	e, _ := Deadline()
	first, second := counter{}.Pair()
	_, _ = first, second
	_ = g()
	return time.Until(d) + time.Until(e) // want "instead of time.Until" "instead of time.Until"
}
