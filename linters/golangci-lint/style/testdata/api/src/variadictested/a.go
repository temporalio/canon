package variadictested

type batch struct{}

// apply is called with a slice literal here, but its test passes a slice it
// computes, so not every call passes a literal.
func apply(items []batch) int { return len(items) }

func run() int { return apply([]batch{{}}) }
