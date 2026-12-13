package optionsfielddoc

type Cache struct{}

type CacheOptions struct {
	// Clock is the clock.
	Clock any
	Name  string   // Name is the name.
	Bare  struct { // want "document what this CacheOptions field is for"
	}
	// A and B are documented together.
	A, B int
}

type Other struct {
	Undocumented int
}

func NewCache(o *CacheOptions) {}

// CallOptions configures one call, not a component.
type CallOptions struct {
	Undocumented int
}
