package pointertristate

type clock struct{}

type CacheOptions struct {
	Enabled *bool
	Limit   *int
	Clock   *clock
	Name    string
	Fn      func()
}

func (o *CacheOptions) ensureDefaults() {
	if o.Enabled == nil { // want "o.Enabled is always filled in, so it is not three-state; drop the pointer"
		o.Enabled = new(bool)
	}
	if o.Clock == nil {
		o.Clock = &clock{}
	}
	if o.Name == "" {
		o.Name = "x"
	}
	if o.Limit != nil {
		return
	}
	if o.Fn == nil {
		o.Fn = func() {}
	}
	if true {
		return
	}
}

func (o *CacheOptions) other() {
	if o.Limit == nil {
		return
	}
}

func ensureDefaults() {}

type Writer struct{ p *int }

func (w *Writer) ensureDefaults() {
	if w.p == nil {
		return
	}
}
