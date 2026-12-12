package historical

type Info struct{ StartTime int }

func (Info) GetStartTime() int { return 0 }
func (Info) EndTime() int      { return 0 }

type S struct{}

func (S) AccumulatedSkippedDuration() int { return 0 }

func use(i Info, s S) int {
	x := i.StartTime - s.AccumulatedSkippedDuration()      // want `StartTime is historical; convert it with the offset recorded when it was set, not the current one`
	y := i.GetStartTime() - s.AccumulatedSkippedDuration() // want `GetStartTime is historical`
	z := i.StartTime
	w := s.AccumulatedSkippedDuration() + i.EndTime()
	return x + y + z + w
}

func closures(i Info, s S, run func(func())) {
	run(func() {
		x := i.StartTime - s.AccumulatedSkippedDuration() // want `StartTime is historical`
		_ = x
	})
	run(func() { _ = i.StartTime })
	run(func() { _ = s.AccumulatedSkippedDuration() })
	run(func() {
		_ = i.StartTime
		_ = s.AccumulatedSkippedDuration()
	})
	_ = i.GetStartTime() + func() int { return s.AccumulatedSkippedDuration() }()
}
