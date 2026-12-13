package deferloop

// Suppression comments written for revive's defer and gocritic's
// deferInLoop, which the rule mirrors, suppress it; others do not.
func mirrored(items []int) {
	for range items {
		defer func() {}() //nolint:revive // the loop is short
	}
	for range items {
		defer func() {}() //nolint:gocritic // the loop is short
	}
	for range items {
		//revive:disable-next-line:defer
		defer func() {}()
	}
	for range items {
		defer func() {}() //nolint:errcheck // want "defer inside a loop"
	}
	for range items {
		defer func() {}() //revive:disable-line:exported // want "defer inside a loop"
	}
}
