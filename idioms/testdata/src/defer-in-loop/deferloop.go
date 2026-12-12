package deferloop

func work(items []int) {
	for range items {
		defer func() {}() // want "defer inside a loop"
	}
	for index := 0; index < 3; index++ {
		defer func() {}() // want "defer inside a loop"
		func() {
			defer func() {}()
		}()
	}
	defer func() {}()
}
