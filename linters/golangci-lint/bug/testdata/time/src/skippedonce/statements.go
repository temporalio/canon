package skippedonce

// statements applies the offset in each kind of statement that holds
// others, once per variable, and then a second time.
func statements(p *Proto, t Time, items []int, value any, ch chan Time) Time {
	var a, b, c Time
outer:
	for range items {
		a = t.Add(-p.GetAccumulatedSkippedDuration())
		break outer
	}
	switch value.(type) {
	case int:
		b = t.Add(-p.GetAccumulatedSkippedDuration())
	default:
		b = t.Add(-p.GetAccumulatedSkippedDuration())
	}
	select {
	case w := <-ch:
		c = w.Add(-p.GetAccumulatedSkippedDuration())
	case ch <- t.Add(-p.GetAccumulatedSkippedDuration()).Add(-p.GetAccumulatedSkippedDuration()): // want `applied twice`
	}
	for i := 0; ; i++ {
		c = c.Add(-p.GetAccumulatedSkippedDuration()) // want `c already had the skipped duration applied`
		break
	}
	return a + b + c
}
