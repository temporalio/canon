package typednil

func repeatedStore() error {
	e := new(MyErr)
	e, e = new(MyErr), nil
	return e // want "a nil .*MyErr returned as an error"
}

func repeatedStoreEndsNonNil() error {
	e := new(MyErr)
	e, e = nil, new(MyErr)
	return e
}
