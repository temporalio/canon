package docsentence

//nolint:revive // the name is in the second sentence
// Something else.
func Suppressed() {}

//revive:disable:exported

// Something else again.
func Disabled() {}

//revive:enable:exported

//lint:ignore ST1000 not the mirrored check
// Something else once more.
func Kept() {} // want `doc comment should begin with "Kept"`
