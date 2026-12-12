package a

import "io"

func Get() (int, error) { return 0, nil }

// Getter's methods are declared in this module.
type Getter interface {
	Get() error
}

// ReadGetter embeds io.Reader, whose Read is declared outside the module.
type ReadGetter interface {
	io.Reader
	Getter
}
