package historical

// headers converts the start time in the headers of an if, a for and a
// switch, and in a function literal.
func headers(i Info, s S) {
	for i.StartTime-s.AccumulatedSkippedDuration() < 0 { // want `StartTime is historical`
		break
	}
	switch i.StartTime - s.AccumulatedSkippedDuration() { // want `StartTime is historical`
	}
	if i.StartTime+s.AccumulatedSkippedDuration() > 0 { // want `StartTime is historical`
		return
	}
	for {
		break
	}
	switch {
	}
	go func() {
		_ = i.StartTime - s.AccumulatedSkippedDuration() // want `StartTime is historical`
	}()
}

// compared reads the start time beside the offset without converting it.
func compared(i Info, s S) bool {
	for i.StartTime < s.AccumulatedSkippedDuration() {
		break
	}
	if i.StartTime > s.AccumulatedSkippedDuration() {
		return true
	}
	return i.StartTime != 0 && s.AccumulatedSkippedDuration() > 0
}
