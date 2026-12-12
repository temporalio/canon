package skippedonce

// Proto is a generated protocol buffer message holding the offset.
type Proto struct{ AccumulatedSkippedDuration int }

// GetAccumulatedSkippedDuration is its generated getter.
func (p *Proto) GetAccumulatedSkippedDuration() int { return p.AccumulatedSkippedDuration }

func getter(p *Proto, t Time) Time {
	u := t.Add(-p.GetAccumulatedSkippedDuration())
	u = u.Add(-p.GetAccumulatedSkippedDuration())                                     // want `u already had the skipped duration applied`
	v := t.Add(-p.GetAccumulatedSkippedDuration()).Add(-p.AccumulatedSkippedDuration) // want `applied twice`
	return u + v
}

// branches applies the offset once in each of two branches, only one of
// which runs.
func branches(p *Proto, t Time, ok bool, n int) Time {
	var u Time
	if ok {
		u = t.Add(-p.AccumulatedSkippedDuration)
	} else {
		u = t.Add(-p.AccumulatedSkippedDuration)
	}
	var w Time
	switch n {
	case 0:
		w = t.Add(-p.AccumulatedSkippedDuration)
	default:
		w = t.Add(-p.AccumulatedSkippedDuration)
	}
	u = u.Add(-p.AccumulatedSkippedDuration) // want `u already had the skipped duration applied`
	w = w.Add(-p.AccumulatedSkippedDuration) // want `w already had the skipped duration applied`
	return u + w
}

// difference subtracts two values, each converted once.
func difference(p *Proto, start, end Time) int {
	return int(end.Add(-p.AccumulatedSkippedDuration)) - int(start.Add(-p.AccumulatedSkippedDuration))
}

// differenceTwice converts one of the two values twice.
func differenceTwice(p *Proto, start, end Time) int {
	return int(end.Add(-p.AccumulatedSkippedDuration).Add(-p.AccumulatedSkippedDuration)) - int(start) // want `applied twice`
}
