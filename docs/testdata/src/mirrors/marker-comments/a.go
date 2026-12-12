package markers

// XXX: remove this. // want `XXX marker in comment`
func kept() {}

// HACK(jane) work around it.
//nolint:godox // tracked in the issue tracker
func suppressed() {}
