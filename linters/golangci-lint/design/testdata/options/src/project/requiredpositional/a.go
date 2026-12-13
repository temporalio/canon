package requiredpositional

import "errors"

type CacheOptions struct {
	Clock any
	Name  string
	Size  int
}

type Cache struct{}

func lookup() *CacheOptions { return nil }

func NewCache(opts *CacheOptions, other *CacheOptions, x any) (*Cache, error) {
	if opts.Clock == nil { // want "opts.Clock is required; make it a constructor parameter"
		return nil, errors.New("clock required")
	}
	if opts.Name == "" {
		opts.Name = "x"
	}
	if opts.Size == 0 { // want "opts.Size is required"
		panic("size")
	}
	if opts.Size == 1 {
		return nil, nil
	}
	if opts.Size != 0 {
		return nil, errors.New("x")
	}
	if other.Size == 0 {
		return &Cache{}, nil
	}
	if x == nil {
		return nil, errors.New("x")
	}
	if true {
		return nil, errors.New("x")
	}
	if lookup().Size == 0 {
		return nil, errors.New("x")
	}
	if opts.Size == opts.Size {
		return nil, errors.New("x")
	}
	return &Cache{}, nil
}

func plain(n int) {}

func bare(opts CacheOptions) {
	if opts.Name == "" {
		return
	}
}

// NewDefaulting fills the field in; it fails only for an unknown plugin.
func NewDefaulting(opts *CacheOptions) {
	if opts.Size == 0 {
		switch opts.Name {
		case "a":
			opts.Size = 1
		default:
			panic("unknown plugin")
		}
	}
	if opts.Name == "" {
		if opts.Size > 1 {
			return
		}
		opts.Name = "b"
	}
	if opts.Clock == nil {
		opts.Clock = 1
		log()
	}
}

func log() {}

func NewRejectsLater(opts *CacheOptions) error {
	if opts.Name == "" { // want "opts.Name is required"
		log()
		return errors.New("name required")
	}
	if opts.Clock == nil {
		return nil
	}
	return nil
}
