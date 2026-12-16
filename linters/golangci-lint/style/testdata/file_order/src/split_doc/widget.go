package split_doc

// Options and Widget configure and run a job.
type ( // want "split this type declaration"
	Options struct{}
	Widget  struct{}
)

func (Widget) Run() {}
