package assertbehaviour

func check(err error) bool {
	_, ok := err.(*myErr)
	return ok
}
