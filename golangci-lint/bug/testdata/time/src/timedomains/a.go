package timedomains

import "time"

type MutableState struct {
	Now     time.Time
	Attempt int32
}

func (*MutableState) Time() time.Time { return time.Time{} }

type ShardContext struct{}

func (ShardContext) Time() time.Time    { return time.Time{} }
func (ShardContext) MaxAttempts() int32 { return 0 }

func ToPhysical(t time.Time) time.Time { return t }

func other() time.Time { return time.Time{} }

func use(m *MutableState, s ShardContext, then time.Time) {
	_ = m.Time().Sub(s.Time()) // want `combines a logical timestamp with a physical one without converting`
	_ = m.Time().Before(then)
	_ = s.Now().After(m.Now)       // want `combines a physical timestamp with a logical one`
	_ = m.Now.After(s.Time())      // want `combines a logical timestamp with a physical one`
	_ = s.Time().Equal(m.Time())   // want `combines a physical timestamp with a logical one`
	_ = s.Time().Compare(m.Time()) // want `combines a physical timestamp with a logical one`
	_ = m.Time() == s.Time()       // want `combines a logical timestamp with a physical one`
	_ = m.Time() != s.Time()       // want `combines a logical timestamp with a physical one`
	_ = m.Time().Equal(m.Time())
	_ = ToPhysical(m.Time()).Before(s.Time()) // want `combines a logical timestamp with a physical one`
	_ = s.Time().Format("x")
	_ = s.Time().AddDate(0, 0, 1)
	_ = other().Before(then)
	_ = time.Since(then)
	_ = then.Before(time.Now())
	_ = func() time.Time { return then }().Before(then)
}

// notTimestamps compares values that are not timestamps, read from both
// clocks' types.
func notTimestamps(m *MutableState, s ShardContext) {
	_ = m.Attempt >= s.MaxAttempts()
	_ = m.Attempt == s.MaxAttempts()
	_ = m.Time().Unix() < s.Time().Unix()
	_ = m.Time().Sub(m.Now) == s.Time().Sub(s.Time())
}

func (ShardContext) Now() time.Time { return time.Time{} }

// holder keeps both clocks in fields.
type holder struct {
	m *MutableState
	s ShardContext
}

func (h holder) fields() bool {
	return h.m.Time().Before(h.s.Time()) // want `combines a logical timestamp with a physical one`
}
