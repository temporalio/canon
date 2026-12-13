package timeconverted

import "time"

type MutableState struct{}

func (*MutableState) Time() time.Time { return time.Time{} }

type ShardContext struct{}

func (ShardContext) Time() time.Time { return time.Time{} }

func ToPhysical(t time.Time) time.Time { return t }

func use(m *MutableState, s ShardContext) {
	_ = ToPhysical(m.Time()).Before(s.Time())
	_ = m.Time().Before(s.Time()) // want `combines a logical timestamp with a physical one`
}
