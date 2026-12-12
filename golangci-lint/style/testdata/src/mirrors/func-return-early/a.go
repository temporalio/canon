package earlyreturn

func kept(a bool) int {
	if a { // want "the else branch exits; invert the condition and return early"
		_ = 1
	} else {
		return 0
	}
	return 1
}

func suppressed(a bool) int {
	if a { //nolint:revive // the common case reads first
		_ = 1
	} else {
		return 0
	}
	return 1
}
