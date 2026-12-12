package historical

import "time"

// ExecutionInfo is a generated protocol buffer message.
type ExecutionInfo struct {
	StartTime                  time.Time
	AccumulatedSkippedDuration time.Duration
}

func (e *ExecutionInfo) GetStartTime() time.Time { return e.StartTime }
func (e *ExecutionInfo) GetAccumulatedSkippedDuration() time.Duration {
	return e.AccumulatedSkippedDuration
}

type MutableState struct{ info *ExecutionInfo }

func (m *MutableState) GetExecutionInfo() *ExecutionInfo { return m.info }
func (m *MutableState) accumulatedSkippedDuration() time.Duration {
	return m.info.GetAccumulatedSkippedDuration()
}
func (m *MutableState) ToPhysicalTimeWithCurrentTimeSkippingOffset(t time.Time) time.Time {
	return t.Add(-m.accumulatedSkippedDuration())
}

// CreateTime converts with the offset recorded when the start time was set.
func CreateTime(startTime time.Time, initial time.Duration) time.Time {
	return startTime.Add(-initial)
}

// conversions converts the start time with the current offset in each
// kind of statement.
func conversions(ms *MutableState, info *ExecutionInfo, f func(time.Time)) time.Time {
	defer f(info.StartTime.Add(-info.GetAccumulatedSkippedDuration())) // want `StartTime is historical`
	go f(info.GetStartTime().Add(ms.accumulatedSkippedDuration()))     // want `GetStartTime is historical`
	switch {
	case info.StartTime.Add(-info.GetAccumulatedSkippedDuration()).IsZero(): // want `StartTime is historical`
	}
	for range []int64{info.StartTime.Add(-ms.accumulatedSkippedDuration()).Unix()} { // want `StartTime is historical`
	}
	return ms.ToPhysicalTimeWithCurrentTimeSkippingOffset(ms.GetExecutionInfo().StartTime) // want `StartTime is historical`
}

// notConversions checks, compares or converts the start time without the
// current offset, and converts other times with it.
func notConversions(ms *MutableState, info *ExecutionInfo, initial time.Duration, now time.Time) bool {
	_ = CreateTime(info.StartTime, initial)
	_ = info.StartTime.Add(-initial)
	_ = info.StartTime.Before(now.Add(-ms.accumulatedSkippedDuration()))
	_ = ms.ToPhysicalTimeWithCurrentTimeSkippingOffset(now)
	return !info.StartTime.IsZero() && info.GetAccumulatedSkippedDuration() > 0
}
