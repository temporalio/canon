package skippedonce

import "time"

func independentResults(p *ExecutionInfo, a, b time.Time) (time.Time, time.Time) {
	return a.Add(-p.AccumulatedSkippedDuration), b.Add(-p.AccumulatedSkippedDuration)
}

func independentArguments(p *ExecutionInfo, a, b time.Time, use func(time.Time, time.Time)) {
	use(a.Add(-p.AccumulatedSkippedDuration), b.Add(-p.AccumulatedSkippedDuration))
	use(a.Add(-p.AccumulatedSkippedDuration), b.Add(-p.AccumulatedSkippedDuration).Add(-p.AccumulatedSkippedDuration)) // want "applied twice"
}

func independentAssignments(p *ExecutionInfo, a, b time.Time) (time.Time, time.Time) {
	a, b = a.Add(-p.AccumulatedSkippedDuration), b
	b = b.Add(-p.AccumulatedSkippedDuration)
	a = a.Add(-p.AccumulatedSkippedDuration) // want "a already had the skipped duration applied"
	return a, b
}

func returningBranch(p *ExecutionInfo, a time.Time, early bool) time.Time {
	if early {
		a = a.Add(-p.AccumulatedSkippedDuration)
		return a
	}
	a = a.Add(-p.AccumulatedSkippedDuration)
	return a
}

func discardedBranchValues(p *ExecutionInfo, a, fresh time.Time, ok bool) time.Time {
	a = a.Add(-p.AccumulatedSkippedDuration)
	if ok {
		a = fresh
	} else {
		a = fresh.Add(time.Second)
	}
	a = a.Add(-p.AccumulatedSkippedDuration)
	return a
}

func regrouped(p *ExecutionInfo, a, grace time.Duration) {
	_ = a - p.AccumulatedSkippedDuration - (p.AccumulatedSkippedDuration + grace) // want "applied twice"
	_ = a - p.AccumulatedSkippedDuration - p.AccumulatedSkippedDuration - grace   // want "applied twice"
}
