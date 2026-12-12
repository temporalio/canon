package earlyreturn

func f(a, b bool) int {
	if a { // want "the else branch exits; invert the condition and return early"
		_ = 1
	} else {
		return 0
	}
	if a {
		return 1
	} else {
		return 2
	}
	if a {
		_ = 1
	} else if b {
		return 3
	}
	if a {
		_ = 1
	} else {
		_ = 2
	}
	if a {
		return 9
	} else {
	}
	for {
		if a { // want "the else branch exits"
			_ = 1
		} else {
			break
		}
	}
	if a {
		if b { // want "nested if; use a guard clause or combine the conditions"
			return 1
		}
	}
	// In the middle of the body, a nested if that does not exit has no
	// guard clause to become.
	if a {
		if b {
			_ = 1
		}
	}
	// The final else of an else if chain is the dispatch's default.
	if a {
		_ = 1
	} else if b {
		_ = 2
	} else {
		return 4
	}
	for range 3 {
		if a { // want "the else branch exits"
			_ = 1
		} else {
			continue
		}
		if b {
			if a { // want "nested if"
				_ = 1
			}
		}
	}
	for a {
		if b {
			if a {
				_ = 1
			}
		}
		_ = 2
	}
	if a {
		if x := 1; x > 0 {
			_ = x
		}
	}
	if a {
		_ = 1
		if b {
		}
	}
	if v := 1; v > 0 {
		if b {
		}
	}
	if a {
		for {
		}
	}
	if a { // want "the else branch exits"
		_ = 2
	} else {
		panic("x")
	}
	if a {
		_ = 3
	} else {
		println("x")
	}
	if a {
		_ = 4
	} else {
		f(a, b)
	}
	if a {
		_ = 5
	} else {
		func() {}()
	}
	if a {
		_ = 6
	} else {
		<-make(chan int)
	}
	return 0
}

// last ends with a nested if that a return turns into guard clauses.
func last(a, b bool) {
	_ = 1
	if a {
		if b { // want "nested if"
			_ = 2
		}
	}
}

// literal ends with a nested if inside a function literal.
var literal = func(a, b bool) {
	if a {
		if b { // want "nested if"
			_ = 2
		}
	}
}

// caseLast ends a case clause and a nested block, which have no early exit.
func caseLast(a, b bool) {
	switch {
	case a:
		if a {
			if b {
				_ = 1
			}
		}
	}
	{
		if a {
			if b {
				_ = 1
			}
		}
	}
	if a {
		if a {
			if b {
				_ = 1
			}
		}
	}
	_ = 3
}
