package durations

import (
	"encoding/json"
	"time"
)

// Config is read from YAML files operators already have: the format fixes
// the field's type.
type Config struct {
	PollIntervalSecs  int `yaml:"pollIntervalSecs" json:"pollIntervalSecs"`
	HiddenTimeoutSecs int `json:"-"` // want `make HiddenTimeoutSecs a time.Duration`
	retryDelaySecs    int // want `make retryDelaySecs a time.Duration`
}

func (c Config) intervals() []time.Duration {
	return []time.Duration{
		time.Duration(c.PollIntervalSecs) * time.Second,
		time.Duration(c.HiddenTimeoutSecs) * time.Second,
		time.Duration(c.retryDelaySecs) * time.Second,
	}
}

// Message is encoded with encoding/json without tags, as is the Limits
// struct in its field.
type Message struct {
	LeaseSecs int
	Limits    Limits
}

type Limits struct {
	IdleMillis int
}

// Unsent is never encoded.
type Unsent struct {
	LeaseSecs int // want `make LeaseSecs a time.Duration`
}

func encode(m Message, u Unsent) ([]byte, time.Duration) {
	data, _ := json.Marshal(&m)
	return data, time.Duration(m.LeaseSecs+u.LeaseSecs+m.Limits.IdleMillis) * time.Second
}

// The units ns, us, hour and minute.
type Options struct {
	TimeoutNs     int64 // want `make TimeoutNs a time.Duration`
	TimeoutUs     int64 // want `make TimeoutUs a time.Duration`
	RetentionHour int   // want `make RetentionHour a time.Duration`
	WaitMinute    int   // want `make WaitMinute a time.Duration`
	OpeningHour   int
	StartMinute   int
	CloseHour     int
	WaitNsec      int64 // want `make WaitNsec a time.Duration`
}

// Ns and us may name other things: namespaces, or the nanoseconds of an instant.
func namespaces(nums []int, cache map[string]any) (int64, bool) {
	for _, numNs := range nums {
		queryNs := numNs / 2
		_ = make([]string, numNs, queryNs)
	}
	validationTimeNs, ok := cache["task"].(int64)
	return validationTimeNs, ok
}

func (o Options) all(now time.Time) []time.Duration {
	open := o.OpeningHour < now.Hour()
	_ = open
	return []time.Duration{
		time.Duration(o.TimeoutNs),
		time.Duration(o.TimeoutUs) * time.Microsecond,
		time.Duration(o.RetentionHour) * time.Hour,
		time.Duration(o.WaitMinute) * time.Minute,
	}
}
