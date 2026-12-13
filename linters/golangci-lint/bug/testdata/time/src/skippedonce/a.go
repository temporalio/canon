package skippedonce

type S struct{}

func (S) AccumulatedSkippedDuration() int { return 0 }

type Info struct{ AccumulatedSkippedDuration int }

type Time int

func (t Time) Add(d int) Time { return t + Time(d) }

func use(s S, t int, ch chan int) int {
	a := t - s.AccumulatedSkippedDuration()
	a = a - s.AccumulatedSkippedDuration()                                   // want `a already had the skipped duration applied`
	b := t - s.AccumulatedSkippedDuration() - s.AccumulatedSkippedDuration() // want `the skipped duration is applied twice in one expression`
	_ = t - s.AccumulatedSkippedDuration()
	_ = t - s.AccumulatedSkippedDuration()
	m := map[int]int{}
	m[0] = t - s.AccumulatedSkippedDuration()
	m[1] = t - s.AccumulatedSkippedDuration()
	c := t
	c = c + 1
	if t > s.AccumulatedSkippedDuration() {
		c++
	}
	for t < s.AccumulatedSkippedDuration() {
		break
	}
	for {
		break
	}
	switch s.AccumulatedSkippedDuration() + s.AccumulatedSkippedDuration() { // want `applied twice`
	}
	switch {
	}
	ch <- s.AccumulatedSkippedDuration()
	var d = s.AccumulatedSkippedDuration()
	return a + b + c + d + m[0]
}

func negated(s S, t Time, i Info) Time {
	u := t.Add(-s.AccumulatedSkippedDuration())
	u = u.Add(-i.AccumulatedSkippedDuration)                                   // want `u already had the skipped duration applied`
	v := t.Add(-i.AccumulatedSkippedDuration - s.AccumulatedSkippedDuration()) // want `applied twice`
	w := int(t)
	w -= s.AccumulatedSkippedDuration()
	w -= i.AccumulatedSkippedDuration // want `w already had the skipped duration applied`
	x := 1
	x *= i.AccumulatedSkippedDuration
	x = ^i.AccumulatedSkippedDuration * i.AccumulatedSkippedDuration
	return u + v + Time(w+x)
}

// settings sets, stores and reads the offset without applying it.
func settings(i *Info, run func(func())) int {
	tests := []Info{
		{AccumulatedSkippedDuration: 1},
		{AccumulatedSkippedDuration: 2},
	}
	i.AccumulatedSkippedDuration = tests[0].AccumulatedSkippedDuration
	read := i.AccumulatedSkippedDuration
	read = i.AccumulatedSkippedDuration
	run(func() {
		i.AccumulatedSkippedDuration = 3
		read = i.AccumulatedSkippedDuration
	})
	return read
}

// closures applies the offset once in each of two function literals.
func closures(s S, t int, run func(func())) {
	run(func() {
		a := t - s.AccumulatedSkippedDuration()
		_ = a
	})
	run(func() {
		a := t - s.AccumulatedSkippedDuration()
		a = a - s.AccumulatedSkippedDuration() // want `a already had the skipped duration applied`
	})
	go func() {
		b := t - s.AccumulatedSkippedDuration()
		_ = b
	}()
	b := t - s.AccumulatedSkippedDuration()
	c := t - func() int { return s.AccumulatedSkippedDuration() + s.AccumulatedSkippedDuration() }() // want `applied twice`
	_ = b + c
}

var global = 1

var literal = func(s S, t int) int {
	return t - s.AccumulatedSkippedDuration() - s.AccumulatedSkippedDuration() // want `applied twice`
}
