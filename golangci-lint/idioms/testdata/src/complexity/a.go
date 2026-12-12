package complexity

func under() {
	a := 1
	b := a
	c := b
	d := c
	_ = d
}

func flat() { // want `function flat has weighted length 6\.0 \(limit 5\); heaviest line 12 weighs 1\.0 \(indent depth 0, bracket depth 0\)`
	a := 1
	b := a
	c := b
	d := c
	e := d
	_ = e
}

func nested(x int) { // want `function nested has weighted length 6\.7 \(limit 5\); heaviest line 23 weighs 1\.7 \(indent depth 2, bracket depth 0\)`
	if x > 0 {
		if x > 1 {
			x++
		}
	}
	// a comment

	_ = []int{len([]int{x})}
}

func wrapped(x int) { // want `function wrapped has weighted length 6\.6 \(limit 5\); heaviest line 33 weighs 1\.3 \(indent depth 1, bracket depth 0\)`
	call(
		x,
		x,
	)
	/* a block comment */
	call(x, x)
	call(x, x)
}

func call(int, int) {}

func empty() {}

func outer() { // want `function outer has weighted length 9\.1 \(limit 5\); heaviest line 46 weighs 1\.3 \(indent depth 0, bracket depth 2\)`
	run(func() { // want `function func literal has weighted length 6\.0 \(limit 5\); heaviest line 47 weighs 1\.0 \(indent depth 0, bracket depth 0\)`
		a := 1
		b := a
		c := b
		d := c
		e := d
		_ = e
	})
}

func run(func()) {}
