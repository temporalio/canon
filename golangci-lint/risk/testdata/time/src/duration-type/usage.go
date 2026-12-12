package durations

import (
	"fmt"
	"strconv"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// health compares a latency with a threshold computed from a time.Duration,
// through the parameters of a function of the package.
func health(quantile func() float64, threshold time.Duration) bool {
	latency := quantile() // want `make latency a time.Duration`
	overall := quantile()
	ratio := quantile()
	return over(latency, float64(threshold.Milliseconds())) && over(ratio, 0.5) && overall > 0
}

func over(value, threshold float64) bool { return value > threshold }

// waits compares, adds and asserts durations words against spans.
func waits(t any, d time.Duration, s *require.Assertions) {
	var timeout int64 = 5 // want `make timeout a time.Duration`
	_ = timeout < int64(d.Seconds())
	delay := 1.5 // want `make delay a time.Duration`
	delay += d.Minutes()
	var backoff int64 // want `make backoff a time.Duration`
	assert.Equal(t, d.Milliseconds(), backoff)
	var interval int64 // want `make interval a time.Duration`
	s.Equal(interval, d.Nanoseconds())
	var period int64 // want `make period a time.Duration`
	_ = period - d.Microseconds()
	var ttl int64 // want `make ttl a time.Duration`
	_ = d.Microseconds() + ttl
	var elapsed int64
	assert.Contains(t, d.Milliseconds(), elapsed)
	var duration int64
	_ = duration * 2
}

// instants are points in time, however they are compared or computed.
type instants struct {
	day, hour, minute, second int
}

func instantUses(t any, now time.Time, in instants) {
	secs := now.Unix()
	_ = secs > 0
	targetMS := int64(350)
	assert.Equal(t, targetMS, now.UnixMilli())
	var startMillis int64
	if startMillis == now.UnixMilli() {
		return
	}
	deadlineSecs := startMillis + 5
	_ = deadlineSecs
	_ = time.Date(2000, 1, in.day, in.hour, in.minute, in.second, 0, time.UTC)
	year, month, day := now.Date()
	_, _, _ = year, month, day
}

// parsed numbers come from outside, and become a time.Duration at once.
func parsed(value string, scan func(...any)) (time.Duration, error) {
	seconds, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}
	durationNanos, _ := strconv.ParseInt(value, 10, 64)
	ttl := 0
	fmt.Sscan(value, &ttl)
	waitSecs, _ := strconv.Atoi(value) // want `make waitSecs a time.Duration`
	fmt.Println(waitSecs)
	var limitSecs = 0 // want `make limitSecs a time.Duration`
	scan(&limitSecs)
	return time.Duration(seconds)*time.Second + time.Duration(durationNanos) + time.Duration(ttl)*time.Second +
		time.Duration(limitSecs), nil
}

// gauge records an age computed from a time.Duration, in the seconds the
// gauge takes.
func gauge(oldest time.Time, record func(float64)) {
	var ageSeconds float64
	if !oldest.IsZero() {
		ageSeconds = time.Since(oldest).Seconds()
	}
	record(ageSeconds)
}

// usage accrues byte-seconds: sizes held over spans, not spans.
type usage struct {
	ByteSeconds  int64
	TotalSeconds int64 // want `make TotalSeconds a time.Duration`
	RetrySeconds int64 // want `make RetrySeconds a time.Duration`
	WaitSeconds  int64 // want `make WaitSeconds a time.Duration`
}

func accrue(size int64, last, now time.Time) usage {
	seconds := now.Sub(last).Seconds()
	return usage{
		ByteSeconds:  int64(float64(size) * seconds),
		TotalSeconds: int64(seconds * 2),
		RetrySeconds: int64(seconds / float64(size)),
		WaitSeconds:  int64(seconds + 1),
	}
}

func accrueMore(spanned usage, last, now time.Time) usage {
	spanned.TotalSeconds = int64(now.Sub(last).Seconds())
	spanned.ByteSeconds = 0
	return spanned
}

// counts are ordinals or counts that the code never treats as time.
func counts(next func() int) bool {
	first := next()
	second := next()
	return second == first+1
}

// unitOnly is a unit and nothing else, which the code converts.
func unitOnly(seconds int) time.Duration { // want `make seconds a time.Duration`
	return time.Duration(seconds) * time.Second
}

// between subtracts one instant from another: a span.
func between(start, end time.Time) int64 {
	elapsed := end.UnixMilli() - start.UnixMilli() // want `make elapsed a time.Duration`
	shifted := end.UnixMilli() - 5
	return elapsed + shifted
}
