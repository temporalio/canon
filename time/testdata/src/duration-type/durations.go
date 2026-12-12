package durations

import "time"

var timeoutSecs int // want `make timeoutSecs a time.Duration`

func retry(retryDelay float64) time.Duration { // want `make retryDelay a time.Duration`
	return time.Duration(retryDelay * float64(time.Second))
}

type Cache struct {
	CacheTTL int64 // want `make CacheTTL a time.Duration`
	size     int
}

func (c Cache) expiry() time.Duration { return time.Duration(c.CacheTTL) * time.Second }

// Without a unit or a conversion to time.Duration, a duration word says
// nothing about time: these count simulation steps and operations.
type simulator struct {
	Interval int // reseed every Interval operations
	byKey    map[string][]int64
}

func (s *simulator) normalize(dispatchIndex, index int64) float64 {
	latency := dispatchIndex - index
	total := float64(latency)
	for _, latencies := range s.byKey {
		for _, rawLatency := range latencies {
			total += float64(rawLatency)
		}
	}
	return total / float64(s.Interval)
}

// bindTTL holds a span as a time.Duration and converts it, at the query,
// to the seconds the query takes.
func bindTTL(expiry time.Time, bind func(...any)) {
	expirySecs := min(int64(time.Until(expiry).Seconds()), 1<<20)
	expiryMillis := int64(time.Until(expiry) / time.Millisecond)
	var budgetNanos = int64(time.Second)
	bind(expirySecs, expiryMillis, budgetNanos)
	var spanSecs, other = 2 * 3, 1 // want `make spanSecs a time.Duration`
	waitSecs := len("x")           // want `make waitSecs a time.Duration`
	bind(spanSecs, other, waitSecs)
}

// Package-level variables are not conversions at a boundary.
var defaultSecs = int64(time.Minute.Seconds()) // want `make defaultSecs a time.Duration`

// n turns seconds on a simulated clock into a time: its callers pass
// instants, possibly through other variables.
func n(seconds int) time.Time { return time.Unix(int64(seconds), 0) }

func generate(timeStartSeconds uint64, points int, variadic ...int) []time.Time {
	output := make([]time.Time, points)
	timeIdx := timeStartSeconds
	for i := range points {
		output[i] = n(int(timeIdx))
		timeIdx++
	}
	return append(output, generic[int](1, variadic...)...)
}

// generic passes an instant on from its generic function's parameter.
func generic[T any](startSeconds int, rest ...int) []time.Time {
	return []time.Time{n(startSeconds)}
}

func callsGeneric(holdSecs, restSecs int) []time.Time { // want `make restSecs a time.Duration`
	return generic[string](holdSecs, 1, restSecs)
}

var (
	createdUnixNanos int64
	count            int
	timeout          time.Duration
	timeoutName      string
	_                int
	delayStr         string
	elapsedMS        uint32 // want `make elapsedMS a time.Duration`
	nowNanos         int64
	nowSec           int64
	beforeEpochSecs  int64
	timestampMillis  int64
	countPerSecond   int
	perSecond        float64
	seconds          int
	superSeconds     int // want `make superSeconds a time.Duration`
)

type myDuration int64

var waitSecs myDuration

// at turns seconds since the Unix epoch into a time: an instant.
func at(seconds int) time.Time { return time.Unix(int64(seconds), 0) }

func atMillis(millis int64, micros int64) (time.Time, time.Time) {
	return time.UnixMilli(millis), time.UnixMicro((micros))
}

func atField(c Cache, offsetSeconds int) time.Time {
	return time.Unix(c.CacheTTL+1, int64(offsetSeconds))
}

func wait(waitSeconds int) time.Duration { // want `make waitSeconds a time.Duration`
	return time.Duration(waitSeconds) * time.Second
}

func both(delaySeconds int) int { // want `make delaySeconds a time.Duration`
	return max(delaySeconds, 1)
}

// since counts calendar days back, which time.Duration cannot express.
func since(now time.Time, lookbackDays int) time.Time {
	days := lookbackDays
	return now.AddDate(0, 0, -days)
}

var retryHours int // want `make retryHours a time.Duration`
