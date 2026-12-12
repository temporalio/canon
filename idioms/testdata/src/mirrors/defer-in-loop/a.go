package deferloop

func work(items []int) {
	for range items {
		defer func() {}() // want "defer inside a loop"
	}
	for range items {
		defer func() {}() //nolint:revive // the loop is short
	}
}
