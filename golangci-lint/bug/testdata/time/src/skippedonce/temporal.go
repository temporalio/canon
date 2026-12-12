package skippedonce

import "time"

// ExecutionInfo is a generated protocol buffer message.
type ExecutionInfo struct{ AccumulatedSkippedDuration time.Duration }

func (e *ExecutionInfo) GetAccumulatedSkippedDuration() time.Duration {
	return e.AccumulatedSkippedDuration
}

type MutableState struct{ info *ExecutionInfo }

func (m *MutableState) accumulatedSkippedDuration() time.Duration {
	return m.info.GetAccumulatedSkippedDuration()
}

func (m *MutableState) ToPhysicalTimeWithCurrentTimeSkippingOffset(t time.Time) time.Time {
	return t.Add(-m.accumulatedSkippedDuration())
}

func (m *MutableState) ToLogicalTimeWithCurrentTimeSkippingOffset(t time.Time) time.Time {
	return t.Add(m.accumulatedSkippedDuration())
}

func (m *MutableState) withoutSkippedDuration(t time.Time) time.Time {
	return t.Add(-m.accumulatedSkippedDuration())
}

// fresh declares a new variable each time it converts.
func fresh(a, b time.Time, xs []time.Time, info *ExecutionInfo) {
	if t := a.Add(-info.GetAccumulatedSkippedDuration()); t.IsZero() {
		return
	}
	if t := b.Add(-info.GetAccumulatedSkippedDuration()); t.IsZero() {
		return
	}
	for _, x := range xs {
		t := x.Add(-info.GetAccumulatedSkippedDuration())
		_ = t
	}
	for _, x := range xs {
		t := x.Add(-info.GetAccumulatedSkippedDuration())
		_ = t
	}
}

// reassigned gives a variable a new value before converting it again.
func reassigned(a, b time.Time, info *ExecutionInfo) time.Time {
	t := a.Add(-info.GetAccumulatedSkippedDuration())
	t = b.Add(-info.GetAccumulatedSkippedDuration())
	u := a.Add(-info.GetAccumulatedSkippedDuration())
	u = b
	u = u.Add(-info.GetAccumulatedSkippedDuration())
	return t.Add(u.Sub(b))
}

// delta takes the difference of two offsets, and applies it once.
func delta(old, cur *ExecutionInfo, t time.Time) time.Time {
	d := cur.GetAccumulatedSkippedDuration() - old.GetAccumulatedSkippedDuration()
	return t.Add(-(cur.GetAccumulatedSkippedDuration() - old.GetAccumulatedSkippedDuration())).Add(d)
}

// sum adds two offsets.
func sum(old, cur *ExecutionInfo) time.Duration {
	return cur.GetAccumulatedSkippedDuration() + old.GetAccumulatedSkippedDuration() // want `applied twice`
}

// conversions applies the offset through Temporal's helpers.
func conversions(ms *MutableState, t time.Time, f func(time.Time)) time.Time {
	_ = ms.ToPhysicalTimeWithCurrentTimeSkippingOffset(t)
	_ = ms.withoutSkippedDuration(t)
	_ = t.Add(-ms.accumulatedSkippedDuration()).Add(-ms.accumulatedSkippedDuration())      // want `applied twice`
	_ = ms.ToPhysicalTimeWithCurrentTimeSkippingOffset(ms.withoutSkippedDuration(t))       // want `applied twice`
	_ = ms.withoutSkippedDuration(t.Add(-ms.accumulatedSkippedDuration()))                 // want `applied twice`
	defer f(t.Add(-ms.accumulatedSkippedDuration()).Add(-ms.accumulatedSkippedDuration())) // want `applied twice`
	go f(ms.withoutSkippedDuration(t).Add(-ms.accumulatedSkippedDuration()))               // want `applied twice`
	for range []time.Time{ms.withoutSkippedDuration(ms.withoutSkippedDuration(t))} {       // want `applied twice`
	}
	switch {
	case ms.withoutSkippedDuration(t).Add(-ms.accumulatedSkippedDuration()).IsZero(): // want `applied twice`
	}
	_ = ms.ToPhysicalTimeWithCurrentTimeSkippingOffset(ms.ToLogicalTimeWithCurrentTimeSkippingOffset(t))
	_ = ms.ToLogicalTimeWithCurrentTimeSkippingOffset(ms.withoutSkippedDuration(t))
	_ = t.Add(-ms.accumulatedSkippedDuration() + ms.accumulatedSkippedDuration())
	_ = ms.ToLogicalTimeWithCurrentTimeSkippingOffset(t.Add(ms.accumulatedSkippedDuration())) // want `applied twice`
	physical := ms.ToPhysicalTimeWithCurrentTimeSkippingOffset(t)
	logical := ms.ToLogicalTimeWithCurrentTimeSkippingOffset(physical)
	logical = ms.ToPhysicalTimeWithCurrentTimeSkippingOffset(logical)
	logical = ms.ToLogicalTimeWithCurrentTimeSkippingOffset(logical)
	physical = ms.withoutSkippedDuration(physical) // want `physical already had the skipped duration applied`
	var n time.Duration
	n++
	return physical.Add(n).Add(logical.Sub(t))
}
