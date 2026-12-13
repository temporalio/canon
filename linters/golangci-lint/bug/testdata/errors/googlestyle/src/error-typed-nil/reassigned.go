package typednil

func find(k string) *MyErr {
	if k == "" {
		return nil
	}
	return &MyErr{}
}

// The second lookup may miss after the nil check.
func findAgain(k string) error {
	e := find(k)
	if e == nil {
		return nil
	}
	e = find("")
	return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error; return the error interface`
}

// Reassigned inside the guard.
func guardedAgain(k string) error {
	e := find(k)
	if e != nil {
		e = find("")
		return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error; return the error interface`
	}
	return nil
}

// Reassigned with a value that is never nil: the check still holds.
func guardedAllocated(k string) error {
	e := find(k)
	if e != nil {
		e = &MyErr{}
		return e
	}
	return nil
}

// Reassigned before the check: the check still holds.
func checkedAfter(k string) error {
	e := find(k)
	e = find(k + "x")
	if e == nil {
		return nil
	}
	return e
}
